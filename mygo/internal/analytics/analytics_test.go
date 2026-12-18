package analytics

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// hits is a fake /g/collect on localhost: no test sends anything further.
type hits struct {
	mu   sync.Mutex
	got  []*http.Request
	body []string
}

func fake(t *testing.T) (*hits, string) {
	h := &hits{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		h.mu.Lock()
		h.got = append(h.got, r)
		h.body = append(h.body, string(b))
		h.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)
	return h, srv.URL + "/g/collect"
}

func (h *hits) take() ([]*http.Request, []string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.got, h.body
}

func client(t *testing.T, endpoint string) (*Client, string) {
	file := filepath.Join(t.TempDir(), "analytics.json")
	return New(Options{
		Endpoint: endpoint, MeasurementID: "G-TEST", File: file, AppVersion: "3.1.1",
		Locale: "zh_CN.UTF-8", UserAgent: UserAgent("darwin"), Screen: func() string { return "1512x982" },
		Every: time.Hour, Daily: time.Hour,
	}), file
}

// The first run sends first_open, and every event carries the app's version,
// numbers as numbers, in one batch with the session's fields.
func TestEventsGoOutTogether(t *testing.T) {
	h, endpoint := fake(t)
	c, file := client(t, endpoint)
	// The window tells its first page before Start.
	c.Event("page_open", map[string]any{"app_page": "/settings"})
	c.Start(nil)
	c.Event("mcp_daily", map[string]any{"calls": 3, "tools": strings.Repeat("x", 150)})
	c.Flush(5 * time.Second)
	reqs, bodies := h.take()
	if len(reqs) != 1 {
		t.Fatalf("%d posts", len(reqs))
	}
	q := reqs[0].URL.Query()
	for k, want := range map[string]string{"v": "2", "tid": "G-TEST", "sct": "1", "_s": "1", "_ss": "1", "_fv": "1", "ul": "zh-cn", "sr": "1512x982", "dt": "YesPlayMusic"} {
		if q.Get(k) != want {
			t.Errorf("%s = %q, want %q", k, q.Get(k), want)
		}
	}
	if !strings.Contains(q.Get("cid"), ".") || reqs[0].Header.Get("Content-Type") != "text/plain; charset=utf-8" || !strings.Contains(reqs[0].UserAgent(), "Macintosh") {
		t.Errorf("cid %q, headers %v", q.Get("cid"), reqs[0].Header)
	}
	lines := strings.Split(bodies[0], "\n")
	if len(lines) != 3 {
		t.Fatalf("body %q", bodies[0])
	}
	first, _ := url.ParseQuery(lines[0])
	page, _ := url.ParseQuery(lines[1])
	mcp, _ := url.ParseQuery(lines[2])
	if first.Get("en") != "first_open" || page.Get("en") != "page_open" || page.Get("ep.app_page") != "/settings" || page.Get("ep.app_version") != "3.1.1" {
		t.Errorf("lines %q", lines)
	}
	if mcp.Get("epn.calls") != "3" || len(mcp.Get("ep.tools")) != 100 {
		t.Errorf("mcp line %v", mcp)
	}
	// The next run is the same user, in its second session, with no
	// first_open.
	again := New(Options{Endpoint: endpoint, MeasurementID: "G-TEST", File: file, Every: time.Hour, Daily: time.Hour})
	again.Start(nil)
	again.Event("play", map[string]any{"music_source": "local"})
	again.Flush(5 * time.Second)
	reqs, bodies = h.take()
	q2 := reqs[1].URL.Query()
	if q2.Get("cid") != q.Get("cid") || q2.Get("sct") != "2" || q2.Has("_fv") || strings.Contains(bodies[1], "first_open") {
		t.Errorf("second run %v %q", q2, bodies[1])
	}
}

// Turned off, nothing is queued or sent, and the choice is kept.
func TestTurnedOffSendsNothing(t *testing.T) {
	h, endpoint := fake(t)
	c, file := client(t, endpoint)
	c.Start(nil)
	c.SetEnabled(false)
	c.Event("page_open", map[string]any{"app_page": "/"})
	c.Flush(5 * time.Second)
	if reqs, _ := h.take(); len(reqs) != 0 {
		t.Fatalf("%d posts while off", len(reqs))
	}
	if New(Options{File: file}).Enabled() {
		t.Error("the choice was not kept")
	}
	b, _ := os.ReadFile(file)
	if !strings.Contains(string(b), `"clientId"`) {
		t.Errorf("file %s", b)
	}
}

// Without an endpoint, as in every build but a release, nothing goes out.
func TestNoEndpointSendsNothing(t *testing.T) {
	h, _ := fake(t)
	c, _ := client(t, "")
	c.Start(func() []Event { return []Event{{Name: "settings_state"}} })
	c.Event("page_open", nil)
	c.Daily()
	c.Flush(time.Second)
	if reqs, _ := h.take(); len(reqs) != 0 {
		t.Fatalf("%d posts", len(reqs))
	}
}

// The daily events bring the snapshot and the day's MCP use, which goes once.
func TestTheDailyEventsCountMCPUse(t *testing.T) {
	h, endpoint := fake(t)
	c, _ := client(t, endpoint)
	c.Start(func() []Event {
		return []Event{{Name: "settings_state", Params: map[string]any{"plugin_count": 2}}}
	})
	c.MCPSession("Claude")
	c.RecordMCPCall("search_music", false)
	c.RecordMCPCall("search_music", true)
	c.RecordMCPCall("play_tracks", false)
	c.Daily()
	c.Daily()
	c.Flush(5 * time.Second)
	_, bodies := h.take()
	body := strings.Join(bodies, "\n")
	for _, want := range []string{"en=mcp_session_start", "ep.client_name=Claude", "en=settings_state", "epn.plugin_count=2", "epn.calls=3", "epn.errors=1", "epn.sessions=1", "ep.tools=search_music%2Cplay_tracks"} {
		if !strings.Contains(body, want) {
			t.Errorf("no %s in %q", want, body)
		}
	}
	if strings.Count(body, "en=mcp_daily") != 1 {
		t.Errorf("mcp_daily sent %d times", strings.Count(body, "en=mcp_daily"))
	}
}

// Events go in batches of 20, each its own hit.
func TestBatchesHoldTwenty(t *testing.T) {
	h, endpoint := fake(t)
	c, _ := client(t, endpoint)
	c.Start(nil)
	for range 44 {
		c.Event("page_open", nil)
	}
	c.Flush(5 * time.Second)
	reqs, _ := h.take()
	if len(reqs) != 3 || reqs[2].URL.Query().Get("_s") != "3" || reqs[1].URL.Query().Has("_ss") {
		t.Fatalf("%d posts", len(reqs))
	}
}

func TestTheHelpers(t *testing.T) {
	day := time.Date(2026, 12, 16, 23, 50, 0, 0, time.Local)
	if Rotates(day, day.Add(5*time.Minute)) || !Rotates(day, day.Add(11*time.Minute)) || !Rotates(day, day.Add(SessionTimeout)) || Rotates(day, day.Add(-time.Minute)) {
		t.Error("Rotates")
	}
	if Locale("en_US") != "en-us" || Locale("zh-Hant-TW") != "zh-hant-tw" || Locale("de_DE@euro") != "de-de" {
		t.Error("Locale")
	}
	if LibrarySize(0) != "0" || LibrarySize(100) != "1-100" || LibrarySize(1000) != "101-1000" || LibrarySize(1001) != "1000+" {
		t.Error("LibrarySize")
	}
	if WindowSize(999) != "compact" || WindowSize(1330) != "medium" || WindowSize(1440) != "wide" {
		t.Error("WindowSize")
	}
	if Scale(2) != "2x" || Scale(1.25) != "1.25x" || Scale(0) != "1x" {
		t.Error("Scale")
	}
	if got := ToolList(map[string]int{"b": 2, "a": 2, "c": 5, "long": 1}, 5); got != "c,a,b" {
		t.Errorf("ToolList %q", got)
	}
}
