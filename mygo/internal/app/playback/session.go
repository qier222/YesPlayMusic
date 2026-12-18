package playback

import (
	"log"
	"slices"
	"sync"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
)

// saveDelay gathers what changes shortly after each other into one write. The
// position changes all the time, and is written once in each.
const saveDelay = time.Second

// Session keeps the queue between runs of the app, as platform.SessionFile
// does.
type Session interface {
	Load() (platform.Queue, platform.Place, error)
	SaveQueue(platform.Queue) error
	SavePlace(platform.Place) error
}

// restore brings back the last session, paused where it was.
func (p *Playback) restore() {
	saved, place, err := p.saver.session.Load()
	if err != nil {
		log.Printf("playback: %v", err)
	}
	if slices.Contains([]Repeat{RepeatOff, RepeatAll, RepeatOne}, Repeat(place.Repeat)) {
		p.repeat.Set(Repeat(place.Repeat))
	}
	p.shuffle.Set(place.Shuffle)
	if len(saved.Tracks) == 0 || slices.Contains(saved.Tracks, nil) {
		return
	}
	p.queue.replace(saved.Tracks, place.Index)
	if place.Shuffle {
		p.queue.original = reorder(p.queue.entries, saved.Unshuffled)
	}
	p.origin.Set(saved.Origin)
	p.show(p.queue.index, false)
	p.position.Set(p.clamp(place.Position))
	p.savePlace() // over the beginning of the song, which show has saved
}

// reorder takes the entries in the order of their places. It keeps them as
// they are when places do not name each once.
func reorder(entries []Entry, places []int) []Entry {
	ordered := make([]Entry, len(places))
	for i, at := range places {
		if at < 0 || at >= len(entries) {
			return slices.Clone(entries)
		}
		ordered[i] = entries[at]
	}
	seen := map[uint64]bool{}
	for _, e := range ordered {
		seen[e.ID] = true
	}
	if len(seen) != len(entries) || len(ordered) != len(entries) {
		return slices.Clone(entries)
	}
	return ordered
}

func (p *Playback) saveQueue() {
	q := &platform.Queue{Tracks: make([]*model.Track, len(p.queue.entries)), Origin: p.origin.Peek()}
	for i, e := range p.queue.entries {
		q.Tracks[i] = e.Track
	}
	if p.queue.original != nil {
		copied := p.queue
		copied.entries = slices.Clone(p.queue.entries)
		copied.unshuffle()
		places := make(map[uint64]int, len(p.queue.entries))
		for i, e := range p.queue.entries {
			places[e.ID] = i
		}
		for _, e := range copied.entries {
			q.Unshuffled = append(q.Unshuffled, places[e.ID])
		}
	}
	p.saver.save(func(s *saver) { s.queue = q })
}

func (p *Playback) savePlace() {
	place := &platform.Place{
		Index: p.queue.index, Position: p.position.Peek(),
		Shuffle: p.shuffle.Peek(), Repeat: string(p.repeat.Peek()),
	}
	p.saver.save(func(s *saver) { s.place = place })
}

// saver writes the session in the background.
type saver struct {
	session Session
	writing sync.Mutex // held for one write after the other

	mu      sync.Mutex
	queue   *platform.Queue // to be written, nil when it is
	place   *platform.Place
	pending *time.Timer // the write to come, nil without one
}

func (s *saver) save(set func(*saver)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	set(s)
	if s.pending == nil {
		s.pending = time.AfterFunc(saveDelay, s.flush)
	}
}

// flush writes what changed since the last time.
func (s *saver) flush() {
	s.writing.Lock()
	defer s.writing.Unlock()
	s.mu.Lock()
	queue, place := s.queue, s.place
	s.queue, s.place = nil, nil
	if s.pending != nil {
		s.pending.Stop()
		s.pending = nil
	}
	s.mu.Unlock()
	if queue != nil {
		logError(s.session.SaveQueue(*queue))
	}
	if place != nil {
		logError(s.session.SavePlace(*place))
	}
}

func logError(err error) {
	if err != nil {
		log.Printf("playback: %v", err)
	}
}
