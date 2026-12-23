package artwork

import (
	"errors"
	"image"
	"image/color"
	"math"
	"testing"
)

// picture is 100 pixels, each of the color at gives it.
func pixels(at func(i int) color.RGBA) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 100, 1))
	for i := range 100 {
		img.SetRGBA(i, 0, at(i))
	}
	return img
}

func TestDominantOfOneColor(t *testing.T) {
	red := color.RGBA{200, 30, 60, 255}
	if got := dominant(pixels(func(int) color.RGBA { return red })); got != red {
		t.Errorf("got %v", got)
	}
}

func TestDeepKeepsBlackAndWhiteGray(t *testing.T) {
	c := deep(dominant(pixels(func(i int) color.RGBA {
		v := uint8(20 + i%2*200)
		return color.RGBA{v, v, v, 255}
	})))
	if c.R != c.G || c.G != c.B {
		t.Errorf("got a hue: %v", c)
	}
}

func TestDeepOfPinks(t *testing.T) {
	c := deep(dominant(pixels(func(i int) color.RGBA {
		return color.RGBA{uint8(230 - i), uint8(80 + i/4), uint8(160 + i/3), 255}
	})))
	hue, saturation, lightness := hsl(c)
	if hue < 300 && hue > 20 {
		t.Errorf("hue %v of %v, want a wine red", hue, c)
	}
	if saturation > 0.73 || math.Abs(lightness-0.3) > 0.01 {
		t.Errorf("saturation %v, lightness %v", saturation, lightness)
	}
}

func TestDominantPrefersAVividPart(t *testing.T) {
	coat := color.RGBA{210, 30, 40, 255}
	got := dominant(pixels(func(i int) color.RGBA {
		if i < 12 {
			return coat
		}
		return color.RGBA{120, 112, 108, 255}
	}))
	if got != coat {
		t.Errorf("got %v", got)
	}
}

func TestHSLBothWays(t *testing.T) {
	for _, c := range []color.RGBA{{123, 29, 46, 255}, {29, 78, 216, 255}, {20, 200, 90, 255}, {7, 7, 7, 255}} {
		if got := fromHSL(hsl(c)); got != c {
			t.Errorf("%v became %v", c, got)
		}
	}
}

func TestToneFollowsTheLastCover(t *testing.T) {
	posts := make(chan func())
	slow := make(chan struct{})
	tone := NewTone(func(path string, _ int) (image.Image, error) {
		switch path {
		case "slow":
			<-slow
		case "missing":
			return nil, errors.New("no such file")
		}
		return pixels(func(int) color.RGBA { return color.RGBA{29, 78, 216, 255} }), nil
	}, func(fn func()) { posts <- fn })

	tone.Follow("slow")
	tone.Follow("missing")
	(<-posts)()
	if got := tone.Color().Peek(); got != plainTone {
		t.Errorf("a missing cover gives %v", got)
	}
	close(slow)
	(<-posts)()
	if got := tone.Color().Peek(); got != plainTone {
		t.Errorf("went to the cover before: %v", got)
	}
	tone.Follow("slow") // known by now
	if hue, _, _ := hsl(tone.Color().Peek()); math.Abs(hue-224) > 2 {
		t.Errorf("hue %v, want a blue", hue)
	}
	if tone.Backdrop().Peek() == nil {
		t.Errorf("expected cached blurred backdrop for known cover")
	}
	tone.Follow("")
	if tone.Backdrop().Peek() != nil {
		t.Errorf("expected nil backdrop for empty cover")
	}
}

func TestBlurBackdropPreservesVariationAndDarkens(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, toneSide, toneSide))
	for y := range toneSide {
		for x := range toneSide {
			if x < toneSide/2 {
				img.SetRGBA(x, y, color.RGBA{240, 220, 250, 255})
			} else {
				img.SetRGBA(x, y, color.RGBA{30, 50, 180, 255})
			}
		}
	}
	out := blurBackdrop(img)
	if out == nil {
		t.Fatal("blurBackdrop returned nil")
	}
	if out.Bounds().Dx() != toneSide || out.Bounds().Dy() != toneSide {
		t.Fatalf("got bounds %v, want %dx%d", out.Bounds(), toneSide, toneSide)
	}
	left := out.NRGBAAt(10, toneSide/2)
	right := out.NRGBAAt(toneSide-10, toneSide/2)
	if left.R > 170 {
		t.Errorf("bright side not darkened enough for white text: %v", left)
	}
	if left == right {
		t.Errorf("backdrop collapsed to flat color: %v", left)
	}
}

func BenchmarkBlurBackdrop(b *testing.B) {
	img := image.NewRGBA(image.Rect(0, 0, toneSide, toneSide))
	for y := range toneSide {
		for x := range toneSide {
			img.SetRGBA(x, y, color.RGBA{uint8(x), uint8(y), uint8((x + y) / 2), 255})
		}
	}
	b.ResetTimer()
	for range b.N {
		_ = blurBackdrop(img)
	}
}
