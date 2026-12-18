package cache

import (
	"image"
	"image/draw"
	"math"
)

// scaleDown is img with its shorter side at most side pixels. One that is
// small enough is only converted.
func scaleDown(img image.Image, side int) *image.RGBA {
	from := img.Bounds()
	w, h := from.Dx(), from.Dy()
	short := min(w, h)
	if short <= side {
		to := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.Draw(to, to.Bounds(), img, from.Min, draw.Src)
		return to
	}
	return resize(img, max(w*side/short, 1), max(h*side/short, 1))
}

// taps are the pixels of a line that make one pixel of the smaller line: those
// from first on, each by its weight. The weights add up to 1.
type taps struct {
	first   int
	weights []float32
}

// catmullRom is the filter of golang.org/x/image/draw.CatmullRom.
func catmullRom(t float64) float64 {
	if t < 1 {
		return (1.5*t-2.5)*t*t + 1
	}
	if t < 2 {
		return ((-0.5*t+2.5)*t-4)*t + 2
	}
	return 0
}

// tapsFor are the taps of each pixel of a line of from pixels made to.
func tapsFor(from, to int) []taps {
	out := make([]taps, to)
	scale := float64(from) / float64(to)
	widen := max(scale, 1)
	for i := range out {
		center := (float64(i)+0.5)*scale - 0.5
		first := max(int(math.Ceil(center-2*widen)), 0)
		last := min(int(math.Floor(center+2*widen)), from-1)
		weights, sum := make([]float32, last-first+1), 0.0
		for j := first; j <= last; j++ {
			w := catmullRom(math.Abs(center-float64(j)) / widen)
			weights[j-first] = float32(w)
			sum += w
		}
		for j := range weights {
			weights[j] /= float32(sum)
		}
		out[i] = taps{first, weights}
	}
	return out
}

// resize scales img to w×h by the Catmull-Rom filter. draw.CatmullRom holds
// every line of img at the new width as it does, 141 MB for a cover of 3000
// pixels made 1536; this holds only the few lines that the next one is made
// of.
func resize(img image.Image, w, h int) *image.RGBA {
	from := img.Bounds()
	columns, rows := tapsFor(from.Dx(), w), tapsFor(from.Dy(), h)
	held := 0
	for _, r := range rows {
		held = max(held, len(r.weights))
	}
	lines := make([][]float32, held) // line y of img is in lines[y%held]
	for i := range lines {
		lines[i] = make([]float32, 4*w)
	}
	line := image.NewRGBA(image.Rect(0, 0, from.Dx(), 1))
	sums := make([]float32, 4*w)
	to := image.NewRGBA(image.Rect(0, 0, w, h))
	next := 0 // the first line of img not read yet
	for y, r := range rows {
		for end := r.first + len(r.weights); next < end; next++ {
			if next < r.first {
				continue
			}
			draw.Draw(line, line.Bounds(), img, image.Pt(from.Min.X, from.Min.Y+next), draw.Src)
			narrow(lines[next%held], line.Pix, columns)
		}
		clear(sums)
		for i, weight := range r.weights {
			src := lines[(r.first+i)%held]
			for x, v := range src[:len(sums)] {
				sums[x] += weight * v
			}
		}
		store(to.Pix[y*to.Stride:][:4*w], sums)
	}
	return to
}

// narrow scales a line of pixels to the width of columns.
func narrow(to []float32, from []uint8, columns []taps) {
	for x, c := range columns {
		src := from[4*c.first:][:4*len(c.weights)]
		var r, g, b, a float32
		for i, w := range c.weights {
			p := src[4*i:][:4]
			r += w * float32(p[0])
			g += w * float32(p[1])
			b += w * float32(p[2])
			a += w * float32(p[3])
		}
		p := to[4*x:][:4]
		p[0], p[1], p[2], p[3] = r, g, b, a
	}
}

// store writes premultiplied pixels, whose colors are at most their alpha.
func store(to []uint8, from []float32) {
	for i := 0; i+3 < len(to); i += 4 {
		src, p := from[i:][:4], to[i:][:4]
		a := min(max(src[3], 0), 255)
		p[0] = uint8(min(max(src[0], 0), a) + 0.5)
		p[1] = uint8(min(max(src[1], 0), a) + 0.5)
		p[2] = uint8(min(max(src[2], 0), a) + 0.5)
		p[3] = uint8(a + 0.5)
	}
}
