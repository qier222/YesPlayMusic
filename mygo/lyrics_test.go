package main

import (
	"os"
	"path/filepath"
	"testing"

	models "github.com/qier222/YesPlayMusic/mygo/internal/model"
)

func TestALibrarySongReadsTheLyricsBesideIt(t *testing.T) {
	dir := t.TempDir()
	song := filepath.Join(dir, "a.mp3")
	if err := os.WriteFile(filepath.Join(dir, "a.lrc"), []byte("[00:01.00]first line\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	asked := 0
	lyrics := lyricsFor(func(*models.Track) *models.Lyrics { asked++; return nil })
	for _, src := range []string{models.SourceLocal, ""} {
		words := lyrics(&models.Track{Source: src, ID: song})
		if words == nil || len(words.Lines) != 1 || words.Lines[0].Text != "first line" {
			t.Fatalf("source %q: %+v", src, words)
		}
	}
	lyrics(&models.Track{Source: "ypm-x", ID: "1"})
	if asked != 1 {
		t.Fatalf("online asked %d times", asked)
	}
}
