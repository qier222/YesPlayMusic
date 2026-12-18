package player

import (
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// What libmpv gives the sound card gets to the meter, also after a pause, and
// no filter measures beside it. Muted, all of it is silence.
func TestTheTapHearsLibmpv(t *testing.T) {
	if testing.Short() {
		t.Skip("builds C")
	}
	if exec.Command("xcrun", "--find", "clang").Run() != nil {
		t.Skip("no C compiler here")
	}
	script, err := filepath.Abs("../../scripts/tap.sh")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if text, err := exec.Command(script, filepath.Join(dir, "native", "tap", "build", tapLibrary)).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, text)
	}
	if _, err := os.Stat("/opt/homebrew/lib/libmpv.2.dylib"); err != nil {
		t.Skip("no libmpv here")
	}
	file := wave(t, 20*time.Second, func(s float64) float64 { return 0.3 * math.Sin(2*math.Pi*300*s) })
	t.Chdir(dir) // where go run looks for the library

	p, events := startMuted(t)
	p.SetVolume(1)
	p.Load(File{ID: 1, Path: file, Gain: GainOff}, 0, false)
	waitFor(t, events, "playing", func(e Event) bool { return e.Kind == EventPosition && e.Time > 0 })
	p.Levels()
	p.meter.mu.Lock()
	ear, ok := p.meter.open().(*tapEar)
	p.meter.mu.Unlock()
	if !ok {
		t.Fatal("libmpv is not heard through the tap")
	}
	if p.filters != "" {
		t.Errorf("a filter measures too: %s", p.filters)
	}
	flows := func() int64 {
		before := ear.tap.read(nil, 0)
		time.Sleep(500 * time.Millisecond)
		return ear.tap.read(nil, 0) - before
	}
	rate := ear.tap.rate()
	if n := float64(flows()); rate < 8000 || n < rate/4 || n > rate {
		t.Errorf("%v samples in half a second, at %v a second", n, rate)
	}
	if levels, heard := p.Levels(); !heard || levels != (Levels{}) {
		t.Errorf("muted it hears %v, %v", levels, heard)
	}
	p.SetPaused(true) // libmpv goes on with silence for some seconds
	time.Sleep(300 * time.Millisecond)
	p.SetPaused(false)
	time.Sleep(300 * time.Millisecond)
	if n := flows(); n == 0 {
		t.Error("nothing is heard after a pause")
	}
}
