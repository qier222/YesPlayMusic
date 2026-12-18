package player

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"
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
	id   uint64
	mpv  int64 // libmpv's own ID of it
	path string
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
	entry
	next entry // zero without one

	loaded   bool           // whether it is open, and can be sought in
	ended    bool           // whether it played to its end
	seek     *time.Duration // where to go once it is open
	settling bool           // a load or seek is on its way: positions are stale
	position time.Duration
}

// listen hands on the events of libmpv until it shuts down.
func (p *Player) listen(m *mpv) {
	for {
		ev := m.waitEvent(m.handle, -1)
		switch ev.ID {
		case eventShutdown:
			return
		case eventStartFile:
			p.started((*mpvEventStartFile)(ev.Data).EntryID)
		case eventFileLoaded:
			p.opened(m)
		case eventPlaybackRestart:
			p.settled()
		case eventEndFile:
			p.ended(m, (*mpvEventEndFile)(ev.Data))
		case eventPropertyChange:
			if prop := (*mpvEventProperty)(ev.Data); prop.Format == formatDouble {
				p.changed(goString(prop.Name), seconds(*(*float64)(prop.Data)))
			}
		}
	}
}

// started notices that libmpv went on to the queued file.
func (p *Player) started(mpvID int64) {
	p.fileMu.Lock()
	next := p.file.next
	advanced := next.mpv == mpvID && next.mpv != 0
	if advanced {
		p.file = playing{entry: next, settling: true}
	}
	p.fileMu.Unlock()
	if advanced {
		p.onEvent(Event{Kind: EventAdvanced, ID: next.id})
	}
}

// opened catches up on what had to wait for the file to open.
func (p *Player) opened(m *mpv) {
	p.fileMu.Lock()
	p.file.loaded = true
	id := p.file.id
	if to := p.file.seek; to != nil {
		p.file.seek = nil
		logError(seek(m, *to))
	}
	p.fileMu.Unlock()
	// libmpv tells of no change when the file before was as long.
	if d, err := m.getFloat("duration"); err == nil {
		p.onEvent(Event{Kind: EventDuration, ID: id, Time: seconds(d)})
	}
}

func (p *Player) settled() {
	p.meter.release()
	p.fileMu.Lock()
	defer p.fileMu.Unlock()
	p.file.settling = false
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
		if f.next.mpv == 0 {
			p.onEvent(Event{Kind: EventEnded, ID: f.id})
		}
	case endFileError:
		p.onEvent(Event{Kind: EventFailed, ID: f.id, Err: f.why(m.check(end.Error))})
	}
}

func (p *Player) changed(name string, t time.Duration) {
	p.fileMu.Lock()
	id, settling, moved := p.file.id, p.file.settling, t-p.file.position
	report := name == "duration" || !settling && (moved < 0 || moved >= positionStep)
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
