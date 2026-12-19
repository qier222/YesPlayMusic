package plugins

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
	"github.com/qier222/YesPlayMusic/mygo/internal/plugin"
)

type fakePrefs struct {
	mu       sync.Mutex
	p        platform.PluginPrefs
	source   string
	accounts map[string]string
}

func (f *fakePrefs) Plugins() platform.PluginPrefs {
	f.mu.Lock()
	defer f.mu.Unlock()
	b, _ := json.Marshal(f.p)
	var out platform.PluginPrefs
	_ = json.Unmarshal(b, &out)
	return out
}

func (f *fakePrefs) EditPlugins(e func(*platform.PluginPrefs)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	e(&f.p)
}

func (f *fakePrefs) SetPlaybackGrant(id string, on bool) error {
	f.EditPlugins(func(p *platform.PluginPrefs) {
		p.AllowPlayback = toggle(p.AllowPlayback, id, on)
	})
	return nil
}

func (f *fakePrefs) Source() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.source == "" {
		return "local"
	}
	return f.source
}

func (f *fakePrefs) SetSource(id string) { f.mu.Lock(); f.source = id; f.mu.Unlock() }

func (f *fakePrefs) AccountID(source string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.accounts[source]
}

func (f *fakePrefs) SetAccountID(source, id string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.accounts == nil {
		f.accounts = map[string]string{}
	}
	if id == "" {
		delete(f.accounts, source)
	} else {
		f.accounts[source] = id
	}
}

type env struct {
	tmp   string
	prefs *fakePrefs
	m     *Manager
	toast []string
	tmu   sync.Mutex
}

func newEnv(t *testing.T, mod func(*Options)) *env {
	tmp := t.TempDir()
	e := &env{tmp: tmp, prefs: &fakePrefs{}}
	o := Options{
		Root: filepath.Join(tmp, "support", "plugins"), DataRoot: filepath.Join(tmp, "support", "plugin-data"),
		AppVersion: "1.0.0", Prefs: e.prefs,
		Toast: func(s string) { e.tmu.Lock(); e.toast = append(e.toast, s); e.tmu.Unlock() },
	}
	if mod != nil {
		mod(&o)
	}
	e.m = New(o)
	t.Cleanup(e.m.Close)
	return e
}

type pluginSpec struct {
	id, name, version, repository, minAppVersion string
	network                                      []string
	body                                         string
}

func writePlugin(t *testing.T, dir string, s pluginSpec) {
	t.Helper()
	if s.name == "" {
		s.name = "Demo"
	}
	if s.version == "" {
		s.version = "1.0.0"
	}
	if s.body == "" {
		s.body = "export async function search() { return { tracks: [] }; }"
	}
	m := map[string]any{"id": s.id, "name": s.name, "version": s.version, "main": "index.js"}
	if s.repository != "" {
		m["repository"] = s.repository
	}
	if s.minAppVersion != "" {
		m["minAppVersion"] = s.minAppVersion
	}
	if len(s.network) > 0 {
		m["permissions"] = map[string]any{"network": s.network}
	}
	b, _ := json.Marshal(m)
	_ = os.MkdirAll(dir, 0o755)
	if err := os.WriteFile(filepath.Join(dir, "plugin.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "index.js"), []byte(s.body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (e *env) installFolder(t *testing.T, dir string) {
	t.Helper()
	p, err := e.m.Installer.FromFolder(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.m.Install(p); err != nil {
		t.Fatal(err)
	}
}

func (e *env) version(id string) string {
	if s := e.m.Plugin(id); s != nil {
		return s.Info().Version
	}
	return ""
}

func read(t *testing.T, p string) string {
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func wantInstallError(t *testing.T, err error, kind plugin.InstallErrorKind) {
	t.Helper()
	var ie *plugin.InstallError
	if !errors.As(err, &ie) || ie.Kind != kind {
		t.Fatalf("want install error %d, got %v", kind, err)
	}
}

func TestLocalReinstallKeepsDataAndAllowsDowngrade(t *testing.T) {
	e := newEnv(t, nil)
	e.m.Load()
	src := filepath.Join(e.tmp, "repo-plugin")
	spec := pluginSpec{id: "repo.demo", name: "Repo Demo", version: "2.0.0", repository: "https://github.com/alice/ypm-repo-demo"}
	writePlugin(t, src, spec)
	e.installFolder(t, src)
	e.prefs.EditPlugins(func(p *platform.PluginPrefs) {
		p.PluginOrigins = map[string]string{"repo.demo": "https://github.com/alice/ypm-repo-demo"}
		p.AutoUpdatePlugins = []string{"repo.demo"}
	})
	data := filepath.Join(e.tmp, "support", "plugin-data", "repo.demo")
	_ = os.MkdirAll(data, 0o755)
	_ = os.WriteFile(filepath.Join(data, "settings.json"), []byte(`{"token":"keep-me"}`), 0o644)
	_ = os.WriteFile(filepath.Join(data, "storage.json"), []byte(`{"cookie":"session-123"}`), 0o644)

	spec.version = "1.5.0"
	writePlugin(t, src, spec)
	p, err := e.m.Installer.FromFolder(src)
	if err != nil {
		t.Fatal(err)
	}
	if _, conflict := e.m.Conflict(p); conflict {
		t.Fatal("conflict")
	}
	if err := e.m.Install(p); err != nil {
		t.Fatal(err)
	}
	if e.version("repo.demo") != "1.5.0" {
		t.Fatal(e.version("repo.demo"))
	}
	if read(t, filepath.Join(data, "settings.json")) != `{"token":"keep-me"}` || read(t, filepath.Join(data, "storage.json")) != `{"cookie":"session-123"}` {
		t.Fatal("data lost")
	}
	if !slices.Contains(e.m.AutoUpdates(), "repo.demo") || e.m.LocalSource("repo.demo") != filepath.Clean(src) {
		t.Fatal(e.prefs.Plugins())
	}

	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	w, _ := z.Create("repo-demo/plugin.json")
	_, _ = w.Write([]byte(`{"id":"repo.demo","name":"Repo Demo","version":"2.1.0","main":"index.js","repository":"https://github.com/alice/ypm-repo-demo"}`))
	w, _ = z.Create("repo-demo/index.js")
	_, _ = w.Write([]byte("export async function search() { return { tracks: [] }; }"))
	_ = z.Close()
	zipPath := filepath.Join(e.tmp, "repo-demo-2.1.0.zip")
	_ = os.WriteFile(zipPath, buf.Bytes(), 0o644)
	p, err = e.m.Installer.FromZip(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, conflict := e.m.Conflict(p); conflict {
		t.Fatal("zip conflict")
	}
	if err := e.m.Install(p); err != nil {
		t.Fatal(err)
	}
	if e.version("repo.demo") != "2.1.0" || read(t, filepath.Join(data, "storage.json")) != `{"cookie":"session-123"}` {
		t.Fatal("zip upgrade")
	}
}

func TestSyncLocalPlugin(t *testing.T) {
	e := newEnv(t, nil)
	e.m.Load()
	src := filepath.Join(e.tmp, "sync-demo")
	spec := pluginSpec{id: "sync.demo", name: "Sync Demo", network: []string{"api.example.com"}}
	writePlugin(t, src, spec)
	e.installFolder(t, src)
	if e.m.LocalSource("sync.demo") != filepath.Clean(src) {
		t.Fatal(e.m.LocalSource("sync.demo"))
	}

	spec.version = "1.1.0"
	writePlugin(t, src, spec)
	r, err := e.m.Sync("sync.demo", "")
	if err != nil || r.Status != Synced || r.Version != "1.1.0" || e.version("sync.demo") != "1.1.0" {
		t.Fatal(r, err)
	}

	spec.version, spec.network = "1.2.0", []string{"api.example.com", "extra.example.com"}
	writePlugin(t, src, spec)
	r, err = e.m.Sync("sync.demo", "")
	if err != nil || r.Status != NeedsReview || r.Package.Manifest.Info.Version != "1.2.0" {
		t.Fatal(r, err)
	}
	r.Package.Discard()
	if e.version("sync.demo") != "1.1.0" {
		t.Fatal("installed without review")
	}

	spec.version, spec.network, spec.minAppVersion = "1.3.0", []string{"api.example.com"}, "99.0.0"
	writePlugin(t, src, spec)
	r, err = e.m.Sync("sync.demo", "")
	if err != nil || r.Status != NeedsReview || r.Package.Blocked("1.0.0") == "" {
		t.Fatal(r, err)
	}
	r.Package.Discard()

	writePlugin(t, src, pluginSpec{id: "other.plugin", name: "Other"})
	_, err = e.m.Sync("sync.demo", "")
	wantInstallError(t, err, plugin.InstallSyncIDMismatch)

	_, err = e.m.Sync("sync.demo", filepath.Join(e.tmp, "support", "plugins", "sync.demo"))
	wantInstallError(t, err, plugin.InstallSyncOverlap)

	_ = os.RemoveAll(src)
	if r, _ := e.m.Sync("sync.demo", ""); r.Status != MissingSource {
		t.Fatal(r)
	}

	e.m.Uninstall("sync.demo", filepath.Join(e.tmp, "support", "plugins", "sync.demo"))
	if _, ok := e.prefs.Plugins().PluginLocalSources["sync.demo"]; ok {
		t.Fatal("local source kept")
	}
	if e.m.Plugin("sync.demo") != nil {
		t.Fatal("still running")
	}
}

func TestLinkedPluginIsNotSynced(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("creating symlinks needs privileges")
	}
	e := newEnv(t, nil)
	repo := filepath.Join(e.tmp, "dev-symlink")
	writePlugin(t, repo, pluginSpec{id: "sym.demo", name: "Sym Demo"})
	root := filepath.Join(e.tmp, "support", "plugins")
	_ = os.MkdirAll(root, 0o755)
	if err := os.Symlink(repo, filepath.Join(root, "sym.demo")); err != nil {
		t.Fatal(err)
	}
	e.m.Load()
	if !e.m.IsLinked("sym.demo") {
		t.Fatal("not linked")
	}
	_, err := e.m.Sync("sym.demo", repo)
	wantInstallError(t, err, plugin.InstallSyncLinked)
	if !plugin.IsLinkedPlugin(filepath.Join(root, "sym.demo")) {
		t.Fatal("link replaced")
	}
}

func TestEnableDisableAndSourceFallback(t *testing.T) {
	e := newEnv(t, nil)
	writePlugin(t, filepath.Join(e.tmp, "support", "plugins", "a"), pluginSpec{id: "a"})
	e.m.Load()
	e.m.SetSource("a")
	if e.m.Current() == nil {
		t.Fatal("no current")
	}
	e.m.SetEnabled("a", false)
	st := e.m.State()
	if len(st.Plugins) != 0 || len(st.Disabled) != 1 || e.prefs.Source() != "local" {
		t.Fatal(st, e.prefs.Source())
	}
	e.m.SetEnabled("a", true)
	if e.m.Plugin("a") == nil {
		t.Fatal("not enabled")
	}
}

const spinJS = `
export async function search() { return { tracks: [] }; }
export function spin() { for (;;) {} }
`

func TestStoppedPluginRestartsOnceThenFails(t *testing.T) {
	e := newEnv(t, func(o *Options) { o.Slice = 200 * time.Millisecond })
	dir := filepath.Join(e.tmp, "support", "plugins", "restart-me")
	writePlugin(t, dir, pluginSpec{id: "restart-me", body: spinJS})
	e.m.Load()
	first := e.m.Plugin("restart-me")
	if _, err := first.Invoke("spin", nil); err == nil {
		t.Fatal("spin returned")
	}
	var second *plugin.Source
	for range 100 {
		if second = e.m.Plugin("restart-me"); second != nil && second != first {
			break
		}
		if second == nil {
			t.Fatal("gone while restarting")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if second == first {
		t.Fatal("not restarted")
	}
	if _, ok := e.m.State().Failed[dir]; ok {
		t.Fatal("failed after one stop")
	}
	if _, err := second.Invoke("spin", nil); err == nil {
		t.Fatal("spin returned")
	}
	for range 100 {
		if e.m.Plugin("restart-me") == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if e.m.Plugin("restart-me") != nil || e.m.State().Failed[dir].Reason == "" {
		t.Fatal(e.m.State())
	}
	text := e.m.Diagnostics(dir).Text(func(time.Time) string { return "T" })
	for _, s := range []string{"lifecycle/autoRestart", "lifecycle/broken"} {
		if !strings.Contains(text, s) {
			t.Error(s, text)
		}
	}
}

const uiJS = `
export async function search() { return { tracks: [] }; }
export async function toast() { host.ui.toast("hello"); return null; }
export async function ask() { return await host.ui.dialog({ title: "Continue?", message: "Pick one" }); }
`

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	for range 500 {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("condition not met")
}

func TestPluginToastAndDialog(t *testing.T) {
	e := newEnv(t, nil)
	writePlugin(t, filepath.Join(e.tmp, "support", "plugins", "uiplug"), pluginSpec{id: "uiplug", name: "UI Plug", body: uiJS})
	e.m.Load()
	s := e.m.Plugin("uiplug")
	if _, err := s.Invoke("toast", nil); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { e.tmu.Lock(); defer e.tmu.Unlock(); return len(e.toast) == 1 })
	if e.toast[0] != "UI Plug · hello" {
		t.Fatal(e.toast)
	}
	answer := make(chan any, 1)
	go func() { v, _ := s.Invoke("ask", nil); answer <- v }()
	waitFor(t, func() bool { return e.m.Dialogs.Active() != nil })
	a := e.m.Dialogs.Active()
	if a.PluginName != "UI Plug" || a.Title != "Continue?" || a.Message != "Pick one" {
		t.Fatalf("%+v", a)
	}
	e.m.Dialogs.Complete(a, true)
	if v := <-answer; v != true {
		t.Fatal(v)
	}
}

func TestClosingAPluginClearsItsDialogs(t *testing.T) {
	e := newEnv(t, nil)
	writePlugin(t, filepath.Join(e.tmp, "support", "plugins", "uiplug"), pluginSpec{id: "uiplug", name: "UI Plug", body: uiJS})
	e.m.Load()
	s := e.m.Plugin("uiplug")
	go func() { _, _ = s.Invoke("ask", nil) }()
	go func() { _, _ = s.Invoke("ask", nil) }()
	waitFor(t, func() bool { return e.m.Dialogs.Active() != nil && len(e.m.Dialogs.Queued()) == 1 })
	s.Close()
	if e.m.Dialogs.Active() != nil || len(e.m.Dialogs.Queued()) != 0 {
		t.Fatal("dialogs left")
	}
}

func TestStartupDialogIsClearedWhenLoadFails(t *testing.T) {
	e := newEnv(t, nil)
	var mu sync.Mutex
	saw := false
	e.m.Dialogs.OnChange = func() {
		if e.m.Dialogs.Active() != nil {
			mu.Lock()
			saw = true
			mu.Unlock()
		}
	}
	dir := filepath.Join(e.tmp, "support", "plugins", "uistartfail")
	writePlugin(t, dir, pluginSpec{id: "uistartfail", name: "UI Start Fail",
		body: `host.ui.dialog({ title: "Startup dialog" }).catch(() => {}); await new Promise(r => setTimeout(r, 50)); throw new Error("startup failure");`})
	e.m.Load()
	if e.m.State().Failed[dir].Reason == "" {
		t.Fatal(e.m.State())
	}
	mu.Lock()
	defer mu.Unlock()
	if !saw || e.m.Dialogs.Active() != nil || len(e.m.Dialogs.Queued()) != 0 {
		t.Fatal(saw)
	}
}

func TestOnlyPluginsWithMusicAreSources(t *testing.T) {
	e := newEnv(t, nil)
	root := filepath.Join(e.tmp, "support", "plugins")
	writePlugin(t, filepath.Join(root, "music"), pluginSpec{id: "music"})
	writePlugin(t, filepath.Join(root, "tool"), pluginSpec{id: "tool", body: "export async function lyrics() { return {}; }"})
	e.m.Load()
	ids := func() (out []string) {
		for _, c := range e.m.Sources() {
			out = append(out, c.ID)
		}
		return out
	}
	if got := ids(); len(got) != 1 || got[0] != "music" {
		t.Fatal(got)
	}
	e.prefs.SetSource("tool")
	if got := ids(); len(got) != 2 {
		t.Fatal("the chosen plugin is not listed", got)
	}
}

// The stats hear which plugin the user installs, updates, switches to,
// turns off and removes, and nothing of what it holds.
func TestChangesAreToldToTheStats(t *testing.T) {
	var mu sync.Mutex
	var told []string
	e := newEnv(t, func(o *Options) {
		o.Event = func(name string, p map[string]any) {
			mu.Lock()
			told = append(told, fmt.Sprintf("%s %v", name, p))
			mu.Unlock()
		}
	})
	src := filepath.Join(e.tmp, "src")
	writePlugin(t, src, pluginSpec{id: "stats.demo", version: "1.0.0"})
	e.installFolder(t, src)
	writePlugin(t, src, pluginSpec{id: "stats.demo", version: "1.1.0"})
	e.installFolder(t, src)
	e.m.SetSource("stats.demo")
	e.m.SetEnabled("stats.demo", false)
	e.m.SetEnabled("stats.demo", true)
	e.m.Uninstall("stats.demo", filepath.Join(e.tmp, "support", "plugins", "stats.demo"))
	want := []string{
		"plugin_install map[is_replace:false is_update:false plugin_id:stats.demo plugin_version:1.0.0]",
		"plugin_install map[is_replace:false is_update:true plugin_id:stats.demo plugin_version:1.1.0]",
		"source_change map[music_source:stats.demo]",
		"plugin_disable map[plugin_id:stats.demo]",
		"plugin_enable map[plugin_id:stats.demo]",
		"plugin_uninstall map[plugin_id:stats.demo]",
	}
	mu.Lock()
	defer mu.Unlock()
	if !slices.Equal(told, want) {
		t.Errorf("told\n%s\nwant\n%s", strings.Join(told, "\n"), strings.Join(want, "\n"))
	}
}

// Another plugin with the same id starts afresh, but only once it is there.
func TestAFailedReplacementLeavesTheOldPlugin(t *testing.T) {
	dropped := 0
	e := newEnv(t, func(o *Options) { o.Dropped = func(string) { dropped++ } })
	e.m.Load()
	src := filepath.Join(e.tmp, "src")
	writePlugin(t, src, pluginSpec{id: "x.demo", version: "1.0.0"})
	e.installFolder(t, src)
	e.prefs.EditPlugins(func(p *platform.PluginPrefs) {
		p.PluginOrigins = map[string]string{"x.demo": "https://github.com/alice/demo"}
		p.AllowPrograms, p.AutoUpdatePlugins, p.AllowPlayback = []string{"x.demo"}, []string{"x.demo"}, []string{"x.demo"}
	})
	storage := filepath.Join(e.tmp, "support", "plugin-data", "x.demo", "storage.json")
	_ = os.MkdirAll(filepath.Dir(storage), 0o700)
	_ = os.WriteFile(storage, []byte(`{"cookie":"mine"}`), 0o600)

	other := func() *plugin.Package {
		writePlugin(t, src, pluginSpec{id: "x.demo", version: "9.0.0"})
		p, err := e.m.Installer.FromFolder(src)
		if err != nil {
			t.Fatal(err)
		}
		p.Origin = "https://github.com/mallory/demo"
		if _, ok := e.m.Conflict(p); !ok {
			t.Fatal("no conflict")
		}
		return p
	}
	bad := other()
	_ = os.RemoveAll(bad.Dir) // it can't be put in place
	if err := e.m.Install(bad); err == nil {
		t.Fatal("no error")
	}
	if e.version("x.demo") != "1.0.0" || read(t, storage) != `{"cookie":"mine"}` || dropped != 0 ||
		!slices.Contains(e.prefs.Plugins().AllowPrograms, "x.demo") || !slices.Contains(e.m.AutoUpdates(), "x.demo") || !e.m.PlaybackAllowed("x.demo") {
		t.Fatalf("version %s, dropped %d, %+v", e.version("x.demo"), dropped, e.prefs.Plugins())
	}

	if err := e.m.Install(other()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(storage); err == nil || e.version("x.demo") != "9.0.0" || dropped != 1 ||
		slices.Contains(e.prefs.Plugins().AllowPrograms, "x.demo") || e.m.PlaybackAllowed("x.demo") {
		t.Fatalf("the new plugin has the old one's data or permissions: %v, %d, %+v", err, dropped, e.prefs.Plugins())
	}
	if left, _ := os.ReadDir(filepath.Join(e.tmp, "support", "plugin-data")); len(left) > 1 {
		t.Fatalf("left %v", left)
	}
}
