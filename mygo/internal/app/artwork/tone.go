package artwork

import (
	"image"
	"image/color"
	"log"
	"math"

	"github.com/egoist/mygo/ui"
)

// toneSide is the size of the picture that a tone and blurred backdrop are taken from.
const (
	toneSide       = 240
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
	known        map[string]color.RGBA
	color        *ui.Signal[color.RGBA]
	backdrops    map[string]*ui.Bitmap
	backdropKeys []string
	backdrop     *ui.Signal[*ui.Bitmap]
}

// NewTone returns the tone of the pictures that load reads, which it calls in
// the background. post runs a function on the main thread.
func NewTone(load func(path string, side int) (image.Image, error), post func(func())) *Tone {
	return &Tone{
		load:      load,
		post:      post,
		known:     map[string]color.RGBA{"": plainTone},
		color:     ui.NewSignal(plainTone),
		backdrops: map[string]*ui.Bitmap{"": nil},
		backdrop:  ui.NewSignal[*ui.Bitmap](nil),
	}
}

// Color is the tone of the cover followed. The one before it stays while a
// cover loads.
func (t *Tone) Color() ui.Reader[color.RGBA] { return t.color }

// Backdrop is the Gaussian-blurred, darkened cover bitmap for Now Playing.
func (t *Tone) Backdrop() ui.Reader[*ui.Bitmap] { return t.backdrop }

// Follow goes to the tone and blurred backdrop of the picture in the file at
// path, or to a plain one for "".
func (t *Tone) Follow(path string) {
	t.path = path
	if c, ok := t.known[path]; ok {
		t.color.Set(c)
		if b, ok := t.backdrops[path]; ok {
			t.backdrop.Set(b)
			return
		}
	}
	go func() {
		c := plainTone
		var blurred *image.NRGBA
		img, err := t.load(path, toneSide)
		if err != nil {
			log.Printf("artwork: %s: %v", path, err)
		} else {
			c = deep(dominant(img))
			blurred = blurBackdrop(img)
		}
		var bmp *ui.Bitmap
		if blurred != nil {
			bmp = ui.NewBitmap(blurred)
		}
		t.post(func() {
			t.known[path] = c
			if bmp != nil {
				if _, exists := t.backdrops[path]; !exists {
					t.backdropKeys = append(t.backdropKeys, path)
					for len(t.backdropKeys) > maxCachedBacks {
						evict := t.backdropKeys[0]
						t.backdropKeys = t.backdropKeys[1:]
						delete(t.backdrops, evict)
					}
				}
				t.backdrops[path] = bmp
			}
			if t.path == path {
				t.color.Set(c)
				t.backdrop.Set(bmp)
			}
		})
	}()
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
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil
	}
	n := w * h
	rBuf := make([]float64, n)
	gBuf := make([]float64, n)
	bBuf := make([]float64, n)

	// Decode sRGB -> linear light via LUT (zero per-pixel heap allocations).
	switch img := src.(type) {
	case *image.RGBA:
		for y := 0; y < h; y++ {
			rowOff := (b.Min.Y+y-img.Rect.Min.Y)*img.Stride + (b.Min.X-img.Rect.Min.X)*4
			dstRow := y * w
			for x := 0; x < w; x++ {
				p := rowOff + x*4
				rBuf[dstRow+x] = srgbToLinear[img.Pix[p]]
				gBuf[dstRow+x] = srgbToLinear[img.Pix[p+1]]
				bBuf[dstRow+x] = srgbToLinear[img.Pix[p+2]]
			}
		}
	case *image.NRGBA:
		for y := 0; y < h; y++ {
			rowOff := (b.Min.Y+y-img.Rect.Min.Y)*img.Stride + (b.Min.X-img.Rect.Min.X)*4
			dstRow := y * w
			for x := 0; x < w; x++ {
				p := rowOff + x*4
				rBuf[dstRow+x] = srgbToLinear[img.Pix[p]]
				gBuf[dstRow+x] = srgbToLinear[img.Pix[p+1]]
				bBuf[dstRow+x] = srgbToLinear[img.Pix[p+2]]
			}
		}
	default:
		for y := 0; y < h; y++ {
			dstRow := y * w
			for x := 0; x < w; x++ {
				r, g, bl, _ := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
				rBuf[dstRow+x] = srgbToLinear[r>>8]
				gBuf[dstRow+x] = srgbToLinear[g>>8]
				bBuf[dstRow+x] = srgbToLinear[bl>>8]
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
	)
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

			// Deepen shadows (contrast curve in linear light) + boost saturation so
			// colors stay lush and velvety instead of turning into muddy mid-gray fog.
			luma := 0.2126*rv + 0.7152*gv + 0.0722*bv
			rv = math.Pow(max(0, luma+(rv-luma)*sat), contrast)
			gv = math.Pow(max(0, luma+(gv-luma)*sat), contrast)
			bv = math.Pow(max(0, luma+(bv-luma)*sat), contrast)

			// Encode back to sRGB + Triangular PDF (TPDF) dither (~1.5 LSB) to kill banding.
			tpdfR := (hash01(ux, uy, 1) - hash01(ux, uy, 2)) * 1.5 / 255.0
			tpdfG := (hash01(ux, uy, 3) - hash01(ux, uy, 4)) * 1.5 / 255.0
			tpdfB := (hash01(ux, uy, 5) - hash01(ux, uy, 6)) * 1.5 / 255.0

			p := pixRow + x*4
			pix[p] = clampSRGB(math.Pow(max(0, rv*gain), invGamma) + tpdfR)
			pix[p+1] = clampSRGB(math.Pow(max(0, gv*gain), invGamma) + tpdfG)
			pix[p+2] = clampSRGB(math.Pow(max(0, bv*gain), invGamma) + tpdfB)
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
