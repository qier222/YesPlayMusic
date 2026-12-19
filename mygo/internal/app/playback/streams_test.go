package playback

import (
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/player"
)

// streams find online songs at stream://<id>, once let go.
type streams struct {
	mu      sync.Mutex
	gate    chan struct{}
	ready   map[string]bool
	asked   []string
	failing string
}

func (s *streams) Resolve(t *model.Track) (string, map[string]string, error) {
	s.mu.Lock()
	s.asked = append(s.asked, t.ID)
	s.mu.Unlock()
	<-s.gate
	if t.ID == s.failing {
		return "", nil, errors.New("gone")
	}
	return "stream://" + t.ID, map[string]string{"X-Song": t.ID}, nil
}

func (s *streams) Ready(t *model.Track) (string, map[string]string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ready[t.ID] {
		return "stream://" + t.ID, map[string]string{"X-Song": t.ID}, true
	}
	return "", nil, false
}

// online is a playback whose posts run when run says.
type onlineBench struct {
	*bench
	src    *streams
	mu     sync.Mutex
	posted []func()
}

func (o *onlineBench) run() {
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		o.mu.Lock()
		fns := o.posted
		o.posted = nil
		o.mu.Unlock()
		for _, fn := range fns {
			fn()
		}
		if len(fns) > 0 {
			return
		}
		time.Sleep(time.Millisecond)
	}
	o.t.Fatal("nothing was posted")
}

// until runs what is posted until the engine was told want.
func (o *onlineBench) until(want string) {
	o.t.Helper()
	for range 2000 {
		o.mu.Lock()
		fns := o.posted
		o.posted = nil
		o.mu.Unlock()
		for _, fn := range fns {
			fn()
		}
		if slices.Contains(o.engine.calls, want) {
			return
		}
		time.Sleep(time.Millisecond)
	}
	o.t.Fatalf("never %q: %q", want, o.engine.calls)
}

func startOnline(t *testing.T) *onlineBench {
	o := &onlineBench{src: &streams{gate: make(chan struct{}), ready: map[string]bool{}}}
	o.bench = &bench{t: t, engine: &recorder{}, session: &memory{}}
	o.Playback = New(o.engine, Options{
		Sound: Sound{Volume: 0.5}, SaveSound: func(Sound) {}, Session: o.session,
		Post: func(fn func()) {
			o.mu.Lock()
			o.posted = append(o.posted, fn)
			o.mu.Unlock()
		},
		Streams: o.src,
	})
	t.Cleanup(o.Close)
	return o
}

func onlineSongs(ids ...string) Songs {
	s := Songs{}
	for _, id := range ids {
		s.Tracks = append(s.Tracks, &model.Track{Source: "test.src", ID: id, Duration: time.Minute})
	}
	return s
}

func TestOnlineSongsPlayOnceFound(t *testing.T) {
	o := startOnline(t)
	o.Play(onlineSongs("a", "b"), 0)
	if slices.ContainsFunc(o.engine.calls, func(c string) bool { return len(c) > 4 && c[:4] == "load" }) {
		t.Fatalf("loaded before the stream was found: %q", o.engine.calls)
	}
	if !o.Playing().Peek() {
		t.Error("does not show as playing while the stream is found")
	}
	close(o.src.gate)
	o.run()
	if want := "load stream://a"; !slices.Contains(o.engine.calls, want) {
		t.Errorf("calls %q, want %q", o.engine.calls, want)
	}
}

func TestASongSkippedWhileFoundDoesNotPlay(t *testing.T) {
	o := startOnline(t)
	o.Play(onlineSongs("a", "b"), 0)
	o.Next()
	close(o.src.gate)
	o.until("load stream://b")
	for _, c := range o.engine.calls {
		if c == "load stream://a" {
			t.Fatalf("the skipped song loaded: %q", o.engine.calls)
		}
	}
	if !slices.Contains(o.engine.calls, "load stream://b") {
		t.Errorf("calls %q", o.engine.calls)
	}
}

func TestASongWhoseStreamFailsIsSkipped(t *testing.T) {
	o := startOnline(t)
	o.src.failing = "a"
	o.Play(onlineSongs("a", "b"), 0)
	close(o.src.gate)
	o.run()
	if o.Failed().Peek().Count != 1 {
		t.Errorf("failure not told: %+v", o.Failed().Peek())
	}
	o.until("load stream://b")
}

func TestAFoundStreamIsArmedForNoGap(t *testing.T) {
	o := startOnline(t)
	o.src.ready["a"] = true
	o.Play(onlineSongs("a", "b"), 0)
	if !slices.Contains(o.engine.calls, "load stream://a") {
		t.Fatalf("a ready stream did not load at once: %q", o.engine.calls)
	}
	o.Handle(player.Event{Kind: player.EventPosition, ID: o.engine.loaded, Time: 50 * time.Second})
	if slices.Contains(o.engine.calls, "queue stream://b") {
		t.Fatal("armed a stream not found yet")
	}
	o.src.mu.Lock()
	o.src.ready["b"] = true
	o.src.mu.Unlock()
	o.Handle(player.Event{Kind: player.EventPosition, ID: o.engine.loaded, Time: 51 * time.Second})
	if !slices.Contains(o.engine.calls, "queue stream://b") {
		t.Errorf("calls %q", o.engine.calls)
	}
}

func TestSetPlayingPausesDuringStreamResolution(t *testing.T) {
	o := startOnline(t)
	o.Play(onlineSongs("a", "b"), 0)
	o.SetCurrentPlaying(false)
	o.SetCurrentPlaying(false)
	if o.Playing().Peek() {
		t.Fatal("paused playback still shows as playing")
	}
	close(o.src.gate)
	o.run()
	if o.Playing().Peek() || !slices.Contains(o.engine.calls, "from 0s, paused true") {
		t.Fatalf("the resolved stream played while paused: %q", o.engine.calls)
	}
	o.SetCurrentPlaying(true)
	o.SetCurrentPlaying(true)
	if !slices.Contains(o.engine.calls, "paused false") || !o.Playing().Peek() {
		t.Fatal("resolved stream did not resume")
	}
}
