package playback

import (
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// The rules of Last.fm for when a song was listened to.
const (
	// heardAtLeast is how long a song has to be to count.
	heardAtLeast = 30 * time.Second
	// heardAtMost counts however long the song is; half of a shorter one does.
	heardAtMost = 4 * time.Minute
	// heardStep is the most the position moves by playing between two of its
	// events. More is a seek, whose time nobody heard.
	heardStep = 2 * time.Second
	// stateDelay is how long the state has to stay before it is told, so that
	// of songs skipped fast only the last one is.
	stateDelay = 300 * time.Millisecond
)

// Reports hear what is listened to. They are called on the main thread, and
// each song of the queue is told once, however the user seeks in it.
type Reports struct {
	// Started is told of a song that started to play.
	Started func(t *model.Track)
	// Heard is told of a song that was listened to long enough to count:
	// when it started, and how much was heard until now.
	Heard func(t *model.Track, started time.Time, played time.Duration)
	// Ended is told once when this play ends, even below the Heard threshold.
	Ended func(t *model.Track, started time.Time, played time.Duration)
	// State is told of another song, of playing and pausing, and of seeks. The
	// song is nil with an empty queue.
	State func(t *model.Track, playing bool, position time.Duration)
	// Wanted tells whether anyone hears State now.
	Wanted func() bool
}

// listening notes how much of the current song was heard.
type listening struct {
	reports Reports
	now     func() time.Time

	track   *model.Track
	started time.Time // zero until it plays
	last    time.Duration
	heard   time.Duration
	done    bool // whether Heard was told

	pending *time.Timer // the State to come, nil without one
	sent    toldState
}

// toldState is what State was last told, the position aside.
type toldState struct {
	any     bool
	song    string
	playing bool
}

// Report has r hear what is listened to from now on.
func (p *Playback) Report(r Reports) { p.listening.reports = r }

// enough is how much of a song of length d has to be heard, false when it
// never counts.
func enough(d time.Duration) (time.Duration, bool) {
	return min(d/2, heardAtMost), d >= heardAtLeast
}

// at notes where the song is, as the engine tells it.
func (l *listening) at(t *model.Track, at time.Duration, playing bool) {
	if l.track == nil || l.track.Key() != t.Key() {
		l.track, l.started, l.last, l.heard, l.done = t, time.Time{}, at, 0, false
	}
	step := at - l.last
	l.last = at
	if !playing {
		return
	}
	if l.started.IsZero() {
		l.started = l.now()
		if l.reports.Started != nil {
			l.reports.Started(t)
		}
	}
	if step > 0 && step <= heardStep {
		l.heard += step
	}
	if need, counts := enough(t.Duration); counts && !l.done && l.heard >= need {
		l.done = true
		if l.reports.Heard != nil {
			l.reports.Heard(t, l.started, l.heard)
		}
	}
}

// finish ends this play before the player moves to the next (possibly the
// same song). A selected song that never started has no listen to report.
func (l *listening) finish() {
	t, started, heard := l.track, l.started, l.heard
	l.track, l.started = nil, time.Time{}
	if t != nil && !started.IsZero() && l.reports.Ended != nil {
		l.reports.Ended(t, started, heard)
	}
}

// tellState tells the state in a moment, if it is another than the one told
// last or fresh: a song that opened, or a seek.
func (p *Playback) tellState(fresh bool) {
	l := &p.listening
	if l.reports.State == nil || l.reports.Wanted != nil && !l.reports.Wanted() {
		return
	}
	if fresh {
		l.sent = toldState{}
	}
	if l.pending != nil {
		l.pending.Stop()
	}
	var due *time.Timer
	due = time.AfterFunc(stateDelay, func() {
		p.post(func() {
			if l.pending != due {
				return // changed again meanwhile
			}
			l.pending = nil
			now := toldState{any: true}
			t := p.current.Peek()
			if t != nil {
				now.song, now.playing = t.Key(), p.playing.Peek()
			}
			if now == l.sent {
				return
			}
			l.sent = now
			l.reports.State(t, now.playing, p.position.Peek())
		})
	})
	l.pending = due
}

func (l *listening) stop() {
	if l.pending != nil {
		l.pending.Stop()
		l.pending = nil
	}
}
