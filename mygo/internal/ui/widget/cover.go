package widget

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/artwork"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
)

// Cover shows the picture in the file at path in a square of side. The square
// is a plain one while the picture loads, or without one.
func Cover(art *artwork.Artwork, path string, side, radius float32) {
	pixels := int(math.Ceil(float64(side * ui.Current().Scale().Peek())))
	cover(art, path, pixels, s.Of(s.Size(side), s.NoShrink(true)), s.Of(s.Radius(radius)))
}

// pictureSide is enough for a cover as large as a window has room for. One
// size for all windows saves making another each time a window changes.
const pictureSide = 1536

// Picture shows the picture in the file at path as large as what it is in: for
// the one large cover of a page.
func Picture(art *artwork.Artwork, path string, radius func() float32) {
	cover(art, path, pictureSide, s.Of(s.Size(s.Fill)), s.Of(s.Radius(radius)))
}

// cardStep is the step of pixels that Card reads pictures in, so that a window
// changing size does not read them all again. cardGrow is the most a card grows
// its picture by, as the pointer comes over it.
const (
	cardStep = 128
	cardGrow = 1.05
)

// cardAhead and cardBeside are how far above or below what shows and to its
// sides a card has its picture, in DIPs, for it to be there by the time it
// shows. The hundreds of cards of a page further away take no memory for
// theirs.
const (
	cardAhead  = 700
	cardBeside = 300
)

// cardPixels is how large to read a picture for a box, no larger than Picture
// reads one.
func cardPixels(side, scale float32) int {
	px := math.Ceil(float64(side * scale * cardGrow))
	return min(int(math.Ceil(px/cardStep))*cardStep, pictureSide)
}

// Card shows the picture in the file at path as large as what it is in, read
// no larger than it shows: for the cards of a grid, of which many show. side is
// the longer side of what it is in; nil measures that, which takes a frame.
func Card(art *artwork.Artwork, path string, side, radius func() float32) {
	box := ui.Box().Style(s.Size(s.Fill), s.Radius(radius), s.Background(theme.Raised))
	if path == "" {
		return
	}
	if size := box.Size(); side == nil {
		side = func() float32 { return max(size.Get().Width, size.Get().Height) }
	}
	scale := ui.Current().Scale()
	near := box.InView(ui.InViewOptions{Margin: s.Edges{Top: cardAhead, Bottom: cardAhead, Left: cardBeside, Right: cardBeside}})
	bitmap, drop := growing(art, path, func() int {
		if !near.Get() {
			return 0
		}
		return cardPixels(side(), scale.Get())
	})
	ui.Watch(near.Get, func(in, _ bool) {
		if !in && !art.Covered() {
			drop()
		}
	})
	box.Children(func() {
		ui.Image(func() ui.ImageSource {
			if b := bitmap(); b != nil {
				return b
			}
			return nil
		}).Fit(ui.Cover).Style(s.Size(s.Fill), s.Radius(radius))
	})
}

// growing is the picture in the file at path, its shorter side at most pixels.
// Where it has to be larger, the smaller one shows until the larger is read;
// one larger than needed stays, until drop lets go of them.
func growing(art *artwork.Artwork, path string, pixels func() int) (picture func() *ui.Bitmap, drop func()) {
	type reading struct {
		pixels  int
		bitmap  ui.Reader[*ui.Bitmap]
		release func()
	}
	shown, next := ui.NewSignal(&reading{}), ui.NewSignal(&reading{})
	drop = func() {
		for _, r := range []*ui.Signal[*reading]{shown, next} {
			if old := r.Peek(); old.release != nil {
				r.Set(&reading{})
				old.release()
			}
		}
	}
	ui.Watch(pixels, func(n, _ int) {
		if n <= max(next.Peek().pixels, shown.Peek().pixels) {
			return
		}
		if late := next.Peek(); late.release != nil {
			late.release()
		}
		bitmap, release := art.Use(path, n)
		next.Set(&reading{n, bitmap, release})
	})
	ready := func() *reading {
		if r := next.Get(); r.bitmap != nil && r.bitmap.Get() != nil {
			return r
		}
		return nil
	}
	ui.Watch(ready, func(r, _ *reading) {
		if r == nil {
			return
		}
		old := shown.Peek()
		shown.Set(r)
		next.Set(&reading{})
		if old.release != nil {
			old.release()
		}
	})
	ui.OnCleanup(func() {
		for _, r := range []*reading{shown.Peek(), next.Peek()} {
			if r.release != nil {
				r.release()
			}
		}
	})
	return func() *ui.Bitmap {
		if r := shown.Get(); r.bitmap != nil {
			return r.bitmap.Get()
		}
		return nil
	}, drop
}

// cover rounds the picture itself rather than clips it by the box around it: a
// clip that moves, as with a page, may have to be drawn anew on the CPU each
// frame.
func cover(art *artwork.Artwork, path string, pixels int, shape, round s.Attr) {
	box := ui.Box().Style(shape, round, s.Background(theme.Raised))
	if path == "" {
		return
	}
	bitmap, release := art.Use(path, pixels)
	ui.OnCleanup(release)
	box.Children(func() {
		ui.Image(func() ui.ImageSource {
			if b := bitmap.Get(); b != nil {
				return b
			}
			return nil
		}).Fit(ui.Cover).Style(s.Size(s.Fill), round)
	})
}

// SquarePicture paints the middle square of the picture at path over its
// box, read pixels wide, drawn rather than cut out: a cut is a clip, which a
// 3D transform has to mask anew on the CPU each frame it moves. With mirror
// above 0 it paints that bottom share of the square upside down, as a
// reflection under it.
func SquarePicture(art *artwork.Artwork, path string, pixels int, mirror float32) {
	box := ui.Box().Style(s.Size(s.Fill), s.Background(theme.Raised))
	if path == "" {
		return
	}
	bitmap, release := art.Use(path, pixels)
	ui.OnCleanup(release)
	ui.Effect(func() {
		bitmap.Get()
		box.Repaint()
	})
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		b := bitmap.Peek()
		if b == nil {
			return
		}
		w, h := b.Size()
		side := float32(min(w, h))
		src := ui.Rect{X: (float32(w) - side) / 2, Y: (float32(h) - side) / 2, W: side, H: side}
		if mirror > 0 {
			src.Y, src.H = src.Y+side*(1-mirror), side*mirror
		}
		p.ImageRegion(b, src, r, ui.ImageOptions{FlipY: mirror > 0})
	})
}

// RoundPicture is the picture at path in a circle over its box, read pixels
// wide. The picture rounds its own corners, with no clip: see SquarePicture.
func RoundPicture(art *artwork.Artwork, path string, pixels int) {
	round := s.Radius(func() float32 { return 10000 })
	box := ui.Box().Style(s.Size(s.Fill), round, s.Background(theme.Raised))
	if path == "" {
		return
	}
	bitmap, release := art.Use(path, pixels)
	ui.OnCleanup(release)
	box.Children(func() {
		ui.Image(func() ui.ImageSource {
			if b := bitmap.Get(); b != nil {
				return b
			}
			return nil
		}).Fit(ui.Cover).Style(s.Size(s.Fill), round)
	})
}
