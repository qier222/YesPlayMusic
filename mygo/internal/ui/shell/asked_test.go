package shell_test

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/lyrics"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// songWords reads the lyrics of the sources' songs too.
func songWords(w *window) func(*model.Track) *model.Lyrics {
	return func(t *model.Track) *model.Lyrics {
		if t.Source == model.SourceLocal {
			return words(t)
		}
		return w.content.Lyrics(t)
	}
}

// The plugins allowed to are told the lyrics of what plays once they are
// known, as their source gives them, and may ask for them and for the song.
func TestThePluginsReadTheLyricsOfWhatPlays(t *testing.T) {
	v := newService(t)
	var w *window
	w = openWith(t, nil, withPlaylists, func(app *shell.App) {
		app.Lyrics = lyrics.New(func(t *model.Track) *model.Lyrics { return songWords(w)(t) }, app.System.Post)
	})
	w.click("设置")
	w.click("插件")
	w.addSource("src.one", v.plugin("search", "lyrics"), toItself)
	listens := v.plugin("search") + `
export const lyricsChanged = (e) => ask(ID + "/changed", e);
export const home = async () => { await ask(ID + "/asked", { song: await host.player.current(), words: await host.player.lyrics() }); return { sections: [] }; };
`
	w.addSource("ear.yes", "const ID = 'yes';\n"+listens, `,"permissions":{"network":["127.0.0.1"],"player":["state","lyrics"]}`)
	w.addSource("ear.no", "const ID = 'no';\n"+listens, `,"permissions":{"network":["127.0.0.1"],"player":["state"]}`)

	lines := []dict{
		{"start": 1000, "end": 2500, "text": "Open the door", "translation": "开门", "words": []dict{{"start": 1000, "end": 1600, "text": "Open "}, {"start": 1600, "text": "the door"}}},
		{"start": 3000, "text": "Go"},
	}
	v.answer("lyrics", dict{"lrc": "[00:01.00]Open the door", "translation": "[00:01.00]开门", "lines": lines})
	last := func(op string, n int) map[string]any {
		t.Helper()
		w.until(func() bool { return v.times(op) >= n })
		w.settle()
		if got := v.times(op); got != n {
			t.Errorf("%s was told %d times, want %d", op, got, n)
		}
		var m map[string]any
		_ = json.Unmarshal([]byte(v.of(op)[v.times(op)-1]), &m)
		return m
	}
	same := func(what string, got, want any) {
		t.Helper()
		b, _ := json.Marshal(want)
		var as any
		_ = json.Unmarshal(b, &as)
		if !reflect.DeepEqual(got, as) {
			t.Errorf("%s is\n%v, want\n%v", what, got, as)
		}
	}
	first := v.times("yes/changed")
	w.playback.PlayInOrder(playback.Songs{Tracks: []*model.Track{{Source: "src.one", ID: "t1", Title: "在线歌", URL: "https://example.invalid/t1", Duration: time.Minute}}})
	told := last("yes/changed", first+1)
	same("lyrics", told["lyrics"], dict{"lrc": "[00:01.00]Open the door", "translation": "[00:01.00]开门", "lines": lines})
	if song := told["track"].(map[string]any); song["id"] != "t1" || song["source"] != "src.one" || song["url"] != "https://example.invalid/t1" || told["loading"] != false {
		t.Errorf("told %v", told)
	}

	// It asks for the same.
	go func() { _, _ = w.plugins.Plugin("ear.yes").Home() }()
	asked := last("yes/asked", 1)
	same("what it asks", asked["words"], told)
	if s := asked["song"].(map[string]any); s["playing"] != true || s["track"].(map[string]any)["url"] != "https://example.invalid/t1" {
		t.Errorf("current is %v", s)
	}

	// A source that fails gives none, and playing goes on.
	v.fail("lyrics", "没有网络")
	w.playback.PlayInOrder(playback.Songs{Tracks: []*model.Track{{Source: "src.one", ID: "t2", Title: "第二首"}}})
	if told = last("yes/changed", first+2); told["lyrics"] != nil || told["loading"] != false || told["track"].(map[string]any)["id"] != "t2" {
		t.Errorf("after a failure told %v", told)
	}

	// A song of the library has its own, whatever source is chosen.
	w.playback.PlayInOrder(playback.Songs{Tracks: w.app.Library.Tracks().Peek()[:1]})
	told = last("yes/changed", first+3)
	if told["track"].(map[string]any)["id"] != "/music/001.m4a" {
		t.Fatalf("told %v", told)
	}
	if l := told["lyrics"].(map[string]any)["lines"].([]any); l[0].(map[string]any)["text"] != "Line 1" || l[0].(map[string]any)["translation"] != "第一行" {
		t.Errorf("lyrics of the library %v", l[0])
	}
	w.playback.Clear()
	if told = last("yes/changed", first+4); told["track"] != nil || told["lyrics"] != nil {
		t.Errorf("without a song told %v", told)
	}
	if n := v.times("no/changed"); n != 0 {
		t.Errorf("without the permission told %d times", n)
	}
}

// From a real plugin API call through the saved permission and main-thread playback.
func TestPluginCanOnlyPlayAndPauseWithASavedGrant(t *testing.T) {
	w := openPlugins(t)
	const id = "play.bridge"
	w.addSource(id, `
export const home = () => ({sections:[]});
export async function command({op}) { try { await host.player[op](); return "ok"; } catch (e) { return "denied"; } }
`, `,"permissions":{"player":["control"]}`)
	call := func(op, want string) {
		t.Helper()
		done := make(chan string, 1)
		go func() {
			v, err := w.plugins.Plugin(id).Invoke("command", map[string]any{"op": op})
			if err != nil {
				done <- err.Error()
				return
			}
			s, _ := v.(string)
			done <- s
		}()
		w.until(func() bool {
			select {
			case got := <-done:
				if got != want {
					t.Errorf("%s: %s, want %s", op, got, want)
				}
				return true
			default:
				return false
			}
		})
	}
	turn := func(want bool) {
		t.Helper()
		w.pluginMenu()
		w.choose("插件设置…")
		if w.on("允许播放和暂停") == want {
			t.Fatal("unexpected initial permission switch")
		}
		w.press(ui.RoleButton, "允许播放和暂停")
		if w.on("允许播放和暂停") != want {
			t.Fatal("permission switch did not change")
		}
		w.click("保存")
		w.until(func() bool { return w.plugins.PlaybackAllowed(id) == want && !w.HasText("允许播放和暂停") })
	}
	call("play", "denied")
	turn(true)
	call("current", "denied") // Control grants no read permission.
	call("play", "ok")
	if w.playback.Current().Peek() != nil {
		t.Fatal("started a song with no selection")
	}
	tracks := w.app.Library.Tracks().Peek()[:2]
	w.playback.PlayInOrder(playback.Songs{Tracks: tracks})
	call("pause", "ok")
	call("pause", "ok")
	if w.playback.Playing().Peek() {
		t.Fatal("pause toggled on")
	}
	call("play", "ok")
	call("play", "ok")
	if !w.playback.Playing().Peek() || w.playback.Current().Peek() != tracks[0] {
		t.Fatal("not playing the same song")
	}
	turn(false)
	call("pause", "denied")
	if !w.playback.Playing().Peek() {
		t.Fatal("revoked plugin paused playback")
	}
}
