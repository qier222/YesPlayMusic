package shell_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// streamingPlugin keeps songs, albums and playlists of its own, each told by
// its name, and answers after wait milliseconds. who it answers for is what
// account.txt in its folder of data says, if anything.
func streamingPlugin(name string, wait int) string {
	return fmt.Sprintf(`
const name = %q, wait = () => new Promise((r) => setTimeout(r, %d));
const artists = [{ id: "ar1", name: name + "歌手" }];
export async function liked({ offset }) {
  await wait();
  return { tracks: offset ? [] : [1, 2, 3].map((i) => ({ id: "t" + i, name: name + "歌曲" + i, duration: 1000, artists,
    album: { id: "al1", name: name + "专辑1" } })), more: false };
}
export async function followedArtists() { await wait(); return {artists, more: false}; }
export async function savedAlbums({ offset }) {
  await wait();
  return { albums: offset ? [] : [1, 2].map((i) => ({ id: "al" + i, name: name + "专辑" + i, artists, released: "200" + i + "-01-01" })), more: false };
}
export async function playlists() {
  await wait();
  return [1, 2, 3, 4].map((i) => ({ id: "pl" + i, name: name + "歌单" + i, mine: true }));
}
export function album({ id }) { return { album: { id, name: name + "专辑页", artists }, tracks: [{ id: "x", name: name + "曲目", duration: 1, artists }] }; }
export async function search({ query }) {
  await wait();
  return { tracks: [{ id: "s", name: name + "搜到" + query, duration: 1, artists }], more: false };
}
export async function home() {
  await wait();
  return { sections: [{ title: name + "首页", albums: [{ id: "al1", name: name + "推荐", artists }] }] };
}
export async function browse() {
  await wait();
  return { sections: [{ title: name + "发现", albums: [{ id: "al1", name: name + "新碟", artists }] }] };
}
`, name, wait)
}

// addSource installs a plugin without its dialogs. more is what its
// plugin.json has besides, such as permissions.
func (w *window) addSource(id, body string, more ...string) {
	w.t.Helper()
	dir := filepath.Join(w.t.TempDir(), id)
	_ = os.MkdirAll(dir, 0o755)
	for name, text := range map[string]string{
		"plugin.json": fmt.Sprintf(`{"id":%q,"name":%q,"version":"1.0.0","main":"index.js"%s}`, id, id, strings.Join(more, "")), "index.js": body,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			w.t.Fatal(err)
		}
	}
	w.pick = dir
	w.click("安装插件")
	w.click("从本地文件夹安装…")
	w.until(func() bool { return w.HasText("需要这些权限") })
	w.click("安装")
	w.until(func() bool { return w.plugins.Plugin(id) != nil && !w.HasText("需要这些权限") })
}

// twoSources opens the window with the sources 甲, which answers after slow
// milliseconds, and 乙, over the 60 songs of the computer.
func twoSources(t *testing.T, slow int) *window {
	t.Helper()
	w := openPlugins(t)
	w.addSource("source.a", streamingPlugin("甲", slow))
	w.addSource("source.b", streamingPlugin("乙", 0))
	w.plugins.SetSource("local")
	w.step(time.Second)
	return w
}

func (w *window) library(tab string) {
	w.app.Navigation.Go(navigation.Route{Page: navigation.Library, Tab: tab})
	w.step(time.Second)
}

// use chooses a source, and goes from its first page to the one that showed.
func (w *window) use(id string) {
	at := w.app.Navigation.Route().Peek()
	w.plugins.SetSource(id)
	w.step(10 * time.Millisecond)
	w.app.Navigation.Go(at)
	w.step(10 * time.Millisecond)
}

func (w *window) texts() string { return "|" + strings.Join(w.Texts(), "|") + "|" }

// wantLibrary waits until the library shows what source keeps and nothing of
// the others, in the numbers on its tabs too.
func (w *window) wantLibrary(tab, source string) {
	w.t.Helper()
	first := map[string]string{navigation.Songs: "歌曲1", navigation.Albums: "专辑2", navigation.Playlists: "歌单1", navigation.Artists: "歌手"}[tab]
	counts := "|歌曲|歌曲|3|专辑|专辑|2|歌单|歌单|4|艺人|艺人|1|"
	w.until(func() bool { return w.HasExactText(source+first) && strings.Contains(w.texts(), counts) })
	w.onlyOf(source)
}

func (w *window) onlyOf(source string) {
	w.t.Helper()
	for _, other := range []string{"甲歌", "甲专", "乙歌", "乙专", "Song "} {
		if !strings.HasPrefix(other, source) && strings.Contains(w.texts(), other) {
			w.t.Errorf("the library of %s shows %s: %q", source, other, w.Texts())
		}
	}
}

var tabs = []string{navigation.Songs, navigation.Albums, navigation.Playlists, navigation.Artists}

// Every tab of the library is of the source in use, switched as it shows.
func TestLibraryFollowsTheSourceAsItShows(t *testing.T) {
	for _, tab := range tabs {
		t.Run(tab, func(t *testing.T) {
			w := twoSources(t, 0)
			w.library(tab)
			w.use("source.a")
			w.wantLibrary(tab, "甲")
			w.use("source.b")
			w.wantLibrary(tab, "乙")
			w.use("source.a") // and back
			w.step(time.Second)
			w.wantLibrary(tab, "甲")
			w.use("local")
			w.step(time.Second)
			if text := w.texts(); strings.Contains(text, "甲") || !strings.Contains(text, "|歌曲|歌曲|60|") {
				t.Errorf("the library of the computer shows %q", text)
			}
			if tab == navigation.Playlists && !w.HasText("还没有歌单") {
				t.Errorf("the computer has playlists: %q", w.Texts())
			}
			if notes := append(w.OwnedWrites(), w.Untracked()...); len(notes) > 0 {
				t.Errorf("signals are misused: %q", notes)
			}
		})
	}
}

// The library is of the source in use when it was switched somewhere else: on
// the settings, or the page of an album of the source left. It is at its first
// page then, with no way back to those of the one left.
func TestLibraryFollowsTheSourceFromAnotherPage(t *testing.T) {
	w := twoSources(t, 0)
	nav := w.app.Navigation
	w.use("source.a")
	w.library(navigation.Songs)
	w.wantLibrary(navigation.Songs, "甲")

	nav.Go(navigation.Route{Page: navigation.Settings})
	w.step(time.Second)
	w.plugins.SetSource("source.b")
	w.step(time.Second)
	if at := nav.Route().Peek().Page; at != navigation.Settings {
		t.Errorf("the settings left for %v", at)
	}
	nav.Back()
	w.until(func() bool { return w.HasText("乙首页") })
	if nav.CanBack() {
		t.Error("the pages of the source left are still there to go back to")
	}
	w.library(navigation.Songs)
	w.wantLibrary(navigation.Songs, "乙")

	nav.Go(navigation.Route{Page: navigation.Album, ID: "al1", Source: "source.b"})
	w.until(func() bool { return w.HasText("乙专辑页") })
	w.plugins.SetSource("source.a")
	w.until(func() bool { return w.HasText("甲首页") && !w.HasText("乙专辑页") })
	if nav.CanBack() {
		t.Error("the album of the source left is still there to go back to")
	}
	nav.Forward()
	w.library(navigation.Songs)
	w.wantLibrary(navigation.Songs, "甲")
}

// What a slow source answers after another was chosen is not shown as that
// one's, and is there when the source is in use again.
func TestLibraryOfASlowSource(t *testing.T) {
	for _, tab := range tabs {
		t.Run(tab, func(t *testing.T) {
			w := twoSources(t, 400)
			w.library(tab)
			w.use("source.a")
			w.step(time.Second)
			if text := w.texts(); !strings.Contains(text, "正在加载") || !strings.Contains(text, "|…|") || strings.Contains(text, "60") {
				t.Errorf("the library being read shows %q", text)
			}
			w.use("source.b")
			w.wantLibrary(tab, "乙")
			for end := time.Now().Add(600 * time.Millisecond); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
				w.step(10 * time.Millisecond)
				w.onlyOf("乙")
			}
			w.use("source.a")
			w.wantLibrary(tab, "甲")
		})
	}
}

// Signing in has the library read for who signed in.
func TestLibraryAfterSigningIn(t *testing.T) {
	// The plugin answers for who the host says is signed in.
	const body = `
export async function liked() {
  if (n++ === 0) throw Object.assign(new Error("先登录"), { code: "auth" });
  return { tracks: [{ id: "t", name: "登录后的歌", duration: 1, artists: [] }], more: false };
}
let n = 0, m = 0;
export async function playlists() {
  if (m++ === 0) throw Object.assign(new Error("先登录"), { code: "auth" });
  return [{ id: "p", name: "登录后的歌单", mine: true }];
}
export function search() { return { tracks: [] }; }
`
	w := openPlugins(t)
	w.addSource("source.a", body)
	w.use("source.a")
	w.library(navigation.Songs)
	w.until(func() bool { return w.HasText("重试") })

	w.accounts = map[string]string{"source.a": "someone"}
	w.content.Forgot()
	w.until(func() bool { return w.HasText("登录后的歌") && strings.Contains(w.texts(), "|歌单|歌单|1|") })
	w.library(navigation.Playlists)
	w.until(func() bool { return w.HasText("登录后的歌单") })
}

// Coverflow is of the source in use, and starts again as it changes.
func TestCoverflowFollowsTheSource(t *testing.T) {
	w := twoSources(t, 0)
	w.use("source.a")
	w.app.Navigation.Go(navigation.Route{Page: navigation.Coverflow, Tab: navigation.Albums})
	w.until(func() bool { return w.HasText("甲专辑") })
	w.use("source.b")
	w.until(func() bool { return w.HasText("乙专辑") && !w.HasText("甲专辑") })
	w.click("歌单")
	w.until(func() bool { return w.HasText("乙歌单") })
	w.use("local")
	w.click("歌单")
	w.until(func() bool { return w.HasText("还没有歌单") })
}

// As the app starts on a plugin, the library waits for it instead of showing
// the files of the computer.
func TestLibraryAsTheAppStartsOnAPlugin(t *testing.T) {
	w := open(t)
	dir := filepath.Join(w.plugins.PluginsDir(), "source.a")
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(filepath.Join(dir, "plugin.json"), []byte(`{"id":"source.a","name":"甲","version":"1.0.0","main":"index.js"}`), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "index.js"), []byte(streamingPlugin("甲", 0)), 0o644)
	w.use("source.a")
	w.library(navigation.Songs)
	if text := w.texts(); !strings.Contains(text, "正在加载") || strings.Contains(text, "Song ") {
		t.Errorf("before the plugin started the library shows %q", text)
	}
	w.plugins.Load()
	w.wantLibrary(navigation.Songs, "甲")
}

// Home, Discover and the search too are of the source in use, whatever a slow
// one answers after it was left.
func TestOnlinePagesFollowTheSource(t *testing.T) {
	for page, shows := range map[navigation.Page]string{navigation.Home: "推荐", navigation.Discover: "新碟", navigation.Search: "搜到hello"} {
		t.Run(shows, func(t *testing.T) {
			w := twoSources(t, 300)
			w.use("source.b")
			w.app.Navigation.Go(navigation.Route{Page: page})
			w.step(time.Second)
			if page == navigation.Search {
				w.Type("hello")
				w.step(time.Second)
			}
			w.until(func() bool { return w.HasText("乙" + shows) })
			w.use("source.a")
			w.until(func() bool { return w.HasText("甲"+shows) && !w.HasText("乙"+shows) })
			w.use("local")
			w.step(100 * time.Millisecond)
			w.app.Navigation.Go(navigation.Route{Page: page})
			w.use("source.a")
			w.step(100 * time.Millisecond)
			w.use("source.b")
			for end := time.Now().Add(500 * time.Millisecond); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
				w.step(10 * time.Millisecond)
			}
			if !w.HasText("乙"+shows) || w.HasText("甲"+shows) {
				t.Errorf("the page of 乙 shows %q", w.Texts())
			}
		})
	}
}

// A source in use begins at its Home, or at its Discover without one, or in
// the library, and so does the app the next time it opens.
func TestTheStartPageIsOfTheSource(t *testing.T) {
	w := openPlugins(t)
	nav := w.app.Navigation
	w.addSource("source.home", streamingPlugin("甲", 0))
	w.addSource("source.discover", strings.Replace(streamingPlugin("乙", 0), "export async function home", "async function home", 1))
	w.addSource("source.none", `export const search = () => ({ tracks: [] });`)
	playing := []*model.Track{{Source: "source.home", ID: "t", Title: "还在队列里"}}
	w.playback.PlayInOrder(playback.Songs{Tracks: playing})
	for _, c := range []struct {
		name string // of the source in its menu
		want navigation.Route
	}{
		{"source.home", navigation.Route{Page: navigation.Home}},
		{"source.discover", navigation.Route{Page: navigation.Discover}},
		{"source.home", navigation.Route{Page: navigation.Home}},
		{"source.none", navigation.DefaultLibrary},
		{"source.discover", navigation.Route{Page: navigation.Discover}},
		{"本地音乐", navigation.DefaultLibrary},
	} {
		nav.Go(navigation.Route{Page: navigation.Album, ID: "gone", Source: "source.home"})
		nav.Go(navigation.Route{Page: navigation.Search})
		w.step(time.Second)
		w.click("音乐来源")
		w.click(c.name)
		w.step(time.Second)
		if at := nav.Route().Peek(); at != c.want || nav.CanBack() {
			t.Errorf("%s begins at %+v, want %+v alone", c.name, at, c.want)
		}
		if kept := w.settings.Start(); kept != c.want.Kind() {
			t.Errorf("%s: the app will open at %q", c.name, kept)
		}
	}
}

// The app opens where the source began the last time, waits there for the
// plugin, and goes elsewhere when it has no such page anymore.
func TestTheAppOpensAtTheStartPage(t *testing.T) {
	for _, c := range []struct {
		name, saved, body string
		opens             navigation.Page
		want              navigation.Route
	}{
		{"home", "/home", streamingPlugin("甲", 0), navigation.Home, navigation.Route{Page: navigation.Home}},
		{"never before", "", streamingPlugin("甲", 0), navigation.Library, navigation.Route{Page: navigation.Home}},
		{"no home now", "/home", `export const search = () => ({ tracks: [] });`, navigation.Home, navigation.DefaultLibrary},
		{"broken now", "/discover", `nonsense(`, navigation.Discover, navigation.DefaultLibrary},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := launch(t, nil, func(app *shell.App) {
				app.Navigation.Replace(app.Navigation.Library())
				app.Settings.SetStart(c.saved)
				writeSource(t, app.Plugins.PluginsDir(), "source.a", c.body)
				app.Plugins.SetSource("source.a")
			})
			if at := w.app.Navigation.Route().Peek().Page; at != c.opens {
				t.Errorf("opens at %v, want %v", at, c.opens)
			}
			if c.opens != navigation.Library && (!w.HasText("首页") || w.HasText("没有首页")) {
				t.Errorf("before the plugin started it shows %q", w.Texts())
			}
			w.plugins.Load()
			w.step(time.Second)
			if at := w.app.Navigation.Route().Peek(); at != c.want || w.settings.Start() != c.want.Kind() {
				t.Errorf("is at %+v and keeps %q, want %+v", at, w.settings.Start(), c.want)
			}
		})
	}
}

// The source in use turned off, or without its Home since it was loaded
// again, leaves no page of it behind.
func TestThePageOfASourceThatWent(t *testing.T) {
	w := openPlugins(t)
	w.addSource("source.a", streamingPlugin("甲", 0))
	w.plugins.SetSource("source.a")
	w.step(time.Second)
	w.app.Navigation.Back()
	w.until(func() bool { return w.HasText("甲首页") })
	w.plugins.SetEnabled("source.a", false)
	w.step(time.Second)
	if at := w.app.Navigation.Route().Peek(); at != navigation.DefaultLibrary {
		t.Errorf("is at %+v", at)
	}
}

// writeSource puts a plugin where the app finds it as it starts.
func writeSource(t *testing.T, plugins, id, body string) {
	t.Helper()
	dir := filepath.Join(plugins, id)
	_ = os.MkdirAll(dir, 0o755)
	for name, text := range map[string]string{
		"plugin.json": fmt.Sprintf(`{"id":%q,"name":%q,"version":"1.0.0","main":"index.js"}`, id, id), "index.js": body,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
