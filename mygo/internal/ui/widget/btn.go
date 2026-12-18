package widget

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
)

// BtnSize is a size of capsule button: L 48, M 40, S 32.
type BtnSize struct{ height, padX, icon, gap, font float32 }

var (
	BtnL = BtnSize{48, 18, 20, 8, 14}
	BtnM = BtnSize{40, 18, 20, 8, 14}
	BtnS = BtnSize{32, 12, 16, 6, 13}
)

// BtnKind is the colors of a capsule button.
type BtnKind int

const (
	Secondary BtnKind = iota
	Primary
	Danger
)

func (k BtnKind) look() pillLook {
	switch k {
	case Primary:
		return strongLook
	case Danger:
		return dangerLook
	}
	return softLook
}

// Btn is a capsule button of a label and an icon before it, "" for none.
// enabled may be nil for always; expand fills the width given.
func Btn(label, icon string, size BtnSize, kind BtnKind, enabled func() bool, expand bool, click func()) ui.Element {
	look := kind.look()
	off := func() bool { return enabled != nil && !enabled() }
	b := ui.ButtonBase().Label(label).Disabled(off).OnClick(click).Group()
	b.Style(Press(0.95), s.NoShrink(!expand), s.When(off, s.Opacity(0.4)))
	if expand {
		b.Style(s.Grow(1), s.Basis(0))
	}
	b.Children(func() {
		ui.Row().Style(
			s.Height(size.height), s.PaddingX(size.padX), s.Gap(size.gap), s.Align(s.Center), s.Justify(s.Center),
			s.Radius(size.height/2), s.Background(look.plain), s.Width(func() s.Length {
				if expand {
					return s.Fill
				}
				return s.Auto
			}()),
			s.GroupHover(s.Background(look.hover)), s.GroupPressed(s.Background(look.pressed)), theme.FadeColors,
		).Children(func() {
			if icon != "" {
				Icon(icon, int(size.icon), look.text)
			}
			ui.Text(label).Style(theme.Text(size.font, 700, theme.Semi), s.TextColor(look.text), s.MinWidth(0))
		})
	})
	return b
}

// RoundBtn is a round button of an icon, 32 across.
func RoundBtn(icon, tip string, click func()) ui.Element {
	b := ui.ButtonBase().Label(tip).OnClick(click).Group()
	b.Style(Press(0.92), s.NoShrink(true)).Children(func() {
		ui.Row().Style(
			s.Size(32), s.Radius(16), s.Align(s.Center), s.Justify(s.Center), s.Background(softLook.plain),
			s.GroupHover(s.Background(softLook.hover)), s.GroupPressed(s.Background(softLook.pressed)), theme.FadeColors,
		).Children(func() { Icon(icon, 16, theme.Ink) })
	})
	return b
}

// Badge is a small tag after a name; accented ones are in the accent color.
func Badge(label string, accented bool) {
	bg, fg, weight := s.RGBA(255, 255, 255, 0.12), s.RGBA(255, 255, 255, 0.8), 600
	if accented {
		bg, fg, weight = theme.Accent, theme.Ground, 700
	}
	ui.Row().Style(s.Height(20), s.PaddingX(6), s.Radius(6), s.Align(s.Center), s.Background(bg), s.NoShrink(true)).
		Children(func() { ui.Text(label).Style(theme.Text(11, weight, theme.Body), s.TextColor(fg)) })
}

// Chip is a tag of a capability, 28 high.
func Chip(label string) {
	ui.Row().Style(s.Height(28), s.PaddingX(12), s.Radius(14), s.Align(s.Center), s.Background(s.RGBA(255, 255, 255, 0.08))).
		Children(func() { ui.Text(label).Style(theme.Text(13, 500, theme.Body), s.TextColor(theme.Ink)) })
}
