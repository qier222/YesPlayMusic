package shell_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/shortcuts"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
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

func quietPlayer(t *testing.T) *window {
	t.Helper()
	w := playing(t, func(a *shell.App) { a.Playback.SetVolume(0) })
	if w.engine.volume != 0 || w.playback.Volume().Peek() != 0 {
		t.Fatal("unmuted")
	}
	return w
}

func TestSpaceAfterClick(t *testing.T) {
	for _, now := range []bool{false, true} {
		for _, label := range []string{"下一首", "上一首", "随机播放"} {
			t.Run(fmt.Sprintf("%v/%s", now, label), func(t *testing.T) {
				w := quietPlayer(t)
				if now {
					w.ClickAt(w.middle("打开正在播放"))
					w.step(time.Second)
				}
				if label == "上一首" {
					w.ClickAt(w.middle("下一首"))
					w.step(time.Second)
				}
				w.clickLast(label)
				w.step(time.Second)
				song, shuffle := w.engine.loaded, w.playback.Shuffle().Peek()
				t.Logf("focused=%v before=%s paused=%v shuffle=%v volumes=%v/%v", w.Focused(label), song, w.engine.paused, shuffle, w.engine.volume, w.playback.Volume().Peek())
				w.KeyPress(0, ui.KeySpace)
				w.KeyRepeat(0, ui.KeySpace)
				w.KeyRelease(0, ui.KeySpace)
				w.step(time.Second)
				if label == "下一首" && !w.Focused(label) {
					t.Fatal("Space left the player without focus")
				}
				if w.engine.loaded != song || w.playback.Shuffle().Peek() != shuffle || !w.engine.paused {
					t.Errorf("space after %s: %s paused=%v shuffle=%v", label, w.engine.loaded, w.engine.paused, w.playback.Shuffle().Peek())
				}
				w.Key(0, ui.KeySpace)
				if w.engine.loaded != song || w.engine.paused || w.playback.Shuffle().Peek() != shuffle {
					t.Fatal("Space did not resume the same song")
				}
			})
		}
	}
}

func TestPlayerKeyboardFocus(t *testing.T) {
	w := quietPlayer(t)
	w.ClickAt(w.middle("下一首"))
	w.Key(ui.Shift, ui.KeyTab)
	w.Key(0, ui.KeyTab)
	if !w.Focused("下一首") {
		t.Fatal("Tab did not focus Next")
	}
	for i, k := range []ui.Key{ui.KeySpace, ui.KeyEnter} {
		w.Key(0, k)
		w.step(time.Second)
		if w.engine.loaded != fmt.Sprintf("/music/%03d.m4a", 3+i) || w.engine.paused {
			t.Fatalf("key %v: %s paused=%v", k, w.engine.loaded, w.engine.paused)
		}
	}
}

func TestSpaceAfterButtonFollowsBindings(t *testing.T) {
	w := quietPlayer(t)
	w.ClickAt(w.middle("下一首"))
	w.shortcuts.Set(shortcuts.AppScope, shortcuts.PlayPause, nil, false)
	w.Key(0, ui.KeySpace)
	if w.engine.paused || w.engine.loaded != "/music/002.m4a" {
		t.Fatalf("disabled Space changed playback: %s paused=%v", w.engine.loaded, w.engine.paused)
	}
	w.ClickAt(w.middle("下一首"))
	w.shortcuts.Set(shortcuts.AppScope, shortcuts.PlayPause, &shortcuts.Binding{Key: "P"}, false)
	w.shortcuts.Set(shortcuts.AppScope, shortcuts.Prev, &shortcuts.Binding{Key: "Space"}, false)
	w.Key(0, ui.KeySpace)
	if w.engine.paused || w.engine.loaded != "/music/002.m4a" {
		t.Fatalf("rebound Space: %s paused=%v", w.engine.loaded, w.engine.paused)
	}
	w.Key(0, ui.KeyP)
	if !w.engine.paused {
		t.Fatal("P did not pause")
	}
}

func TestPlayerSpaceWhileEditing(t *testing.T) {
	w := quietPlayer(t)
	w.ClickAt(w.middle("下一首"))
	w.shortcuts.SetEditing(true)
	w.Key(0, ui.KeySpace)
	w.shortcuts.SetEditing(false)
	w.Key(ui.Shift, ui.KeySpace)
	if w.engine.paused || w.engine.loaded != "/music/002.m4a" {
		t.Fatalf("editing or Shift+Space ran an action: %s paused=%v", w.engine.loaded, w.engine.paused)
	}
	w.Key(0, ui.KeySpace)
	if !w.engine.paused {
		t.Fatal("Space did not resume after editing")
	}
}

// The arrow keys seek the song by five seconds; holding one keeps seeking,
// and a field taking text or a widget taking the arrows keeps them.
func TestArrowKeysSeek(t *testing.T) {
	w := playing(t)
	w.Key(0, ui.KeyRight)
	if len(w.engine.seeks) != 1 || w.engine.seeks[0] != 5*time.Second {
		t.Fatalf("Right sought %v, want 5s", w.engine.seeks)
	}
	if got := w.playback.Position().Peek(); got != 5*time.Second {
		t.Fatalf("Right moved to %v, want 5s", got)
	}
	w.Key(0, ui.KeyLeft)
	w.Key(0, ui.KeyLeft)
	if len(w.engine.seeks) != 3 || w.engine.seeks[1] != 0 || w.engine.seeks[2] != 0 {
		t.Fatalf("Left sought %v, want 0 twice", w.engine.seeks)
	}
	// A held key seeks on as it repeats.
	w.engine.seeks = nil
	w.KeyPress(0, ui.KeyRight)
	w.KeyRepeat(0, ui.KeyRight)
	w.KeyRepeat(0, ui.KeyRight)
	w.KeyRelease(0, ui.KeyRight)
	want := []time.Duration{5 * time.Second, 10 * time.Second, 15 * time.Second}
	if len(w.engine.seeks) != len(want) {
		t.Fatalf("held Right sought %v, want %v", w.engine.seeks, want)
	}
	for i, at := range want {
		if w.engine.seeks[i] != at {
			t.Fatalf("held Right sought %v, want %v", w.engine.seeks, want)
		}
	}
	// Arrows while a field takes text seek nothing.
	w.Key(ui.Cmd, ui.KeyF)
	w.until(func() bool { return w.Focused("搜索歌曲、专辑、歌手和歌单") })
	w.engine.seeks = nil
	at := w.playback.Position().Peek()
	w.Key(0, ui.KeyRight)
	w.Key(0, ui.KeyLeft)
	if len(w.engine.seeks) != 0 || w.playback.Position().Peek() != at {
		t.Fatalf("arrows in a field sought %v, position %v -> %v", w.engine.seeks, at, w.playback.Position().Peek())
	}
}
