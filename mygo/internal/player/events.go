package player

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"
	"unsafe"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// positionStep is the least the position moves between two EventPositions.
const positionStep = 100 * time.Millisecond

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

	loaded          bool           // whether it is open, and can be sought in
	ended           bool           // whether it played to its end
	seek            *time.Duration // where to go once it is open
	settling        bool           // a load or seek is on its way: positions are stale
	position        time.Duration
	duration        time.Duration
	watchHTTP       bool // FFmpeg diagnostics for this HTTP entry
	progressive     bool // confirmed non-segmented audio demuxer
	seeking         bool // suppress read errors from a cancelled pre-seek request
	expiredResponse bool // HTTP 403/410 observed after this entry’s declared deadline
	httpRejected    bool
	shortAt         uint64 // an explicitly short response from FFmpeg
}

// listen hands on the events of libmpv until it shuts down.
func (p *Player) listen(m *mpv) {
	// libmpv delivers regular events before log messages already buffered.
	// For an expiring ticket, finish END_FILE after draining its remaining
	// diagnostics, never across the next START_FILE and without a timer.
	var pending *mpvEventEndFile
	var drained int
	for {
		wait := float64(-1)
		if pending != nil {
			wait = 0
		}
		ev := m.waitEvent(m.handle, wait)
		if pending != nil {
			drained++
		}
		if pending != nil && (drained > 64 || ev.ID == eventNone || ev.ID == eventEndFile || ev.ID == eventStartFile || ev.ID == eventShutdown) {
			p.ended(m, pending)
			pending = nil
		}
		switch ev.ID {
		case eventShutdown:
			return
		case eventLogMessage:
			msg := (*mpvEventLogMessage)(ev.Data)
			if goString(msg.Prefix) == "ffmpeg" {
				p.noteHTTP(goString(msg.Text))
			}
		case eventStartFile:
			p.started(m, (*mpvEventStartFile)(ev.Data).EntryID)
		case eventFileLoaded:
			p.opened(m)
		case eventPlaybackRestart:
			p.settled(m)
		case eventEndFile:
			end := *(*mpvEventEndFile)(ev.Data) // the libmpv pointer expires on the next wait
			p.fileMu.Lock()
			expired := p.file.mpv == end.EntryID && !p.file.expiresAt.IsZero() && !p.now().Before(p.file.expiresAt)
			p.fileMu.Unlock()
			if expired && (end.Reason == endFileError || end.Reason == endFileEOF) {
				pending = &end
				drained = 0
			} else {
				p.ended(m, &end)
			}
		case eventPropertyChange:
			if prop := (*mpvEventProperty)(ev.Data); prop.Format == formatDouble {
				p.changed(m, goString(prop.Name), seconds(*(*float64)(prop.Data)))
			}
		}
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
	// Explicitly loaded tickets subscribed before loadfile. For all other
	// entries (including a gapless handoff), discard any earlier diagnostics.
	if advanced || p.file.expiresAt.IsZero() {
		m.requestLogs(m.handle, "no")
	}
	p.file.watchHTTP = mpvID > 0 && p.file.mpv == mpvID && (watchHTTP(p.file.path) || !p.file.expiresAt.IsZero())
	p.file.shortAt, p.file.httpRejected, p.file.expiredResponse = 0, false, false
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
			// A segmented stream can log HTTP errors for distinct child URLs.
			// Its top-level deadline still applies to an explicit reopen or seek.
			p.file.expiredResponse = false
			p.file.watchHTTP = false
			m.requestLogs(m.handle, "no")
		}
	}
	id := p.file.id
	if to := p.file.seek; to != nil {
		p.file.seek = nil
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
	if f.mpv == end.EntryID {
		p.file.ended, p.file.loaded = true, false
	}
	p.fileMu.Unlock()
	if f.mpv != end.EntryID {
		return
	}
	switch end.Reason {
	case endFileEOF:
		if f.expiredResponse && f.duration > 0 && f.duration-f.position > time.Second {
			p.onEvent(Event{Kind: EventFailed, ID: f.id, Time: f.position, Err: model.ErrStreamExpired})
		} else if f.resume != nil {
			p.onEvent(Event{Kind: EventFailed, ID: f.id, Err: errResumePosition})
		} else if f.interrupted() {
			p.onEvent(Event{Kind: EventFailed, ID: f.id, Time: f.position, Err: ErrStreamInterrupted})
		} else if f.next.mpv == 0 {
			p.onEvent(Event{Kind: EventEnded, ID: f.id})
		}
	case endFileError:
		if f.expiredResponse {
			p.onEvent(Event{Kind: EventFailed, ID: f.id, Time: f.position, Err: model.ErrStreamExpired})
			return
		}
		p.onEvent(Event{Kind: EventFailed, ID: f.id, Err: f.why(m.check(end.Error))})
	}
}

func (p *Player) changed(m *mpv, name string, t time.Duration) {
	p.fileMu.Lock()
	if p.file.mpv != 0 && p.activeMPV != p.file.mpv {
		p.fileMu.Unlock()
		return
	}
	if p.file.shortAt > 0 && name == "time-pos" {
		// FFmpeg may already have recovered natively. A packet read past the
		// cut means that diagnostic no longer describes an interruption.
		var pos int64
		if m.getProperty(m.handle, "stream-pos", formatInt64, unsafe.Pointer(&pos)) >= 0 && pos > 0 && uint64(pos) > p.file.shortAt {
			p.file.shortAt = 0
		}
	}
	id, settling, moved := p.file.id, p.file.settling, t-p.file.position
	report := name == "duration" || !settling && (moved < 0 || moved >= positionStep)
	if name == "duration" && t > 0 {
		p.file.duration = t
	}
	if report && name == "time-pos" {
		p.file.position = t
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

func (p *Player) noteHTTP(message string) {
	at := shortHTTPAt(message)
	status := httpStatus(message)
	rejected := status != 0
	if at == 0 && !rejected {
		return
	}
	p.fileMu.Lock()
	defer p.fileMu.Unlock()
	if p.file.watchHTTP && p.file.mpv == p.activeMPV {
		if rejected {
			p.file.expiredResponse = p.file.expiredOn(status, p.now())
			p.file.httpRejected = true
		} else if !p.file.seeking {
			p.file.shortAt = at
		}
	}
}
