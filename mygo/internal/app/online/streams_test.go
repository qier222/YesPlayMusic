package online

import (
	"github.com/qier222/YesPlayMusic/mygo/internal/cache"
	"path/filepath"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

func TestLocalKeepsTheDrive(t *testing.T) {
	for link, want := range map[string]string{
		"file:///C:/cache/a%20b.mp3": "C:/cache/a b.mp3",
		"file:///home/a.mp3":         "/home/a.mp3",
		"https://e.test/a.mp3?b=c":   "https://e.test/a.mp3?b=c",
	} {
		if got := filepath.ToSlash((&model.AudioStream{URL: link}).Path()); got != want {
			t.Errorf("%s plays from %s", link, got)
		}
	}
}

func TestReopenBypassesOldLinkAndLeavesNewTracksCacheAlone(t *testing.T) {
	s := &Streams{Audio: cache.NewAudio(t.TempDir()), playing: "new", stop: func() { t.Fatal("interrupted the new track's download") }}
	tr := &model.Track{Source: "demo", ID: "a"}
	calls := 0
	s.Stream = func(source, id, q string) (*model.AudioStream, error) {
		calls++
		return &model.AudioStream{URL: "https://media.test/renewed", Headers: map[string]string{"Referer": "example"}}, nil
	}
	s.preload(s.Key(tr), &model.AudioStream{URL: "https://media.test/old"})
	st, err := s.Reopen(tr)
	if err != nil || st.Path() != "https://media.test/renewed" || st.Headers["Referer"] != "example" || calls != 1 || s.playing != "new" {
		t.Fatal(st, err, calls, s.playing)
	}
}

func TestStreamExpiryCutsShortPreloadLifetime(t *testing.T) {
	now := time.Unix(2500000000, 0)
	deadline := now.Add(time.Second)
	s := &Streams{Audio: cache.NewAudio(t.TempDir()), Now: func() time.Time { return now }}
	tr := &model.Track{Source: "fixture", ID: "a"}
	st := &model.AudioStream{URL: "https://old.test/item", Type: "hls", ExpiresAt: deadline}
	s.preload(s.Key(tr), st)
	if got, ok := s.Ready(tr); !ok || got != st {
		t.Fatal("lost unexpired preload")
	}
	now = deadline
	if _, ok := s.Ready(tr); ok {
		t.Fatal("ready returned expired ticket")
	}
	calls := 0
	s.Stream = func(source, id, q string) (*model.AudioStream, error) {
		calls++
		return &model.AudioStream{URL: "https://new.test/item", Type: "hls", ExpiresAt: now.Add(time.Minute)}, nil
	}
	got, err := s.Resolve(tr)
	if err != nil || got.URL != "https://new.test/item" || calls != 1 {
		t.Fatal(got, err, calls)
	}
	s.Stream = func(source, id, q string) (*model.AudioStream, error) { calls++; return st, nil }
	if _, err = s.Reopen(tr); err == nil || calls != 2 {
		t.Fatal("accepted expired replacement or requested it again", err, calls)
	}
}
