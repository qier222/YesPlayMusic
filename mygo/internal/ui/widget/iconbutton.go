package widget

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
)

// IconButton is a round button of an icon, on a soft background. Without
// click it is for a menu to open from.
func IconButton(icon, tip string, side float32, click func()) ui.Element {
	return iconButton(icon, tip, side, nil, nil, 1, click)
}

// IconButtonUnless is an IconButton that does nothing while off, and shows
// only the share dim of its color.
func IconButtonUnless(off func() bool, dim float32, icon, tip string, side float32, click func()) ui.Element {
	return iconButton(icon, tip, side, nil, off, dim, click).Disabled(off)
}

// lightCoverLook is that of a soft button on a light cover.
var lightCoverLook = pillLook{s.RGBA(0, 0, 0, 0.08), s.RGBA(0, 0, 0, 0.12), s.RGBA(0, 0, 0, 0.04), theme.Ground}

// CoverIconButton is an IconButton of 40 on a cover's color, dark on a light
// one. Without click it is for a menu to open from.
func CoverIconButton(icon, tip string, light func() bool, click func()) ui.Element {
	return iconButton(icon, tip, 40, light, nil, 1, click)
}

func iconButton(icon, tip string, side float32, light, off func() bool, dim float32, click func()) ui.Element {
	b := ui.ButtonBase().Label(tip)
	if click != nil {
		b.OnClick(click)
	}
	face := func(look pillLook) {
		row := ui.Row().Style(
			s.Size(side), s.Radius(side/2), s.Align(s.Center), s.Justify(s.Center),
			s.Background(look.plain), s.GroupHover(s.Background(look.hover)),
			s.GroupPressed(s.Background(look.pressed)), theme.FadeColors,
		)
		size := 20
		if side <= 32 {
			size = 16
		}
		var picture ui.Element
		row.Children(func() {
			picture = Icon(icon, size, look.text).Style(s.Translate(opticalShift(icon), 0))
		})
		if off != nil {
			// Dim by color: in a layer of its own (Opacity) the icon may
			// show as a piece of another one, from where the atlas of icons
			// had it before.
			ground := s.Background(look.plain.Alpha(dim))
			row.Style(s.When(off, ground, s.GroupHover(ground), s.GroupPressed(ground)))
			picture.Style(s.When(off, s.TextColor(look.text.Alpha(dim))))
		}
	}
	held := float32(0.92)
	if side == 48 { // of a detail page
		held = 0.9
	}
	b.Group().Style(Press(held), s.NoShrink(true)).Children(func() {
		if light == nil {
			face(softLook)
			return
		}
		ui.DynamicOn(light, func(l bool) {
			if l {
				face(lightCoverLook)
			} else {
				face(softLook)
			}
		})
	})
	return b
}

// opticalShift centers an icon that points to a side to the eye.
func opticalShift(icon string) float32 {
	switch icon {
	case "next":
		return 1.5
	case "previous":
		return -1.5
	}
	return 0
}

// BackButton goes back to the page before.
func BackButton(back func()) ui.Element {
	return IconButton("chevron-left", l10n.ActionBack(), 40, back)
}

// TallPlayPill is the button that plays all of a detail page.
func TallPlayPill(play func()) {
	tallPill("play", l10n.ActionPlay(), play, strongLook)
}

// TallSoftPill is a quieter button beside TallPlayPill.
func TallSoftPill(icon, label string, click func()) {
	tallPill(icon, label, click, softLook)
}

func tallPill(icon, label string, click func(), look pillLook) {
	ui.ButtonBase().Label(label).OnClick(click).Group().Style(Press(0.95)).Children(func() {
		ui.Row().Style(
			s.Height(48), s.PaddingX(18), s.Gap(8), s.Align(s.Center), s.Radius(24), s.NoShrink(true),
			s.Background(look.plain), s.GroupHover(s.Background(look.hover)), s.GroupPressed(s.Background(look.pressed)),
			theme.FadeColors,
		).Children(func() {
			Icon(icon, 20, look.text)
			ui.Text(label).Style(theme.Text(14, 700, theme.Semi), s.TextColor(look.text))
		})
	})
}

// TextTab is one of TextTabs. Its label may change to one of Others, which
// moves nothing beside it.
type TextTab struct {
	Label  string
	Others []string
}

// TextTabs are small tabs of text with a line under the chosen one, as for an
// order of a list.
func TextTabs(tabs func() []TextTab, chosen func() int, choose func(int)) {
	ui.Row().Role(ui.RoleTabList).Style(s.Gap(20), s.Align(s.Start)).Children(func() {
		for i := range len(ui.Untrack(tabs)) {
			on := func() bool { return chosen() == i }
			label := func() string { return tabs()[i].Label }
			ui.ButtonBase().Role(ui.RoleTab).Label(label).AccessSelected(on).OnClick(func() { choose(i) }).Group().
				Style(s.Direction(s.Vertical), s.Align(s.Start)).Children(func() {
				ui.Column().Style(s.Gap(6), s.Align(s.Stretch)).Children(func() {
					ui.Text(label).Style(
						theme.Text(13, 700, theme.Semi), theme.FadeColors, s.TextColor(theme.Faint),
						s.GroupHover(s.TextColor(theme.Muted)), s.When(on, s.TextColor(theme.Ink), s.GroupHover(s.TextColor(theme.Ink))),
					)
					ui.Box().Style(
						s.Height(2), s.Radius(1), s.Background(theme.Ink), theme.FadeOpacity,
						s.Opacity(0), s.When(on, s.Opacity(1)),
					)
				})
				// The tab is as wide as the widest of its labels.
				ui.Column().Style(s.Height(0), s.Invisible(true)).AccessHidden(true).Children(func() {
					ui.Dynamic(func() {
						for _, other := range tabs()[i].Others {
							ui.Text(other).Style(theme.Text(13, 700, theme.Semi))
						}
					})
				})
			})
		}
	})
}
