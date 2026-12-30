package nowplaying

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

const (
	barHeight = 72
	barRadius = 24
)

// barButton is a button of the bar, dark on the color of the cover.
var barButton = widget.SegmentLook{
	Width: 58, Height: barHeight, Radius: barRadius,
	Box: s.Of(), Rest: black(0.22), Hover: black(0.42), DotTop: 54,
}

// bar is the controls at the bottom.
func (n *Page) bar(c *controls) {
	pb := n.Playback
	button := barButton
	button.Space = n.Space
	fixed := func(icon, label string, color s.Color) func() widget.SegmentState {
		return func() widget.SegmentState { return widget.SegmentState{Icon: icon, Label: label, Color: color} }
	}
	ui.Row().PassThrough(true).IgnoreInput(c.gone).AccessHidden(c.gone).Style(
		s.Position(s.Absolute), s.Left(margin), s.Right(margin), s.Bottom(barBottom), s.Gap(8), s.Align(s.End),
		ui.LiveOpacity(func() float32 { return 1 - c.hidden.Get() }),
	).Children(func() {
		widget.Segment(button, 24, n.collapse, fixed("chevron-down", l10n.ActionCollapse(), theme.White))
		n.progress(c)
		widget.Segment(button, 24, pb.ToggleShuffle, func() widget.SegmentState {
			return widget.ShuffleState(pb, theme.Accent, theme.White)
		})
		look := button
		look.Rest, look.Hover, look.DotTop = black(0), black(0.12), 0
		ui.Row().Style(
			s.NoShrink(true), s.Radius(barRadius), s.Overflow(s.Clip), s.Background(theme.White),
		).Children(func() {
			widget.Segment(look, 28, pb.Previous, fixed("previous", l10n.ActionPrevious(), theme.Ground))
			widget.Segment(look, 36, pb.Toggle, func() widget.SegmentState { return widget.PlayState(pb, theme.Ground) })
			widget.Segment(look, 28, pb.Next, fixed("next", l10n.ActionNext(), theme.Ground))
		})
		widget.Segment(button, 24, pb.CycleRepeat, func() widget.SegmentState {
			return widget.RepeatState(pb, theme.Accent, theme.White)
		})
		ui.Show(func() bool { return pb.Current().Get().FromPlugin() }, n.heart)
		widget.Volume(pb, widget.VolumeLook{
			Width: button.Width, Height: barHeight, Radius: barRadius, Box: s.Background(black(0.22)),
			Fill: theme.White, Icon: theme.White, IconFilled: theme.Ground,
			Number: func(filled, _ bool) s.Color {
				if filled {
					return theme.Ground
				}
				return white(0.85)
			},
		}, n.NaturalScrolling)
		if n.FullScreen != nil && n.ToggleFullScreen != nil {
			ui.Show(n.FullScreen.Get, func() {
				widget.Segment(button, 24, func() {
					if n.FullScreen.Peek() {
						n.ToggleFullScreen()
					}
				}, fixed("exit-full-screen", l10n.ActionExitFullScreen(), theme.White))
			})
		}
		n.more(widget.Segment(button, 24, nil, fixed("more", l10n.ActionMore(), theme.White)))
	})
}

// progress writes the times in white, and in black where the part played is
// under them: an edge within a digit splits it.
func (n *Page) progress(c *controls) {
	times := s.Of(theme.Text(14, 700, theme.Body), theme.Digits)
	var b *widget.Progress
	b = widget.NewProgress(n.Playback, widget.ProgressLook{
		Box:       s.Of(s.Grow(1), s.Height(barHeight), s.Background(black(0.22))),
		Radius:    barRadius,
		LineInset: 14,
		Played:    theme.White,
		Ahead:     white(0.25),
		Pointer:   theme.White,
		Tip:       s.Background(black(0.75)),
		Moved:     c.wake,
		Over: func(p *ui.Painter, r ui.Rect, x float32) {
			elapsed, total := p.ShapeText(ui.Untrack(b.Elapsed), times, 0), p.ShapeText(ui.Untrack(b.Total), times, 0)
			write := func(c s.Color) {
				p.Text(elapsed, r.X+25, r.Y+(r.H-elapsed.Height)/2, c)
				p.Text(total, r.X+r.W-24-total.Width, r.Y+(r.H-total.Height)/2, c)
			}
			p.Clip(ui.Rect{X: x, Y: r.Y, W: r.X + r.W - x, H: r.H}, 0, func() { write(theme.White) })
			p.Clip(ui.Rect{X: r.X, Y: r.Y, W: x - r.X, H: r.H}, 0, func() { write(theme.Ground) })
		},
	})
	b.View(func() {})
	ui.Watch(b.Elapsed, func(string, string) { b.Repaint() })
	ui.Watch(b.Total, func(string, string) { b.Repaint() })
}

// heart likes the current song.
func (n *Page) heart() {
	liked := func() bool {
		t := n.Playback.Current().Get()
		return t != nil && n.Likes.Has(t.Key())
	}
	toggle := func() {
		if t := n.Playback.Current().Peek(); t != nil {
			n.Likes.Toggle(t.Key())
		}
	}
	look := barButton
	look.Space = n.Space
	look.PopOn = liked
	widget.Segment(look, 24, toggle, func() widget.SegmentState {
		if liked() {
			return widget.SegmentState{Icon: "heart-filled", Label: widget.HeartLabel(true), Color: widget.Heart}
		}
		return widget.SegmentState{Icon: "heart", Label: widget.HeartLabel(false), Color: theme.White}
	})
}
