package plugins

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/plugin"
)

const asksJS = `
export async function search() { return { tracks: [] }; }
export async function invalidate() { host.cache.invalidate(["playlist/1", "stream/9"]); host.cache.invalidate(); return null; }
export async function current() { return await host.player.current(); }
export async function lyrics() { return await host.player.lyrics(); }
let release;
export async function signIn() {
  host.signInPrompt({ qr: "https://example.test/qr", text: "Scan it" });
  await new Promise(r => { release = r; });
  return { id: "u1", name: "U" };
}
export async function finish() { if (release) release(); return null; }
`

// writeAsksPlugin writes a plugin that may read the player.
func writeAsksPlugin(t *testing.T, dir string) {
	t.Helper()
	m := map[string]any{"id": "asker", "name": "Asker", "version": "1.0.0", "main": "index.js",
		"permissions": map[string]any{"player": []string{"state", "lyrics"}}}
	b, _ := json.Marshal(m)
	_ = os.MkdirAll(dir, 0o755)
	if err := os.WriteFile(filepath.Join(dir, "plugin.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "index.js"), []byte(asksJS), 0o644); err != nil {
		t.Fatal(err)
	}
}

type asked struct {
	op   string
	from string
	args map[string]any
}

func TestPluginAsksReachTheApp(t *testing.T) {
	var mu sync.Mutex
	var got []asked
	e := newEnv(t, func(o *Options) {
		o.Ask = func(s *plugin.Source, op string, args map[string]any) (any, error) {
			mu.Lock()
			got = append(got, asked{op, s.ID(), args})
			mu.Unlock()
			if op == "player.current" {
				return map[string]any{"playing": true, "position": 1200}, nil
			}
			return map[string]any{"loading": false}, nil
		}
	})
	writeAsksPlugin(t, filepath.Join(e.tmp, "support", "plugins", "asker"))
	e.m.Load()
	s := e.m.Plugin("asker")
	if s == nil {
		t.Fatal("not loaded")
	}
	if _, err := s.Invoke("invalidate", nil); err != nil {
		t.Fatal(err)
	}
	v, err := s.Invoke("current", nil)
	if err != nil {
		t.Fatal(err)
	}
	if st, _ := v.(map[string]any); st["playing"] != true {
		t.Fatalf("player.current answered %v", v)
	}
	if _, err := s.Invoke("lyrics", nil); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { mu.Lock(); defer mu.Unlock(); return len(got) == 4 })
	mu.Lock()
	defer mu.Unlock()
	// Invalidations are told without waiting, so they may come after the
	// player's answers, but in the order asked.
	var inv []asked
	count := map[string]int{}
	for _, a := range got {
		if a.from != "asker" {
			t.Fatalf("%+v", a)
		}
		count[a.op]++
		if a.op == "cache.invalidate" {
			inv = append(inv, a)
		}
	}
	if count["cache.invalidate"] != 2 || count["player.current"] != 1 || count["player.lyrics"] != 1 {
		t.Fatalf("%v", count)
	}
	if p, _ := inv[0].args["paths"].([]string); len(p) != 2 || p[0] != "playlist/1" || p[1] != "stream/9" {
		t.Errorf("paths %#v", inv[0].args["paths"])
	}
	if inv[1].args["paths"] != nil {
		t.Errorf("all paths should be nil, got %#v", inv[1].args["paths"])
	}
}

func TestSignInPromptShowsWhileSigningIn(t *testing.T) {
	posts := make(chan func(), 32)
	e := newEnv(t, func(o *Options) { o.Post = func(f func()) { posts <- f } })
	writeAsksPlugin(t, filepath.Join(e.tmp, "support", "plugins", "asker"))
	e.m.Load()
	s := e.m.Plugin("asker")
	completed := make(chan error, 1)
	e.m.SignIn("asker", func(_ *model.Account, err error) { completed <- err })
	waitFor(t, func() bool { return e.m.ActiveSignInPrompt() != nil })
	p := e.m.ActiveSignInPrompt()
	if p.PluginID != "asker" || p.PluginName != "Asker" || p.QR != "https://example.test/qr" || p.Text != "Scan it" {
		t.Fatalf("%+v", p)
	}
	if _, err := s.Invoke("finish", nil); err != nil {
		t.Fatal(err)
	}
	timeout := time.After(5 * time.Second)
waitForSignIn:
	for {
		select {
		case post := <-posts:
			post()
		case err := <-completed:
			if err != nil {
				t.Fatal(err)
			}
			break waitForSignIn
		case <-timeout:
			t.Fatal("sign-in did not complete")
		}
	}
	if e.m.ActiveSignInPrompt() != nil || e.m.SigningIn("asker") {
		t.Fatal("sign-in state outlived completion")
	}
	if a := e.m.Account("asker"); a == nil || a.ID != "u1" {
		t.Errorf("account %+v", a)
	}
}

func TestCancelledSignInDropsItsPrompt(t *testing.T) {
	e := newEnv(t, nil)
	writeAsksPlugin(t, filepath.Join(e.tmp, "support", "plugins", "asker"))
	e.m.Load()
	s := e.m.Plugin("asker")
	e.m.SignIn("asker", nil)
	waitFor(t, func() bool { return e.m.ActiveSignInPrompt() != nil })
	e.m.CancelSignIn()
	if e.m.ActiveSignInPrompt() != nil || e.m.SigningIn("asker") {
		t.Fatal("still signing in")
	}
	if _, err := s.Invoke("finish", nil); err != nil {
		t.Fatal(err)
	}
	// The late answer of a cancelled sign-in doesn't count.
	time.Sleep(100 * time.Millisecond)
	if e.m.Account("asker") != nil {
		t.Error("a cancelled sign-in signed in")
	}
}

func TestPromptOutsideASignInIsIgnored(t *testing.T) {
	e := newEnv(t, nil)
	writeAsksPlugin(t, filepath.Join(e.tmp, "support", "plugins", "asker"))
	e.m.Load()
	s := e.m.Plugin("asker")
	if _, err := e.m.ask(s, "signInPrompt", map[string]any{"qr": "x"}); err != nil {
		t.Fatal(err)
	}
	if e.m.ActiveSignInPrompt() != nil {
		t.Error("a prompt showed with no sign-in")
	}
}

const accountJS = `
export async function search() { return { tracks: [] }; }
let who = null;
export async function signIn() { who = { id: "u1", name: "U" }; return who; }
export async function signOut() { who = null; }
export async function account() { return who; }
`

func TestTheAccountIsRememberedForItsCache(t *testing.T) {
	var changed []string
	var mu sync.Mutex
	e := newEnv(t, func(o *Options) {
		o.AccountChanged = func(id string) { mu.Lock(); changed = append(changed, id); mu.Unlock() }
	})
	writePlugin(t, filepath.Join(e.tmp, "support", "plugins", "acct"), pluginSpec{id: "acct", body: accountJS})
	e.m.Load()
	done := make(chan struct{})
	e.m.SignIn("acct", nil)
	waitFor(t, func() bool { return e.prefs.AccountID("acct") == "u1" })
	go func() { _ = e.m.SignOut("acct"); close(done) }()
	<-done
	if e.prefs.AccountID("acct") != "" {
		t.Error("the account outlived signing out")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(changed) != 2 || changed[0] != "acct" {
		t.Errorf("told %v", changed)
	}
}

const webJS = `
export async function search() { return { tracks: [] }; }
export async function web() {
  try { await host.webSignIn({ url: "https://example.com/login", cookiesOf: "https://example.com", until: ["sid"] }); return "done"; }
  catch (e) { return String(e.message || e); }
}
`

func webPlugins(t *testing.T) *env {
	e := newEnv(t, nil)
	for _, id := range []string{"wa", "wb"} {
		writePlugin(t, filepath.Join(e.tmp, "support", "plugins", id), pluginSpec{id: id, body: webJS, network: []string{"example.com"}})
	}
	e.m.Load()
	return e
}

func TestAnotherPluginCantEndAWebSignIn(t *testing.T) {
	e := webPlugins(t)
	a := make(chan any, 1)
	go func() { v, _ := e.m.Plugin("wa").Invoke("web", nil); a <- v }()
	waitFor(t, func() bool { return e.m.ActiveWebSignIn() != nil })
	v, err := e.m.Plugin("wb").Invoke("web", nil)
	if err != nil {
		t.Fatal(err)
	}
	if s, _ := v.(string); s == "done" || e.m.ActiveWebSignIn() == nil || e.m.ActiveWebSignIn().PluginID != "wa" {
		t.Fatalf("b got %v, active %+v", v, e.m.ActiveWebSignIn())
	}
	e.m.CompleteWebSignIn(e.m.ActiveWebSignIn(), "sid=1", nil)
	if got := <-a; got != "done" {
		t.Errorf("a got %v", got)
	}
}

func TestClosingAPluginClosesItsWebSignIn(t *testing.T) {
	e := webPlugins(t)
	a := make(chan any, 1)
	go func() { v, _ := e.m.Plugin("wa").Invoke("web", nil); a <- v }()
	waitFor(t, func() bool { return e.m.ActiveWebSignIn() != nil })
	e.m.SetEnabled("wa", false)
	waitFor(t, func() bool { return e.m.ActiveWebSignIn() == nil })
	select {
	case <-a:
	case <-time.After(3 * time.Second):
		t.Fatal("the plugin's sign-in still waits")
	}
}
