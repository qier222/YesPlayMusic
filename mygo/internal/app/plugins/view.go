package plugins

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/plugin"
)

// CardKind is the state of an installed plugin.
type CardKind int

const (
	Running CardKind = iota
	Disabled
	Failed
)

// Perms are what a plugin may do outside itself.
type Perms struct {
	Network, Process, IPC, Player []string
}

// Card is an installed plugin as the settings page shows it.
type Card struct {
	Kind                              CardKind
	ID, Dir, Name, Version, Author    string
	Description, Icon                 string // Icon is a file, or ""
	Perms                             Perms
	Ops                               []string
	Update, UpdateOrigin              string // a new version, and where from
	CanCheckUpdate, Linked, CanSignIn bool
	LocalSource                       string
	// MissingSetting is the label of a server setting the plugin needs
	// that is empty.
	MissingSetting string
	Error          string // Failed
	Settings       []model.Setting
}

var settingHost = regexp.MustCompile(`^\{setting:([^{}]+)\}$`)

// ServerSetting reports whether a network entry is a server the user sets.
func ServerSetting(host string) bool { return settingHost.MatchString(strings.TrimSpace(host)) }

func iconOf(m *plugin.Manifest, dir string) string {
	if m.Icon == "" {
		return ""
	}
	p := filepath.Join(dir, m.Icon)
	if _, err := os.Stat(p); err != nil {
		return ""
	}
	return p
}

func opsOf(ops []plugin.Op) []string {
	out := make([]string, len(ops))
	for i, o := range ops {
		out[i] = string(o)
	}
	return out
}

func permsOf(m *plugin.Manifest) Perms {
	return Perms{Network: m.Network, Process: m.Process, IPC: m.IPC, Player: m.Player}
}

func (m *Manager) card(kind CardKind, man *plugin.Manifest, dir string) Card {
	lang := m.lang()
	tr := func(s string) string { return plugin.Translate(dir, lang, s) }
	c := Card{
		Kind: kind, ID: man.ID(), Dir: dir, Name: tr(man.Info.Name), Version: man.Info.Version,
		Author: man.Author, Description: tr(man.Description), Icon: iconOf(man, dir), Perms: permsOf(man),
		CanCheckUpdate: m.CanCheckUpdate(man.ID()), Linked: plugin.IsLinkedPlugin(dir),
		LocalSource: m.LocalSource(man.ID()),
	}
	for _, x := range man.Info.Settings {
		x.Label, x.Help = tr(x.Label), tr(x.Help)
		x.Options = slices.Clone(x.Options)
		for i := range x.Options {
			x.Options[i].Label = tr(x.Options[i].Label)
		}
		c.Settings = append(c.Settings, x)
	}
	if c.Author == "" {
		c.Author = c.ID
	}
	if c.Update = m.update(c.ID); c.Update != "" {
		c.UpdateOrigin = m.UpdateOrigin(c.ID)
	}
	return c
}

func (m *Manager) update(id string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.st.Updates[id]
}

// Cards are the installed plugins: running, then disabled, then failed.
func (m *Manager) Cards() []Card {
	st := m.State()
	var out []Card
	for _, s := range st.Plugins {
		c := m.card(Running, s.Manifest(), s.Dir())
		c.Ops = opsOf(s.Ops())
		c.CanSignIn = s.Can(plugin.OpSignIn)
		for _, h := range s.Manifest().Network {
			if g := settingHost.FindStringSubmatch(strings.TrimSpace(h)); g != nil && strings.TrimSpace(s.Setting(g[1])) == "" {
				c.MissingSetting = g[1]
				for _, x := range s.Info().Settings {
					if x.Key == g[1] && x.Label != "" {
						c.MissingSetting = plugin.Translate(s.Dir(), m.lang(), x.Label)
					}
				}
				break
			}
		}
		out = append(out, c)
	}
	for _, dir := range slices.Sorted(mapsKeys(st.Disabled)) {
		out = append(out, m.card(Disabled, st.Disabled[dir], dir))
	}
	for _, dir := range slices.Sorted(mapsKeys(st.Failed)) {
		name := filepath.Base(dir)
		out = append(out, Card{Kind: Failed, ID: "", Dir: dir, Name: name, Author: dir, Error: st.Failed[dir].Reason})
	}
	return out
}

func mapsKeys[V any](m map[string]V) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

// Pending is a plugin read and waiting for the user to install it.
type Pending struct {
	pkg *plugin.Package
	PackageView
}

// PackageView is what the install dialog shows of a package.
type PackageView struct {
	ID, Name, Version, Author, Description, Icon string
	Source, Release                              string
	Published                                    time.Time
	Local, LocalZip                              bool // from a folder or a .zip on this computer
	GitHub                                       bool // latest code of a GitHub repository
	Perms                                        Perms
	Ops                                          []string
	// Blocked is the app version it needs, when this one is older.
	Blocked string
	// Conflict is set when a different plugin with this id is installed:
	// ConflictFrom says where that one came from, "" when unknown.
	Conflict                 bool
	ConflictFrom             string
	Installed, InstalledName string // the version and name installed, if any
}

func (m *Manager) pending(p *plugin.Package) *Pending {
	lang := m.lang()
	man := p.Manifest
	v := PackageView{
		ID: man.ID(), Name: plugin.Translate(p.Dir, lang, man.Info.Name), Version: man.Info.Version, Author: man.Author,
		Description: plugin.Translate(p.Dir, lang, man.Description), Icon: iconOf(man, p.Dir),
		Source: p.Source, Release: p.Release, Published: p.Published, LocalZip: p.LocalZip,
		Local: p.Origin == "", GitHub: strings.HasPrefix(p.Source, "github.com/"),
		Perms: permsOf(man), Ops: opsOf(p.Ops), Blocked: p.Blocked(m.o.AppVersion),
	}
	v.ConflictFrom, v.Conflict = m.Conflict(p)
	if cur := m.ManifestOf(man.ID()); cur != nil {
		v.Installed = cur.Info.Version
		v.InstalledName = cur.Info.Name
		if d := m.installedDir(man.ID()); d != "" {
			v.InstalledName = plugin.Translate(d, lang, cur.Info.Name)
		}
	}
	return &Pending{pkg: p, PackageView: v}
}

// Discard drops a package the user did not install.
func (p *Pending) Discard() { p.pkg.Discard() }

// Read reads a plugin from a link, a folder or a .zip file, off the main
// thread.
func (m *Manager) Read(link string) (*Pending, error) {
	p, err := m.Installer.Fetch(link)
	if err != nil {
		return nil, err
	}
	return m.pending(p), nil
}

// ReadFolder reads a plugin in a folder.
func (m *Manager) ReadFolder(dir string) (*Pending, error) {
	p, err := m.Installer.FromFolder(dir)
	if err != nil {
		return nil, err
	}
	return m.pending(p), nil
}

// ReadZip reads a plugin in a .zip file.
func (m *Manager) ReadZip(file string) (*Pending, error) {
	p, err := m.Installer.FromZip(file)
	if err != nil {
		return nil, err
	}
	return m.pending(p), nil
}

// InstallPending installs a package the user confirmed.
func (m *Manager) InstallPending(p *Pending) error { return m.Install(p.pkg) }

// SyncView is Sync for the UI: a package to review comes as a Pending.
func (m *Manager) SyncView(id, dir string) (SyncStatus, string, *Pending, error) {
	r, err := m.Sync(id, dir)
	if err != nil {
		return 0, "", nil, err
	}
	var p *Pending
	if r.Package != nil {
		p = m.pending(r.Package)
	}
	return r.Status, r.Version, p, nil
}

// Background runs work off the main thread, then done on it.
func (m *Manager) Background(work func(), done func()) {
	go func() {
		work()
		if done != nil && m.o.Post != nil {
			m.o.Post(done)
		}
	}()
}

// SourceChoice is a music source the user can choose.
type SourceChoice struct{ ID, Name, Icon string }

// Sources are the running plugins that are music sources, by name order of
// loading.
func (m *Manager) Sources() []SourceChoice {
	var out []SourceChoice
	chosen := m.Chosen()
	for _, s := range m.State().Plugins {
		// Only a plugin with a library or a search is a source of music; one
		// chosen before stays listed.
		if !s.Can(plugin.OpLibrary) && !s.Can(plugin.OpSearch) && s.ID() != chosen {
			continue
		}
		out = append(out, SourceChoice{ID: s.ID(), Name: plugin.Translate(s.Dir(), m.lang(), s.Info().Name), Icon: iconOf(s.Manifest(), s.Dir())})
	}
	return out
}

// LyricsProviders lists only enabled plugins that export the standalone lookup.
func (m *Manager) LyricsProviders() []SourceChoice {
	var choices []SourceChoice
	for _, s := range m.State().Plugins {
		if s.Can(plugin.OpLookupLyrics) {
			choices = append(choices, SourceChoice{ID: s.ID(), Name: plugin.Translate(s.Dir(), m.lang(), s.Info().Name)})
		}
	}
	return choices
}

// Chosen is the music source chosen: "local" or a plugin's id.
func (m *Manager) Chosen() string { return m.o.Prefs.Source() }

// Starting reports whether the source chosen is a plugin that was not started
// yet, as the app opens.
func (m *Manager) Starting() bool {
	m.mu.Lock()
	loaded := m.st.Loaded
	m.mu.Unlock()
	return !loaded && m.Chosen() != model.SourceLocal
}

// PluginsDir is the folder plugins are installed in.
func (m *Manager) PluginsDir() string { return m.o.Root }

// Provides are the ops a plugin that isn't running exports, read from its source.
func (m *Manager) Provides(dir string) []string {
	m.mu.Lock()
	man := m.st.Disabled[dir]
	m.mu.Unlock()
	if man == nil {
		return nil
	}
	return opsOf(plugin.ExportsOf(dir, man.Main))
}

// SettingValues are the settings of a plugin, running or disabled: what was
// saved, which may be "", or else the default.
func (m *Manager) SettingValues(id string) map[string]string {
	man := m.ManifestOf(id)
	if man == nil {
		return nil
	}
	saved := map[string]string{}
	if s := m.Plugin(id); s != nil {
		for _, x := range man.Info.Settings {
			saved[x.Key] = s.Setting(x.Key)
		}
	} else {
		saved = plugin.SavedSettings(m.o.DataRoot, id)
	}
	out := map[string]string{}
	for _, x := range man.Info.Settings {
		v, ok := saved[x.Key]
		if !ok {
			v = x.Default
		}
		out[x.Key] = v
	}
	return out
}

// SaveSettings saves the settings of a plugin. A disabled one finds them when
// it is enabled.
func (m *Manager) SaveSettings(id string, values map[string]string) error {
	if s := m.Plugin(id); s != nil {
		return m.SetSettings(s, values)
	}
	if m.ManifestOf(id) == nil {
		return &plugin.Error{Reason: plugin.Closed}
	}
	return plugin.SaveSettings(m.o.DataRoot, id, values)
}

// TestSettings has a running plugin try settings that are not saved, and gives
// what it says, "" when it only says they work.
func (m *Manager) TestSettings(id string, values map[string]string) (string, error) {
	s := m.Plugin(id)
	if s == nil {
		return "", &model.SourceMissing{ID: id}
	}
	return s.TestConnection(values)
}

// ProgramsAllowed reports whether the user let a plugin start programs.
func (m *Manager) ProgramsAllowed(id string) bool {
	return slices.Contains(m.o.Prefs.Plugins().AllowPrograms, id)
}

// DiagnosticsText is a plugin's diagnostics log as text to copy.
func (m *Manager) DiagnosticsText(dir string) string { return m.Diagnostics(dir).Text(diagTime) }

// DiagnosticLines are a plugin's diagnostics log, an entry a line, newest last.
func (m *Manager) DiagnosticLines(dir string) []string {
	var out []string
	for _, e := range m.Diagnostics(dir).Entries() {
		out = append(out, strings.TrimRight(plugin.EntryText(&e, diagTime), "\n"))
	}
	return out
}

// ClearDiagnostics empties a plugin's diagnostics log.
func (m *Manager) ClearDiagnostics(dir string) { m.Diagnostics(dir).Clear() }

func diagTime(t time.Time) string     { return t.Local().Format("2006-01-02 15:04:05.000") }
func (m *Manager) AppVersion() string { return m.o.AppVersion }
