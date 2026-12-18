package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// StdioBridgeConfig is what a client that only speaks stdio is given: the
// app's own executable, run as a bridge to the HTTP server, which wakes the
// app when it isn't running.
func (c Config) StdioBridgeConfig(command string) string {
	args := []string{BridgeFlag, "--port", strconv.Itoa(c.Port)}
	if c.RequireAuth && c.Token != "" {
		args = append(args, "--token", c.Token)
	}
	return indent(map[string]any{"mcpServers": map[string]any{"yesplaymusic": struct {
		Command string   `json:"command"`
		Args    []string `json:"args"`
	}{command, args}}})
}

// BridgeFlag runs the executable as a stdio bridge instead of the app.
const BridgeFlag = "--mcp-stdio"

// Bridge passes JSON-RPC lines from stdin to the server on 127.0.0.1 and
// its answers back, as Flutter's bin/ypm_mcp_bridge.dart does.
type Bridge struct {
	Port  int
	Token string
	// Launch starts the app in the background; nil leaves it be.
	Launch func() error
	Client *http.Client
	// Wait is how long to wait for a launched app, between looks; 24 looks.
	Wait time.Duration

	session, lastInit string
	launched          bool
}

// ParseBridge reads the bridge's flags after BridgeFlag, and
// $YPM_MCP_PORT and $YPM_MCP_TOKEN before them.
func ParseBridge(args []string, getenv func(string) string) *Bridge {
	b := &Bridge{Port: DefaultPort, Token: getenv("YPM_MCP_TOKEN")}
	if p, err := strconv.Atoi(getenv("YPM_MCP_PORT")); err == nil {
		b.Port = p
	}
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--port":
			if i+1 < len(args) {
				i++
				if p, err := strconv.Atoi(args[i]); err == nil {
					b.Port = p
				}
			}
		case "--token":
			if i+1 < len(args) {
				i++
				b.Token = args[i]
			}
		}
	}
	return b
}

// NoLaunch reports whether args turned waking the app off.
func NoLaunch(args []string) bool {
	for _, a := range args {
		if a == "--no-auto-launch" {
			return true
		}
	}
	return false
}

func (b *Bridge) base() string { return "http://127.0.0.1:" + strconv.Itoa(b.Port) }

func (b *Bridge) healthy(ctx context.Context) bool {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, b.base()+"/health", nil)
	res, err := b.Client.Do(req)
	if err != nil {
		return false
	}
	res.Body.Close()
	return res.StatusCode == http.StatusOK
}

// ensure wakes the app, once, if it doesn't answer.
func (b *Bridge) ensure(ctx context.Context) {
	if b.launched {
		return
	}
	b.launched = true
	if b.healthy(ctx) || b.Launch == nil || b.Launch() != nil {
		return
	}
	for range 24 {
		select {
		case <-ctx.Done():
			return
		case <-time.After(b.Wait):
		}
		if b.healthy(ctx) {
			return
		}
	}
}

func (b *Bridge) post(ctx context.Context, body string) (int, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.base()+"/mcp", strings.NewReader(body))
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if b.Token != "" {
		req.Header.Set("Authorization", "Bearer "+b.Token)
	}
	if b.session != "" {
		req.Header.Set("Mcp-Session-Id", b.session)
	}
	res, err := b.Client.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer res.Body.Close()
	if sid := res.Header.Get("Mcp-Session-Id"); sid != "" {
		b.session = sid
	}
	data, err := io.ReadAll(res.Body)
	return res.StatusCode, string(data), err
}

// Run passes lines until in ends.
func (b *Bridge) Run(ctx context.Context, in io.Reader, out io.Writer) error {
	if b.Client == nil {
		// A kept connection outlives an app restart and fails the next
		// request; a new one per line costs little on 127.0.0.1.
		b.Client = &http.Client{Timeout: 5 * time.Minute, Transport: &http.Transport{DisableKeepAlives: true}}
	}
	if b.Wait == 0 {
		b.Wait = 350 * time.Millisecond
	}
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 64<<10), 16<<20)
	w := bufio.NewWriter(out)
	for sc.Scan() {
		if line := b.forward(ctx, strings.TrimSpace(sc.Text())); line != "" {
			w.WriteString(line + "\n")
			w.Flush()
		}
	}
	return sc.Err()
}

// forward sends one line and returns the line to answer, or "".
func (b *Bridge) forward(ctx context.Context, line string) string {
	if line == "" {
		return ""
	}
	var msg map[string]any
	var id any
	hasID := false
	if json.Unmarshal([]byte(line), &msg) == nil {
		id, hasID = msg["id"]
		if msg["method"] == "initialize" {
			// The client starts again: without the old session.
			b.lastInit, b.session = line, ""
		}
	}
	b.ensure(ctx)
	status, body, err := b.post(ctx, line)
	if err == nil && status == http.StatusNotFound && b.session != "" && b.lastInit != "" && b.lastInit != line {
		// The session went, as the app restarted: start one and try again.
		b.session = ""
		if _, _, err = b.post(ctx, b.lastInit); err == nil && b.session != "" {
			_, _, err = b.post(ctx, `{"jsonrpc":"2.0","method":"notifications/initialized"}`)
		}
		if err == nil {
			status, body, err = b.post(ctx, line)
		}
	}
	answer := func(code int, message string) string {
		if !hasID {
			return ""
		}
		v, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "error": map[string]any{"code": code, "message": message}})
		return string(v)
	}
	switch {
	case err != nil:
		return answer(-32001, fmt.Sprintf("Cannot connect to YesPlayMusic MCP Server on 127.0.0.1:%d (%v). Make sure YesPlayMusic is running and MCP Server is enabled in Settings.", b.Port, err))
	case status == http.StatusAccepted || strings.TrimSpace(body) == "":
		return ""
	case status >= 400:
		return answer(-32000, fmt.Sprintf("HTTP %d: %s", status, body))
	}
	return string(bytes.TrimSpace([]byte(body)))
}
