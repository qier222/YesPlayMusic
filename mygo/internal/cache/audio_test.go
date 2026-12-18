package cache

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

type audioServer struct {
	*httptest.Server
	hits        atomic.Int32
	mu          sync.Mutex
	headers     http.Header
	status      int
	contentType string
	hold        chan struct{}
}

var payload = []byte(strings.Repeat("a", 4096))

func newAudioServer(t *testing.T) *audioServer {
	s := &audioServer{status: http.StatusOK, contentType: "audio/mpeg"}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.hits.Add(1)
		s.mu.Lock()
		s.headers = r.Header.Clone()
		hold, status, ct := s.hold, s.status, s.contentType
		s.mu.Unlock()
		if hold != nil {
			select {
			case <-hold:
			case <-r.Context().Done():
				return
			}
		}
		w.Header().Set("Content-Type", ct)
		w.WriteHeader(status)
		_, _ = w.Write(payload)
	}))
	t.Cleanup(s.Close)
	return s
}

// clock is a time the test moves on, which a trim in the background reads.
type clock struct {
	mu sync.Mutex
	t  time.Time
}

func newClock() *clock { return &clock{t: time.Now()} }

func (c *clock) now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.t }

func (c *clock) add(d time.Duration) { c.mu.Lock(); c.t = c.t.Add(d); c.mu.Unlock() }

func newAudio(t *testing.T, dir string, c *clock, max int64) *Audio {
	return &Audio{Dir: dir, MaxBytes: max, TTL: 30 * 24 * time.Hour, IdleTimeout: 2 * time.Second, Now: c.now}
}

func TestCacheableStreams(t *testing.T) {
	for _, c := range []struct {
		s    model.AudioStream
		want bool
	}{
		{model.AudioStream{URL: "https://cdn.example.com/1.mp3", Type: "mp3"}, true},
		{model.AudioStream{URL: "file:///tmp/a.flac", Type: "flac"}, false},
		{model.AudioStream{URL: "https://cdn.example.com/a.m3u8", Type: "hls"}, false},
		{model.AudioStream{URL: "https://cdn.example.com/a.mpd"}, false},
	} {
		if got := Cacheable(&c.s); got != c.want {
			t.Errorf("%s: %v", c.s.URL, got)
		}
	}
}

func TestAudioIsKeptAcrossRuns(t *testing.T) {
	srv, dir, c := newAudioServer(t), t.TempDir(), newClock()
	a1 := newAudio(t, dir, c, 1<<30)
	if _, ok := a1.Get("demo@u1/song1"); ok {
		t.Fatal("found before kept")
	}
	remote := &model.AudioStream{URL: srv.URL + "/song1.mp3", Type: "mp3", Quality: "high", BitRate: 320000, Size: len(payload),
		Peak: 0.95, Gain: -2.5, Headers: map[string]string{"Referer": "https://music.example.com", "X-Token": "abc"}}
	if err := a1.Cache("demo@u1/song1", remote); err != nil {
		t.Fatal(err)
	}
	if srv.hits.Load() != 1 || srv.headers.Get("Referer") != "https://music.example.com" || srv.headers.Get("X-Token") != "abc" {
		t.Errorf("hits %d, headers %v", srv.hits.Load(), srv.headers)
	}
	a2 := newAudio(t, dir, c, 1<<30)
	got, ok := a2.Get("demo@u1/song1")
	if !ok {
		t.Fatal("not kept")
	}
	if !strings.HasPrefix(got.URL, "file://") || !strings.HasSuffix(got.URL, ".mp3") || got.Type != "mp3" || got.Quality != "high" ||
		got.BitRate != 320000 || got.Size != len(payload) || got.Peak != 0.95 || got.Gain != -2.5 || len(got.Headers) != 0 {
		t.Errorf("got %+v", got)
	}
	u, _ := url.Parse(got.URL)
	if b, _ := os.ReadFile(filepath.FromSlash(u.Path)); string(b) != string(payload) {
		t.Error("file differs")
	}
	if srv.hits.Load() != 1 {
		t.Error("fetched again")
	}
}

func TestAudioExpiresAfterAMonth(t *testing.T) {
	srv, c := newAudioServer(t), newClock()
	a := newAudio(t, t.TempDir(), c, 1<<30)
	_ = a.Cache("demo@u1/s1", &model.AudioStream{URL: srv.URL + "/s1.flac", Type: "flac"})
	c.add(29 * 24 * time.Hour)
	before, ok := a.Get("demo@u1/s1")
	if !ok {
		t.Fatal("gone within the month")
	}
	u, _ := url.Parse(before.URL)
	c.add(2 * 24 * time.Hour)
	if _, ok := a.Get("demo@u1/s1"); ok {
		t.Error("kept past the month")
	}
	if _, err := os.Stat(filepath.FromSlash(u.Path)); err == nil {
		t.Error("file stayed")
	}
	if a.Size() != 0 {
		t.Errorf("size %d", a.Size())
	}
}

func TestOneDownloadForTwoAsks(t *testing.T) {
	srv, c := newAudioServer(t), newClock()
	a := newAudio(t, t.TempDir(), c, 1<<30)
	srv.hold = make(chan struct{})
	s := &model.AudioStream{URL: srv.URL + "/dup.mp3", Type: "mp3"}
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() { defer wg.Done(); _ = a.Cache("src@a/dup", s) }()
	}
	time.Sleep(50 * time.Millisecond)
	close(srv.hold)
	wg.Wait()
	if srv.hits.Load() != 1 {
		t.Errorf("hits %d", srv.hits.Load())
	}
	if _, ok := a.Get("src@a/dup"); !ok {
		t.Error("not kept")
	}
}

func TestErrorsAndPagesAreNotKept(t *testing.T) {
	srv, c := newAudioServer(t), newClock()
	a := newAudio(t, t.TempDir(), c, 1<<30)
	srv.status = http.StatusForbidden
	_ = a.Cache("src@a/err", &model.AudioStream{URL: srv.URL + "/err.mp3", Type: "mp3"})
	if _, ok := a.Get("src@a/err"); ok {
		t.Error("kept an error")
	}
	srv.status, srv.contentType = http.StatusOK, "text/html; charset=utf-8"
	_ = a.Cache("src@a/html", &model.AudioStream{URL: srv.URL + "/html.mp3", Type: "mp3"})
	if _, ok := a.Get("src@a/html"); ok {
		t.Error("kept a page")
	}
	if a.Size() != 0 {
		t.Errorf("size %d", a.Size())
	}
}

func audioOf(t *testing.T, a *Audio, key string) string {
	s, ok := a.Get(key)
	if !ok {
		t.Fatalf("no %s", key)
	}
	u, _ := url.Parse(s.URL)
	return filepath.FromSlash(u.Path)
}

func TestTrimGoesByAgeThenByPlay(t *testing.T) {
	srv, c := newAudioServer(t), newClock()
	a := newAudio(t, t.TempDir(), c, 10000)
	for i, k := range []string{"0", "1", "2", "3"} {
		_ = a.Cache("src@a/"+k, &model.AudioStream{URL: srv.URL + "/" + k + ".mp3", Type: "mp3"})
		old := time.Date(2000, 1, 1, 0, i, 0, 0, time.UTC)
		_ = os.Chtimes(audioOf(t, a, "src@a/"+k), old, old)
	}
	a.Trim()
	if a.Size() > 10000 {
		t.Errorf("size %d", a.Size())
	}
	// Get touched them: their order is that of the Gets, 0 first.
	if _, ok := a.Get("src@a/0"); ok {
		t.Error("the one played longest ago stayed")
	}
	if _, ok := a.Get("src@a/3"); !ok {
		t.Error("the one played last went")
	}
	c.add(31 * 24 * time.Hour)
	a.Trim()
	if a.Size() != 0 {
		t.Errorf("expired songs stayed: %d", a.Size())
	}
}

func TestTrimKeepsFreshOrphans(t *testing.T) {
	c := newClock()
	dir := t.TempDir()
	a := newAudio(t, dir, c, 1<<30)
	_ = os.MkdirAll(filepath.Join(dir, "ab"), 0o755)
	orphan := filepath.Join(dir, "ab", "new.mp3")
	_ = os.WriteFile(orphan, []byte{1, 2, 3}, 0o644)
	a.Trim()
	if _, err := os.Stat(orphan); err != nil {
		t.Fatal("a fresh orphan went")
	}
	old := time.Now().Add(-2 * time.Minute)
	_ = os.Chtimes(orphan, old, old)
	a.Trim()
	if _, err := os.Stat(orphan); err == nil {
		t.Error("an old orphan stayed")
	}
}

func TestTrimSparesWhatWasJustWritten(t *testing.T) {
	srv, c := newAudioServer(t), newClock()
	a := newAudio(t, t.TempDir(), c, 5000)
	_ = a.Cache("src@a/old", &model.AudioStream{URL: srv.URL + "/o.mp3", Type: "mp3"})
	old := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	_ = os.Chtimes(audioOf(t, a, "src@a/old"), old, old)
	for _, k := range []string{"new1", "new2"} {
		_ = a.Cache("src@a/"+k, &model.AudioStream{URL: srv.URL + "/" + k + ".mp3", Type: "mp3"})
	}
	a.Trim()
	if _, ok := a.Get("src@a/old"); ok {
		t.Error("old stayed")
	}
	for _, k := range []string{"new1", "new2"} {
		if _, ok := a.Get("src@a/" + k); !ok {
			t.Errorf("%s went", k)
		}
	}
}

func TestInvalidateAndClear(t *testing.T) {
	srv, c := newAudioServer(t), newClock()
	a := newAudio(t, t.TempDir(), c, 1<<30)
	for _, k := range []string{"a@1/1", "a@2/1", "b@1/1"} {
		_ = a.Cache(k, &model.AudioStream{URL: srv.URL + "/x.mp3", Type: "mp3"})
	}
	a.Invalidate("a@")
	if _, ok := a.Get("a@1/1"); ok {
		t.Error("a@1/1 stayed")
	}
	if _, ok := a.Get("a@2/1"); ok {
		t.Error("a@2/1 stayed")
	}
	if _, ok := a.Get("b@1/1"); !ok {
		t.Error("b@1/1 went")
	}
	_ = a.Clear()
	if _, ok := a.Get("b@1/1"); ok || a.Size() != 0 {
		t.Error("clear left songs")
	}
}

func TestAStalledServerIsGivenUp(t *testing.T) {
	srv, c := newAudioServer(t), newClock()
	a := newAudio(t, t.TempDir(), c, 1<<30)
	a.IdleTimeout = 200 * time.Millisecond
	remote := &model.AudioStream{URL: srv.URL + "/stall.mp3", Type: "mp3"}
	srv.hold = make(chan struct{})
	start := time.Now()
	if err := a.Cache("k", remote); err == nil {
		t.Error("no error for a stalled server")
	}
	if time.Since(start) > 3*time.Second {
		t.Error("waited too long")
	}
	if _, ok := a.Get("k"); ok {
		t.Error("kept a part")
	}
	close(srv.hold)
	srv.mu.Lock()
	srv.hold = nil
	srv.mu.Unlock()
	if err := a.Cache("k", remote); err != nil {
		t.Fatal(err)
	}
	if _, ok := a.Get("k"); !ok || srv.hits.Load() != 2 {
		t.Errorf("hits %d", srv.hits.Load())
	}
}

func TestTheSecondAskLearnsTheDownloadFailed(t *testing.T) {
	srv, c := newAudioServer(t), newClock()
	a := newAudio(t, t.TempDir(), c, 1<<30)
	srv.hold = make(chan struct{})
	srv.status = http.StatusInternalServerError
	s := &model.AudioStream{URL: srv.URL + "/bad.mp3", Type: "mp3"}
	errs := make(chan error, 2)
	for range 2 {
		go func() { errs <- a.Cache("src@a/bad", s) }()
	}
	time.Sleep(50 * time.Millisecond)
	close(srv.hold)
	for range 2 {
		if err := <-errs; err == nil {
			t.Error("an ask was told a failed download went well")
		}
	}
}

func TestAnInvalidationDuringADownloadWins(t *testing.T) {
	srv, c := newAudioServer(t), newClock()
	a := newAudio(t, t.TempDir(), c, 1<<30)
	srv.hold = make(chan struct{})
	s := &model.AudioStream{URL: srv.URL + "/x.mp3", Type: "mp3"}
	done := make(chan error, 1)
	go func() { done <- a.Cache("src@a/x", s) }()
	time.Sleep(50 * time.Millisecond)
	a.Invalidate("src@")
	close(srv.hold)
	<-done
	if _, ok := a.Get("src@a/x"); ok {
		t.Error("a song invalidated while it downloaded was kept")
	}
}

func TestASongOverTheCapIsNotKept(t *testing.T) {
	srv, c := newAudioServer(t), newClock()
	a := newAudio(t, t.TempDir(), c, int64(len(payload)/2))
	if err := a.Cache("src@a/big", &model.AudioStream{URL: srv.URL + "/big.mp3", Type: "mp3"}); err == nil {
		t.Error("a song larger than the whole cache was downloaded")
	}
	if _, ok := a.Get("src@a/big"); ok {
		t.Error("kept")
	}
}
