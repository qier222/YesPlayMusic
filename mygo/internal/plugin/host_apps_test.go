package plugin

import (
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
)

const appsJS = `
export async function run({ command, args, input }) {
  const proc = host.spawn(command, args);
  if (input !== undefined) proc.write(input);
  proc.closeStdin();
  const lines = [];
  for (let l; (l = await proc.readLine()) !== null; ) lines.push(l);
  const code = await proc.wait();
  return { lines, code, err: proc.errorOutput(), pid: proc.pid > 0 };
}
export async function signIn() {
  return host.webSignIn({ url: "https://example.com/login", cookiesOf: "https://example.com", until: ["sid"] });
}
export async function qrSignIn() {
  host.signInPrompt({ qr: "https://example.com/code", text: "Scan it" });
  host.signInPrompt({ text: "Done" });
  host.signInPrompt();
  return "ok";
}
export async function badSignIn() {
  return host.webSignIn({ url: "https://example.com/login", cookiesOf: "https://elsewhere.org", until: ["sid"] });
}
`

func appsRuntime(t *testing.T, process []any, allow bool, ask func(string, map[string]any) (any, error)) *Runtime {
	return startJS(t, appsJS, map[string]any{"main": "index.js",
		"permissions": map[string]any{"network": []any{"example.com"}, "process": process}},
		func(o *Options) {
			o.AllowPrograms = allow
			if ask != nil {
				o.Ask = func(op string, args map[string]any) (any, error) { return ask(op, args) }
			}
		})
}

func TestSpawnPipesAndExitCode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs cat and sh")
	}
	r := appsRuntime(t, []any{"cat", "sh"}, true, nil)
	got := call(t, r, "run", map[string]any{"command": "cat", "args": []any{}, "input": "a\nb\n"}).(map[string]any)
	if !reflect.DeepEqual(got["lines"], []any{"a", "b"}) || got["code"] != float64(0) || got["pid"] != true {
		t.Fatal(got)
	}
	got = call(t, r, "run", map[string]any{"command": "sh", "args": []any{"-c", "echo oops >&2; exit 3"}}).(map[string]any)
	if got["code"] != float64(3) || !strings.Contains(got["err"].(string), "oops") {
		t.Fatal(got)
	}
}

func TestSpawnNeedsPermissionAndConsent(t *testing.T) {
	r := appsRuntime(t, []any{"cat"}, true, nil)
	if e := callErr(t, r, "run", map[string]any{"command": "sh", "args": []any{}}); !strings.Contains(e.Message, "process permission") {
		t.Fatal(e.Message)
	}
	off := appsRuntime(t, []any{"cat", "sh"}, false, nil)
	if e := callErr(t, off, "run", map[string]any{"command": "cat", "args": []any{}}); !strings.Contains(e.Message, "not allowed") {
		t.Fatal(e.Message)
	}
}

func TestWebSignInAsksTheApp(t *testing.T) {
	var asked []map[string]any
	var op string
	r := appsRuntime(t, nil, true, func(o string, a map[string]any) (any, error) {
		op = o
		asked = append(asked, a)
		return map[string]any{"cookie": "sid=1"}, nil
	})
	if got := call(t, r, "signIn", nil); !reflect.DeepEqual(got, map[string]any{"cookie": "sid=1"}) {
		t.Fatal(got)
	}
	if op != "webSignIn" || len(asked) != 1 || fmt.Sprint(asked[0]["until"]) != "[sid]" {
		t.Fatal(op, asked)
	}
	if e := callErr(t, r, "badSignIn", nil); !strings.Contains(e.Message, "network permission") {
		t.Fatal(e.Message)
	}
}

func TestWebSignInFailureReachesThePlugin(t *testing.T) {
	r := appsRuntime(t, nil, true, func(string, map[string]any) (any, error) { return nil, errors.New("closed") })
	if e := callErr(t, r, "signIn", nil); !strings.Contains(e.Message, "closed") {
		t.Fatal(e.Message)
	}
}

func TestSignInPromptDoesNotWait(t *testing.T) {
	var mu sync.Mutex
	var asked []map[string]any
	done := make(chan struct{}, 3)
	r := appsRuntime(t, nil, true, func(op string, a map[string]any) (any, error) {
		mu.Lock()
		asked = append(asked, map[string]any{"op": op, "qr": a["qr"], "text": a["text"]})
		mu.Unlock()
		done <- struct{}{}
		return nil, errors.New("no dialog")
	})
	if got := call(t, r, "qrSignIn", nil); got != "ok" {
		t.Fatal(got)
	}
	for range 3 {
		<-done
	}
	want := []map[string]any{
		{"op": "signInPrompt", "qr": "https://example.com/code", "text": "Scan it"},
		{"op": "signInPrompt", "qr": "", "text": "Done"},
		{"op": "signInPrompt", "qr": "", "text": ""},
	}
	mu.Lock()
	defer mu.Unlock()
	if !reflect.DeepEqual(asked, want) {
		t.Fatal(asked)
	}
}

func TestProcessPermissionMatching(t *testing.T) {
	dir := "/plug"
	cases := []struct {
		cmd     string
		allowed []string
		want    bool
	}{
		{"yt-dlp", []string{"yt-dlp"}, true},
		{"/opt/homebrew/bin/yt-dlp", []string{"yt-dlp"}, false},
		{"/opt/homebrew/bin/yt-dlp", []string{"/opt/*/bin/yt-dlp"}, true},
		{"bin/helper-arm64", []string{"bin/helper-*"}, true},
		{"bin/sub/helper", []string{"bin/*"}, false},
		{"../evil", []string{"*"}, true},
		{"ffmpeg", []string{"ff*"}, true},
		{`ff\..\..\Windows\System32\cmd`, []string{"ff*"}, false},
		{`bin\sub\helper`, []string{"bin/*"}, false},
		{"../bin/helper", []string{"bin/*"}, false},
	}
	for _, c := range cases {
		if got := ProcessAllowed(c.cmd, c.allowed, dir); got != c.want {
			t.Errorf("%s %v: %v", c.cmd, c.allowed, got)
		}
	}
}
