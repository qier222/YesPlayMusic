package mcp

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
)

// What isn't an object reads as the defaults.
func TestAnythingElseReadsAsTheDefaults(t *testing.T) {
	for _, raw := range []string{``, `null`, `"x"`, `[1]`} {
		if got := ParseConfig(json.RawMessage(raw)); got != Defaults() {
			t.Errorf("%s read %+v", raw, got)
		}
	}
}

// Ports are read from strings, cut to a whole number and kept in range.
func TestPortsAreReadAndKeptInRange(t *testing.T) {
	for raw, want := range map[string]int{`"20000"`: 20000, `80`: 1024, `99999`: 65535, `"abc"`: DefaultPort, `20000.7`: 20000} {
		if got := ParseConfig(json.RawMessage(`{"port":` + raw + `}`)).Port; got != want {
			t.Errorf("port %s read %d", raw, got)
		}
	}
	if got := (Config{Port: 1}).Normalized().Port; got != 1024 {
		t.Errorf("port 1 kept as %d", got)
	}
}

// Lazy mode is on until turned off; the other switches only by a true.
func TestTheSwitchesDefaultAsFlutters(t *testing.T) {
	c := ParseConfig(json.RawMessage(`{}`))
	if !c.Lazy || c.Enabled || c.ReadOnly || c.RequireAuth {
		t.Errorf("defaults %+v", c)
	}
	if ParseConfig(json.RawMessage(`{"lazyLoading":false}`)).Lazy {
		t.Error("lazy not turned off")
	}
	if ParseConfig(json.RawMessage(`{"enabled":"true"}`)).Enabled {
		t.Error("a string enabled it")
	}
	if ParseConfig(json.RawMessage(`{"token":123}`)).Token != "" {
		t.Error("a number token kept")
	}
}

// The setup is written as Flutter's and read back the same.
func TestTheConfigRoundTrips(t *testing.T) {
	c := Config{Enabled: true, Port: 20001, Lazy: false, ReadOnly: true, RequireAuth: true, Token: "t0k"}
	b, _ := json.Marshal(c)
	if string(b) != `{"enabled":true,"port":20001,"lazyLoading":false,"readOnly":true,"requireAuth":true,"token":"t0k"}` {
		t.Errorf("written %s", b)
	}
	if back := ParseConfig(b); back != c {
		t.Errorf("read back %+v", back)
	}
}

// Tokens are 32 hex digits, each new; asking for one gives one.
func TestTokens(t *testing.T) {
	a, b := NewToken(), NewToken()
	if !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(a) || a == b {
		t.Errorf("tokens %s %s", a, b)
	}
	if c := (Config{RequireAuth: true}).Normalized(); len(c.Token) != 32 {
		t.Errorf("no token made: %+v", c)
	}
	if got := (Config{Token: "abcdefgh-not-a-real-token-wxyz"}).MaskedToken(); got != "abcdefgh••••••••wxyz" {
		t.Errorf("masked %s", got)
	}
}

// The client's setup carries the token only when one is asked for.
func TestTheClientConfigCarriesTheTokenWhenAsked(t *testing.T) {
	c := Config{Port: 20001, Token: "t0k"}
	if got := c.HTTPClientConfig(); !strings.Contains(got, `"url": "http://127.0.0.1:20001/mcp"`) || strings.Contains(got, "headers") {
		t.Errorf("without auth %s", got)
	}
	c.RequireAuth = true
	if got := c.HTTPClientConfig(); !strings.Contains(got, `"Authorization": "Bearer t0k"`) {
		t.Errorf("with auth %s", got)
	}
}

// Answers, errors and notifications are shaped as JSON-RPC's; a tool's
// text is its string, or its JSON, and an error is marked.
func TestTheMessagesShapes(t *testing.T) {
	b, _ := json.Marshal(Result(1, map[string]any{"a": 1}))
	if string(b) != `{"id":1,"jsonrpc":"2.0","result":{"a":1}}` {
		t.Errorf("result %s", b)
	}
	b, _ = json.Marshal(Failure(1, CodeInternal, "x"))
	if string(b) != `{"error":{"code":-32603,"message":"x"},"id":1,"jsonrpc":"2.0"}` {
		t.Errorf("error %s", b)
	}
	if _, ok := Notification("n")["params"]; ok {
		t.Error("notification has params")
	}
	s := ToolResult("hi", false)
	if s["content"].([]map[string]any)[0]["text"] != "hi" || s["isError"] != nil {
		t.Errorf("string %+v", s)
	}
	j := ToolResult(map[string]any{"a": 1}, true)
	if j["content"].([]map[string]any)[0]["text"] != `{"a":1}` || j["isError"] != true {
		t.Errorf("json %+v", j)
	}
	img := ToolResult(Image{Data: "x", Bytes: []byte{1, 2}, Mime: "image/png"}, false)
	if c := img["content"].([]map[string]any); len(c) != 2 || c[1]["data"] != "AQI=" {
		t.Errorf("image %+v", img)
	}
}

// The command comes before its arguments, as people write them.
func TestTheBridgeConfigBeginsWithItsCommand(t *testing.T) {
	s := Config{}.StdioBridgeConfig("/app")
	if c, a := strings.Index(s, `"command"`), strings.Index(s, `"args"`); c < 0 || a < c {
		t.Errorf("config %s", s)
	}
}
