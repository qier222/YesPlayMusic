package widget

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/assets"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
)

// Heart is the color of a song liked.
var Heart = s.Hex("#FF5C7A")

// HeartLabel names the button that likes a song, liked or not.
func HeartLabel(liked bool) string {
	if liked {
		return l10n.ActionUnlike()
	}
	return l10n.ActionLike()
}

// HeartPop makes an icon pop as liked changes: up from larger when a song is
// liked, from smaller when it no longer is. It goes on the icon, whose button
// may shrink it as it is held too.
func HeartPop(liked func() bool) s.Attr {
	pop := ui.NewAnimated(1, ui.Animation{})
	ui.Watch(liked, func(on, _ bool) {
		from := float32(0.8)
		if on {
			from = 1.45
		}
		pop.Jump(from)
		pop.Animate(1, theme.Curve(420*time.Millisecond, theme.Springy(0.3)))
	})
	return ui.LivePose(func() s.Transform { return s.Transform{Scale: pop.Get()} })
}

// HeartButton likes a song, its icon of side size in a square of side box.
// off is the color of the icon while the song is not liked, and hover that
// under the pointer.
func HeartButton(liked func() bool, toggle func(), size int, box float32, off, hover s.Color) ui.Element {
	label := func() string { return HeartLabel(liked()) }
	icon := func() *ui.SVG {
		if liked() {
			return assets.Icon("heart-filled", size)
		}
		return assets.Icon("heart", size)
	}
	return ui.ButtonBase().Label(label).OnClick(toggle).Group().Style(
		s.Size(box), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
	).Children(func() {
		ui.Box().Style(HeartPop(liked)).Children(func() {
			ui.Icon(icon).Style(
				s.Size(float32(size)), s.TextColor(off), s.GroupHover(s.TextColor(hover)),
				s.When(liked, s.TextColor(Heart), s.GroupHover(s.TextColor(Heart))), theme.FadeColors, pressedIcon,
			)
		})
	})
}

// RoundHeart is the round button of 48 that saves what a detail page shows,
// red while it is saved.
func RoundHeart(on func() bool, label func() string, toggle func()) ui.Element {
	icon := func() *ui.SVG {
		if on() {
			return assets.Icon("heart-filled", 20)
		}
		return assets.Icon("heart", 20)
	}
	return ui.ButtonBase().Label(label).OnClick(toggle).Group().Style(Press(0.9), s.NoShrink(true)).
		Children(func() {
			ui.Row().Style(
				s.Size(48), s.Radius(24), s.Align(s.Center), s.Justify(s.Center),
				s.Background(softLook.plain), s.GroupHover(s.Background(softLook.hover)),
				s.GroupPressed(s.Background(softLook.pressed)), theme.FadeColors,
			).Children(func() {
				ui.Box().Style(HeartPop(on)).Children(func() {
					ui.Icon(icon).Style(s.Size(20), s.TextColor(theme.Ink), s.When(on, s.TextColor(Heart)), theme.FadeColors)
				})
			})
		})
}
