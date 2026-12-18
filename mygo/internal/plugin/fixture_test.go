package plugin

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// writeFixture writes the test plugin under root and gives its folder.
func writeFixture(t *testing.T, root, id string, network []string) string {
	t.Helper()
	if network == nil {
		network = []string{"{setting:server}"}
	}
	dir := filepath.Join(root, id)
	js, err := os.ReadFile("testdata/fixture.js")
	if err != nil {
		t.Fatal(err)
	}
	manifest, _ := json.Marshal(map[string]any{
		"id": id, "name": "Fixture", "version": "1.0.0", "main": "index.js",
		"permissions": map[string]any{"network": network},
		"settings":    []any{map[string]any{"key": "server", "label": "Server"}},
	})
	for rel, text := range map[string]string{
		"plugin.json":        string(manifest),
		"index.js":           string(js),
		"lib/util.js":        "export const helper = (x) => ({ id: x.id, name: x.name, artists: [] });",
		"locales/zh-CN.json": `{"Hello": "你好"}`,
	} {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "outside.js"), []byte("export const x = 1;"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// fixtureServer is the local server the test plugin talks to.
func fixtureServer(t *testing.T) *httptest.Server {
	var s *httptest.Server
	s = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/search":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{map[string]any{
				"id": "1", "name": r.URL.Query().Get("q") + "|" + r.Header.Get("X-Test")}}})
		case "/out":
			http.Redirect(w, r, fmt.Sprintf("http://localhost:%s/search?q=x", s.URL[len("http://127.0.0.1:"):]), http.StatusFound)
		case "/to":
			http.Redirect(w, r, r.URL.Query().Get("u"), http.StatusFound)
		case "/headers":
			w.Header().Set("Content-Type", "application/json")
			out := map[string]any{}
			for _, k := range []string{"authorization", "cookie", "x-keep"} {
				if v := r.Header.Get(k); v != "" {
					out[k] = v
				} else {
					out[k] = nil
				}
			}
			_ = json.NewEncoder(w).Encode(out)
		case "/echo":
			w.Header().Set("x-ct", r.Header.Get("Content-Type"))
			b, _ := io.ReadAll(r.Body)
			_, _ = w.Write(b)
		case "/bin":
			_, _ = w.Write([]byte{0, 255, 128})
		case "/slow":
			select {
			case <-time.After(2 * time.Second):
			case <-r.Context().Done():
			}
		default:
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(s.Close)
	return s
}
