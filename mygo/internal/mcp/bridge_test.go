package mcp

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"time"
)

const (
	initLine = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`
	ackLine  = `{"jsonrpc":"2.0","method":"notifications/initialized"}`
	listLine = `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`
)

func bridged(t *testing.T, b *Bridge, lines ...string) []map[string]any {
	t.Helper()
	var out strings.Builder
	if err := b.Run(context.Background(), strings.NewReader(strings.Join(lines, "\n")+"\n"), &out); err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		if l == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("%q: %v", l, err)
		}
		got = append(got, m)
	}
	return got
}

func TestTheBridgePassesLinesBothWays(t *testing.T) {
	var cfg Config
	r := serve(t, func(c *Config) { c.RequireAuth, c.Token = true, "tok"; cfg = *c })
	port, _ := strconv.Atoi(r.base[strings.LastIndex(r.base, ":")+1:])
	b := ParseBridge([]string{"--port", strconv.Itoa(port), "--token", "tok", "--no-auto-launch"}, func(string) string { return "" })
	got := bridged(t, b, initLine, ackLine, listLine)
	if len(got) != 2 || got[0]["id"] != 1.0 || got[1]["id"] != 2.0 {
		t.Fatalf("got %v", got)
	}
	if _, ok := got[1]["result"].(map[string]any)["tools"]; !ok {
		t.Fatalf("no tools in %v", got[1])
	}

	// The app restarts: the old session is gone, and the bridge starts another.
	r.m.Stop()
	r.m.Apply(cfg.Normalized())
	got = bridged(t, b, listLine)
	if len(got) != 1 || got[0]["result"] == nil {
		t.Fatalf("after a restart: %v", got)
	}

	bad := ParseBridge([]string{"--port", strconv.Itoa(port)}, func(string) string { return "" })
	got = bridged(t, bad, initLine)
	if e, _ := got[0]["error"].(map[string]any); e == nil || e["code"] != -32000.0 {
		t.Fatalf("without the token: %v", got)
	}
}

func TestTheBridgeSaysWhenTheAppIsAway(t *testing.T) {
	port := freePort(t)
	launched := 0
	b := ParseBridge([]string{"--port", strconv.Itoa(port)}, func(string) string { return "" })
	b.Launch = func() error { launched++; return nil }
	b.Wait = time.Millisecond
	got := bridged(t, b, initLine, ackLine)
	e, _ := got[0]["error"].(map[string]any)
	if len(got) != 1 || e == nil || e["code"] != -32001.0 || !strings.Contains(e["message"].(string), "127.0.0.1:"+strconv.Itoa(port)) {
		t.Fatalf("got %v", got)
	}
	if launched != 1 {
		t.Fatalf("launched %d times, want 1", launched)
	}
}

func TestTheBridgeReadsItsPortFromTheEnvironment(t *testing.T) {
	b := ParseBridge(nil, func(k string) string { return map[string]string{"YPM_MCP_PORT": "18931", "YPM_MCP_TOKEN": "x"}[k] })
	if b.Port != 18931 || b.Token != "x" || !NoLaunch([]string{"--no-auto-launch"}) || NoLaunch(nil) {
		t.Fatalf("%+v", b)
	}
}

func TestTheStdioConfigRunsTheApp(t *testing.T) {
	c := Config{Port: 18931, RequireAuth: true, Token: "tok"}
	var v struct {
		MCPServers map[string]struct {
			Command string   `json:"command"`
			Args    []string `json:"args"`
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal([]byte(c.StdioBridgeConfig("/Apps/YPM")), &v); err != nil {
		t.Fatal(err)
	}
	s := v.MCPServers["yesplaymusic"]
	if s.Command != "/Apps/YPM" || strings.Join(s.Args, " ") != "--mcp-stdio --port 18931 --token tok" {
		t.Fatalf("%+v", s)
	}
	c.RequireAuth = false
	if strings.Contains(c.StdioBridgeConfig("x"), "--token") {
		t.Fatal("a token without auth")
	}
}
