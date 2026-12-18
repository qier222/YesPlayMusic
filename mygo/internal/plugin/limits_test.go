package plugin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const limitsJS = `
export async function many({ base, n }) {
  const rs = await Promise.all(Array.from({ length: n }, (_, i) => fetch(base + "/slow?i=" + i)));
  return rs.length;
}
export async function unread({ base, n }) {
  const rs = [];
  for (let i = 0; i < n; i++) rs.push(await fetch(base + "/big?i=" + i));
  const last = (await rs[n - 1].text()).length;
  let first = "kept";
  try { await rs[0].text(); } catch (e) { first = "gone"; }
  return { last, first };
}
export async function write({ name, size }) {
  try { host.files.write(name, "x".repeat(size)); return "ok"; } catch (e) { return String(e.message || e); }
}
`

func limitsServer(t *testing.T) (*httptest.Server, *atomic.Int32) {
	var active, most atomic.Int32
	big := strings.Repeat("b", 3<<20)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/slow":
			n := active.Add(1)
			for m := most.Load(); n > m && !most.CompareAndSwap(m, n); m = most.Load() {
			}
			time.Sleep(30 * time.Millisecond)
			active.Add(-1)
			_, _ = w.Write([]byte("ok"))
		case "/big":
			_, _ = w.Write([]byte(big))
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &most
}

func limitsRuntime(t *testing.T, mod func(*Options)) *Runtime {
	return startJS(t, limitsJS, map[string]any{"main": "index.js",
		"permissions": map[string]any{"network": []any{"127.0.0.1"}}}, mod)
}

func TestFetchesRunAFewAtATime(t *testing.T) {
	srv, most := limitsServer(t)
	r := limitsRuntime(t, nil)
	if got := call(t, r, "many", map[string]any{"base": srv.URL, "n": 40}); got != float64(40) {
		t.Fatalf("got %v", got)
	}
	if m := most.Load(); m > maxFetches {
		t.Errorf("%d fetches at once, at most %d wanted", m, maxFetches)
	}
}

func TestUnreadBodiesAreCappedInSize(t *testing.T) {
	srv, _ := limitsServer(t)
	r := limitsRuntime(t, func(o *Options) { o.MaxPendingBodies = 10 << 20 })
	got := call(t, r, "unread", map[string]any{"base": srv.URL, "n": 6}).(map[string]any)
	if got["last"] != float64(3<<20) || got["first"] != "gone" {
		t.Errorf("%v", got)
	}
}

func TestFilesHaveATotalCap(t *testing.T) {
	r := limitsRuntime(t, func(o *Options) { o.FilesQuota = 1 << 20 })
	if got := call(t, r, "write", map[string]any{"name": "a", "size": 600 << 10}); got != "ok" {
		t.Fatal(got)
	}
	// Rewriting a file counts its new size alone.
	if got := call(t, r, "write", map[string]any{"name": "a", "size": 700 << 10}); got != "ok" {
		t.Fatal(got)
	}
	if got := call(t, r, "write", map[string]any{"name": "b", "size": 400 << 10}); !strings.Contains(got.(string), "files:") {
		t.Errorf("went over the cap: %v", got)
	}
}

func TestAPluginCantSetTheHost(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(r.Host)) }))
	t.Cleanup(srv.Close)
	r := startJS(t, `export async function host({ url }) {
  return await (await fetch(url, { headers: { Host: "fronted.example", "X-Keep": "1" } })).text();
}`, map[string]any{"main": "index.js", "permissions": map[string]any{"network": []any{"127.0.0.1"}}}, nil)
	if got := call(t, r, "host", map[string]any{"url": srv.URL}); got != strings.TrimPrefix(srv.URL, "http://") {
		t.Errorf("the request went as host %v", got)
	}
}
