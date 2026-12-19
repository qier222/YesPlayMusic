package shell_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// demoPlugin writes a plugin that searches, in a folder of its own.
func demoPlugin(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "demo")
	_ = os.MkdirAll(dir, 0o755)
	manifest := `{"id":"test.demo","name":"Demo Source","version":"1.2.0","main":"index.js","author":"Tester",
		"description":"A plugin for tests","permissions":{"network":["example.com"]}}`
	if err := os.WriteFile(filepath.Join(dir, "plugin.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	body := `export async function search() { console.log("searched"); return { tracks: [] }; }`
	if err := os.WriteFile(filepath.Join(dir, "index.js"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func (w *window) click(label string) {
	w.t.Helper()
	if w.Click(label) == nil {
		w.step(300 * time.Millisecond)
		return
	}
	// A dialog may still be growing to its next step.
	w.step(300 * time.Millisecond)
	if err := w.Click(label); err != nil {
		w.t.Fatalf("%v; the window shows %q", err, w.Texts())
	}
	w.step(300 * time.Millisecond)
}

// openPlugins goes to the plugins settings.
func openPlugins(t *testing.T, changes ...func(*shell.App)) *window {
	w := openWith(t, nil, changes...)
	w.click("设置")
	w.click("插件")
	w.until(func() bool { return w.HasText("本地音乐") && w.HasText("音乐来源") })
	return w
}

func TestInstallsAPluginFromAFolder(t *testing.T) {
	w := openPlugins(t)
	w.pick = demoPlugin(t)
	if !w.HasText("还没有安装插件") {
		t.Errorf("no empty card: %q", w.Texts())
	}
	w.click("安装插件")
	w.click("从本地文件夹安装…")
	w.until(func() bool { return w.HasText("需要这些权限") })
	for _, want := range []string{"Demo Source", "v1.2.0", "本地文件夹", "访问网络", "example.com", "搜索", "保存数据"} {
		if !w.HasText(want) {
			t.Errorf("the review has no %q: %q", want, w.Texts())
		}
	}
	w.click("安装")
	w.until(func() bool { return w.HasText("已安装「Demo Source」") })
	w.until(func() bool { return w.HasText("A plugin for tests") && !w.HasText("需要这些权限") })
	if w.HasText("还没有安装插件") {
		t.Error("the empty card stayed")
	}
	// It is a music source to choose now.
	w.click("Demo Source")
	w.until(func() bool { return w.plugins.Chosen() == "test.demo" })
	if !w.HasText("已切换到「Demo Source」") {
		t.Errorf("no toast for the switch: %q", w.Texts())
	}
}

func TestDisablesAndUninstallsAPlugin(t *testing.T) {
	w := openPlugins(t)
	w.pick = demoPlugin(t)
	w.click("安装插件")
	w.click("从本地文件夹安装…")
	w.until(func() bool { return w.HasText("需要这些权限") })
	w.click("安装")
	w.until(func() bool { return w.HasText("A plugin for tests") && !w.HasText("需要这些权限") })

	w.pluginMenu()
	w.choose("停用插件")
	w.until(func() bool { return w.HasText("已停用") && w.HasText("启用") })
	w.click("启用")
	w.until(func() bool { return !w.HasText("已停用") })

	w.pluginMenu()
	w.choose("诊断日志")
	w.until(func() bool { return w.HasText("Demo Source · 诊断日志") })
	if !slices.ContainsFunc(w.Texts(), func(s string) bool { return strings.Contains(s, "lifecycle/") }) {
		t.Errorf("no lifecycle entries in the log: %q", w.Texts())
	}
	w.click("复制")
	if !strings.Contains(w.copied, "lifecycle/") {
		t.Errorf("copied %q", w.copied)
	}
	w.click("关闭")

	w.pluginMenu()
	w.choose("卸载插件…")
	w.until(func() bool { return w.HasText("卸载「Demo Source」？") })
	w.click("卸载")
	w.until(func() bool { return w.HasText("还没有安装插件") })
}

// pluginMenu opens the menu of the plugin's card: the last one, after the
// local music's.
func (w *window) pluginMenu() {
	w.t.Helper()
	var last ui.AccessInfo
	for _, a := range w.AccessAll() {
		if a.Name == "更多" {
			last = a
		}
	}
	b := last.Bounds
	w.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	w.step(300 * time.Millisecond)
}

func TestPluginSettingsReportsFailedPlaybackRevocation(t *testing.T) {
	w := openPlugins(t)
	dir := demoPlugin(t)
	manifest := `{"id":"test.demo","name":"Demo Source","version":"1.2.0","permissions":{"player":["control"]}}`
	if err := os.WriteFile(filepath.Join(dir, "plugin.json"), []byte(manifest), 0600); err != nil {
		t.Fatal(err)
	}
	pkg, err := w.plugins.Installer.FromFolder(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.plugins.Install(pkg); err != nil {
		t.Fatal(err)
	}
	if err := w.plugins.SetAllowPlayback(w.plugins.ManifestOf("test.demo"), true); err != nil {
		t.Fatal(err)
	}
	w.until(func() bool { return w.HasText("Demo Source") })
	w.pluginMenu()
	w.choose("插件设置…")
	w.until(func() bool { return w.HasText("允许播放和暂停") })
	found := false
	for _, a := range w.AccessAll() {
		if a.Name == "允许播放和暂停" && a.Role == ui.RoleButton {
			b := a.Bounds
			w.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
			w.step(300 * time.Millisecond)
			found = true
			break
		}
	}
	if !found {
		t.Fatal("playback permission toggle is missing")
	}

	blocked := w.pluginPrefs.Path() + ".tmp"
	if err := os.Mkdir(blocked, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(blocked, "keep"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	w.click("保存")
	w.until(func() bool {
		return slices.ContainsFunc(w.Texts(), func(s string) bool { return strings.HasPrefix(s, "保存失败") })
	})
	if w.HasText("已保存") || !w.HasText("允许播放和暂停") || w.plugins.PlaybackAllowed("test.demo") {
		t.Fatalf("failed revoke reported success or left control enabled: %q", w.Texts())
	}

	if err := os.RemoveAll(blocked); err != nil {
		t.Fatal(err)
	}
	w.click("保存")
	w.until(func() bool { return w.HasText("已保存") })
	prefs, err := w.pluginPrefs.Load()
	if err != nil || slices.Contains(prefs.AllowPlayback, "test.demo") {
		t.Fatalf("saving again did not persist revocation: %v, %+v", err, prefs.AllowPlayback)
	}
}
