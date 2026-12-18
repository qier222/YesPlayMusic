package plugins

import (
	"log"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
	"github.com/qier222/YesPlayMusic/mygo/internal/plugin"
)

// Plugins that update themselves are checked FirstUpdate after the start, then
// every UpdateInterval.
const (
	FirstUpdate    = 10 * time.Second
	UpdateInterval = 6 * time.Hour
)

// CanCheckUpdate reports whether the plugin with id updates from a GitHub
// repository's releases; a branch has no versions.
func (m *Manager) CanCheckUpdate(id string) bool {
	g := plugin.ParseGitHub(m.UpdateOrigin(id))
	return g != nil && g.Ref == ""
}

// CheckUpdate looks for a newer release of the plugin with id and returns
// its version, or "" when it is up to date.
func (m *Manager) CheckUpdate(id string) (string, error) {
	g := plugin.ParseGitHub(m.UpdateOrigin(id))
	cur := m.ManifestOf(id)
	if g == nil || g.Ref != "" || cur == nil {
		return "", nil
	}
	v, err := m.Installer.LatestGitHubVersion(g)
	if err != nil {
		return "", err
	}
	m.mu.Lock()
	if v != "" && plugin.CompareVersions(v, cur.Info.Version) > 0 {
		m.st.Updates[id] = v
	} else {
		delete(m.st.Updates, id)
		v = ""
	}
	m.mu.Unlock()
	m.changed()
	return v, nil
}

// AutoUpdates are the plugins that install their new versions themselves.
func (m *Manager) AutoUpdates() []string { return m.o.Prefs.Plugins().AutoUpdatePlugins }

// SetAutoUpdate has a plugin install its new versions itself, or no longer. One
// known already is installed now.
func (m *Manager) SetAutoUpdate(id string, on bool) {
	m.o.Prefs.EditPlugins(func(p *platform.PluginPrefs) { p.AutoUpdatePlugins = toggle(p.AutoUpdatePlugins, id, on) })
	m.changed()
	if on {
		go m.autoUpdate()
	}
}

// SetPlaying tells the manager which plugin's song plays, "" for none: that
// plugin isn't updated under the song.
func (m *Manager) SetPlaying(source string) { m.playing.Store(&source) }

func (m *Manager) plays(id string) bool {
	at := m.playing.Load()
	return at != nil && *at == id
}

// CheckUpdates checks every plugin that can be, then installs the updates
// of those that update themselves.
func (m *Manager) CheckUpdates() {
	st := m.State()
	ids := map[string]bool{}
	for _, s := range st.Plugins {
		ids[s.ID()] = true
	}
	for _, x := range st.Disabled {
		ids[x.ID()] = true
	}
	for id := range ids {
		if !m.CanCheckUpdate(id) {
			continue
		}
		if _, err := m.CheckUpdate(id); err != nil {
			log.Printf("plugin %s: update check: %v", id, err)
		}
	}
	m.autoUpdate()
}

// autoUpdate installs available updates of plugins that update themselves,
// except versions that ask for more permissions or a newer app, and the plugin
// whose song plays. One runs at a time.
func (m *Manager) autoUpdate() {
	if !m.updating.CompareAndSwap(false, true) {
		return
	}
	defer m.updating.Store(false)
	for _, id := range m.AutoUpdates() {
		m.mu.Lock()
		_, has := m.st.Updates[id]
		m.mu.Unlock()
		origin, cur := m.UpdateOrigin(id), m.ManifestOf(id)
		if !has || origin == "" || cur == nil || m.plays(id) {
			continue
		}
		p, err := m.Installer.Fetch(origin)
		if err != nil {
			log.Printf("plugin %s: auto update: %v", id, err)
			continue
		}
		_, conflict := m.Conflict(p)
		if p.Blocked(m.o.AppVersion) != "" || p.Manifest.ID() != id || conflict || plugin.PermissionsGrow(cur, p.Manifest) || m.plays(id) {
			p.Discard()
			continue
		}
		if err := m.Install(p); err != nil {
			log.Printf("plugin %s: auto update: %v", id, err)
			p.Discard()
			continue
		}
		if m.o.Toast != nil && m.o.AutoUpdated != nil {
			m.o.Toast(m.o.AutoUpdated(cur.Info.Name, p.Manifest.Info.Version))
		}
	}
}

// Schedule checks plugins that update themselves shortly after start, then
// every UpdateInterval, until stop is closed.
func (m *Manager) Schedule(stop <-chan struct{}) {
	go func() {
		wait := FirstUpdate
		for {
			select {
			case <-stop:
				return
			case <-time.After(wait):
			}
			wait = UpdateInterval
			if len(m.AutoUpdates()) > 0 {
				m.CheckUpdates()
			}
		}
	}()
}
