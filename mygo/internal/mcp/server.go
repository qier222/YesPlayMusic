package mcp

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"slices"
	"sync"
	"time"
)

// SessionIdle is how long a session with no channel and no request lives.
var SessionIdle = 30 * time.Minute

// Server answers MCP's methods for its sessions.
type Server struct {
	Registry *Registry
	Env      Env
	Version  string
	// Now is the clock; tests set it.
	Now func() time.Time
	// Stats hears of clients connecting and of tool calls, for the
	// anonymous stats: the client's name and the tool's, nothing more.
	Stats Stats

	mu       sync.Mutex
	config   Config
	sessions map[string]*Session
}

// Stats is told of MCP use, as analytics.Client is.
type Stats interface {
	MCPSession(client string)
	RecordMCPCall(tool string, failed bool)
}

// NewServer answers with the tools of registry.
func NewServer(r *Registry, env Env, version string) *Server {
	return &Server{Registry: r, Env: env, Version: version, Now: time.Now, config: Defaults(), sessions: map[string]*Session{}}
}

// Config is the setup the server follows.
func (s *Server) Config() Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.config
}

// Configure follows a new setup, telling clients when their tools change.
func (s *Server) Configure(c Config) {
	s.mu.Lock()
	prev := s.config
	s.config = c
	s.mu.Unlock()
	if prev.Lazy != c.Lazy || prev.ReadOnly != c.ReadOnly {
		s.ToolsChanged()
	}
}

// ToolsChanged tells every session to list its tools again.
func (s *Server) ToolsChanged() {
	for _, ss := range s.all() {
		ss.Notify("notifications/tools/list_changed")
	}
}

// KeepAlive pings every channel, and drops sessions long idle.
func (s *Server) KeepAlive() {
	for _, ss := range s.all() {
		ss.KeepAlive()
	}
	s.DropIdle()
}

func (s *Server) all() []*Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]*Session, 0, len(s.sessions))
	for _, ss := range s.sessions {
		out = append(out, ss)
	}
	return out
}

// Sessions is how many sessions there are.
func (s *Server) Sessions() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.sessions)
}

// DropIdle removes the sessions with no channel and no request for long.
func (s *Server) DropIdle() {
	now := s.Now()
	s.mu.Lock()
	var idle []*Session
	for id, ss := range s.sessions {
		ss.mu.Lock()
		gone := len(ss.streams) == 0 && now.Sub(ss.lastSeen) > SessionIdle
		ss.mu.Unlock()
		if gone {
			delete(s.sessions, id)
			idle = append(idle, ss)
		}
	}
	s.mu.Unlock()
	for _, ss := range idle {
		ss.close()
	}
}

// Close ends every session.
func (s *Server) Close() {
	s.mu.Lock()
	all := s.sessions
	s.sessions = map[string]*Session{}
	s.mu.Unlock()
	for _, ss := range all {
		ss.close()
	}
}

// SessionFor is the session of a request: the one of its ID; for an
// initialize, a new one, registered; with no ID, a passing one, not
// registered, for clients that keep none. ok is false for an ID unknown,
// which the client meets by initializing again.
func (s *Server) SessionFor(id string, initialize bool) (ss *Session, registered, ok bool) {
	now := s.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	if id != "" {
		if ss := s.sessions[id]; ss != nil {
			ss.seen(now)
			return ss, true, true
		}
		if !initialize {
			return nil, false, false
		}
	}
	if !initialize {
		return newSession(newID(), now), false, true
	}
	ss = newSession(newID(), now)
	s.sessions[ss.ID] = ss
	return ss, true, true
}

// Known is the registered session of an ID, nil for none.
func (s *Server) Known(id string) *Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	ss := s.sessions[id]
	if ss != nil {
		ss.seen(s.Now())
	}
	return ss
}

// End removes a session.
func (s *Server) End(id string) {
	s.mu.Lock()
	ss := s.sessions[id]
	delete(s.sessions, id)
	s.mu.Unlock()
	if ss != nil {
		ss.close()
	}
}

func newID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return "ypm_" + hex.EncodeToString(b)
}

// Dispatch answers one message; nil for a notification.
func (s *Server) Dispatch(msg map[string]any, ss *Session) map[string]any {
	id, hasID := msg["id"]
	method, _ := msg["method"].(string)
	if method == "" {
		if !hasID {
			return nil
		}
		return Failure(id, CodeInvalidRequest, "Missing method")
	}
	params, _ := msg["params"].(map[string]any)
	if params == nil {
		params = map[string]any{}
	}
	if !hasID {
		if method == "notifications/initialized" {
			ss.mu.Lock()
			ss.initialized = true
			ss.mu.Unlock()
		}
		return nil
	}
	result, err := s.method(method, params, ss)
	if err != nil {
		if e, ok := err.(*Error); ok {
			return Failure(id, e.Code, e.Message)
		}
		return Failure(id, CodeInternal, err.Error())
	}
	return Result(id, result)
}

func (s *Server) method(method string, params map[string]any, ss *Session) (any, error) {
	c := s.Config()
	switch method {
	case "initialize":
		return s.initialize(params, ss, c), nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return map[string]any{"tools": s.Registry.List(s.Env, c, ss)}, nil
	case "tools/call":
		name, _ := params["name"].(string)
		if name == "" {
			return nil, &Error{CodeInvalidParams, `Missing tool "name".`}
		}
		args, _ := params["arguments"].(map[string]any)
		if args == nil {
			args = map[string]any{}
		}
		res := s.Registry.CallTool(name, args, &Call{Config: c, Session: ss, Registry: s.Registry, Env: s.Env})
		if s.Stats != nil {
			s.Stats.RecordMCPCall(name, res["isError"] == true)
		}
		return res, nil
	case "resources/list":
		return map[string]any{"resources": Resources}, nil
	case "resources/read":
		uri, _ := params["uri"].(string)
		if uri == "" {
			return nil, &Error{CodeInvalidParams, `Missing resource "uri".`}
		}
		reader, ok := s.Env.(ResourceReader)
		if !ok {
			return nil, &Error{CodeInvalidParams, "Unknown resource URI: " + uri}
		}
		data, found := reader.Resource(uri)
		if !found {
			return nil, &Error{CodeInvalidParams, "Unknown resource URI: " + uri}
		}
		return map[string]any{"contents": []map[string]any{{"uri": uri, "mimeType": "application/json", "text": jsonText(data)}}}, nil
	}
	return nil, &Error{CodeMethodNotFound, fmt.Sprintf("Method not found: %s", method)}
}

func (s *Server) initialize(params map[string]any, ss *Session, c Config) map[string]any {
	ss.mu.Lock()
	ss.initialized = true
	ss.mu.Unlock()
	if s.Stats != nil {
		info, _ := params["clientInfo"].(map[string]any)
		name, _ := info["name"].(string)
		s.Stats.MCPSession(name)
	}
	version, _ := params["protocolVersion"].(string)
	if !slices.Contains(SupportedVersions, version) {
		version = ProtocolVersion
	}
	instructions := "YesPlayMusic MCP Server (full-exposure mode). All tools supported by currently loaded music sources are available directly."
	if c.Lazy {
		instructions = "YesPlayMusic MCP Server (lazy-loading mode). Core playback/search/queue tools are directly available. Call ypm_discover_tools(category or query) to inspect and unlock additional toolsets (lyrics, playlist, library, discovery, radio, comments, sources, navigation), then call them directly or via ypm_call_tool."
	}
	return map[string]any{
		"protocolVersion": version,
		"capabilities":    map[string]any{"tools": map[string]any{"listChanged": true}, "resources": map[string]any{}},
		"serverInfo":      map[string]any{"name": "yesplaymusic", "version": s.Version},
		"instructions":    instructions,
	}
}
