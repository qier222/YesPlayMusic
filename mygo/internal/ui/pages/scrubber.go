package pages

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
)

// The ticks of the scrubber, in DIPs.
const (
	tickCount     = 56
	tickStep      = 9.786
	tickHeight    = 3
	tickRight     = 20 // where the ticks end; the years are right of it
	tickLongest   = 17
	yearGap       = 6
	scrubberWidth = 44
	scrubberTop   = 24
)

// scrubber is a ruler of the whole list. It shows where the list is, and the
// list goes to where it is pressed.
type scrubber struct {
	timeline *ui.Memo[*songTimeline]
	scroll   *ui.ScrollState
	el       ui.Element

	over    *ui.Animated // 1 while the pointer is over it
	pointer ui.Point     // where it was last
	marks   []placedMark
	pressY  float32
	dragged bool
}

// placedMark is a year or an initial beside its tick, reading downwards from
// top to bottom.
type placedMark struct {
	markStart
	tick        int
	top, bottom float32
}

func yearScrubber(timeline *ui.Memo[*songTimeline], scroll *ui.ScrollState) {
	b := &scrubber{
		timeline: timeline, scroll: scroll,
		over: ui.NewAnimated(0, theme.Curve(120*time.Millisecond, theme.EaseOut)),
	}
	b.el = ui.Box().AccessHidden(true).Style(
		s.Position(s.Absolute), s.Right(24), s.Top(scrubberTop), s.Width(scrubberWidth), s.Height(tickCount*tickStep),
		s.Cursor(s.CursorPointer),
	).Draw(b.draw).OnPointerMove(func(x, y float32) {
		b.pointer = ui.Point{X: x, Y: y}
		b.el.Repaint()
	}).OnHover(func(in bool) {
		if in {
			b.over.Set(1)
		} else {
			b.over.Set(0)
		}
	}).OnPointer(b.press)

	ui.Watch(func() int { return tickAt(b.fraction()) }, func(int, int) { b.el.Repaint() })
	ui.Watch(b.over.Get, func(float32, float32) { b.el.Repaint() })
	ui.Watch(func() layout { return layout{timeline.Get(), scroll.MaxY()} }, func(layout, layout) {
		b.marks = nil
		b.el.Repaint()
	})
}

// layout is what the places of the years follow from.
type layout struct {
	timeline *songTimeline
	end      float32
}

func (b *scrubber) fraction() float32 {
	if end := b.scroll.MaxY(); end > 0 {
		return min(max(b.scroll.Y()/end, 0), 1)
	}
	return 0
}

// press goes to the year or tick pressed, or follows a drag.
func (b *scrubber) press(e ui.PointerEvent) {
	if e.Button != 0 {
		return
	}
	glide := ui.Animation{Duration: 420 * time.Millisecond, Ease: ui.EaseOut}
	switch e.Kind {
	case ui.PointerPress:
		b.pressY, b.dragged = e.Y, false
	case ui.PointerMove:
		if b.dragged = b.dragged || float32(math.Abs(float64(e.Y-b.pressY))) >= tickHeight; b.dragged {
			at := min(max((e.Y-tickHeight/2.)/((tickCount-1)*tickStep), 0), 1)
			b.scroll.ScrollTo(0, at*b.scroll.MaxY(), glide)
		}
	case ui.PointerRelease:
		if !b.dragged {
			_, y, _ := b.target(ui.Point{X: e.X, Y: e.Y})
			b.scroll.ScrollTo(0, y, glide)
		}
	}
}

// target is the tick at p, how far down the list it is, and the section there.
func (b *scrubber) target(p ui.Point) (tick int, y float32, at section) {
	tick = min(max(int(math.Round(float64((p.Y-tickHeight/2.)/tickStep))), 0), tickCount-1)
	for _, mark := range b.marks {
		onLabel := p.X >= tickRight && p.Y >= mark.top-2 && p.Y <= mark.bottom+2
		if onLabel || mark.tick == tick {
			return mark.tick, mark.y, mark.section
		}
	}
	y = float32(tick) / (tickCount - 1) * b.scroll.MaxY()
	return tick, y, b.timeline.Peek().sectionAt(y)
}

func tickAt(fraction float32) int { return int(math.Round(float64(fraction) * (tickCount - 1))) }

// middle is the middle of a tick.
func middle(tick int) float32 { return float32(tick)*tickStep + tickHeight/2. }

func (b *scrubber) draw(p *ui.Painter, r ui.Rect) {
	label := func(size float32) s.Attr { return theme.Text(size, 600, theme.Body) }
	if b.marks == nil {
		b.placeMarks(func(text string) float32 { return p.ShapeText(text, label(10), 0).Width })
	}
	current, over := tickAt(b.fraction()), b.over.Peek()
	hovered, _, at := b.target(b.pointer)
	peak := middle(current)
	for i := range tickCount {
		away := float64(middle(i) - peak)
		width, alpha := 5+12*float32(math.Exp(-away*away/(2*26*26))), float32(0.28)
		switch i {
		case current:
			width, alpha = tickLongest, 1
		case hovered:
			width += (tickLongest - width) * over
			alpha += (0.6 - alpha) * over
		}
		tick := ui.Rect{X: r.X + tickRight - width, Y: r.Y + float32(i)*tickStep, W: width, H: tickHeight}
		p.Fill(tick, inkOf(alpha), tickHeight/2.)
	}

	var arrow ui.Path
	arrow.MoveTo(r.X+tickRight-26, r.Y+peak-5)
	arrow.LineTo(r.X+tickRight-26, r.Y+peak+5)
	arrow.LineTo(r.X+tickRight-21, r.Y+peak)
	arrow.Close()
	p.FillPath(&arrow, inkOf(1))

	if over > 0 && hovered != current {
		text := p.ShapeText(at.short, label(11), 0)
		p.Text(text, r.X+tickRight-21-text.Width, r.Y+middle(hovered)-text.Height/2, inkOf(0.9*over))
	}
	for _, mark := range b.marks {
		text := p.ShapeText(mark.mark, label(10), 0)
		// Turned a quarter clockwise, what was its left is at the top.
		p.Transform(ui.Matrix{B: 1, C: -1, X: r.X + 33 + text.Height, Y: r.Y + mark.top}, func() {
			p.Text(text, 0, 0, inkOf(0.4))
		})
	}
}

// placeMarks puts each mark beside its tick, but for those without room.
func (b *scrubber) placeMarks(width func(string) float32) {
	b.marks = []placedMark{}
	end := b.scroll.MaxY()
	if end <= 0 {
		return
	}
	for _, start := range b.timeline.Peek().marks() {
		mark := placedMark{markStart: start, tick: tickAt(min(start.y/end, 1))}
		length := width(start.mark)
		mark.top = min(max(middle(mark.tick)-length/2, 0), tickCount*tickStep-length)
		mark.bottom = mark.top + length
		if n := len(b.marks); n > 0 && mark.top < b.marks[n-1].bottom+yearGap {
			continue
		}
		b.marks = append(b.marks, mark)
	}
}

func inkOf(alpha float32) s.Color { return theme.Ink.Alpha(alpha) }
