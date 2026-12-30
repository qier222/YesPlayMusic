package shell_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
)

func TestLibraryDefaultFollowsAvailableTabs(t *testing.T) {
	w := openPlugins(t)
	w.addSource("source.none", "export const search = () => ({ tracks: [] });")
	w.addSource("source.follow", streamingPlugin("甲", 0))
	w.click("通用")
	selected := func(name string) {
		t.Helper()
		w.until(func() bool {
			for _, a := range w.AccessAll() {
				if a.Role == ui.RoleTab && a.Name == name && a.Selected && !a.Offscreen {
					return true
				}
			}
			return false
		})
	}
	menu := func(want ...string) {
		t.Helper()
		w.click(l10n.SettingsLibraryDefaultPage())
		_, items := w.choices()
		var names []string
		for _, item := range items {
			names = append(names, item.Name)
		}
		if !slices.Equal(names, want) {
			t.Fatalf("default choices %q, want %q", names, want)
		}
	}
	menu("歌曲", "专辑", "歌单", "艺人")
	w.click("艺人")
	w.click("音乐库")
	selected("艺人")
	w.plugins.SetSource("source.none")
	w.step(time.Second)
	selected("专辑")
	w.click("设置")
	w.until(func() bool { return w.HasExactText("专辑") })
	menu("歌曲", "专辑", "歌单")
	w.Key(0, ui.KeyEscape)
	w.step(time.Second)
	w.plugins.SetSource("source.follow")
	w.step(time.Second)
	w.click("音乐库")
	selected("艺人")
	w.plugins.SetSource("local")
	w.step(time.Second)
	selected("艺人")
	w.click("设置")
	w.click("在音乐库中显示文件夹")
	menu("歌曲", "专辑", "歌单", "艺人", "文件夹")
	w.click("文件夹")
	w.click("音乐库")
	selected("文件夹")
	w.plugins.SetSource("source.follow")
	w.step(time.Second)
	w.click("音乐库")
	selected("专辑")
	w.click("设置")
	menu("歌曲", "专辑", "歌单", "艺人")
	w.Key(0, ui.KeyEscape)
	w.step(time.Second)
	w.plugins.SetSource("local")
	w.step(time.Second)
	w.click("音乐库")
	selected("文件夹")
	w.click("设置")
	w.click("在音乐库中显示文件夹")
	w.until(func() bool { return w.HasExactText("专辑") })
	w.click("音乐库")
	selected("专辑")
	w.settings.Flush()
	if got := settings.New(w.prefs).LibraryDefaultTab(); got != "folders" {
		t.Fatalf("fallback overwrote %q", got)
	}
	w.click("设置")
	w.click("在音乐库中显示文件夹")
	w.click("音乐库")
	selected("文件夹")
}
