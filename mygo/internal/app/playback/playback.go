// Package playback plays a queue of songs and tells the interface how it goes.
package playback

import (
	"errors"
	"io/fs"
	"log"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/player"
)

// restartAfter is how far into a song Previous goes back to its start rather
// than to the song before.
const restartAfter = 3 * time.Second

// Engine plays files, as player.Player does.
type Engine interface {
	Load(f player.File, start time.Duration, paused bool)
	Queue(f player.File)
	Unqueue()
	Stop()
	SetPaused(paused bool)
	Seek(to time.Duration)
	SetGain(g player.Gain)
	SetVolume(v float64)
	SetFade(f float64)
	SetEqualizer(g model.Gains)
	Levels() (player.Levels, bool)
}

// Options are what a Playback starts with.
type Options struct {
	Sound Sound
	// SaveSound is told of each change of the sound.
	SaveSound func(Sound)
	// Session is where the queue is kept between runs of the app.
	Session Session
	// Post runs a function on the main thread.
	Post func(func())
	// Streams finds where online songs play from. Without it only songs on
	// this computer play.
	Streams Streams
	// Station finds more songs of a station.
	Station Station
}

// Streams finds where songs from online sources play from.
type Streams interface {
	// Resolve finds it, off the main thread: a file in the cache, or the
	// stream's address and the headers its requests need.
	Resolve(t *model.Track) (*model.AudioStream, error)
	// Reopen returns a complete cached file or gets a fresh stream descriptor
	// without changing playback prefetch or starting another cache download.
	Reopen(t *model.Track) (*model.AudioStream, error)
	// Ready is what Resolve would give at once, if it knows already.
	Ready(t *model.Track) (*model.AudioStream, bool)
}

// Playback is the queue and the song playing. It is used on the main thread.
//
// What changes many times a second, the position and the volume, has signals
// of its own, for views to bind just the part that shows them.
type Playback struct {
	engine    Engine
	saveSound func(Sound)
	saver     *saver
	post      func(func())
	streams   Streams

	queue     queue
	file      uint64 // ID of the file the engine plays
	lastFile  uint64 // the last ID given to one
	loaded    bool   // whether the engine still has the song, as it has not ended
	scrubbing bool
	seeking   *ui.Signal[bool]
	wentBack  bool
	left      int // how often the music source was left for another

	// A song that cannot be played is passed over, unless the user chose that
	// very one.
	chosen   bool
	failures int // in a row

	// Recovery belongs to one logical listen, not a queue entry or a URL.
	retried   bool
	reopening bool
	resumeAt  time.Duration

	armed   armed
	sleep   sleepTimer
	station station
	// listening hears what plays, for those who keep a history of it.
	listening listening

	current   *ui.Signal[*model.Track]
	upNext    *ui.Signal[[]Entry]
	origin    *ui.Signal[model.Origin]
	shuffle   *ui.Signal[bool]
	repeat    *ui.Signal[Repeat]
	playing   *ui.Signal[bool]
	position  *ui.Signal[time.Duration]
	duration  *ui.Signal[time.Duration]
	volume    *ui.Signal[float64]
	muted     *ui.Signal[bool]
	gain      *ui.Signal[model.GainMode]
	equalizer *ui.Signal[model.Equalizer]
	failed    *ui.Signal[Failure]
}

// Failure is a song that could not be played. Count tells one failure from
// the next of the same song.
type Failure struct {
	Track *model.Track
	Count int
	Gone  bool // its file is no longer there
	Err   error
}

// New returns a playback of what the last session left, paused.
func New(e Engine, o Options) *Playback {
	p := &Playback{
		engine:    e,
		saveSound: o.SaveSound,
		saver:     &saver{session: o.Session},
		post:      o.Post,
		streams:   o.Streams,
		station:   station{more: o.Station},
		listening: listening{now: time.Now},
		sleep:     sleepTimer{now: time.Now, state: ui.NewSignal(Sleep{})},
		current:   ui.NewSignal[*model.Track](nil),
		upNext:    ui.NewSignalFunc([]Entry(nil), sameEntries),
		origin:    ui.NewSignal(model.Origin{}),
		shuffle:   ui.NewSignal(false),
		repeat:    ui.NewSignal(RepeatAll),
		playing:   ui.NewSignal(false),
		seeking:   ui.NewSignal(false),
		position:  ui.NewSignal(time.Duration(0)),
		duration:  ui.NewSignal(time.Duration(0)),
		volume:    ui.NewSignal(o.Sound.Volume),
		muted:     ui.NewSignal(o.Sound.Muted),
		gain:      ui.NewSignal(o.Sound.Gain),
		equalizer: ui.NewSignal(o.Sound.Equalizer),
		failed:    ui.NewSignal(Failure{}),
	}
	e.SetVolume(p.audible())
	e.SetEqualizer(o.Sound.Equalizer.Gains())
	p.restore()
	return p
}

// Close saves what is not saved yet, as the app quits.
func (p *Playback) Close() {
	p.reopening = false
	p.stopSleepTimer()
	p.listening.stop()
	p.saver.flush()
}

// Current is the song playing or paused, nil with an empty queue.
func (p *Playback) Current() ui.Reader[*model.Track] { return p.current }

// WentBack tells whether the current song came by Previous.
func (p *Playback) WentBack() bool { return p.wentBack }

// Playing tells whether a song plays rather than waits.
func (p *Playback) Playing() ui.Reader[bool] { return p.playing }

// Position is how far into the song it is, or where a drag holds it.
func (p *Playback) Position() ui.Reader[time.Duration] { return p.position }

// Duration is how long the song is, zero while unknown.
func (p *Playback) Duration() ui.Reader[time.Duration] { return p.duration }

// Failed is the last song that could not be played.
func (p *Playback) Failed() ui.Reader[Failure] { return p.failed }

// Toggle pauses, or goes on. A song that ended plays again.
func (p *Playback) Toggle() {
	switch {
	case p.queue.empty():
	case !p.loaded:
		p.failures = 0
		p.load(p.position.Peek())
	default:
		p.setPlaying(!p.playing.Peek())
		p.engine.SetPaused(!p.playing.Peek())
		p.topUp()
	}
}

// SetCurrentPlaying resumes or pauses the selected song, without toggling
// or choosing one. A failed attempt to reload it must not start a different song.
func (p *Playback) SetCurrentPlaying(on bool) {
	if p.queue.empty() || p.playing.Peek() == on {
		return
	}
	if !p.loaded && on {
		p.chosen = true
	}
	p.Toggle()
}

// Next plays the next song of the queue. After the last one it starts over,
// or stops when nothing repeats. A station waits for more songs instead.
func (p *Playback) Next() {
	if p.queue.empty() {
		return
	}
	p.failures = 0
	if p.stall() {
		return
	}
	if i, ok := p.queue.next(p.repeat.Peek() != RepeatOff); ok {
		p.start(i, false)
		return
	}
	if p.loaded {
		p.engine.SetPaused(true)
		p.Seek(0)
	}
	p.listening.finish()
	p.rest()
}

// Previous goes back to the start of the song, or to the one before when it
// has just started.
func (p *Playback) Previous() {
	if p.queue.empty() {
		return
	}
	p.failures = 0
	switch {
	case p.queue.index > 0 && p.position.Peek() <= restartAfter:
		p.start(p.queue.index-1, true)
	case !p.loaded:
		p.start(p.queue.index, false)
	default:
		p.Seek(0)
		p.setPlaying(true)
		p.engine.SetPaused(false)
	}
}

// MediaProgress returns a decoder sample for this load only. Engines without
// a clock continue to use the ordinary position signal.
func (p *Playback) MediaProgress() (player.Progress, bool) {
	source, ok := p.engine.(interface{ Progress() player.Progress })
	if !ok || !p.loaded || p.seeking.Peek() || p.reopening {
		return player.Progress{}, false
	}
	v := source.Progress()
	if v.ID != p.file {
		return player.Progress{ID: p.file}, true
	}
	return v, true
}

// Seeking reports a drag or seek still awaiting an engine position.
func (p *Playback) Seeking() ui.Reader[bool] { return p.seeking }

// Seek goes to a time of the song.
func (p *Playback) Seek(to time.Duration) {
	p.scrubbing = false
	p.seeking.Set(true)
	p.position.Set(p.clamp(to))
	if p.reopening {
		p.resumeAt = p.position.Peek()
	}
	p.savePlace()
	p.tellState(true)
	if p.loaded {
		// Even a short explicit seek is not time spent listening.
		p.listening.last = p.position.Peek()
	}
	if p.loaded && !p.reopening {
		p.engine.Seek(p.position.Peek())
		p.arm()
	}
}

// Scrub shows another position while the user drags to it. The song plays on
// where it is until Seek.
func (p *Playback) Scrub(to time.Duration) {
	p.scrubbing = true
	p.seeking.Set(true)
	p.position.Set(p.clamp(to))
}

// Handle takes an event of the engine.
func (p *Playback) Handle(e player.Event) {
	if e.Kind == player.EventAdvanced && p.loaded {
		p.advanced(e.ID)
		return
	}
	if e.ID != p.file || !p.loaded {
		return // of a song that was skipped since
	}
	switch e.Kind {
	case player.EventPosition:
		// Positions queued before release may arrive after Seek. Only a
		// settled sample from the current load can end the pending seek.
		if !p.scrubbing && p.seeking.Peek() {
			if source, ok := p.engine.(interface{ Progress() player.Progress }); ok {
				v := source.Progress()
				if v.ID != e.ID || v.At.IsZero() || v.Position != e.Time {
					return
				}
			}
		}
		p.failures = 0
		if !p.scrubbing {
			p.position.Set(p.clamp(e.Time))
			p.seeking.Set(false)
			p.savePlace()
			p.listening.at(p.current.Peek(), e.Time, p.playing.Peek())
		}
		p.arm()
	case player.EventDuration:
		// What the engine reads beats the tag, which can be wrong.
		if e.Time > 0 {
			p.duration.Set(e.Time)
			p.arm()
		}
	case player.EventEnded:
		p.ended()
	case player.EventFailed:
		renew := errors.Is(e.Err, model.ErrStreamExpired)
		if (renew || errors.Is(e.Err, player.ErrStreamInterrupted) && e.Time > 0) && online(p.current.Peek()) && !p.retried && p.streams != nil {
			p.recoverStream(e.Time)
		} else {
			p.fail(e.Err)
		}
	}
}

// ended goes on after a song played to its end.
func (p *Playback) ended() {
	p.loaded = false
	p.listening.finish()
	next, more := p.queue.next(p.repeat.Peek() != RepeatOff)
	switch {
	case p.sleep.state.Peek().AfterSong:
		p.CancelSleep()
		if more {
			p.show(next, false)
		}
		p.halt() // a song taken back too late would play on
		p.rest()
	case p.repeat.Peek() == RepeatOne:
		p.start(p.queue.index, false)
	case more:
		p.start(next, false)
	case p.stall():
		p.halt()
	default:
		p.halt()
		p.rest()
	}
}

// fail tells of the song that cannot be played, and goes on to the next one
// unless all the queue is like that.
func (p *Playback) fail(err error) {
	t := p.current.Peek()
	log.Printf("playback: %s: %v", t.ID, err)
	f := Failure{Track: t, Count: p.failed.Peek().Count + 1, Gone: !online(t) && errors.Is(err, fs.ErrNotExist), Err: err}
	p.failed.Set(f)
	if p.retried {
		// A retry is not a new queue selection. On exhaustion, stay on the
		// song and keep the last position available for a manual retry.
		p.halt()
		p.setPlaying(false)
		p.savePlace()
		return
	}
	p.failures++
	next, more := p.queue.next(p.repeat.Peek() != RepeatOff)
	giveUp := !p.playing.Peek() || p.chosen || p.failures >= len(p.queue.entries)
	if !giveUp && !more && p.stall() {
		p.halt()
		return
	}
	if giveUp || !more {
		p.halt() // the engine would go on with the armed song
		p.rest()
		return
	}
	p.start(next, false)
}

// start plays the entry at an index from its beginning.
func (p *Playback) start(index int, back bool) {
	p.loaded, p.armed, p.chosen = false, armed{}, false
	p.station.stalled = false
	p.listening.finish()
	p.show(index, back)
	p.load(0)
}

// load has the engine play the current song.
func (p *Playback) load(from time.Duration) {
	p.retried, p.reopening = false, false
	t := p.queue.current().Track
	f, ready := p.newFile(t)
	p.seeking.Set(false)
	p.file, p.loaded, p.scrubbing = f.ID, true, false
	if ready {
		p.engine.Load(f, from, false)
	} else if p.streams == nil {
		p.engine.Stop()
		p.post(func() {
			if p.file == f.ID && p.loaded {
				p.fail(errNoStreams)
			}
		})
	} else {
		p.engine.Stop() // the song before must not play on while this one is found
		go func() {
			st, err := p.streams.Resolve(t)
			p.post(func() {
				if p.file != f.ID || !p.loaded {
					return // skipped meanwhile
				}
				if errors.Is(err, model.ErrStreamExpired) && !p.retried {
					p.recoverStream(from)
					return
				}
				if err != nil {
					p.fail(err)
					return
				}
				f.Path, f.Headers, f.ExpiresAt = st.Path(), st.Headers, st.ExpiresAt
				p.engine.Load(f, from, !p.playing.Peek())
				p.tellState(true)
			})
		}()
	}
	p.setPlaying(true)
	p.tellState(ready)
	p.topUp()
}

var errNoStreams = errors.New("playback: no online source to play from")

// online reports whether a song plays from an online source.
func online(t *model.Track) bool { return t.Source != "" && t.Source != model.SourceLocal }

// newFile is a song for the engine. It reports false when where it plays
// from is still to be found, which only an online song may be.
func (p *Playback) newFile(t *model.Track) (player.File, bool) {
	p.lastFile++
	f := player.File{ID: p.lastFile, Path: t.ID, Gain: p.gainOf()}
	if !online(t) {
		return f, true
	}
	if p.streams == nil {
		return f, false
	}
	st, ok := p.streams.Ready(t)
	if !ok {
		return f, false
	}
	f.Path, f.Headers, f.ExpiresAt = st.Path(), st.Headers, st.ExpiresAt
	return f, ok
}

// show makes the entry at an index the current one, at its beginning. back
// tells that the user went there by Previous.
func (p *Playback) show(index int, back bool) {
	p.queue.index = index
	t := p.queue.current().Track
	p.wentBack = back
	p.scrubbing = false
	p.seeking.Set(false)
	p.position.Set(0)
	p.duration.Set(t.Duration)
	p.current.Set(t)
	p.tellState(false)
	p.queueMoved()
}

// halt takes the song from the engine.
func (p *Playback) halt() {
	p.listening.finish()
	p.loaded, p.reopening, p.armed = false, false, armed{}
	p.engine.Stop()
}

// rest waits at the beginning of the current song.
func (p *Playback) rest() {
	p.scrubbing = false
	p.seeking.Set(false)
	p.position.Set(0)
	p.setPlaying(false)
	p.savePlace()
}

func (p *Playback) setPlaying(playing bool) {
	p.playing.Set(playing)
	p.arm()
	p.tellState(false)
}

func (p *Playback) clamp(t time.Duration) time.Duration {
	if d := p.duration.Peek(); d > 0 {
		t = min(t, d)
	}
	return max(t, 0)
}
