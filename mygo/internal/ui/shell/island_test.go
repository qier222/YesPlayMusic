package shell_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// islandLog keeps what the island was told.
type islandLog struct{ did []string }

func (l *islandLog) SetEnabled(on, primary bool) {
	if primary {
		l.did = append(l.did, "primary")
	}
	l.did = append(l.did, fmt.Sprintf("on %v", on))
}
func (l *islandLog) Update(s shell.IslandSong) {
	l.did = append(l.did, fmt.Sprintf("%s %v", s.Title, s.Playing))
}
func (l *islandLog) SetArt(art []byte) { l.did = append(l.did, fmt.Sprintf("art %q", art)) }

func (l *islandLog) take() []string {
	did := l.did
	l.did = nil
	return did
}

func TestTheIslandFollowsTheSong(t *testing.T) {
	island := &islandLog{}
	w := playing(t, func(a *shell.App) { a.Island = island })
	title := func() string { return w.playback.Current().Peek().Title }
	first := title()
	did := island.take()
	if !slices.Contains(did, "on true") || !slices.Contains(did, `art "art of 0"`) || did[len(did)-1] != first+" true" {
		t.Fatalf("at first it was told %q", did)
	}
	w.step(3 * time.Second)
	if did := island.take(); len(did) != 0 {
		t.Errorf("told %q with nothing new", did)
	}
	w.playback.Toggle()
	w.step(time.Second)
	if did := island.take(); !slices.Equal(did, []string{first + " false"}) {
		t.Errorf("paused, it was told %q", did)
	}
	w.playback.Next()
	w.step(time.Second)
	if did := island.take(); !slices.Contains(did, `art "art of 1"`) || did[len(did)-1] != title()+" true" || title() == first {
		t.Errorf("at the next song it was told %q", did)
	}
	w.settings.Set(settings.DynamicIsland, false)
	w.step(time.Second)
	if did := island.take(); len(did) == 0 || did[0] != "on false" {
		t.Errorf("turned off, it was told %q", did)
	}
}

func TestTheIslandStaysAloneWhileOff(t *testing.T) {
	island := &islandLog{}
	w := playing(t, func(a *shell.App) {
		a.Island = island
		a.Settings.Set(settings.DynamicIsland, false)
	})
	w.step(time.Second)
	if did := island.take(); len(did) != 0 {
		t.Fatalf("told %q", did)
	}
	w.settings.Set(settings.DynamicIsland, true)
	w.step(time.Second)
	if did := island.take(); len(did) == 0 || did[0] != "on true" || !slices.Contains(did, `art "art of 0"`) {
		t.Errorf("turned on, it was told %q", did)
	}
}

func TestIslandDisplayChangesWhilePlaying(t *testing.T) {
	island := &islandLog{}
	w := playing(t, func(a *shell.App) { a.Island = island })
	island.take()
	w.settings.SetIslandPrimaryDisplay(true)
	w.step(time.Second)
	if got := island.take(); !slices.Contains(got, "primary") || slices.Contains(got, "on false") {
		t.Fatalf("change screen: %q", got)
	}
}
