package widget

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
)

// ComeIn fades an element in, upwards, after a delay.
func ComeIn(el ui.Element, delay time.Duration) {
	come := ui.NewAnimated(0, ui.Animation{Duration: 360 * time.Millisecond, Ease: theme.EaseOutCubic, Delay: delay})
	come.Set(1)
	el.Style(
		ui.LiveOpacity(come),
		ui.LivePose(func() s.Transform { return s.Transform{Y: (1 - come.Get()) * 12} }),
	)
}

// FadeIn fades an element in as it appears, as what a tab shows does.
func FadeIn(d time.Duration) s.Attr {
	return s.Of(ui.Animate(&ui.Transition{Opacity: true, Animation: theme.Curve(d, ui.Linear)}), s.Enter(s.Opacity(0)))
}
