package playback

import "github.com/qier222/YesPlayMusic/mygo/internal/model"

// Station finds more songs of the station a queue plays, to go on from the
// song with the ID seed, and gives them to done on the main thread.
type Station func(station model.Origin, seed string, done func([]*model.Track, error))

// station is the state of the queue of a station, which has no end.
type station struct {
	more    Station
	asking  bool // for the next songs
	stalled bool // at the last song, waiting for them
}

// Station is the station playing, if the queue is one's.
func (p *Playback) Station() (model.Origin, bool) {
	o := p.origin.Get()
	return o, o.Kind == model.FromStation
}

// PlayStation plays the songs of a station, which more of it follow.
func (p *Playback) PlayStation(o model.Origin, tracks []*model.Track) {
	o.Kind = model.FromStation
	p.Play(Songs{Tracks: tracks, Origin: o}, 0)
}

// topUp gets a station's next songs when the last ones are near.
func (p *Playback) topUp() {
	o := p.origin.Peek()
	if o.Kind != model.FromStation || p.station.more == nil || p.station.asking ||
		p.queue.empty() || p.queue.index < len(p.queue.entries)-2 {
		return
	}
	p.station.asking = true
	last := p.queue.entries[len(p.queue.entries)-1].Track
	seed := ""
	if last.Source == o.Source {
		seed = last.ID
	}
	p.station.more(o, seed, func(tracks []*model.Track, _ error) {
		p.station.asking = false
		if p.origin.Peek() != o {
			p.topUp() // another station waits for its songs
			return
		}
		p.toppedUp(tracks)
	})
}

// toppedUp adds the songs found that are not in the queue yet, and goes on to
// them when it waited for them.
func (p *Playback) toppedUp(tracks []*model.Track) {
	have := map[string]bool{}
	for _, e := range p.queue.entries {
		have[e.Track.Key()] = true
	}
	var fresh []*model.Track
	for _, t := range tracks {
		if !have[t.Key()] {
			have[t.Key()] = true
			fresh = append(fresh, t)
		}
	}
	stalled := p.station.stalled
	p.station.stalled = false
	if len(fresh) > 0 {
		p.Enqueue(fresh...)
	}
	switch {
	case !stalled:
	case len(fresh) > 0:
		p.start(p.queue.index+1, false)
	case p.loaded:
		p.setPlaying(false)
		p.engine.SetPaused(true)
	default:
		p.rest()
	}
}

// stall reports whether a station is at its last song, with nothing to play
// after it until more are found. It then goes on as they are.
func (p *Playback) stall() bool {
	if p.origin.Peek().Kind != model.FromStation || p.station.more == nil ||
		p.repeat.Peek() != RepeatOff || p.queue.index+1 < len(p.queue.entries) {
		return false
	}
	p.station.stalled = true
	p.topUp()
	return true
}

// Skip takes a song out of the queue, going on to the next one when it plays.
// At the last of a station it stays until there is another.
func (p *Playback) Skip(t *model.Track) {
	i := p.queue.findTrack(t)
	if i < 0 {
		return
	}
	if i == p.queue.index {
		p.Next()
		if p.queue.index == i {
			return
		}
	}
	p.edit(func() { p.queue.remove(i) })
}
