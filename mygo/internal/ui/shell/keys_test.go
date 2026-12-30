package shell_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/shortcuts"
)

func TestSpaceAfterClickingNext(t *testing.T) {
	for _, now := range []bool{false, true} {
		name := "player bar"
		if now {
			name = "Now Playing"
		}
		t.Run(name, func(t *testing.T) {
			w := playing(t)
			if now {
				w.ClickAt(w.middle("打开正在播放"))
				w.step(time.Second)
			}
			w.ClickAt(w.middle("下一首"))
			w.step(time.Second)
			if w.playingTitle() != "Song 2" || !w.playback.Playing().Peek() {
				t.Fatal("Next did not start Song 2")
			}
			w.Key(0, ui.KeySpace)
			w.step(time.Second)
			if w.playingTitle() != "Song 2" || w.playback.Playing().Peek() {
				t.Fatalf("Space should pause Song 2, got %q, playing %v", w.playingTitle(), w.playback.Playing().Peek())
			}
			w.SetFocused(false)
			w.SetFocused(true)
			w.KeyPress(0, ui.KeySpace)
			w.KeyRepeat(0, ui.KeySpace)
			w.KeyRelease(0, ui.KeySpace)
			if w.playingTitle() != "Song 2" || !w.playback.Playing().Peek() {
				t.Error("holding Space should resume Song 2 just once")
			}
		})
	}
}

func TestSpaceInTheSearchFieldDoesNotPause(t *testing.T) {
	w := playing(t)
	w.Key(ui.Cmd, ui.KeyF)
	field := "搜索歌曲、专辑、歌手和歌单"
	w.until(func() bool { return w.Focused(field) })
	w.ClickAt(w.middle(field))
	w.Key(0, ui.KeySpace)
	if !w.Focused(field) || !w.playback.Playing().Peek() {
		t.Fatal("Space should stay in the search field")
	}
}

func TestSpaceFollowsTheBindingAfterAClick(t *testing.T) {
	w := playing(t)
	w.ClickAt(w.middle("列表循环"))
	w.shortcuts.Set(shortcuts.AppScope, shortcuts.Mute, &shortcuts.Binding{Key: "Space"}, true)
	w.step(0)
	w.Key(0, ui.KeySpace)
	if !w.playback.Muted().Peek() || !w.Focused("单曲循环") || !w.playback.Playing().Peek() {
		t.Fatal("Space should only mute")
	}
	w.shortcuts.Set(shortcuts.AppScope, shortcuts.Mute, nil, false)
	w.step(0)
	w.Key(0, ui.KeySpace)
	if !w.Focused("不循环") || !w.playback.Muted().Peek() {
		t.Fatal("unbound Space did not activate the focused button")
	}
}

func TestSpaceActivatesTheButtonChosenWithTab(t *testing.T) {
	w := playing(t)
	w.ClickAt(w.middle("列表循环"))
	w.Key(ui.Shift, ui.KeyTab)
	if !w.Focused("下一首") {
		t.Fatal("Shift+Tab did not focus Next")
	}
	w.Key(0, ui.KeySpace)
	w.step(time.Second)
	if w.playingTitle() != "Song 2" {
		t.Fatal("Space did not activate Next after Tab")
	}
}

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
