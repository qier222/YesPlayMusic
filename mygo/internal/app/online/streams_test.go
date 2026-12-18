package online

import (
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
