package player

import (
	"errors"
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
