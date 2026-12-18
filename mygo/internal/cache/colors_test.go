package cache

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestColors(t *testing.T) {
	dir := t.TempDir()
	c := NewColors(dir)
	if got := c.Load(); len(got) != 0 {
		t.Fatalf("a new file has %v", got)
	}
	if err := c.Save(map[string]uint32{"/a.jpg": 0xff102030}); err != nil {
		t.Fatal(err)
	}
	if got := NewColors(dir).Load(); got["/a.jpg"] != 0xff102030 || len(got) != 1 {
		t.Fatalf("read back %v", got)
	}
	file := filepath.Join(dir, "cover_colors.json")
	// Of another version, as one before the colors were sampled as Flutter does.
	other := fmt.Sprintf(`{"v":%d,"entries":{"/a.jpg":1}}`, colorsVersion-1)
	for _, bad := range []string{other, `{`} {
		if err := os.WriteFile(file, []byte(bad), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := c.Load(); len(got) != 0 {
			t.Errorf("%s gives %v", bad, got)
		}
	}
}
