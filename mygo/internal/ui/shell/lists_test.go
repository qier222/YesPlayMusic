package shell_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/library"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/mcp"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/agent"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// client asks the app's MCP tools as another program does, while the window
// goes on. It gives what the tool answered, or why it failed.
func client(w *window, config func(*mcp.Config)) func(name string, args dict) (dict, string) {
	a := &agent.App{
		Playback: w.app.Playback, Library: w.app.Library, Likes: w.app.Likes, Content: w.app.Content, Playlists: w.app.Playlists,
		Plugins: w.app.Plugins, Navigation: w.app.Navigation, Post: w.post, Lyrics: songWords(w),
	}
	s := mcp.NewServer(mcp.NewRegistry(agent.Tools(a)), a, "3.1.1")
	c := mcp.Defaults()
	c.Lazy = false
	if config != nil {
		config(&c)
	}
	s.Configure(c)
	ss, _, _ := s.SessionFor("", true)
	return func(name string, args dict) (dict, string) {
		w.t.Helper()
		done := make(chan map[string]any, 1)
		go func() {
			done <- s.Dispatch(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": name, "arguments": args}}, ss)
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
		res, ok := got["result"].(map[string]any)
		if !ok {
			b, _ := json.Marshal(got["error"])
			return nil, string(b)
		}
		text := res["content"].([]map[string]any)[0]["text"].(string)
		if res["isError"] == true {
			return nil, text
		}
		var v dict
		if err := json.Unmarshal([]byte(text), &v); err != nil {
			w.t.Fatalf("%s answered %s", name, text)
		}
		return v, ""
	}
}

func equal(t *testing.T, what string, got, want any) {
	t.Helper()
	b, _ := json.Marshal(want)
	var as any
	_ = json.Unmarshal(b, &as)
	if g, ok := got.(dict); ok {
		got = map[string]any(g)
	}
	if !reflect.DeepEqual(got, as) {
		g, _ := json.Marshal(got)
		t.Errorf("%s answered\n%s, want\n%s", what, g, b)
	}
}

// A client reads and changes the playlists of a source, and the window shows
// what it changed.
func TestAClientChangesPlaylists(t *testing.T) {
	v := newService(t)
	mine := dict{"id": "p1", "name": "旧歌单", "mine": true, "owner": "我", "trackCount": 3}
	v.answer("playlists", []dict{mine, {"id": "p2", "name": "别人的", "fixed": true}})
	v.answer("createPlaylist", dict{"id": "p9", "name": "新歌单", "mine": true})
	w := openSources(t)
	w.addSource("src.one", v.plugin("search", "playlists", "createPlaylist", "addToPlaylist", "removeFromPlaylist", "deletePlaylist"), toItself)
	other := newService(t)
	other.answer("playlists", []dict{{"id": "q1", "name": "乙的歌单", "mine": true}})
	w.addSource("src.two", other.plugin("search", "playlists"), toItself)
	w.use("src.one")
	w.library(navigation.Playlists)
	w.waitFor("旧歌单")
	ask := client(w, nil)

	got, _ := ask("list_playlists", nil)
	equal(t, "list_playlists", got, dict{"source": "src.one", "playlists": []dict{
		{"id": "p1", "name": "旧歌单", "owner": "我", "trackCount": 3, "mine": true, "fixed": false}, {"id": "p2", "name": "别人的", "mine": false, "fixed": true}}})
	got, _ = ask("list_playlists", dict{"source": "src.two"})
	equal(t, "list_playlists of another", got, dict{"source": "src.two", "playlists": []dict{{"id": "q1", "name": "乙的歌单", "mine": true, "fixed": false}}})

	v.answer("playlists", []dict{mine, {"id": "p9", "name": "新歌单", "mine": true}})
	got, _ = ask("create_playlist", dict{"name": " 新歌单 "})
	equal(t, "create_playlist", got, dict{"source": "src.one", "id": "p9", "name": "新歌单"})
	w.waitFor("新歌单")

	got, _ = ask("add_to_playlist", dict{"playlistId": "p1", "trackIds": []any{"a", " b ", ""}})
	equal(t, "add_to_playlist", got, dict{"ok": true, "source": "src.one", "playlistId": "p1", "added": 2})
	got, _ = ask("remove_from_playlist", dict{"playlistId": "p1", "trackIds": []any{"a"}})
	equal(t, "remove_from_playlist", got, dict{"ok": true, "source": "src.one", "playlistId": "p1", "removed": 1})
	if sent := strings.Join(append(v.of("addToPlaylist"), v.of("removeFromPlaylist")...), " "); !strings.Contains(sent, `["a","b"]`) || !strings.Contains(sent, `["a"]`) {
		t.Errorf("the source was sent %s", sent)
	}

	v.answer("playlists", []dict{mine})
	got, _ = ask("delete_playlist", dict{"playlistId": "p9"})
	equal(t, "delete_playlist", got, dict{"ok": true, "source": "src.one", "deleted": "p9"})
	w.until(func() bool { return !w.HasText("新歌单") })

	// What is missing, what a source can't do and what it refuses is told.
	for _, c := range []struct {
		tool string
		args dict
		why  string
	}{
		{"create_playlist", dict{"name": " "}, "name is required."},
		{"add_to_playlist", dict{"playlistId": "p1", "trackIds": []any{" "}}, "playlistId and non-empty trackIds are required."},
		{"remove_from_playlist", dict{"trackIds": []any{"a"}}, "playlistId and non-empty trackIds are required."},
		{"delete_playlist", nil, "playlistId is required."},
		{"delete_playlist", dict{"source": "src.two", "playlistId": "q1"}, "src.two"},
		{"list_playlists", dict{"source": "local"}, "local"},
	} {
		if _, why := ask(c.tool, c.args); !strings.Contains(why, c.why) || why == "" {
			t.Errorf("%s %v told %q, want %q", c.tool, c.args, why, c.why)
		}
	}
	v.fail("deletePlaylist", "歌单删不掉")
	if _, why := ask("delete_playlist", dict{"playlistId": "p1"}); !strings.Contains(why, "歌单删不掉") {
		t.Errorf("a failure told %q", why)
	}

	// Read-only, nothing changes, and reading goes on.
	ask = client(w, func(c *mcp.Config) { c.ReadOnly = true })
	before := len(v.asked)
	for tool, args := range map[string]dict{
		"create_playlist": {"name": "x"}, "delete_playlist": {"playlistId": "p1"},
		"add_to_playlist": {"playlistId": "p1", "trackIds": []any{"a"}}, "remove_from_playlist": {"playlistId": "p1", "trackIds": []any{"a"}},
	} {
		if _, why := ask(tool, args); why == "" {
			t.Errorf("%s changed data in read-only mode", tool)
		}
	}
	if len(v.asked) != before {
		t.Errorf("read-only asked the source %v", v.asked[before:])
	}
	if got, why := ask("list_playlists", nil); got == nil {
		t.Errorf("read-only can't read: %s", why)
	}
}

// What a tool may do is told to the client, for it to ask the user first.
func TestToolsThatChangeDataSaySo(t *testing.T) {
	w := open(t)
	marks := map[string]string{}
	for _, x := range agent.Tools(&agent.App{Playback: w.app.Playback, Plugins: w.app.Plugins, Content: w.app.Content, Navigation: w.app.Navigation}) {
		var m []string
		for name, on := range map[string]bool{"writes": x.Writes, "destructive": x.Destructive, "again": x.NotIdempotent, "mutates": x.Mutates} {
			if on {
				m = append(m, name)
			}
		}
		slices.Sort(m)
		marks[x.Name] = strings.Join(m, " ")
	}
	for name, want := range map[string]string{
		"list_playlists": "", "get_liked_tracks": "", "get_saved_albums": "", "get_recent_played": "", "get_source_library": "", "get_home": "",
		"create_playlist": "again mutates writes", "add_to_playlist": "again mutates writes",
		"remove_from_playlist": "again destructive mutates writes", "delete_playlist": "again destructive mutates writes",
	} {
		if got, ok := marks[name]; !ok || got != want {
			t.Errorf("%s is marked %q (%v), want %q", name, got, ok, want)
		}
	}
}

// A client reads what the user keeps at a source, and its home page.
func TestAClientReadsWhatTheUserKeeps(t *testing.T) {
	v := newService(t)
	song := func(id string) dict {
		return dict{"id": id, "name": "歌" + id, "artists": []dict{{"id": "ar", "name": "歌手"}}}
	}
	album := dict{"id": "al", "name": "专辑", "artists": []dict{{"id": "ar", "name": "歌手"}}, "released": "2020-03-04"}
	v.answer("liked", dict{"tracks": []dict{song("1"), song("2"), song("3")}, "more": true})
	v.answer("savedAlbums", dict{"albums": []dict{album}})
	v.answer("recent", []dict{song("4"), song("5")})
	v.answer("library", dict{"artists": []dict{{"id": "ar", "name": "歌手"}}, "more": false})
	v.answer("home", dict{"sections": []dict{{"title": "推荐", "tracks": []dict{song("6")}, "albums": []dict{album}, "playlists": []dict{{"id": "p", "name": "单"}}}}})
	w := openSources(t)
	w.addSource("src.one", v.plugin("search", "liked", "savedAlbums", "recent", "library", "home"), toItself)
	w.use("src.one")
	ask := client(w, nil)
	titles := func(got dict, key, field string) string {
		var out []string
		list, _ := got[key].([]any)
		for _, x := range list {
			out = append(out, x.(map[string]any)[field].(string))
		}
		return strings.Join(out, " ")
	}

	got, why := ask("get_liked_tracks", dict{"offset": 30, "limit": 2})
	if titles(got, "tracks", "title") != "歌1 歌2" || got["more"] != true || got["source"] != "src.one" || !strings.Contains(v.of("liked")[len(v.of("liked"))-1], "30") {
		t.Errorf("liked %v %s, asked %v", got, why, v.of("liked"))
	}
	got, _ = ask("get_saved_albums", nil)
	equal(t, "get_saved_albums", got, dict{"source": "src.one", "albums": []dict{{"id": "al", "name": "专辑", "artist": "歌手", "released": "2020-03-04"}}})
	if got, _ = ask("get_recent_played", dict{"limit": 1}); titles(got, "tracks", "title") != "歌4" {
		t.Errorf("recent %v", got)
	}
	got, _ = ask("get_source_library", dict{"kind": "artists"})
	equal(t, "get_source_library", got, dict{"source": "src.one", "kind": "artists", "more": false, "artists": []dict{{"id": "ar", "name": "歌手"}}})
	got, _ = ask("get_home", nil)
	if s := got["sections"].([]any)[0].(map[string]any); s["title"] != "推荐" || len(s["tracks"].([]any)) != 1 || s["playlists"].([]any)[0].(map[string]any)["name"] != "单" {
		t.Errorf("home %v", got)
	}
	for tool, op := range map[string]string{"get_liked_tracks": "liked", "get_saved_albums": "savedAlbums", "get_recent_played": "recent", "get_source_library": "library", "get_home": "home"} {
		v.fail(op, "没有登录")
		if _, why := ask(tool, nil); !strings.Contains(why, "没有登录") {
			t.Errorf("%s failed with %q", tool, why)
		}
	}

	// The library of the computer is a source as well, chosen or named.
	for _, args := range []dict{{"source": "local"}, {}} {
		if len(args) == 0 {
			w.use("local")
		}
		got, why = ask("get_source_library", args)
		if got["source"] != "local" || len(got["tracks"].([]any)) != 30 || got["more"] != true {
			t.Errorf("library of the computer %v %s", got, why)
		}
		got, why = ask("get_home", args)
		if got["source"] != "local" || titles(got, "sections", "title") != "最近添加 专辑 艺人" {
			t.Errorf("home of the computer %v %s", got, why)
		}
	}
	if got, _ = ask("get_source_library", dict{"offset": 50}); len(got["tracks"].([]any)) != 10 || got["more"] != false {
		t.Errorf("the rest of the library %v", got)
	}
}

// A client opens albums, artists and lyrics of the computer's library, and
// reads the lyrics in each form.
func TestAClientReadsTheLibraryOfTheComputer(t *testing.T) {
	w := openWith(t, nil, withPlaylists, func(app *shell.App) { app.Library = library.New(discs{}, app.System.Post) })
	w.click("设置")
	w.click("插件")
	ask := client(w, nil)
	al := w.app.Library.Albums()[0]
	got, why := ask("get_album", dict{"source": "local", "id": al.ID})
	if a, _ := got["album"].(map[string]any); a["name"] != al.Name || len(got["tracks"].([]any)) != min(50, len(al.Tracks)) {
		t.Errorf("album %v %s", got, why)
	}
	ar := w.app.Library.Artists()[0]
	if got, why = ask("get_artist", dict{"source": "local", "id": ar.ID}); got == nil || got["artist"].(map[string]any)["name"] != ar.Name {
		t.Errorf("artist %v %s", got, why)
	}
	if _, why = ask("get_album", dict{"source": "local", "id": "nope"}); why == "" {
		t.Error("an album that is not there did not fail")
	}
	if got, why = ask("play_tracks", dict{"kind": "album", "source": "local", "id": al.ID}); got["album"] != al.Name {
		t.Errorf("played %v %s", got, why)
	}
	if song := w.playback.Current().Peek(); song == nil || song.Key() != al.Tracks[0].Key() {
		t.Errorf("plays %v", song)
	}
	got, _ = ask("get_lyrics", dict{"source": "local", "id": "/music/001.m4a", "format": "lines"})
	if l := got["lines"].([]any)[0]; !reflect.DeepEqual(l, map[string]any{"startMs": 2000.0, "text": "Line 1", "translation": "第一行"}) {
		t.Errorf("lines %v", l)
	}
	if got, _ = ask("get_lyrics", dict{"source": "local", "id": "/music/001.m4a"}); !strings.HasPrefix(got["text"].(string), "Line 1\n第一行\nLine 2\n") {
		t.Errorf("text %.60v", got["text"])
	}

	v := newService(t)
	v.answer("lyrics", dict{"lrc": "[00:01.00]Go", "translation": "[00:01.00]走"})
	w.addSource("src.one", v.plugin("search", "lyrics"), toItself)
	got, _ = ask("get_lyrics", dict{"source": "src.one", "id": "t", "format": "lrc"})
	equal(t, "get_lyrics", got, dict{"source": "src.one", "id": "t", "lrc": "[00:01.00]Go", "translation": "[00:01.00]走"})
}
