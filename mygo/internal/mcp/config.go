// Package mcp answers the Model Context Protocol as Flutter's in-app server
// does: JSON-RPC over Streamable HTTP, its tools exposed at once or found
// on demand. It knows nothing of the network; platform serves it.
package mcp

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
)

// DefaultPort is the port the server listens on until the user picks one.
const DefaultPort = 18888

// Config is how the server is set up, kept as Flutter keeps it in the
// "mcp" field of prefs.json.
type Config struct {
	Enabled bool `json:"enabled"`
	Port    int  `json:"port"`
	// Lazy exposes the core tools and finds the others on demand.
	Lazy bool `json:"lazyLoading"`
	// ReadOnly blocks the tools that change the user's data.
	ReadOnly    bool   `json:"readOnly"`
	RequireAuth bool   `json:"requireAuth"`
	Token       string `json:"token"`
}

// Defaults is the setup before the user changes anything.
func Defaults() Config { return Config{Port: DefaultPort, Lazy: true} }

// ParseConfig reads the setup kept, defaults filling what is missing.
func ParseConfig(raw json.RawMessage) Config {
	c := Defaults()
	var m map[string]any
	if json.Unmarshal(raw, &m) != nil || m == nil {
		return c
	}
	c.Enabled = m["enabled"] == true
	switch p := m["port"].(type) {
	case float64:
		c.Port = int(p)
	case string:
		if n, err := strconv.Atoi(p); err == nil {
			c.Port = n
		}
	}
	c.Port = ClampPort(c.Port)
	c.Lazy = m["lazyLoading"] != false
	c.ReadOnly = m["readOnly"] == true
	c.RequireAuth = m["requireAuth"] == true
	if t, ok := m["token"].(string); ok {
		c.Token = t
	}
	return c
}

// ClampPort keeps a port among those an app may take.
func ClampPort(p int) int { return min(max(p, 1024), 65535) }

// Normalized gives a token to a setup that asks for one and has none.
func (c Config) Normalized() Config {
	c.Port = ClampPort(c.Port)
	if c.RequireAuth && c.Token == "" {
		c.Token = NewToken()
	}
	return c
}

// Endpoint is where clients reach the server.
func (c Config) Endpoint() string { return fmt.Sprintf("http://127.0.0.1:%d/mcp", c.Port) }

// NewToken makes a random token of 32 hex digits.
func NewToken() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// MaskedToken shows the start and end of the token only.
func (c Config) MaskedToken() string {
	if len(c.Token) < 12 {
		return c.Token
	}
	return c.Token[:8] + "••••••••" + c.Token[len(c.Token)-4:]
}

// HTTPClientConfig is what a Streamable HTTP client, as Cursor or Claude,
// is given to reach the server.
func (c Config) HTTPClientConfig() string {
	server := map[string]any{"url": c.Endpoint()}
	if c.RequireAuth && c.Token != "" {
		server["headers"] = map[string]string{"Authorization": "Bearer " + c.Token}
	}
	return indent(map[string]any{"mcpServers": map[string]any{"yesplaymusic": server}})
}

func indent(v any) string {
	b, _ := json.MarshalIndent(v, "", "  ")
	return string(b)
}
