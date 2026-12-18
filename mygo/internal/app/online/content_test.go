package online

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/plugin"
)

func TestSavingAnAlbumReadsItAgain(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "s")
	files := map[string]string{
		"plugin.json": `{"id":"s","name":"S","version":"1.0.0","main":"index.js"}`,
		"index.js": `export function saveAlbum({ id, on }) {
  if (id === "bad") throw Object.assign(new Error("no"), { code: "unavailable" });
  return null;
}`,
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s, err := plugin.StartSource(dir, plugin.SourceOptions{DataRoot: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	d := &Data{Dir: t.TempDir()}
	keep(t, d, "s@guest/zh-CN/album/1", "s@guest/zh-CN/album/bad")
	done := make(chan error, 1)
	c := &Content{Data: d, Plugin: func(string) *plugin.Source { return s }, Post: func(f func()) { f() }}

	c.SaveAlbum("s", "bad", true, func(err error) { done <- err })
	if err := <-done; err == nil {
		t.Error("a failed save was told as done")
	}
	if !kept(d, "s@guest/zh-CN/album/bad") {
		t.Error("a failed save dropped the album")
	}
	c.SaveAlbum("s", "1", true, func(err error) { done <- err })
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if kept(d, "s@guest/zh-CN/album/1") {
		t.Error("the album saved is still kept as it was")
	}
}
