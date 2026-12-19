// Package likes knows which songs the user likes.
package likes

import (
	"maps"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// Likes are the songs liked, by their keys. They last while the app runs: a
// source keeps its own, and is asked for them.
type Likes struct {
	keys *ui.Signal[map[string]bool]
	// AllowChange checks a user request before the heart or the source is touched.
	AllowChange func(key string) bool
	// Send, when set, tells a song's source of a like, and calls done on the
	// main thread with how it went. A like that fails is taken back.
	Send func(key string, on bool, done func(error))
	// Failed tells that a like, or its end, did not reach the source.
	Failed func(on bool, err error)
	// Ask, when set, asks a source which of its songs are liked, and gives the
	// answer to done on the main thread, nil without one.
	Ask func(source string, ids []string, done func(map[string]bool))

	asked   map[string]bool // the keys a source was asked about
	sending map[string]bool // the keys whose like is on its way
}

// Check asks the sources of songs whether they are liked, once for each.
func (l *Likes) Check(songs ...*model.Track) {
	if l.Ask == nil {
		return
	}
	ids := map[string][]string{}
	for _, t := range songs {
		if t == nil || t.ID == "" || t.Source == "" || t.Source == model.SourceLocal || l.asked[t.Key()] {
			continue
		}
		l.asked[t.Key()] = true
		ids[t.Source] = append(ids[t.Source], t.ID)
	}
	for source, list := range ids {
		l.Ask(source, list, func(liked map[string]bool) { l.answered(source, list, liked) })
	}
}

func (l *Likes) answered(source string, ids []string, liked map[string]bool) {
	key := func(id string) string { return (&model.Track{Source: source, ID: id}).Key() }
	if liked == nil {
		for _, id := range ids {
			delete(l.asked, key(id)) // to ask again
		}
		return
	}
	next := maps.Clone(l.keys.Peek())
	for _, id := range ids {
		if l.sending[key(id)] {
			continue
		}
		if on, known := liked[id]; known && on {
			next[key(id)] = true
		} else if known {
			delete(next, key(id))
		}
	}
	if !maps.Equal(next, l.keys.Peek()) {
		l.keys.Set(next)
	}
}

// New returns no likes.
func New() *Likes {
	return &Likes{keys: ui.NewSignalFunc[map[string]bool](map[string]bool{}, nil), asked: map[string]bool{}, sending: map[string]bool{}}
}

// Has is whether a song is liked, and follows it.
func (l *Likes) Has(key string) bool { return l.keys.Get()[key] }

// Toggle likes a song, or no longer. While its source is still told of the
// last time, another would fight with that being taken back, and does nothing.
func (l *Likes) Toggle(key string) {
	if key == "" || l.sending[key] || (l.AllowChange != nil && !l.AllowChange(key)) {
		return
	}
	on := !l.keys.Peek()[key]
	l.set(key, on)
	if l.Send == nil {
		return
	}
	l.sending[key] = true
	l.Send(key, on, func(err error) {
		delete(l.sending, key)
		if err == nil {
			return
		}
		l.set(key, !on)
		if l.Failed != nil {
			l.Failed(on, err)
		}
	})
}

func (l *Likes) set(key string, on bool) {
	next := make(map[string]bool, len(l.keys.Peek())+1)
	for k := range l.keys.Peek() {
		next[k] = true
	}
	if on {
		next[key] = true
	} else {
		delete(next, key)
	}
	l.keys.Set(next)
}
