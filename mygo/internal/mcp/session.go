package mcp

import (
	"encoding/json"
	"sync"
	"time"
)

// Session is one client's, from its initialize on: the tools it unlocked,
// and the channels it hears notifications on.
type Session struct {
	ID string

	mu          sync.Mutex
	initialized bool
	lastSeen    time.Time
	categories  map[string]bool
	tools       map[string]bool
	streams     map[chan string]bool
}

func newSession(id string, now time.Time) *Session {
	return &Session{ID: id, lastSeen: now, categories: map[string]bool{}, tools: map[string]bool{}, streams: map[chan string]bool{}}
}

func (s *Session) unlocked(t *Tool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.categories[t.Category] || s.tools[t.Name]
}

func (s *Session) unlock(category string, whole bool, tools []*Tool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	changed := false
	if category != "" && whole && !s.categories[category] {
		s.categories[category] = true
		changed = true
	}
	for _, t := range tools {
		if !s.tools[t.Name] {
			s.tools[t.Name] = true
			changed = true
		}
	}
	return changed
}

// Attach opens a channel of server-sent events for the session, with what
// closes it.
func (s *Session) Attach() (<-chan string, func()) {
	ch := make(chan string, 16)
	s.mu.Lock()
	s.streams[ch] = true
	s.mu.Unlock()
	return ch, func() { s.detach(ch) }
}

func (s *Session) detach(ch chan string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.streams[ch] {
		delete(s.streams, ch)
		close(ch)
	}
}

// Streams is how many channels hear the session.
func (s *Session) Streams() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.streams)
}

// Notify sends a notification to the session's channels.
func (s *Session) Notify(method string) {
	b, _ := json.Marshal(Notification(method))
	s.broadcast("event: message\ndata: " + string(b) + "\n\n")
}

// KeepAlive sends a comment, which finds the channels that went away.
func (s *Session) KeepAlive() { s.broadcast(": ping\n\n") }

func (s *Session) broadcast(payload string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for ch := range s.streams {
		select {
		case ch <- payload:
		default:
			// A channel that doesn't keep up is dropped, as a write that
			// times out is in Flutter.
			delete(s.streams, ch)
			close(ch)
		}
	}
}

func (s *Session) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for ch := range s.streams {
		delete(s.streams, ch)
		close(ch)
	}
}

func (s *Session) seen(now time.Time) {
	s.mu.Lock()
	s.lastSeen = now
	s.mu.Unlock()
}
