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
	)
	tone := NewTone(func(path string, side int) (image.Image, error) {
		if side == backdropSide {
			mu.Lock()
			backLoad[path]++
			mu.Unlock()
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
	tone.Follow("next")
	drain(2)
	if _, ok := tone.backdrops["p0"]; !ok {
		t.Fatal("touched MRU entry p0 was evicted")
	}
	if _, ok := tone.backdrops["p1"]; ok {
		t.Fatal("LRU entry p1 was not evicted")
	}

	// Eviction must protect t.path even if it sits at index 0.
	active := tone.backdropKeys[0]
	second := tone.backdropKeys[1]
	tone.path = active
	tone.storeBackdrop("extra", tone.backdrops[tone.backdropKeys[len(tone.backdropKeys)-1]])
	if _, ok := tone.backdrops[active]; !ok {
		t.Fatalf("active cover %q was evicted", active)
	}
	if _, ok := tone.backdrops[second]; ok {
		t.Fatalf("second-oldest cover %q was not evicted instead of active %q", second, active)
	}
	if len(tone.backdropKeys) != maxCachedBacks {
		t.Fatalf("cache size = %d, want %d", len(tone.backdropKeys), maxCachedBacks)
	}
}

func TestToneSkipsStaleBackdropOnRapidSkip(t *testing.T) {
	posts := make(chan func(), 16)
	staleHold := make(chan struct{})
	tone := NewTone(func(path string, side int) (image.Image, error) {
		if path == "stale" && side == backdropSide {
			<-staleHold
		}
		return pixels(func(int) color.RGBA { return color.RGBA{180, 70, 90, 255} }), nil
	}, func(fn func()) { posts <- fn })
	tone.SetWantBackdrop(true)

	tone.Follow("stale")
	tone.Follow("fresh")
	// Drain fresh (color + backdrop) and stale color; stale backdrop is still blocked.
	for range 3 {
		(<-posts)()
	}
	freshBmp := tone.Backdrop().Peek()
	if freshBmp == nil {
		t.Fatal("expected backdrop for fresh cover")
	}

	// Releasing stale backdrop must skip storing/overwriting fresh, and clean up loadingBack.
	close(staleHold)
	(<-posts)()
	if tone.Backdrop().Peek() != freshBmp {
		t.Fatal("stale backdrop overwrote current backdrop")
	}
	if _, cached := tone.backdrops["stale"]; cached {
		t.Fatal("stale backdrop should have been skipped without caching")
	}
	if len(tone.loadingBack) != 0 {
		t.Fatalf("loadingBack not cleaned up: %v", tone.loadingBack)
	}

	// Revisiting stale later must load it normally.
	tone.Follow("stale")
	(<-posts)()
	if tone.Backdrop().Peek() == nil || tone.Backdrop().Peek() == freshBmp {
		t.Fatal("expected revisited stale cover to load its backdrop")
	}
}

func TestToneRetriesStaleInFlightBackdropWhenRevisited(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*Tone)
		extra  int // extra posts from other covers
	}{
		{
			name: "rapid_off_on",
			mutate: func(tone *Tone) {
				tone.SetWantBackdrop(false)
				tone.SetWantBackdrop(true)
			},
		},
		{
			name: "rapid_skip_back",
			mutate: func(tone *Tone) {
				tone.Follow("other")
				tone.Follow("a")
			},
			extra: 2, // other color + other backdrop
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			posts := make(chan func(), 16)
			hold := make(chan struct{})
			var (
				mu    sync.Mutex
				calls int
			)
			tone := NewTone(func(path string, side int) (image.Image, error) {
				if path == "a" && side == backdropSide {
					mu.Lock()
					calls++
					first := calls == 1
					mu.Unlock()
					if first {
						<-hold
					}
				}
				return pixels(func(int) color.RGBA { return color.RGBA{100, 160, 220, 255} }), nil
			}, func(fn func()) { posts <- fn })
			tone.SetWantBackdrop(true)

			tone.Follow("a")
			tc.mutate(tone)

			close(hold)
			// Drain initial a color + initial stale a backdrop + any extra posts + retried a backdrop.
			for range 3 + tc.extra {
				(<-posts)()
			}
			if tone.Backdrop().Peek() == nil {
				t.Fatal("backdrop remained nil after stale in-flight load returned for active cover")
			}
		})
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
	tone.Follow("dup")
	tone.SetWantBackdrop(true)

	close(release)
	for range 2 { // dup color + dup backdrop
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
	if len(tone.loadingBack) != 0 {
		t.Fatalf("unexpected retry scheduled for cached failed backdrop: %v", tone.loadingBack)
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

func TestBlurBackdropBoundaryInputs(t *testing.T) {
	if blurBackdrop(nil) != nil {
		t.Fatal("expected nil for nil image")
	}
	if blurBackdrop(image.NewRGBA(image.Rect(0, 0, 0, 0))) != nil {
		t.Fatal("expected nil for empty bounds")
	}

	// 1x1 image
	tiny := image.NewRGBA(image.Rect(0, 0, 1, 1))
	tiny.SetRGBA(0, 0, color.RGBA{200, 100, 50, 255})
	if out := blurBackdrop(tiny); out == nil || out.Bounds() != image.Rect(0, 0, backdropScale, backdropScale) || out.RGBAAt(0, 0).A != 255 {
		t.Fatalf("1x1 blur failed: %v", out)
	}

	// Non-square image & SubImage with non-zero Bounds().Min
	full := image.NewNRGBA(image.Rect(0, 0, 80, 50))
	for y := range 50 {
		for x := range 80 {
			full.SetNRGBA(x, y, color.NRGBA{uint8(x * 3), uint8(y * 5), 140, 255})
		}
	}
	sub := full.SubImage(image.Rect(10, 8, 70, 38))
	out := blurBackdrop(sub)
	if out == nil || out.Bounds() != image.Rect(0, 0, 60*backdropScale, 30*backdropScale) {
		t.Fatalf("sub-image blur got bounds %v, want scaled 60x30", out)
	}
	if out.RGBAAt(0, 0).A != 255 || out.RGBAAt(60*backdropScale-1, 30*backdropScale-1).A != 255 {
		t.Fatal("sub-image output alpha not opaque")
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
	for y := range side * backdropScale {
		for x := range side * backdropScale {
			a := outNRGBA.RGBAAt(x, y)
			b := outRGBA.RGBAAt(x, y)
			g := outGeneric.RGBAAt(x, y)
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
	const outputSide = backdropSide * backdropScale
	if out.Bounds().Dx() != outputSide || out.Bounds().Dy() != outputSide {
		t.Fatalf("got bounds %v, want %dx%d", out.Bounds(), outputSide, outputSide)
	}
	left := out.RGBAAt(10, outputSide/2)
	right := out.RGBAAt(outputSide-10, outputSide/2)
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

func TestBlurBackdropPreservesBlackAndSaturatedHues(t *testing.T) {
	for _, c := range []color.RGBA{{0, 0, 0, 255}, {255, 255, 255, 255}, {255, 0, 0, 255}, {0, 255, 0, 255}, {0, 0, 255, 255}, {255, 255, 0, 255}, {0, 255, 255, 255}, {255, 0, 255, 255}} {
		got := blurBackdrop(pixels(func(int) color.RGBA { return c })).RGBAAt(50, 0)
		brightness := 0.2126*srgbToLinear[got.R] + 0.7152*srgbToLinear[got.G] + 0.0722*srgbToLinear[got.B]
		if brightness > 0.108 || c == (color.RGBA{0, 0, 0, 255}) && c != got {
			t.Errorf("%v became %v with brightness %.1f", c, got, brightness)
		}
		for i, v := range []uint8{c.R, c.G, c.B} {
			for j, u := range []uint8{c.R, c.G, c.B} {
				channels := [3]uint8{got.R, got.G, got.B}
				if v > u && int(channels[i])-int(channels[j]) < 64 {
					t.Errorf("lost color separation: %v -> %v", c, got)
				}
			}
		}
	}
}

func TestBlurBackdropNeutralRampAndDeterministicRounding(t *testing.T) {
	in := image.NewRGBA(image.Rect(0, 0, 240, 8))
	for y := range 8 {
		for x := range 240 {
			v := uint8(x / 6)
			in.SetRGBA(x, y, color.RGBA{v, v, v, 255})
		}
	}
	out := blurBackdrop(in)
	again := blurBackdrop(in)
	for y := range out.Bounds().Dy() {
		for x := range out.Bounds().Dx() {
			c := out.RGBAAt(x, y)
			if c.R != c.G || c.G != c.B || c != again.RGBAAt(x, y) {
				t.Fatalf("colored or unstable noise at %d,%d: %v", x, y, c)
			}
			// Independent stochastic rounding can cross an integer boundary
			// in opposite directions, so adjacent values can differ by two.
			if x > 0 && math.Abs(float64(c.R)-float64(out.RGBAAt(x-1, y).R)) > 2 {
				t.Fatalf("abrupt step at %d,%d", x, y)
			}
		}
	}
	// Over a constant patch the mean must follow the sub-byte value,
	// rather than repeating an already rounded 240px texture.
	vals := make([]float64, 32*32)
	for i := range vals {
		vals[i] = 12.25
	}
	patch := expandBackdrop(32, 32, vals, vals, vals)
	total := 0
	for i := 0; i < len(patch.Pix); i += 4 {
		if patch.Pix[i] != 12 && patch.Pix[i] != 13 {
			t.Fatalf("dither exceeds 1 LSB: %d", patch.Pix[i])
		}
		total += int(patch.Pix[i])
	}
	if mean := float64(total) / float64(len(patch.Pix)/4); math.Abs(mean-12.25) > 0.015 {
		t.Fatalf("lost sub-byte precision: %f", mean)
	}
}

func TestBlurBackdropAdaptsToCoverBrightness(t *testing.T) {
	white := color.RGBA{255, 255, 255, 255}
	dark := color.RGBA{8, 14, 26, 255}
	// The same white patch needs more compression on a mostly white cover.
	patch := func(base color.RGBA) color.RGBA {
		img := pixels(func(i int) color.RGBA {
			if i < 24 {
				return white
			}
			return base
		})
		return blurBackdrop(img).RGBAAt(2, 0)
	}
	bright, dim := patch(white), patch(dark)
	if bright.R > 58 || dim.R < 75 || bright.R != bright.G || bright.G != bright.B {
		t.Fatalf("white patch on bright/dark: %v, %v", bright, dim)
	}
	for _, v := range []color.RGBA{dark, {0, 0, 0, 255}, {43, 5, 11, 255}} {
		got := blurBackdrop(pixels(func(int) color.RGBA { return v })).RGBAAt(2, 0)
		if got != v {
			t.Fatalf("dark color changed from %v to %v", v, got)
		}
	}
	pink := blurBackdrop(pixels(func(int) color.RGBA { return color.RGBA{255, 206, 222, 255} })).RGBAAt(2, 0)
	if !(pink.R > pink.B && pink.B > pink.G && int(pink.R)-int(pink.G) >= 12) {
		t.Fatalf("lost pink hue: %v", pink)
	}
}
