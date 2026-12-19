package plugins

import (
	"log"
	"slices"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/plugin"
)

// What plays goes to every plugin that asks for it by exporting the function,
// whichever source the song is from: to Last.fm, ListenBrainz or Discord. The
// app tells each thing once. A plugin that could not pass it on keeps it and
// tries again itself, so what fails here is only logged.

// Hears reports whether any plugin is told op.
func (m *Manager) Hears(op plugin.Op) bool { return len(m.hearing(op)) > 0 }

// hearing are the running plugins that are told op.
func (m *Manager) hearing(op plugin.Op) []*plugin.Source {
	m.mu.Lock()
	list := m.st.Plugins
	m.mu.Unlock()
	var out []*plugin.Source
	for _, s := range list {
		if s.Can(op) && m.signedIn(s) {
			out = append(out, s)
		}
	}
	return out
}

// signedIn reports whether a plugin with an account has someone's. One
// without accounts has nobody to sign in, and who was signed in last counts
// until the plugin tells otherwise.
func (m *Manager) signedIn(s *plugin.Source) bool {
	return !s.Can(plugin.OpAccount) || m.Account(s.ID()) != nil || m.o.Prefs.AccountID(s.ID()) != ""
}

func (m *Manager) tell(op plugin.Op, call func(*plugin.Source) error) {
	for _, s := range m.hearing(op) {
		go func() {
			if err := call(s); err != nil {
				log.Printf("plugin %s: %s: %v", s.ID(), op, err)
			}
		}()
	}
}

// NowPlaying tells of a song that started.
func (m *Manager) NowPlaying(t *model.Track) {
	m.tell(plugin.OpNowPlaying, func(s *plugin.Source) error { return s.NowPlaying(t) })
}

// Scrobble tells of a song that was listened to, and the source it is from
// too, which may keep a history.
func (m *Manager) Scrobble(t *model.Track, started time.Time, played time.Duration) {
	if s := m.Plugin(t.Source); s != nil && s.Can(plugin.OpPlayed) && m.signedIn(s) {
		go s.Played(t)
	}
	m.tell(plugin.OpScrobble, func(s *plugin.Source) error { return s.Scrobble(t, started, played) })
}

// PlayEnded reports the final listening time without recording another scrobble.
func (m *Manager) PlayEnded(t *model.Track, started time.Time, played time.Duration) {
	m.tell(plugin.OpPlayEnded, func(s *plugin.Source) error { return s.PlayEnded(t, started, played) })
}

// LyricsChanged tells the plugins allowed to read lyrics that those of the
// song playing are known, as host.player.lyrics answers.
func (m *Manager) LyricsChanged(answer map[string]any) {
	for _, s := range m.hearing(plugin.OpLyricsChanged) {
		if !slices.Contains(s.Manifest().Player, "lyrics") {
			continue
		}
		go func() {
			if err := s.LyricsChanged(answer); err != nil {
				log.Printf("plugin %s: %s: %v", s.ID(), plugin.OpLyricsChanged, err)
			}
		}()
	}
}

// PlaybackChanged tells what plays or waits, nil for nothing, and where it is.
func (m *Manager) PlaybackChanged(t *model.Track, playing bool, position time.Duration) {
	m.tell(plugin.OpPlayback, func(s *plugin.Source) error { return s.Playback(t, playing, position) })
}
