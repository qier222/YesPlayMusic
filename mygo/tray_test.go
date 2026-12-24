package main

import (
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
)

// Closing the window takes the Dock icon only on macOS, and only while the
// island can bring the window back.
func TestTheDockIconGoesWithTheWindowOnlyWhereTheIslandIs(t *testing.T) {
	s := settings.New(platform.NewPrefsFile(t.TempDir()))
	defer s.Flush()
	if !dockHiddenOnClose("darwin", s) {
		t.Error("closing kept the Dock icon while the island was on")
	}
	if dockHiddenOnClose("windows", s) || dockHiddenOnClose("linux", s) {
		t.Error("another system hid the Dock icon")
	}
	s.Set(settings.DynamicIsland, false)
	if dockHiddenOnClose("darwin", s) {
		t.Error("closing hid the Dock icon without the island to bring the window back")
	}
}
