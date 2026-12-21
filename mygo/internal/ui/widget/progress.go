package widget

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
)

// ProgressLook is how the progress of a song looks where it is.
type ProgressLook struct {
	Box       s.Attr  // its size, background and shadow
	Radius    float32 // of its corners
	LineInset float32 // above and below the line while it is dragged
	Played    s.Color // the part played
	Ahead     s.Color // from there to the pointer
	Pointer   s.Color // the line at the pointer
	Tip       s.Attr  // the background of the time at the pointer
	// Over paints over the parts, which meet at x.
	Over func(p *ui.Painter, r ui.Rect, x float32)
	// Moved is called as the pointer moves over the bar or drags it.
	Moved func()
}

// Progress shows how far the song is, and is dragged to go elsewhere.
type Progress struct {
	pb       *playback.Playback
	look     ProgressLook
	el       ui.Element
	size     ui.Reader[ui.Size]
	pointer  *ui.Signal[float32] // x of the pointer over it, below 0 for none
	dragging *ui.Signal[bool]
}

// NewProgress makes a progress for View to show.
func NewProgress(pb *playback.Playback, look ProgressLook) *Progress {
	return &Progress{pb: pb, look: look, pointer: ui.NewSignal[float32](-1), dragging: ui.NewSignal(false)}
}

// View shows it, with what inside makes on it.
func (b *Progress) View(inside func()) {
	scale := ui.Current().Scale()
	ui.Box().Ref(&b.el).Role(ui.RoleSlider).Label(l10n.Progress()).
		Range(0, 1, b.fraction).Value(b.Elapsed).
		Style(b.look.Box, s.Radius(b.look.Radius), s.Cursor(s.CursorPointer)).
		Draw(b.draw).
		OnPointerMove(func(x, _ float32) { b.pointer.Set(x); b.moved() }).
		OnHover(func(in bool) {
			if !in {
				b.pointer.Set(-1)
			}
		}).
		OnPointer(b.drag).
		Children(func() {
			b.size = b.el.Size()
			inside()
			b.tip()
		})

	// The position comes many times a second. Only a change that shows paints.
	ui.Watch(func() int { return int(b.fraction()*float64(b.size.Get().Width*scale.Get()) + 0.5) }, func(int, int) { b.el.Repaint() })
	ui.Watch(b.pointer.Get, func(float32, float32) { b.el.Repaint() })
	ui.Watch(b.dragging.Get, func(bool, bool) { b.el.Repaint() })
}

// Elapsed is the time of the song, which follows a drag.
func (b *Progress) Elapsed() string { return l10n.Clock(b.pb.Position().Get()) }

// Total is how long the song is.
func (b *Progress) Total() string { return l10n.Clock(b.pb.Duration().Get()) }

// Touched is whether the pointer is over it or drags it.
func (b *Progress) Touched() bool { return b.pointer.Get() >= 0 || b.dragging.Get() }

func (b *Progress) fraction() float64 {
	return fractionOf(b.pb.Position().Get(), b.pb.Duration().Get())
}

func (b *Progress) drag(e ui.PointerEvent) {
	if e.Button != 0 {
		return
	}
	switch e.Kind {
	case ui.PointerPress:
		b.moved()
		b.dragging.Set(true)
		b.pb.Scrub(b.timeAt(e.X))
	case ui.PointerMove:
		b.moved()
		if b.dragging.Peek() {
			b.pb.Scrub(b.timeAt(e.X))
		}
	case ui.PointerRelease, ui.PointerCancel:
		if b.dragging.Peek() {
			b.dragging.Set(false)
			b.pb.Seek(b.pb.Position().Peek())
		}
	}
}

func (b *Progress) moved() {
	if b.look.Moved != nil {
		b.look.Moved()
	}
}

func (b *Progress) timeAt(x float32) time.Duration {
	at := min(max(float64(x)/float64(max(b.size.Peek().Width, 1)), 0), 1)
	return time.Duration(at * float64(b.pb.Duration().Peek()))
}

func (b *Progress) draw(p *ui.Painter, r ui.Rect) {
	played := r.W * float32(fractionOf(b.pb.Position().Peek(), b.pb.Duration().Peek()))
	pointer, dragging := b.pointer.Peek(), b.dragging.Peek()
	p.Clip(r, b.look.Radius, func() {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: played, H: r.H}, b.look.Played, 0)
		switch {
		case dragging:
			p.Fill(ui.Rect{X: r.X + played - 1, Y: r.Y + b.look.LineInset, W: 2, H: r.H - 2*b.look.LineInset}, theme.Accent, 1)
		case pointer >= 0:
			if pointer > played {
				p.Fill(ui.Rect{X: r.X + played, Y: r.Y, W: pointer - played, H: r.H}, b.look.Ahead, 0)
			}
			p.Fill(ui.Rect{X: r.X + pointer - 1, Y: r.Y, W: 2, H: r.H}, b.look.Pointer, 0)
		}
		if b.look.Over != nil {
			b.look.Over(p, r, r.X+played)
		}
	})
}

// tip tells the time under the pointer, over the bar.
func (b *Progress) tip() {
	const (
		height = 30
		gap    = 10
		room   = 80 // wider than any time, for the tip to be centered in
	)
	shown := func() bool { return b.pointer.Get() >= 0 && !b.dragging.Get() }
	last := ui.NewSignal[float32](0) // where the tip fades out
	ui.Watch(b.pointer.Get, func(x, _ float32) {
		if x >= 0 {
			last.Set(x)
		}
	})
	ui.Row().IgnoreInput(true).AccessHidden(true).Style(
		s.Position(s.Absolute), s.Top(-height-gap), s.Left(0), s.Width(room), s.Justify(s.Center),
		ui.LivePose(func() s.Transform { return s.Transform{X: last.Get() - room/2} }),
		s.Opacity(0), s.When(shown, s.Opacity(1)),
		ui.Animate(&ui.Transition{Opacity: true, Animation: theme.Curve(140*time.Millisecond, theme.EaseOut)}),
	).Children(func() {
		ui.Row().Style(s.Height(height), s.PaddingX(14), s.Radius(15), s.Align(s.Center), b.look.Tip).Children(func() {
			ui.Text(func() string { return l10n.Clock(b.timeAt(last.Get())) }).
				Style(theme.Text(12, 700, theme.Body), theme.Digits, s.TextColor(theme.Ink))
		})
	})
}

func fractionOf(position, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	return min(float64(position)/float64(duration), 1)
}

// Repaint paints it anew, for what Over draws.
func (b *Progress) Repaint() { b.el.Repaint() }
