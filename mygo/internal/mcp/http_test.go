package mcp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

type canAll struct{}

func (canAll) Can(string) bool { return true }
func (canAll) Resource(uri string) (any, bool) {
	if uri == "ypm://queue" {
		return map[string]any{"total": 0}, true
	}
	return nil, false
}

func testTools() []*Tool {
	calls := 0
	return []*Tool{
		{Name: "get_now_playing", Category: "core", Core: true, Schema: map[string]any{"type": "object"},
			Run: func(map[string]any, *Call) (any, error) { calls++; return map[string]any{"calls": calls}, nil }},
		{Name: "ypm_discover_tools", Category: "meta", Core: true, Meta: true, Schema: map[string]any{"type": "object"},
			Run: func(a map[string]any, c *Call) (any, error) {
				cat, _ := a["category"].(string)
				return c.Registry.Discover(c.Env, c.Config, c.Session, cat, "", false, true), nil
			}},
		{Name: "get_lyrics", Category: "lyrics", Schema: map[string]any{"type": "object"},
			Run: func(map[string]any, *Call) (any, error) { return "words", nil }},
		{Name: "delete_playlist", Category: "playlist", Mutates: true, Writes: true, Destructive: true, Schema: map[string]any{"type": "object"},
			Run: func(map[string]any, *Call) (any, error) { return nil, nil }},
	}
}

func freePort(t *testing.T) int {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

type rig struct {
	t    *testing.T
	m    *HTTPServer
	base string
}

func serve(t *testing.T, change func(*Config)) *rig {
	core := NewServer(NewRegistry(testTools()), canAll{}, "3.1.1")
	m := &HTTPServer{Core: core}
	c := Defaults()
	c.Enabled, c.Port = true, freePort(t)
	if change != nil {
		change(&c)
	}
	m.Apply(c.Normalized())
	if err := m.Err(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.Stop)
	return &rig{t: t, m: m, base: "http://127.0.0.1:" + itoa(c.Port)}
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

type reply struct {
	status  int
	session string
	body    map[string]any
	list    []any
}

func (r *rig) send(method, path, session string, header map[string]string, body any) reply {
	r.t.Helper()
	var buf bytes.Buffer
	if s, ok := body.(string); ok {
		buf.WriteString(s)
	} else if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req, _ := http.NewRequest(method, r.base+path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if session != "" {
		req.Header.Set("Mcp-Session-Id", session)
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		r.t.Fatal(err)
	}
	defer res.Body.Close()
	out := reply{status: res.StatusCode, session: res.Header.Get("Mcp-Session-Id")}
	var v any
	_ = json.NewDecoder(res.Body).Decode(&v)
	out.body, _ = v.(map[string]any)
	out.list, _ = v.([]any)
	return out
}

func (r *rig) rpc(session string, msg map[string]any) reply {
	r.t.Helper()
	return r.send("POST", "/mcp", session, nil, msg)
}

func (r *rig) initialize() string {
	r.t.Helper()
	got := r.rpc("", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{"protocolVersion": "2025-03-26"}})
	if got.status != 200 || got.session == "" {
		r.t.Fatalf("initialize: %+v", got)
	}
	return got.session
}

func names(result map[string]any) []string {
	var out []string
	for _, t := range result["result"].(map[string]any)["tools"].([]any) {
		out = append(out, t.(map[string]any)["name"].(string))
	}
	return out
}

func toolText(t *testing.T, got reply) (map[string]any, bool) {
	t.Helper()
	res := got.body["result"].(map[string]any)
	text := res["content"].([]any)[0].(map[string]any)["text"].(string)
	var v map[string]any
	_ = json.Unmarshal([]byte(text), &v)
	return v, res["isError"] == true
}

// Initialized, a lazy server lists its core and meta tools alone.
func TestALazyServerListsItsCoreTools(t *testing.T) {
	r := serve(t, nil)
	init := r.rpc("", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{"protocolVersion": "2025-03-26"}})
	res := init.body["result"].(map[string]any)
	if res["protocolVersion"] != "2025-03-26" || res["serverInfo"].(map[string]any)["version"] != "3.1.1" {
		t.Errorf("initialize %+v", res)
	}
	got := strings.Join(names(r.rpc(init.session, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list"}).body), ",")
	if got != "get_now_playing,ypm_discover_tools" {
		t.Errorf("tools %s", got)
	}
}

// Discovering a category unlocks it for the session, and tells the
// session's channel so.
func TestDiscoveringUnlocksAndTells(t *testing.T) {
	r := serve(t, nil)
	sid := r.initialize()
	req, _ := http.NewRequest("GET", r.base+"/mcp", nil)
	req.Header.Set("Mcp-Session-Id", sid)
	res, err := http.DefaultClient.Do(req)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("events: %v %v", err, res)
	}
	defer res.Body.Close()
	lines := bufio.NewReader(res.Body)
	if l, _ := lines.ReadString('\n'); l != ": connected\n" {
		t.Fatalf("first line %q", l)
	}
	call := r.rpc(sid, map[string]any{"jsonrpc": "2.0", "id": 3, "method": "tools/call", "params": map[string]any{"name": "ypm_discover_tools", "arguments": map[string]any{"category": "lyrics"}}})
	if v, isErr := toolText(t, call); isErr || v["matchedCount"] != 1.0 || v["unlockedInSession"] != true {
		t.Fatalf("discover %+v", v)
	}
	deadline := time.Now().Add(2 * time.Second)
	found := false
	for time.Now().Before(deadline) && !found {
		l, err := lines.ReadString('\n')
		if err != nil {
			break
		}
		found = strings.Contains(l, "notifications/tools/list_changed")
	}
	if !found {
		t.Error("no list_changed")
	}
	if got := names(r.rpc(sid, map[string]any{"jsonrpc": "2.0", "id": 4, "method": "tools/list"}).body); !strings.Contains(strings.Join(got, ","), "get_lyrics") {
		t.Errorf("unlocked not listed: %v", got)
	}
	// Another session has unlocked nothing.
	other := r.initialize()
	if got := names(r.rpc(other, map[string]any{"jsonrpc": "2.0", "id": 5, "method": "tools/list"}).body); len(got) != 2 {
		t.Errorf("other session lists %v", got)
	}
}

// Read-only mode hides and refuses the tools that change data.
func TestReadOnlyRefusesWhatChangesData(t *testing.T) {
	r := serve(t, func(c *Config) { c.Lazy, c.ReadOnly = false, true })
	sid := r.initialize()
	if got := strings.Join(names(r.rpc(sid, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list"}).body), ","); got != "get_now_playing,get_lyrics" {
		t.Errorf("tools %s", got)
	}
	v, isErr := toolText(t, r.rpc(sid, map[string]any{"jsonrpc": "2.0", "id": 3, "method": "tools/call", "params": map[string]any{"name": "delete_playlist"}}))
	if !isErr || !strings.Contains(v["error"].(string), "read-only") {
		t.Errorf("delete answered %+v", v)
	}
}

// Resources list and read; an unknown one is invalid params.
func TestResourcesAreRead(t *testing.T) {
	r := serve(t, nil)
	sid := r.initialize()
	if got := r.rpc(sid, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "resources/list"}); len(got.body["result"].(map[string]any)["resources"].([]any)) != 3 {
		t.Errorf("resources %+v", got.body)
	}
	got := r.rpc(sid, map[string]any{"jsonrpc": "2.0", "id": 3, "method": "resources/read", "params": map[string]any{"uri": "ypm://queue"}})
	if text := got.body["result"].(map[string]any)["contents"].([]any)[0].(map[string]any)["text"]; text != `{"total":0}` {
		t.Errorf("queue %v", text)
	}
	got = r.rpc(sid, map[string]any{"jsonrpc": "2.0", "id": 4, "method": "resources/read", "params": map[string]any{"uri": "ypm://nothing"}})
	if got.body["error"].(map[string]any)["code"] != float64(CodeInvalidParams) {
		t.Errorf("unknown %+v", got.body)
	}
}

// Pages elsewhere, a forged null origin, and a wrong token are refused; a
// local origin is let in.
func TestStrangersAreRefused(t *testing.T) {
	r := serve(t, func(c *Config) { c.RequireAuth = true })
	token := r.m.Core.Config().Token
	auth := map[string]string{"Authorization": "Bearer " + token}
	ping := map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}
	for origin, want := range map[string]int{"https://evil.example": 403, "null": 403, "http://localhost:3000": 200, "http://127.0.0.1": 200} {
		h := map[string]string{"Origin": origin, "Authorization": auth["Authorization"]}
		if got := r.send("POST", "/mcp", "", h, ping); got.status != want {
			t.Errorf("origin %s: %d", origin, got.status)
		}
	}
	if got := r.send("POST", "/mcp", "", map[string]string{"Authorization": "Bearer wrong"}, ping); got.status != 401 {
		t.Errorf("wrong token: %d", got.status)
	}
	if got := r.send("POST", "/mcp", "", nil, ping); got.status != 401 {
		t.Errorf("no token: %d", got.status)
	}
	if got := r.send("POST", "/mcp", "", auth, ping); got.status != 200 {
		t.Errorf("token: %d", got.status)
	}
}

// A POST not of JSON runs nothing.
func TestOnlyJSONIsTaken(t *testing.T) {
	r := serve(t, nil)
	got := r.send("POST", "/mcp", "", map[string]string{"Content-Type": "text/plain"}, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": "get_now_playing"}})
	if got.status != 415 {
		t.Errorf("text/plain: %d", got.status)
	}
	v, _ := toolText(t, r.rpc("", map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/call", "params": map[string]any{"name": "get_now_playing"}}))
	if v["calls"] != 1.0 {
		t.Errorf("the refused call ran: %+v", v)
	}
}

// The protocol's errors: bad JSON, an unknown method, a notification, a
// batch, an unknown version, a call with no name, an unknown tool, an
// empty batch.
func TestTheProtocolsAnswers(t *testing.T) {
	r := serve(t, nil)
	if got := r.send("POST", "/mcp", "", nil, "{nope"); got.status != 400 || got.body["error"].(map[string]any)["code"] != float64(CodeParse) {
		t.Errorf("bad json %+v", got)
	}
	code := func(got reply) any { return got.body["error"].(map[string]any)["code"] }
	if c := code(r.rpc("", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "nope"})); c != float64(CodeMethodNotFound) {
		t.Errorf("unknown method %v", c)
	}
	if got := r.rpc("", map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"}); got.status != 202 {
		t.Errorf("notification %d", got.status)
	}
	batch := r.send("POST", "/mcp", "", nil, []any{
		map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"},
		map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"},
		map[string]any{"jsonrpc": "2.0", "id": 2, "method": "ping"},
	})
	if batch.status != 200 || len(batch.list) != 2 {
		t.Errorf("batch %+v", batch)
	}
	init := r.rpc("", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{"protocolVersion": "1999-01-01"}})
	if v := init.body["result"].(map[string]any)["protocolVersion"]; v != ProtocolVersion {
		t.Errorf("version %v", v)
	}
	if c := code(r.rpc("", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{}})); c != float64(CodeInvalidParams) {
		t.Errorf("no name %v", c)
	}
	if _, isErr := toolText(t, r.rpc("", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": "nope"}})); !isErr {
		t.Error("unknown tool not an error result")
	}
	if got := r.send("POST", "/mcp", "", nil, []any{}); got.status != 400 {
		t.Errorf("empty batch %d", got.status)
	}
}

// /health answers, another path is not found, PUT not allowed.
func TestTheRoutes(t *testing.T) {
	r := serve(t, nil)
	if got := r.send("GET", "/health", "", nil, nil); got.status != 200 || got.body["app"] != "yesplaymusic" {
		t.Errorf("health %+v", got)
	}
	if got := r.send("GET", "/else", "", nil, nil); got.status != 404 {
		t.Errorf("else %d", got.status)
	}
	if got := r.send("PUT", "/mcp", "", nil, nil); got.status != 405 {
		t.Errorf("put %d", got.status)
	}
}

// DELETE ends a session; an unknown one is not found, and calls without
// one register none.
func TestSessions(t *testing.T) {
	r := serve(t, nil)
	sid := r.initialize()
	if r.m.Core.Sessions() != 1 {
		t.Fatal("not registered")
	}
	r.send("DELETE", "/mcp", sid, nil, nil)
	if r.m.Core.Sessions() != 0 {
		t.Error("not ended")
	}
	if got := r.rpc(sid, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "ping"}); got.status != 404 {
		t.Errorf("ended session %d", got.status)
	}
	if got := r.rpc("", map[string]any{"jsonrpc": "2.0", "id": 2, "method": "ping"}); got.status != 200 || got.session != "" || r.m.Core.Sessions() != 0 {
		t.Errorf("no session %+v", got)
	}
	// After a restart the old session is unknown, and initializing again
	// works.
	r.initialize()
	r.m.Stop()
	r.m.Apply(r.m.Core.Config())
	http.DefaultClient.CloseIdleConnections()
	if got := r.rpc(sid, map[string]any{"jsonrpc": "2.0", "id": 3, "method": "ping"}); got.status != 404 {
		t.Errorf("after restart %d", got.status)
	}
	r.initialize()
}

// An idle session is dropped.
func TestAnIdleSessionIsDropped(t *testing.T) {
	r := serve(t, nil)
	now := time.Now()
	r.m.Core.Now = func() time.Time { return now }
	r.initialize()
	now = now.Add(SessionIdle + time.Minute)
	r.m.Core.DropIdle()
	if r.m.Core.Sessions() != 0 {
		t.Error("idle session kept")
	}
}

// Turned off, the port is free again.
func TestStoppingFreesThePort(t *testing.T) {
	r := serve(t, nil)
	c := r.m.Core.Config()
	c.Enabled = false
	r.m.Apply(c)
	ln, err := net.Listen("tcp", "127.0.0.1:"+itoa(c.Port))
	if err != nil {
		t.Fatalf("port held: %v", err)
	}
	ln.Close()
	if r.m.Running() {
		t.Error("still running")
	}
}

// A port taken is told.
func TestATakenPortIsTold(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	m := &HTTPServer{Core: NewServer(NewRegistry(nil), canAll{}, "1")}
	c := Defaults()
	c.Enabled, c.Port = true, ln.Addr().(*net.TCPAddr).Port
	m.Apply(c)
	if m.Err() == nil || m.Running() {
		t.Error("a taken port started")
	}
}
