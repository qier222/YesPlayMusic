package cache

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// foundSongs makes n songs as another cache holds them, the last played first.
func foundSongs(t *testing.T, n int) []Found {
	dir := t.TempDir()
	out := make([]Found, n)
	for i := range out {
		f := Found{Key: fmt.Sprintf("s@guest/%d", i), File: filepath.Join(dir, fmt.Sprintf("%d.mp3", i)),
			Played: time.Now().Add(-time.Duration(i+1) * time.Hour).Truncate(time.Second)}
		f.Meta = map[string]any{"at": float64(time.Now().Add(-time.Hour).UnixMilli()), "type": "mp3", "quality": "hq", "bitRate": 320.0, "gain": -6.5}
		put(t, f.File, 1000, time.Duration(i+1)*time.Hour)
		f.Size = 1000
		out[i] = f
	}
	return out
}

func TestFlutterSongsAreAdopted(t *testing.T) {
	songs := foundSongs(t, 3)
	songs[2].Meta["at"] = float64(time.Now().Add(-31 * 24 * time.Hour).UnixMilli())
	before, _ := os.Stat(songs[0].File)
	a := NewAudio(t.TempDir())
	n, done := a.Adopt(t.Context(), songs)
	if n != 2 || !done {
		t.Fatal(n, done)
	}
	if a.Has(songs[2].Key) {
		t.Error("a song past its time came")
	}
	st, ok := a.Get(songs[0].Key)
	if !ok || st.Type != "mp3" || st.Quality != "hq" || st.Gain != -6.5 || st.Size != 1000 {
		t.Fatalf("%+v, %v", st, ok)
	}
	// Playing it touches this file, not Flutter's: they are two.
	u, _ := url.Parse(st.URL)
	here, err := os.Stat(filepath.FromSlash(u.Path))
	after, _ := os.Stat(songs[0].File)
	if err != nil || os.SameFile(here, after) || !after.ModTime().Equal(before.ModTime()) {
		t.Errorf("%v; same file %v; Flutter's is of %v, was %v", err, os.SameFile(here, after), after.ModTime(), before.ModTime())
	}
	// The other keeps when it was played, for the trim.
	u2, _ := a.get(songs[1].Key, false)
	p, _ := url.Parse(u2.URL)
	if there, _ := os.Stat(filepath.FromSlash(p.Path)); there.ModTime().Sub(songs[1].Played).Abs() > 2*time.Second {
		t.Errorf("played %v, want %v", there.ModTime(), songs[1].Played)
	}
	if n, done := a.Adopt(t.Context(), songs); n != 0 || !done {
		t.Errorf("again: %d, %v", n, done)
	}
}

func TestAdoptingStopsAtTheLimitAndAsTheAppQuits(t *testing.T) {
	songs := foundSongs(t, 10)
	a := NewAudio(t.TempDir())
	a.MaxBytes = 5000
	if n, done := a.Adopt(t.Context(), songs); n == 0 || n > 4 || !done || !a.Has(songs[0].Key) {
		t.Errorf("%d songs of 1000 bytes into 5000, done %v", n, done)
	}
	ctx, quit := context.WithCancel(t.Context())
	quit()
	b := NewAudio(t.TempDir())
	if n, done := b.Adopt(ctx, songs); n != 0 || done {
		t.Errorf("after the end: %d, %v", n, done)
	}
	if n, done := b.Adopt(t.Context(), songs); n != 10 || !done {
		t.Errorf("the next start: %d, %v", n, done)
	}
}

// What is cleared, or invalidated, while songs are adopted stays so.
func TestAdoptingHeedsAnInvalidation(t *testing.T) {
	a := NewAudio(t.TempDir())
	songs := foundSongs(t, 2)
	a.dropped = []func(string) bool{}
	a.Invalidate("s@guest/0")
	if came, err := a.adopt(t.Context(), songs[0]); came || err != errDropped {
		t.Errorf("invalidated: %v, %v", came, err)
	}
	if came, err := a.adopt(t.Context(), songs[1]); !came || err != nil {
		t.Errorf("another: %v, %v", came, err)
	}
	if err := a.Clear(); err != nil {
		t.Fatal(err)
	}
	if came, _ := a.adopt(t.Context(), songs[1]); came || a.Size() > 0 {
		t.Error("came after the cache was cleared")
	}
}

// The app plays, downloads, trims and clears while songs are adopted.
func TestAdoptingWhilePlaying(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(make([]byte, 1000)) }))
	defer srv.Close()
	songs := foundSongs(t, 60)
	a := NewAudio(t.TempDir())
	var all sync.WaitGroup
	all.Go(func() { a.Adopt(t.Context(), songs) })
	for i := range 4 {
		all.Go(func() {
			for j := i; j < len(songs); j += 4 {
				if err := a.Cache(songs[j].Key, &model.AudioStream{URL: srv.URL + "/x.mp3", Type: "mp3"}); err != nil {
					t.Error(err)
				}
				if _, ok := a.Get(songs[j].Key); !ok {
					t.Errorf("%s is not there", songs[j].Key)
				}
			}
		})
	}
	all.Go(func() {
		for range 5 {
			a.Trim()
		}
	})
	all.Wait()
	for _, s := range songs {
		if st, ok := a.Get(s.Key); !ok {
			t.Errorf("%s is gone", s.Key)
		} else if u, _ := url.Parse(st.URL); u == nil {
			t.Error("no file")
		} else if info, err := os.Stat(filepath.FromSlash(u.Path)); err != nil || info.Size() != 1000 {
			t.Errorf("%s: %v", s.Key, err)
		}
	}
	if left, _ := filepath.Glob(filepath.Join(a.Dir, "*", "*.tmp")); len(left) > 0 {
		t.Errorf("left %v", left)
	}
}
