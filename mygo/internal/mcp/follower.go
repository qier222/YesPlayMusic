package mcp

import "sync"

// Follower has an HTTPServer follow the settings in the background. Stopping
// the server waits for the requests being answered, and those wait for the main
// thread: it must not be the one that stops it.
type Follower struct {
	*HTTPServer

	mu      sync.Mutex
	want    *Config // to be applied next
	working bool
	closed  bool
}

// NewFollower returns a Follower of m.
func NewFollower(m *HTTPServer) *Follower { return &Follower{HTTPServer: m} }

// Sessions is the number of clients connected.
func (f *Follower) Sessions() int { return f.Core.Sessions() }

// Apply follows a setup, the last one asked for; Changed tells when. What it
// allows and its token hold from now on.
func (f *Follower) Apply(c Config) {
	f.Core.Configure(c)
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return
	}
	f.want = &c
	if !f.working {
		f.working = true
		go f.follow()
	}
}

func (f *Follower) follow() {
	for {
		f.mu.Lock()
		c := f.want
		f.want = nil
		if c == nil || f.closed {
			f.working = false
			f.mu.Unlock()
			return
		}
		f.mu.Unlock()
		f.HTTPServer.Apply(*c)
		f.mu.Lock()
		closed := f.closed
		f.mu.Unlock()
		if closed { // while it started
			f.stopWithin(0)
		}
	}
}

// Close ends the server as the app quits, without waiting.
func (f *Follower) Close() {
	f.mu.Lock()
	f.closed = true
	f.mu.Unlock()
	f.stopWithin(0)
}
