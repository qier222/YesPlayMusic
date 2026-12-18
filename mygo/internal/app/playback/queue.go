package playback

import (
	"math/rand/v2"
	"slices"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// Repeat says what follows the end of a song.
type Repeat string

const (
	RepeatOff Repeat = "off"
	RepeatAll Repeat = "all"
	RepeatOne Repeat = "one"
)

// Entry is a place in the queue. The same song may be in it more than once,
// with another ID each time.
type Entry struct {
	ID    uint64
	Track *model.Track
}

// queue is the songs to play and which of them is the current one. It plays
// nothing itself.
type queue struct {
	entries []Entry
	index   int // of the current one, 0 in an empty queue
	// original is the order from before the songs were shuffled, nil while
	// they are not. It holds songs that are no longer in the queue too.
	original []Entry
	lastID   uint64
}

func (q *queue) empty() bool { return len(q.entries) == 0 }

// current is the entry at the index. There must be one.
func (q *queue) current() Entry { return q.entries[q.index] }

// next is the index after the current one. It reports false at the end,
// unless the queue starts over.
func (q *queue) next(wrap bool) (int, bool) {
	switch {
	case q.index+1 < len(q.entries):
		return q.index + 1, true
	case wrap && !q.empty():
		return 0, true
	}
	return 0, false
}

func (q *queue) entry(t *model.Track) Entry {
	q.lastID++
	return Entry{ID: q.lastID, Track: t}
}

// replace takes other songs, the one at index as the current one.
func (q *queue) replace(tracks []*model.Track, index int) {
	q.entries = make([]Entry, len(tracks))
	for i, t := range tracks {
		q.entries[i] = q.entry(t)
	}
	q.index = min(max(index, 0), max(len(tracks)-1, 0))
	q.original = nil
}

// shuffle mixes the songs after the current one.
func (q *queue) shuffle() {
	q.original = slices.Clone(q.entries)
	rest := q.entries[min(q.index+1, len(q.entries)):]
	rand.Shuffle(len(rest), func(i, j int) { rest[i], rest[j] = rest[j], rest[i] })
}

// shuffleAll mixes all songs and starts with any of them.
func (q *queue) shuffleAll() {
	original := slices.Clone(q.entries)
	rand.Shuffle(len(q.entries), func(i, j int) { q.entries[i], q.entries[j] = q.entries[j], q.entries[i] })
	q.index, q.original = 0, original
}

// unshuffle brings back the order from before. Songs added since come after
// it.
func (q *queue) unshuffle() {
	if q.empty() {
		q.original = nil
		return
	}
	current := q.current().ID
	left := make(map[uint64]bool, len(q.entries))
	for _, e := range q.entries {
		left[e.ID] = true
	}
	var ordered []Entry
	for _, e := range slices.Concat(q.original, q.entries) {
		if left[e.ID] {
			ordered = append(ordered, e)
			delete(left, e.ID)
		}
	}
	q.entries, q.original = ordered, nil
	q.index = q.find(current)
}

// insert puts a song right after the current one.
func (q *queue) insert(t *model.Track) int {
	at := min(q.index+1, len(q.entries))
	q.entries = slices.Insert(q.entries, at, q.entry(t))
	return at
}

func (q *queue) add(tracks []*model.Track) {
	for _, t := range tracks {
		q.entries = append(q.entries, q.entry(t))
	}
}

// remove takes the entry at i away. Of the current one, the next becomes
// current, or the one before at the end.
func (q *queue) remove(i int) {
	q.entries = slices.Delete(q.entries, i, i+1)
	if i < q.index || q.index == len(q.entries) {
		q.index = max(q.index-1, 0)
	}
}

// move takes the entry at from to the place to, as counted without it.
func (q *queue) move(from, to int) {
	current := q.current().ID
	e := q.entries[from]
	q.entries = slices.Insert(slices.Delete(q.entries, from, from+1), to, e)
	q.index = q.find(current)
}

// find is the index of the entry with an ID, -1 without one.
func (q *queue) find(id uint64) int {
	return slices.IndexFunc(q.entries, func(e Entry) bool { return e.ID == id })
}

// findTrack is the index of a song, -1 when it is not in the queue.
func (q *queue) findTrack(t *model.Track) int {
	return slices.IndexFunc(q.entries, func(e Entry) bool { return e.Track.Key() == t.Key() })
}
