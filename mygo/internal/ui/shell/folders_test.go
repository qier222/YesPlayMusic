package shell_test

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

func TestTheLocalFoldersAreManaged(t *testing.T) {
	w := openPlugins(t)
	// The local card's settings are the "设置" button on its status line.
	line, _ := w.Find("未添加文件夹")
	var last ui.AccessInfo
	for _, a := range w.AccessAll() {
		if a.Role == ui.RoleButton && a.Name == "设置" && a.Bounds.Y < line.Y+line.H && a.Bounds.Y+a.Bounds.H > line.Y {
			last = a
		}
	}
	b := last.Bounds
	w.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	w.step(300 * time.Millisecond)
	if !w.HasText("还没有添加音乐文件夹") {
		t.Fatalf("shows %q", w.Texts())
	}
	dir := t.TempDir()
	w.pick = dir
	w.click("添加文件夹")
	w.until(func() bool { return !w.app.Library.Scanning().Peek() })
	if !w.HasExactText(dir) || !slices.Equal(w.app.Library.Folders().Peek(), []string{dir}) {
		t.Fatalf("shows %q", w.Texts())
	}
	w.pick = filepath.Join(dir, "inner")
	w.click("添加文件夹")
	if !w.HasText("这个文件夹已经在扫描范围里了") {
		t.Fatalf("no toast: %q", w.Texts())
	}
	w.click(dir)
	if !slices.Equal(w.opened, []string{dir}) {
		t.Fatalf("opened %q", w.opened)
	}
	w.click("不再扫描这个文件夹")
	w.until(func() bool { return !w.app.Library.Scanning().Peek() })
	if w.HasExactText(dir) || len(w.app.Library.Folders().Peek()) != 0 {
		t.Fatalf("shows %q", w.Texts())
	}
}

func TestTheLibraryFoldersTabIsOptionalAndPlaysIndexedTracks(t *testing.T) {
	w := open(t)
	w.wants("文件夹", false)
	w.click("设置")
	w.click("在音乐库中显示文件夹")
	w.settings.Flush()
	if !settings.New(w.prefs).On(settings.ShowLibraryFolders) {
		t.Fatal("toggle did not persist")
	}
	w.app.Library.Open([]string{"/music"}, false)
	w.until(func() bool { return !w.app.Library.Scanning().Peek() })
	w.click("音乐库")
	w.click("文件夹")
	w.click("music")
	w.wants("Song 1", true)
	w.click("播放")
	if w.playback.Current().Peek().ID != "/music/001.m4a" || w.playback.Origin().Peek().Kind != model.FromFolder {
		t.Fatal("not playing the folder")
	}
	w.click("随机播放")
	if !w.playback.Shuffle().Peek() || w.playback.Origin().Peek().Kind != model.FromFolder {
		t.Fatal("not shuffling the folder")
	}
	w.app.Library.Open([]string{"/elsewhere"}, false)
	w.until(func() bool { return w.HasText("没有包含音乐的文件夹") })

	w.click("设置")
	w.click("在音乐库中显示文件夹")
	w.click("音乐库")
	w.wants("文件夹", false)
}
