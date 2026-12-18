package shell_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/library"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	files "github.com/qier222/YesPlayMusic/mygo/internal/library"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// clickLast clicks the last button of a label on the page, beside the rail.
func (w *window) clickLast(label string) {
	w.t.Helper()
	var at ui.Rect
	for _, a := range w.AccessAll() {
		if a.Name == label && !a.Offscreen && a.Bounds.X > 200 {
			at = a.Bounds
		}
	}
	if at.W == 0 {
		w.t.Fatalf("no %q in %q", label, w.Texts())
	}
	w.ClickAt(ui.Point{X: at.X + at.W/2, Y: at.Y + at.H/2})
	w.step(300 * time.Millisecond)
}

// With the mini player set to always show the lyrics, the line sung shows
// with the pointer away, as soon as it is set so and until it is not.
func TestLineOnThePlayerBarAlways(t *testing.T) {
	w := playing(t)
	// The line is there without the pointer too, only not to be seen: over
	// the time, at its top.
	shows := func(line string) bool {
		r, ok := w.Find(line)
		if !ok {
			return false
		}
		img, bright := w.Image(), 0
		scale := float32(img.Bounds().Dx()) / width
		for y := int(r.Y * scale); y < int((r.Y+10)*scale); y++ {
			for x := int(r.X * scale); x < int((r.X+60)*scale); x++ {
				if img.RGBAAt(x, y).R > 200 {
					bright++
				}
			}
		}
		return bright > 20
	}
	w.position(4 * time.Second)
	w.step(time.Second)
	if shows("Line 2") {
		t.Fatalf("a line shows before it is asked for: %q", w.Texts())
	}
	nav := w.app.Navigation
	toggle := func() {
		w.click("设置")
		if _, ok := w.shown("迷你播放器始终显示歌词"); !ok {
			w.Scroll(ui.Point{X: width / 2, Y: height / 2}, 0, 400)
			w.step(time.Second)
		}
		w.click("迷你播放器始终显示歌词")
		nav.Back()
		w.MoveTo(ui.Point{X: width / 2, Y: 200})
		w.step(time.Second)
	}
	toggle()
	if !shows("Line 2") {
		t.Errorf("no line in %q", w.Texts())
	}
	w.position(22500 * time.Millisecond) // the rest
	w.step(time.Second)
	if w.HasText("Line") {
		t.Errorf("shows a line in a rest: %q", w.Texts())
	}
	w.position(4 * time.Second)
	toggle()
	if shows("Line 2") {
		t.Errorf("a line still shows: %q", w.Texts())
	}
}

const tested = `
export const search = () => ({ tracks: [] });
export async function testConnection({ settings }) {
  const r = await fetch(settings.server + "/ping?user=" + encodeURIComponent(settings.user ?? ""));
  const text = await r.text();
  if (!r.ok) throw new Error(text);
  return text ? { message: text } : null;
}
`

// The settings typed for a plugin are tried before they are saved, and what
// the plugin says shows beside the button.
func TestConnectionOfPluginSettings(t *testing.T) {
	var mu sync.Mutex
	var asked []string
	answer, status := "连上了", 200
	hold := make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		<-hold
		mu.Lock()
		defer mu.Unlock()
		asked = append(asked, r.URL.Query().Get("user"))
		rw.WriteHeader(status)
		_, _ = rw.Write([]byte(answer))
	}))
	defer srv.Close()
	w := openPlugins(t)
	w.addSource("test.server", tested, `,"permissions":{"network":["127.0.0.1"]},"settings":[
		{"key":"server","label":"地址","default":"`+srv.URL+`"},
		{"key":"user","label":"用户名","link":"https://example.invalid/key"}]`)
	w.clickLast("设置") // of its card
	w.click("去获取 ›")
	if !slices.Equal(w.opened, []string{"https://example.invalid/key"}) {
		t.Errorf("opened %q", w.opened)
	}
	w.press(ui.RoleTextField, "用户名")
	w.Type(" someone ")

	try := func(want string) {
		t.Helper()
		w.click("测试连接")
		if !w.HasText("正在测试") {
			t.Errorf("as it tests the window shows %q", w.Texts())
		}
		hold <- struct{}{}
		w.until(func() bool { return w.HasText(want) && w.HasText("测试连接") })
	}
	try("连上了")
	mu.Lock()
	answer = ""
	mu.Unlock()
	try("连接成功")
	mu.Lock()
	answer, status = "密码不对", 401
	mu.Unlock()
	try("密码不对")
	if w.HasText("连接成功") {
		t.Errorf("the result before is still there: %q", w.Texts())
	}
	mu.Lock()
	if !slices.Equal(asked, []string{"someone", "someone", "someone"}) {
		t.Errorf("asked as %q", asked)
	}
	mu.Unlock()
	if v := w.plugins.SettingValues("test.server")["user"]; v != "" {
		t.Errorf("trying saved %q", v)
	}
	w.click("保存")
	w.until(func() bool { return w.HasText("已保存") })
	if v := w.plugins.SettingValues("test.server")["user"]; v != "someone" {
		t.Errorf("saved %q", v)
	}
}

// A plugin that can't test its settings has no button for it.
func TestConnectionOnlyWhereItCanBeTested(t *testing.T) {
	w := openPlugins(t)
	w.addSource("test.server", `export const search = () => ({ tracks: [] });`, `,"settings":[{"key":"user","label":"用户名"}]`)
	w.clickLast("设置") // of its card
	if !w.HasText("用户名") || w.HasText("测试连接") || w.HasText("去获取 ›") {
		t.Errorf("the settings show %q", w.Texts())
	}
}

// disk is the folders of music a test has.
type disk struct {
	mu  sync.Mutex
	res files.Result
	err error
}

func (d *disk) set(res files.Result) {
	d.mu.Lock()
	defer d.mu.Unlock()
	res.Changed = true
	d.res = res
}

func (d *disk) Load([]string) []*model.Track { return nil }

func (d *disk) Scan(context.Context, []string, bool, func(int)) (files.Result, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.res, d.err
}

// A scan tells of the folders it couldn't read, and, when the user asked for
// it, that it found no music.
func TestScansTellWhatWentWrong(t *testing.T) {
	const nothing, unreadable = "没有找到音乐", "2 个文件夹无法读取"
	d := &disk{}
	w := launch(t, nil, func(app *shell.App) {
		app.Library = library.New(d, func(fn func()) { app.System.Post(fn) })
	})
	settled := func() {
		w.until(func() bool { return !w.app.Library.Scanning().Peek() })
		w.step(100 * time.Millisecond)
	}
	gone := func() { w.step(3 * time.Second) }
	settled()
	if w.HasText(nothing) {
		t.Errorf("the scan as the app opens tells %q", w.Texts())
	}
	w.click("设置")
	w.click("插件")
	w.pick = t.TempDir()
	add := func() {
		w.click("更多")
		w.click("添加音乐文件夹…")
		settled()
	}
	add()
	if !w.HasText(nothing) {
		t.Errorf("a folder without music tells %q", w.Texts())
	}
	gone()

	d.set(files.Result{Unreadable: []string{"/a", "/b"}, Tracks: []*model.Track{{Source: "local", ID: "/c/1.mp3", Title: "一"}}})
	w.click("更多")
	w.click("重新扫描")
	settled()
	if !w.HasText(unreadable) || w.HasText(nothing) {
		t.Errorf("folders that can't be read tell %q", w.Texts())
	}
	gone()

	// Taking the last folder away is no search for music.
	d.set(files.Result{})
	w.app.Library.RemoveFolder(w.pick)
	settled()
	if w.HasText(nothing) || w.HasText(unreadable) {
		t.Errorf("a folder taken away tells %q", w.Texts())
	}

	d.mu.Lock()
	d.err = errors.New("disk")
	d.mu.Unlock()
}

// The pages of a source whose plugin is gone say so, rather than that
// something failed, and the computer's music is in use in its place.
func TestPagesOfAPluginThatIsGone(t *testing.T) {
	w := openPlugins(t)
	w.plugins.Load()
	nav := w.app.Navigation
	for _, r := range []navigation.Route{
		{Page: navigation.Album, ID: "a", Source: "gone.one"}, {Page: navigation.Artist, ID: "a", Source: "gone.one"},
		{Page: navigation.Playlist, ID: "a", Source: "gone.one"},
	} {
		nav.Go(r)
		w.until(func() bool { return w.HasText("插件 gone.one 没有加载") })
		if w.HasText("重试") {
			t.Errorf("%v can be tried again: %q", r.Page, w.Texts())
		}
	}
	w.plugins.SetSource("gone.one")
	w.step(time.Second)
	nav.Go(navigation.Route{Page: navigation.Library, Tab: navigation.Albums})
	w.until(func() bool { return strings.Contains(w.texts(), "|歌曲|歌曲|60|") })
	nav.Go(navigation.Route{Page: navigation.Search})
	w.step(time.Second)
	w.Type("song 42")
	w.until(func() bool { return w.HasExactText("Song 42") })
}
