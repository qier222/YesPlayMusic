package pages

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/plugins"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// PluginRequests shows the dialogs plugins ask for, one at a time, over
// whatever page is open.
func (p *Pages) PluginRequests() {
	m := p.Plugins
	if m == nil {
		return
	}
	p.webSignIn()
	p.signInPrompt()
	p.newListDialog()
	p.playlistDialogs()
	p.confirmDialog()
	ui.DynamicOn(func() *plugins.DialogRequest { m.Watch(); return m.Dialogs.Active() }, func(r *plugins.DialogRequest) {
		if r == nil {
			return
		}
		open := ui.NewSignal(true)
		answered := false
		answer := func(v bool) {
			if answered {
				return
			}
			answered = true
			open.Set(false)
			m.Dialogs.Complete(r, v)
		}
		// Esc or a click beside the dialog closes it: that is no.
		ui.Watch(open.Get, func(now, _ bool) {
			if !now {
				answer(false)
			}
		})
		widget.Ask(open, r.Title, func() { answer(true) }, func() {
			circle := s.RGBA(255, 255, 255, 0.08)
			if r.Danger {
				circle = s.Hex("#E5484D").Alpha(0x29 / 255.0)
			}
			place := ui.NewScrollState()
			ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Shrink(1), s.MinHeight(0)).Children(func() {
				ui.Row().Style(s.NoShrink(true), s.Size(64), s.Radius(32), s.Align(s.Center), s.Justify(s.Center), s.Background(circle)).
					Children(func() { widget.Icon("plugin", 24, theme.Ink) })
				ui.Text(l10n.PluginUiFrom(r.PluginName)).Style(s.MarginTop(12), s.NoShrink(true), theme.Text(12, 600, theme.Body), s.SingleLine(false),
					s.TextAlign(s.Center), s.TextColor(s.RGBA(255, 255, 255, 0.45)))
				ui.Text(r.Title).Style(s.MarginTop(8), s.NoShrink(true), theme.Text(20, 700, theme.Body), s.SingleLine(false), s.TextAlign(s.Center), s.TextColor(theme.Ink))
				if r.Message != "" {
					ui.ScrollView().TrackScroll(place).Style(s.Width(s.Fill), s.MarginTop(10), s.Shrink(1), s.MinHeight(0)).Children(func() {
						ui.Text(r.Message).Style(theme.Text(14, 500, theme.Body), s.LineHeight(22.0/14), s.SingleLine(false),
							s.TextColor(s.RGBA(255, 255, 255, 0.6)), s.TextAlign(s.Center), s.Width(s.Fill))
					})
				}
			})
			cancel, confirm := r.CancelText, r.ConfirmText
			if cancel == "" {
				cancel = l10n.ActionCancel()
			}
			if confirm == "" {
				confirm = l10n.ActionConfirm()
			}
			widget.DialogButtonsAt(32, cancel, func() { answer(false) }, confirm, func() { answer(true) }, nil, r.Danger)
		})
	})
}
