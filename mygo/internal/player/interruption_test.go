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
	p, events := startMuted(t)
	p.do(func(m *mpv) {
		logError(m.set("ao", "null"))
		// Exercise the FFmpeg HTTP diagnostic on newer mpv builds too.
		// Older builds have no curl backend or corresponding option.
		_ = m.set("curl-enabled", "no")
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
