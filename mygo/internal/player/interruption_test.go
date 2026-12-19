package player

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

func TestOnlyAnExplicitShortHTTPBodyIsAnInterruption(t *testing.T) {
	for _, tc := range []struct {
		s   string
		yes bool
	}{
		{"http: Stream ends prematurely at 65536, should be 140200\n", true}, {"https: Stream ends prematurely at 1, should be 2", true},
		{"http: Stream ends prematurely at 0, should be 100", false}, {"http: Stream ends prematurely at 11, should be 10", false},
		{"http: Stream ends prematurely at 128, should be 18446744073709551615", false}, {"http: HTTP error 401 Unauthorized", false},
		{"http: HTTP error 404 Not Found", false}, {"http: Stream ends prematurely", false}, {"mp3: Stream ends prematurely at 4, should be 5", false}, {"loading failed", false},
	} {
		if (shortHTTPAt(tc.s) > 0) != tc.yes {
			t.Errorf("%q", tc.s)
		}
	}
	for _, tc := range []struct {
		s   string
		yes bool
	}{{"https://music.test/Song.FLAC?token=a", true}, {"https://music.test/playlist.m3u8?file=song.mp3", false}, {"file:///tmp/song.wav", false}, {"https://music.test/stream", true}} {
		if watchHTTP(tc.s) != tc.yes {
			t.Error(tc.s)
		}
	}
	if progressiveAudio("hls") || progressiveAudio("dash") || !progressiveAudio("mp3") {
		t.Fatal("wrong stream formats")
	}
	f := playing{watchHTTP: true, progressive: true, shortAt: 20, loaded: true, duration: time.Minute, position: 20 * time.Second}
	if !f.interrupted() {
		t.Fatal("no interruption")
	}
	f.httpRejected = true
	if f.interrupted() || !httpRejected("https: HTTP error 403 Forbidden") || httpRejected("demuxer: HTTP error 404 abc") {
		t.Fatal("HTTP denial is not a recoverable interruption")
	}
	f.httpRejected = false
	f.position = 60 * time.Second
	if f.interrupted() {
		t.Fatal("ordinary end")
	}
	f.position = 0
	if f.interrupted() {
		t.Fatal("no played audio")
	}
	f.position = 20 * time.Second
	f.settling = true
	if f.interrupted() {
		t.Fatal("seek still in flight")
	}
}

// Test the actual HTTP reader, demuxer and media clock, not just the
// playback controller's synthetic events. Send a short HTTP body, then a
// healthy byte-seekable response for the second open of the same track.
func TestNativeTruncatedHTTPAudioSignalsInterruption(t *testing.T) {
	t.Run("default", func(t *testing.T) { testTruncatedHTTPAudio(t, false) })
	t.Run("ffmpeg", func(t *testing.T) { testTruncatedHTTPAudio(t, true) })
}

func testTruncatedHTTPAudio(t *testing.T, ffmpeg bool) {
	t.Helper()
	p, events := startMuted(t)
	p.do(func(m *mpv) {
		logError(m.set("ao", "null"))
		if ffmpeg {
			// Older builds have no curl backend or corresponding option.
			_ = m.set("curl-enabled", "no")
		}
	})
	data, err := os.ReadFile(silence(t, 15*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	var healthy atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/wav")
		if healthy.Load() {
			http.ServeContent(w, r, "song.wav", time.Time{}, bytes.NewReader(data))
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		_, _ = w.Write(data[:len(data)/5])
	}))
	defer srv.Close()
	f := File{ID: 9, Path: srv.URL + "/play?id=9"}
	p.Load(f, 0, false)
	var resumeAt time.Duration
	deadline := time.After(20 * time.Second)
	for {
		select {
		case ev := <-events:
			switch ev.Kind {
			case EventFailed:
				if ev.ID != 9 || !errors.Is(ev.Err, ErrStreamInterrupted) || ev.Time <= 0 || healthy.Swap(true) {
					t.Fatalf("unexpected failure: %+v", ev)
				}
				resumeAt = ev.Time
				f.ID = 10
				f.Resume = true
				p.Load(f, resumeAt, false)
			case EventPosition:
				if ev.ID == 10 {
					if ev.Time < resumeAt-250*time.Millisecond {
						t.Fatalf("restarted at %v; should resume at %v", ev.Time, resumeAt)
					}
					if ev.Time > resumeAt+150*time.Millisecond {
						return
					}
				}
			case EventEnded:
				t.Fatal("short body presented as natural EOF")
			}
		case <-deadline:
			t.Fatal("no confirmed resume after HTTP interruption")
		}
	}
}

func TestNativeReopenWithoutAUsableSeekDoesNotPlayFromZero(t *testing.T) {
	p, events := startMuted(t)
	p.do(func(m *mpv) { logError(m.set("ao", "null")) })
	data, err := os.ReadFile(silence(t, time.Second))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// No ranges or length: a progressive response that cannot seek.
		w.Header().Set("Content-Type", "audio/wav")
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		_, _ = w.Write(data)
	}))
	defer srv.Close()
	p.Load(File{ID: 11, Path: srv.URL + "/play?id=9", Resume: true}, 7*time.Second, false)
	deadline := time.After(10 * time.Second)
	for {
		select {
		case ev := <-events:
			if ev.ID != 11 {
				continue
			}
			if ev.Kind == EventFailed {
				if !errors.Is(ev.Err, errResumePosition) {
					t.Fatal(ev.Err)
				}
				return
			}
			if ev.Kind == EventEnded {
				t.Fatal("unseekable reopen played to the end")
			}
		case <-deadline:
			t.Fatal("unseekable reopen did not fail")
		}
	}
}

// A request can start before expiry while its rejection is consumed after
// expiry. These logs have no request timestamp and cannot trigger a renewal.
func TestNativeHTTPRejectionsDoNotInferExpiry(t *testing.T) {
	start := time.Unix(2000000000, 0)
	for _, tc := range []struct {
		name     string
		deadline time.Time
		status   int
	}{
		{"403 delivered at expiry", start.Add(time.Minute), 403},
		{"no-deadline", time.Time{}, 403}, {"future", start.Add(time.Hour), 403},
		{"removed", start.Add(time.Minute), 404}, {"login", start.Add(time.Minute), 401},
		{"410 delivered at expiry", start.Add(time.Minute), 410},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var millis atomic.Int64
			millis.Store(start.UnixMilli())
			p, events := startMutedAt(t, func() time.Time { return time.UnixMilli(millis.Load()) })
			p.do(func(m *mpv) { logError(m.set("ao", "null")) })
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				millis.Store(start.Add(time.Minute).UnixMilli())
				http.Error(w, "unavailable", tc.status)
			}))
			defer srv.Close()
			p.Load(File{ID: 8, Path: srv.URL + "/stream.wav", ExpiresAt: tc.deadline}, 0, false)
			timeout := time.After(10 * time.Second)
			for {
				select {
				case e := <-events:
					if e.Kind == EventFailed && e.ID == 8 {
						if errors.Is(e.Err, model.ErrStreamExpired) {
							t.Fatalf("HTTP %d was attributed to expiry: %v", tc.status, e.Err)
						}
						return
					}
					if e.Kind == EventEnded && e.ID == 8 {
						t.Fatal("failed request presented as EOF")
					}
				case <-timeout:
					t.Fatal("no playback failure")
				}
			}
		})
	}
}

func TestNativeExpiredAtOpenDoesNotContactOrigin(t *testing.T) {
	deadline := time.Unix(2000000000, 0)
	var checked atomic.Int32
	p, events := startMutedAt(t, func() time.Time {
		if checked.Add(1) == 1 {
			return deadline.Add(-time.Millisecond)
		}
		return deadline
	})
	var contacted atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		contacted.Store(true)
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()
	p.Load(File{ID: 8, Path: srv.URL + "/stream.wav", ExpiresAt: deadline}, 3*time.Second, false)
	e := waitFor(t, events, "expired at open", func(e Event) bool { return e.Kind == EventFailed })
	if e.ID != 8 || e.Time != 3*time.Second || !errors.Is(e.Err, model.ErrStreamExpired) || contacted.Load() {
		t.Fatalf("open event %+v, contacted origin %t", e, contacted.Load())
	}
}

func TestSeekDeferredUntilOpenRechecksExpiry(t *testing.T) {
	deadline := time.Unix(2000000000, 0)
	to := 15 * time.Second
	var got Event
	p := &Player{
		now:       func() time.Time { return deadline },
		activeMPV: 3,
		file:      playing{entry: entry{id: 8, mpv: 3, expiresAt: deadline}, seek: &to},
		onEvent:   func(e Event) { got = e },
	}
	// No mpv calls are available. An expired seek must return before using any.
	p.opened(&mpv{})
	if got.Kind != EventFailed || got.ID != 8 || got.Time != to || !errors.Is(got.Err, model.ErrStreamExpired) {
		t.Fatalf("deferred seek event %+v", got)
	}
}

func TestCurlRecoveryRequiresTerminalShortTransfer(t *testing.T) {
	const partial = "transfer failed: Transferred a partial file"
	for _, tc := range []struct {
		name, log        string
		pos, size        uint64
		sequential, want bool
	}{
		{"past retries", partial, 100, 500, false, true},
		{"sequential stream", partial, 100, 0, true, true},
		{"later bytes completed", partial, 500, 500, false, false},
		{"known completion overrides sequential flag", partial, 500, 500, true, false},
		{"retry still in progress", "Transferred a partial file, retrying (#1) from 100", 100, 500, false, false},
		{"ordinary failure", "transfer failed: Could not connect to server", 100, 500, false, false},
		{"unknown seekable size", partial, 100, 0, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := Player{
				activeMPV: 1,
				file: playing{
					entry: entry{mpv: 1}, watchHTTP: true, progressive: true, loaded: true,
					position: 2 * time.Second, duration: 2 * time.Second,
					streamPos: tc.pos, streamSize: tc.size, sequential: tc.sequential,
				},
			}
			p.noteHTTP("curl", tc.log)
			if got := p.file.interrupted(); got != tc.want {
				t.Fatalf("interrupted = %v, want %v", got, tc.want)
			}
			p.noteHTTP("curl", "HTTP error 403")
			if p.file.interrupted() {
				t.Fatal("a rejected HTTP request was reported as a short transfer")
			}
		})
	}
}
