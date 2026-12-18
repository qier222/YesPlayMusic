package plugins

import (
	"errors"
	"sync"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/plugin"
)

// ErrSignInClosed is a web sign-in the user closed before it was done.
var ErrSignInClosed = errors.New("the sign-in window was closed")

// ErrSignInBusy is a web sign-in asked while another plugin's is open.
var ErrSignInBusy = errors.New("another plugin is signing in")

// WebSignIn is a sign-in page a plugin asked to show with host.webSignIn. It
// is done once every cookie in Until is one a request to CookiesOf sends.
type WebSignIn struct {
	owner                *plugin.Source
	PluginID, PluginName string
	URL, CookiesOf       string
	Until                []string
	UserAgent            string

	once sync.Once
	done chan webResult
}

type webResult struct {
	cookie string
	err    error
}

// SignInPrompt is what a plugin shows while it signs in (host.signInPrompt):
// a code to scan, and what to do.
type SignInPrompt struct {
	PluginID, PluginName string
	QR, Text             string
}

// accounts are who is signed in to each plugin, and the sign-ins under way.
type accounts struct {
	mu   sync.Mutex
	by   map[string]*model.Account
	gen  map[string]int // a cancelled sign-in's late answer no longer counts
	busy map[string]bool
	web  *WebSignIn
	// prompt is the sign-in prompt to show, nil for none.
	prompt *SignInPrompt
}

// Account is who is signed in to the plugin id, or nil.
func (m *Manager) Account(id string) *model.Account {
	m.acct.mu.Lock()
	defer m.acct.mu.Unlock()
	return m.acct.by[id]
}

// SigningIn reports whether the plugin id is signing in.
func (m *Manager) SigningIn(id string) bool {
	m.acct.mu.Lock()
	defer m.acct.mu.Unlock()
	return m.acct.busy[id]
}

func (m *Manager) setAccount(id string, a *model.Account) {
	who := ""
	if a != nil {
		who = a.ID
	}
	if m.o.Prefs.AccountID(id) != who {
		m.o.Prefs.SetAccountID(id, who)
		if m.o.AccountChanged != nil {
			m.o.AccountChanged(id)
		}
	}
	m.acct.mu.Lock()
	if m.acct.by == nil {
		m.acct.by = map[string]*model.Account{}
	}
	if a == nil {
		delete(m.acct.by, id)
	} else {
		m.acct.by[id] = a
	}
	m.acct.mu.Unlock()
	m.changed()
}

// refreshAccounts asks each running plugin that knows who is signed in.
func (m *Manager) refreshAccounts(list []*plugin.Source) {
	m.acct.mu.Lock()
	m.acct.by = nil
	m.acct.mu.Unlock()
	for _, s := range list {
		m.refreshAccount(s, false)
	}
}

// refreshAccount asks a plugin who is signed in, off the main thread. When it
// fails, nobody is shown, but who it was is still the best guess for what is
// kept.
func (m *Manager) refreshAccount(s *plugin.Source, hide bool) {
	if !s.Can(plugin.OpAccount) {
		return
	}
	go func() {
		a, err := s.Account()
		switch {
		case err == nil:
			m.setAccount(s.ID(), a)
		case hide:
			m.acct.mu.Lock()
			delete(m.acct.by, s.ID())
			m.acct.mu.Unlock()
			m.changed()
		}
	}()
}

// SignIn signs in to the plugin id off the main thread. done gets who signed
// in, nil when the plugin did not say, unless the sign-in was cancelled.
func (m *Manager) SignIn(id string, done func(a *model.Account, err error)) {
	s := m.Plugin(id)
	if s == nil {
		return
	}
	m.acct.mu.Lock()
	if m.acct.busy[id] {
		m.acct.mu.Unlock()
		return
	}
	if m.acct.busy == nil {
		m.acct.busy, m.acct.gen = map[string]bool{}, map[string]int{}
	}
	m.acct.busy[id] = true
	m.acct.gen[id]++
	gen := m.acct.gen[id]
	m.acct.mu.Unlock()
	m.changed()
	go func() {
		a, err := s.SignIn()
		if err == nil && a == nil && s.Can(plugin.OpAccount) {
			a, _ = s.Account()
		}
		m.acct.mu.Lock()
		current := m.acct.gen[id] == gen
		if current {
			delete(m.acct.busy, id)
			if m.acct.prompt != nil && m.acct.prompt.PluginID == id {
				m.acct.prompt = nil
			}
		}
		m.acct.mu.Unlock()
		if !current {
			return
		}
		if err == nil && a != nil {
			m.setAccount(id, a)
		} else {
			m.changed()
		}
		if done != nil && m.o.Post != nil {
			m.o.Post(func() { done(a, err) })
		}
	}()
}

// SignOut signs out of the plugin id; it blocks.
func (m *Manager) SignOut(id string) error {
	s := m.Plugin(id)
	if s == nil {
		return nil
	}
	if err := s.SignOut(); err != nil {
		return err
	}
	m.setAccount(id, nil)
	return nil
}

// ActiveSignInPrompt is the sign-in prompt to show, or nil.
func (m *Manager) ActiveSignInPrompt() *SignInPrompt {
	m.acct.mu.Lock()
	defer m.acct.mu.Unlock()
	return m.acct.prompt
}

// CancelSignIn closes the sign-in prompt and stops waiting for its sign-in:
// what the plugin answers later no longer counts.
func (m *Manager) CancelSignIn() {
	m.acct.mu.Lock()
	p := m.acct.prompt
	m.acct.prompt = nil
	if p != nil && m.acct.busy[p.PluginID] {
		delete(m.acct.busy, p.PluginID)
		m.acct.gen[p.PluginID]++
	}
	m.acct.mu.Unlock()
	m.changed()
}

// signInPrompt shows what a plugin signing in asked to; a plugin that is not
// signing in shows nothing.
func (m *Manager) signInPrompt(s *plugin.Source, name string, args map[string]any) {
	str := func(k string) string { v, _ := args[k].(string); return v }
	m.acct.mu.Lock()
	if !m.acct.busy[s.ID()] {
		m.acct.mu.Unlock()
		return
	}
	m.acct.prompt = &SignInPrompt{PluginID: s.ID(), PluginName: name, QR: str("qr"), Text: str("text")}
	m.acct.mu.Unlock()
	m.changed()
}

// ActiveWebSignIn is the sign-in page to show, or nil.
func (m *Manager) ActiveWebSignIn() *WebSignIn {
	m.acct.mu.Lock()
	defer m.acct.mu.Unlock()
	return m.acct.web
}

// CompleteWebSignIn answers r: the cookie header, or why there is none.
// Closing it also stops waiting for the plugin's sign-in.
func (m *Manager) CompleteWebSignIn(r *WebSignIn, cookie string, err error) {
	if r == nil {
		return
	}
	settled := false
	r.once.Do(func() { r.done <- webResult{cookie, err}; settled = true })
	if !settled {
		return
	}
	m.acct.mu.Lock()
	if m.acct.web == r {
		m.acct.web = nil
	}
	if err != nil && m.acct.busy[r.PluginID] {
		delete(m.acct.busy, r.PluginID)
		m.acct.gen[r.PluginID]++
	}
	m.acct.mu.Unlock()
	m.changed()
}

// closeSignIns ends what a plugin closing showed to sign in: its page, and
// its prompt.
func (m *Manager) closeSignIns(s *plugin.Source) {
	m.acct.mu.Lock()
	web := m.acct.web
	if web != nil && web.owner != s {
		web = nil
	}
	if p := m.acct.prompt; p != nil && p.PluginID == s.ID() {
		m.acct.prompt = nil
	}
	m.acct.mu.Unlock()
	if web != nil {
		m.CompleteWebSignIn(web, "", ErrSignInClosed)
	} else {
		m.changed()
	}
}

// webSignIn shows the page the plugin asked for and waits for its cookies.
func (m *Manager) webSignIn(s *plugin.Source, name string, args map[string]any) (any, error) {
	str := func(k string) string { v, _ := args[k].(string); return v }
	var until []string
	switch v := args["until"].(type) {
	case []string:
		until = v
	case []any:
		for _, x := range v {
			if t, ok := x.(string); ok {
				until = append(until, t)
			}
		}
	}
	r := &WebSignIn{owner: s, PluginID: s.ID(), PluginName: name, URL: str("url"), CookiesOf: str("cookiesOf"),
		Until: until, UserAgent: str("userAgent"), done: make(chan webResult, 1)}
	m.acct.mu.Lock()
	old := m.acct.web
	// A plugin may start its own sign-in again, but not end another's.
	if old != nil && old.owner != s {
		m.acct.mu.Unlock()
		return nil, ErrSignInBusy
	}
	m.acct.web = r
	m.acct.mu.Unlock()
	if old != nil {
		old.once.Do(func() { old.done <- webResult{err: ErrSignInClosed} })
	}
	m.changed()
	res := <-r.done
	if res.err != nil {
		return nil, res.err
	}
	return map[string]any{"cookie": res.cookie}, nil
}
