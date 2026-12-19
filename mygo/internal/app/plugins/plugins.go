// Package plugins runs the installed plugins and installs, updates, syncs and
// removes them, as the Flutter version does.
package plugins

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
	"github.com/qier222/YesPlayMusic/mygo/internal/plugin"
)

// Prefs keep the user's choices about plugins.
type Prefs interface {
	Plugins() platform.PluginPrefs
	EditPlugins(func(*platform.PluginPrefs))
	SetPlaybackGrant(string, bool) error
	Source() string
	SetSource(id string)
	// AccountID is who was last known signed in to a plugin, "" for no one.
	AccountID(source string) string
	SetAccountID(source, id string)
}

// Options set up the plugins.
type Options struct {
	Root       string // plugins/<id>
	DataRoot   string // plugin-data/<id>
	AppVersion string
	Language   string
	Prefs      Prefs
	// Post runs a function on the main thread; nil in tests.
	Post  func(func())
	Toast func(text string)
	// Ask answers what plugins ask of the app besides toasts, dialogs and
	// signing in: player.*, cache.invalidate.
	Ask func(s *plugin.Source, op string, args map[string]any) (any, error)
	// SetPlaying runs on the main thread only for a live, explicitly authorized
	// plugin. It controls only the current song; it does not return player data.
	SetPlaying func(bool)
	// SourceChanged is told on the main thread that another music source was
	// chosen, or local music in place of one turned off or removed.
	SourceChanged func()
	// AccountChanged is told when who is signed in to a plugin changed.
	AccountChanged func(id string)
	// Dropped is told when a plugin's cached content is no longer good.
	Dropped func(id string)
	// Explain words an error in the user's language; nil in tests, which
	// get its own text.
	Explain func(error) string
	// AutoUpdated is the toast for a plugin that updated itself.
	AutoUpdated func(name, version string) string
	// Event tells the anonymous stats of a change the user made: which
	// plugin, never what it holds.
	Event     func(name string, params map[string]any)
	Slice     time.Duration // how long a plugin may run at once; 0 is the default
	Client    *http.Client
	GitHubAPI string
}

// Failure is why a plugin isn't running.
type Failure struct {
	Reason, Detail string
}

// State is the plugins as they are now.
type State struct {
	Loaded   bool
	Plugins  []*plugin.Source
	Failed   map[string]Failure          // by folder
	Disabled map[string]*plugin.Manifest // by folder
	Updates  map[string]string           // new versions by id
}

// Manager runs the plugins. Its methods that change plugins block and must be
// called off the main thread; the rest may be called anywhere.
type Manager struct {
	o         Options
	Installer *plugin.Installer
	Dialogs   *Dialogs
	diag      plugin.DiagnosticsStore
	rev       *ui.Signal[int]
	diagRev   *ui.Signal[int]
	diagDue   atomic.Bool

	control playbackControl

	work sync.Mutex // one load, install or removal at a time

	mu       sync.Mutex
	st       State
	gen      int
	restarts map[string]time.Time
	language string
	acct     accounts

	playing  atomic.Pointer[string] // the source of the song that plays
	updating atomic.Bool            // plugins update themselves
}

// New makes the manager; Load starts the plugins.
func New(o Options) *Manager {
	m := &Manager{
		o:         o,
		Installer: &plugin.Installer{Root: o.Root, AppVersion: o.AppVersion, Client: o.Client, GitHubAPI: o.GitHubAPI},
		Dialogs:   &Dialogs{},
		restarts:  map[string]time.Time{},
		language:  o.Language,
		st:        State{Failed: map[string]Failure{}, Disabled: map[string]*plugin.Manifest{}, Updates: map[string]string{}},
	}
	if m.language == "" {
		m.language = "zh-CN"
	}
	if o.Post != nil {
		m.rev = ui.NewSignalFunc(0, nil)
		m.diagRev = ui.NewSignalFunc(0, nil)
	}
	m.Dialogs.OnChange = m.changed
	return m
}

func (m *Manager) changed() {
	if m.o.Post != nil {
		m.o.Post(func() { m.rev.Set(m.rev.Peek() + 1) })
	}
}

// diagChanged tells views of diagnostics, at most once a frame's worth of
// posts however fast a plugin logs.
func (m *Manager) diagChanged() {
	if m.o.Post == nil || !m.diagDue.CompareAndSwap(false, true) {
		return
	}
	m.o.Post(func() {
		m.diagDue.Store(false)
		m.diagRev.Set(m.diagRev.Peek() + 1)
	})
}

// WatchDiagnostics makes the calling view follow the diagnostics logs; the
// count it returns goes up on each change.
func (m *Manager) WatchDiagnostics() int {
	if m.diagRev == nil {
		return 0
	}
	return m.diagRev.Get()
}

// Watch makes the calling view follow changes; main thread only.
func (m *Manager) Watch() {
	if m.rev != nil {
		m.rev.Get()
	}
}

// State is a copy of the plugins' state.
func (m *Manager) State() State {
	m.mu.Lock()
	defer m.mu.Unlock()
	return State{
		Loaded: m.st.Loaded, Plugins: slices.Clone(m.st.Plugins), Failed: maps.Clone(m.st.Failed),
		Disabled: maps.Clone(m.st.Disabled), Updates: maps.Clone(m.st.Updates),
	}
}

// Plugin is the running plugin with id, or nil.
func (m *Manager) Plugin(id string) *plugin.Source {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.st.Plugins {
		if s.ID() == id {
			return s
		}
	}
	return nil
}

// Current is the music source chosen when it is a running plugin, or nil.
func (m *Manager) Current() *plugin.Source {
	id := m.o.Prefs.Source()
	if id == "local" {
		return nil
	}
	return m.Plugin(id)
}

// SetSource chooses the music source: "local" or a plugin's id. Choosing the
// same again changes nothing. Main thread only.
func (m *Manager) SetSource(id string) {
	if id == m.o.Prefs.Source() {
		return
	}
	m.o.Prefs.SetSource(id)
	m.event("source_change", map[string]any{"music_source": id})
	if m.o.SourceChanged != nil {
		m.o.SourceChanged()
	}
	m.changed()
}

// leave chooses local music if the source is the plugin with id, which is
// turned off or removed.
func (m *Manager) leave(id string) {
	if id == "" || m.o.Prefs.Source() != id {
		return
	}
	m.o.Prefs.SetSource(model.SourceLocal)
	if m.o.SourceChanged != nil && m.o.Post != nil {
		m.o.Post(m.o.SourceChanged)
	}
}

func (m *Manager) event(name string, params map[string]any) {
	if m.o.Event != nil {
		m.o.Event(name, params)
	}
}

// Diagnostics is the log of the plugin in dir.
func (m *Manager) Diagnostics(dir string) *plugin.Diagnostics {
	d := m.diag.Get(dir)
	if d.OnChange == nil {
		d.OnChange = m.diagChanged
	}
	return d
}

// SetLanguage tells the plugins the app's language.
func (m *Manager) SetLanguage(tag string) {
	m.mu.Lock()
	if tag == m.language {
		m.mu.Unlock()
		return
	}
	m.language = tag
	list := slices.Clone(m.st.Plugins)
	m.mu.Unlock()
	plugin.ClearLocales("")
	for _, s := range list {
		s.SetLanguage(tag)
	}
	m.changed()
}

func set(list []string) map[string]bool {
	out := map[string]bool{}
	for _, x := range list {
		out[x] = true
	}
	return out
}

func (m *Manager) options() plugin.SourceOptions {
	m.mu.Lock()
	lang := m.language
	m.mu.Unlock()
	return plugin.SourceOptions{
		DataRoot: m.o.DataRoot, Slice: m.o.Slice, Language: lang, AppVersion: m.o.AppVersion,
		LogFor: func(dir string) func(string, string) {
			return func(level, msg string) { m.Diagnostics(dir).Console(level, msg) }
		},
		Ask:     m.ask,
		Closing: func(s *plugin.Source) { m.Dialogs.ClosePlugin(s); m.closeSignIns(s) },
	}
}

func (m *Manager) ask(s *plugin.Source, op string, args map[string]any) (any, error) {
	name := s.Translate(m.lang(), s.Info().Name)
	switch op {
	case "player.play", "player.pause":
		return nil, m.controlPlaying(s, op == "player.play")
	case "ui.toast":
		if m.o.Toast != nil {
			m.o.Toast(fmt.Sprintf("%s · %v", name, args["text"]))
		}
		return nil, nil
	case "ui.dialog":
		str := func(k string) string { v, _ := args[k].(string); return v }
		danger, _ := args["danger"].(bool)
		c, err := m.Dialogs.Ask(&DialogRequest{Owner: s, PluginID: s.ID(), PluginName: name, Title: str("title"),
			Message: str("message"), ConfirmText: str("confirmText"), CancelText: str("cancelText"), Danger: danger})
		if err != nil {
			return nil, err
		}
		return <-c, nil
	case "webSignIn":
		return m.webSignIn(s, name, args)
	case "signInPrompt":
		m.signInPrompt(s, name, args)
		return nil, nil
	}
	if m.o.Ask != nil {
		return m.o.Ask(s, op, args)
	}
	return nil, errors.New(op + " is not available")
}

func (m *Manager) lang() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.language
}

func (m *Manager) instrument(s *plugin.Source) {
	s.OnTrace(func(t plugin.CallTrace) {
		if t.Err != nil {
			t.Error = m.explain(t.Err)
		}
		m.Diagnostics(s.Dir()).Call(t)
	})
	s.OnStopped(func(s *plugin.Source) { go m.stopped(s) })
}

func (m *Manager) explain(err error) string {
	if m.o.Explain == nil {
		return err.Error()
	}
	return m.o.Explain(err)
}

// Load (re)starts every plugin in the plugins folder.
func (m *Manager) Load() {
	m.work.Lock()
	defer m.work.Unlock()
	// Left when the app ended in the middle of replacing one.
	if left, _ := filepath.Glob(filepath.Join(m.o.DataRoot, replacedPrefix+"*")); m.o.DataRoot != "" {
		for _, dir := range left {
			_ = os.RemoveAll(dir)
		}
	}
	m.load()
}

func (m *Manager) load() {
	m.mu.Lock()
	m.gen++
	old := m.st.Plugins
	first := !m.st.Loaded
	m.mu.Unlock()
	for _, s := range old {
		m.Diagnostics(s.Dir()).Lifecycle("reload", "Stopped for reload", "")
		m.Dialogs.ClosePlugin(s)
		s.Close()
	}
	_ = os.MkdirAll(m.o.Root, 0o755)
	if first {
		m.Installer.CleanUp()
	}
	p := m.o.Prefs.Plugins()
	started, failed, skipped := plugin.StartAll(m.o.Root, m.options(), set(p.DisabledPlugins), set(p.AllowPrograms))
	fails := map[string]Failure{}
	for dir, e := range failed {
		why := m.explain(e)
		fails[dir] = Failure{Reason: why, Detail: e.Detail}
		m.Diagnostics(dir).Lifecycle("loadFailed", why, e.Detail)
	}
	for _, s := range started {
		m.instrument(s)
		m.Diagnostics(s.Dir()).Lifecycle("loaded", "Loaded", "")
	}
	m.mu.Lock()
	m.st.Plugins, m.st.Failed, m.st.Disabled, m.st.Loaded = started, fails, skipped, true
	m.mu.Unlock()
	m.changed()
	m.refreshAccounts(started)
}

// Close stops every plugin.
func (m *Manager) Close() {
	m.Dialogs.Close()
	m.mu.Lock()
	m.gen++
	list := m.st.Plugins
	m.st.Plugins = nil
	m.mu.Unlock()
	for _, s := range list {
		s.Close()
	}
}

// stopped restarts a plugin that ran away or ran out of memory, once a
// minute; a second stop within the minute leaves it failed until reloaded.
func (m *Manager) stopped(s *plugin.Source) {
	why := m.explain(&plugin.Fault{Kind: plugin.Stopped, Plugin: s.Info().Name})
	if e := s.Stopped(); e != nil {
		why = m.explain(e)
	}
	m.mu.Lock()
	if !slices.Contains(m.st.Plugins, s) {
		m.mu.Unlock()
		return
	}
	last, ok := m.restarts[s.Dir()]
	now := time.Now()
	again := ok && now.Sub(last) <= time.Minute
	if !again {
		m.restarts[s.Dir()] = now
	}
	gen := m.gen
	m.mu.Unlock()
	m.Dialogs.ClosePlugin(s)
	m.Diagnostics(s.Dir()).Lifecycle("stopped", why, "")
	if again {
		m.drop(s, why)
		return
	}
	m.Diagnostics(s.Dir()).Lifecycle("autoRestart", "Automatic restart", "")
	// Closed first, so the programs it started end and give back what they
	// held, such as a port, before the new one starts them again.
	s.Close()
	o := m.options()
	o.AllowPrograms = slices.Contains(m.o.Prefs.Plugins().AllowPrograms, s.ID())
	o.Log = o.LogFor(s.Dir())
	next, err := plugin.StartSource(s.Dir(), o)
	if err != nil {
		var se *model.SourceError
		reason, detail := m.explain(err), ""
		if errors.As(err, &se) {
			detail = se.Detail
		}
		m.Diagnostics(s.Dir()).Lifecycle("restartFailed", reason, detail)
		m.drop(s, reason)
		return
	}
	m.mu.Lock()
	i := slices.Index(m.st.Plugins, s)
	if gen != m.gen || i < 0 {
		m.mu.Unlock()
		next.Close()
		return
	}
	m.st.Plugins = slices.Clone(m.st.Plugins)
	m.st.Plugins[i] = next
	m.mu.Unlock()
	m.instrument(next)
	m.Diagnostics(next.Dir()).Lifecycle("loaded", "Loaded after automatic restart", "")
	m.changed()
}

func (m *Manager) drop(s *plugin.Source, why string) {
	m.mu.Lock()
	i := slices.Index(m.st.Plugins, s)
	if i < 0 {
		m.mu.Unlock()
		return
	}
	m.st.Plugins = slices.Delete(slices.Clone(m.st.Plugins), i, i+1)
	m.st.Failed = maps.Clone(m.st.Failed)
	m.st.Failed[s.Dir()] = Failure{Reason: why}
	// Logged before the lock is let go, so whoever sees the failure finds it
	// in the log too.
	m.Diagnostics(s.Dir()).Lifecycle("broken", why, "")
	m.mu.Unlock()
	s.Close()
	if m.o.Toast != nil {
		m.o.Toast(why)
	}
	m.changed()
}

func toggle(list []string, id string, on bool) []string {
	list = slices.DeleteFunc(slices.Clone(list), func(x string) bool { return x == id })
	if on {
		list = append(list, id)
	}
	sort.Strings(list)
	return list
}

// SetEnabled enables or disables a plugin. Disabling the music source
// chooses local music.
func (m *Manager) SetEnabled(id string, on bool) {
	m.o.Prefs.EditPlugins(func(p *platform.PluginPrefs) { p.DisabledPlugins = toggle(p.DisabledPlugins, id, !on) })
	if on {
		m.event("plugin_enable", map[string]any{"plugin_id": id})
	} else {
		m.event("plugin_disable", map[string]any{"plugin_id": id})
	}
	if !on {
		m.leave(id)
	}
	m.Load()
}

// SetAllowPrograms lets a plugin run local programs, or no longer.
func (m *Manager) SetAllowPrograms(id string, on bool) {
	m.o.Prefs.EditPlugins(func(p *platform.PluginPrefs) { p.AllowPrograms = toggle(p.AllowPrograms, id, on) })
	m.Load()
}

// SetSettings saves a plugin's settings; its cached content is dropped when
// one changed.
func (m *Manager) SetSettings(s *plugin.Source, values map[string]string) error {
	changed := false
	for k, v := range values {
		if s.Setting(k) == v {
			continue
		}
		if err := s.SetSetting(k, v); err != nil {
			return err
		}
		changed = true
	}
	if changed {
		if m.o.Dropped != nil {
			m.o.Dropped(s.ID())
		}
		m.changed()
		// Another server or key may be another account.
		m.refreshAccount(s, true)
	}
	return nil
}

// installedDir is the folder of the plugin with id, running or not, or "".
func (m *Manager) installedDir(id string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.st.Plugins {
		if s.ID() == id {
			return s.Dir()
		}
	}
	dirs := slices.Sorted(maps.Keys(m.st.Disabled))
	for _, d := range dirs {
		if m.st.Disabled[d].ID() == id {
			return d
		}
	}
	return ""
}

// ManifestOf is the plugin.json of the plugin with id, running or not.
func (m *Manager) ManifestOf(id string) *plugin.Manifest {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.st.Plugins {
		if s.ID() == id {
			return s.Manifest()
		}
	}
	for _, x := range m.st.Disabled {
		if x.ID() == id {
			return x
		}
	}
	return nil
}

// IsLinked reports whether the plugin with id is a link to its folder.
func (m *Manager) IsLinked(id string) bool {
	d := m.installedDir(id)
	return d != "" && plugin.IsLinkedPlugin(d)
}

// UpdateOrigin is where the plugin with id updates from: the link it was
// installed from, or the repository in its plugin.json.
func (m *Manager) UpdateOrigin(id string) string {
	if o := m.o.Prefs.Plugins().PluginOrigins[id]; o != "" {
		return o
	}
	if man := m.ManifestOf(id); man != nil {
		return man.Repository
	}
	return ""
}

// LocalSource is the folder the plugin with id was copied from, or "".
func (m *Manager) LocalSource(id string) string {
	return m.o.Prefs.Plugins().PluginLocalSources[id]
}

// Conflict is, when a different plugin with the package's id is installed,
// where that one came from; ok is false when there is none.
func (m *Manager) Conflict(p *plugin.Package) (from string, ok bool) {
	id := p.Manifest.ID()
	if m.installedDir(id) == "" || p.Origin == "" {
		return "", false
	}
	old := m.UpdateOrigin(id)
	if plugin.SameOrigin(old, p.Origin) {
		return "", false
	}
	return plugin.OriginLabel(old), true
}

// replacedPrefix starts the name of the data of a plugin being replaced.
const replacedPrefix = ".replaced-"

// Install installs or updates a package the user confirmed and reloads.
// Replacing a different plugin with the same id starts it afresh, without
// the old one's data and permissions.
func (m *Manager) Install(p *plugin.Package) error {
	m.work.Lock()
	defer m.work.Unlock()
	id := p.Manifest.ID()
	old := m.installedDir(id)
	_, replace := m.Conflict(p)
	if s := m.Plugin(id); s != nil {
		// Its child processes must let go of its files before they move.
		m.Dialogs.ClosePlugin(s)
		s.Close()
	}
	// The old one's data goes once the new one is there: if that fails, the old
	// one stays, with its sign-in.
	data, aside := filepath.Join(m.o.DataRoot, id), filepath.Join(m.o.DataRoot, replacedPrefix+id)
	if replace {
		_ = os.RemoveAll(aside)
		if err := os.Rename(data, aside); err != nil && !errors.Is(err, fs.ErrNotExist) {
			m.load()
			return &plugin.InstallError{Kind: plugin.InstallFailed, Detail: err.Error()}
		}
	}
	if _, err := m.Installer.Install(p, old); err != nil {
		if replace {
			_ = os.Rename(aside, data)
		}
		m.load()
		return err
	}
	if replace {
		_ = os.RemoveAll(aside)
		m.o.Prefs.EditPlugins(func(pp *platform.PluginPrefs) {
			pp.DisabledPlugins = toggle(pp.DisabledPlugins, id, false)
			pp.AllowPrograms = toggle(pp.AllowPrograms, id, false)
			pp.AutoUpdatePlugins = toggle(pp.AutoUpdatePlugins, id, false)
		})
		if m.o.Dropped != nil {
			m.o.Dropped(id)
		}
	}
	m.event("plugin_install", map[string]any{
		"plugin_id": id, "plugin_version": p.Manifest.Info.Version,
		"is_update": strconv.FormatBool(old != "" && !replace), "is_replace": strconv.FormatBool(replace),
	})
	m.o.Prefs.EditPlugins(func(pp *platform.PluginPrefs) {
		// Carry a control grant only across an update from the same recorded
		// install origin. A newly installed same-id folder is not that plugin.
		same := p.Local != "" && pp.PluginLocalSources[id] == filepath.Clean(p.Local) ||
			p.Origin != "" && pp.PluginOrigins[id] == p.Origin
		if old == "" || replace || !same || !slices.Contains(p.Manifest.Player, "control") {
			pp.AllowPlayback = toggle(pp.AllowPlayback, id, false)
		}
		if pp.PluginOrigins == nil {
			pp.PluginOrigins = map[string]string{}
		}
		if pp.PluginLocalSources == nil {
			pp.PluginLocalSources = map[string]string{}
		}
		if p.Origin == "" {
			delete(pp.PluginOrigins, id)
		} else {
			pp.PluginOrigins[id] = p.Origin
		}
		if p.Local != "" {
			pp.PluginLocalSources[id] = filepath.Clean(p.Local)
		} else if p.Origin != "" {
			delete(pp.PluginLocalSources, id)
		}
	})
	m.mu.Lock()
	delete(m.st.Updates, id)
	m.mu.Unlock()
	m.load()
	return nil
}

// SyncStatus is how syncing a plugin from its folder went.
type SyncStatus int

const (
	Synced SyncStatus = iota
	NeedsReview
	MissingSource
)

// SyncResult is what Sync did.
type SyncResult struct {
	Status  SyncStatus
	Version string          // Synced
	Package *plugin.Package // NeedsReview: the user decides
}

// Sync copies a plugin again from the folder it was installed from, or from
// dir when given. New permissions or a newer app needed leave the package
// for the user to review.
func (m *Manager) Sync(id, dir string) (SyncResult, error) {
	installed := m.installedDir(id)
	current := m.ManifestOf(id)
	if installed == "" || current == nil {
		return SyncResult{}, &plugin.InstallError{Kind: plugin.InstallNotInstalled, Detail: id}
	}
	if plugin.IsLinkedPlugin(installed) {
		return SyncResult{}, &plugin.InstallError{Kind: plugin.InstallSyncLinked}
	}
	if dir == "" {
		dir = m.LocalSource(id)
	}
	if dir == "" {
		return SyncResult{Status: MissingSource}, nil
	}
	dir = filepath.Clean(dir)
	if _, err := os.ReadDir(dir); err != nil {
		return SyncResult{Status: MissingSource}, nil
	}
	if plugin.PathsOverlap(dir, installed) || plugin.PathsOverlap(dir, filepath.Join(m.o.Root, id)) {
		return SyncResult{}, &plugin.InstallError{Kind: plugin.InstallSyncOverlap}
	}
	p, err := m.Installer.FromFolder(dir)
	if err != nil {
		return SyncResult{}, err
	}
	if p.Manifest.ID() != id {
		p.Discard()
		return SyncResult{}, &plugin.InstallError{Kind: plugin.InstallSyncIDMismatch, Detail: p.Manifest.ID()}
	}
	if p.Blocked(m.o.AppVersion) != "" || plugin.PermissionsGrow(current, p.Manifest) {
		return SyncResult{Status: NeedsReview, Package: p}, nil
	}
	if err := m.Install(p); err != nil {
		p.Discard()
		return SyncResult{}, err
	}
	return SyncResult{Status: Synced, Version: p.Manifest.Info.Version}, nil
}

// Uninstall deletes a plugin's folder and data. A plugin that failed to
// load may have no id: only its folder goes.
func (m *Manager) Uninstall(id, dir string) {
	m.work.Lock()
	defer m.work.Unlock()
	if s := m.Plugin(id); s != nil {
		m.Dialogs.ClosePlugin(s)
		s.Close()
	}
	m.leave(id)
	if id != "" {
		m.event("plugin_uninstall", map[string]any{"plugin_id": id})
	}
	if err := os.RemoveAll(dir); err != nil {
		log.Printf("plugins: %v", err)
	}
	if id != "" {
		_ = os.RemoveAll(filepath.Join(m.o.DataRoot, id))
	}
	m.o.Prefs.EditPlugins(func(p *platform.PluginPrefs) {
		p.DisabledPlugins = toggle(p.DisabledPlugins, id, false)
		p.AllowPrograms = toggle(p.AllowPrograms, id, false)
		p.AllowPlayback = toggle(p.AllowPlayback, id, false)
		p.AutoUpdatePlugins = toggle(p.AutoUpdatePlugins, id, false)
		delete(p.PluginOrigins, id)
		delete(p.PluginLocalSources, id)
	})
	m.mu.Lock()
	delete(m.st.Updates, id)
	m.mu.Unlock()
	if m.o.Dropped != nil && id != "" {
		m.o.Dropped(id)
	}
	m.load()
	m.diag.Remove(dir)
}
