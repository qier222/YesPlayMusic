package player

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// positionStep is the least the position moves between two EventPositions.
const positionStep = 100 * time.Millisecond

// Progress is the latest settled media clock, sampled before UI delivery.
type Progress struct {
	ID         uint64
	Position   time.Duration
	At         time.Time
	Buffering  bool
	CachePause time.Time
}

// Progress never waits for the decoder or for a load holding fileMu.
func (p *Player) Progress() Progress {
	if p.queuedSeeks.Load() != 0 {
		return Progress{}
	}
	if v := p.progress.Load(); v != nil {
		return *v
	}
	return Progress{}
}

// EventKind says what happened.
type EventKind int

const (
	// EventPosition tells where in the file the player is.
	EventPosition EventKind = iota
	// EventDuration tells how long the file is.
	EventDuration
	// EventEnded says that the file played to its end, and that nothing was
	// queued after it.
	EventEnded
	// EventAdvanced says that the queued file plays now. Its ID is the event's.
	EventAdvanced
	// EventFailed says that the file cannot be played, as Err tells.
	EventFailed
)

// Event is something that happened to the file with ID.
type Event struct {
	Kind EventKind
	ID   uint64
	Time time.Duration // of EventPosition and EventDuration
	Err  error         // of EventFailed
}

// entry is a file that libmpv was given.
type entry struct {
	id        uint64
	mpv       int64 // libmpv's own ID of it
	path      string
	expiresAt time.Time
}

// why adds to a failure that the file is gone, which libmpv does not tell.
func (e entry) why(err error) error {
	if !filepath.IsAbs(e.path) {
		return err
	}
	if _, gone := os.Stat(e.path); errors.Is(gone, fs.ErrNotExist) {
		return errors.Join(err, fs.ErrNotExist)
	}
	return err
}

// playing is the file that plays now and the one after it.
type playing struct {
	resume *resumeSeek
	entry
	next entry // zero without one

	cachePause   time.Time
	buffering    bool           // mpv paused for cache, independent of the user pause
	loaded       bool           // whether it is open, and can be sought in
	ended        bool           // whether it played to its end
	seek         *time.Duration // where to go once it is open
	settling     bool           // a load or seek is on its way: positions are stale
	loadAt       time.Duration
	position     time.Duration
	duration     time.Duration
	watchHTTP    bool // backend diagnostics for this HTTP entry
	progressive  bool // confirmed non-segmented audio demuxer
	seeking      bool // suppress read errors from a cancelled pre-seek request
	httpRejected bool
	shortAt      uint64 // an explicitly short response from FFmpeg
	streamPos    uint64 // most recent byte position for this request
	streamSize   uint64 // declared resource size, when the backend knows it
	curlPartial  bool   // curl exhausted a transfer that did not deliver its declared bytes
	sequential   bool   // backend reports the stream cannot seek to a new request
}

// listen hands on the events of libmpv until it shuts down.
func (p *Player) listen(m *mpv) {
	// mpv can deliver END and START before already-buffered HTTP backend logs.
	// Its on_load hook prevents the successor from reading until the drain
	// completes, so late diagnostics still belong to the file that ended.
	var pending *mpvEventEndFile
	var startID int64
	var hookID uint64
	for {
		wait := float64(-1)
		if pending != nil {
			wait = 0
		}
		ev := m.waitEvent(m.handle, wait)
		switch ev.ID {
		case eventNone:
			if pending != nil {
				p.ended(m, pending)
				pending = nil
			}
			if startID != 0 {
				p.started(m, startID)
				startID = 0
			}
			if hookID != 0 {
				p.continueLoad(m, hookID)
				hookID = 0
			}
		case eventShutdown:
			return
		case eventHook:
			id := (*mpvEventHook)(ev.Data).ID
			if pending != nil {
				hookID = id
			} else {
				p.continueLoad(m, id)
			}
		case eventLogMessage:
			msg := (*mpvEventLogMessage)(ev.Data)
			p.noteHTTP(goString(msg.Prefix), goString(msg.Text))
		case eventStartFile:
			id := (*mpvEventStartFile)(ev.Data).EntryID
			if pending != nil {
				startID = id
			} else {
				p.started(m, id)
			}
		case eventFileLoaded:
			p.opened(m)
		case eventPlaybackRestart:
			p.settled(m)
		case eventEndFile:
			end := *(*mpvEventEndFile)(ev.Data)
			p.fileMu.Lock()
			watched := p.file.mpv == end.EntryID && p.file.watchHTTP
			p.fileMu.Unlock()
			if watched && end.Reason == endFileEOF {
				pending = &end
			} else if pending == nil || end.EntryID != startID {
				p.ended(m, &end)
			} else {
				// The deferred start was cancelled before its load hook.
				startID = 0
			}
		case eventPropertyChange:
			if prop := (*mpvEventProperty)(ev.Data); prop.Format == formatDouble && startID == 0 {
				p.changed(m, goString(prop.Name), seconds(*(*float64)(prop.Data)))
			} else if startID == 0 && prop.Format == formatFlag && goString(prop.Name) == "paused-for-cache" {
				p.cachePause(*(*int32)(prop.Data) != 0)
			}
		}
	}
}

// continueLoad checks at mpv's actual open boundary, after any initial wait.
func (p *Player) continueLoad(m *mpv, hookID uint64) {
	p.fileMu.Lock()
	id, at := p.file.id, p.file.loadAt
	expired := p.file.mpv != 0 && p.file.mpv == p.activeMPV &&
		!p.file.expiresAt.IsZero() && !p.now().Before(p.file.expiresAt)
	if expired {
		p.file.ended = true
		_, err := m.command("", "stop")
		logError(err)
	}
	p.fileMu.Unlock()
	logError(m.check(m.hookContinue(m.handle, hookID)))
	if expired {
		p.onEvent(Event{Kind: EventFailed, ID: id, Time: at, Err: model.ErrStreamExpired})
	}
}

// started notices that libmpv went on to the queued file.
func (p *Player) started(m *mpv, mpvID int64) {
	p.fileMu.Lock()
	p.activeMPV = mpvID
	next := p.file.next
	advanced := next.mpv == mpvID && next.mpv != 0
	if advanced {
		p.file = playing{entry: next, settling: true}
	}
	// Reset libmpv's log buffer on every entry boundary: queued diagnostics
	// from a file replaced or skipped are not evidence about the next one.
	m.requestLogs(m.handle, "no")
	p.file.watchHTTP = mpvID > 0 && p.file.mpv == mpvID && watchHTTP(p.file.path)
	p.file.shortAt, p.file.streamPos, p.file.httpRejected, p.file.curlPartial = 0, 0, false, false
	if p.file.watchHTTP {
		m.requestLogs(m.handle, "warn")
	}
	p.fileMu.Unlock()
	if advanced {
		p.onEvent(Event{Kind: EventAdvanced, ID: next.id})
	}
}

// opened catches up on what had to wait for the file to open.
func (p *Player) opened(m *mpv) {
	p.fileMu.Lock()
	if p.file.mpv != 0 && p.activeMPV != p.file.mpv {
		p.fileMu.Unlock()
		return
	}
	p.file.loaded = true
	if p.file.watchHTTP {
		p.file.progressive = progressiveAudio(m.propertyText("file-format"))
		if !p.file.progressive {
			p.file.watchHTTP = false
			m.requestLogs(m.handle, "no")
		} else {
			seekable, err := m.getFlag("seekable")
			p.file.sequential = err == nil && !seekable
			var size int64
			if m.getProperty(m.handle, "file-size", formatInt64, unsafe.Pointer(&size)) >= 0 && size > 0 {
				p.file.streamSize = uint64(size)
			}
		}
	}
	id := p.file.id
	if to := p.file.seek; to != nil {
		p.file.seek = nil
		if !p.file.expiresAt.IsZero() && !p.now().Before(p.file.expiresAt) {
			p.fileMu.Unlock()
			p.onEvent(Event{Kind: EventFailed, ID: id, Time: *to, Err: model.ErrStreamExpired})
			return
		}
		logError(seek(m, *to))
	}
	p.fileMu.Unlock()
	// libmpv tells of no change when the file before was as long.
	if d, err := m.getFloat("duration"); err == nil {
		p.fileMu.Lock()
		if p.file.id == id {
			p.file.duration = seconds(d)
		}
		p.fileMu.Unlock()
		p.onEvent(Event{Kind: EventDuration, ID: id, Time: seconds(d)})
	}
}

func (p *Player) settled(m *mpv) {
	p.meter.release()
	p.fileMu.Lock()
	if p.file.mpv != 0 && p.activeMPV != p.file.mpv {
		p.fileMu.Unlock()
		return
	}
	p.file.seeking = false
	r, id := p.file.resume, p.file.id
	if r == nil || !p.file.loaded {
		if p.file.loaded && p.file.settling && !p.file.ended {
			p.file.cachePause = time.Time{}
			p.file.buffering, _ = m.getFlag("paused-for-cache")
			if pos, err := m.getFloat("time-pos"); err == nil {
				p.progress.Store(&Progress{ID: id, Position: seconds(pos), At: time.Now(), Buffering: p.file.buffering, CachePause: p.file.cachePause})
			}
		}
		p.file.settling = false
		p.fileMu.Unlock()
		return
	}
	// loadfile may silently ignore start on a source that doesn't support
	// seeking. Do not unpause it at zero and pretend the song resumed.
	at, err := m.getFloat("time-pos")
	ok := err == nil && r.reached(seconds(at))
	if ok {
		p.file.settling = false
		p.file.resume = nil
		err = m.set("pause", yesNo(r.paused))
	}
	p.fileMu.Unlock()
	if !ok || err != nil {
		p.onEvent(Event{Kind: EventFailed, ID: id, Err: errResumePosition})
	}
}

func (p *Player) ended(m *mpv, end *mpvEventEndFile) {
	p.fileMu.Lock()
	f := p.file
	interrupted := end.Reason == endFileEOF && f.interrupted()
	if f.mpv == end.EntryID {
		p.file.ended, p.file.loaded = true, false
		if interrupted && f.next.mpv != 0 {
			// Stop before releasing the load hook, even if START was queued.
			p.file.next = entry{}
			_, err := m.command("", "stop")
			logError(err)
		}
	}
	p.fileMu.Unlock()
	if f.mpv != end.EntryID {
		return
	}
	switch end.Reason {
	case endFileEOF:
		if f.resume != nil {
			p.onEvent(Event{Kind: EventFailed, ID: f.id, Err: errResumePosition})
		} else if interrupted {
			p.onEvent(Event{Kind: EventFailed, ID: f.id, Time: f.position, Err: ErrStreamInterrupted})
		} else if f.next.mpv == 0 {
			p.onEvent(Event{Kind: EventEnded, ID: f.id})
		}
	case endFileError:
		p.onEvent(Event{Kind: EventFailed, ID: f.id, Err: f.why(m.check(end.Error))})
	}
}

// Cache transitions affect only the lyric clock. On refill wait for a
// fresh position instead of extrapolating from before the interruption.
func (p *Player) cachePause(held bool) {
	p.fileMu.Lock()
	defer p.fileMu.Unlock()
	f := &p.file
	if !f.loaded || f.ended || f.settling || f.mpv != p.activeMPV || f.buffering == held {
		return
	}
	f.buffering = held
	if held {
		f.cachePause = time.Now()
	}
	if v := p.progress.Load(); held && v != nil && v.ID == f.id {
		p.progress.Store(&Progress{ID: v.ID, Position: v.Position, At: f.cachePause, Buffering: true, CachePause: f.cachePause})
	}
}

func (p *Player) changed(m *mpv, name string, t time.Duration) {
	p.fileMu.Lock()
	if p.file.mpv != 0 && p.activeMPV != p.file.mpv {
		p.fileMu.Unlock()
		return
	}
	if p.file.watchHTTP && !p.file.seeking && name == "time-pos" {
		// FFmpeg may already have recovered natively. A packet read past the
		// cut means that diagnostic no longer describes an interruption.
		var pos int64
		if m.getProperty(m.handle, "stream-pos", formatInt64, unsafe.Pointer(&pos)) >= 0 && pos > 0 {
			p.file.streamPos = uint64(pos)
			if p.file.streamPos > p.file.shortAt {
				p.file.shortAt = 0
			}
		}
	}
	id, settling, moved := p.file.id, p.file.settling, t-p.file.position
	report := name == "duration" || !settling && (moved < 0 || moved >= positionStep)
	if name == "duration" && t > 0 {
		p.file.duration = t
	}
	if report && name == "time-pos" {
		p.file.position = t
		if p.file.loaded && !p.file.ended {
			p.progress.Store(&Progress{ID: id, Position: t, At: time.Now(), Buffering: p.file.buffering, CachePause: p.file.cachePause})
		}
	}
	p.fileMu.Unlock()
	if !report {
		return
	}
	kind := EventPosition
	if name == "duration" {
		kind = EventDuration
	}
	p.onEvent(Event{Kind: kind, ID: id, Time: t})
}

func seconds(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

func (p *Player) noteHTTP(backend, message string) {
	var at uint64
	var rejected, partial bool
	switch backend {
	case "ffmpeg":
		at, rejected = shortHTTPAt(message), httpRejected(message)
	case "curl":
		// mpv only logs this after its own retries have ended. A "retrying"
		// message and generic transport errors are not terminal short reads.
		partial = strings.TrimSpace(message) == "transfer failed: Transferred a partial file"
		rejected = httpRejected("http: " + strings.TrimSpace(message))
	}
	if at == 0 && !rejected && !partial {
		return
	}
	p.fileMu.Lock()
	defer p.fileMu.Unlock()
	if p.file.watchHTTP && !p.file.seeking && p.file.mpv == p.activeMPV {
		if rejected {
			p.file.httpRejected = true
		} else if partial {
			p.file.curlPartial = true
		} else if at >= p.file.streamPos {
			p.file.shortAt = at
		}
	}
}
