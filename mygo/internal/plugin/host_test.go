package plugin

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// startJS runs a plugin made of index.js and the given manifest fields.
func startJS(t *testing.T, js string, manifest map[string]any, mod func(*Options)) *Runtime {
	t.Helper()
	tmp := t.TempDir()
	dir := filepath.Join(tmp, "plugin")
	_ = os.MkdirAll(dir, 0o755)
	if err := os.WriteFile(filepath.Join(dir, "index.js"), []byte(js), 0o644); err != nil {
		t.Fatal(err)
	}
	m := map[string]any{"id": "test", "name": "Test"}
	for k, v := range manifest {
		m[k] = v
	}
	b, _ := json.Marshal(m)
	man, err := ParseManifest(b)
	if err != nil {
		t.Fatal(err)
	}
	o := Options{Manifest: man, Dir: dir, DataDir: filepath.Join(tmp, "data")}
	if mod != nil {
		mod(&o)
	}
	r, err := Start(o)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	if _, err := r.Load(); err != nil {
		t.Fatal(err)
	}
	return r
}

const engineJS = `
export function engine() { return [typeof std, typeof os, typeof require, typeof process].join(); }
export function hog() { const a = []; for (;;) a.push(new Array(1e5).fill(1)); }
export function thrown() { throw new TypeError("bad"); }
`

func TestEngineHasNoFilesOrProcesses(t *testing.T) {
	r := startJS(t, engineJS, nil, nil)
	if v := call(t, r, "engine", nil); v != "undefined,undefined,undefined,undefined" {
		t.Errorf("engine = %v", v)
	}
	if e := callErr(t, r, "thrown", nil); e.Message != "bad" || e.Stack == "" {
		t.Errorf("thrown = %+v", e)
	}
}

func TestEngineMemoryLimitDisablesThePlugin(t *testing.T) {
	r := startJS(t, engineJS, nil, func(o *Options) { o.MemoryLimit = 16 << 20 })
	if e := callErr(t, r, "hog", nil); e.Reason != OutOfMemory {
		t.Errorf("hog = %+v", e)
	}
	if r.Broken() == nil || r.Broken().Reason != OutOfMemory {
		t.Errorf("broken = %v", r.Broken())
	}
}

const playerJS = `
export async function play() { return await host.player.play(); }
export async function pause() { return await host.player.pause(); }
export async function current() { return await host.player.current(); }
export async function lyrics() { return await host.player.lyrics(); }
`

func playerRuntime(t *testing.T, player []any) (*Runtime, func() []string) {
	var mu sync.Mutex
	var asks []string
	r := startJS(t, playerJS, map[string]any{"id": "bridge.test", "permissions": map[string]any{"player": player}}, func(o *Options) {
		o.Ask = func(op string, _ map[string]any) (any, error) {
			mu.Lock()
			asks = append(asks, op)
			mu.Unlock()
			if op == "player.current" {
				return map[string]any{"track": nil, "playing": false, "position": 0, "updatedAt": 1795952400000}, nil
			}
			return map[string]any{"track": nil, "loading": false, "lyrics": nil}, nil
		}
	})
	return r, func() []string { mu.Lock(); defer mu.Unlock(); return append([]string(nil), asks...) }
}

func TestPlayerPermissionsAreCheckedBeforeAsking(t *testing.T) {
	r, asks := playerRuntime(t, []any{})
	for _, op := range []string{"current", "lyrics", "play", "pause"} {
		if e := callErr(t, r, op, nil); !strings.Contains(e.Message, "missing player permission") {
			t.Errorf("%s: %q", op, e.Message)
		}
	}
	if len(asks()) != 0 {
		t.Errorf("asked %v", asks())
	}
}

func TestPlayerStateAndLyricsAreSeparate(t *testing.T) {
	r, asks := playerRuntime(t, []any{"state"})
	v := call(t, r, "current", nil).(map[string]any)
	if v["position"] != 0.0 || v["updatedAt"] != 1795952400000.0 {
		t.Errorf("current = %v", v)
	}
	callErr(t, r, "lyrics", nil)
	callErr(t, r, "play", nil)
	callErr(t, r, "pause", nil)
	if !reflect.DeepEqual(asks(), []string{"player.current"}) {
		t.Errorf("asks = %v", asks())
	}
	r, asks = playerRuntime(t, []any{"lyrics"})
	if v := call(t, r, "lyrics", nil); !reflect.DeepEqual(v, map[string]any{"track": nil, "loading": false, "lyrics": nil}) {
		t.Errorf("lyrics = %v", v)
	}
	callErr(t, r, "current", nil)
	if !reflect.DeepEqual(asks(), []string{"player.lyrics"}) {
		t.Errorf("asks = %v", asks())
	}
}

func TestIPCNamesAndPermissions(t *testing.T) {
	win := runtime.GOOS == "windows"
	for name, want := range map[string]bool{"discord-ipc-0": true, "snap.discord/discord-ipc-0": !win,
		"../x": false, "a/../b": false, "/tmp/x": false, "": false} {
		if IPCNameValid(name) != want {
			t.Errorf("valid(%q) != %v", name, want)
		}
	}
	if !IPCAllowed("discord-ipc-3", []string{"discord-ipc-*"}) || IPCAllowed("discord-ipc-3/x", []string{"discord-ipc-*"}) ||
		IPCAllowed("docker.sock", []string{"discord-ipc-*"}) {
		t.Error("allowed")
	}
	env := map[string]string{"TMPDIR": "/t", "TMP": "/t"}
	if got := IPCDirs(func(k string) string { return env[k] }); !reflect.DeepEqual(got, []string{"/t", "/tmp"}) {
		t.Errorf("dirs = %v", got)
	}
}

var _ = time.Second
