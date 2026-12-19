package player

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/online"
	"github.com/qier222/YesPlayMusic/mygo/internal/cache"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/plugin"
)

// A real JS plugin vends two different local HTTP tickets and matching
// headers for the same track. A seek after expiry asks for a fresh link
// without trying a stale range; the reopened media clock must progress at
// the requested time. Neither wall-clock sleeps nor a service account are used.
func TestNativeSeekWithExpiringPluginTickets(t *testing.T) {
	start := time.Unix(2_000_000_000, 0)
	var millis atomic.Int64
	millis.Store(start.UnixMilli())
	now := func() time.Time { return time.UnixMilli(millis.Load()) }
	p, events := startMutedAt(t, now)
	p.do(func(m *mpv) { logError(m.set("ao", "null")) })
	data, err := os.ReadFile(silence(t, 12*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	var used [2]atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.URL.Query().Get("ticket"))
		if err != nil || id < 1 || id > 2 || r.Header.Get("X-Ticket") != strconv.Itoa(id) {
			http.Error(w, "bad ticket", http.StatusForbidden)
			return
		}
		if id == 1 && !now().Before(start.Add(time.Minute)) {
			http.Error(w, "expired", http.StatusForbidden)
			return
		}
		used[id-1].Store(true)
		w.Header().Set("Content-Type", "audio/wav")
		http.ServeContent(w, r, "song.wav", time.Time{}, bytes.NewReader(data))
	}))
	defer srv.Close()
	dir := t.TempDir()
	for file, body := range map[string]string{"plugin.json": `{"id":"expiry.fixture","name":"Expiry","version":"1.0.0","main":"index.js"}`,
		"index.js": fmt.Sprintf(`let tickets = 0;
  export function stream({id,quality}) {
    if (id !== "song" || quality !== "high" || ++tickets > 2) throw Error("unexpected stream call");
    return {url: %q + "?ticket=" + tickets, headers: {"X-Ticket": String(tickets)}, expiresAt: %d + tickets * 60000};
  }`, srv.URL+"/song.wav", start.UnixMilli())} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	src, err := plugin.StartSource(dir, plugin.SourceOptions{DataRoot: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(src.Close)
	streams := &online.Streams{Audio: cache.NewAudio(t.TempDir()), Now: now, Stream: func(_ string, id, q string) (*model.AudioStream, error) { return src.Stream(id, q) }}
	tr := &model.Track{Source: "expiry.fixture", ID: "song"}
	open := func(id uint64, at time.Duration) {
		st, err := streams.Reopen(tr)
		if err != nil {
			t.Fatal(err)
		}
		p.Load(File{ID: id, Path: st.Path(), ExpiresAt: st.ExpiresAt, Headers: st.Headers, Resume: id == 2}, at, false)
	}
	open(1, 0)
	sought := false
	renewed := false
	timeout := time.After(12 * time.Second)
	for {
		select {
		case e := <-events:
			switch e.Kind {
			case EventPosition:
				if e.ID == 1 && !sought && e.Time > 0 {
					millis.Store(start.Add(time.Minute).UnixMilli())
					sought = true
					p.Seek(4 * time.Second)
				}
				if e.ID == 2 && e.Time > 4*time.Second+200*time.Millisecond {
					if !used[0].Load() || !used[1].Load() || !renewed {
						t.Fatal("did not play both tickets")
					}
					return
				}
			case EventFailed:
				if renewed || e.ID != 1 || e.Time != 4*time.Second || !errors.Is(e.Err, model.ErrStreamExpired) {
					t.Fatalf("unexpected failure %+v", e)
				}
				renewed = true
				open(2, e.Time)
			case EventEnded:
				t.Fatal("ended instead of renewing")
			}
		case <-timeout:
			t.Fatal("new ticket did not resume playback")
		}
	}
}
