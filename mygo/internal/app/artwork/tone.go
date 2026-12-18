package artwork

import (
	"image"
	"image/color"
	"log"
	"math"

	"github.com/egoist/mygo/ui"
)

// toneSide is the size of the picture that a tone is taken from.
const toneSide = 48

// plainTone is for a song without a cover.
var plainTone = color.RGBA{0x1c, 0x1c, 0x20, 0xff}

// Tone is the color of the current cover, dark enough for white text on it.
// Its methods are used on the main thread.
type Tone struct {
	load  func(path string, side int) (image.Image, error)
	post  func(func())
	path  string
	known map[string]color.RGBA
	color *ui.Signal[color.RGBA]
}

// NewTone returns the tone of the pictures that load reads, which it calls in
// the background. post runs a function on the main thread.
func NewTone(load func(path string, side int) (image.Image, error), post func(func())) *Tone {
	return &Tone{load: load, post: post, known: map[string]color.RGBA{"": plainTone}, color: ui.NewSignal(plainTone)}
}

// Color is the tone of the cover followed. The one before it stays while a
// cover loads.
func (t *Tone) Color() ui.Reader[color.RGBA] { return t.color }

// Follow goes to the tone of the picture in the file at path, or to a plain
// one for "".
func (t *Tone) Follow(path string) {
	t.path = path
	if c, ok := t.known[path]; ok {
		t.color.Set(c)
		return
	}
	go func() {
		c := plainTone
		img, err := t.load(path, toneSide)
		if err != nil {
			log.Printf("artwork: %s: %v", path, err)
		} else {
			c = deep(dominant(img))
		}
		t.post(func() {
			t.known[path] = c
			if t.path == path {
				t.color.Set(c)
			}
		})
	}()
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
