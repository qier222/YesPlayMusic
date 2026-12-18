package cache

import (
	"fmt"
	"image/color"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func put(t *testing.T, file string, bytes int, age time.Duration) string {
	t.Helper()
	_ = os.MkdirAll(filepath.Dir(file), 0o755)
	if err := os.WriteFile(file, make([]byte, bytes), 0o644); err != nil {
		t.Fatal(err)
	}
	then := time.Now().Add(-age)
	if err := os.Chtimes(file, then, then); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestTrimTakesTheLeastUsedPictures(t *testing.T) {
	dir := t.TempDir()
	s := NewSpace(NewAudio(dir), NewThumbs(dir), 1000)
	var files []string
	for i := range 20 {
		sub, name := "thumbs", fmt.Sprintf("%032x-400.jpg", i)
		if i%2 == 1 {
			sub, name = "images", fmt.Sprintf("%032x", i)
		}
		files = append(files, put(t, filepath.Join(dir, sub, name), 100, time.Duration(i+1)*time.Hour))
	}
	s.Trim()
	for i, f := range files {
		if exists(f) != (i < 9) {
			t.Errorf("picture used %d hours ago there: %v", i+1, exists(f))
		}
	}
	// No limit keeps all.
	s.limit.Store(0)
	s.Trim()
	if n := s.Thumbs.Size(); n != 900 {
		t.Errorf("%d bytes without a limit", n)
	}
}

// The songs and the pictures share the limit: the oldest of both go.
func TestTrimCountsSongsAndPicturesTogether(t *testing.T) {
	dir := t.TempDir()
	a, th := NewAudio(dir), NewThumbs(dir)
	src := put(t, filepath.Join(t.TempDir(), "x.mp3"), 500, 0)
	song := Found{Key: "s/1", File: src, Meta: map[string]any{"at": float64(time.Now().UnixMilli())}, Size: 500, Played: time.Now().Add(-2 * time.Minute)}
	if n, _ := a.Adopt(t.Context(), []Found{song}); n != 1 {
		t.Fatal("not adopted")
	}
	s := NewSpace(a, th, 1100)
	picture := put(t, filepath.Join(dir, "images", fmt.Sprintf("%032x", 1)), 600, 3*time.Hour)
	s.Trim()
	if exists(picture) || !a.Has("s/1") {
		t.Errorf("picture there %v, song there %v", exists(picture), a.Has("s/1"))
	}
}

func TestTrimLeavesWhatIsInUseOrNotOurs(t *testing.T) {
	dir := t.TempDir()
	th := NewThumbs(dir)
	s := NewSpace(NewAudio(dir), th, 1)
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	url := srv.URL + "/shown.jpg"
	local := filepath.Join(t.TempDir(), "cover.png")
	writePicture(t, local, 20, 20, color.White)

	release := th.Hold(url)
	defer th.Hold(local)()
	name, _ := thumbName(local)
	old := 48 * time.Hour
	shown := put(t, th.imageFile(url), 100, old)
	keep := []string{
		shown,
		put(t, filepath.Join(dir, "thumbs", name+"-400.jpg"), 100, old),
		put(t, filepath.Join(dir, "images", "123.tmp"), 100, time.Minute),             // being written
		put(t, filepath.Join(dir, "images", "holiday.jpg"), 100, old),                 // the user's
		put(t, filepath.Join(dir, "images", "notes.tmp"), 100, old),                   // the user's
		put(t, filepath.Join(dir, "covers", fmt.Sprintf("%032x", 7)), 100, old),       // out of a song's file
		put(t, filepath.Join(dir, "thumbs", "sub", fmt.Sprintf("%032x", 8)), 10, old), // not where we write
		put(t, filepath.Join(dir, "images", fmt.Sprintf("%032x", 9)), 100, 0),         // just written
		local,
	}
	gone := []string{
		put(t, filepath.Join(dir, "images", fmt.Sprintf("%032x", 10)), 100, old),
		put(t, filepath.Join(dir, "thumbs", "456.tmp"), 100, old), // left behind
	}
	all := th.evictable()
	// One that shows since the files were listed.
	late := srv.URL + "/late.jpg"
	defer th.Hold(late)()
	keep = append(keep, put(t, th.imageFile(late), 100, old))
	for _, k := range append(all, th.evictable()...) {
		k.remove()
	}
	s.Trim()
	for _, f := range keep {
		if !exists(f) {
			t.Errorf("%s is gone", f)
		}
	}
	for _, f := range gone {
		if exists(f) {
			t.Errorf("%s is still there", f)
		}
	}
	release()
	s.Trim()
	if exists(shown) {
		t.Error("a picture that shows no more stays")
	}
}

func TestReadingAPictureMarksItUsed(t *testing.T) {
	path, th := filepath.Join(t.TempDir(), "a.png"), NewThumbs(t.TempDir())
	writePicture(t, path, 20, 20, color.White)
	load(t, th, path, 10)
	name, _ := thumbName(path)
	file := th.file(name, size{side: 10})
	then := time.Now().Add(-48 * time.Hour)
	_ = os.Chtimes(file, then, then)
	load(t, th, path, 10)
	if st, _ := os.Stat(file); time.Since(st.ModTime()) > time.Minute {
		t.Error("still looks unused")
	}
}

func TestPicturesWrittenAreTrimmed(t *testing.T) {
	was := trimWait
	trimWait = time.Millisecond
	defer func() { trimWait = was }()
	dir := t.TempDir()
	s := NewSpace(NewAudio(dir), NewThumbs(dir), 1)
	old := put(t, filepath.Join(dir, "images", fmt.Sprintf("%032x", 1)), 100, time.Hour)
	path := filepath.Join(t.TempDir(), "a.png")
	writePicture(t, path, 20, 20, color.White)
	load(t, s.Thumbs, path, 10)
	for end := time.Now().Add(5 * time.Second); exists(old); time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the cache is not trimmed as it grows")
		}
	}
}
