package mcp

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Heartbeat is how often the notification channels are pinged.
var Heartbeat = 25 * time.Second

// bodyLimit caps a request; Flutter reads any size, which a local
// client never needs.
const bodyLimit = 8 << 20

// HTTPServer serves MCP on 127.0.0.1 alone, as Flutter's: Streamable HTTP
// at /mcp, its notifications by server-sent events, and /health.
type HTTPServer struct {
	Core *Server
	// Changed is told when the server starts, stops, fails or its sessions
	// change; on any goroutine.
	Changed func()

	mu       sync.Mutex
	srv      *http.Server
	ln       net.Listener
	port     int
	err      error
	stopBeat chan struct{}
}

// Apply follows a setup: starting, moving to another port, or stopping.
func (m *HTTPServer) Apply(c Config) {
	m.Core.Configure(c)
	m.mu.Lock()
	running := m.srv != nil
	same := running && m.port == c.Port
	m.mu.Unlock()
	switch {
	case !c.Enabled:
		m.Stop()
	case !same:
		m.start(c.Port)
	default:
		m.changed()
	}
}

// Running tells whether the server listens; Err why it couldn't.
func (m *HTTPServer) Running() bool { m.mu.Lock(); defer m.mu.Unlock(); return m.srv != nil }

// Err is why the server could not start, nil when it did.
func (m *HTTPServer) Err() error { m.mu.Lock(); defer m.mu.Unlock(); return m.err }

func (m *HTTPServer) start(port int) {
	m.stop()
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	m.mu.Lock()
	if err != nil {
		m.err = err
		m.mu.Unlock()
		m.changed()
		return
	}
	srv := &http.Server{Handler: m, ReadHeaderTimeout: 10 * time.Second}
	stop := make(chan struct{})
	m.srv, m.ln, m.port, m.err, m.stopBeat = srv, ln, port, nil, stop
	m.mu.Unlock()
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			m.mu.Lock()
			m.err = err
			m.mu.Unlock()
			m.changed()
		}
	}()
	go func() {
		t := time.NewTicker(Heartbeat)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
				before := m.Core.Sessions()
				m.Core.KeepAlive()
				if m.Core.Sessions() != before {
					m.changed()
				}
			}
		}
	}()
	m.changed()
}

// Stop ends the sessions and closes the server.
func (m *HTTPServer) Stop() {
	m.stop()
	m.changed()
}

func (m *HTTPServer) stop() { m.stopWithin(2 * time.Second) }

// stopWithin gives the requests being answered some time to end.
func (m *HTTPServer) stopWithin(wait time.Duration) {
	m.mu.Lock()
	srv, ln, stop := m.srv, m.ln, m.stopBeat
	m.srv, m.ln, m.stopBeat, m.err = nil, nil, nil, nil
	m.mu.Unlock()
	if stop != nil {
		close(stop)
	}
	m.Core.Close()
	if srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), wait)
		defer cancel()
		if srv.Shutdown(ctx) != nil {
			_ = srv.Close()
		}
		// Shutdown misses a listener that Serve hasn't taken yet.
		_ = ln.Close()
	}
}

func (m *HTTPServer) changed() {
	if m.Changed != nil {
		m.Changed()
	}
}

func answerJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (m *HTTPServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Against a web page's cross-site requests and DNS rebinding.
	if o := r.Header.Get("Origin"); o != "" && !localOrigin(o) {
		answerJSON(w, http.StatusForbidden, map[string]any{"error": "Forbidden origin: " + o})
		return
	}
	if r.URL.Path == "/health" && r.Method == http.MethodGet {
		answerJSON(w, http.StatusOK, map[string]any{"ok": true, "app": "yesplaymusic", "protocolVersion": ProtocolVersion})
		return
	}
	if r.URL.Path != "/mcp" && r.URL.Path != "/" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	c := m.Core.Config()
	if c.RequireAuth && c.Token != "" {
		got, want := r.Header.Get("Authorization"), "Bearer "+c.Token
		if subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
			answerJSON(w, http.StatusUnauthorized, map[string]any{"error": "Unauthorized: invalid Bearer token"})
			return
		}
	}
	switch r.Method {
	case http.MethodPost:
		m.post(w, r)
	case http.MethodGet:
		m.events(w, r)
	case http.MethodDelete:
		if id := r.Header.Get("Mcp-Session-Id"); id != "" {
			m.Core.End(id)
			m.changed()
		}
		w.WriteHeader(http.StatusOK)
	default:
		w.Header().Set("Allow", "GET, POST, DELETE")
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func localOrigin(origin string) bool {
	// "null" is what opaque origins send, and any page can forge it.
	if origin == "null" {
		return false
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	switch strings.ToLower(u.Hostname()) {
	case "localhost", "127.0.0.1", "::1":
		return true
	}
	return false
}

func (m *HTTPServer) post(w http.ResponseWriter, r *http.Request) {
	// A browser sends text/plain across sites without asking first, so only
	// JSON is taken.
	if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/json" {
		answerJSON(w, http.StatusUnsupportedMediaType, Failure(nil, CodeInvalidRequest, "Content-Type must be application/json"))
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, bodyLimit+1))
	if err != nil || len(body) > bodyLimit {
		answerJSON(w, http.StatusBadRequest, Failure(nil, CodeParse, "request unreadable or too large"))
		return
	}
	var decoded any
	if err := json.Unmarshal(body, &decoded); err != nil {
		answerJSON(w, http.StatusBadRequest, Failure(nil, CodeParse, "Invalid JSON: "+err.Error()))
		return
	}
	isInit := func(v any) bool { o, ok := v.(map[string]any); return ok && o["method"] == "initialize" }
	initialize := isInit(decoded)
	if list, ok := decoded.([]any); ok {
		for _, v := range list {
			initialize = initialize || isInit(v)
		}
	}
	session, registered, ok := m.Core.SessionFor(r.Header.Get("Mcp-Session-Id"), initialize)
	if !ok {
		answerJSON(w, http.StatusNotFound, Failure(nil, CodeInvalidRequest, "Session not found"))
		return
	}
	if registered {
		w.Header().Set("Mcp-Session-Id", session.ID)
		if initialize {
			m.changed()
		}
	}
	switch v := decoded.(type) {
	case []any:
		if len(v) == 0 {
			answerJSON(w, http.StatusBadRequest, Failure(nil, CodeInvalidRequest, "Empty batch"))
			return
		}
		var replies []map[string]any
		for _, item := range v {
			msg, ok := item.(map[string]any)
			if !ok {
				replies = append(replies, Failure(nil, CodeInvalidRequest, "Invalid request"))
				continue
			}
			if reply := m.Core.Dispatch(msg, session); reply != nil {
				replies = append(replies, reply)
			}
		}
		if len(replies) == 0 {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		answerJSON(w, http.StatusOK, replies)
	case map[string]any:
		reply := m.Core.Dispatch(v, session)
		if reply == nil {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		answerJSON(w, http.StatusOK, reply)
	default:
		answerJSON(w, http.StatusBadRequest, Failure(nil, CodeInvalidRequest, "Expected JSON object"))
	}
}

func (m *HTTPServer) events(w http.ResponseWriter, r *http.Request) {
	id := r.Header.Get("Mcp-Session-Id")
	if id == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	session := m.Core.Known(id)
	if session == nil {
		answerJSON(w, http.StatusNotFound, Failure(nil, CodeInvalidRequest, "Session not found"))
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Mcp-Session-Id", session.ID)
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, ": connected\n\n")
	flusher.Flush()
	ch, detach := session.Attach()
	defer detach()
	m.changed()
	defer m.changed()
	rc := http.NewResponseController(w)
	for {
		select {
		case <-r.Context().Done():
			return
		case payload, open := <-ch:
			if !open {
				return
			}
			_ = rc.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if _, err := io.WriteString(w, payload); err != nil {
				return
			}
			if rc.Flush() != nil {
				return
			}
		}
	}
}
