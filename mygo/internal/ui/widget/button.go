// Package widget holds the controls that pages are built from.
package widget

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/assets"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
)

const pressTime = 220 * time.Millisecond

var (
	pressDown = ui.Animate(&ui.Transition{Pose: true, Animation: theme.Curve(pressTime, theme.EaseOut)})
	pressUp   = ui.Animate(&ui.Transition{Pose: true, Animation: theme.Curve(pressTime, theme.Springy(0.3))})
)

// Press makes a button shrink to scale while it is held, and spring back. It
// is the only thing that animates on its element: what changes color goes on
// one inside, with s.GroupHover.
func Press(scale float32) s.Attr {
	return s.Of(pressUp, s.Pressed(s.Scale(scale), pressDown))
}

// Icon shows an icon in a color, drawn for a size of 16, 20 or 24.
func Icon(name string, size int, color s.Color) ui.Element {
	return ui.Icon(assets.Icon(name, size)).Style(s.Size(float32(size)), s.TextColor(color), s.NoShrink(true))
}

// pillLook is the colors of a pill.
type pillLook struct{ plain, hover, pressed, text s.Color }

var (
	strongLook = pillLook{theme.Ink, theme.White, s.Hex("#E4E4E7"), theme.Ground}
	softLook   = pillLook{s.RGBA(255, 255, 255, 0.08), s.RGBA(255, 255, 255, 0.12), s.RGBA(255, 255, 255, 0.04), theme.Ink}
)

// PlayPill is the button that plays all of a page.
func PlayPill(play func()) {
	pill("play", l10n.ActionPlay(), play, strongLook)
}

// TogglePill is a PlayPill that pauses while playing.
func TogglePill(playing func() bool, toggle func()) {
	ui.DynamicOn(playing, func(on bool) {
		if on {
			pill("pause", l10n.ActionPause(), toggle, strongLook)
		} else {
			pill("play", l10n.ActionPlay(), toggle, strongLook)
		}
	})
}

// SoftPill is a button for what is second to do on a page.
func SoftPill(icon, label string, click func()) {
	pill(icon, label, click, softLook)
}

func pill(icon, label string, click func(), look pillLook) {
	ui.ButtonBase().Label(label).OnClick(click).Group().Style(Press(0.95)).Children(func() {
		ui.Row().Style(
			s.Height(40), s.PaddingX(18), s.Gap(8), s.Align(s.Center), s.Radius(20), s.NoShrink(true),
			s.Background(look.plain),
			s.GroupHover(s.Background(look.hover)),
			s.GroupPressed(s.Background(look.pressed)),
			theme.FadeColors,
		).Children(func() {
			if icon != "" {
				Icon(icon, 20, look.text)
			}
			ui.Text(label).Style(theme.Text(14, 700, theme.Semi), s.TextColor(look.text))
		})
	})
}

// Button is a soft button of text.
func Button(label string, click func()) {
	pill("", label, click, softLook)
}
