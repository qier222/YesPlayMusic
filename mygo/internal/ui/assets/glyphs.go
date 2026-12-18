package assets

import (
	"image"
	"image/color"
	"math"
)

// Glyph is a button of the Windows taskbar, drawn as the Flutter version
// draws it, on 24×24 units.
type Glyph int

const (
	GlyphPrevious Glyph = iota
	GlyphPlay
	GlyphPause
	GlyphNext
	GlyphHeart
	GlyphHeartFilled
)

type point struct{ x, y float64 }

// figure is a closed line as wide as stroke with round joins, filled or not.
type figure struct {
	line   []point
	stroke float64
	filled bool
}

var figures = map[Glyph][]figure{
	GlyphPrevious: {
		{[]point{{19.4, 7.4}, {13, 12}, {19.4, 16.6}}, 2.6, true},
		{[]point{{11, 7.4}, {4.6, 12}, {11, 16.6}}, 2.6, true},
	},
	GlyphNext: {
		{[]point{{4.6, 7.4}, {11, 12}, {4.6, 16.6}}, 2.6, true},
		{[]point{{13, 7.4}, {19.4, 12}, {13, 16.6}}, 2.6, true},
	},
	GlyphPlay: {{[]point{{8, 6.6}, {17.8, 12}, {8, 17.4}}, 4.4, true}},
	// Two bars of 3.5×14 with corners of 1.6.
	GlyphPause: {
		{[]point{{8.1, 6.6}, {8.4, 6.6}, {8.4, 17.4}, {8.1, 17.4}}, 3.2, true},
		{[]point{{15.6, 6.6}, {15.9, 6.6}, {15.9, 17.4}, {15.6, 17.4}}, 3.2, true},
	},
	GlyphHeart:       {{heart(), 1.6, false}},
	GlyphHeartFilled: {{heart(), 1.5, true}},
}

func heart() []point {
	at := point{12, 20}
	line := []point{at}
	for _, c := range [][3]point{
		{{12, 20}, {3, 14.6}, {3, 8.9}}, {{3, 6.2}, {5.1, 4}, {7.7, 4}}, {{9.6, 4}, {11.2, 5.1}, {12, 6.8}},
		{{12.8, 5.1}, {14.4, 4}, {16.3, 4}}, {{18.9, 4}, {21, 6.2}, {21, 8.9}}, {{21, 14.6}, {12, 20}, {12, 20}},
	} {
		const steps = 16
		for i := 1; i <= steps; i++ {
			t := float64(i) / steps
			u := 1 - t
			a, b, d, e := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
			line = append(line, point{a*at.x + b*c[0].x + d*c[1].x + e*c[2].x, a*at.y + b*c[0].y + d*c[1].y + e*c[2].y})
		}
		at = c[2]
	}
	return line
}

// far is how far p is outside the figure's ink, below 0 inside it.
func (f figure) far(p point) float64 {
	near, inside := math.Inf(1), false
	for i, a := range f.line {
		b := f.line[(i+1)%len(f.line)]
		dx, dy := b.x-a.x, b.y-a.y
		t := 0.0
		if l := dx*dx + dy*dy; l > 0 {
			t = min(max(((p.x-a.x)*dx+(p.y-a.y)*dy)/l, 0), 1)
		}
		near = min(near, math.Hypot(p.x-a.x-t*dx, p.y-a.y-t*dy))
		if (a.y > p.y) != (b.y > p.y) && p.x < a.x+(p.y-a.y)*dx/dy {
			inside = !inside
		}
	}
	if f.filled && inside {
		near = -near
	}
	return near - f.stroke/2
}

// Image draws the glyph size pixels wide, in ink for a light or a dark
// taskbar. A filled heart is always the red of liked songs.
func (g Glyph) Image(size int, light bool) image.Image {
	ink := color.NRGBA{0xf7, 0xf7, 0xf8, 0xff}
	switch {
	case g == GlyphHeartFilled:
		ink = color.NRGBA{0xff, 0x5c, 0x7a, 0xff}
	case light:
		ink = color.NRGBA{0x18, 0x18, 0x1b, 0xff}
	}
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	scale := float64(size) / 24
	for y := range size {
		for x := range size {
			p := point{(float64(x) + 0.5) / scale, (float64(y) + 0.5) / scale}
			far := math.Inf(1)
			for _, f := range figures[g] {
				far = min(far, f.far(p))
			}
			if cover := min(max(0.5-far*scale, 0), 1); cover > 0 {
				c := ink
				c.A = uint8(math.Round(cover * 255))
				img.SetNRGBA(x, y, c)
			}
		}
	}
	return img
}
