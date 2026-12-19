package shell_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playlists"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// service is a made-up music service: each op of its plugin asks it, and it
// answers with what the test says, or fails with it.
type service struct {
	*httptest.Server
	mu      sync.Mutex
	asked   []string
	answers map[string]string // by op, as JSON
	fails   map[string]string // by op, the reason
	hold    map[string]chan struct{}
}

func newService(t *testing.T) *service {
	v := &service{answers: map[string]string{}, fails: map[string]string{}, hold: map[string]chan struct{}{}}
	v.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		op := strings.TrimPrefix(r.URL.Path, "/")
		v.mu.Lock()
		v.asked = append(v.asked, op+" "+string(body))
		hold := v.hold[op]
		v.mu.Unlock()
		if hold != nil {
			<-hold
		}
		v.mu.Lock()
		defer v.mu.Unlock()
		if why, ok := v.fails[op]; ok {
			w.WriteHeader(http.StatusTeapot)
			_, _ = io.WriteString(w, why)
			return
		}
		answer := v.answers[op]
		if answer == "" {
			answer = "null"
		}
		_, _ = io.WriteString(w, answer)
	}))
	t.Cleanup(v.Close)
	return v
}

// plugin asks the service for each of ops.
func (v *service) plugin(ops ...string) string {
	b := fmt.Sprintf(`
async function ask(op, args) {
  const r = await fetch(%q + "/" + op, { method: "POST", body: JSON.stringify(args ?? {}) });
  const text = await r.text();
  if (!r.ok) throw new Error(text);
  return JSON.parse(text);
}
`, v.URL)
	for _, op := range ops {
		b += fmt.Sprintf("export const %s = (args) => ask(%q, args);\n", op, op)
	}
	return b
}

func (v *service) answer(op string, with any) {
	b, _ := json.Marshal(with)
	v.mu.Lock()
	defer v.mu.Unlock()
	delete(v.fails, op)
	v.answers[op] = string(b)
}

func (v *service) fail(op, why string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.fails[op] = why
}

func (v *service) times(op string) int { return len(v.of(op)) }

func (v *service) of(op string) []string {
	v.mu.Lock()
	defer v.mu.Unlock()
	var out []string
	for _, x := range v.asked {
		if rest, ok := strings.CutPrefix(x, op+" "); ok {
			out = append(out, rest)
		}
	}
	return out
}

type dict = map[string]any

// withPlaylists keeps the playlists of the plugins in the window.
func withPlaylists(app *shell.App) {
	app.Playlists = playlists.NewOf(playlists.FromPlugins(app.Plugins.Chosen, app.Plugins.Plugin), app.System.Post)
}

func openSources(t *testing.T) *window {
	w := openWith(t, nil, withPlaylists)
	w.click("设置")
	w.click("插件")
	return w
}

// forge is a made-up GitHub with the release 2.0.0 of the plugin self.update.
func forge(t *testing.T) *httptest.Server {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for name, text := range map[string]string{
		"x/plugin.json": `{"id":"self.update","name":"self.update","version":"2.0.0","main":"index.js","repository":"https://github.com/o/self"}`,
		"x/index.js":    `export const search = () => ({ tracks: [] });`,
	} {
		f, _ := z.Create(name)
		_, _ = io.WriteString(f, text)
	}
	_ = z.Close()
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/o/self/releases/latest":
			_, _ = fmt.Fprintf(w, `{"tag_name":"v2.0.0","zipball_url":%q}`, srv.URL+"/zip")
		case "/zip":
			_, _ = w.Write(b.Bytes())
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// A plugin turned to update itself takes the version known already at once,
// but not while a song of its plays.
func TestPluginsUpdateThemselves(t *testing.T) {
	gh := forge(t)
	w := openPlugins(t)
	w.plugins.Installer.GitHubAPI = gh.URL
	w.addSource("self.update", `export const search = () => ({ tracks: [] });`, `,"repository":"https://github.com/o/self"`)
	version := func() string { return w.plugins.ManifestOf("self.update").Info.Version }
	w.pluginMenu()
	w.click("检查更新")
	w.until(func() bool { return w.plugins.State().Updates["self.update"] == "2.0.0" })

	w.playback.PlayInOrder(playback.Songs{Tracks: []*model.Track{{Source: "self.update", ID: "t", Title: "正在放"}}})
	w.step(time.Second)
	toggle := func() {
		w.clickLast("设置")
		w.until(func() bool { return w.HasText("更新") && w.HasText("能力") })
		w.clickLast("自动更新")
		w.step(300 * time.Millisecond)
		w.click("保存")
		w.until(func() bool { return !w.HasText("卸载插件") }) // saved, and closed
	}
	toggle()
	w.settle()
	if v := version(); v != "1.0.0" {
		t.Errorf("updated to %s under the song playing", v)
	}
	toggle() // off
	w.playback.Toggle()
	w.step(time.Second)
	toggle()
	w.until(func() bool { return version() == "2.0.0" })
}

// Other settings of a plugin may be of another account, which shows then.
func TestSettingsOfAPluginMayBeAnotherAccount(t *testing.T) {
	v := newService(t)
	v.answer("account", dict{"id": "1", "name": "从前的人"})
	w := openSources(t)
	w.addSource("src.one", v.plugin("account", "signIn", "search"), `,"settings":[{"key":"user","label":"用户名"}]`+toItself)
	w.until(func() bool { return w.plugins.Account("src.one") != nil })
	save := func(text string) {
		w.clickLast("设置")
		w.press(ui.RoleTextField, "用户名")
		w.Type(text)
		w.click("保存")
		w.until(func() bool { return w.HasText("已保存") })
	}
	v.answer("account", dict{"id": "2", "name": "后来的人"})
	save("another")
	w.until(func() bool { a := w.plugins.Account("src.one"); return a != nil && a.Name == "后来的人" })
	w.clickLast("设置")
	w.until(func() bool { return w.HasText("后来的人") })
	w.click("取消")

	v.fail("account", "密钥不对")
	save("x")
	w.until(func() bool { return w.plugins.Account("src.one") == nil })

	before := v.times("account")
	w.clickLast("设置")
	w.click("保存") // with nothing changed
	w.settle()
	if v.times("account") != before {
		t.Error("the account was asked for though nothing changed")
	}
}

// The library is read again as the window comes to the front, at most every
// half a minute, with the playlists, and only while it shows.
func TestLibraryFollowsAsTheWindowComesToTheFront(t *testing.T) {
	v := newService(t)
	mine := func(names ...string) {
		var list []dict
		for _, n := range names {
			list = append(list, dict{"id": n, "name": n, "mine": true})
		}
		v.answer("playlists", list)
	}
	mine("旧歌单")
	v.answer("liked", dict{"tracks": []dict{}, "more": false})
	w := openSources(t)
	now := time.Now()
	var mu sync.Mutex
	w.content.Data.Now = func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	later := func(d time.Duration) { mu.Lock(); now = now.Add(d); mu.Unlock() }
	w.addSource("src.one", v.plugin("liked", "playlists", "search"), toItself)
	w.plugins.SetSource("src.one")
	w.step(300 * time.Millisecond)
	w.library(navigation.Playlists)
	w.until(func() bool { return w.HasText("旧歌单") })
	front := func() {
		w.SetWindowActive(false)
		w.step(time.Second)
		w.SetWindowActive(true)
		w.settle()
	}

	mine("旧歌单", "新歌单")
	front()
	if w.HasText("新歌单") {
		t.Error("read again within half a minute")
	}
	later(31 * time.Second)
	front()
	if !w.HasText("新歌单") {
		t.Errorf("the library in front shows %q", w.Texts())
	}

	// A failure behind what shows changes nothing.
	later(31 * time.Second)
	v.fail("playlists", "断网了")
	front()
	if !w.HasText("新歌单") || w.HasText("断网了") {
		t.Errorf("after a failure the library shows %q", w.Texts())
	}

	w.app.Navigation.Go(navigation.Route{Page: navigation.Search})
	later(31 * time.Second)
	n := v.times("playlists")
	front()
	if v.times("playlists") != n {
		t.Error("read again behind another page")
	}
}

// What a source says went wrong is what shows, for all that changes
// something there; without a word the app says what failed.
func TestWhyASourceDidNotChange(t *testing.T) {
	v := newService(t)
	track := dict{"id": "t1", "name": "线上的歌", "duration": 1000, "artists": []dict{{"id": "ar1", "name": "歌手甲"}}}
	v.answer("playlists", []dict{{"id": "p1", "name": "我的歌单", "mine": true}})
	v.answer("playlist", dict{"id": "p1", "name": "我的歌单", "mine": true, "tracks": []dict{track}})
	v.answer("artist", dict{"artist": dict{"id": "ar1", "name": "歌手甲"}, "tracks": []dict{track}})
	w := openSources(t)
	w.addSource("src.one", v.plugin("playlists", "playlist", "artist", "like", "addToPlaylist", "removeFromPlaylist",
		"renamePlaylist", "deletePlaylist", "followedArtists", "followArtist", "search"), toItself)
	w.plugins.SetSource("src.one")
	w.step(300 * time.Millisecond)
	nav := w.app.Navigation
	nav.Go(navigation.Route{Page: navigation.Playlist, ID: "p1", Source: "src.one"})
	w.until(func() bool { return w.HasText("线上的歌") })

	row := func(item string) func() {
		return func() {
			w.rightClick("线上的歌")
			w.choose(item)
		}
	}
	page := func(item string) func() {
		return func() {
			w.click("更多")
			w.choose(item)
		}
	}
	for _, c := range []struct {
		op, fallback string
		do           func()
	}{
		{"like", "没能", row("喜欢")},
		{"removeFromPlaylist", "没能", row("从歌单中删除")},
		{"addToPlaylist", "没能", func() {
			w.app.Navigation.Go(navigation.Route{Page: navigation.Artist, ID: "ar1", Source: "src.one"})
			w.until(func() bool { return w.HasText("线上的歌") && !w.HasText("我的歌单") })
			w.rightClick("线上的歌")
			w.choose("添加到歌单")
			w.until(func() bool { return slices.Contains(w.menu(), "我的歌单") })
			w.choose("我的歌单")
			nav.Back()
			w.step(300 * time.Millisecond)
		}},
		{"renamePlaylist", "没能", func() { page("重命名歌单")(); w.Type("新名"); w.click("确定") }},
		{"deletePlaylist", "没能", func() { page("删除歌单")(); w.click("删除歌单") }},
		{"followArtist", "没能", func() {
			nav.Go(navigation.Route{Page: navigation.Artist, ID: "ar1", Source: "src.one"})
			w.until(func() bool { return w.HasText("关注") })
			w.click("关注")
		}},
	} {
		t.Run(c.op, func(t *testing.T) {
			for _, why := range []string{"没有登录：" + c.op, ""} {
				v.fail(c.op, why)
				n := v.times(c.op)
				c.do()
				w.until(func() bool { return v.times(c.op) > n })
				want := why
				if why == "" {
					want = c.fallback
				}
				w.until(func() bool { return w.HasText(want) })
				w.step(3 * time.Second)
			}
		})
	}
}

// A song of another source than the one in use can be put in a playlist of
// its own, read as the menu opens, which tells when it can't be.
func TestPlaylistsOfAnotherSourceInTheMenu(t *testing.T) {
	v := newService(t)
	v.answer("playlists", []dict{{"id": "p1", "name": "那边的歌单", "mine": true}, {"id": "p2", "name": "别人的歌单"}})
	hold := make(chan struct{})
	v.hold["playlists"] = hold
	w := openSources(t)
	w.addSource("src.one", v.plugin("playlists", "addToPlaylist", "createPlaylist", "search"), toItself)
	w.playback.PlayInOrder(playback.Songs{Tracks: []*model.Track{{Source: "src.one", ID: "t1", Title: "那边的歌"}}})
	w.app.Navigation.Back()
	w.step(time.Second)

	w.rightClick("那边的歌")
	w.choose("添加到歌单")
	if !slices.Contains(w.menu(), "正在加载…") {
		t.Errorf("while the playlists are read the menu shows %q", w.menu())
	}
	close(hold)
	w.until(func() bool { return slices.Contains(w.menu(), "那边的歌单") })
	if m := w.menu(); slices.Contains(m, "别人的歌单") || !slices.Contains(m, "新建歌单") {
		t.Errorf("the menu shows %q", m)
	}
	w.step(0) // laid out with them
	w.choose("那边的歌单")
	w.until(func() bool { return v.times("addToPlaylist") == 1 })
	if got := v.of("addToPlaylist")[0]; !strings.Contains(got, "p1") || !strings.Contains(got, "t1") {
		t.Errorf("the source was told %s", got)
	}
	w.until(func() bool { return w.HasText("那边的歌单") })

	v.fail("playlists", "断网了")
	w.step(3 * time.Second)
	w.rightClick("那边的歌")
	w.choose("添加到歌单")
	w.until(func() bool { return slices.Contains(w.menu(), "没能加载") })
}

// The player can show a source's likes even when it cannot change them.
func TestNowPlayingHeartOnAReadOnlySource(t *testing.T) {
	for _, liked := range []bool{false, true} {
		t.Run(fmt.Sprint(liked), func(t *testing.T) {
			v := newService(t)
			v.answer("isLiked", dict{"t1": liked})
			w := openSources(t)
			w.addSource("src.readonly", v.plugin("isLiked", "search"), toItself)
			song := &model.Track{Source: "src.readonly", ID: "t1", Title: "那边的歌"}
			w.playback.PlayInOrder(playback.Songs{Tracks: []*model.Track{song}})
			w.until(func() bool { return v.times("isLiked") > 0 && w.likes.Has(song.Key()) == liked })
			w.ClickAt(w.middle("打开正在播放"))
			w.step(time.Second)
			label := "喜欢"
			if liked {
				label = "取消喜欢"
			}
			w.click(label)
			w.until(func() bool { return w.HasText("此音源不支持更改歌曲的喜欢状态") })
			w.wants(label, true)
			if w.likes.Has(song.Key()) != liked || v.times("like") != 0 {
				t.Fatal("read-only heart changed")
			}
		})
	}
}

// A like on its way is not sent again, however often it is clicked.
func TestLikesAreSentOneAtATime(t *testing.T) {
	v := newService(t)
	hold := make(chan struct{})
	v.hold["like"] = hold
	w := openSources(t)
	w.addSource("src.one", v.plugin("like", "search"), toItself)
	song := &model.Track{Source: "src.one", ID: "t1", Title: "那边的歌"}
	w.playback.PlayInOrder(playback.Songs{Tracks: []*model.Track{song}})
	w.step(time.Second)
	heart := func() ui.Point {
		for _, a := range w.AccessAll() {
			if (a.Name == "喜欢" || a.Name == "取消喜欢") && !a.Offscreen && a.Bounds.Y > height-100 {
				return ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2}
			}
		}
		t.Fatal("no heart on the player bar")
		return ui.Point{}
	}
	click := func() {
		w.ClickAt(heart())
		w.step(50 * time.Millisecond)
	}
	for range 3 {
		click()
	}
	w.settle()
	if n := v.times("like"); n != 1 || !w.likes.Has(song.Key()) {
		t.Errorf("sent %d times, liked: %v", n, w.likes.Has(song.Key()))
	}
	v.fail("like", "先登录")
	close(hold)
	w.until(func() bool { return w.HasText("先登录") && !w.likes.Has(song.Key()) })
	v.answer("like", nil)
	click()
	w.until(func() bool { return v.times("like") == 2 })
	w.settle()
	if !w.likes.Has(song.Key()) {
		t.Error("a like that came through was taken back")
	}
}

// Coverflow tells why it could not be read, and reads it again if asked.
func TestCoverflowCanBeTriedAgain(t *testing.T) {
	v := newService(t)
	v.fail("savedAlbums", "服务器在休息")
	w := openSources(t)
	w.addSource("src.one", v.plugin("savedAlbums", "search"), toItself)
	w.plugins.SetSource("src.one")
	w.step(300 * time.Millisecond)
	w.step(time.Second)
	w.app.Navigation.Go(navigation.Route{Page: navigation.Coverflow, Tab: navigation.Albums})
	w.until(func() bool {
		return w.HasText("加载失败") && w.HasText("服务器在休息") && w.HasText("重试")
	})
	v.answer("savedAlbums", dict{"albums": []dict{{"id": "a", "name": "终于有了"}}, "more": false})
	w.click("重试")
	w.until(func() bool { return w.HasText("终于有了") && !w.HasText("重试") })
}

// A source that fails is left alone for a while behind what is kept of a
// page, longer each time, unless there is nothing kept or the user asks.
func TestASourceThatFailsIsLeftAlone(t *testing.T) {
	v := newService(t)
	v.answer("home", dict{"sections": []dict{{"title": "存下的首页", "albums": []dict{{"id": "a", "name": "专辑"}}}}})
	w := openSources(t)
	now := time.Now()
	var mu sync.Mutex
	w.content.Data.Now = func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	w.addSource("src.one", v.plugin("home", "album", "search"), toItself)
	w.plugins.SetSource("src.one")
	w.step(300 * time.Millisecond)
	nav := w.app.Navigation
	again := func(after time.Duration) int {
		mu.Lock()
		now = now.Add(after)
		mu.Unlock()
		n := v.times("home")
		nav.Go(navigation.Route{Page: navigation.Search})
		w.step(time.Second)
		nav.Go(navigation.Route{Page: navigation.Home})
		w.settle()
		return v.times("home") - n
	}
	nav.Go(navigation.Route{Page: navigation.Home})
	w.until(func() bool { return w.HasText("存下的首页") })
	v.fail("home", "断网了")
	for i, c := range []struct {
		after time.Duration
		asks  int
	}{{time.Minute, 0}, {10 * time.Minute, 1}, {time.Second, 0}, {5 * time.Second, 1}, {6 * time.Second, 0}, {5 * time.Second, 1}} {
		if n := again(c.after); n != c.asks {
			t.Errorf("step %d: asked %d times, want %d", i, n, c.asks)
		}
		if !w.HasText("存下的首页") {
			t.Errorf("step %d: the page kept is gone: %q", i, w.Texts())
		}
	}

	// Nothing is kept of an album: opened again, it is asked for again.
	v.fail("album", "断网了")
	for range 2 {
		nav.Go(navigation.Route{Page: navigation.Album, ID: "a", Source: "src.one"})
		w.until(func() bool { return w.HasText("断网了") })
		nav.Back()
		w.step(time.Second)
	}
	if n := v.times("album"); n != 2 {
		t.Errorf("the album was asked for %d times", n)
	}
}
