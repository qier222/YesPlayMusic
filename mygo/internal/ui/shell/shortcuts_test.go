package shell_test

import (
	"runtime"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/shortcuts"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

func openShortcuts(t *testing.T) *window {
	w := open(t)
	w.click("设置")
	w.click("快捷键")
	w.until(func() bool { return w.HasText("启用全局快捷键") })
	return w
}

// The table shows every action, and the global column can't be changed
// while the global shortcuts are off.
func TestTheShortcutsTabShowsTheTable(t *testing.T) {
	w := openShortcuts(t)
	for _, want := range []string{"恢复默认", "操作", "应用内", "全局", "播放 / 暂停", "喜欢 / 取消喜欢", "打开搜索", "媒体键", "键盘媒体键与耳机按键"} {
		if !w.HasText(want) {
			t.Errorf("no %q", want)
		}
	}
	w.click("启用全局快捷键")
	w.step(0)
	if w.shortcuts.Peek().GlobalEnabled {
		t.Fatal("still on")
	}
	w.Click("播放 / 暂停 · 全局")
	w.step(300e6)
	if w.HasText("修饰键") {
		t.Error("the editor opened for a global shortcut that is off")
	}
}

// The editor takes modifiers, keys from the grids and the keyboard, and
// keeps a global shortcut from having no modifier.
func TestTheEditorBuildsABinding(t *testing.T) {
	w := openShortcuts(t)
	w.click("静音 · 全局")
	w.until(func() bool { return w.HasText("修饰键") })
	if !w.shortcuts.Editing() {
		t.Error("not editing")
	}
	names := []string{"Ctrl", "Alt", "Shift", "Win"}
	if runtime.GOOS == "darwin" {
		names = []string{"Control", "Option", "Shift", "Command"}
	}
	for _, n := range names {
		if !w.HasText(n) {
			t.Errorf("no %q", n)
		}
	}
	w.click("M")
	w.click("确定")
	w.step(300e6)
	if !w.HasText("修饰键") {
		t.Fatal("confirmed a global shortcut without a modifier")
	}
	w.click(names[2])
	w.click(names[3])
	w.click("更多按键")
	w.until(func() bool { return w.HasText("F8") })
	w.click("F8")
	w.click("更多按键")
	w.until(func() bool { return w.HasText("Q") })
	w.Key(0, ui.KeyF9)
	w.until(func() bool { return w.HasText("F9") })
	w.click("确定")
	w.until(func() bool { return !w.HasText("修饰键") })
	if w.shortcuts.Editing() {
		t.Error("still editing")
	}
	w.click("静音 · 全局")
	w.until(func() bool { return w.HasText("修饰键") })
	w.Key(0, ui.KeyEscape)
	w.until(func() bool { return !w.HasText("修饰键") })
	if w.shortcuts.Editing() {
		t.Error("still editing after Escape")
	}
	if b := w.shortcuts.Peek().Global[shortcuts.Mute]; b == nil || *b != (shortcuts.Binding{Key: "F9", Shift: true, Meta: true}) {
		t.Errorf("mute %v", b)
	}
}

// A binding another action has is told, and taking it unbinds the other.
func TestAConflictIsToldAndReplaced(t *testing.T) {
	w := openShortcuts(t)
	next := *w.shortcuts.Peek().Global[shortcuts.Next]
	w.click("上一首 · 全局")
	w.until(func() bool { return w.HasText("修饰键") })
	w.click("→")
	w.until(func() bool { return w.HasText("已用于「下一首」") })
	w.click("替换")
	w.until(func() bool { return !w.HasText("修饰键") })
	c := w.shortcuts.Peek()
	if c.Global[shortcuts.Prev] == nil || *c.Global[shortcuts.Prev] != next || c.Global[shortcuts.Next] != nil {
		t.Fatalf("prev %v next %v", c.Global[shortcuts.Prev], c.Global[shortcuts.Next])
	}
	w.click("上一首 · 全局")
	w.until(func() bool { return w.HasText("修饰键") })
	w.click("清除")
	w.until(func() bool { return !w.HasText("修饰键") })
	if w.shortcuts.Peek().Global[shortcuts.Prev] != nil {
		t.Error("not cleared")
	}
	w.click("恢复默认")
	w.step(0)
	if !w.shortcuts.Peek().Equal(shortcuts.Defaults(runtime.GOOS == "darwin")) {
		t.Error("not reset")
	}
}

// An unset slot fills its column with its dashed box, as in Flutter, while a
// binding keeps to its keycaps.
func TestAnUnsetSlotFillsItsColumn(t *testing.T) {
	w := openShortcuts(t)
	width := func(label string) float32 {
		for _, a := range w.AccessAll() {
			if a.Name == label {
				return a.Bounds.W
			}
		}
		t.Fatalf("no %q", label)
		return 0
	}
	if got := width("打开搜索 · 全局"); got != 196 {
		t.Errorf("the unset slot is %v wide", got)
	}
	if got := width("打开搜索 · 应用内"); got >= 196 {
		t.Errorf("the bound slot is %v wide", got)
	}
}

type shortcutRegistrar map[string]func()

func (r shortcutRegistrar) Register(key string, f func()) error { r[key] = f; return nil }
func (r shortcutRegistrar) UnregisterAll()                      { clear(r) }

func TestShowMainWindowFromTheGlobalShortcutEditor(t *testing.T) {
	w := openShortcuts(t)
	action := shortcuts.ShowMainWindow
	if w.shortcuts.Peek().Global[action] != nil {
		t.Fatal("bound without opting in")
	}
	for _, a := range w.AccessAll() {
		if a.Name == "显示主窗口 · 应用内" {
			t.Fatal("offered a redundant in-app binding")
		}
	}
	reg := shortcutRegistrar{}
	count := 0
	w.app.ShowMainWindow = func() { count++ }
	w.shortcuts.Attach(reg, func(a shortcuts.Action) { shell.RunShortcut(w.app, a) })
	defer w.shortcuts.Detach()
	w.click("显示主窗口 · 全局")
	w.until(func() bool { return w.HasText("修饰键") })
	w.click("Shift")
	w.Key(ui.Shift, ui.KeyF8)
	w.click("确定")
	w.until(func() bool { return !w.HasText("修饰键") })
	trigger := reg["Shift+F8"]
	if trigger == nil {
		t.Fatalf("shortcut not registered: %v", reg)
	}
	nav := w.app.Navigation
	route, search := nav.Route().Peek(), nav.SearchFocused().Peek()
	trigger()
	trigger()
	if count != 2 || nav.Route().Peek() != route || nav.SearchFocused().Peek() != search {
		t.Fatalf("show calls %d, route %v, search requests %d", count, nav.Route().Peek(), nav.SearchFocused().Peek())
	}
	w.click("启用全局快捷键")
	w.step(0)
	if reg["Shift+F8"] != nil {
		t.Fatal("still registered after disabling global shortcuts")
	}
}
