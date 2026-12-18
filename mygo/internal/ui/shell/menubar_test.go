package shell_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

type fakeMenuBar struct {
	settings shell.MenuBarItem
	close    shell.MenuBarItem
	menus    []shell.MenuBarMenu
	sets     int
}

func (f *fakeMenuBar) Set(settings, closeWindow shell.MenuBarItem, menus []shell.MenuBarMenu) {
	f.settings, f.close, f.menus = settings, closeWindow, menus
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
	// The platform's own name of the key: "→" on macOS, "Right" elsewhere.
	if it := mb.item(l10n.ShortcutSeekForward()); !strings.HasSuffix(it.Keys, ui.ShortcutText(0, ui.KeyRight)) {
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

// Window > Close and Cmd+W close the window as its close button does, the
// keys while a field takes text too, as in Flutter (889c2cfc).
func TestCmdWClosesTheWindow(t *testing.T) {
	closed := 0
	w := openWith(t, nil, func(a *shell.App) { a.CloseWindow = func() { closed++ } })
	mb := w.menuBar
	if mb.close.Label != l10n.ActionClose() || !strings.Contains(mb.close.Keys, "W") {
		t.Fatalf("close item: %+v", mb.close)
	}
	mb.close.Run()
	if closed != 1 {
		t.Fatalf("the menu item closed %d times", closed)
	}
	w.Key(ui.Cmd, ui.KeyW)
	w.step(0)
	if closed != 2 {
		t.Fatalf("Cmd+W closed %d times", closed)
	}
	w.Key(ui.Cmd, ui.KeyF)
	w.until(func() bool { return w.Focused("搜索歌曲、专辑、歌手和歌单") })
	w.Key(ui.Cmd, ui.KeyW)
	w.step(0)
	if closed != 3 {
		t.Errorf("Cmd+W while typing closed %d times", closed)
	}
}
