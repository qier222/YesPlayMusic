package online

import (
	"github.com/qier222/YesPlayMusic/mygo/internal/cache"
	"path/filepath"
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

func TestLocalKeepsTheDrive(t *testing.T) {
	for link, want := range map[string]string{
		"file:///C:/cache/a%20b.mp3": "C:/cache/a b.mp3",
		"file:///home/a.mp3":         "/home/a.mp3",
		"https://e.test/a.mp3?b=c":   "https://e.test/a.mp3?b=c",
	} {
		if got := filepath.ToSlash(local(&model.AudioStream{URL: link})); got != want {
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
	path, headers, err := s.Reopen(tr)
	if err != nil || path != "https://media.test/renewed" || headers["Referer"] != "example" || calls != 1 || s.playing != "new" {
		t.Fatal(path, headers, err, calls, s.playing)
	}
}
