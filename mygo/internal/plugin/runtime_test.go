package plugin

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

type fixture struct {
	t      *testing.T
	tmp    string
	server string
	logs   []string
	logMu  sync.Mutex
}

func newFixture(t *testing.T) *fixture {
	return &fixture{t: t, tmp: t.TempDir(), server: fixtureServer(t).URL}
}

func (f *fixture) start(mod func(*Options)) *Runtime {
	f.t.Helper()
	dir := writeFixture(f.t, filepath.Join(f.tmp, "plugins"), "fixture", nil)
	text, _ := os.ReadFile(filepath.Join(dir, "plugin.json"))
	m, err := ParseManifest(text)
	if err != nil {
		f.t.Fatal(err)
	}
	o := Options{
		Manifest: m, Dir: dir, DataDir: filepath.Join(f.tmp, "data"),
		Settings:    map[string]string{"server": f.server},
		CallTimeout: 10 * time.Second,
		Log: func(level, msg string) {
			f.logMu.Lock()
			f.logs = append(f.logs, level+" "+msg)
			f.logMu.Unlock()
		},
	}
	if mod != nil {
		mod(&o)
	}
	r, err := Start(o)
	if err != nil {
		f.t.Fatal(err)
	}
	f.t.Cleanup(r.Close)
	if _, err := r.Load(); err != nil {
		f.t.Fatal(err)
	}
	return r
}

func call(t *testing.T, r *Runtime, op string, params map[string]any) any {
	t.Helper()
	raw, err := r.Call(op, params)
	if err != nil {
		t.Fatalf("%s: %v", op, err)
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("%s: %v (%s)", op, err, raw)
	}
	return v
}

func callErr(t *testing.T, r *Runtime, op string, params map[string]any) *Error {
	t.Helper()
	_, err := r.Call(op, params)
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("%s: want a plugin error, got %v", op, err)
	}
	return e
}

func TestRuntimeLoadsAndListsExports(t *testing.T) {
	r := newFixture(t).start(nil)
	for _, name := range []string{"search", "misc", "store"} {
		if !strings.Contains(strings.Join(r.Exports(), ","), name) {
			t.Errorf("exports %v lack %s", r.Exports(), name)
		}
	}
}

func TestRuntimeFetchesThroughTheSettingHost(t *testing.T) {
	r := newFixture(t).start(nil)
	v := call(t, r, "search", map[string]any{"query": "晚風"}).(map[string]any)
	if got := v["tracks"].([]any)[0].(map[string]any)["name"]; got != "晚風|1" {
		t.Errorf("name = %v", got)
	}
}

func TestRuntimeCapturesConsole(t *testing.T) {
	f := newFixture(t)
	r := f.start(nil)
	call(t, r, "diagLog", nil)
	f.logMu.Lock()
	defer f.logMu.Unlock()
	if !strings.Contains(strings.Join(f.logs, "\n"), "log diag visible") {
		t.Errorf("logs = %q", f.logs)
	}
}

func TestRuntimeCacheInvalidateValidatesAndForwards(t *testing.T) {
	f := newFixture(t)
	var mu sync.Mutex
	var asks []map[string]any
	got := make(chan struct{}, 10)
	r := f.start(func(o *Options) {
		o.Ask = func(op string, a map[string]any) (any, error) {
			if op == "cache.invalidate" {
				mu.Lock()
				asks = append(asks, a)
				mu.Unlock()
				got <- struct{}{}
			}
			return nil, nil
		}
	})
	if v := call(t, r, "store", map[string]any{"v": "keep"}); v != nil {
		t.Fatalf("store = %v", v)
	}
	call(t, r, "cacheInvalidateAll", nil)
	<-got
	if asks[0]["paths"] != nil {
		t.Errorf("paths = %v", asks[0]["paths"])
	}
	if v := call(t, r, "store", map[string]any{"v": nil}); v != "keep" {
		t.Errorf("storage was touched: %v", v)
	}
	call(t, r, "cacheInvalidate", map[string]any{"value": []any{"home", "playlist/123"}})
	<-got
	if !reflect.DeepEqual(asks[1]["paths"], []string{"home", "playlist/123"}) {
		t.Errorf("paths = %v", asks[1]["paths"])
	}
	call(t, r, "cacheInvalidate", map[string]any{"value": []any{}})
	if e := callErr(t, r, "cacheInvalidate", map[string]any{"value": "nope"}); !strings.Contains(e.Message, "unsupported cache root") {
		t.Errorf("message = %q", e.Message)
	}
	if e := callErr(t, r, "cacheInvalidate", map[string]any{"value": 42}); !strings.Contains(e.Message, "expects no argument, a string, or an array of strings") {
		t.Errorf("message = %q", e.Message)
	}
	time.Sleep(20 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if len(asks) != 2 {
		t.Errorf("asks = %v", asks)
	}
}

func TestRuntimeEnforcesTheNetworkPermission(t *testing.T) {
	r := newFixture(t).start(nil)
	if e := callErr(t, r, "blocked", nil); !strings.Contains(e.Message, "example.com is not in") {
		t.Errorf("blocked: %q", e.Message)
	}
	if e := callErr(t, r, "redirectOut", nil); !strings.Contains(e.Message, "redirected to localhost") {
		t.Errorf("redirectOut: %q", e.Message)
	}
}

func TestRuntimeRedirectDropsCredentialsAcrossOrigins(t *testing.T) {
	f := newFixture(t)
	r := f.start(nil)
	v := call(t, r, "redirectCreds", map[string]any{"to": f.server + "/headers"})
	if !reflect.DeepEqual(v, map[string]any{"authorization": "Bearer t", "cookie": "s=1", "x-keep": "1"}) {
		t.Errorf("same origin: %v", v)
	}
	other := fixtureServer(t).URL
	v = call(t, r, "redirectCreds", map[string]any{"to": other + "/headers"})
	if !reflect.DeepEqual(v, map[string]any{"authorization": nil, "cookie": nil, "x-keep": "1"}) {
		t.Errorf("other origin: %v", v)
	}
}

func TestRuntimePostsFormsReadsBytesAndAborts(t *testing.T) {
	r := newFixture(t).start(nil)
	v := call(t, r, "post", nil).(map[string]any)
	if v["text"] != "a=1+2&b=%E4%B8%AD" || !strings.HasPrefix(v["ct"].(string), "application/x-www-form-urlencoded") {
		t.Errorf("post = %v", v)
	}
	if v := call(t, r, "bytes", nil); !reflect.DeepEqual(v, []any{0.0, 255.0, 128.0}) {
		t.Errorf("bytes = %v", v)
	}
	if v := call(t, r, "abort", nil); v != "AbortError" {
		t.Errorf("abort = %v", v)
	}
}

func TestRuntimeKeepsErrorCodes(t *testing.T) {
	r := newFixture(t).start(nil)
	if e := callErr(t, r, "needSignIn", nil); e.Code != "signIn" || e.Message != "请先登录" {
		t.Errorf("needSignIn = %+v", e)
	}
	if e := callErr(t, r, "nope", nil); e.Code != "unsupported" {
		t.Errorf("nope = %+v", e)
	}
}

func TestRuntimeStoragePersists(t *testing.T) {
	f := newFixture(t)
	r := f.start(nil)
	if v := call(t, r, "store", map[string]any{"v": 1}); v != nil {
		t.Errorf("first = %v", v)
	}
	if v := call(t, r, "store", map[string]any{"v": 2}); v != 1.0 {
		t.Errorf("second = %v", v)
	}
	r.Close()
	r = f.start(nil)
	if v := call(t, r, "store", map[string]any{"v": 3}); v != 2.0 {
		t.Errorf("after restart = %v", v)
	}
}

func TestRuntimeTimers(t *testing.T) {
	r := newFixture(t).start(nil)
	if v := call(t, r, "wait", map[string]any{"ms": 30}); v != 30.0 {
		t.Errorf("wait = %v", v)
	}
}

func TestRuntimeWebAPIsAndHostHelpers(t *testing.T) {
	r := newFixture(t).start(nil)
	want := map[string]any{
		"md5": "900150983cd24fb0d6963f7d28e17f72", "aes": "674c7ef38e78cabd9cec9c125823a639",
		"url": "https://a.com/p/b?x=1#h", "enc": "晚風🎵", "qs": "1,2", "t": "你好", "platform": "string",
	}
	if v := call(t, r, "misc", nil); !reflect.DeepEqual(v, want) {
		t.Errorf("misc = %v", v)
	}
}

func TestRuntimeTestConnectionMayReachTheUnsavedServer(t *testing.T) {
	f := newFixture(t)
	r := f.start(nil)
	other := strings.Replace(f.server, "127.0.0.1", "localhost", 1)
	callErr(t, r, "fetchAt", map[string]any{"url": other + "/bin"})
	v := call(t, r, "testConnection", map[string]any{"settings": map[string]any{"server": other}})
	if !strings.HasPrefix(v.(map[string]any)["message"].(string), "ok ") {
		t.Errorf("testConnection = %v", v)
	}
	callErr(t, r, "fetchAt", map[string]any{"url": other + "/bin"})
}

func TestRuntimeFilesStayInTheDataFolder(t *testing.T) {
	f := newFixture(t)
	r := f.start(nil)
	v := call(t, r, "files", nil).(map[string]any)
	files := filepath.Join(f.tmp, "data", "files")
	if v["bin"] != model.FileURL(filepath.Join(files, "covers", "a.jpg")) || v["text"] != model.FileURL(filepath.Join(files, "index.json")) {
		t.Errorf("uris = %v %v", v["bin"], v["text"])
	}
	if v["url"] != v["bin"] {
		t.Errorf("url = %v", v["url"])
	}
	if !reflect.DeepEqual(v["bad"], []any{true, true, true, true, true, true}) {
		t.Errorf("bad = %v", v["bad"])
	}
	if !reflect.DeepEqual(v["got"], []any{1.0, 2.0, 3.0}) || v["read"] != `{"a":"中"}` {
		t.Errorf("got = %v, read = %v", v["got"], v["read"])
	}
	if !reflect.DeepEqual(v["missing"], []any{nil, nil, nil}) || v["gone"] != nil {
		t.Errorf("missing = %v, gone = %v", v["missing"], v["gone"])
	}
	if b, _ := os.ReadFile(filepath.Join(files, "index.json")); string(b) != `{"a":"中"}` {
		t.Errorf("index.json = %s", b)
	}
	if _, err := os.Stat(filepath.Join(f.tmp, "data", "x")); err == nil {
		t.Error("wrote outside the files folder")
	}
}

func TestRuntimeModulesStayInsideThePlugin(t *testing.T) {
	r := newFixture(t).start(nil)
	if e := callErr(t, r, "escape", nil); !strings.Contains(e.Message, "outside the plugin") {
		t.Errorf("escape = %q", e.Message)
	}
}

func TestRuntimeCallTimeout(t *testing.T) {
	r := newFixture(t).start(func(o *Options) { o.CallTimeout = 200 * time.Millisecond })
	if e := callErr(t, r, "wait", map[string]any{"ms": 2000}); e.Reason != OpTimeout {
		t.Errorf("reason = %v", e.Reason)
	}
	if v := call(t, r, "wait", map[string]any{"ms": 1}); v != 1.0 {
		t.Errorf("after timeout = %v", v)
	}
}

func TestRuntimeStopsARunawayPlugin(t *testing.T) {
	r := newFixture(t).start(func(o *Options) { o.Slice = 300 * time.Millisecond })
	if e := callErr(t, r, "spin", nil); e.Reason != Runaway {
		t.Errorf("reason = %v", e.Reason)
	}
	if r.Broken() == nil {
		t.Error("not disabled")
	}
	callErr(t, r, "misc", nil)
}

func TestRuntimeLanguageFollowsTheApp(t *testing.T) {
	r := newFixture(t).start(nil)
	if err := os.WriteFile(filepath.Join(r.Dir(), "locales", "en.json"), []byte(`{"你好":"Hello"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ lang, want0, want1 string }{{"zh-CN", "zh-CN", "你好"}, {"en", "en", "Hello"}, {"ja", "ja", "你好"}} {
		r.SetLanguage(c.lang)
		if v := call(t, r, "lang", nil); !reflect.DeepEqual(v, []any{c.want0, c.want1}) {
			t.Errorf("%s: %v", c.lang, v)
		}
	}
}
