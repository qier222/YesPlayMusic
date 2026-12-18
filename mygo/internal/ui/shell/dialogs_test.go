package shell_test

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/plugins"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
)

// ticked are the items of the menu that shows with a tick at their end.
func (w *window) ticked() []string {
	var out []string
	w.step(300 * time.Millisecond)
	img := w.Image()
	scale := float32(img.Bounds().Dy()) / height
	_, items := w.choices()
	for _, it := range items {
		name, r := it.Name, it.Bounds
		purple := false
		for x := r.X + r.W - 26; x < r.X+r.W-10; x++ {
			for y := r.Y + r.H/2 - 8; y < r.Y+r.H/2+8; y++ {
				red, green, blue, _ := img.At(int(x*scale), int(y*scale)).RGBA()
				purple = purple || blue>>8 > 150 && blue>>8 > green>>8+30 && red>>8 > 100
			}
		}
		if purple {
			out = append(out, name)
		}
	}
	return out
}

// Escape ends a sign-in that shows its code, though nothing was clicked since
// the menu it was begun from.
func TestEscapeEndsASignInWithACode(t *testing.T) {
	w := openSources(t)
	w.addSource("src.one", `
export async function account() { return null; }
export function signIn() { host.signInPrompt({ text: "请用手机扫码", qr: "https://example.invalid" }); return new Promise(() => {}); }
export function search() { return { tracks: [] }; }`)
	w.until(func() bool {
		return slices.ContainsFunc(w.plugins.Cards(), func(c plugins.Card) bool { return c.ID == "src.one" && c.CanSignIn })
	})
	w.step(300 * time.Millisecond)
	w.pluginMenu()
	w.choose("登录账号")
	w.until(func() bool { return w.HasText("请用手机扫码") })
	w.step(300 * time.Millisecond)
	// Beside the card nothing happens.
	w.ClickAt(ui.Point{X: 20, Y: 20})
	w.step(300 * time.Millisecond)
	if !w.HasText("请用手机扫码") {
		t.Fatal("a click beside the code ended the sign-in")
	}
	w.Key(0, ui.KeyEscape)
	w.step(300 * time.Millisecond)
	if w.HasText("请用手机扫码") || w.plugins.SigningIn("src.one") {
		t.Error("Escape left the sign-in on")
	}
}

// The menus of the settings tick what is chosen, also while it was never set.
func TestSettingsMenusTickWhatIsChosen(t *testing.T) {
	w := open(t)
	w.click("设置")
	w.click("通用")
	at := func(value string) {
		t.Helper()
		w.click(value)
		if got := w.ticked(); !slices.Equal(got, []string{value}) {
			t.Errorf("with %q chosen are ticked %q", value, got)
		}
		w.Key(0, ui.KeyEscape)
		w.step(300 * time.Millisecond)
	}
	at(l10n.GainModeSmart())
	at(l10n.EqPresetFlat())
}

// The folders begin at the left, beside their icons.
func TestFoldersOfTheLocalMusicLineUp(t *testing.T) {
	w := openPlugins(t)
	w.app.Library.AddFolder("/a")
	w.app.Library.AddFolder("/a much longer folder")
	w.step(300 * time.Millisecond)
	w.clickNth("设置", 0)
	w.MoveTo(ui.Point{})
	w.step(300 * time.Millisecond)
	img := w.Image()
	scale := float32(img.Bounds().Dy()) / height
	var at []int // where the path in each button begins
	for _, a := range w.AccessAll() {
		if a.Role != ui.RoleButton || a.Name != l10n.SourceOpenInFileManager() {
			continue
		}
		r := image.Rect(int(a.Bounds.X*scale), int(a.Bounds.Y*scale), int((a.Bounds.X+a.Bounds.W)*scale), int((a.Bounds.Y+a.Bounds.H)*scale))
		at = append(at, func() int {
			for x := r.Min.X; x < r.Max.X; x++ {
				for y := r.Min.Y; y < r.Max.Y; y++ {
					if red, _, _, _ := img.At(x, y).RGBA(); red>>8 > 120 {
						return x
					}
				}
			}
			return -1
		}())
	}
	if len(at) != 2 || at[0] < 0 || at[0] != at[1] {
		t.Errorf("the folders begin at %v", at)
	}
}

// A plugin that can't be read says why in the language of the app.
func TestWhyAPluginIsBrokenIsTranslated(t *testing.T) {
	w := openPlugins(t)
	w.addSource("src.one", `export function search() { return { tracks: [] }; }`)
	if err := os.WriteFile(filepath.Join(w.plugins.Plugin("src.one").Dir(), "plugin.json"), []byte(`{"id":"src.one","version":"1.0.0"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	w.click("重新加载")
	w.until(func() bool { return w.plugins.Plugin("src.one") == nil })
	w.step(300 * time.Millisecond)
	if !w.HasText("src.one：缺少 name") {
		t.Errorf("not in the language of the app: %q", w.Texts())
	}
}

// A port in use is told in the language of the app.
func TestAPortInUseIsTranslated(t *testing.T) {
	w := openMCP(t)
	w.click("启用本地 MCP 服务")
	w.mcp.err = fmt.Errorf("listen tcp 127.0.0.1:18888: bind: %w", os.NewSyscallError("bind", syscall.EADDRINUSE))
	w.mcp.svc.Changed()
	w.step(0)
	if w.HasText("listen tcp") || !w.HasText("端口 18888 启动失败：") {
		t.Errorf("shows %q", w.Texts())
	}
}

// A row keeps the look of the pointer over it while its menu shows.
func TestARowStaysLitUnderItsMenu(t *testing.T) {
	w := open(t)
	w.library(navigation.Songs)
	title := w.app.Library.Tracks().Peek()[0].Title
	row, ok := w.shown(title)
	if !ok {
		t.Fatalf("no %q: %q", title, w.Texts())
	}
	end := ui.Point{X: 1000, Y: row.Y + row.H/2}
	w.MoveTo(ui.Point{})
	w.wait(400 * time.Millisecond)
	rest, _, _ := w.pixel(end)
	w.rightClick(title)
	w.MoveTo(ui.Point{X: 20, Y: 20})
	w.wait(400 * time.Millisecond)
	if lit, _, _ := w.pixel(end); lit <= rest {
		t.Errorf("the row is %d under its menu, as at rest", lit)
	}
	w.Key(0, ui.KeyEscape)
	w.wait(400 * time.Millisecond)
	if after, _, _ := w.pixel(end); after != rest {
		t.Errorf("the row is %d after its menu, not %d", after, rest)
	}
}

// An album of a source shows its songs without those that can't be played,
// and its copyright.
func TestAnAlbumLeavesOutWhatCannotPlay(t *testing.T) {
	w := withSource(t, `
export function album({ id }) { return { album: { id, name: "专辑页", copyright: "2024 某厂牌" },
  tracks: [{ id: "a", name: "能放的", duration: 1000 }, { id: "b", name: "放不了的", duration: 1000, unavailable: true }] }; }
export function search() { return { tracks: [] }; }`)
	w.app.Navigation.Go(navigation.Route{Page: navigation.Album, ID: "x", Source: "test.source"})
	w.waitFor("能放的")
	if w.HasText("放不了的") {
		t.Error("a song that can't be played is in the list")
	}
	if !w.HasText("2024 某厂牌") {
		t.Errorf("no copyright: %q", w.Texts())
	}
}

const talk = `
export function search() { return { tracks: [] }; }
let asked = 0;
export function comments({ offset }) {
  asked++;
  return { total: 2, more: false, comments: offset ? [] : [
    { id: "1", user: { name: "甲" }, text: "短" },
    { id: "2", user: { name: "乙" }, text: "很长的一条评论，".repeat(20) + "最后", time: 1 }] };
}
export function similar() { return [{ id: "a", name: "能放的", duration: 1000 }, { id: "b", name: "放不了的", duration: 1000, unavailable: true }]; }
`

// openSong plays a song of the source and opens a tab of Now Playing.
func (w *window) openSong(tab navigation.Tab) {
	w.playback.PlayInOrder(playback.Songs{Tracks: []*model.Track{{Source: "test.source", ID: "t", Title: "在放的", Duration: time.Minute}}})
	w.app.Navigation.OpenNowPlaying(tab)
	w.step(time.Second)
}

// A long comment goes on over more lines.
func TestALongCommentWraps(t *testing.T) {
	w := withSource(t, talk)
	w.openSong(navigation.Comments)
	w.waitFor("短")
	short, _ := w.shown("短")
	var long ui.Rect
	for _, s := range w.Texts() {
		if strings.HasPrefix(s, "很长的一条评论") {
			long, _ = w.shown(s)
		}
	}
	if long.H < 3*short.H {
		t.Errorf("the long comment is %v high, the short one %v", long.H, short.H)
	}
}

func TestSimilarSongsLeaveOutWhatCannotPlay(t *testing.T) {
	w := withSource(t, talk)
	w.openSong(navigation.Similar)
	w.waitFor("能放的")
	if w.HasText("放不了的") {
		t.Error("a song that can't be played is among the similar ones")
	}
}

// find searches for what a source has.
func (w *window) find(q string) {
	w.app.Navigation.Go(navigation.Route{Page: navigation.Search})
	w.step(500 * time.Millisecond)
	w.Type(q)
	w.Key(0, ui.KeyEnter)
	w.step(time.Second)
}

// What a source finds shows, though it fails to look for some kinds.
func TestASearchThatFailsInPartShowsTheRest(t *testing.T) {
	w := withSource(t, `
export function album() { return null; }
export function search({ kind }) {
  if (kind === "tracks") return { tracks: [], more: false, total: 0 };
  throw new Error("查不了");
}`)
	w.find("词")
	w.waitFor(l10n.SearchNoResults("词"))
	if w.HasText("查不了") {
		t.Error("the search shows as failed")
	}
}

// The log of a plugin is in a dialog of one height, however little it says.
func TestTheLogKeepsItsHeight(t *testing.T) {
	w := openPlugins(t)
	w.addSource("src.one", `export function search() { return { tracks: [] }; }`)
	w.pluginMenu()
	w.choose("诊断日志")
	if r := w.role(ui.RoleDialog, "src.one · 诊断日志"); r.H != 560 {
		t.Errorf("the dialog is %v high", r.H)
	}
}

// A dialog that asks for a name takes no more than fits, and Return answers it.
func TestANameIsCutAndReturnTakesIt(t *testing.T) {
	src := newManage()
	w := playlistTab(t, src)
	w.rightClick("Mine")
	w.choose("重命名歌单")
	if !w.HasText("4 / 40") {
		t.Errorf("no count of the old name: %q", w.Texts())
	}
	w.Type(strings.Repeat("长", 50))
	w.step(100 * time.Millisecond)
	if !w.HasText("40 / 40") {
		t.Errorf("the name is not cut: %q", w.Texts())
	}
	w.Key(0, ui.KeyEnter)
	w.until(func() bool { return !w.HasText("40 / 40") })
}

// The tabs of the settings begin at their top.
func TestASettingsTabBeginsAtItsTop(t *testing.T) {
	w := open(t)
	w.Resize(1100, 560)
	w.click("设置")
	w.click("通用")
	w.Scroll(ui.Point{X: 700, Y: 400}, 0, 900)
	w.step(time.Second)
	w.click("MCP")
	w.click("通用")
	if r, ok := w.shown("主题色"); !ok || r.Y < 100 {
		t.Errorf("the tab begins at %v", r)
	}
}

// An album that can't be played from the page of its artist says to try later.
func TestAnAlbumOfAnArtistThatCannotPlay(t *testing.T) {
	w := withSource(t, `
export function search() { return { tracks: [] }; }
export function artist({ id }) { return { artist: { id, name: "歌手页" }, albums: [{ id: "x", name: "新专辑", released: "2024-01-01" }] }; }
export function album() { throw new Error("断网了"); }`)
	w.app.Navigation.Go(navigation.Route{Page: navigation.Artist, ID: "a", Source: "test.source"})
	w.waitFor("新专辑")
	w.step(time.Second)
	card := w.role(ui.RoleButton, "新专辑")
	w.ClickAt(ui.Point{X: card.X + card.W - 48, Y: card.Y + card.H - 48}) // its play button
	w.waitFor(l10n.RemotePlayAlbumFailed())
}

// The newest album of an artist has the menu of an album.
func TestTheNewestAlbumOfAnArtistHasAMenu(t *testing.T) {
	w := withSource(t, `
export function search() { return { tracks: [] }; }
export function artist({ id }) { return { artist: { id, name: "歌手页" }, albums: [{ id: "x", name: "新专辑", released: "2024-01-01" }] }; }
export function album() { return null; }`)
	w.app.Navigation.Go(navigation.Route{Page: navigation.Artist, ID: "a", Source: "test.source"})
	w.waitFor("新专辑")
	w.step(time.Second)
	card := w.role(ui.RoleButton, "新专辑")
	w.RightClickAt(ui.Point{X: card.X + 200, Y: card.Y + 200})
	w.step(300 * time.Millisecond)
	if m := w.menu(); !slices.Contains(m, l10n.ActionShuffle()) {
		t.Errorf("the menu is %q", m)
	}
}

// Only the first button of the mouse opens the page of a name.
func TestARightClickOpensNoLink(t *testing.T) {
	w := withSource(t, talk+`export function album({ id }) { return { album: { id, name: "专辑" }, tracks: [] }; }`)
	w.playback.PlayInOrder(playback.Songs{Tracks: []*model.Track{{
		Source: "test.source", ID: "t", Title: "在放的", Duration: time.Minute, Album: model.AlbumRef{ID: "al", Name: "专辑"},
	}}})
	w.app.Navigation.OpenNowPlaying(navigation.Queue)
	w.step(time.Second)
	at := w.middle("在放的")
	w.RightClickAt(at)
	w.step(time.Second)
	if !w.app.Navigation.NowPlaying().Peek() {
		t.Fatal("a right click left Now Playing")
	}
	w.ClickAt(at)
	w.step(time.Second)
	if w.app.Navigation.NowPlaying().Peek() {
		t.Error("a click did not open the album")
	}
}
