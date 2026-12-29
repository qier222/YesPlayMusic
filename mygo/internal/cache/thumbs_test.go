package cache

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func writePicture(t *testing.T, path string, w, h int, c color.Color) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range w * h {
		img.Set(i%w, i/w, c)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func load(t *testing.T, thumbs *Thumbs, path string, side int) image.Image {
	t.Helper()
	img, err := thumbs.Load(path, side)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func TestLoadScalesTheShorterSide(t *testing.T) {
	thumbs, path := NewThumbs(t.TempDir()), filepath.Join(t.TempDir(), "cover.png")
	writePicture(t, path, 400, 200, color.White)
	for _, c := range []struct{ side, w, h int }{{50, 100, 50}, {300, 400, 200}} {
		for range 2 { // made, then kept
			if got := load(t, thumbs, path, c.side).Bounds().Size(); got != image.Pt(c.w, c.h) {
				t.Errorf("side %d: %v, want %d×%d", c.side, got, c.w, c.h)
			}
		}
	}
}

func TestLoadFollowsAChangedFile(t *testing.T) {
	thumbs, path := NewThumbs(t.TempDir()), filepath.Join(t.TempDir(), "cover.png")
	writePicture(t, path, 20, 20, color.White)
	load(t, thumbs, path, 10)
	writePicture(t, path, 20, 20, color.Black)
	if err := os.Chtimes(path, time.Time{}, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if r, _, _, _ := load(t, thumbs, path, 10).At(5, 5).RGBA(); r > 0x1000 {
		t.Error("shows the old picture")
	}
}

func TestLoadBrokenPicture(t *testing.T) {
	thumbs, path := NewThumbs(t.TempDir()), filepath.Join(t.TempDir(), "cover.png")
	if err := os.WriteFile(path, []byte("not a picture"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := thumbs.Load(path, 10); err == nil {
		t.Error("no error")
	}
}

// Colors come from a square sample of the picture, as Flutter decodes a cover
// to 48×48: a thin bright mark keeps its color, where a filter would blend it
// into what is around it.
func TestSampleKeepsThinMarks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cover.png")
	img := image.NewRGBA(image.Rect(0, 0, 480, 240))
	for y := range 240 {
		for x := range 480 {
			c := color.RGBA{200, 10, 55, 255}
			if x%40 < 10 {
				c = color.RGBA{230, 185, 10, 255}
			}
			img.Set(x, y, c)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	f.Close()
	got, err := NewThumbs(t.TempDir()).Sample(path, 48)
	if err != nil {
		t.Fatal(err)
	}
	if size := got.Bounds().Size(); size != image.Pt(48, 48) {
		t.Fatalf("the sample is %v", size)
	}
	for y := range 48 {
		for x := range 48 {
			if r, g, _, _ := got.At(x, y).RGBA(); r>>8 == 230 && g>>8 == 185 {
				return
			}
		}
	}
	t.Error("no pixel of the sample has the marks' color")
}

func TestPicturesOnTheWebAreFetchedOnce(t *testing.T) {
	var hits atomic.Int32
	img := image.NewRGBA(image.Rect(0, 0, 400, 300))
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = w.Write(buf.Bytes())
	}))
	defer srv.Close()
	th := NewThumbs(t.TempDir())
	for _, side := range []int{100, 100, 50} {
		got, err := th.Load(srv.URL+"/c.png", side)
		if err != nil {
			t.Fatal(err)
		}
		if b := got.Bounds(); min(b.Dx(), b.Dy()) != side {
			t.Errorf("side %v, want %d", b, side)
		}
	}
	if _, err := th.Sample(srv.URL+"/c.png", 8); err != nil {
		t.Fatal(err)
	}
	if hits.Load() != 1 {
		t.Errorf("fetched %d times", hits.Load())
	}
}

func TestBackdropReplacesOldSampleAndReusesFilteredPNG(t *testing.T) {
	root := t.TempDir()
	th := NewThumbs(root)
	path := filepath.Join(root, "cover.png")
	writePicture(t, path, 1024, 1024, color.RGBA{24, 42, 75, 255})
	name, err := thumbName(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(th.thumbDir(), 0700); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(th.thumbDir(), name+"-s240.png")
	writePicture(t, old, 240, 240, color.White)
	var writes atomic.Int32
	th.Grew = func() { writes.Add(1) }
	for i := range 2 {
		img, err := th.Sample(path, 240)
		if err != nil {
			t.Fatal(err)
		}
		c := color.RGBAModel.Convert(img.At(120, 120)).(color.RGBA)
		if c != (color.RGBA{24, 42, 75, 255}) {
			t.Fatalf("old backdrop reused: %v", c)
		}
		if i == 0 {
			writes.Store(0)
		}
	}
	if writes.Load() != 0 {
		t.Fatal("filtered sample recomputed on cache hit")
	}
	if _, err := os.Stat(filepath.Join(th.thumbDir(), name+"-s48.png")); err != nil {
		t.Fatalf("missing unchanged tone sample: %v", err)
	}
	if _, err := os.Stat(old); err != nil {
		t.Fatalf("old cache file should be left to normal eviction: %v", err)
	}
}
