// Package player plays audio files with libmpv, which it loads at run time.
package player

import (
	"errors"
	"fmt"
	"log"
	"maps"
	"net/http"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// muteEnv names the environment variable that keeps the player silent, for
// tests on a computer somebody works at.
const muteEnv = "YPM_MUTE"

// File is something to play. The events of it carry its ID.
type File struct {
	ExpiresAt time.Time // source-declared HTTP request deadline
	ID        uint64
	Path      string // a file, or the web address of a stream
	Gain      Gain
	// Resume verifies a recovery seek before letting the reopened file play.
	Resume bool
	// Headers go with the request for a stream.
	Headers map[string]string
}

// options are mpv's options for playing the file, besides where it starts.
func (f File) options() []string {
	opts := []string{"replaygain=" + string(f.Gain)}

	for _, k := range slices.Sorted(maps.Keys(f.Headers)) {
		v := f.Headers[k]
		if strings.EqualFold(k, "User-Agent") {
			opts = append(opts, "user-agent="+quoted(v))
			continue
		}
		opts = append(opts, "http-header-fields-append="+quoted(k+": "+v))
	}
	if p := proxyFor(f.Path); p != "" {
		opts = append(opts, "http-proxy="+quoted(p))
	}
	return opts
}

// proxyOf is the proxy of a request; libmpv finds none by itself.
var proxyOf = http.ProxyFromEnvironment

// proxyFor is the proxy a file plays through, empty for none.
func proxyFor(path string) string {
	if !strings.HasPrefix(path, "http://") && !strings.HasPrefix(path, "https://") {
		return ""
	}
	req, err := http.NewRequest(http.MethodGet, path, nil)
	if err != nil {
		return ""
	}
	if u, err := proxyOf(req); err == nil && u != nil && u.Scheme == "http" {
		return u.String()
	}
	return ""
}

// quoted puts a value in mpv's length-prefixed form, so commas and equal
// signs in it stay part of it.
func quoted(v string) string { return fmt.Sprintf("%%%d%%%s", len(v), v) }

// Gain says by which of its ReplayGain tags the volume of a file is evened
// out.
type Gain string

const (
	GainOff   Gain = "no"
	GainTrack Gain = "track"
	GainAlbum Gain = "album"
)

// Player plays one file after the other. Its methods return at once and run in
// order on a goroutine of their own, so that the interface never waits for the
// audio device.
type Player struct {
	progress    atomic.Pointer[Progress]
	queuedSeeks atomic.Int32

	onEvent func(Event)
	now     func() time.Time
	silent  bool
	stopped chan struct{}
	launch  sync.Once

	mu     sync.Mutex
	wake   *sync.Cond
	calls  []call
	closed bool

	// fileMu guards file. It is held while a file is loaded: the events of the
	// new one wait until its ID is known.
	fileMu    sync.Mutex
	file      playing
	activeMPV int64 // last START_FILE seen on the event thread; protected by fileMu

	meter meter
	// handle is for the meter, nil unless libmpv runs. It is not used while
	// handleMu is held by others.
	handleMu sync.Mutex
	handle   *mpv

	// Only calls touch these.
	loudness  loudness
	equalizer model.Gains
	filters   string // at work besides the equalizer
}

// call is work for libmpv. fail is run instead when there is no libmpv.
type call struct {
	run  func(*mpv)
	fail func(error)
}

// New makes a player. Calls queue until Start opens libmpv.
func New(onEvent func(Event)) *Player { return newPlayer(onEvent, time.Now) }

func newPlayer(onEvent func(Event), now func() time.Time) *Player {
	p := &Player{
		now: now, onEvent: onEvent, silent: os.Getenv(muteEnv) != "", stopped: make(chan struct{}),
		loudness: loudness{fade: 1},
	}
	p.wake = sync.NewCond(&p.mu)
	return p
}

// Start begins processing queued calls on the player goroutine.
func (p *Player) Start() { p.launch.Do(func() { go p.run() }) }

// Load plays a file from start, in place of the one playing and the one
// queued. It may wait there, paused.
func (p *Player) Load(f File, start time.Duration, paused bool) {
	fail := func(err error) { p.onEvent(Event{Kind: EventFailed, ID: f.ID, Err: err}) }
	p.add(call{fail: fail, run: func(m *mpv) {
		if !f.ExpiresAt.IsZero() && !p.now().Before(f.ExpiresAt) {
			p.onEvent(Event{Kind: EventFailed, ID: f.ID, Time: start, Err: model.ErrStreamExpired})
			return
		}
		if err := p.load(m, f, start, paused); err != nil {
			fail(err)
		}
	}})
}

// Queue plays a file without a deadline right after the one playing.
func (p *Player) Queue(f File) {
	if !f.ExpiresAt.IsZero() {
		return
	}
	p.do(func(m *mpv) {
		p.fileMu.Lock()
		defer p.fileMu.Unlock()
		if p.file.ended {
			return // too late, and said so
		}
		id, err := m.load(f.Path, "append", f.options()...)
		if err != nil {
			log.Print(err) // the player stops after this file, as if none was queued
			return
		}
		p.file.next = entry{id: f.ID, mpv: id, path: f.Path}
	})
}

// Unqueue takes back what Queue did.
func (p *Player) Unqueue() {
	p.do(func(m *mpv) {
		p.fileMu.Lock()
		_, err := m.command("", "playlist-clear") // all but the one playing
		logError(err)
		id, late := p.file.id, p.file.ended && p.file.next.mpv != 0
		p.file.next = entry{}
		p.fileMu.Unlock()
		if late {
			p.onEvent(Event{Kind: EventEnded, ID: id})
		}
	})
}

// Stop plays nothing more.
func (p *Player) Stop() {
	p.do(func(m *mpv) {
		p.fileMu.Lock()
		defer p.fileMu.Unlock()
		p.file = playing{}
		p.meter.hold()
		_, err := m.command("", "stop")
		logError(err)
	})
}

// SetPaused holds or continues the playback.
func (p *Player) SetPaused(paused bool) {
	p.do(func(m *mpv) {
		p.fileMu.Lock()
		defer p.fileMu.Unlock()
		if r := p.file.resume; r != nil {
			r.paused = paused
			return
		}
		logError(m.set("pause", yesNo(paused)))
	})
}

// Seek goes to a time of the file. While the file is still being opened, it
// goes there once it is.
func (p *Player) Seek(to time.Duration) {
	// Hide the old snapshot immediately, including while another seek
	// is ahead of this one on the command queue.
	p.queuedSeeks.Add(1)
	p.do(func(m *mpv) {
		p.fileMu.Lock()
		p.progress.Store(nil)
		p.queuedSeeks.Add(-1)
		if !p.file.expiresAt.IsZero() && !p.now().Before(p.file.expiresAt) {
			id := p.file.id
			p.fileMu.Unlock()
			p.onEvent(Event{Kind: EventFailed, ID: id, Time: to, Err: model.ErrStreamExpired})
			return
		}
		defer p.fileMu.Unlock()
		p.file.settling, p.file.seeking = true, true
		if r := p.file.resume; r != nil {
			r.at = to
		}
		p.file.shortAt, p.file.streamPos, p.file.httpRejected, p.file.curlPartial = 0, 0, false, false
		if p.file.watchHTTP {
			m.requestLogs(m.handle, "no")
			m.requestLogs(m.handle, "warn")
		}
		if !p.file.loaded {
			p.file.seek = &to
			return
		}
		if err := seek(m, to); err != nil {
			p.file.settling, p.file.seeking = false, false // it just ended
		}
	})
}

// SetGain evens out the volume of the file playing in another way.
func (p *Player) SetGain(g Gain) {
	p.do(func(m *mpv) { logError(m.set("replaygain", string(g))) })
}

// Close stops the playback and waits for libmpv to let go of the device.
func (p *Player) Close() {
	// If toolkit startup was cancelled, do not open libmpv or wait for it.
	p.launch.Do(func() { close(p.stopped) })
	p.mu.Lock()
	p.closed = true
	p.wake.Signal()
	p.mu.Unlock()
	select {
	case <-p.stopped:
	case <-time.After(2 * time.Second):
	}
}

func (p *Player) do(run func(*mpv)) { p.add(call{run: run, fail: func(error) {}}) }

func (p *Player) add(c call) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls = append(p.calls, c)
	p.wake.Signal()
}

// next waits for a call. It reports false once the player is closed.
func (p *Player) next() (call, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for len(p.calls) == 0 && !p.closed {
		p.wake.Wait()
	}
	if p.closed {
		return call{}, false
	}
	c := p.calls[0]
	p.calls = p.calls[1:]
	return c, true
}

// mpvOptions are libmpv's options at start.
func mpvOptions(goos string) [][2]string {
	opts := [][2]string{
		{"config", "no"},
		{"terminal", "no"},
		{"idle", "yes"},
		{"prefetch-playlist", "no"},
		{"vid", "no"},
		{"sid", "no"},
		{"sub-auto", "no"},
		{"audio-display", "no"},
		{"ytdl", "no"},
		{"load-scripts", "no"},
		// Parts of mpv's own interface, each a thread running Lua.
		{"osc", "no"},
		{"load-stats-overlay", "no"},
		{"load-console", "no"},
		{"load-select", "no"},
		{"load-positioning", "no"},
		{"load-commands", "no"},
		{"load-context-menu", "no"},
		{"input-media-keys", "no"},
		{"media-controls", "no"},
		{"audio-client-name", "YesPlayMusic"},
	}
	// mpv's next Windows driver, OpenAL, crashes the process when another app
	// holds the audio device exclusively. Stay on WASAPI and fail the load.
	if goos == "windows" {
		opts = append(opts, [2]string{"ao", "wasapi"})
	}
	return opts
}

func (p *Player) run() {
	defer close(p.stopped)
	m, err := openMPV(mpvOptions(runtime.GOOS))
	if err == nil {
		err = m.check(m.hookAdd(m.handle, 0, "on_load", 0))
		if err == nil && p.silent {
			err = mute(m)
		}
		if err != nil {
			m.terminate(m.handle)
		}
	}
	if err != nil {
		log.Print(err)
		for c, ok := p.next(); ok; c, ok = p.next() {
			c.fail(err)
		}
		return
	}
	logError(m.check(m.observe(m.handle, 0, "time-pos", formatDouble)))
	logError(m.check(m.observe(m.handle, 0, "duration", formatDouble)))
	logError(m.check(m.observe(m.handle, 0, "paused-for-cache", formatFlag)))
	p.listenIn(m)
	events := make(chan struct{})
	go func() {
		defer close(events)
		p.listen(m)
	}()
	for c, ok := p.next(); ok; c, ok = p.next() {
		c.run(m)
	}
	p.handleMu.Lock()
	p.handle = nil
	p.handleMu.Unlock()
	_, _ = m.command("", "quit")
	<-events
	m.terminate(m.handle)
}

func (p *Player) load(m *mpv, f File, start time.Duration, paused bool) error {
	if p.silent {
		if err := verifySilence(m); err != nil {
			return err
		}
	}
	p.fileMu.Lock()
	defer p.fileMu.Unlock()
	checking := f.Resume && start > 0
	if err := m.set("pause", yesNo(checking || paused)); err != nil {
		return err
	}
	p.meter.hold()
	id, err := m.load(f.Path, "replace", append(f.options(), "start="+timeArg(start))...)
	if err != nil {
		return err
	}
	p.file = playing{entry: entry{id: f.ID, mpv: id, path: f.Path, expiresAt: f.ExpiresAt}, loadAt: start, settling: true}
	if checking {
		p.file.resume = &resumeSeek{at: start, paused: paused}
	}
	return nil
}

func seek(m *mpv, to time.Duration) error {
	_, err := m.command("", "seek", timeArg(to), "absolute")
	return err
}

// timeArg writes a time in seconds, as libmpv reads it.
func timeArg(t time.Duration) string { return strconv.FormatFloat(t.Seconds(), 'f', 3, 64) }

// mute makes the player silent.
var mute = func(m *mpv) error { return errors.Join(m.set("mute", "yes"), m.setFloat("volume", 0)) }

// errAudible is the error of a load refused because the player could be heard.
var errAudible = errors.New("player: not silent")

// verifySilence reads back that nothing can be heard.
func verifySilence(m *mpv) error {
	volume, err := m.getFloat("volume")
	if err != nil {
		return err
	}
	mute, err := m.getFlag("mute")
	if err != nil {
		return err
	}
	if volume != 0 || !mute {
		return fmt.Errorf("%w: %s is set, but the volume is %v (muted: %v)", errAudible, muteEnv, volume, mute)
	}
	return nil
}

func yesNo(v bool) string {
	if v {
		return "yes"
	}
	return "no"
}

func logError(err error) {
	if err != nil {
		log.Print(err)
	}
}
