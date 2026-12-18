package playback

import (
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// Songs are the songs of a page, to play one after the other.
type Songs struct {
	Tracks []*model.Track
	Origin model.Origin
}

// UpNext are the songs after the current one. The slice is not to be changed.
func (p *Playback) UpNext() ui.Reader[[]Entry] { return p.upNext }

// Origin is where the songs of the queue come from.
func (p *Playback) Origin() ui.Reader[model.Origin] { return p.origin }

// Queued reports whether a song is in the queue.
func (p *Playback) Queued(t *model.Track) bool { return p.queue.findTrack(t) >= 0 }

// Shuffle tells whether the songs play in a random order.
func (p *Playback) Shuffle() ui.Reader[bool] { return p.shuffle }

// Repeat says what follows the last song.
func (p *Playback) Repeat() ui.Reader[Repeat] { return p.repeat }

// Play replaces the queue and plays its song at index. The songs after it are
// shuffled when the user has that on.
func (p *Playback) Play(s Songs, index int) {
	tracks, index := playable(s.Tracks, index)
	if len(tracks) == 0 {
		return
	}
	p.queue.replace(tracks, index)
	if p.shuffle.Peek() {
		p.queue.shuffle()
	}
	p.startQueue(s.Origin)
}

// PlayInOrder replaces the queue, turns shuffling off and plays the first
// song.
func (p *Playback) PlayInOrder(s Songs) {
	p.shuffle.Set(false)
	p.Play(s, 0)
}

// PlayShuffled replaces the queue, turns shuffling on and plays any song.
func (p *Playback) PlayShuffled(s Songs) {
	tracks, _ := playable(s.Tracks, 0)
	if len(tracks) == 0 {
		return
	}
	p.shuffle.Set(true)
	p.queue.replace(tracks, 0)
	p.queue.shuffleAll()
	p.startQueue(s.Origin)
}

// playable leaves out the songs their source can't play, and gives the place
// of the one at index, or of the next that plays.
func playable(tracks []*model.Track, index int) ([]*model.Track, int) {
	if !slices.ContainsFunc(tracks, func(t *model.Track) bool { return t.Unavailable }) {
		return tracks, index
	}
	var out []*model.Track
	at := -1
	for i, t := range tracks {
		if t.Unavailable {
			continue
		}
		if at < 0 && i >= index {
			at = len(out)
		}
		out = append(out, t)
	}
	return out, max(at, 0)
}

func (p *Playback) startQueue(origin model.Origin) {
	p.origin.Set(origin)
	p.failures = 0
	p.saveQueue()
	p.start(p.queue.index, false)
}

// PlayTrack plays a song of the queue, which gets it after the current one if
// it is not there yet.
func (p *Playback) PlayTrack(t *model.Track) {
	i := p.queue.findTrack(t)
	if i < 0 {
		i = p.queue.insert(t)
		p.saveQueue()
	}
	p.jump(i)
}

// PlayEntry plays the entry of the queue with an ID.
func (p *Playback) PlayEntry(id uint64) {
	if i := p.queue.find(id); i >= 0 {
		p.jump(i)
	}
}

func (p *Playback) jump(index int) {
	p.failures = 0
	p.start(index, false)
	p.chosen = true
}

// PlayNext puts a song right after the current one.
func (p *Playback) PlayNext(t *model.Track) {
	p.edit(func() { p.queue.insert(t) })
}

// Enqueue puts songs at the end of the queue.
func (p *Playback) Enqueue(tracks ...*model.Track) {
	p.edit(func() { p.queue.add(tracks) })
}

// Remove takes an entry out of the queue. In place of the current one the
// next plays, or waits if that one did.
func (p *Playback) Remove(id uint64) {
	i := p.queue.find(id)
	switch {
	case i < 0:
	case len(p.queue.entries) == 1:
		p.Clear()
	case i != p.queue.index:
		p.edit(func() { p.queue.remove(i) })
	default:
		p.queue.remove(i)
		p.saveQueue()
		p.failures = 0
		if p.playing.Peek() {
			p.start(p.queue.index, false)
			return
		}
		p.halt()
		p.show(p.queue.index, false)
	}
}

// Move puts an entry that is up next before another one, or at the end when
// before is 0.
func (p *Playback) Move(id, before uint64) {
	from, to := p.queue.find(id), p.queue.find(before)
	if before == 0 {
		to = len(p.queue.entries)
	}
	if from <= p.queue.index || to <= p.queue.index {
		return
	}
	if from < to {
		to-- // its own place goes first
	}
	p.edit(func() { p.queue.move(from, to) })
}

// Clear stops and empties the queue.
func (p *Playback) Clear() {
	p.halt()
	p.queue.replace(nil, 0)
	p.origin.Set(model.Origin{})
	p.position.Set(0)
	p.duration.Set(0)
	p.setPlaying(false)
	p.current.Set(nil)
	p.tellState(false)
	p.queueMoved()
	p.saveQueue()
	p.saver.flush() // or the songs would be back if the app ended right now
}

// Leave clears the queue as another music source is chosen. What was still
// being found to play does not play anymore: see Staying.
func (p *Playback) Leave() {
	p.left++
	p.Clear()
}

// Staying returns a function that reports whether the music source is still
// the one of now, for who finds songs first and plays them later.
func (p *Playback) Staying() func() bool {
	left := p.left
	return func() bool { return p.left == left }
}

// ToggleShuffle mixes the songs up next, or brings back their order.
func (p *Playback) ToggleShuffle() {
	on := !p.shuffle.Peek()
	p.shuffle.Set(on)
	p.edit(func() {
		if on {
			p.queue.shuffle()
		} else {
			p.queue.unshuffle()
		}
	})
}

// CycleRepeat goes from repeating nothing to all, to one song, and back.
func (p *Playback) CycleRepeat() {
	next := map[Repeat]Repeat{RepeatOff: RepeatAll, RepeatAll: RepeatOne, RepeatOne: RepeatOff}
	p.repeat.Set(next[p.repeat.Peek()])
	p.arm()
	p.savePlace()
}

// edit changes the queue around the current song, which plays on.
func (p *Playback) edit(change func()) {
	wasEmpty := p.queue.empty()
	change()
	if wasEmpty && !p.queue.empty() {
		p.show(0, false)
	}
	p.queueMoved()
	p.saveQueue()
}

// queueMoved tells what is up next, after the queue or the place in it
// changed.
func (p *Playback) queueMoved() {
	if p.queue.empty() {
		p.upNext.Set(nil)
	} else {
		p.upNext.Set(slices.Clone(p.queue.entries[p.queue.index+1:]))
	}
	p.arm()
	p.savePlace()
}

func sameEntries(a, b []Entry) bool { return slices.Equal(a, b) }
