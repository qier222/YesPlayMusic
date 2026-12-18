package shell_test

import (
	"strings"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

type fakeMenuBar struct {
	settings shell.MenuBarItem
	menus    []shell.MenuBarMenu
	sets     int
}

func (f *fakeMenuBar) Set(settings shell.MenuBarItem, menus []shell.MenuBarMenu) {
	f.settings, f.menus = settings, menus
	f.sets++
}

func (f *fakeMenuBar) item(label string) shell.MenuBarItem {
	for _, m := range f.menus {
		for _, it := range m.Items {
			if it.Label == label {
				return it
			}
		}
	}
	return shell.MenuBarItem{}
}

// The menu bar has the Flutter version's Playback and View menus, follows
// the language, and does what its items say.
func TestTheMenuBarHasPlaybackAndView(t *testing.T) {
	w := open(t)
	mb := w.menuBar
	if len(mb.menus) != 2 || mb.menus[0].Label != l10n.ShortcutGroupPlayback() || mb.menus[1].Label != l10n.MenuBarView() {
		t.Fatalf("menus: %+v", mb.menus)
	}
	if mb.settings.Label != l10n.MenuBarSettings() || mb.settings.Keys == "" {
		t.Errorf("settings item: %+v", mb.settings)
	}
	if it := mb.item(l10n.ShortcutSeekForward()); !strings.Contains(it.Keys, "→") {
		t.Errorf("seek forward keys %q", it.Keys)
	}
	if it := mb.item(l10n.NavLibrary()); it.Run == nil || it.Keys == "" {
		t.Errorf("library tab: %+v", it)
	}

	mb.settings.Run()
	w.step(time.Second)
	if p := w.app.Navigation.Route().Peek().Page; p != navigation.Settings {
		t.Errorf("settings item went to page %v", p)
	}
	mb.item(l10n.NpTitle()).Run()
	w.step(time.Second)
	if !w.app.Navigation.NowPlaying().Peek() {
		t.Error("Now Playing did not open")
	}

	sets := mb.sets
	w.settings.SetLang("en")
	w.step(0)
	if mb.sets == sets || mb.menus[0].Label != "Playback" {
		t.Errorf("after English: %d sets, first menu %q", mb.sets, mb.menus[0].Label)
	}
}
