package shell_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

func TestTheCachesMoveAndComeBack(t *testing.T) {
	w := open(t)
	root, moves := `C:\Users\me\AppData\Local\YesPlayMusic`, []string{}
	w.app.Caches.Root = func() string { return root }
	w.app.Caches.Custom = func() bool { return root != `C:\Users\me\AppData\Local\YesPlayMusic` }
	w.app.Caches.Move = func(dir string, done func(bool)) {
		moves = append(moves, dir)
		if dir == "" {
			dir = `C:\Users\me\AppData\Local\YesPlayMusic`
		}
		moved := dir != root
		root = dir
		done(moved)
	}
	w.Close()
	w.Tester = ui.NewTester(shell.View(w.app), width, height)
	w.step(0)
	w.click("设置")
	w.until(func() bool { return w.HasText(`C:\Users\me\AppData\Local\YesPlayMusic`) })
	if w.HasExactText("重置") {
		t.Fatal("reset shows for the default folder")
	}
	w.pick = `D:\Cache`
	w.clickScrolled("更改")
	if !w.HasText("已更改缓存文件夹") || !w.HasExactText(`D:\Cache`) {
		t.Fatalf("shows %q", w.Texts())
	}
	w.clickScrolled("重置")
	if len(moves) != 2 || moves[1] != "" || w.HasExactText("重置") {
		t.Fatalf("moves %q; shows %q", moves, w.Texts())
	}
	w.pick = ""
	w.clickScrolled("更改")
	if len(moves) != 2 {
		t.Fatalf("a cancelled pick moved: %q", moves)
	}
}

// clickScrolled clicks what is labeled so, scrolling the page down to it
// first as a user would: Settings grows past the window.
func (w *window) clickScrolled(label string) {
	w.t.Helper()
	for range 20 {
		if w.Click(label) == nil {
			w.step(300 * time.Millisecond)
			return
		}
		w.Scroll(ui.Point{X: width / 2, Y: height / 2}, 0, 120)
		w.step(300 * time.Millisecond)
	}
	w.t.Fatalf("no %q to click; the window shows %q", label, w.Texts())
}
