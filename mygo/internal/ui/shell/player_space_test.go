package shell_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/shortcuts"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

func mutePlayerSpaceExtra(a *shell.App) { a.Playback.SetVolume(0) }

func TestPlayerSpaceExtraButtons(t *testing.T) {
	pause := func(w *window) {
		w.t.Helper()
		w.until(func() bool { return w.engine.load != 0 && !w.engine.paused && w.playback.Playing().Peek() })
		if w.engine.volume != 0 || w.playback.Volume().Peek() != 0 || !w.playback.Muted().Peek() {
			w.t.Fatal("unexpected sound")
		}
		load, song := w.engine.load, w.playback.Current().Peek().Key()
		w.Key(0, ui.KeySpace)
		w.step(time.Second)
		if w.playback.Current().Peek().Key() != song || !w.engine.paused || w.engine.load != load || w.playback.Playing().Peek() {
			w.t.Errorf("Space did not pause the same song: load %d -> %d paused=%v", load, w.engine.load, w.engine.paused)
		}
	}
	t.Run("heart", func(t *testing.T) {
		w := withSource(t, talk+`export function like() {}`, mutePlayerSpaceExtra)
		w.openSong(navigation.Lyrics)
		w.click("收起")
		w.step(time.Second)
		w.click("喜欢")
		w.waitFor("取消喜欢")
		w.settle() // Let the source finish handling the like.
		pause(w)
		w.wants("取消喜欢", true)
	})
	t.Run("queue", func(t *testing.T) {
		w := playing(t, mutePlayerSpaceExtra)
		w.click("播放队列")
		w.step(time.Second)
		w.clickNth("播放", 0)
		if w.engine.loaded != "/music/002.m4a" {
			t.Fatalf("queue played %q", w.engine.loaded)
		}
		pause(w)
	})
	t.Run("similar", func(t *testing.T) {
		w := withSource(t, talk, mutePlayerSpaceExtra)
		w.openSong(navigation.Similar)
		w.waitFor("能放的")
		w.step(time.Second)
		w.clickNth("播放", 0)
		w.until(func() bool {
			return w.playback.Current().Peek().ID == "a" && w.engine.loaded == "https://stream.test/a"
		})
		w.waitFor("能放的")
		w.step(time.Second)
		pause(w)
		w.Key(0, ui.KeySpace)
		w.step(time.Second)
		// Clicking the same recommendation again keeps its button in the tree.
		old := w.engine.load
		w.clickNth("播放", 0)
		w.until(func() bool { return w.engine.load != old })
		pause(w)
	})
}

func TestPlayerSpaceExtraMenu(t *testing.T) {
	for _, custom := range []bool{false, true} {
		w := playing(t, mutePlayerSpaceExtra)
		if custom {
			w.shortcuts.Set(shortcuts.AppScope, shortcuts.Prev, &shortcuts.Binding{Key: "Space"}, true)
			w.Frame()
		}
		w.click("下一首")
		w.click("打开正在播放")
		w.step(time.Second)
		w.click("更多")
		w.waitFor("睡眠定时")
		w.Key(0, ui.KeySpace)
		w.step(time.Second)
		if w.engine.paused || w.engine.loaded != "/music/002.m4a" {
			t.Fatalf("Space escaped menu (rebound=%v): %s paused=%v", custom, w.engine.loaded, w.engine.paused)
		}
		w.Key(0, ui.KeyEnd)
		w.Key(0, ui.KeySpace)
		w.step(time.Second)
		w.wants("30 分钟", true)
		if w.engine.paused || w.engine.loaded != "/music/002.m4a" {
			t.Errorf("menu item changed playback: rebound=%v", custom)
		}
	}
}

func TestPlayerSpaceExtraInput(t *testing.T) {
	w := playing(t, mutePlayerSpaceExtra)
	w.click("下一首")
	w.Key(ui.Cmd, ui.KeyF)
	const field = "搜索歌曲、专辑、歌手和歌单"
	w.until(func() bool { return w.Focused(field) })
	w.Type("blue")
	w.KeyPress(0, ui.KeySpace)
	w.Type(" ")
	w.KeyRelease(0, ui.KeySpace)
	w.Type("sky")
	if input, ok := w.AccessByRole(ui.RoleTextField, field); !ok || input.Value != "blue sky" || w.engine.paused {
		t.Fatalf("search text=%q paused=%v", input.Value, w.engine.paused)
	}
}

func TestPlayerSpaceExtraDialog(t *testing.T) {
	w := playing(t, mutePlayerSpaceExtra)
	w.click("打开正在播放")
	w.step(time.Second)
	w.click("更多")
	w.click("睡眠定时")
	w.click("自定义…")
	w.waitFor("开始")
	w.Key(0, ui.KeySpace)
	if w.engine.paused || !w.HasExactText("开始") {
		t.Fatal("Space escaped the sleep dialog")
	}
}
