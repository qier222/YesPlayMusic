package plugin

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// DiagnosticKind is what a diagnostics entry records.
type DiagnosticKind int

const (
	DiagConsole DiagnosticKind = iota
	DiagLifecycle
	DiagCall
)

// DiagnosticEntry is one line of a plugin's diagnostics log.
type DiagnosticEntry struct {
	At       time.Time
	Kind     DiagnosticKind
	Level    string // console
	Event    string // lifecycle
	Op       string // call
	Duration time.Duration
	OK       bool
	Message  string
	Detail   string
	Repeat   int
}

func (e *DiagnosticEntry) sameAs(o *DiagnosticEntry) bool {
	return e.Kind == o.Kind && e.Level == o.Level && e.Event == o.Event && e.Op == o.Op &&
		e.OK == o.OK && e.Message == o.Message && e.Detail == o.Detail
}

func (e *DiagnosticEntry) bytes() int {
	return len(e.Message) + len(e.Detail) + len(e.Level) + len(e.Event) + len(e.Op) + 48
}

// MaxEntryChars caps one message or detail.
const MaxEntryChars = 16 << 10

// Diagnostics is a plugin's log for this session: a ring capped by entries
// and bytes that folds repeats of the last entry into a count.
type Diagnostics struct {
	MaxEntries, MaxBytes int
	Now                  func() time.Time
	OnChange             func()

	mu      sync.Mutex
	entries []*DiagnosticEntry
	size    int
}

// NewDiagnostics keeps 300 entries and 256 KB.
func NewDiagnostics() *Diagnostics {
	return &Diagnostics{MaxEntries: 300, MaxBytes: 256 << 10, Now: time.Now}
}

func clip(s string) string {
	r := []rune(s)
	if len(r) <= MaxEntryChars {
		return s
	}
	return string(r[:MaxEntryChars]) + "…"
}

// Entries is a copy of the log, oldest first.
func (d *Diagnostics) Entries() []DiagnosticEntry {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make([]DiagnosticEntry, len(d.entries))
	for i, e := range d.entries {
		out[i] = *e
	}
	return out
}

func (d *Diagnostics) Console(level, message string) {
	d.add(&DiagnosticEntry{At: d.Now(), Kind: DiagConsole, Level: level, Message: clip(message)})
}

func (d *Diagnostics) Lifecycle(event, message, detail string) {
	d.add(&DiagnosticEntry{At: d.Now(), Kind: DiagLifecycle, Event: event, Message: clip(message), Detail: clip(detail)})
}

func (d *Diagnostics) Call(t CallTrace) {
	if t.Error == "" && t.Err != nil {
		t.Error = t.Err.Error()
	}
	d.add(&DiagnosticEntry{At: t.Started, Kind: DiagCall, Op: t.Op, Duration: t.Duration, OK: t.OK,
		Message: clip(t.Error), Detail: clip(t.Detail)})
}

func (d *Diagnostics) add(e *DiagnosticEntry) {
	e.Repeat = 1
	d.mu.Lock()
	if n := len(d.entries); n > 0 && d.entries[n-1].sameAs(e) {
		last := d.entries[n-1]
		last.Repeat++
		last.At = e.At
		if e.Kind == DiagCall {
			last.Duration = e.Duration
		}
	} else {
		d.entries = append(d.entries, e)
		d.size += e.bytes()
		for len(d.entries) > d.MaxEntries || (d.size > d.MaxBytes && len(d.entries) > 1) {
			d.size -= d.entries[0].bytes()
			d.entries[0] = nil
			d.entries = d.entries[1:]
		}
	}
	f := d.OnChange
	d.mu.Unlock()
	if f != nil {
		f()
	}
}

func (d *Diagnostics) Clear() {
	d.mu.Lock()
	empty := len(d.entries) == 0
	d.entries, d.size = nil, 0
	f := d.OnChange
	d.mu.Unlock()
	if !empty && f != nil {
		f()
	}
}

// Text is the log as plain text, oldest first: a header line
// `[time] kind/subject [ok|failed] [duration] [×repeat]` per entry, with its
// message and detail indented under it so entry boundaries stay clear.
func (d *Diagnostics) Text(format func(time.Time) string) string {
	var b strings.Builder
	for _, e := range d.Entries() {
		b.WriteString(EntryText(&e, format))
	}
	return b.String()
}

// EntryText is one entry as Text writes it.
func EntryText(e *DiagnosticEntry, format func(time.Time) string) string {
	var b strings.Builder
	b.WriteString("[" + format(e.At) + "] ")
	switch e.Kind {
	case DiagConsole:
		b.WriteString("console/" + e.Level)
	case DiagLifecycle:
		b.WriteString("lifecycle/" + e.Event)
	case DiagCall:
		status := "failed"
		if e.OK {
			status = "ok"
		}
		b.WriteString("call/" + e.Op + " " + status + " " + millis(e.Duration))
	}
	if e.Repeat > 1 {
		fmt.Fprintf(&b, " ×%d", e.Repeat)
	}
	b.WriteByte('\n')
	body := func(s string) {
		s = strings.ReplaceAll(s, "\r\n", "\n")
		s = strings.TrimSuffix(s, "\n")
		for _, line := range strings.Split(s, "\n") {
			if line == "" {
				b.WriteByte('\n')
			} else {
				b.WriteString("  " + line + "\n")
			}
		}
	}
	if e.Message != "" {
		body(e.Message)
	}
	if e.Detail != "" && e.Detail != e.Message {
		body(e.Detail)
	}
	return b.String()
}

func millis(d time.Duration) string {
	us := d.Microseconds()
	if us >= 10000 || us%1000 == 0 {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	return fmt.Sprintf("%.1fms", float64(us)/1000)
}

// DiagnosticsStore holds each plugin folder's log in memory for the session.
type DiagnosticsStore struct {
	mu    sync.Mutex
	byDir map[string]*Diagnostics
}

// Get is the log for dir, made on first use.
func (s *DiagnosticsStore) Get(dir string) *Diagnostics {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.byDir == nil {
		s.byDir = map[string]*Diagnostics{}
	}
	d := s.byDir[dir]
	if d == nil {
		d = NewDiagnostics()
		s.byDir[dir] = d
	}
	return d
}

// Existing is the log for dir, or nil when there is none.
func (s *DiagnosticsStore) Existing(dir string) *Diagnostics {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.byDir[dir]
}

func (s *DiagnosticsStore) Remove(dir string) {
	s.mu.Lock()
	delete(s.byDir, dir)
	s.mu.Unlock()
}
