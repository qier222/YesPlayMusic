package shell_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// shop is a source with an account, whose ops tell in the name of "asked"
// what they were asked.
const shop = `
const artist = { id: "ar", name: "歌手甲" };
const song = (id, name, more) => ({ id, name, duration: 1000, artists: [artist], album: { id: "al", name: "专辑甲" }, ...more });
const album = { id: "al", name: "专辑甲", artists: [{ id: "ar2", name: "歌手乙" }] };
const found = { id: "pl", name: "别人的歌单", owner: "乙", trackCount: 2 };
const own = { id: "mine", name: "自己的歌单", mine: true, trackCount: 2 };
let fail = false, saved = [];
const long = "很长的介绍。".repeat(60);
export function home() {
  return { sections: [{ title: "推荐", style: "grid", playlists: [found], albums: [album], artists: [artist] }] };
}
export function search({ kind }) {
  if (kind === "tracks") return { tracks: [song("s1", "搜到的歌")] };
  if (kind === "albums") return { albums: [album] };
  if (kind === "artists") return { artists: [artist] };
  return { playlists: [found] };
}
let asked = 0, askedAlbum = 0;
export function album_({ id }) { if (id === "later" && askedAlbum++ < 1) throw new Error("还没好"); return { album, tracks: [song("a1", "专辑第一首"), song("a2", "专辑第二首")] }; }
export { album_ as album };
export function artist_({ id }) { return { artist, tracks: [song("t1", "歌手热门")], albums: [album] }; }
export { artist_ as artist };
export function playlists() { return [own, ...saved]; }
export function playlist({ id }) {
  if (id === "gone") throw new Error("歌单不见了");
  if (id === "later" && asked++ < 1) throw new Error("还没好");
  const pl = id === "mine" ? own : { ...found, description: long, tags: [{ name: "摇滚", count: 12 }], saved: saved.length > 0 };
  return { ...pl, tracks: [song("p1", "歌单第一首"), song("p2", "歌单第二首")] };
}
export function savePlaylist({ on }) { if (fail) throw new Error("存不了"); saved = on ? [{ ...found, saved: true }] : []; fail = !on; }
export function saveAlbum() {}
export function followedArtists() { return []; }
export function followArtist() { throw new Error("不让关注"); }
export function renamePlaylist() {}
export function deletePlaylist() {}
export function signIn() { return { id: "u", name: "用户" }; }
export function signOut() {}
export function account() { return { id: "u", name: "用户" }; }
export function profile() {
  return { name: "用户名", signature: "签名", badges: ["VIP"], facts: [{ label: "关注", value: "12" }],
    stats: [{ label: "歌单", value: 1234, unit: "个", link: "playlists" }, { label: "听过", value: 7, unit: "首" }, { label: "第三个", value: 3 }],
    topArtists: [{ artist, plays: 2345 }],
    topTracks: { title: "最近常听", tracks: [{ ...song("x", "没有版权"), unavailable: true, plays: 9 }, { ...song("y", "常听的歌"), plays: 8 }] },
    playlists: [own] };
}
`

// doubleClick clicks what is labeled so twice: the window counts the clicks of
// each element by itself, so the first has to land on it too.
func (w *window) doubleClick(label string) {
	w.t.Helper()
	at := w.middle(label)
	w.ClickCount(at, 1)
	w.ClickCount(at, 2)
}

func (w *window) rightClick(label string) []string {
	w.t.Helper()
	if err := w.RightClick(label); err != nil {
		w.t.Fatal(err)
	}
	w.step(300 * time.Millisecond)
	return w.menu()
}

func (w *window) waitFor(text string) {
	w.t.Helper()
	w.until(func() bool { return w.HasText(text) })
}

func (w *window) home() {
	w.app.Navigation.Go(navigation.Route{Page: navigation.Home})
	w.waitFor("别人的歌单")
	w.step(time.Second)
}

// What an online page shows plays from its card, whose songs the app does not
// have yet.
func TestMenusOfOnlineCards(t *testing.T) {
	w := withSource(t, shop)
	w.home()
	for _, c := range []struct {
		card string
		menu []string
		song string
	}{
		{"专辑甲", []string{"播放", "随机播放", "收藏专辑", "查看艺人"}, "专辑第一首"},
		{"歌手甲", []string{"播放", "随机播放", "查看艺人"}, "歌手热门"},
		{"别人的歌单", []string{"播放", "随机播放", "收藏歌单"}, "歌单第一首"},
	} {
		if got := w.rightClick(c.card); !slices.Equal(got, c.menu) {
			t.Errorf("the menu of %s is %q, want %q", c.card, got, c.menu)
		}
		w.choose("播放")
		w.until(func() bool { return w.playingTitle() == c.song })
	}
	// An album saved from its card is saved on its page.
	w.rightClick("专辑甲")
	w.choose("收藏专辑")
	w.waitFor("已收藏「专辑甲」")
	if got := w.rightClick("专辑甲"); !slices.Contains(got, "取消收藏") {
		t.Errorf("the menu is %q", got)
	}
}

func TestSaveSomeonesPlaylist(t *testing.T) {
	w := withSource(t, shop)
	w.playlists.Reset()
	w.until(func() bool { return len(w.playlists.List().Peek()) == 1 })
	w.app.Navigation.Go(navigation.Route{Page: navigation.Playlist, ID: "pl", Source: "test.source"})
	w.waitFor("歌单第一首")
	w.step(time.Second)
	w.click("收藏歌单")
	w.waitFor("已收藏「别人的歌单」")
	if l := w.playlists.List().Peek(); len(l) != 2 || l[0].ID != "pl" {
		t.Errorf("the library has %+v", l)
	}
	w.click("取消收藏")
	w.until(func() bool { return len(w.playlists.List().Peek()) == 1 })
	w.step(time.Second)
	// This time the source fails: its reason shows, and the heart goes back.
	w.click("收藏歌单")
	w.waitFor("存不了")
	if _, on := w.shown("收藏歌单"); !on || len(w.playlists.List().Peek()) != 1 {
		t.Error("the heart stayed on")
	}
}

func TestPlaylistDescriptionAndTags(t *testing.T) {
	w := withSource(t, shop)
	w.app.Navigation.Go(navigation.Route{Page: navigation.Playlist, ID: "pl", Source: "test.source"})
	w.waitFor("摇滚")
	w.step(time.Second)
	w.click("摇滚")
	w.waitFor("「摇滚」有 12 首")
	shown := func() int {
		return strings.Count(strings.Join(w.Texts(), "\n"), strings.Repeat("很长的介绍。", 60))
	}
	if n := shown(); n != 1 {
		t.Fatalf("the description shows %d times", n)
	}
	w.click("查看全文")
	if n := shown(); n != 2 {
		t.Errorf("the dialog does not show it: %q", w.Texts())
	}
	w.click("关闭")
	if n := shown(); n != 1 {
		t.Error("the dialog does not close")
	}
}

func TestPlaylistThatCannotBeRead(t *testing.T) {
	w := withSource(t, shop)
	w.app.Navigation.Go(navigation.Route{Page: navigation.Playlist, ID: "gone", Source: "test.source"})
	w.waitFor("歌单不见了")
}

func TestPagesThatFailedAreReadAgain(t *testing.T) {
	w := withSource(t, shop)
	for _, p := range []struct {
		to   navigation.Route
		text string
	}{
		{navigation.Route{Page: navigation.Playlist, ID: "later", Source: "test.source"}, "歌单第一首"},
		{navigation.Route{Page: navigation.Album, ID: "later", Source: "test.source"}, "专辑第一首"},
	} {
		w.app.Navigation.Go(p.to)
		w.waitFor("还没好")
		w.step(time.Second)
		w.click("重试")
		w.waitFor(p.text)
		w.step(time.Second)
		w.wants("重试", false)
	}
}

func TestProfile(t *testing.T) {
	w := withSource(t, shop)
	w.click("音乐来源")
	w.click("个人主页")
	w.waitFor("用户名")
	w.step(time.Second)
	for _, text := range []string{"签名", "VIP", "12", "1,234", "2,345 次", "最近常听", "没有版权", "自己的歌单"} {
		if !w.HasText(text) {
			t.Errorf("no %q in %q", text, w.Texts())
		}
	}
	w.doubleClick("常听的歌")
	w.until(func() bool { return w.playingTitle() == "常听的歌" })
	if got := w.rightClick("自己的歌单"); !slices.Equal(got, []string{"播放", "随机播放", "重命名歌单", "删除歌单"}) {
		t.Errorf("the menu of a playlist is %q", got)
	}
	w.Key(0, ui.KeyEscape)
	w.step(300 * time.Millisecond)
	w.click("听过") // goes nowhere
	if r := w.app.Navigation.Route().Peek(); r.Page != navigation.Profile {
		t.Errorf("went to %+v", r)
	}
	w.click("歌单")
	if r := w.app.Navigation.Route().Peek(); r.Page != navigation.Library || r.Tab != navigation.Playlists {
		t.Errorf("the number of playlists went to %+v", r)
	}
	w.app.Navigation.Back()
	w.step(time.Second)
	w.click("更多")
	w.choose("退出登录")
	w.click("退出登录")
	w.until(func() bool { return w.app.Navigation.Route().Peek().Page != navigation.Profile })
}

func TestProfileWithoutOne(t *testing.T) {
	w := open(t)
	w.app.Navigation.Go(navigation.Route{Page: navigation.Profile})
	w.step(time.Second)
	if _, ok := w.shown("管理音乐源"); !ok {
		t.Errorf("shows %q", w.Texts())
	}
	w.click("管理音乐源")
	if r := w.app.Navigation.Route().Peek(); r.Page != navigation.Settings {
		t.Errorf("went to %+v", r)
	}
}

func TestRecentResults(t *testing.T) {
	w := withSource(t, shop)
	w.app.Navigation.Go(navigation.Route{Page: navigation.Search})
	w.step(time.Second)
	w.Type("甲")
	w.waitFor("搜到的歌")
	w.step(time.Second)
	w.doubleClick("搜到的歌")
	w.until(func() bool { return w.playingTitle() == "搜到的歌" })
	w.click("别人的歌单")
	w.waitFor("歌单第一首")
	if len(w.hits) != 2 || w.hits[0].Kind != "playlist" || w.hits[1].Track == nil || !slices.Equal(w.queries, []string{"甲"}) {
		t.Fatalf("remembers %q and %+v", w.queries, w.hits)
	}
	w.app.Navigation.Back()
	w.step(time.Second)
	w.click("清除")
	w.waitFor("最近搜索结果")
	// One forgotten leaves the other.
	w.MoveTo(w.middle("别人的歌单"))
	w.step(300 * time.Millisecond)
	w.click("从记录里删掉")
	if len(w.hits) != 1 || w.HasText("别人的歌单") {
		t.Errorf("remembers %+v", w.hits)
	}
	w.playback.Toggle()
	w.click("搜到的歌")
	if !w.playback.Playing().Peek() || w.playingTitle() != "搜到的歌" {
		t.Errorf("plays %q", w.playingTitle())
	}
	if got := w.rightClick("搜到的歌"); !slices.Contains(got, "下一首播放") {
		t.Errorf("the menu is %q", got)
	}
}

func TestLatestRelease(t *testing.T) {
	w := withSource(t, strings.Replace(shop, "const album = {", `const album = { kind: "ep", released: "2024-05-03", trackCount: 2,`, 1))
	w.app.Navigation.Go(navigation.Route{Page: navigation.Artist, ID: "ar", Source: "test.source"})
	w.waitFor("EP")
	w.step(time.Second)
	for _, text := range []string{"2024 年 5 月 3 日", "2 首"} {
		if !w.HasText(text) {
			t.Errorf("no %q in %q", text, w.Texts())
		}
	}
	card, ok := w.Find("专辑甲")
	if !ok {
		t.Fatal("no latest release")
	}
	w.ClickAt(ui.Point{X: card.X + card.W - 22 - 28, Y: card.Y + card.H - 22 - 28})
	w.until(func() bool { return w.playingTitle() == "专辑第一首" })
}

func TestStorageBeforeItIsMeasured(t *testing.T) {
	w := openWith(t, nil, func(app *shell.App) { app.Caches.Sizes = func(func(model.CacheSizes)) {} })
	w.click("设置")
	if !w.HasText("—") {
		t.Errorf("shows %q", w.Texts())
	}
}
