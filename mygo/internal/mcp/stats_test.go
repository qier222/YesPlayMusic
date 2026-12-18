package mcp

import (
	"slices"
	"testing"
)

type recorder struct{ told []string }

func (r *recorder) MCPSession(client string) { r.told = append(r.told, "session "+client) }
func (r *recorder) RecordMCPCall(tool string, failed bool) {
	if failed {
		tool += " failed"
	}
	r.told = append(r.told, "call "+tool)
}

// The stats hear of a client connecting, by its name, and of each tool call,
// failed or not.
func TestTheStatsHearOfUse(t *testing.T) {
	r := &recorder{}
	s := NewServer(NewRegistry(testTools()), canAll{}, "3.1.1")
	s.Stats = r
	ss, _, _ := s.SessionFor("", true)
	rpc := func(method string, params map[string]any) {
		s.Dispatch(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params}, ss)
	}
	rpc("initialize", map[string]any{"protocolVersion": ProtocolVersion, "clientInfo": map[string]any{"name": "Claude"}})
	rpc("tools/call", map[string]any{"name": "get_now_playing"})
	rpc("tools/call", map[string]any{"name": "no_such_tool"})
	want := []string{"session Claude", "call get_now_playing", "call no_such_tool failed"}
	if !slices.Equal(r.told, want) {
		t.Errorf("told %q, want %q", r.told, want)
	}
}
