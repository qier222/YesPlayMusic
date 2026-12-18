package shell_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// queue plays three songs of a source.
func (w *window) queue(source string) {
	w.t.Helper()
	var tracks []*model.Track
	for _, id := range []string{"q1", "q2", "q3"} {
		tracks = append(tracks, &model.Track{Source: source, ID: id, Title: source + " " + id, Duration: time.Minute})
	}
	w.playback.PlayInOrder(playback.Songs{Tracks: tracks, Origin: model.Origin{Kind: model.FromLibrary, Name: source}})
	w.step(time.Second)
	if w.playback.Current().Peek() == nil || len(w.playback.UpNext().Peek()) != 2 {
		w.t.Fatal("nothing plays")
	}
}

func (w *window) emptied() bool {
	return w.playback.Current().Peek() == nil && len(w.playback.UpNext().Peek()) == 0 && !w.playback.Playing().Peek()
}

func (w *window) pluginDir(id string) string { return filepath.Join(w.plugins.PluginsDir(), id) }

// Every way to another source empties the queue, as in Flutter: choosing one,
// and turning off or removing the plugin in use.
func TestAnotherSourceEmptiesTheQueue(t *testing.T) {
	for _, c := range []struct {
		name, chosen string
		leave        func(w *window)
	}{
		{"the menu of the rail", "source.b", func(w *window) {
			w.app.Navigation.Go(navigation.Route{Page: navigation.Search})
			w.step(time.Second)
			w.click("音乐来源")
			w.click("source.b")
		}},
		{"the settings", "source.b", func(w *window) { w.clickNth("source.b", 0) }},
		{"local music in the settings", "local", func(w *window) { w.clickNth("本地音乐", 0) }},
		{"an agent", "source.b", func(w *window) {
			s, ss := agentOf(w, nil)
			if got, _ := call(w.t, s, ss, "ypm_call_tool", map[string]any{"name": "switch_source", "arguments": map[string]any{"source": "source.b"}}); got["activeSource"] != "source.b" {
				w.t.Errorf("answers %v", got)
			}
		}},
		{"turned off", "local", func(w *window) { w.plugins.SetEnabled("source.a", false) }},
		{"removed", "local", func(w *window) { w.plugins.Uninstall("source.a", w.pluginDir("source.a")) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			island := &islandLog{}
			w := openPlugins(t, func(a *shell.App) { a.Island = island })
			w.addSource("source.a", streamingPlugin("甲", 0))
			w.addSource("source.b", streamingPlugin("乙", 0))
			w.plugins.SetSource("source.a")
			w.step(time.Second)
			w.queue("source.a")
			cleared := w.media.cleared
			island.take()

			c.leave(w)
			w.until(w.emptied)
			w.step(time.Second)
			if at := w.plugins.Chosen(); at != c.chosen {
				t.Errorf("the source is %q", at)
			}
			if w.media.cleared != cleared+1 {
				t.Errorf("the media controls were cleared %d times", w.media.cleared-cleared)
			}
			if did := island.take(); !slices.Contains(did, " false") {
				t.Errorf("the island was told %q", did)
			}
			if w.HasText("source.a q1") {
				t.Errorf("the song still shows: %q", w.Texts())
			}
		})
	}
}

// Now Playing closes with the queue of the source left.
func TestAnotherSourceClosesNowPlaying(t *testing.T) {
	w := twoSources(t, 0)
	w.queue("source.a")
	w.app.Navigation.OpenNowPlaying(navigation.Queue)
	w.step(time.Second)
	w.plugins.SetSource("source.b")
	w.step(time.Second)
	if w.app.Navigation.NowPlaying().Peek() || !w.emptied() {
		t.Errorf("shows %q", w.Texts())
	}
}

// What leaves the source as it is leaves the queue too, whose songs may be of
// another one.
func TestTheSameSourceKeepsTheQueue(t *testing.T) {
	w := twoSources(t, 0)
	w.plugins.SetSource("source.a")
	w.step(time.Second)
	w.queue("source.b")
	kept := func(what string) {
		t.Helper()
		w.step(time.Second)
		if w.playingTitle() != "source.b q1" || len(w.playback.UpNext().Peek()) != 2 || !w.playback.Playing().Peek() {
			t.Fatalf("%s emptied the queue", what)
		}
	}
	w.clickNth("source.a", 0)
	kept("the source in use, chosen in the settings,")
	w.plugins.SetSource("source.a")
	kept("the source in use, set again,")
	w.plugins.Load()
	kept("loading the plugins again")
	w.plugins.SetEnabled("source.b", false)
	kept("turning off another plugin")
	w.plugins.SetEnabled("source.b", true)
	kept("turning on a plugin")
	w.plugins.Uninstall("source.b", w.pluginDir("source.b"))
	kept("removing another plugin")
}

// Local music is in use in place of a plugin that is gone: choosing it is no
// change.
func TestLocalMusicInPlaceOfAPluginKeepsTheQueue(t *testing.T) {
	w := openPlugins(t)
	w.plugins.Load()
	w.plugins.SetSource("gone.one")
	w.step(time.Second)
	w.queue(model.SourceLocal)
	w.clickNth("本地音乐", 0)
	w.step(time.Second)
	if w.emptied() {
		t.Error("the queue is gone")
	}
}

// The app opens with the source and the queue of the last time, before and
// after the plugins start.
func TestTheSourceAtStartKeepsTheQueue(t *testing.T) {
	restored = []*model.Track{{Source: "source.a", ID: "q1", Title: "上次的歌", Duration: time.Minute}, {Source: "source.a", ID: "q2", Duration: time.Minute}}
	chosen = "source.a"
	t.Cleanup(func() { restored, chosen = nil, "" })
	w := launch(t, nil, func(app *shell.App) {
		writeSource(t, app.Plugins.PluginsDir(), "source.a", streamingPlugin("甲", 0))
	})
	w.step(time.Second)
	w.plugins.Load()
	w.step(time.Second)
	if w.plugins.Current() == nil {
		t.Fatalf("the source is %q", w.plugins.Chosen())
	}
	if w.playingTitle() != "上次的歌" || len(w.playback.UpNext().Peek()) != 1 {
		t.Error("the queue is gone")
	}
}

// Songs looked for as their source was left do not play once found.
func TestSongsFoundAfterLeavingDoNotPlay(t *testing.T) {
	slow := streamingPlugin("甲", 0) + `
const later = () => new Promise((r) => setTimeout(r, 400));
export async function playlist({ id }) { await later(); return { id, name: "慢歌单", tracks: [{ id: "late", name: "迟到的歌", duration: 1, artists }], more: false }; }
`
	for _, leave := range []bool{false, true} {
		w := openPlugins(t)
		w.addSource("source.a", slow)
		w.addSource("source.b", streamingPlugin("乙", 0))
		w.plugins.SetSource("source.a")
		w.step(time.Second)
		w.library(navigation.Playlists)
		w.until(func() bool { return w.HasText("甲歌单1") })
		w.rightClick("甲歌单1")
		w.choose("播放")
		if !leave {
			w.until(func() bool { return w.playingTitle() == "迟到的歌" })
			continue
		}
		w.plugins.SetSource("source.b")
		for range 80 {
			w.step(10 * time.Millisecond)
			time.Sleep(10 * time.Millisecond)
		}
		if !w.emptied() {
			t.Errorf("%q plays after its source was left", w.playingTitle())
		}
	}
}

// Nor do those an agent asked for, which is told why.
func TestAnAgentsSongsFoundAfterLeavingDoNotPlay(t *testing.T) {
	w := twoSources(t, 400)
	w.plugins.SetSource("source.a")
	w.step(time.Second)
	s, ss := agentPosting(w, nil, w.post)
	answer := make(chan map[string]any, 1)
	go func() {
		answer <- s.Dispatch(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{
			"name": "play_tracks", "arguments": map[string]any{"query": "歌", "source": "source.a"}}}, ss)
	}()
	for range 10 {
		w.step(10 * time.Millisecond)
		time.Sleep(10 * time.Millisecond)
	}
	w.plugins.SetSource("source.b")
	var got map[string]any
	w.until(func() bool {
		select {
		case got = <-answer:
			return true
		default:
			return false
		}
	})
	res := got["result"].(map[string]any)
	if text := res["content"].([]map[string]any)[0]["text"].(string); res["isError"] != true || !strings.Contains(text, "Another music source") {
		t.Errorf("answered %v", res)
	}
	if !w.emptied() {
		t.Errorf("%q plays", w.playingTitle())
	}
}
