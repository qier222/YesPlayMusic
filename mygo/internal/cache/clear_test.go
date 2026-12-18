package cache

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCachesMeasureAndClear(t *testing.T) {
	dir := t.TempDir()
	th, co, au := NewThumbs(dir), NewColors(dir), NewAudio(dir)
	for _, f := range []string{"thumbs/a.jpg", "images/b", "audio/x/c.mp3", "cover_colors.json"} {
		p := filepath.Join(dir, f)
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		_ = os.WriteFile(p, make([]byte, 100), 0o644)
	}
	if th.Size() != 200 || co.Size() != 100 || au.Size() != 100 {
		t.Fatalf("sizes %d %d %d", th.Size(), co.Size(), au.Size())
	}
	if th.Clear() != nil || co.Clear() != nil || au.Clear() != nil {
		t.Fatal("clear failed")
	}
	if Size(dir) != 0 || co.Clear() != nil {
		t.Fatalf("%d bytes left, or clearing nothing fails", Size(dir))
	}
}
