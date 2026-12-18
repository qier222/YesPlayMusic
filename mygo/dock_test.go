package main

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"

	"golang.org/x/image/draw"
)

// body is where a picture is more than half there: an icon without its shadow.
func body(img image.Image) image.Rectangle {
	var r image.Rectangle
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0x7fff {
				r = r.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return r
}

func plainCover(t *testing.T) []byte {
	t.Helper()
	cover := image.NewRGBA(image.Rect(0, 0, 64, 64))
	draw.Draw(cover, cover.Bounds(), image.NewUniform(color.RGBA{200, 40, 40, 255}), image.Point{}, draw.Src)
	var out bytes.Buffer
	if err := png.Encode(&out, cover); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// The body of a macOS icon is 824 of its 1024 pixels; a cover larger than that
// is larger than every icon beside it.
func TestTheDockArtIsAsLargeAsAnIcon(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(dockArt(plainCover(t), iconMask(dockSide))))
	if err != nil {
		t.Fatal(err)
	}
	if got := body(img); got != image.Rect(100, 100, 924, 924) {
		t.Errorf("the cover is at %v", got)
	}
}

// A cover has the alpha of the icon it stands for at every pixel, so nothing
// moves as one takes the place of the other. The icon's shadow stays black.
func TestTheDockArtHasTheAlphaOfTheIcon(t *testing.T) {
	icon := image.NewNRGBA(image.Rect(0, 0, 128, 128))
	draw.Draw(icon, image.Rect(8, 10, 120, 122), image.NewUniform(color.NRGBA{0, 0, 0, 40}), image.Point{}, draw.Src)
	draw.Draw(icon, image.Rect(12, 12, 116, 116), image.NewUniform(color.NRGBA{240, 240, 240, 255}), image.Point{}, draw.Src)
	var in bytes.Buffer
	if err := png.Encode(&in, icon); err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(dockArt(plainCover(t), alphaOf(in.Bytes(), 128))))
	if err != nil {
		t.Fatal(err)
	}
	for y := range 128 {
		for x := range 128 {
			r, _, _, a := img.At(x, y).RGBA()
			_, _, _, want := icon.At(x, y).RGBA()
			if a>>8 != want>>8 {
				t.Fatalf("alpha %d at %d,%d, the icon's is %d", a>>8, x, y, want>>8)
			}
			if want>>8 == 40 && r != 0 {
				t.Fatalf("the shadow at %d,%d has the cover's color", x, y)
			}
		}
	}
	if alphaOf([]byte("nothing"), 128) != nil {
		t.Error("a broken icon gave a shape")
	}
}

func TestTheDockArtTakesTheIconsShape(t *testing.T) {
	cover := image.NewRGBA(image.Rect(0, 0, 300, 200))
	for y := range 200 {
		for x := range 300 {
			cover.Set(x, y, color.RGBA{200, 40, 40, 255})
		}
	}
	var in bytes.Buffer
	if err := jpeg.Encode(&in, cover, nil); err != nil {
		t.Fatal(err)
	}
	mask := iconMask(128)
	out := dockArt(in.Bytes(), mask)
	img, err := png.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 128 || img.Bounds().Dy() != 128 {
		t.Fatalf("size %v", img.Bounds())
	}
	if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
		t.Errorf("the corner shows: alpha %d", a)
	}
	if r, _, _, a := img.At(64, 64).RGBA(); a != 0xffff || r>>8 < 180 {
		t.Errorf("the middle is %v", img.At(64, 64))
	}
	if dockArt([]byte("not a picture"), mask) != nil {
		t.Error("a broken cover was drawn")
	}
}
