package shell_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/shortcuts"
)

// A key the user binds runs its action at once, and none runs while a
// shortcut is being changed.
func TestTheShortcutsChosenRunInTheWindow(t *testing.T) {
	w := open(t)
	w.shortcuts.Set(shortcuts.AppScope, shortcuts.Mute, &shortcuts.Binding{Key: "M"}, false)
	w.step(0)
	muted := w.playback.Muted().Peek()
	w.Key(0, ui.KeyM)
	w.step(0)
	if w.playback.Muted().Peek() == muted {
		t.Fatal("M did not mute")
	}
	w.shortcuts.SetEditing(true)
	w.Key(0, ui.KeyM)
	w.step(0)
	if w.playback.Muted().Peek() == muted {
		t.Error("M ran while a shortcut was being changed")
	}
	w.shortcuts.SetEditing(false)

	w.Key(ui.Cmd, ui.KeyComma)
	w.step(0)
	if !w.HasText("通用") {
		t.Error("the settings did not open")
	}
	w.Key(ui.Cmd, ui.KeyF)
	w.until(func() bool { return w.Focused("搜索歌曲、专辑、歌手和歌单") })
	// Asked again while the search shows, the field takes the keys again.
	w.Click("搜索")
	w.Key(ui.Cmd, ui.KeyF)
	w.until(func() bool { return w.Focused("搜索歌曲、专辑、歌手和歌单") })
}
