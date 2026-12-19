// Package settings holds the user's choices and saves them as they change.
package settings

import (
	"log"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
)

// saveDelay gathers the changes of a drag into one write.
const saveDelay = 500 * time.Millisecond

// Settings is the user's choices. Its methods may be called from any
// goroutine.
type Settings struct {
	file platform.PrefsFile

	mu      sync.Mutex
	prefs   platform.Prefs
	pending *time.Timer // the write to come, nil without one
}

// New reads the settings in file.
func New(file platform.PrefsFile) *Settings {
	prefs, err := file.Load()
	if err != nil {
		log.Printf("settings: %v", err)
	}
	return &Settings{file: file, prefs: prefs}
}

// Prefs returns the choices as they are now.
func (s *Settings) Prefs() platform.Prefs {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.prefs
}

// SetVolume remembers how loud the user wants it.
func (s *Settings) SetVolume(volume float64, muted bool) {
	s.change(func(p *platform.Prefs) { p.Volume, p.Muted = volume, muted })
}

// SetTone remembers how the user wants the songs evened out and equalized.
func (s *Settings) SetTone(gain model.GainMode, equalizer model.Equalizer) {
	s.change(func(p *platform.Prefs) { p.Gain, p.Equalizer = gain, equalizer })
}

// DefaultCacheLimit is the cap of the caches until the user sets one.
const DefaultCacheLimit = 5 << 30

// CacheLimit is the cap of the caches on disk in bytes, 0 for none.
func (s *Settings) CacheLimit() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	if n := s.prefs.CacheLimitBytes; n != nil && *n >= 0 {
		return *n
	}
	return DefaultCacheLimit
}

// SetCacheLimit remembers the cap of the caches.
func (s *Settings) SetCacheLimit(n int64) {
	s.change(func(p *platform.Prefs) { p.CacheLimitBytes = &n })
}

// Source is the music source chosen.
func (s *Settings) Source() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.prefs.Source == "" {
		return "local"
	}
	return s.prefs.Source
}

// SetSource remembers the music source chosen.
func (s *Settings) SetSource(id string) { s.change(func(p *platform.Prefs) { p.Source = id }) }

// AccountID is who was last known signed in to a source, "" for no one.
func (s *Settings) AccountID(source string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.prefs.AccountIDs[source]
}

// SetAccountID remembers who is signed in to a source, "" for no one.
func (s *Settings) SetAccountID(source, id string) {
	if s.AccountID(source) == id {
		return
	}
	s.change(func(p *platform.Prefs) {
		ids := maps.Clone(p.AccountIDs)
		if ids == nil {
			ids = map[string]string{}
		}
		if id == "" {
			delete(ids, source)
		} else {
			ids[source] = id
		}
		p.AccountIDs = ids
	})
}

// Plugins are the choices about plugins.
func (s *Settings) Plugins() platform.PluginPrefs {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.prefs.PluginPrefs
	p.DisabledPlugins = slices.Clone(p.DisabledPlugins)
	p.AllowPlayback = slices.Clone(p.AllowPlayback)
	p.AllowPrograms = slices.Clone(p.AllowPrograms)
	p.AutoUpdatePlugins = slices.Clone(p.AutoUpdatePlugins)
	p.PluginOrigins = maps.Clone(p.PluginOrigins)
	p.PluginLocalSources = maps.Clone(p.PluginLocalSources)
	return p
}

// EditPlugins changes the choices about plugins and saves them at once, as a
// crash right after installing must not forget where a plugin came from.
func (s *Settings) EditPlugins(edit func(*platform.PluginPrefs)) {
	s.change(func(p *platform.Prefs) { edit(&p.PluginPrefs) })
	s.Flush()
}

// SetPlaybackGrant saves consent before publishing a grant. Revocation is
// effective in this process immediately, even when writing the file fails.
func (s *Settings) SetPlaybackGrant(id string, on bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.prefs
	grants := slices.DeleteFunc(slices.Clone(next.AllowPlayback), func(grant string) bool { return grant == id })
	if on {
		grants = append(grants, id)
		slices.Sort(grants)
	}
	next.AllowPlayback = grants
	if !on {
		s.prefs.AllowPlayback = grants
	}
	if err := s.file.Save(next); err != nil {
		return err
	}
	s.prefs = next
	if s.pending != nil {
		s.pending.Stop()
		s.pending = nil
	}
	return nil
}

func (s *Settings) change(edit func(*platform.Prefs)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	edit(&s.prefs)
	if s.pending == nil {
		s.pending = time.AfterFunc(saveDelay, s.Flush)
	}
}

// Flush writes what was changed and not saved yet, as the app quits.
func (s *Settings) Flush() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending == nil {
		return
	}
	s.pending.Stop()
	s.pending = nil
	if err := s.file.Save(s.prefs); err != nil {
		log.Printf("settings: %v", err)
	}
}
