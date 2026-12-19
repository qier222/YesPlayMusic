package playback

import (
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/player"
)

// armBefore is how long before the end of a song the engine gets the next
// one, for no gap between them.
const armBefore = 30 * time.Second

// armed is the song that the engine plays by itself after the current one.
// It is zero without one.
type armed struct {
	entry uint64
	file  player.File
}

// arm gives the engine the next song when it is time, and takes back one that
// is no longer next.
func (p *Playback) arm() {
	if p.scrubbing {
		return // the position is not where the song is
	}
	want, ok := p.follower()
	// A preloaded URL might still be valid now but unusable when the next
	// track actually starts. Let the normal resolver fetch it at hand-off.
	usable := func(f player.File) bool {
		if f.ExpiresAt.IsZero() {
			return true
		}
		left := max(0, p.duration.Peek()-p.position.Peek())
		return time.Now().Add(left).Before(f.ExpiresAt)
	}
	if ok && p.armed.entry == want.ID && p.armed.file.Gain == p.gainOf() && usable(p.armed.file) {
		return
	}
	p.disarm()
	if ok {
		// An online song whose stream is not found yet is armed on a later
		// try, or plays after a short gap.
		f, ready := p.newFile(want.Track)
		if !ready || !usable(f) {
			return
		}
		p.armed = armed{entry: want.ID, file: f}
		p.engine.Queue(p.armed.file)
	}
}

func (p *Playback) disarm() {
	if p.armed.entry != 0 {
		p.armed = armed{}
		p.engine.Unqueue()
	}
}

// follower is the entry to play after the current one without a gap. It
// reports false when it is too early, or when something else is to happen at
// the end of the song.
func (p *Playback) follower() (Entry, bool) {
	left := p.duration.Peek() - p.position.Peek()
	if !p.loaded || p.reopening || !p.playing.Peek() || p.duration.Peek() == 0 || left > armBefore ||
		p.repeat.Peek() == RepeatOne || p.sleep.state.Peek().AfterSong {
		return Entry{}, false
	}
	i, ok := p.queue.next(p.repeat.Peek() == RepeatAll)
	if !ok || i == p.queue.index {
		return Entry{}, false
	}
	return p.queue.entries[i], true
}

// advanced notices that the engine went on to the armed song.
func (p *Playback) advanced(file uint64) {
	if file < p.file {
		return // something else was loaded since
	}
	next := p.armed
	i := p.queue.find(next.entry)
	if next.file.ID != file || i < 0 {
		// It was taken back just too late. The right song takes its place.
		p.ended()
		return
	}
	p.file, p.armed, p.chosen = file, armed{}, false
	p.retried, p.reopening = false, false
	p.listening.again()
	p.show(i, false)
	p.tellState(true)
	p.topUp()
}
