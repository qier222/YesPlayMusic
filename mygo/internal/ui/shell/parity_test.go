package shell_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// lit reports whether what is labeled so is filled with the light of what is
// chosen.
func (w *window) lit(label string) bool {
	w.t.Helper()
	p := w.middle(label)
	r, _ := w.shown(label)
	c, _, _ := w.pixel(ui.Point{X: r.X + 8, Y: p.Y})
	return c > 200
}

// Only the user opens the panel of more filters: choosing one that is in it
// leaves it as it was. Closed, the one chosen is still lit in the row, or the
// chip of the panel is for one that has no chip of its own.
func TestChoosingAFilterOpensNoPanel(t *testing.T) {
	v := newService(t)
	page := func(title, filter string) dict {
		choice := func(name string) dict { return dict{"title": name, "page": name, "selected": name == filter} }
		return dict{
			"tabs": []dict{{"title": "歌单广场", "page": "square", "selected": true}},
			"filters": [][]dict{{choice("推荐"), choice("轻音乐"), choice("摇滚"), {"title": "更多分类", "page": "", "groups": []dict{
				{"title": "风格", "options": []dict{choice("轻音乐"), choice("摇滚"), choice("雷鬼")}},
			}}}},
			"sections": []dict{{"title": title, "style": "shelf", "albums": []dict{{"id": "a", "name": "专辑"}}}},
		}
	}
	v.answer("browse", page("第一页", "推荐"))
	w := openSources(t)
	w.addSource("src.one", v.plugin("browse", "search"), toItself)
	w.use("src.one")
	w.click("发现")
	w.waitFor("第一页")
	choose := func(filter, title string) {
		t.Helper()
		v.answer("browse", page(title, filter))
		w.click(filter)
		w.waitFor(title)
		w.wait(400 * time.Millisecond)
	}
	open := func() bool { return w.HasExactText("风格") }
	for i, filter := range []string{"轻音乐", "摇滚"} {
		choose(filter, fmt.Sprintf("页%d", i))
		if open() {
			t.Errorf("choosing %s opened the panel", filter)
		}
		if !w.lit(filter) || w.lit("更多分类") {
			t.Errorf("%s is not the one lit", filter)
		}
	}

	w.click("更多分类")
	if !open() {
		t.Fatal("the panel did not open")
	}
	choose("雷鬼", "第三页")
	if !open() {
		t.Error("the panel the user opened closed by itself")
	}
	w.click("更多分类")
	w.wait(400 * time.Millisecond)
	if open() {
		t.Error("the panel does not close")
	}
	if !w.lit("更多分类") {
		t.Error("nothing tells that a filter in the closed panel is chosen")
	}
}

// The source says which filter its first page is of; that one is lit, also
// under the pointer, and so is another once it is chosen.
func TestDiscoverLightsTheFilterChosen(t *testing.T) {
	v := newService(t)
	page := func(title, filter string) dict {
		choice := func(name, page string) dict {
			return dict{"title": name, "page": page, "selected": page == "a" || page == filter}
		}
		return dict{
			"tabs":     []dict{choice("推荐", "a")},
			"filters":  [][]dict{{choice("热门", "hot"), choice("最新", "new")}},
			"sections": []dict{{"title": title, "style": "shelf", "albums": []dict{{"id": "a", "name": "专辑"}}}},
		}
	}
	v.answer("browse", page("第一页", "hot"))
	w := openSources(t)
	w.addSource("src.one", v.plugin("browse", "search"), toItself)
	w.use("src.one")
	w.click("发现")
	w.until(func() bool { return w.HasText("第一页") })
	w.wait(400 * time.Millisecond)
	if !w.lit("热门") || w.lit("最新") {
		t.Error("the filter of the first page is not the one lit")
	}
	w.MoveTo(w.middle("热门"))
	w.wait(400 * time.Millisecond)
	if !w.lit("热门") {
		t.Error("the filter chosen is not lit under the pointer")
	}
	if first := v.of("browse")[0]; !strings.Contains(first, `"page":""`) {
		t.Errorf("the first page was asked for with %s", first)
	}

	v.answer("browse", page("第二页", "new"))
	w.click("最新")
	w.until(func() bool { return w.HasText("第二页") })
	w.wait(400 * time.Millisecond)
	if w.lit("热门") || !w.lit("最新") {
		t.Error("the filter chosen is not the one lit")
	}
	if all := v.of("browse"); !strings.Contains(all[len(all)-1], `"page":"new"`) {
		t.Errorf("the filter asked for %s", all[len(all)-1])
	}
}

// A plugin from a folder says why it can't update itself, beside a switch that
// does nothing.
func TestSettingsOfAPluginThatCannotUpdateItself(t *testing.T) {
	w := openPlugins(t)
	w.addSource("test.local", `export const search = () => ({ tracks: [] });`, `,"settings":[{"key":"user","label":"用户名"}]`)
	w.clickLast("设置") // of its card
	for _, want := range []string{"仅支持从 GitHub 安装或在 plugin.json 中声明了 GitHub 仓库的插件。", "从本地同步", "卸载插件"} {
		if !w.HasText(want) {
			t.Errorf("no %q in %q", want, w.Texts())
		}
	}
	w.ClickAt(ui.Point{X: w.middle("同步").X, Y: w.middle("自动更新").Y + 10})
	w.step(300 * time.Millisecond)
	if on := w.plugins.AutoUpdates(); slices.Contains(on, "test.local") {
		t.Error("the switch was turned on")
	}
	w.click("卸载插件")
	w.until(func() bool { return w.HasText("卸载「test.local」？") })
}

// A message shows 12 over the player bar, and lower while there is none.
func TestMessagesMakeRoomForThePlayerBar(t *testing.T) {
	var tell func(string)
	w := openWith(t, nil, func(app *shell.App) { app.Toasts = func(show func(string)) { tell = show } })
	above := func() float32 {
		t.Helper()
		w.post(func() { tell("一句话") })
		w.until(func() bool { return w.HasText("一句话") })
		w.step(time.Second)
		return height - w.middle("一句话").Y - 18 // half of its height
	}
	if at := above(); at != 32 {
		t.Errorf("without a player bar a message is %v above the bottom", at)
	}
	w.ClickCount(w.middle("Song 1"), 2)
	w.step(3 * time.Second)
	if at := above(); at != 92 {
		t.Errorf("over the player bar a message is %v above the bottom", at)
	}
}

// Why a page could not be read begins where Flutter's does, below the way back.
func TestAFailedPageBeginsAtTheRail(t *testing.T) {
	v := newService(t)
	v.fail("album", "服务器在休息")
	w := openSources(t)
	w.addSource("src.one", v.plugin("album", "search"), toItself)
	w.app.Navigation.Go(navigation.Route{Page: navigation.Album, ID: "x", Source: "src.one"})
	w.until(func() bool { return w.HasText("服务器在休息") })
	w.wait(400 * time.Millisecond)
	for _, label := range []string{"返回", "服务器在休息", "重试"} {
		if r, ok := w.shown(label); !ok || r.X != 72 {
			t.Errorf("%q is at %v", label, r)
		}
	}
}

// full of settings: what a plugin may ask for, and a password with a word on it.
const secretSettings = `,"author":"Someone","repository":"https://github.com/o/self","permissions":{"process":["ffmpeg"]},"settings":[
	{"key":"secret","label":"密码","type":"password","help":"在网站上找"},
	{"key":"on","label":"读歌词","type":"boolean","default":"true"}]`

// role finds what has both the role and the name.
func (w *window) role(role ui.AccessRole, name string) ui.Rect {
	w.t.Helper()
	for _, a := range w.AccessAll() {
		if a.Role == role && a.Name == name && !a.Offscreen {
			return a.Bounds
		}
	}
	w.t.Fatalf("no %v %q in %q", role, name, w.Texts())
	return ui.Rect{}
}

// press clicks the middle of a control: its label beside it may have the same
// name.
func (w *window) press(role ui.AccessRole, name string) {
	w.t.Helper()
	w.ClickAt(w.role(role, name).Center())
	w.step(300 * time.Millisecond)
}

// on reports whether the switch is on.
func (w *window) on(name string) bool {
	w.t.Helper()
	for _, a := range w.AccessAll() {
		if a.Role == ui.RoleButton && a.Name == name {
			return a.Selected
		}
	}
	w.t.Fatalf("no switch %q in %q", name, w.Texts())
	return false
}

// round reports whether the dialog of width, over a dark page, has corners of
// 28 rather than 24: they differ 17 along its top edge.
func (w *window) round(wide float32) bool {
	w.t.Helper()
	img := w.Image()
	scale := img.Bounds().Dy() / height
	red := func(x, y int) uint32 { r, _, _, _ := img.At(x*scale, y*scale).RGBA(); return r >> 8 }
	for y := 1; y < height/2; y++ {
		if red(width/2, y) >= 0x1a {
			return red((width-int(wide))/2+17, y+1) < 0x18
		}
	}
	w.t.Fatal("no dialog")
	return false
}

func (w *window) securePlugin() {
	w.t.Helper()
	w.plugins.Installer.GitHubAPI = "http://127.0.0.1:1"
	w.addSource("test.secret", `export const search = () => ({ tracks: [] }); export const testConnection = () => "";`, secretSettings)
	w.step(4 * time.Second) // the message of it
}

func TestPluginSettingsAreLaidOutAsFlutters(t *testing.T) {
	w := openPlugins(t)
	w.securePlugin()
	w.clickLast("设置") // of its card
	w.step(time.Second)
	if !w.round(560) {
		t.Error("the corners of the settings are not 28")
	}
	var name, version ui.Rect
	for _, a := range w.AccessAll() { // the last are of the dialog
		switch a.Name {
		case "test.secret":
			name = a.Bounds
		case "v1.0.0":
			version = a.Bounds
		}
	}
	if gap := version.X - 6 - name.X - name.W; gap < 7.5 || gap > 8.5 {
		t.Errorf("the version is %v after the name", gap)
	}
	field, eye, help := w.role(ui.RoleTextField, "密码"), w.role(ui.RoleButton, "显示"), w.middle("在网站上找")
	// The field is in a capsule of 494 by 40, 16 from its ends, 8 before the eye.
	if gap := eye.X - field.X - field.W; gap != 8 || eye.Y != field.Y+12 {
		t.Errorf("the eye at %v is not beside the field at %v", eye, field)
	}
	if field.W != 494-16-16-16-8 {
		t.Errorf("the field is %v wide", field.W)
	}
	if help.Y < field.Y+field.H {
		t.Errorf("the help at %v is not below the field at %v", help, field)
	}
	w.click("显示")
	w.role(ui.RoleButton, "隐藏")
	w.click("隐藏")
	w.role(ui.RoleButton, "显示")
	w.click("取消")
	w.pluginMenu()
	w.choose("诊断日志")
	w.step(time.Second)
	if w.round(680) {
		t.Error("the corners of the log are not 24")
	}
}

// The switches of a plugin's settings are part of what 保存 saves.
func TestSwitchesOfAPluginWaitForTheSave(t *testing.T) {
	w := openPlugins(t)
	w.securePlugin()
	turn := func(name string) {
		t.Helper()
		w.Scroll(ui.Point{X: width / 2, Y: height / 2}, 0, 2000)
		w.step(time.Second)
		r := w.role(ui.RoleButton, name)
		w.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		w.step(time.Second)
		if !w.on(name) {
			t.Errorf("%s did not turn on", name)
		}
	}
	saved := func() (auto, programs bool) {
		w.wait(100 * time.Millisecond)
		return slices.Contains(w.plugins.AutoUpdates(), "test.secret"), w.plugins.ProgramsAllowed("test.secret")
	}
	w.clickLast("设置")
	turn("自动更新")
	turn("运行本机程序")
	if auto, programs := saved(); auto || programs {
		t.Errorf("before the save auto is %v, programs %v", auto, programs)
	}
	w.click("取消")
	if auto, programs := saved(); auto || programs {
		t.Errorf("after 取消 auto is %v, programs %v", auto, programs)
	}
	w.clickLast("设置")
	if w.on("自动更新") || w.on("运行本机程序") {
		t.Error("a switch stayed on after 取消")
	}
	turn("自动更新")
	turn("运行本机程序")
	w.click("保存")
	w.until(func() bool { return w.HasText("已保存") })
	if auto, programs := saved(); !auto || !programs {
		t.Errorf("after 保存 auto is %v, programs %v", auto, programs)
	}
}

// A disabled plugin shows its settings and what it does, and keeps what is
// changed for when it is enabled; only it can't be tried.
func TestSettingsOfADisabledPlugin(t *testing.T) {
	w := openPlugins(t)
	w.securePlugin()
	if err := w.plugins.SaveSettings("test.secret", map[string]string{"secret": "old", "on": ""}); err != nil {
		t.Fatal(err)
	}
	w.step(time.Second)
	w.pluginMenu()
	w.choose("停用插件")
	w.until(func() bool { return w.HasText("启用") && w.plugins.Plugin("test.secret") == nil })
	w.clickLast("设置")
	for _, want := range []string{"密码", "在网站上找", "读歌词", "能力", "插件已停用，启用后生效"} {
		if !w.HasText(want) {
			t.Errorf("no %q in %q", want, w.Texts())
		}
	}
	if w.HasText("测试连接") {
		t.Error("a plugin that doesn't run can be tested")
	}
	if w.on("读歌词") {
		t.Error("a setting saved as off shows its default")
	}
	r := w.role(ui.RoleTextField, "密码")
	w.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	w.Type("new ")
	w.press(ui.RoleButton, "读歌词")
	w.click("保存")
	w.until(func() bool { return w.HasText("已保存") })
	if w.plugins.Plugin("test.secret") != nil {
		t.Error("the save enabled the plugin")
	}
	w.click("启用")
	w.until(func() bool { return w.plugins.Plugin("test.secret") != nil })
	if s := w.plugins.Plugin("test.secret"); s.Setting("secret") != "oldnew" || s.Setting("on") != "true" {
		t.Errorf("enabled, it has %q and %q", s.Setting("secret"), s.Setting("on"))
	}
}

// red reports whether the text is in the red of errors, and not a stronger one.
func (w *window) red(text string) bool {
	w.t.Helper()
	r, ok := w.shown(text)
	if !ok {
		w.t.Fatalf("no %q in %q", text, w.Texts())
	}
	img := w.Image()
	scale := float32(img.Bounds().Dy()) / height
	for y := r.Y * scale; y < (r.Y+r.H)*scale; y++ {
		for x := r.X * scale; x < (r.X+r.W)*scale; x++ {
			r, g, b, _ := img.At(int(x), int(y)).RGBA()
			if r, g, b := r>>8, g>>8, b>>8; r > 0xf0 && g > 0x78 && g < 0x92 && b > 0x7c && b < 0x96 {
				return true
			}
		}
	}
	return false
}

func TestErrorsAreInOneRed(t *testing.T) {
	w := openPlugins(t)
	w.click("安装插件")
	if w.red("支持 GitHub 仓库、Release，以及 plugin.json 和 .zip 链接") {
		t.Error("the hint is red")
	}
	w.click("github.com/作者/仓库")
	w.Type("ftp://example.invalid")
	w.click("下一步")
	why := "看不懂这个链接"
	w.until(func() bool { return w.HasText(why) })
	if !w.red(why) {
		t.Error("why a link is no good is not in the red of errors")
	}
	w.click("取消")

	bad := filepath.Join(w.plugins.PluginsDir(), "bad")
	_ = os.MkdirAll(bad, 0o755)
	if err := os.WriteFile(filepath.Join(bad, "plugin.json"), []byte(`{"id":"bad"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	w.plugins.Load()
	w.until(func() bool { return w.HasText("插件没有加载") })
	w.step(time.Second)
	if !w.red("插件没有加载") {
		t.Error("a plugin that failed is not in the red of errors")
	}
}

// Coverflow fills the window, so messages are in the middle of all of it, and
// over 收起 when that is all its bar has.
func TestMessagesInCoverflow(t *testing.T) {
	var tell func(string)
	w := openWith(t, nil, func(app *shell.App) { app.Toasts = func(show func(string)) { tell = show } })
	at := func() ui.Point {
		t.Helper()
		w.post(func() { tell("一句话") })
		w.until(func() bool { return w.HasText("一句话") })
		w.step(time.Second)
		return w.middle("一句话")
	}
	w.app.Navigation.Go(navigation.Route{Page: navigation.Coverflow})
	w.step(time.Second)
	back, _ := w.shown("收起")
	if p := at(); p.X != width/2 || p.Y+18 != height-92 || p.Y+18 > back.Y {
		t.Errorf("without a song a message is at %v, 收起 at %v", p, back)
	}
	w.app.Navigation.Back()
	w.step(time.Second)
	w.ClickCount(w.middle("Song 1"), 2)
	w.step(3 * time.Second)
	w.app.Navigation.Go(navigation.Route{Page: navigation.Coverflow})
	w.step(time.Second)
	if p := at(); p.X != width/2 || p.Y+18 != height-92 {
		t.Errorf("with a song a message is at %v", p)
	}
}
