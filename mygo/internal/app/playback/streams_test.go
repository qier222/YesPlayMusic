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
	mu          sync.Mutex
	gate        chan struct{}
	ready       map[string]bool
	asked       []string
	failing     string
	expiresAt   time.Time
	failExpired bool
}

func (s *streams) Resolve(t *model.Track) (*model.AudioStream, error) {
	s.mu.Lock()
	s.asked = append(s.asked, t.ID)
	s.mu.Unlock()
	<-s.gate
	if s.failExpired {
		return nil, model.ErrStreamExpired
	}
	if t.ID == s.failing {
		return nil, errors.New("gone")
	}
	return &model.AudioStream{URL: "stream://" + t.ID, Headers: map[string]string{"X-Song": t.ID}}, nil
}

func (s *streams) Reopen(t *model.Track) (*model.AudioStream, error) {
	return s.Resolve(t)
}

func (s *streams) Ready(t *model.Track) (*model.AudioStream, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ready[t.ID] {
		return &model.AudioStream{ExpiresAt: s.expiresAt, URL: "stream://" + t.ID, Headers: map[string]string{"X-Song": t.ID}}, true
	}
	return nil, false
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

func TestInterruptedStreamResumesOnceWithoutMovingQueue(t *testing.T) {
	o := startOnline(t)
	o.src.ready["a"] = true
	o.src.ready["b"] = true
	o.Play(onlineSongs("a", "b"), 0)
	original := o.file
	o.Handle(player.Event{Kind: player.EventPosition, ID: original, Time: 42 * time.Second})
	armed := o.engine.queued
	o.Handle(player.Event{Kind: player.EventFailed, ID: original, Time: 42 * time.Second, Err: player.ErrStreamInterrupted})
	if !o.reopening || !o.retried || o.file == original {
		t.Fatal("didn't start a distinct recovery")
	}
	o.Handle(player.Event{Kind: player.EventAdvanced, ID: armed})
	o.wantOrder("Ab")
	o.Seek(18 * time.Second)
	o.Toggle()
	close(o.src.gate)
	o.run()
	if !slices.Contains(o.engine.calls, "from 18s, paused true") {
		t.Fatal(o.engine.calls)
	}
	if o.Failed().Peek().Count != 0 || o.Playing().Peek() || len(o.src.asked) != 1 {
		t.Fatal("lost user intent or duplicate resolve")
	}
	o.Toggle()
	o.Handle(player.Event{Kind: player.EventPosition, ID: o.file, Time: 19 * time.Second})
	o.Handle(player.Event{Kind: player.EventFailed, ID: o.file, Time: 19 * time.Second, Err: player.ErrStreamInterrupted})
	o.wantOrder("Ab")
	if o.Playing().Peek() || o.Failed().Peek().Count != 1 || o.Position().Peek() != 19*time.Second || len(o.src.asked) != 1 {
		t.Fatal("second failure must stop once at the last position")
	}
}

func TestInterruptedStreamHonorsNewSongOrClose(t *testing.T) {
	for _, end := range []string{"next", "clear", "close"} {
		t.Run(end, func(t *testing.T) {
			o := startOnline(t)
			o.src.ready["a"], o.src.ready["b"] = true, true
			o.Play(onlineSongs("a", "b"), 0)
			o.Handle(player.Event{Kind: player.EventFailed, ID: o.file, Time: 3 * time.Second, Err: player.ErrStreamInterrupted})
			switch end {
			case "next":
				o.Next()
			case "clear":
				o.Clear()
			case "close":
				o.Close()
			}
			calls := slices.Clone(o.engine.calls)
			close(o.src.gate)
			o.run()
			if !slices.Equal(o.engine.calls, calls) {
				t.Fatalf("late response on %s: %v -> %v", end, calls, o.engine.calls)
			}
		})
	}
}

func TestRecoveryResolveFailureStaysOnInterruptedSong(t *testing.T) {
	for _, seek := range []time.Duration{0, 18 * time.Second} {
		t.Run(seek.String(), func(t *testing.T) {
			testRecoveryResolveFailure(t, seek)
		})
	}
}

func testRecoveryResolveFailure(t *testing.T, seek time.Duration) {
	t.Helper()
	o := startOnline(t)
	o.src.ready["a"] = true
	o.src.failing = "a"
	o.Play(onlineSongs("a", "b"), 0)
	o.Handle(player.Event{Kind: player.EventPosition, ID: o.file, Time: 8 * time.Second})
	o.Scrub(40 * time.Second)
	o.Handle(player.Event{Kind: player.EventFailed, ID: o.file, Time: 8 * time.Second, Err: player.ErrStreamInterrupted})
	want := 8 * time.Second
	if seek > 0 {
		o.Seek(seek)
		want = seek
	}
	o.Scrub(45 * time.Second)
	close(o.src.gate)
	o.run()
	o.wantOrder("Ab")
	if o.Failed().Peek().Count != 1 || o.Playing().Peek() || o.Position().Peek() != want || o.scrubbing {
		t.Fatal("did not hold the failed song at its recovery position")
	}
}

func TestNormalEndAndNonTransientFailuresDoNotRecover(t *testing.T) {
	for _, tc := range []struct {
		name  string
		event player.Event
	}{
		{"normal end", player.Event{Kind: player.EventEnded}},
		{"auth", player.Event{Kind: player.EventFailed, Err: errors.New("401 Unauthorized")}},
		{"gone", player.Event{Kind: player.EventFailed, Err: errors.New("404 Not Found")}},
		{"unknown", player.Event{Kind: player.EventFailed, Err: errors.New("loading failed")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := startOnline(t)
			o.src.ready["a"], o.src.ready["b"] = true, true
			o.Play(onlineSongs("a", "b"), 0)
			o.Handle(player.Event{Kind: player.EventPosition, ID: o.file, Time: 5 * time.Second})
			tc.event.ID = o.file
			o.Handle(tc.event)
			o.wantOrder("aB")
			if o.reopening || o.retried || len(o.src.asked) != 0 {
				t.Fatal("retried", tc.name)
			}
		})
	}
}

func TestStreamExpiredAtOpenRenewsOnceAndPreservesChoice(t *testing.T) {
	o := startOnline(t)
	o.src.ready["a"] = true
	o.Play(onlineSongs("a", "b"), 0)
	first := o.file
	o.Handle(player.Event{Kind: player.EventFailed, ID: first, Err: model.ErrStreamExpired})
	if !o.reopening {
		t.Fatal("expired stream not renewed at start")
	}
	// An error for the old ticket cannot spend another request.
	o.Handle(player.Event{Kind: player.EventFailed, ID: first, Err: model.ErrStreamExpired})
	o.Seek(2 * time.Second)
	o.Toggle()
	close(o.src.gate)
	o.run()
	if !slices.Contains(o.engine.calls, "from 2s, paused true") || len(o.src.asked) != 1 {
		t.Fatal(o.engine.calls, o.src.asked)
	}
	o.Handle(player.Event{Kind: player.EventFailed, ID: o.file, Err: model.ErrStreamExpired})
	if o.Failed().Peek().Count != 1 || len(o.src.asked) != 1 {
		t.Fatal("retried a replacement")
	}
	o.wantOrder("Ab")
}

func TestAnAlreadyExpiredPluginAnswerIsFetchedOnlyOnceMore(t *testing.T) {
	o := startOnline(t)
	o.src.failExpired = true
	o.Play(onlineSongs("a", "b"), 0)
	close(o.src.gate)
	o.run()
	o.run()
	o.wantOrder("Ab")
	if len(o.src.asked) != 2 || o.Failed().Peek().Count != 1 || o.Playing().Peek() {
		t.Fatalf("expired renewable answer: %v, %+v", o.src.asked, o.Failed().Peek())
	}
}
func TestExpiringFollowerWaitsForHandoff(t *testing.T) {
	o := startOnline(t)
	o.src.ready["a"], o.src.ready["b"] = true, true
	o.Play(onlineSongs("a", "b"), 0)
	o.src.expiresAt = time.Now().Add(time.Hour)
	id := o.file
	o.Handle(player.Event{Kind: player.EventPosition, ID: id, Time: 40 * time.Second})
	if o.armed.entry != 0 || o.engine.queued != 0 {
		t.Fatal("gave an expiring follower to the engine before handoff")
	}
	// The clock may pass the deadline while buffering, with no additional
	// position events before EOF. Ready only returns usable snapshots.
	o.src.mu.Lock()
	o.src.ready["b"] = false
	o.src.mu.Unlock()
	o.Handle(player.Event{Kind: player.EventEnded, ID: id})
	close(o.src.gate)
	o.run()
	o.wantOrder("aB")
	if !slices.Contains(o.engine.calls, "load stream://b") || !slices.Equal(o.src.asked, []string{"b"}) {
		t.Fatalf("handoff calls %v, resolutions %v", o.engine.calls, o.src.asked)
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
