package model

import (
	"net/url"
	"path/filepath"
	"testing"
)

func TestFileURL(t *testing.T) {
	for path, want := range map[string]string{
		"C:/Users/a b/晚风#1.mp3": "file:///C:/Users/a%20b/%E6%99%9A%E9%A3%8E%231.mp3",
		"/home/a/b?.mp3":        "file:///home/a/b%3F.mp3",
	} {
		got := FileURL(path)
		if got != want {
			t.Errorf("%s is %s", path, got)
		}
		u, err := url.Parse(got)
		if err != nil {
			t.Fatal(err)
		}
		if back := FilePath(u); back != filepath.FromSlash(path) {
			t.Errorf("%s comes back as %s", path, back)
		}
	}
}
