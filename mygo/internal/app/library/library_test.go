package library

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	files "github.com/qier222/YesPlayMusic/mygo/internal/library"
)

func TestOpenShowsTheNewestFirst(t *testing.T) {
	music, data := t.TempDir(), t.TempDir()
	for i, name := range []string{"old.mp3", "new.mp3"} {
		path := filepath.Join(music, name)
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		added := time.Date(2020+i, 1, 1, 0, 0, 0, 0, time.UTC)
		if err := os.Chtimes(path, added, added); err != nil {
			t.Fatal(err)
		}
	}
	main := make(chan func(), 10)
	l := New(files.New(data, data), func(fn func()) { main <- fn })
	defer l.Close()
	l.Open([]string{music}, false)
	for l.Scanning().Peek() {
		select {
		case fn := <-main:
			fn()
		case <-time.After(5 * time.Second):
			t.Fatal("the scan never ended")
		}
	}
	if l.Scans().Peek() != 1 {
		t.Errorf("%d scans told", l.Scans().Peek())
	}
	tracks := l.Tracks().Peek()
	if len(tracks) != 2 || tracks[0].Title != "new" || tracks[1].Title != "old" {
		t.Errorf("got %d tracks in the wrong order", len(tracks))
	}
}
