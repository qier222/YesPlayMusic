package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestMacIcons(t *testing.T) {
	dir := t.TempDir()
	if err := render("../../packaging/macos", dir); err != nil {
		t.Fatal(err)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 10 {
		t.Fatalf("got %d icons, %v", len(files), err)
	}
	for _, file := range files {
		f, err := os.Open(filepath.Join(dir, file.Name()))
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		w := img.Bounds().Dx()
		margin := map[int]int{16: 2, 32: 3, 64: 6, 128: 13, 256: 25, 512: 50, 1024: 100}[w]
		if margin == 0 || img.Bounds().Dy() != w {
			t.Fatalf("unexpected size: %v", img.Bounds())
		}
		for i := range w {
			_, _, _, x := img.At(i, w/2).RGBA()
			_, _, _, y := img.At(w/2, i).RGBA()
			body := i >= margin && i < w-margin
			if (x > 0x7fff) != body || (y > 0x7fff) != body {
				t.Errorf("%s: unexpected alpha at %d", file.Name(), i)
				break
			}
		}
	}
}
