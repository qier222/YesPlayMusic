package player

import (
	"errors"
	"sync"
	"testing"
	"time"
	"unsafe"
)

func TestEOFAwaitsHTTPDiagnostics(t *testing.T) {
	const short = "http: Stream ends prematurely at 100, should be 500\x00"
	const rejected = "http: HTTP error 403 Forbidden\x00"
	for _, tc := range []struct {
		name          string
		next, seeking bool
		progress      uint64
		logs          []string
		want          EventKind
	}{
		{name: "late short read", logs: []string{short}, want: EventFailed},
		{name: "queued start before late short read", next: true, logs: []string{short}, want: EventFailed},
		{name: "normal end", want: EventEnded},
		{name: "normal handoff", next: true, want: EventAdvanced},
		{name: "rejection", logs: []string{short, rejected}, want: EventEnded},
		{name: "cancelled seek read", seeking: true, logs: []string{short}, want: EventEnded},
		{name: "native recovery before log delivery", progress: 101, logs: []string{short}, want: EventEnded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got []Event
			p := &Player{
				activeMPV: 1,
				file: playing{entry: entry{id: 10, mpv: 1}, loaded: true, watchHTTP: true,
					progressive: true, position: 2 * time.Second, duration: 10 * time.Second,
					seeking: tc.seeking, streamPos: tc.progress},
				onEvent: func(e Event) { got = append(got, e) },
			}
			prefix := "ffmpeg\x00"
			evs := []mpvEvent{{ID: eventEndFile, Data: unsafe.Pointer(&mpvEventEndFile{Reason: endFileEOF, EntryID: 1})}}
			if tc.next {
				p.file.next = entry{id: 11, mpv: 2}
				evs = append(evs,
					mpvEvent{ID: eventStartFile, Data: unsafe.Pointer(&mpvEventStartFile{EntryID: 2})},
					mpvEvent{ID: eventHook, Data: unsafe.Pointer(&mpvEventHook{ID: 3})},
				)
			}
			for _, msg := range tc.logs {
				evs = append(evs, mpvEvent{ID: eventLogMessage, Data: unsafe.Pointer(&mpvEventLogMessage{Prefix: unsafe.StringData(prefix), Text: unsafe.StringData(msg)})})
			}
			evs = append(evs, mpvEvent{ID: eventNone}, mpvEvent{ID: eventShutdown})
			stopped, continued := false, false
			p.listen(&mpv{
				waitEvent: func(_ unsafe.Pointer, timeout float64) *mpvEvent {
					ev := &evs[0]
					evs = evs[1:]
					if ev.ID == eventNone && (len(got) != 0 || timeout != 0) {
						t.Fatal("classified terminal event before draining diagnostics")
					}
					return ev
				},
				requestLogs: func(unsafe.Pointer, string) int32 { return 0 },
				commandRet: func(_, args, _ unsafe.Pointer) int32 {
					stopped = goString(*(**byte)(args)) == "stop"
					return 0
				},
				freeNode: func(unsafe.Pointer) {},
				hookContinue: func(_ unsafe.Pointer, id uint64) int32 {
					continued = id == 3
					if len(got) != 1 || tc.want == EventFailed && !stopped {
						t.Fatal("released successor before deciding or stopping")
					}
					return 0
				},
			})
			if len(got) != 1 || got[0].Kind != tc.want || tc.want == EventFailed && !errors.Is(got[0].Err, ErrStreamInterrupted) {
				t.Fatalf("events = %+v, want %v", got, tc.want)
			}
			if continued != tc.next || stopped != (tc.next && tc.want == EventFailed) {
				t.Fatalf("continued = %v, stopped = %v", continued, stopped)
			}
		})
	}
}

func TestProgressPrecedesPositionDelivery(t *testing.T) {
	p := &Player{file: playing{entry: entry{id: 9}, loaded: true, settling: true}}
	var delivered int
	p.onEvent = func(e Event) {
		delivered++
		got := p.Progress()
		if got.ID != e.ID || got.Position != e.Time || got.At.IsZero() {
			t.Fatal(got, e)
		}
	}
	p.changed(nil, "time-pos", time.Second)
	if !p.Progress().At.IsZero() {
		t.Fatal("unsettled")
	}
	p.file.settling = false
	p.changed(nil, "time-pos", time.Second)
	before := p.Progress()
	p.changed(nil, "time-pos", time.Second)
	if delivered != 1 || p.Progress() != before {
		t.Fatal("unchanged position renewed progress")
	}
}

func TestSeekInvalidatesProgressBeforeCommandRuns(t *testing.T) {
	p := &Player{file: playing{entry: entry{id: 1}, loaded: true}, onEvent: func(Event) {}}
	p.wake = sync.NewCond(&p.mu)
	p.changed(nil, "time-pos", time.Second)
	p.Seek(3 * time.Second)
	p.Seek(6 * time.Second)
	p.changed(nil, "time-pos", 2*time.Second)
	if !p.Progress().At.IsZero() {
		t.Fatal("old sample while queued")
	}
	p.file.loaded = false
	for range 2 {
		c, _ := p.next()
		c.run(nil)
		if !p.Progress().At.IsZero() {
			t.Fatal("old sample while settling")
		}
	}
	p.file.settling = false
	p.file.loaded = true
	p.changed(nil, "time-pos", 6*time.Second)
	if got := p.Progress(); got.Position != 6*time.Second {
		t.Fatal(got)
	}
}

func TestCachePauseOnlyHoldsSettledClock(t *testing.T) {
	var events int
	p := &Player{file: playing{entry: entry{id: 1, mpv: 5}, loaded: true}, activeMPV: 5, onEvent: func(Event) { events++ }}
	p.changed(nil, "time-pos", time.Second)
	first := p.Progress()
	p.cachePause(true)
	held := p.Progress()
	if !held.Buffering || held.Position != first.Position || events != 1 {
		t.Fatal(held, events)
	}
	p.cachePause(true)
	if p.Progress() != held {
		t.Fatal("duplicate renewed the clock")
	}
	p.changed(nil, "time-pos", 1200*time.Millisecond)
	if !p.Progress().Buffering || events != 2 {
		t.Fatal("last position cleared cache pause")
	}
	p.cachePause(false)
	if !p.Progress().Buffering {
		t.Fatal("reused pre-buffer position")
	}
	p.changed(nil, "time-pos", 1400*time.Millisecond)
	if p.Progress().Buffering || events != 3 || held.CachePause.IsZero() || held.CachePause != p.Progress().CachePause {
		t.Fatal("refill failed", p.Progress())
	}
	p.file.settling = true
	p.cachePause(true)
	if p.file.buffering {
		t.Fatal("stale seek")
	}
	p.file = playing{entry: entry{id: 2, mpv: 6}, loaded: true}
	p.cachePause(true)
	if p.file.buffering {
		t.Fatal("old file")
	}
	p.activeMPV = 6
	p.changed(nil, "time-pos", 2*time.Second)
	if got := p.Progress(); got.ID != 2 || got.Buffering || !got.CachePause.IsZero() {
		t.Fatal(got)
	}
}
