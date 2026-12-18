package online

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/cache"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// remote is a source whose songs stream from a test server, one download at
// a time held until let go when hold is set.
type remote struct {
	srv *httptest.Server

	mu       sync.Mutex
	streamed map[string]int
	hls      map[string]bool
	order    []string // downloads, as they start
	active   atomic.Int32
	most     atomic.Int32
	hold     chan struct{}
}

func newRemote(t *testing.T) *remote {
	r := &remote{streamed: map[string]int{}, hls: map[string]bool{}}
	r.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		n := r.active.Add(1)
		defer r.active.Add(-1)
		for {
			m := r.most.Load()
			if n <= m || r.most.CompareAndSwap(m, n) {
				break
			}
		}
		r.mu.Lock()
		r.order = append(r.order, strings.TrimPrefix(req.URL.Path, "/"))
		hold := r.hold
		r.mu.Unlock()
		if hold != nil {
			select {
			case <-hold:
			case <-req.Context().Done():
				return
			}
		}
		w.Header().Set("Content-Type", "audio/mpeg")
		_, _ = w.Write([]byte(strings.Repeat("x", 1024)))
	}))
	t.Cleanup(r.srv.Close)
	return r
}

func (r *remote) stream(source, id, _ string) (*model.AudioStream, error) {
	r.mu.Lock()
	r.streamed[id]++
	hls := r.hls[id]
	r.mu.Unlock()
	if hls {
		return &model.AudioStream{URL: r.srv.URL + "/" + id + ".m3u8", Type: "hls"}, nil
	}
	return &model.AudioStream{URL: r.srv.URL + "/" + id + ".mp3", Type: "mp3", Headers: map[string]string{"X-Id": id}}, nil
}

func (r *remote) count(id string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.streamed[id]
}

func songs(ids ...string) []*model.Track {
	var out []*model.Track
	for _, id := range ids {
		out = append(out, &model.Track{Source: "src", ID: id, Cover: "https://img/" + id})
	}
	return out
}

type rig struct {
	r       *remote
	streams *Streams
	pf      *Prefetch
	mu      sync.Mutex
	lyrics  []string
	covers  []string
}

func newRig(t *testing.T) *rig {
	PrefetchDelay = 10 * time.Millisecond
	g := &rig{r: newRemote(t)}
	g.streams = &Streams{Audio: &cache.Audio{Dir: t.TempDir(), MaxBytes: 1 << 30, TTL: time.Hour, IdleTimeout: 2 * time.Second}, Stream: g.r.stream}
	g.pf = &Prefetch{Streams: g.streams,
		Lyrics: func(t *model.Track) { g.mu.Lock(); g.lyrics = append(g.lyrics, t.ID); g.mu.Unlock() },
		Cover:  func(u string) { g.mu.Lock(); g.covers = append(g.covers, u); g.mu.Unlock() },
	}
	t.Cleanup(func() {
		g.pf.Stop()
		// A download given up still ends a little later, in the folder the
		// test removes.
		for i := range 30 {
			waitUntil(t, func() bool { return !g.streams.Audio.Downloading("src@guest/" + strconv.Itoa(i)) })
		}
	})
	return g
}

func (g *rig) cached(id string) bool {
	_, ok := g.streams.Audio.Get("src@guest/" + id)
	return ok
}

func until(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 400 {
		if ok() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("never %s", what)
}

func TestTheNextThreeDownloadOneAtATime(t *testing.T) {
	g := newRig(t)
	q := songs("a", "b", "c", "d", "e")
	g.pf.Follow(q[0], q[1:], true)
	until(t, "b, c and d cached", func() bool { return g.cached("b") && g.cached("c") && g.cached("d") })
	time.Sleep(50 * time.Millisecond)
	if g.cached("e") || g.r.count("e") != 0 {
		t.Error("went past three")
	}
	if g.r.most.Load() != 1 {
		t.Errorf("%d downloads at once", g.r.most.Load())
	}
	if got := g.r.order; !slices.Equal(got, []string{"b.mp3", "c.mp3", "d.mp3"}) {
		t.Errorf("order %q", got)
	}
}

func TestLyricsAndCoversOfTheNextFive(t *testing.T) {
	g := newRig(t)
	q := songs("a", "b", "c", "d", "e", "f", "g", "h")
	g.pf.Follow(q[0], q[1:], true)
	until(t, "five lyrics and covers", func() bool {
		g.mu.Lock()
		defer g.mu.Unlock()
		return len(g.lyrics) == 5 && len(g.covers) == 5
	})
	time.Sleep(30 * time.Millisecond)
	g.mu.Lock()
	defer g.mu.Unlock()
	slices.Sort(g.lyrics)
	if !slices.Equal(g.lyrics, []string{"b", "c", "d", "e", "f"}) || len(g.covers) != 5 {
		t.Errorf("lyrics %q, covers %q", g.lyrics, g.covers)
	}
}

func TestRemovingASongStopsItsDownload(t *testing.T) {
	g := newRig(t)
	g.r.hold = make(chan struct{})
	q := songs("a", "b", "c")
	g.pf.Follow(q[0], q[1:], true)
	until(t, "b downloading", func() bool { return g.streams.Audio.Downloading("src@guest/b") })
	g.pf.Follow(q[0], q[2:], true) // b is gone
	until(t, "b stopped", func() bool { return !g.streams.Audio.Downloading("src@guest/b") })
	if g.cached("b") {
		t.Error("b was kept")
	}
	close(g.r.hold)
	until(t, "c cached", func() bool { return g.cached("c") })
}

func TestQuickEditsAskForNothing(t *testing.T) {
	g := newRig(t)
	PrefetchDelay = 200 * time.Millisecond
	q := songs("a", "b", "c", "d")
	g.pf.Follow(q[0], q[1:], true)
	g.pf.Follow(q[1], q[2:], true)
	g.pf.Follow(q[2], q[3:], true)
	until(t, "d cached", func() bool { return g.cached("d") })
	if g.r.count("b") != 0 || g.r.count("c") != 0 {
		t.Errorf("asked for skipped songs: b %d, c %d", g.r.count("b"), g.r.count("c"))
	}
}

func TestNothingAheadWhenPaused(t *testing.T) {
	g := newRig(t)
	q := songs("a", "b")
	g.pf.Follow(q[0], q[1:], false)
	time.Sleep(60 * time.Millisecond)
	if g.r.count("b") != 0 {
		t.Error("fetched while paused")
	}
}

func TestHLSIsNotDownloadedButWhatFollowsIs(t *testing.T) {
	g := newRig(t)
	g.r.hls["h"] = true
	q := songs("a", "h", "y")
	g.pf.Follow(q[0], q[1:], true)
	until(t, "y cached", func() bool { return g.cached("y") })
	if g.cached("h") || slices.Contains(g.r.order, "h.m3u8") {
		t.Error("downloaded an HLS stream")
	}
	// Its stream was found all the same, so it plays at once.
	if _, _, ok := g.streams.Ready(q[1]); !ok {
		t.Error("the HLS stream found ahead is not ready")
	}
}

func TestAPlayingSongIsKeptAndPlaysFromTheCacheNextTime(t *testing.T) {
	g := newRig(t)
	s := songs("a")[0]
	path, headers, err := g.streams.Resolve(s)
	if err != nil || !strings.HasSuffix(path, "/a.mp3") || headers["X-Id"] != "a" {
		t.Fatalf("%q %v %v", path, headers, err)
	}
	until(t, "a cached", func() bool { return g.cached("a") })
	path, headers, ok := g.streams.Ready(s)
	if !ok || strings.HasPrefix(path, "http") || headers != nil {
		t.Errorf("not from the cache: %q %v", path, headers)
	}
	if g.r.count("a") != 1 {
		t.Errorf("asked %d times", g.r.count("a"))
	}
}

func TestAStreamFoundAheadIsUsedOnce(t *testing.T) {
	g := newRig(t)
	g.r.hls["b"] = true
	q := songs("a", "b")
	g.pf.Follow(q[0], q[1:], true)
	until(t, "b found", func() bool { return g.r.count("b") == 1 })
	until(t, "b ready", func() bool { _, _, ok := g.streams.Ready(q[1]); return ok })
	if _, _, err := g.streams.Resolve(q[1]); err != nil {
		t.Fatal(err)
	}
	if g.r.count("b") != 1 {
		t.Errorf("asked again: %d", g.r.count("b"))
	}
}

func TestASongNoLongerPlayingStopsDownloading(t *testing.T) {
	g := newRig(t)
	g.r.mu.Lock()
	g.r.hold = make(chan struct{})
	g.r.mu.Unlock()
	list := songs("1", "2", "3")
	defer func() {
		close(g.r.hold)
		waitUntil(t, func() bool { return !g.streams.Audio.Downloading("src@guest/3") })
	}()
	for _, s := range list {
		if _, _, err := g.streams.Resolve(s); err != nil {
			t.Fatal(err)
		}
	}
	waitUntil(t, func() bool { return g.streams.Audio.Downloading("src@guest/3") })
	time.Sleep(50 * time.Millisecond)
	for _, id := range []string{"1", "2"} {
		if g.streams.Audio.Downloading("src@guest/" + id) {
			t.Errorf("song %s is still downloading after skipping it", id)
		}
	}
	// The server sees a cancelled request end a little later.
	waitUntil(t, func() bool { return g.r.active.Load() <= 1 })
}

func TestLookingAheadDoesNotCountAsPlaying(t *testing.T) {
	g := newRig(t)
	q := songs("a", "b", "c")
	b, _ := g.r.stream("src", "b", "")
	if err := g.streams.Audio.Cache("src@guest/b", b); err != nil {
		t.Fatal(err)
	}
	var file string // b's, the one song kept so far
	_ = filepath.WalkDir(g.streams.Audio.Dir, func(p string, e os.DirEntry, err error) error {
		if err == nil && !e.IsDir() && strings.HasSuffix(p, ".mp3") {
			file = p
		}
		return nil
	})
	old := time.Now().Add(-48 * time.Hour)
	_ = os.Chtimes(file, old, old)
	g.pf.Follow(q[0], q[1:], true)
	until(t, "c cached", func() bool { return g.streams.Audio.Has("src@guest/c") })
	if st, err := os.Stat(file); err != nil || st.ModTime().After(old.Add(time.Minute)) {
		t.Error("looking ahead touched b as played")
	}
}
