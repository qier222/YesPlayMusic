package plugin

import (
	"strings"
	"testing"
	"time"
)

func TestDiagnosticsRing(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	d := &Diagnostics{MaxEntries: 3, MaxBytes: 1 << 20, Now: func() time.Time { return now }}
	d.Console("log", "same")
	d.Console("log", "same")
	if e := d.Entries(); len(e) != 1 || e[0].Repeat != 2 {
		t.Fatal(e)
	}
	d.Lifecycle("loaded", "Loaded", "")
	d.Call(CallTrace{Op: "search", Started: now, Duration: 12 * time.Millisecond, OK: true})
	now = now.Add(time.Second)
	d.Console("debug", "newest")
	e := d.Entries()
	if len(e) != 3 || e[0].Kind != DiagLifecycle || e[2].Message != "newest" {
		t.Fatal(e)
	}
}

func TestDiagnosticsByteCap(t *testing.T) {
	d := &Diagnostics{MaxEntries: 100, MaxBytes: 512, Now: time.Now}
	for i := range 20 {
		d.Console("log", "entry-"+string(rune('a'+i))+"-"+strings.Repeat("x", 100))
	}
	e := d.Entries()
	if len(e) >= 20 || strings.Contains(e[0].Message, "entry-a-") || !strings.Contains(e[len(e)-1].Message, "entry-t-") {
		t.Fatal(len(e))
	}
}

func TestDiagnosticsCallEntries(t *testing.T) {
	d := NewDiagnostics()
	d.Call(CallTrace{Op: "testConnection", Started: time.Now(), Duration: 8 * time.Millisecond,
		Error: "diagnostic boom", Detail: "at pluginFunction (index.js:1)"})
	e := d.Entries()[0]
	if e.Op != "testConnection" || e.Duration != 8*time.Millisecond || e.OK {
		t.Fatal(e)
	}
	text := d.Text(func(time.Time) string { return "time" })
	for _, s := range []string{"call/testConnection failed 8ms", "diagnostic boom", "at pluginFunction"} {
		if !strings.Contains(text, s) {
			t.Error(s)
		}
	}
	d.Clear()
	if len(d.Entries()) != 0 || d.Text(func(time.Time) string { return "" }) != "" {
		t.Fatal("not cleared")
	}
}

func TestDiagnosticsText(t *testing.T) {
	now := time.Now()
	d := NewDiagnostics()
	d.Now = func() time.Time { return now }
	d.Console("log", "first line\nsecond line")
	d.Console("log", "first line\nsecond line")
	d.Lifecycle("loadFailed", "Load failed", "Error: bad\n  at x.js:1")
	d.Call(CallTrace{Op: "search", Started: now, Duration: 2500 * time.Microsecond, Error: "boom",
		Detail: "Error: boom\n    at search (index.js:10)"})
	d.Call(CallTrace{Op: "album", Started: now, Duration: 40 * time.Millisecond, OK: true})
	want := "[T] console/log ×2\n" +
		"  first line\n" +
		"  second line\n" +
		"[T] lifecycle/loadFailed\n" +
		"  Load failed\n" +
		"  Error: bad\n" +
		"    at x.js:1\n" +
		"[T] call/search failed 2.5ms\n" +
		"  boom\n" +
		"  Error: boom\n" +
		"      at search (index.js:10)\n" +
		"[T] call/album ok 40ms\n"
	if got := d.Text(func(time.Time) string { return "T" }); got != want {
		t.Fatalf("%q", got)
	}
}

func TestDiagnosticsStore(t *testing.T) {
	var s DiagnosticsStore
	s.Get("one").Console("log", "message")
	if len(s.Get("one").Entries()) != 1 {
		t.Fatal("not kept")
	}
	s.Remove("one")
	if s.Existing("one") != nil || len(s.Get("one").Entries()) != 0 {
		t.Fatal("not removed")
	}
}
