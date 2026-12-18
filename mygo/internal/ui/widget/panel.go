package widget

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
)

// panelBase is a dialog as high as it needs or the window allows.
func panelBase(open *ui.Signal[bool], label string, width func() float32, radius, padding float32, body func(panel ui.Element), shadows ...s.BoxShadow) {
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		// As high as the window allows, 32 short of each edge, as Flutter's
		// plugin dialogs.
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.6)), s.Padding(32))
		panel.Label(label).Focusable().FocusRing(false).AutoFocus().Style(
			s.Width(width), s.MaxHeight(s.Percent(100)), s.Padding(padding), s.Radius(radius), s.Overflow(s.Clip), dialogGround(200*time.Millisecond, shadows...),
			// One step of a dialog grows or shrinks to the next.
			ui.Animate(&ui.Transition{Opacity: true, Pose: true, Size: true, Animation: theme.Curve(200*time.Millisecond, theme.EaseOutCubic)}),
		)
		body(panel)
	})
}

// Ask is a dialog of 400 that asks something: all body, its answer by Enter
// being yes.
func Ask(open *ui.Signal[bool], label string, yes func(), body func()) {
	panelBase(open, label, func() float32 { return 400 }, 28, 33, func(panel ui.Element) {
		panel.OnShortcut(0, ui.KeyEnter, yes)
		body()
	}, deepShadow, nearShadow)
}

// BareSheet is a dialog of width without room around body.
func BareSheet(open *ui.Signal[bool], label string, width func() float32, body func()) {
	panelBase(open, label, width, 28, 1, func(ui.Element) { body() }, deepShadow)
}

// DialogButtons are the buttons at the bottom of a dialog, the last strong.
func DialogButtons(cancel string, onCancel func(), label string, do func(), ready func() bool, danger bool) {
	DialogButtonsAt(24, cancel, onCancel, label, do, ready, danger)
}

// DialogButtonsAt is DialogButtons gap below what is above them.
func DialogButtonsAt(gap float32, cancel string, onCancel func(), label string, do func(), ready func() bool, danger bool) {
	look := strongLook
	if danger {
		look = dangerLook
	}
	ui.Row().Style(s.MarginTop(gap), s.Width(s.Fill), s.Gap(8)).Children(func() {
		dialogButton(cancel, onCancel, softLook, nil)
		dialogButton(label, do, look, ready)
	})
}

// FieldShell is the capsule a field is in, height high, brighter while what
// is in it has the focus. A click in it gives the field the focus.
func FieldShell(height float32, focus func(), children func()) ui.Element {
	pad := float32(16)
	if height >= 48 {
		pad = 20
	}
	return ui.Row().OnClick(focus).Style(
		s.Width(s.Fill), s.Height(height), s.PaddingX(pad), s.Radius(height/2), s.Align(s.Center), s.NoShrink(true),
		s.Background(s.RGBA(255, 255, 255, 0.08)), s.FocusWithin(s.Background(s.RGBA(255, 255, 255, 0.12))), theme.FadeColors,
	).Children(children)
}
