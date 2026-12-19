package shell_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
)

// A conflict of shortcuts is told in a red box.
func TestAConflictIsRed(t *testing.T) {
	w := openShortcuts(t)
	w.click("上一首 · 全局")
	w.waitFor("修饰键")
	w.click("→")
	w.waitFor("已用于「下一首」")
	w.step(300 * time.Millisecond)
	text := w.middle("已用于「下一首」")
	box, _ := w.shown("已用于「下一首」")
	if r, g, b := w.pixel(ui.Point{X: box.X - 5, Y: text.Y}); r <= g || r <= b {
		t.Errorf("the box is %d, %d, %d", r, g, b)
	}
}

// What empties the search field leaves the focus in it.
func TestAClearedSearchTakesWhatIsTyped(t *testing.T) {
	w := open(t)
	w.Key(ui.Cmd, ui.KeyF)
	field := "搜索歌曲、专辑、歌手和歌单"
	w.until(func() bool { return w.Focused(field) })
	w.Type("song 42")
	w.Key(0, ui.KeyEnter)
	w.until(func() bool { return w.HasExactText("Song 42") })
	w.click(l10n.ActionClear())
	w.step(300 * time.Millisecond)
	if !w.Focused(field) {
		t.Error("the field lost the focus")
	}
}

// The tip of the song that plays is over the middle of all of its card.
func TestTheTipOfTheSongIsOverItsCard(t *testing.T) {
	w := pluginSong(t)
	w.step(time.Second)
	tip := l10n.OpenNowPlaying()
	card := w.middle(tip)
	open := w.role(ui.RoleButton, tip)
	var heart ui.Rect
	for _, a := range w.AccessAll() {
		if (a.Name == "喜欢" || a.Name == "取消喜欢") && a.Bounds.Y > height-100 {
			heart = a.Bounds
		}
	}
	want := (open.X + heart.X + heart.W) / 2
	w.MoveTo(card)
	w.step(2 * time.Second)
	for _, a := range w.AccessAll() {
		if a.Name == tip && a.Role != ui.RoleButton {
			if got := a.Bounds.X + a.Bounds.W/2; got < want-8 || got > want+8 {
				t.Errorf("the tip is over %v, the card over %v", got, want)
			}
			return
		}
	}
	t.Error("no tip")
}

// The title of the settings begins where Flutter has it in Russian too, whose
// letters are from a fallback font.
func TestTheTitleOfTheSettingsInRussian(t *testing.T) {
	w := open(t)
	l10n.Set("ru")
	w.app.Navigation.Go(navigation.Route{Page: navigation.Settings})
	w.step(time.Second)
	for _, a := range w.AccessAll() {
		if a.Name == l10n.NavSettings() && a.Role == ui.RoleText {
			if a.Bounds.Y != 64 {
				t.Errorf("the title is at %v", a.Bounds)
			}
			return
		}
	}
	t.Error("no title")
}

// What a menu is about takes whole lines of Chinese: 20 and 17 high.
func TestTheHeaderOfAMenuInChinese(t *testing.T) {
	w := withSource(t, `
export function search() { return { tracks: [] }; }
export function album() { return { album: { id: "x", name: "专辑" }, tracks: [{ id: "a", name: "晚风", artists: [{ id: "r", name: "北方以北" }], duration: 1000 }] }; }`)
	w.app.Navigation.Go(navigation.Route{Page: navigation.Album, ID: "x", Source: "test.source"})
	w.waitFor("晚风")
	w.step(time.Second)
	w.rightClick("晚风")
	w.step(time.Second)
	var menu ui.Rect
	for _, a := range w.AccessAll() {
		if a.Role == ui.RoleMenu {
			menu = a.Bounds
		}
	}
	first := w.role(ui.RoleMenuItem, l10n.ActionPlay())
	if got := first.Y - menu.Y; got != 7+16+20+3+17+12+9 {
		t.Errorf("the first item is %v below the top of the menu", got)
	}
}
