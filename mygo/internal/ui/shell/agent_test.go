package shell_test

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/library"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/mcp"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/agent"
)

// agentOf serves the MCP tools over the window's app, called on the test's
// goroutine as the main thread.
func agentOf(w *window, art func(string, func([]byte))) (*mcp.Server, *mcp.Session) {
	return agentPosting(w, art, func(fn func()) { fn() })
}

// agentPosting serves them to other goroutines than the test's.
func agentPosting(w *window, art func(string, func([]byte)), post func(func())) (*mcp.Server, *mcp.Session) {
	a := &agent.App{
		Playback: w.app.Playback, Library: w.app.Library, Likes: w.app.Likes, Content: w.app.Content,
		Plugins: w.app.Plugins, Navigation: w.app.Navigation, Post: post, Art: art,
		Playlists: w.app.Playlists, Lyrics: songWords(w),
	}
	s := mcp.NewServer(mcp.NewRegistry(agent.Tools(a)), a, "3.1.1")
	ss, _, _ := s.SessionFor("", true)
	return s, ss
}

func call(t *testing.T, s *mcp.Server, ss *mcp.Session, name string, args map[string]any) (map[string]any, []any) {
	t.Helper()
	got := s.Dispatch(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": name, "arguments": args}}, ss)
	res := got["result"].(map[string]any)
	content := make([]any, 0)
	for _, c := range res["content"].([]map[string]any) {
		content = append(content, c)
	}
	var v map[string]any
	if err := json.Unmarshal([]byte(content[0].(map[string]any)["text"].(string)), &v); err != nil {
		t.Fatalf("%s answered %v", name, content[0])
	}
	if res["isError"] == true {
		t.Fatalf("%s failed: %v", name, v)
	}
	return v, content
}

// Searching the library and playing what is found, then controlling it.
func TestAnAgentSearchesPlaysAndControls(t *testing.T) {
	w := open(t)
	s, ss := agentOf(w, nil)
	found, _ := call(t, s, ss, "search_music", map[string]any{"query": "Song 1", "source": "local", "limit": 2})
	list := found["tracks"].([]any)
	if len(list) != 2 || list[0].(map[string]any)["title"] != "Song 1" || found["more"] != true {
		t.Fatalf("search %+v", found)
	}
	played, _ := call(t, s, ss, "play_tracks", map[string]any{"query": "Song 2", "source": "local"})
	w.step(0)
	if played["played"].(map[string]any)["title"] != "Song 2" || w.engine.loaded != "/music/002.m4a" {
		t.Fatalf("played %+v, loaded %s", played, w.engine.loaded)
	}
	if o := w.playback.Origin().Peek(); o.Name != "Search: Song 2" && !strings.Contains(o.Name, "Song 2") {
		t.Errorf("origin %+v", o)
	}
	now, _ := call(t, s, ss, "control_playback", map[string]any{"action": "pause"})
	if now["playing"] != false || !w.engine.paused {
		t.Errorf("pause %+v", now)
	}
	now, _ = call(t, s, ss, "control_playback", map[string]any{"action": "volume", "value": 0.25})
	if now["volume"] != 0.25 {
		t.Errorf("volume %+v", now)
	}
	now, _ = call(t, s, ss, "control_playback", map[string]any{"action": "repeat", "value": "one"})
	if now["repeat"] != "one" {
		t.Errorf("repeat %+v", now)
	}
	now, _ = call(t, s, ss, "control_playback", map[string]any{"action": "shuffle", "value": true})
	if now["shuffle"] != true {
		t.Errorf("shuffle %+v", now)
	}
	got := s.Dispatch(map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/call", "params": map[string]any{"name": "control_playback", "arguments": map[string]any{"action": "seek"}}}, ss)
	if got["result"].(map[string]any)["isError"] != true {
		t.Error("a seek with no value did not fail")
	}
}

// The queue is listed, added to, played from and cleared.
func TestAnAgentManagesTheQueue(t *testing.T) {
	w := playing(t)
	s, ss := agentOf(w, nil)
	q, _ := call(t, s, ss, "manage_queue", map[string]any{"action": "list", "limit": 3})
	if q["index"] != 0.0 || len(q["tracks"].([]any)) != 3 || q["tracks"].([]any)[0].(map[string]any)["current"] != true {
		t.Fatalf("list %+v", q)
	}
	total := q["total"].(float64)
	added, _ := call(t, s, ss, "manage_queue", map[string]any{"action": "add_next", "source": "local", "id": "/music/050.m4a", "title": "Fifty"})
	if added["queueLength"] != total+1 {
		t.Errorf("add_next %+v", added)
	}
	call(t, s, ss, "manage_queue", map[string]any{"action": "play_at", "index": 1})
	w.step(0)
	if w.engine.loaded != "/music/050.m4a" {
		t.Errorf("play_at loaded %s", w.engine.loaded)
	}
	cleared, _ := call(t, s, ss, "manage_queue", map[string]any{"action": "clear"})
	if cleared["queueLength"].(float64) > 1 {
		t.Errorf("clear %+v", cleared)
	}
}

// What plays is told, with its cover only when asked.
func TestAnAgentReadsWhatPlays(t *testing.T) {
	w := playing(t)
	s, ss := agentOf(w, func(cover string, done func([]byte)) { done([]byte{0x89, 'P', 'N', 'G', 1}) })
	plain, content := call(t, s, ss, "get_now_playing", nil)
	if len(content) != 1 || plain["track"].(map[string]any)["title"] != "Song 1" || plain["playing"] != true {
		t.Fatalf("now playing %+v", plain)
	}
	_, content = call(t, s, ss, "get_now_playing", map[string]any{"includeArtwork": true})
	if len(content) != 2 {
		t.Fatalf("artwork %+v", content)
	}
	img := content[1].(map[string]any)
	if img["mimeType"] != "image/png" || img["data"] != base64.StdEncoding.EncodeToString([]byte{0x89, 'P', 'N', 'G', 1}) {
		t.Errorf("image %+v", img)
	}
	read := s.Dispatch(map[string]any{"jsonrpc": "2.0", "id": 3, "method": "resources/read", "params": map[string]any{"uri": "ypm://queue"}}, ss)
	text := read["result"].(map[string]any)["contents"].([]map[string]any)[0]["text"].(string)
	if !strings.Contains(text, `"current":true`) {
		t.Errorf("queue resource %s", text)
	}
}

// Lazy, the agent finds the sources tools on demand and calls them.
func TestAnAgentFindsMoreTools(t *testing.T) {
	w := open(t)
	s, ss := agentOf(w, nil)
	s.Configure(mcp.Defaults())
	found, _ := call(t, s, ss, "ypm_discover_tools", map[string]any{"category": "sources"})
	if found["matchedCount"].(float64) < 2 {
		t.Fatalf("discover %+v", found)
	}
	srcs, _ := call(t, s, ss, "ypm_call_tool", map[string]any{"name": "list_sources"})
	if srcs["sources"].([]any)[0].(map[string]any)["id"] != "local" {
		t.Errorf("sources %+v", srcs)
	}
	call(t, s, ss, "navigate_to", map[string]any{"tab": "settings"})
	if p := w.app.Navigation.Route().Peek().Page; p != navigation.Settings {
		t.Errorf("page %v", p)
	}
}

// Searching is a tool once the library has songs or a plugin searches, so an
// empty library with no plugin has one core tool fewer, as in Flutter.
func TestSearchingNeedsSongsOrASource(t *testing.T) {
	w := open(t)
	core := func(lib *library.Library) int {
		a := &agent.App{
			Playback: w.app.Playback, Library: lib, Likes: w.app.Likes, Content: w.app.Content,
			Plugins: w.app.Plugins, Navigation: w.app.Navigation, Post: func(fn func()) { fn() },
		}
		n, _ := mcp.NewRegistry(agent.Tools(a)).Counts(a.Here(), mcp.Defaults())
		return n
	}
	full, empty := core(w.app.Library), core(library.New(nil, w.post))
	if full != 5 || empty != 4 {
		t.Errorf("core tools: %d with songs, %d without", full, empty)
	}
}
