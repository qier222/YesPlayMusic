package mcp

import (
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

// waiting is a follower whose server answers a request only when let go, as a
// tool waits for the main thread.
func waiting(t *testing.T) (f *Follower, c Config, let chan struct{}, answered chan error) {
	t.Helper()
	entered := make(chan struct{})
	let, answered = make(chan struct{}), make(chan error, 1)
	core := NewServer(NewRegistry(testTools()), canAll{}, "1")
	f = NewFollower(&HTTPServer{Core: core})
	t.Cleanup(f.Close)
	c = Defaults()
	c.Enabled, c.Port, c.RequireAuth = true, freePort(t), false
	f.Apply(c.Normalized())
	until(t, "it runs", f.Running)
	f.HTTPServer.mu.Lock()
	srv := f.srv
	f.HTTPServer.mu.Unlock()
	was := srv.Handler
	srv.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			close(entered)
			<-let
		}
		was.ServeHTTP(w, r)
	})
	go func() {
		resp, err := http.Post("http://127.0.0.1:"+itoa(c.Port)+"/mcp", "application/json", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
		if err == nil {
			resp.Body.Close()
		}
		answered <- err
	}()
	<-entered
	return f, c, let, answered
}

func until(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); !ok(); time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("waited in vain until %s", what)
		}
	}
}

func quickly(t *testing.T, what string, fn func()) {
	t.Helper()
	start := time.Now()
	fn()
	if d := time.Since(start); d > 300*time.Millisecond {
		t.Errorf("%s held the main thread for %v", what, d)
	}
}

// The main thread goes on at once as the server moves or stops, so the request
// that waits for it is answered.
func TestChangingTheServerDoesNotWaitForARequest(t *testing.T) {
	f, c, let, answered := waiting(t)
	old := c.Port
	c.Port = freePort(t)
	quickly(t, "moving the server", func() { f.Apply(c.Normalized()) })
	close(let) // the main thread gets to it
	if err := <-answered; err != nil {
		t.Errorf("the request was cut off: %v", err)
	}
	until(t, "it is at the new port", func() bool {
		resp, err := http.Get("http://127.0.0.1:" + itoa(c.Port) + "/health")
		if err != nil {
			return false
		}
		resp.Body.Close()
		return resp.StatusCode == http.StatusOK
	})
	until(t, "the old port is free", func() bool {
		ln, err := net.Listen("tcp", "127.0.0.1:"+itoa(old))
		if err == nil {
			ln.Close()
		}
		return err == nil
	})
	// The last of several changes holds.
	for range 5 {
		c.Enabled = !c.Enabled
		f.Apply(c)
	}
	until(t, "it stops", func() bool { return !f.Running() })
}

func TestQuittingDoesNotWaitForARequest(t *testing.T) {
	f, c, let, _ := waiting(t)
	defer close(let)
	quickly(t, "quitting", f.Close)
	f.Apply(c)
	time.Sleep(20 * time.Millisecond)
	if f.Running() {
		t.Error("it started again")
	}
}
