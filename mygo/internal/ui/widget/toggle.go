package widget

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
)

// Toggle is a switch, on when on says so, whose knob moves with a spring and
// stretches while pressed. Without set it cannot be changed.
func Toggle(label string, on func() bool, set func(bool)) ui.Element {
	slide := ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: theme.Curve(320*time.Millisecond, theme.Springy(0.2))})
	stretch := ui.Animate(&ui.Transition{Width: true, Pose: true, Animation: theme.Curve(120*time.Millisecond, ui.Linear)})
	b := ui.ButtonBase().Label(label).AccessSelected(on)
	knob := s.Of(s.Width(20), s.Height(20), s.Radius(10), stretch)
	if set == nil {
		b.Disabled(true).Style(s.Opacity(0.45))
	} else {
		b.OnClick(func() { set(!ui.Untrack(on)) })
		knob = s.Of(knob, s.GroupPressed(s.Width(24)), s.When(on, s.GroupPressed(s.Width(24), s.Translate(-4, 0))))
	}
	return b.Group().Style(s.NoShrink(true)).Children(func() {
		ui.Box().Style(s.Width(44), s.Height(26), s.Radius(13), s.Background(theme.Raised), s.When(on, s.Background(theme.Accent)), slide).
			Children(func() {
				ui.Box().Style(s.Position(s.Absolute), s.Top(3), s.Left(3), s.When(on, s.Translate(18, 0)), slide).Children(func() {
					ui.Box().Style(knob, s.Background(theme.Muted), s.When(on, s.Background(theme.Ground)))
				})
			})
	})
}
