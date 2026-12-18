package widget

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
)

// Spinner turns an arc of size across while something loads. It fades in
// after a moment, so that what comes at once shows none.
func Spinner(size float32) {
	arc := spinnerArc(size)
	turn := ui.Loop(900*time.Millisecond, ui.Linear)
	shown := ui.NewSignal(false)
	ui.Current().After(150*time.Millisecond, func() { shown.Set(true) })
	ui.Box().Role(ui.RoleProgress).Style(
		s.Size(size), s.NoShrink(true), s.Opacity(0), s.When(shown.Get, s.Opacity(1)),
		ui.Animate(&ui.Transition{Opacity: true, Animation: theme.Curve(200*time.Millisecond, ui.Linear)}),
	).Children(func() {
		ui.Icon(arc).Style(
			s.Size(size), s.TextColor(theme.Ink.Alpha(0.6)),
			ui.LivePose(func() s.Transform { return s.Transform{Rotate: 360 * turn.Get()} }),
		)
	})
}

// spinnerArc is an arc of size across, from the right on clockwise for seven
// tenths of a circle. A picture of it, as a path drawn by a Painter was
// missing from some frames.
func spinnerArc(size float32) *ui.SVG {
	const line = 2.5
	c, r := float64(size)/2, float64(size-line)/2
	sin, cos := math.Sincos(1.4 * math.Pi)
	return ui.MustParseSVG([]byte(fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %g %g" fill="none" stroke="currentColor" stroke-width="%g" stroke-linecap="round">`+
			`<path d="M%.3f %.3fA%.3f %.3f 0 1 1 %.3f %.3f"/></svg>`,
		size, size, line, c+r, c, r, r, c+r*cos, c+r*sin)))
}
