package pages

import (
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/plugins"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// signIn signs in to the plugin id and says how it went.
func (p *Pages) signIn(id string) {
	p.Plugins.SignIn(id, func(a *model.Account, err error) {
		switch {
		case err != nil:
			p.Notify(l10n.Why(err, l10n.ToastNotSignedIn()))
		case a == nil:
			p.Notify(l10n.StateSignedIn())
		default:
			p.Notify(l10n.ToastSignedInAs(a.Name))
		}
	})
}

// account is the row of a plugin's settings that signs in and out.
func (p *Pages) account(c *plugins.Card, closeSettings func()) {
	m := p.Plugins
	ui.Row().Style(
		s.Width(s.Fill), s.Height(64), s.PaddingX(14), s.Radius(20), s.Align(s.Center),
		s.Background(s.RGBA(255, 255, 255, 0.08)),
	).Children(func() {
		ui.Row().Style(s.Size(36), s.Radius(18), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			s.Background(s.RGBA(255, 255, 255, 0.12))).Children(func() { widget.Icon("user", 16, theme.Ink) })
		ui.Dynamic(func() {
			m.Watch()
			a := m.Account(c.ID)
			name, line := l10n.StateNotSignedIn(), l10n.PluginSignInSyncHint()
			if a != nil {
				name, line = a.Name, l10n.StateSignedIn()
			}
			ui.Column().Style(s.MarginLeft(12), s.Grow(1), s.MinWidth(0), s.Justify(s.Center)).Children(func() {
				ui.Text(name).Style(theme.Text(14, 600, theme.Body), s.TextColor(theme.Ink))
				ui.Text(line).Style(s.MarginTop(2), theme.Text(12, 500, theme.Body), s.TextColor(theme.Faint))
			})
			ui.Box().Style(s.Width(12))
			switch {
			case m.SigningIn(c.ID):
				ui.Text(l10n.StateSigningInShort()).Style(theme.Text(12, 600, theme.Body), s.TextColor(theme.Faint))
			case a == nil:
				widget.Btn(l10n.ActionSignIn(), "", widget.BtnS, widget.Secondary, nil, false, func() {
					closeSettings()
					p.signIn(c.ID)
				})
			default:
				widget.Btn(l10n.ActionSignOut(), "", widget.BtnS, widget.Secondary, nil, false, func() {
					p.confirmSignOut(c.ID, c.Name, nil)
				})
			}
		})
	})
}

// confirmSignOut asks before it signs out of a source, and runs then once the
// user agreed; it may be nil.
func (p *Pages) confirmSignOut(id, name string, then func()) {
	m := p.Plugins
	p.confirm(confirmSpec{
		icon: "user", title: l10n.SignOutConfirmTitle(name), message: l10n.SignOutConfirmMessage(),
		action: l10n.ActionSignOut(), danger: true,
		do: func() {
			m.Background(func() {
				if err := m.SignOut(id); err != nil {
					p.Post(func() { p.Notify(l10n.Why(err, l10n.ToastSignOutFailed())) })
				}
			}, nil)
			if then != nil {
				then()
			}
		},
	})
}

// webSignIn shows the sign-in page a plugin asked for, in a store of its own
// that keeps nothing, until the cookies it waits for are set.
func (p *Pages) webSignIn() {
	m := p.Plugins
	ui.DynamicOn(func() *plugins.WebSignIn { m.Watch(); return m.ActiveWebSignIn() }, func(r *plugins.WebSignIn) {
		if r == nil {
			return
		}
		if p.NewWebView == nil {
			// Nothing can show the page: the plugin is told at once rather
			// than after its sign-in times out.
			m.CompleteWebSignIn(r, "", plugins.ErrSignInClosed)
			return
		}
		session := mygo.NewEphemeralSession()
		v, err := p.NewWebView(mygo.WebViewOptions{URL: r.URL, Page: mygo.PageOptions{Session: session, UserAgent: r.UserAgent}})
		if err != nil {
			m.CompleteWebSignIn(r, "", err)
			return
		}
		open := ui.NewSignal(true)
		stop := make(chan struct{})
		go watchCookies(session, r, stop, func(cookie string) {
			p.Post(func() {
				m.CompleteWebSignIn(r, cookie, nil)
				open.Set(false)
			})
		})
		ui.OnCleanup(func() {
			close(stop)
			v.Destroy()
			// Closed before the cookies came: the sign-in is cancelled.
			m.CompleteWebSignIn(r, "", plugins.ErrSignInClosed)
		})
		ui.Watch(open.Get, func(now, _ bool) {
			if !now {
				m.CompleteWebSignIn(r, "", plugins.ErrSignInClosed)
			}
		})
		widget.BareSheet(open, l10n.WebSignInTitle(r.PluginName), func() float32 { return 480 }, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(56), s.PaddingX(20), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				ui.Text(l10n.WebSignInTitle(r.PluginName)).Style(theme.Text(15, 700, theme.Body), s.TextColor(theme.Ink), s.Grow(1), s.MinWidth(0))
				widget.IconButton("close", l10n.ActionClose(), 32, func() { open.Set(false) })
			})
			ui.WebView(v).Style(s.Width(s.Fill), s.Height(700), s.Shrink(1), s.MinHeight(0))
		})
	})
}

// watchCookies calls done with the cookie header of r.CookiesOf once each
// cookie r waits for is in it.
func watchCookies(session *mygo.Session, r *plugins.WebSignIn, stop <-chan struct{}, done func(string)) {
	tick := time.NewTicker(400 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-stop:
			return
		case <-tick.C:
		}
		list, err := session.Cookies.List(mygo.CookieFilter{URL: r.CookiesOf})
		if err != nil {
			continue
		}
		if header, ok := cookieHeader(list, r.Until); ok {
			done(header)
			return
		}
	}
}

// cookieHeader is the Cookie header of cookies when it has each name.
func cookieHeader(cookies []mygo.Cookie, names []string) (string, bool) {
	have := map[string]bool{}
	parts := make([]string, 0, len(cookies))
	for _, c := range cookies {
		if !c.Expires.IsZero() && c.Expires.Before(time.Now()) {
			continue
		}
		have[c.Name] = true
		parts = append(parts, c.Name+"="+c.Value)
	}
	for _, n := range names {
		if !have[n] {
			return "", false
		}
	}
	return strings.Join(parts, "; "), true
}
