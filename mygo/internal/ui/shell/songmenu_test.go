package shell_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

const likeness = `
const song = (id) => ({ id, name: "歌 " + id, duration: 1000, artists: [{ id: "ar", name: "歌手" }], album: { id: "al", name: "专辑" } });
export function similar() { return [song("s1"), song("s2")]; }
export function like() {}
export function search() { return { tracks: [] }; }
export function album({ id }) { return { album: { id, name: "专辑页" }, tracks: [song("t1")] }; }
export function artist({ id }) { return { artist: { id, name: "歌手页" } }; }
`

// The song on the player bar, the large cover, what plays next and songs like
// the one playing have the menu their rows have elsewhere.
func TestSongsOutsideThePagesHaveTheirMenu(t *testing.T) {
	w := withSource(t, likeness)
	song := func(id, title string) *model.Track {
		return &model.Track{ID: id, Source: "test.source", Title: title, Duration: time.Second,
			Artists: []model.ArtistRef{{ID: "ar", Name: "歌手"}}, Album: model.AlbumRef{ID: "al", Name: "专辑"}}
	}
	w.playback.PlayTrack(song("1", "第一首"))
	w.playback.Enqueue(song("2", "第二首"))
	w.playback.Enqueue(song("3", "第三首"))
	w.step(time.Second)

	want := []string{"播放", "下一首播放", "加入播放队列", "喜欢", "查看专辑", "查看艺人", "播放相似歌曲"}
	check := func(what string, at ui.Point) {
		t.Helper()
		w.RightClickAt(at)
		w.step(300 * time.Millisecond)
		if got := w.menu(); !slices.Equal(got, want) {
			t.Errorf("the menu of %s is %q, want %q", what, got, want)
		}
	}
	closeMenu := func() { w.Key(0, ui.KeyEscape); w.step(300 * time.Millisecond) }

	check("the song on the player bar", w.middle("打开正在播放"))
	closeMenu()

	w.app.Navigation.OpenNowPlaying(navigation.Queue)
	w.step(time.Second)
	check("the large cover", ui.Point{X: width * 0.8, Y: height / 2})
	closeMenu()
	if !w.covered() {
		t.Fatal("Escape closed Now Playing and not only the menu")
	}

	check("a song that plays next", w.middle("第三首"))
	w.choose("播放")
	w.step(time.Second)
	if got := w.playingTitle(); got != "第三首" {
		t.Errorf("plays %q", got)
	}

	w.app.Navigation.OpenNowPlaying(navigation.Similar)
	w.waitFor("歌 s2")
	w.step(time.Second)
	check("a song like it", w.middle("歌 s2"))
	w.choose("查看专辑")
	w.waitFor("专辑页")
	w.step(time.Second)
	if w.covered() {
		t.Error("Now Playing still covers the album")
	}
}

func TestSecondaryClickOpensTheSources(t *testing.T) {
	w := withSource(t, likeness)
	w.app.Navigation.Go(navigation.Route{Page: navigation.Library})
	w.step(time.Second)
	w.RightClickAt(w.middle("音乐来源"))
	w.step(300 * time.Millisecond)
	w.wants("管理插件", true)
}

func TestNowPlayingMoreHasTheSongsMenuBeforeSleep(t *testing.T) {
	w := withSource(t, likeness+`
export function trackMenu() { return { items: [{ id: "custom", title: "Source action" }], hide: ["queue"] }; }
export function playlists() { return [{ id: "mine", name: "My playlist", mine: true }]; }
export function createPlaylist() {}
export function addToPlaylist({ id, trackIds }) {
  if (id !== "mine" || trackIds.join() !== "first") throw new Error("wrong track or playlist");
}
`)
	song := func(id string) *model.Track { return &model.Track{ID: id, Title: id, Source: "test.source"} }
	w.playback.PlayTrack(song("first"))
	w.playback.Enqueue(song("second"))
	w.app.Navigation.OpenNowPlaying(navigation.Queue)
	w.step(time.Second)

	// Compare the actual menu order, including separators and plugin overrides.
	rows := func() []string {
		var out []string
		for _, a := range w.AccessAll() {
			switch a.Role {
			case ui.RoleMenuItem:
				out = append(out, a.Name)
			case ui.RoleSeparator:
				out = append(out, "|")
			}
		}
		return out
	}
	w.RightClickAt(ui.Point{X: width * 0.8, Y: height / 2})
	w.waitFor("Source action")
	want := append(rows(), "|", "睡眠定时")
	w.Key(0, ui.KeyEscape)
	w.step(300 * time.Millisecond)
	w.click("更多")
	w.waitFor("Source action")
	if got := rows(); !slices.Equal(got, want) {
		t.Fatalf("More menu = %q, want %q", got, want)
	}
	// An automatic track change must not retarget an already open menu.
	w.playback.Next()
	w.step(time.Second)
	if got := w.playingTitle(); got != "second" {
		t.Fatalf("now playing %q", got)
	}
	w.choose("添加到歌单")
	w.waitFor("My playlist")
	w.choose("My playlist")
	w.waitFor("已添加到「My playlist」")
	if !w.covered() {
		t.Error("adding the song closed Now Playing")
	}
}
