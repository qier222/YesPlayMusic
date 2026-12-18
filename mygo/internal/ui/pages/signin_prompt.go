package pages

import (
	"time"

	"github.com/skip2/go-qrcode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/plugins"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// SigningIn tells whether signInPrompt shows something.
func (p *Pages) SigningIn() bool {
	m := p.Plugins
	if m == nil {
		return false
	}
	m.Watch()
	return m.ActiveSignInPrompt() != nil
}

// signInPrompt shows the code and the words a plugin gives while it signs
// in, until it is done or the user closes it.
func (p *Pages) signInPrompt() {
	m := p.Plugins
	ui.DynamicOn(func() *plugins.SignInPrompt { m.Watch(); return m.ActiveSignInPrompt() }, func(r *plugins.SignInPrompt) {
		if r == nil {
			return
		}
		closeIt := m.CancelSignIn
		// A click beside the card does nothing: the sign-in goes on until
		// it is closed.
		ui.Box().Focusable().FocusRing(false).AutoFocus().OnShortcut(0, ui.KeyEscape, closeIt).OnClick(func() {}).Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
			s.Background(s.RGBA(0, 0, 0, 0.65)), s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			ui.Column().OnClick(func() {}).Style(
				s.Width(380), s.Padding(33), s.Radius(24), s.Align(s.Center),
				s.Background(s.Hex("#1C1C1F")),
				s.Shadow(s.BoxShadow{Spread: 1, Inset: true, Color: s.RGBA(255, 255, 255, 0.08)}, s.BoxShadow{Y: 20, Blur: 56, Color: s.RGBA(0, 0, 0, 0.6)}),
				ui.Animate(&ui.Transition{Opacity: true, Pose: true, Animation: theme.Curve(180*time.Millisecond, theme.EaseOutCubic)}),
				s.Enter(s.Opacity(0), s.Scale(0.96)),
			).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					ui.Text(l10n.SignInDialogTitle(r.PluginName)).Style(s.Grow(1), s.MinWidth(0), theme.Text(20, 700, theme.Semi), s.TextColor(theme.Ink))
					widget.IconButton("close", l10n.ActionCancel(), 32, closeIt)
				})
				if r.QR != "" {
					ui.Box().Style(s.MarginTop(24), s.Padding(12), s.Radius(16), s.Background(s.Hex("#FFFFFF"))).Children(func() {
						qrCode(r.QR)
					})
				}
				text := r.Text
				if text == "" {
					text = l10n.StateSigningIn()
				}
				ui.Text(text).Style(s.MarginTop(20), theme.Text(14, 500, theme.Body), s.TextColor(theme.Faint),
					s.SingleLine(false), s.MaxLines(3), s.TextAlign(s.Center))
			})
		})
	})
}

// qrCode draws data as a QR code 200 across, or says it can't.
func qrCode(data string) {
	q, err := qrcode.New(data, qrcode.Low)
	if err != nil {
		ui.Box().Style(s.Size(200), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(l10n.SignInQrFailed()).Style(theme.Text(13, 500, theme.Body), s.TextColor(theme.Faint))
		})
		return
	}
	q.DisableBorder = true
	ui.Image(ui.NewBitmap(q.Image(400))).Style(s.Size(200))
}
