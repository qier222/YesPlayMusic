package artwork

import (
	"image"
	"image/color"
	"log"
	"math"
	"sync/atomic"

	"github.com/egoist/mygo/ui"
)

// toneSide is the size of the picture that a tone is taken from.
// backdropSide is the larger sample used only when the dynamic blurred
// backdrop is enabled.
const (
	toneSide       = 48
	backdropSide   = 240
	maxCachedBacks = 16
)

// plainTone is for a song without a cover.
var plainTone = color.RGBA{0x1c, 0x1c, 0x20, 0xff}

// Tone is the color and blurred backdrop of the current cover, dark enough for
// white text on it. Its methods are used on the main thread.
type Tone struct {
	load         func(path string, side int) (image.Image, error)
	post         func(func())
	path         string
	wantBackdrop bool
	backdropGen  atomic.Uint64
	known        map[string]color.RGBA
	loadingColor map[string]struct{}
	color        *ui.Signal[color.RGBA]
	backdrops    map[string]*ui.Bitmap // nil value caches a failed load so it is not retried
	loadingBack  map[string]struct{}
	backdropKeys []string // MRU order for non-nil cached bitmaps
	backdrop     *ui.Signal[*ui.Bitmap]
}

// NewTone returns the tone of the pictures that load reads, which it calls in
// the background. post runs a function on the main thread.
func NewTone(load func(path string, side int) (image.Image, error), post func(func())) *Tone {
	return &Tone{
		load:         load,
		post:         post,
		known:        map[string]color.RGBA{"": plainTone},
		loadingColor: map[string]struct{}{},
		color:        ui.NewSignal(plainTone),
		backdrops:    map[string]*ui.Bitmap{"": nil},
		loadingBack:  map[string]struct{}{},
		backdrop:     ui.NewSignal[*ui.Bitmap](nil),
	}
}

// Color is the tone of the cover followed. The one before it stays while a
// cover loads.
func (t *Tone) Color() ui.Reader[color.RGBA] { return t.color }

// Backdrop is the Gaussian-blurred, darkened cover bitmap for Now Playing.
// It is nil when dynamic backdrop generation is disabled.
func (t *Tone) Backdrop() ui.Reader[*ui.Bitmap] { return t.backdrop }

// SetWantBackdrop controls whether blurred cover backdrops are generated.
// When false (the default), Follow only loads the small 48px tone sample and
// does zero blur work. Enabling it lazily loads the backdrop for the current
// cover if needed.
func (t *Tone) SetWantBackdrop(on bool) {
	if t.wantBackdrop == on {
		return
	}
	t.wantBackdrop = on
	if !on {
		t.backdropGen.Add(1)
		t.backdrop.Set(nil)
		return
	}
	if t.path == "" {
		t.backdrop.Set(nil)
		return
	}
	if b, ok := t.backdrops[t.path]; ok {
		if b != nil {
			t.touchBackdrop(t.path)
		}
		t.backdrop.Set(b)
		return
	}
	t.loadBackdrop(t.path)
}

// Follow goes to the tone (and, when enabled, blurred backdrop) of the picture
// in the file at path, or to a plain one for "".
func (t *Tone) Follow(path string) {
	if t.path != path {
		t.path = path
		t.backdropGen.Add(1)
	}
	if c, ok := t.known[path]; ok {
		t.color.Set(c)
	} else {
		t.loadColor(path)
	}
	if !t.wantBackdrop {
		t.backdrop.Set(nil)
		return
	}
	if b, ok := t.backdrops[path]; ok {
		if b != nil {
			t.touchBackdrop(path)
		}
		t.backdrop.Set(b)
		return
	}
	t.loadBackdrop(path)
}

func (t *Tone) loadColor(path string) {
	if _, busy := t.loadingColor[path]; busy {
		return
	}
	t.loadingColor[path] = struct{}{}
	go func() {
		c := plainTone
		if img, err := t.load(path, toneSide); err != nil {
			log.Printf("artwork: %s: %v", path, err)
		} else {
			c = deep(dominant(img))
		}
		t.post(func() {
			delete(t.loadingColor, path)
			t.known[path] = c
			if t.path == path {
				t.color.Set(c)
			}
		})
	}()
}

func (t *Tone) loadBackdrop(path string) {
	if _, busy := t.loadingBack[path]; busy {
		return
	}
	t.loadingBack[path] = struct{}{}
	gen := t.backdropGen.Load()
	go func() {
		var (
			bmp   *ui.Bitmap
			stale bool
		)
		if img, err := t.load(path, backdropSide); err != nil {
			log.Printf("artwork backdrop: %s: %v", path, err)
		} else if t.backdropGen.Load() != gen {
			// Skip heavy blur and bitmap allocation if the user already skipped past this track.
			stale = true
		} else if blurred := blurBackdrop(img); blurred != nil {
			bmp = ui.NewBitmap(blurred)
		}
		t.post(func() {
			delete(t.loadingBack, path)
			if stale {
				if t.path == path && t.wantBackdrop {
					t.loadBackdrop(path)
				}
				return
			}
			t.storeBackdrop(path, bmp)
			if t.path == path && t.wantBackdrop {
				t.backdrop.Set(bmp)
			}
		})
	}()
}

func (t *Tone) touchBackdrop(path string) {
	for i, k := range t.backdropKeys {
		if k == path {
			copy(t.backdropKeys[i:], t.backdropKeys[i+1:])
			t.backdropKeys[len(t.backdropKeys)-1] = path
			return
		}
	}
}

func (t *Tone) removeBackdropKey(path string) {
	for i, k := range t.backdropKeys {
		if k == path {
			copy(t.backdropKeys[i:], t.backdropKeys[i+1:])
			t.backdropKeys = t.backdropKeys[:len(t.backdropKeys)-1]
			return
		}
	}
}

func (t *Tone) storeBackdrop(path string, bmp *ui.Bitmap) {
	if bmp == nil {
		// Cache failed lookups as nil without consuming a bitmap LRU slot.
		t.removeBackdropKey(path)
		t.backdrops[path] = nil
		return
	}
	if prev, exists := t.backdrops[path]; exists && prev != nil {
		t.backdrops[path] = bmp
		t.touchBackdrop(path)
		return
	}
	t.backdrops[path] = bmp
	t.backdropKeys = append(t.backdropKeys, path)
	for len(t.backdropKeys) > maxCachedBacks {
		evictIdx := 0
		if t.backdropKeys[0] == t.path && len(t.backdropKeys) > 1 {
			evictIdx = 1
		}
		evict := t.backdropKeys[evictIdx]
		copy(t.backdropKeys[evictIdx:], t.backdropKeys[evictIdx+1:])
		t.backdropKeys = t.backdropKeys[:len(t.backdropKeys)-1]
		delete(t.backdrops, evict)
	}
}

var srgbToLinear [256]float64

func init() {
	for i := range srgbToLinear {
		srgbToLinear[i] = math.Pow(float64(i)/255.0, 2.2)
	}
}

// blurBackdrop creates a silky linear-light Gaussian-blurred, saturated,
// darkened 240x240 cover image with TPDF dithering to eliminate 8-bit banding.
func blurBackdrop(src image.Image) *image.NRGBA {
	if src == nil {
		return nil
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil
	}
	n := w * h
	rBuf := make([]float64, n)
	gBuf := make([]float64, n)
	bBuf := make([]float64, n)

	bgR := srgbToLinear[plainTone.R]
	bgG := srgbToLinear[plainTone.G]
	bgB := srgbToLinear[plainTone.B]

	// Decode sRGB -> linear light via LUT (zero per-pixel heap allocations).
	// Semi-transparent pixels are composited over plainTone in linear light so
	// premultiplied (*image.RGBA), straight (*image.NRGBA), and generic images
	// produce identical results.
	switch img := src.(type) {
	case *image.RGBA:
		for y := 0; y < h; y++ {
			rowOff := (b.Min.Y+y-img.Rect.Min.Y)*img.Stride + (b.Min.X-img.Rect.Min.X)*4
			dstRow := y * w
			for x := 0; x < w; x++ {
				p := rowOff + x*4
				a := img.Pix[p+3]
				if a == 255 {
					rBuf[dstRow+x] = srgbToLinear[img.Pix[p]]
					gBuf[dstRow+x] = srgbToLinear[img.Pix[p+1]]
					bBuf[dstRow+x] = srgbToLinear[img.Pix[p+2]]
				} else if a == 0 {
					rBuf[dstRow+x] = bgR
					gBuf[dstRow+x] = bgG
					bBuf[dstRow+x] = bgB
				} else {
					af := float64(a) / 255.0
					inv := 1.0 - af
					sr := min(255, (int(img.Pix[p])*255+int(a)/2)/int(a))
					sg := min(255, (int(img.Pix[p+1])*255+int(a)/2)/int(a))
					sb := min(255, (int(img.Pix[p+2])*255+int(a)/2)/int(a))
					rBuf[dstRow+x] = srgbToLinear[sr]*af + bgR*inv
					gBuf[dstRow+x] = srgbToLinear[sg]*af + bgG*inv
					bBuf[dstRow+x] = srgbToLinear[sb]*af + bgB*inv
				}
			}
		}
	case *image.NRGBA:
		for y := 0; y < h; y++ {
			rowOff := (b.Min.Y+y-img.Rect.Min.Y)*img.Stride + (b.Min.X-img.Rect.Min.X)*4
			dstRow := y * w
			for x := 0; x < w; x++ {
				p := rowOff + x*4
				a := img.Pix[p+3]
				if a == 255 {
					rBuf[dstRow+x] = srgbToLinear[img.Pix[p]]
					gBuf[dstRow+x] = srgbToLinear[img.Pix[p+1]]
					bBuf[dstRow+x] = srgbToLinear[img.Pix[p+2]]
				} else if a == 0 {
					rBuf[dstRow+x] = bgR
					gBuf[dstRow+x] = bgG
					bBuf[dstRow+x] = bgB
				} else {
					af := float64(a) / 255.0
					inv := 1.0 - af
					rBuf[dstRow+x] = srgbToLinear[img.Pix[p]]*af + bgR*inv
					gBuf[dstRow+x] = srgbToLinear[img.Pix[p+1]]*af + bgG*inv
					bBuf[dstRow+x] = srgbToLinear[img.Pix[p+2]]*af + bgB*inv
				}
			}
		}
	default:
		for y := 0; y < h; y++ {
			dstRow := y * w
			for x := 0; x < w; x++ {
				r, g, bl, a := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
				if a == 0xffff {
					rBuf[dstRow+x] = srgbToLinear[r>>8]
					gBuf[dstRow+x] = srgbToLinear[g>>8]
					bBuf[dstRow+x] = srgbToLinear[bl>>8]
				} else if a == 0 {
					rBuf[dstRow+x] = bgR
					gBuf[dstRow+x] = bgG
					bBuf[dstRow+x] = bgB
				} else {
					af := float64(a) / 65535.0
					inv := 1.0 - af
					sr := min(255, int((r*0xffff+a/2)/a+128)>>8)
					sg := min(255, int((g*0xffff+a/2)/a+128)>>8)
					sb := min(255, int((bl*0xffff+a/2)/a+128)>>8)
					rBuf[dstRow+x] = srgbToLinear[sr]*af + bgR*inv
					gBuf[dstRow+x] = srgbToLinear[sg]*af + bgG*inv
					bBuf[dstRow+x] = srgbToLinear[sb]*af + bgB*inv
				}
			}
		}
	}

	// 3-pass separable box blur with ~3% radius (classic YesPlayMusic frosted cover look):
	// dreamy, soft bokeh that preserves the cover's distinct colors and shapes.
	radius := max(min(w, h)/34, 5)
	tmpR := make([]float64, n)
	tmpG := make([]float64, n)
	tmpB := make([]float64, n)
	for pass := 0; pass < 3; pass++ {
		boxBlurH(rBuf, tmpR, w, h, radius)
		boxBlurH(gBuf, tmpG, w, h, radius)
		boxBlurH(bBuf, tmpB, w, h, radius)
		boxBlurV(tmpR, rBuf, w, h, radius)
		boxBlurV(tmpG, gBuf, w, h, radius)
		boxBlurV(tmpB, bBuf, w, h, radius)
	}

	hash01 := func(x, y, seed uint32) float64 {
		v := x*374761393 + y*668265263 + seed*1442695041
		v = (v ^ (v >> 13)) * 1274126177
		v ^= v >> 16
		return float64(v&0xffff) / 65535.0
	}

	const (
		sat      = 1.68
		contrast = 1.32
		gain     = 0.22
		invGamma = 1.0 / 2.2
		toneExp  = contrast * invGamma
	)
	gainOut := math.Pow(gain, invGamma)
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	pix := out.Pix
	for y := 0; y < h; y++ {
		uy := uint32(y)
		row := y * w
		pixRow := y * out.Stride
		for x := 0; x < w; x++ {
			ux := uint32(x)
			i := row + x
			rv, gv, bv := rBuf[i], gBuf[i], bBuf[i]

			// Deepen shadows (contrast curve in linear light), boost saturation,
			// and fold gain + gamma into a single Pow per channel:
			// (x^contrast * gain)^invGamma == x^(contrast * invGamma) * gain^invGamma.
			luma := 0.2126*rv + 0.7152*gv + 0.0722*bv
			rv = math.Pow(max(0, luma+(rv-luma)*sat), toneExp) * gainOut
			gv = math.Pow(max(0, luma+(gv-luma)*sat), toneExp) * gainOut
			bv = math.Pow(max(0, luma+(bv-luma)*sat), toneExp) * gainOut

			// Encode back to sRGB + Triangular PDF (TPDF) dither (~1.5 LSB) to kill banding.
			tpdfR := (hash01(ux, uy, 1) - hash01(ux, uy, 2)) * 1.5 / 255.0
			tpdfG := (hash01(ux, uy, 3) - hash01(ux, uy, 4)) * 1.5 / 255.0
			tpdfB := (hash01(ux, uy, 5) - hash01(ux, uy, 6)) * 1.5 / 255.0

			p := pixRow + x*4
			pix[p] = clampSRGB(rv + tpdfR)
			pix[p+1] = clampSRGB(gv + tpdfG)
			pix[p+2] = clampSRGB(bv + tpdfB)
			pix[p+3] = 255
		}
	}
	return out
}

func clampSRGB(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 255
	}
	return uint8(math.Round(v * 255.0))
}

func boxBlurH(src, dst []float64, w, h, r int) {
	inv := 1.0 / float64(2*r+1)
	for y := 0; y < h; y++ {
		row := y * w
		var acc float64
		for k := -r; k <= r; k++ {
			idx := min(max(k, 0), w-1)
			acc += src[row+idx]
		}
		for x := 0; x < w; x++ {
			dst[row+x] = acc * inv
			addIdx := min(x+r+1, w-1)
			subIdx := max(x-r, 0)
			acc += src[row+addIdx] - src[row+subIdx]
		}
	}
}

func boxBlurV(src, dst []float64, w, h, r int) {
	inv := 1.0 / float64(2*r+1)
	for x := 0; x < w; x++ {
		var acc float64
		for k := -r; k <= r; k++ {
			idx := min(max(k, 0), h-1)
			acc += src[idx*w+x]
		}
		for y := 0; y < h; y++ {
			dst[y*w+x] = acc * inv
			addIdx := min(y+r+1, h-1)
			subIdx := max(y-r, 0)
			acc += src[addIdx*w+x] - src[subIdx*w+x]
		}
	}
}

// deep is a dark color of the same hue. One that is nearly gray gets no hue.
func deep(c color.RGBA) color.RGBA {
	hue, saturation, _ := hsl(c)
	if saturation <= 0.12 {
		return fromHSL(0, 0, 0.2)
	}
	return fromHSL(hue, min(saturation, 0.72), 0.3)
}

// bucket is the pixels of about the same color.
type bucket struct{ n, r, g, b int }

func (b *bucket) add(o bucket) { b.n += o.n; b.r += o.r; b.g += o.g; b.b += o.b }

func (b bucket) average() color.RGBA {
	return color.RGBA{uint8(b.r / b.n), uint8(b.g / b.n), uint8(b.b / b.n), 0xff}
}

// dominant is the color that stands for a picture: a vivid one that covers a
// good part of it, or the average of a picture without color.
func dominant(img image.Image) color.RGBA {
	var buckets [1 << 12]bucket // by the upper four bits of each channel
	var all bucket
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			if c.A < 128 {
				continue
			}
			pixel := bucket{1, int(c.R), int(c.G), int(c.B)}
			buckets[int(c.R>>4)<<8|int(c.G>>4)<<4|int(c.B>>4)].add(pixel)
			all.add(pixel)
		}
	}
	if all.n == 0 {
		return plainTone
	}

	var best bucket
	var bestScore float64
	colorful := 0
	for _, b := range buckets {
		if b.n == 0 {
			continue
		}
		chroma, lightness := chromaOf(b.average())
		if chroma > 0.16 {
			colorful += b.n
		}
		// With the chroma squared, a small red coat wins over a wide gray wall.
		weight := 0.01 + chroma*chroma
		if lightness < 0.12 || lightness > 0.92 {
			weight *= 0.15
		}
		if score := float64(b.n) * weight; score > bestScore {
			best, bestScore = b, score
		}
	}
	if best.n == 0 || colorful*25 < all.n {
		return all.average()
	}

	// The average of all that has about the hue is steadier than one bucket.
	hue, _, _ := hsl(best.average())
	var near bucket
	for _, b := range buckets {
		if b.n == 0 {
			continue
		}
		h, saturation, lightness := hsl(b.average())
		away := math.Abs(h - hue)
		if saturation >= 0.2 && lightness >= 0.12 && lightness <= 0.92 && min(away, 360-away) <= 18 {
			near.add(b)
		}
	}
	if near.n == 0 {
		return best.average()
	}
	return near.average()
}

func chromaOf(c color.RGBA) (chroma, lightness float64) {
	high, low := float64(max(c.R, c.G, c.B))/255, float64(min(c.R, c.G, c.B))/255
	return high - low, (high + low) / 2
}

func hsl(c color.RGBA) (hue, saturation, lightness float64) {
	chroma, lightness := chromaOf(c)
	if chroma == 0 {
		return 0, 0, lightness
	}
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	switch max(c.R, c.G, c.B) {
	case c.R:
		hue = math.Mod((g-b)/chroma+6, 6)
	case c.G:
		hue = (b-r)/chroma + 2
	default:
		hue = (r-g)/chroma + 4
	}
	return hue * 60, chroma / (1 - math.Abs(2*lightness-1)), lightness
}

func fromHSL(hue, saturation, lightness float64) color.RGBA {
	reach := saturation * min(lightness, 1-lightness)
	channel := func(n float64) uint8 {
		k := math.Mod(n+hue/30, 12)
		return uint8(math.Round(255 * (lightness - reach*max(-1, min(k-3, 9-k, 1)))))
	}
	return color.RGBA{channel(0), channel(8), channel(4), 0xff}
}
