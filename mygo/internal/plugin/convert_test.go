package plugin

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

func TestImagesThePluginWroteBecomeFiles(t *testing.T) {
	file := filepath.Join(t.TempDir(), "Application Support", "封面 1.png")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	uri := model.FileURL(file)
	image, set := imageOf(obj{"imageUrl": uri, "images": obj{"small": uri, "large": "https://example.com/a%20b.jpg"}})
	for _, p := range []string{image, set.Small} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("%q: %v", p, err)
		}
	}
	if set.Large != "https://example.com/a%20b.jpg" {
		t.Errorf("a web address changed: %q", set.Large)
	}
	if c := choices([]any{obj{"title": "x", "images": []any{uri, 3, ""}}}); len(c[0].Images) != 1 || c[0].Images[0] != file {
		t.Errorf("choices: %+v", c)
	}
}
