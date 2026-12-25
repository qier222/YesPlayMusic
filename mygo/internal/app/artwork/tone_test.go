package artwork

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"sync"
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
	if tone.Backdrop().Peek() != nil {
		t.Errorf("expected nil backdrop while dynamic backdrop is disabled")
	}
	tone.SetWantBackdrop(true)
	(<-posts)()
	if tone.Backdrop().Peek() == nil {
		t.Errorf("expected lazily loaded blurred backdrop after enabling")
	}
	tone.Follow("")
	if tone.Backdrop().Peek() != nil {
		t.Errorf("expected nil backdrop for empty cover")
	}
}

func TestToneDisabledLoadsOnlyToneSide(t *testing.T) {
	posts := make(chan func())
	type loadCall struct {
		path string
		side int
	}
	var (
		mu    sync.Mutex
		calls []loadCall
	)
	tone := NewTone(func(path string, side int) (image.Image, error) {
		mu.Lock()
		calls = append(calls, loadCall{path: path, side: side})
		mu.Unlock()
		return pixels(func(int) color.RGBA { return color.RGBA{200, 60, 80, 255} }), nil
	}, func(fn func()) { posts <- fn })

	tone.Follow("a")
	(<-posts)()
	tone.Follow("b")
	(<-posts)()

	mu.Lock()
	got := append([]loadCall(nil), calls...)
	mu.Unlock()
	if len(got) != 2 || got[0] != (loadCall{"a", toneSide}) || got[1] != (loadCall{"b", toneSide}) {
		t.Fatalf("disabled loads = %+v, want only toneSide (%d)", got, toneSide)
	}
	if tone.Backdrop().Peek() != nil || len(tone.backdropKeys) != 0 {
		t.Fatalf("disabled backdrop = %v, keys = %v", tone.Backdrop().Peek(), tone.backdropKeys)
	}

	tone.SetWantBackdrop(true)
	(<-posts)()
	mu.Lock()
	got = append([]loadCall(nil), calls...)
	mu.Unlock()
	if len(got) != 3 || got[2] != (loadCall{"b", backdropSide}) {
		t.Fatalf("lazy enable loads = %+v, want trailing {b %d}", got, backdropSide)
	}
	if tone.Backdrop().Peek() == nil {
		t.Fatal("expected backdrop after enabling")
	}

	tone.SetWantBackdrop(false)
	if tone.Backdrop().Peek() != nil {
		t.Fatal("expected nil backdrop immediately after disabling")
	}
	tone.Follow("c")
	(<-posts)()
	mu.Lock()
	got = append([]loadCall(nil), calls...)
	mu.Unlock()
	if len(got) != 4 || got[3] != (loadCall{"c", toneSide}) {
		t.Fatalf("after disabling loads = %+v, want trailing {c %d}", got, toneSide)
	}
}

func TestToneBackdropLRUEvictionProtectsCurrent(t *testing.T) {
	posts := make(chan func(), 64)
	drain := func(n int) {
		for range n {
			(<-posts)()
		}
	}
	var (
		mu       sync.Mutex
		backLoad = map[string]int{}
		hold     chan struct{}
	)
	tone := NewTone(func(path string, side int) (image.Image, error) {
		mu.Lock()
		h := hold
		if side == backdropSide {
			backLoad[path]++
		}
		mu.Unlock()
		if h != nil {
			<-h
		}
		return pixels(func(int) color.RGBA { return color.RGBA{40, 120, 200, 255} }), nil
	}, func(fn func()) { posts <- fn })
	tone.SetWantBackdrop(true)

	for i := range maxCachedBacks {
		tone.Follow(fmt.Sprintf("p%d", i))
		drain(2) // color + backdrop
	}
	// Touch p0 so it becomes MRU and p1 becomes the LRU entry.
	tone.Follow("p0")
	mu.Lock()
	p0Loads := backLoad["p0"]
	mu.Unlock()
	if p0Loads != 1 {
		t.Fatalf("expected cache hit for p0, got %d backdrop loads", p0Loads)
	}

	// Adding one more cover must evict p1 (LRU), not p0.
	tone.Follow("p16")
	drain(2)
	if _, ok := tone.backdrops["p0"]; !ok {
		t.Fatal("touched MRU entry p0 was evicted")
	}
	if _, ok := tone.backdrops["p1"]; ok {
		t.Fatal("LRU entry p1 was not evicted")
	}

	// Real-world active-cover protection: start 16 concurrent loads while the
	// oldest cached cover ("p2") is revisited as t.path before they complete.
	// When all 16 finish, "p2" sits at index 0 as t.path and must not be evicted.
	active := tone.backdropKeys[0]
	release := make(chan struct{})
	mu.Lock()
	hold = release
	mu.Unlock()
	for i := range maxCachedBacks {
		tone.Follow(fmt.Sprintf("burst%d", i))
	}
	// Revisit active while it is still cached (only moves it ahead of existing
	// entries; the 16 burst loads will append after it when released).
	tone.Follow(active)
	close(release)
	drain(2 * maxCachedBacks)
	if _, ok := tone.backdrops[active]; !ok {
		t.Fatalf("active cover %q was evicted by background burst", active)
	}
	if len(tone.backdropKeys) != maxCachedBacks {
		t.Fatalf("cache size = %d, want %d", len(tone.backdropKeys), maxCachedBacks)
	}
}

func TestToneDeduplicatesInFlightBackdropLoad(t *testing.T) {
	posts := make(chan func(), 8)
	release := make(chan struct{})
	var (
		mu       sync.Mutex
		backLoad = map[string]int{}
	)
	tone := NewTone(func(path string, side int) (image.Image, error) {
		if side == backdropSide {
			mu.Lock()
			backLoad[path]++
			mu.Unlock()
			if path == "dup" {
				<-release
			}
		}
		return pixels(func(int) color.RGBA { return color.RGBA{120, 80, 200, 255} }), nil
	}, func(fn func()) { posts <- fn })
	tone.SetWantBackdrop(true)

	tone.Follow("dup")
	tone.Follow("other")
	tone.Follow("dup")
	tone.SetWantBackdrop(false)
	tone.SetWantBackdrop(true)

	close(release)
	for range 4 { // dup color + dup backdrop + other color + other backdrop
		(<-posts)()
	}
	mu.Lock()
	got := backLoad["dup"]
	mu.Unlock()
	if got != 1 {
		t.Fatalf("dup backdrop loaded %d times, want 1", got)
	}
	if tone.Backdrop().Peek() == nil {
		t.Fatal("expected backdrop for dup after in-flight load finished")
	}
}

func TestToneCachesFailedBackdropLoad(t *testing.T) {
	posts := make(chan func(), 8)
	var (
		mu       sync.Mutex
		backLoad = map[string]int{}
	)
	tone := NewTone(func(path string, side int) (image.Image, error) {
		if side == backdropSide {
			mu.Lock()
			backLoad[path]++
			mu.Unlock()
			if path == "broken" {
				return nil, errors.New("corrupt image")
			}
		}
		return pixels(func(int) color.RGBA { return color.RGBA{90, 140, 220, 255} }), nil
	}, func(fn func()) { posts <- fn })
	tone.SetWantBackdrop(true)

	tone.Follow("broken")
	(<-posts)()
	(<-posts)()
	if tone.Backdrop().Peek() != nil {
		t.Fatal("expected nil backdrop for failed load")
	}
	if len(tone.backdropKeys) != 0 {
		t.Fatalf("failed load should not consume LRU slot, got %v", tone.backdropKeys)
	}

	tone.Follow("ok")
	(<-posts)()
	(<-posts)()
	if tone.Backdrop().Peek() == nil {
		t.Fatal("expected backdrop for valid cover")
	}

	// Returning to the failed cover or toggling the setting must not retry load.
	tone.Follow("broken")
	tone.SetWantBackdrop(false)
	tone.SetWantBackdrop(true)
	select {
	case fn := <-posts:
		fn()
		t.Fatal("unexpected retry post for cached failed backdrop")
	default:
	}
	mu.Lock()
	retries := backLoad["broken"]
	mu.Unlock()
	if retries != 1 {
		t.Fatalf("broken backdrop loaded %d times, want 1", retries)
	}
	if len(tone.backdropKeys) != 1 || tone.backdropKeys[0] != "ok" {
		t.Fatalf("backdropKeys = %v, want [ok]", tone.backdropKeys)
	}
}

type genericImage struct{ image.Image }

func TestBlurBackdropAlphaConsistency(t *testing.T) {
	const side = 64
	nrgba := image.NewNRGBA(image.Rect(0, 0, side, side))
	rgba := image.NewRGBA(image.Rect(0, 0, side, side))
	for y := range side {
		for x := range side {
			var c color.NRGBA
			switch {
			case x < side/4:
				c = color.NRGBA{0, 0, 0, 0} // fully transparent
			case x < side/2:
				// Semi-transparent with exact premultiplication (a = 170 = 2/3, RGB multiples of 3).
				c = color.NRGBA{240, 90, 60, 170}
			case x < 3*side/4:
				// Arbitrary semi-transparent alpha (a = 128).
				c = color.NRGBA{60, 210, 180, 128}
			default:
				c = color.NRGBA{220, 200, 240, 255} // opaque
			}
			nrgba.SetNRGBA(x, y, c)
			rgba.Set(x, y, c)
		}
	}

	outNRGBA := blurBackdrop(nrgba)
	outRGBA := blurBackdrop(rgba)
	outGeneric := blurBackdrop(genericImage{nrgba})
	if outNRGBA == nil || outRGBA == nil || outGeneric == nil {
		t.Fatal("blurBackdrop returned nil")
	}
	for y := range side {
		for x := range side {
			a := outNRGBA.NRGBAAt(x, y)
			b := outRGBA.NRGBAAt(x, y)
			g := outGeneric.NRGBAAt(x, y)
			if a.A != 255 || b.A != 255 || g.A != 255 {
				t.Fatalf("at (%d,%d) alpha not opaque: %v %v %v", x, y, a, b, g)
			}
			for _, pair := range [][2]uint8{
				{a.R, b.R}, {a.G, b.G}, {a.B, b.B},
				{a.R, g.R}, {a.G, g.G}, {a.B, g.B},
			} {
				if diff := int(pair[0]) - int(pair[1]); diff > 1 || diff < -1 {
					t.Fatalf("at (%d,%d) alpha mismatch: NRGBA=%v RGBA=%v generic=%v", x, y, a, b, g)
				}
			}
		}
	}
}

func TestBlurBackdropPreservesVariationAndDarkens(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, backdropSide, backdropSide))
	for y := range backdropSide {
		for x := range backdropSide {
			if x < backdropSide/2 {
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
	if out.Bounds().Dx() != backdropSide || out.Bounds().Dy() != backdropSide {
		t.Fatalf("got bounds %v, want %dx%d", out.Bounds(), backdropSide, backdropSide)
	}
	left := out.NRGBAAt(10, backdropSide/2)
	right := out.NRGBAAt(backdropSide-10, backdropSide/2)
	if left.R > 170 {
		t.Errorf("bright side not darkened enough for white text: %v", left)
	}
	if left == right {
		t.Errorf("backdrop collapsed to flat color: %v", left)
	}
}

func BenchmarkBlurBackdrop(b *testing.B) {
	img := image.NewRGBA(image.Rect(0, 0, backdropSide, backdropSide))
	for y := range backdropSide {
		for x := range backdropSide {
			img.SetRGBA(x, y, color.RGBA{uint8(x), uint8(y), uint8((x + y) / 2), 255})
		}
	}
	b.ResetTimer()
	for range b.N {
		_ = blurBackdrop(img)
	}
}
