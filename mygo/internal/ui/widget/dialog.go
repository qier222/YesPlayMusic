package widget

import (
	"fmt"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
)

// DialogAction is what the button of a dialog does, once it is ready.
type DialogAction struct {
	Label string
	Do    func()
	Ready func() bool
}

var (
	dangerLook   = pillLook{s.Hex("#E5484D"), s.Hex("#EC5D62"), s.Hex("#CE3F44"), theme.White}
	dangerCircle = s.Hex("#E5484D").Alpha(0x29 / 255.0)
)

// DialogMessage is the line under the title of a dialog.
func DialogMessage(text string) {
	ui.Text(text).Style(
		s.MarginTop(10), theme.Text(14, 500, theme.Body), s.LineHeight(22.0/14), s.SingleLine(false),
		s.TextColor(s.RGBA(255, 255, 255, 0.6)), s.TextAlign(s.Center), s.Width(s.Fill),
	)
}

// NameLimit is the most characters of a name asked for.
const NameLimit = 40

// DialogField is a box to type at most limit characters in, with the focus,
// under the title of a dialog.
func DialogField(text *ui.Signal[string], hint string, limit int, submit func()) {
	var field ui.Element
	ui.Row().OnClick(func() { field.Focus() }).Style(
		s.MarginTop(24), s.Width(s.Fill), s.Height(48), s.PaddingX(20), s.Gap(12), s.Radius(24),
		s.Background(s.RGBA(255, 255, 255, 0.08)), s.Align(s.Center),
	).Children(func() {
		field = ui.TextInputBase(text).Placeholder(hint).MaxLength(limit).OnSubmit(submit).Label(hint).Style(
			s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Align(s.Center), theme.Text(15, 500, theme.Body), theme.Field, s.TextColor(theme.Ink),
		)
		ui.Text(func() string { return fmt.Sprintf("%d / %d", utf8.RuneCountInString(text.Get()), limit) }).Style(
			theme.Text(12, 600, theme.Body), theme.Digits, s.TextColor(s.RGBA(255, 255, 255, 0.35)), s.NoShrink(true),
		)
	})
	field.AutoFocus()
}

// dialogGround is the panel of every dialog. Its border takes 1 of room, as
// a Flutter decoration's does, so that a dialog's padding is 1 more than its
// own. It takes the focus until something in it does: a key is for the
// dialog then, not for its first button.
func dialogGround(time time.Duration, shadows ...s.BoxShadow) s.Attr {
	return s.Of(
		s.Background(s.Hex("#1C1C1F")),
		s.Shadow(s.BoxShadow{Spread: 1, Inset: true, Color: s.RGBA(255, 255, 255, 0.08)}, shadows...),
		ui.Animate(&ui.Transition{Opacity: true, Pose: true, Animation: theme.Curve(time, theme.EaseOutCubic)}),
		s.Enter(s.Opacity(0), s.Scale(0.96)), s.Exit(),
	)
}

var (
	deepShadow = s.BoxShadow{Y: 24, Blur: 75, Spread: -8, Color: s.RGBA(0, 0, 0, 0.6)}
	nearShadow = s.BoxShadow{Y: 2, Blur: 10, Color: s.RGBA(0, 0, 0, 0.4)}
	cardShadow = s.BoxShadow{Y: 20, Blur: 56, Color: s.RGBA(0, 0, 0, 0.6)}
)

// Dialog asks for something while open is set. content makes what is under the
// title, and returns what the dialog does with it.
func Dialog(open *ui.Signal[bool], icon, title string, content func() DialogAction) {
	dialog(open, icon, title, false, content)
}

// DangerDialog is a Dialog for what cannot be undone, as deleting: its button
// and the circle of its icon are red.
func DangerDialog(open *ui.Signal[bool], icon, title string, content func() DialogAction) {
	dialog(open, icon, title, true, content)
}

func dialog(open *ui.Signal[bool], icon, title string, danger bool, content func() DialogAction) {
	circle, look := s.RGBA(255, 255, 255, 0.08), strongLook
	if danger {
		circle, look = dangerCircle, dangerLook
	}
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.6)))
		panel.Label(title).Focusable().FocusRing(false).AutoFocus().Style(
			s.Width(400), s.Padding(33), s.Radius(28), s.Align(s.Center), dialogGround(200*time.Millisecond, deepShadow, nearShadow),
		)
		ui.Row().Style(
			s.Size(64), s.Radius(32), s.Align(s.Center), s.Justify(s.Center), s.Background(circle),
		).Children(func() { Icon(icon, 24, theme.Ink) })
		ui.Text(title).Style(
			s.MarginTop(20), theme.Text(20, 700, theme.Body), s.SingleLine(false), s.TextColor(theme.Ink), s.TextAlign(s.Center),
		)
		action := content()
		panel.OnShortcut(0, ui.KeyEnter, func() {
			if action.Ready == nil || ui.Untrack(action.Ready) {
				action.Do()
			}
		})
		ui.Row().Style(s.MarginTop(32), s.Width(s.Fill), s.Gap(8)).Children(func() {
			dialogButton(l10n.ActionCancel(), func() { open.Set(false) }, softLook, nil)
			dialogButton(action.Label, action.Do, look, action.Ready)
		})
	})
}

func dialogButton(label string, click func(), look pillLook, ready func() bool) {
	idle := func() bool { return ready != nil && !ready() }
	ui.ButtonBase().Label(label).Disabled(idle).OnClick(click).Group().
		Style(s.Grow(1), s.Basis(0), Press(0.95), s.When(idle, s.Opacity(0.4))).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Height(48), s.Radius(24), s.Align(s.Center), s.Justify(s.Center), s.Background(look.plain),
			s.GroupHover(s.Background(look.hover)), s.GroupPressed(s.Background(look.pressed)), theme.FadeColors,
		).Children(func() {
			ui.Text(label).Style(theme.Text(14, 700, theme.Semi), s.TextColor(look.text))
		})
	})
}
