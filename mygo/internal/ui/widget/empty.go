package widget

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
)

// EmptyMessage says in the middle of where things would be why there are
// none, with sub under it if it isn't empty and actions if not nil.
func EmptyMessage(title, sub string, actions func()) ui.Element {
	return ui.Column().Style(s.Align(s.Center), s.MaxWidth(s.Percent(100))).Children(func() {
		ui.Text(title).Style(theme.Text(30, 900, theme.Wide), s.TextColor(theme.Ink), s.TextAlign(s.Center), s.MaxWidth(s.Percent(100)))
		if sub != "" {
			ui.Text(sub).Style(s.MarginTop(10), theme.Text(15, 600, theme.Body), s.SingleLine(false), s.MaxLines(2),
				s.TextColor(theme.Muted), s.TextAlign(s.Center))
		}
		if actions != nil {
			ui.Row().Style(s.MarginTop(24), s.Gap(8)).Children(actions)
		}
	})
}
