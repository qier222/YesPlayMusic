package shell_test

import (
	"slices"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
)

// dockFunc keeps what the Dock was told.
type dockFunc struct{ w *window }

func (d dockFunc) ShowArt(art []byte) { d.w.dock = append(d.w.dock, string(art)) }
func (d dockFunc) Restore()           { d.w.dock = append(d.w.dock, "app icon") }

func TestTheDockShowsTheCoverWhilePlaying(t *testing.T) {
	w := playing(t)
	if !slices.Equal(w.dock, []string{"art of 0"}) {
		t.Fatalf("dock %q", w.dock)
	}
	w.Click("暂停")
	w.step(time.Second)
	w.playback.Next()
	w.step(time.Second)
	if want := []string{"art of 0", "app icon", "art of 1"}; !slices.Equal(w.dock, want) {
		t.Fatalf("dock %q, want %q", w.dock, want)
	}
}

func TestTheDockArtTurnsOff(t *testing.T) {
	w := playing(t)
	w.settings.Set(settings.DockArt, false)
	w.step(time.Second)
	w.playback.Next()
	w.step(time.Second)
	if want := []string{"art of 0", "app icon"}; !slices.Equal(w.dock, want) {
		t.Fatalf("dock %q, want %q", w.dock, want)
	}
}

func TestASongWithoutItsCoverShowsTheAppIcon(t *testing.T) {
	w := playing(t)
	w.noArt = true
	w.playback.Next()
	w.step(time.Second)
	if want := []string{"art of 0", "app icon"}; !slices.Equal(w.dock, want) {
		t.Fatalf("dock %q, want %q", w.dock, want)
	}
}
