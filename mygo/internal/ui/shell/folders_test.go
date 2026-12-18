package shell_test

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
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
