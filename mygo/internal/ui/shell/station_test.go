package shell_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/mcp"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/agent"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// withSource opens the window over a plugin of the code body, in use as the
// music source.
func withSource(t *testing.T, body string, changes ...func(*shell.App)) *window {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "source")
	_ = os.MkdirAll(dir, 0o755)
	for name, text := range map[string]string{
		"plugin.json": `{"id":"test.source","name":"Test Source","version":"1.0.0","main":"index.js"}`, "index.js": body,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	w := openPlugins(t, changes...)
	w.pick = dir
	w.click("安装插件")
	w.click("从本地文件夹安装…")
	w.until(func() bool { return w.HasText("需要这些权限") })
	w.click("安装")
	w.until(func() bool { return w.plugins.Plugin("test.source") != nil && !w.HasText("需要这些权限") })
	w.click("Test Source")
	w.until(func() bool { return w.plugins.Chosen() == "test.source" })
	return w
}

// clickNth clicks the i-th of what is labeled so, from the top left.
func (w *window) clickNth(label string, i int) {
	w.t.Helper()
	var found []ui.Rect
	for _, a := range w.AccessAll() {
		if a.Name == label && !a.Offscreen && a.Role == ui.RoleButton {
			found = append(found, a.Bounds)
		}
	}
	if i >= len(found) {
		w.t.Fatalf("%d of %q in %q", len(found), label, w.Texts())
	}
	b := found[i]
	w.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	w.step(300 * time.Millisecond)
}

const radio = `
let n = 0;
export function home() {
  return { sections: [{ style: "modes", modes: [
    { title: "电台甲", station: "a" }, { title: "电台乙", station: "b" },
    { title: "相似歌曲", subtitle: "从正在播放的歌开始", station: "c" },
  ] }] };
}
export function station({ id, seed }) {
  n++;
  return { tracks: [0, 1, 2].map((i) => ({ id: id + n + "-" + i, name: id + " 第 " + n + " 批 " + i, duration: 1000,
    artists: [{ id: "ar" + i, name: "歌手" + i }], album: { id: "al", name: "x" } })) };
}
export function dislike({ id, station }) { if (!id.startsWith(station) || !station) throw new Error("不对 " + station + id); }
export function artist({ id }) { return { artist: { id, name: "歌手页 " + id } }; }
export function search() { return { tracks: [] }; }
`

func (w *window) playingTitle() string {
	if t := w.playback.Current().Peek(); t != nil {
		return t.Title
	}
	return ""
}

// A station left for another stays on the song it played.
func TestStationCards(t *testing.T) {
	w := withSource(t, radio)
	w.app.Navigation.Go(navigation.Route{Page: navigation.Home})
	w.until(func() bool {
		return w.HasText("电台甲") && count(w.Texts(), "电台乙") == 1 && strings.Contains(strings.Join(w.Texts(), " "), "批 0")
	})
	w.step(time.Second)

	w.clickNth("播放", 0)
	if st, ok := w.playback.Station(); !ok || st.ID != "a" || st.Name != "电台甲" {
		t.Fatalf("plays %+v", st)
	}
	first := w.playingTitle()
	if !w.playback.Playing().Peek() || !strings.HasPrefix(first, "a ") {
		t.Fatalf("plays %q", first)
	}
	w.clickNth("暂停", 0)
	if w.playback.Playing().Peek() {
		t.Error("the button does not pause the station")
	}
	// The card beside it offers to play, and then this one does again.
	w.clickNth("播放", 1)
	if !strings.HasPrefix(w.playingTitle(), "b ") {
		t.Fatalf("plays %q", w.playingTitle())
	}
	if !w.HasText(first) {
		t.Errorf("the card lost its song %q: %q", first, w.Texts())
	}
	w.clickNth("播放", 0)
	if w.playingTitle() != first {
		t.Errorf("goes on with %q, not %q", w.playingTitle(), first)
	}
	// The small card begins a station too.
	w.clickNth("相似歌曲", 0)
	w.until(func() bool { st, _ := w.playback.Station(); return st.ID == "c" })
}

func TestNextOnAStationBeforeItPlays(t *testing.T) {
	w := withSource(t, radio)
	w.app.Navigation.Go(navigation.Route{Page: navigation.Home})
	w.until(func() bool { return strings.Count(strings.Join(w.Texts(), " "), "批 0") == 2 })
	w.step(time.Second)
	w.clickNth("下一首", 0)
	if got := w.playingTitle(); !strings.HasPrefix(got, "a ") || !strings.HasSuffix(got, "批 1") {
		t.Errorf("starts with %q", got)
	}
}

func TestDislikeSkipsTheSong(t *testing.T) {
	w := withSource(t, radio)
	w.app.Navigation.Go(navigation.Route{Page: navigation.Home})
	w.until(func() bool { return strings.Count(strings.Join(w.Texts(), " "), "批 0") == 2 })
	w.step(time.Second)
	w.clickNth("播放", 0)
	first := w.playback.Current().Peek()
	w.RightClickAt(w.middle(first.Title))
	w.step(300 * time.Millisecond)
	w.choose("不喜欢")
	w.until(func() bool { return w.HasText("以后少推荐这样的歌") })
	if now := w.playback.Current().Peek(); now == first || w.playback.Queued(first) || !w.playback.Playing().Peek() {
		t.Errorf("after a dislike %q plays", now.Title)
	}
}

func TestSongsOfCardsLinkToTheirArtists(t *testing.T) {
	w := withSource(t, radio)
	w.app.Navigation.Go(navigation.Route{Page: navigation.Home})
	w.until(func() bool { return count(w.Texts(), "歌手0") == 2 })
	w.step(time.Second)
	w.ClickAt(w.middle("歌手0"))
	w.until(func() bool { return w.HasText("歌手页 ar0") })
}

func TestAnAgentStartsAStationAndDislikes(t *testing.T) {
	w := withSource(t, radio)
	a := &agent.App{Playback: w.app.Playback, Library: w.app.Library, Likes: w.app.Likes, Content: w.app.Content,
		Plugins: w.app.Plugins, Navigation: w.app.Navigation, Post: w.post}
	s := mcp.NewServer(mcp.NewRegistry(agent.Tools(a)), a, "3.1.1")
	ss, _, _ := s.SessionFor("", true)
	ask := func(name string, args map[string]any) map[string]any {
		done := make(chan map[string]any, 1)
		go func() {
			done <- s.Dispatch(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call",
				"params": map[string]any{"name": name, "arguments": args}}, ss)
		}()
		var got map[string]any
		w.until(func() bool {
			select {
			case got = <-done:
				return true
			default:
				return false
			}
		})
		res := got["result"].(map[string]any)
		if res["isError"] == true {
			t.Fatalf("%s: %v", name, res["content"])
		}
		return res
	}
	ask("start_station", map[string]any{"id": "a", "name": "FM"})
	if st, ok := w.playback.Station(); !ok || st.ID != "a" || st.Name != "FM" {
		t.Fatalf("plays %+v", st)
	}
	first := w.playback.Current().Peek()
	ask("dislike_track", nil)
	if w.playback.Queued(first) {
		t.Error("the disliked song stayed")
	}
}
