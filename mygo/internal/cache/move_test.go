package cache

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMovedCachesKeepInTheNewFolder(t *testing.T) {
	from, to := t.TempDir(), t.TempDir()
	c := NewColors(from)
	c.SetDir(to)
	if err := c.Save(map[string]uint32{"a": 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(to, "cover_colors.json")); err != nil {
		t.Error("colors not in the new folder")
	}
	a := NewAudio(from)
	a.SetDir(to)
	if a.dir() != filepath.Join(to, "audio") {
		t.Errorf("audio in %q", a.dir())
	}
	th := NewThumbs(from)
	th.SetDir(to)
	if th.thumbDir() != filepath.Join(to, "thumbs") || th.imageDir() != filepath.Join(to, "images") {
		t.Errorf("thumbs in %q, %q", th.thumbDir(), th.imageDir())
	}
}
