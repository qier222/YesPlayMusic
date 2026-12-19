package main

import (
	"log"
	"os"
	"runtime"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// newIsland is the player around the notch, or nil where there is none. A muted
// instance is a test, which must not show on the screen of who uses the
// computer. The e2e build only tells.
var newIsland = func(o platform.IslandOptions) shell.Island {
	if runtime.GOOS != "darwin" || os.Getenv("YPM_MUTE") != "" {
		return nil
	}
	return &systemIsland{open: func() (nativeIsland, error) { return platform.OpenIsland(o) }}
}

type nativeIsland interface {
	SetPrimaryDisplay(bool)
	SetEnabled(bool)
	Update(platform.IslandSong)
	SetArt([]byte)
	Close()
}

// systemIsland loads the island as it is first turned on. Without its library
// the app does without it.
type systemIsland struct {
	open   func() (nativeIsland, error)
	tried  bool
	native nativeIsland
}

func (s *systemIsland) SetEnabled(on, primaryDisplay bool) {
	if on && !s.tried {
		s.tried = true
		native, err := s.open()
		if err != nil {
			log.Printf("island: %v", err)
			return
		}
		s.native = native
	}
	if s.native != nil {
		s.native.SetPrimaryDisplay(primaryDisplay)
		s.native.SetEnabled(on)
	}
}

func (s *systemIsland) Update(i shell.IslandSong) {
	if s.native != nil {
		s.native.Update(platform.IslandSong(i))
	}
}

func (s *systemIsland) SetArt(art []byte) {
	if s.native != nil {
		s.native.SetArt(art)
	}
}

// Close takes it off the screen, as the app quits.
func (s *systemIsland) Close() error {
	if s.native != nil {
		s.native.Close()
		s.native = nil
	}
	return nil
}

// islandDoes does what the island's buttons ask.
func islandDoes(app shell.App, show func(), cmd platform.IslandCommand, to time.Duration) {
	switch cmd {
	case platform.IslandToggle:
		app.Playback.Toggle()
	case platform.IslandNext:
		shell.RunMedia(app, shell.MediaNext, 0)
	case platform.IslandPrevious:
		shell.RunMedia(app, shell.MediaPrevious, 0)
	case platform.IslandSeek:
		shell.RunMedia(app, shell.MediaSeek, to)
	case platform.IslandOpen:
		app.Navigation.OpenNowPlaying(app.Navigation.Tab().Peek())
		show()
	}
}

// islandChoice has the island off in a development build until it is turned on:
// one that runs beside the user's own app would cover its island.
func islandChoice(prefs *settings.Settings, chosen *bool) {
	if release == "" && chosen == nil {
		prefs.Set(settings.DynamicIsland, false)
	}
}
