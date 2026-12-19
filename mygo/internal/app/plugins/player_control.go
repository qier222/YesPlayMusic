package plugins

import (
	"errors"
	"slices"
	"sync"

	"github.com/qier222/YesPlayMusic/mygo/internal/plugin"
)

// A revoke followed by a re-grant must not revive a request already in the
// main-thread queue. Grants are durable; generations are process-local.
type playbackControl struct {
	mu          sync.Mutex
	generation  map[string]uint64
	retryRevoke map[string]bool
}

var errControlDenied = errors.New("player control: permission not granted for this plugin")

func (m *Manager) PlaybackAllowed(id string) bool {
	return slices.Contains(m.o.Prefs.Plugins().AllowPlayback, id)
}

// SetAllowPlayback applies the user's decision to the installation that was
// actually shown in the permission sheet, not a replacement with the same id.
func (m *Manager) SetAllowPlayback(man *plugin.Manifest, on bool) error {
	m.work.Lock()
	defer m.work.Unlock()
	if man == nil || m.ManifestOf(man.ID()) != man || !slices.Contains(man.Player, "control") {
		return errControlDenied
	}
	m.control.mu.Lock()
	defer m.control.mu.Unlock()
	id := man.ID()
	if m.PlaybackAllowed(id) == on && !m.control.retryRevoke[id] {
		return nil
	}
	if m.control.generation == nil {
		m.control.generation = make(map[string]uint64)
	}
	m.control.generation[id]++
	if err := m.o.Prefs.SetPlaybackGrant(id, on); err != nil {
		if !on {
			if m.control.retryRevoke == nil {
				m.control.retryRevoke = make(map[string]bool)
			}
			m.control.retryRevoke[id] = true
		}
		return err
	}
	delete(m.control.retryRevoke, id)
	return nil
}

func (m *Manager) controlPlaying(s *plugin.Source, on bool) error {
	if m.o.SetPlaying == nil || m.o.Post == nil {
		return errors.New("host.player control is not available here")
	}
	id := s.ID()
	allowed := func() bool {
		return slices.Contains(s.Manifest().Player, "control") && m.Plugin(id) == s && s.Running() && m.PlaybackAllowed(id)
	}
	m.control.mu.Lock()
	gen := m.control.generation[id]
	ok := allowed()
	m.control.mu.Unlock()
	if !ok {
		return errControlDenied
	}

	done := make(chan error, 1)
	m.o.Post(func() {
		m.control.mu.Lock()
		defer m.control.mu.Unlock()
		if gen != m.control.generation[id] || !allowed() {
			done <- errControlDenied
			return
		}
		m.o.SetPlaying(on)
		done <- nil
	})
	select {
	case err := <-done:
		return err
	case <-s.Done():
		return errControlDenied
	}
}
