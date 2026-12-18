package widget

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
)

// DialogCard shows a card with a title, a close button and body, which
// scrolls when it is high, while open is set; a click outside or Esc closes
// it too.
func DialogCard[T ui.StringValue](open *ui.Signal[bool], title T, width float32, body func()) {
	FixedDialogCard(open, title, width, func() {
		place := ui.NewScrollState()
		view := ui.ScrollView().TrackScroll(place).Style(s.Width(s.Fill), s.Shrink(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(body)
		})
		FadeEdges(view, place, 24)
	})
}

// FixedDialogCard is a DialogCard whose body scrolls what it wants to itself.
func FixedDialogCard[T ui.StringValue](open *ui.Signal[bool], title T, width float32, body func()) {
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.65)))
		panel.Label(title).Focusable().FocusRing(false).AutoFocus().Style(
			s.Width(width), s.MaxHeight(560), s.Padding(29, 33, 33), s.Radius(24), dialogGround(180*time.Millisecond, cardShadow),
		)
		ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Align(s.Center)).Children(func() {
			ui.Text(title).Style(s.Grow(1), s.MinWidth(0), theme.Text(20, 700, theme.Semi), s.TextColor(theme.Ink))
			IconButton("close", l10n.ActionClose(), 32, func() { open.Set(false) })
		})
		ui.Column().Style(s.MarginTop(16), s.Width(s.Fill), s.Shrink(1), s.MinHeight(0)).Children(body)
	})
}
