package player

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/ebitengine/purego"
)

const tapLibrary = "libypmtap.dylib"

// listenIn has the meter hear the samples libmpv plays, through the library of
// native/tap. Without it a filter measures, in coarser steps.
func (p *Player) listenIn(m *mpv) {
	t, err := openTap()
	if err != nil {
		log.Print(err)
		p.listenByFilter(m)
		return
	}
	p.meter.mu.Lock()
	p.meter.open = func() ear { return &tapEar{tap: t, gain: p.meter.amplify, last: t.read(nil, 0)} }
	p.meter.near = true
	p.meter.mu.Unlock()
}

// tap has the latest samples libmpv gave the sound card, after its volume.
type tap struct {
	install func(inMPV uintptr) int32
	read    func(out *float32, n int32) int64 // how many there were in all
	rate    func() float64
	clear   func()
}

// openTap must be called before libmpv first plays.
func openTap() (*tap, error) {
	lib, err := openTapLibrary()
	if err != nil {
		return nil, fmt.Errorf("player: tap: %w", err)
	}
	t := &tap{}
	purego.RegisterLibFunc(&t.install, lib, "ypm_tap_install_in")
	purego.RegisterLibFunc(&t.read, lib, "ypm_tap_read")
	purego.RegisterLibFunc(&t.rate, lib, "ypm_tap_rate")
	purego.RegisterLibFunc(&t.clear, lib, "ypm_tap_clear")
	mpv, err := openLibrary()
	if err != nil {
		return nil, err
	}
	sym, err := librarySymbol(mpv, "mpv_create")
	if err != nil {
		return nil, err
	}
	if t.install(sym) != 1 {
		return nil, errors.New("player: tap: libmpv cannot be heard")
	}
	return t, nil
}

// openTapLibrary opens the library shipped with the app, else the one
// scripts/tap.sh built for go run.
func openTapLibrary() (uintptr, error) {
	names := []string{filepath.Join("native", "tap", "build", tapLibrary)}
	if exe, err := os.Executable(); err == nil {
		names = append([]string{filepath.Join(filepath.Dir(exe), "..", "Frameworks", tapLibrary)}, names...)
	}
	var errs []error
	for _, name := range names {
		abs, err := filepath.Abs(name)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		lib, err := purego.Dlopen(abs, purego.RTLD_NOW|purego.RTLD_LOCAL)
		if err == nil {
			return lib, nil
		}
		errs = append(errs, err)
	}
	return 0, errors.Join(errs...)
}

// tapEar analyzes the samples of a tap.
type tapEar struct {
	tap  *tap
	gain func(*[window]float32)
	last int64 // how many samples there were
	pcm  [window]float32
}

func (e *tapEar) hear() (Levels, bool) {
	n := e.tap.read(&e.pcm[0], window)
	if n == e.last {
		return Levels{}, false
	}
	e.last = n
	e.gain(&e.pcm)
	return bandsOf(&e.pcm, e.tap.rate()), true
}

func (e *tapEar) blocks() bool { return false }
func (e *tapEar) clear()       { e.tap.clear() }
func (e *tapEar) close()       {}
