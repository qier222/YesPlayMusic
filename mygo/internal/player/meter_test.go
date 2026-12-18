package player

import (
	"encoding/json"
	"math"
	"os"
	"testing"
	"time"
)

// beat is a sample of the music the goldens are of: a beat and a few tones.
func beat(i int) float32 {
	t := float64(i) / 48000
	at := math.Mod(t, 0.4)
	v := 0.5 * math.Sin(2*math.Pi*60*at) * math.Exp(-at*9)
	for k, hz := range []float64{140, 330, 990, 2600, 7100} {
		v += 0.06 * math.Sin(2*math.Pi*hz*t) * (1 + math.Sin(2*math.Pi*float64(k+1)*t))
	}
	return float32(v)
}

// heardMusic is an ear for what a sound card was given until now, after a
// volume that makes half of it.
type heardMusic struct {
	m       *meter
	n, last int
	cleared int
}

func (e *heardMusic) hear() (Levels, bool) {
	if e.n == e.last {
		return Levels{}, false
	}
	e.last = e.n
	var pcm [window]float32
	for i := range pcm {
		if at := e.n - window + i; at >= e.cleared {
			pcm[i] = beat(at) / 2
		}
	}
	e.m.amplify(&pcm)
	return bandsOf(&pcm, 48000), true
}

func (e *heardMusic) blocks() bool { return false }
func (e *heardMusic) clear()       { e.cleared = e.n }
func (e *heardMusic) close()       {}

// testdata/flutter_levels.json is what LiveSpectrum of the Flutter version made
// of the same samples, 60 times a second: two seconds of music, which a sound
// card takes 512 samples at a time, and then none.
func TestLevelsAreThoseOfFlutter(t *testing.T) {
	data, err := os.ReadFile("testdata/flutter_levels.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden []Levels
	if err := json.Unmarshal(data, &golden); err != nil || len(golden) != 150 {
		t.Fatal("no golden", err)
	}
	m := &meter{}
	m.undo(0.5)
	e, l := &heardMusic{m: m}, &listening{resets: -1}
	start := time.Now()
	m.asked = start
	m.listen(e, l, start)
	for f, want := range golden {
		now := start.Add(time.Duration(f+1) * time.Second / 60)
		e.n = min((f+1)*800, 2*48000) / 512 * 512
		m.asked = now
		m.listen(e, l, now)
		for i, v := range m.levels {
			if math.Abs(v-want[i]) > 2e-3 {
				t.Fatalf("frame %d, band %d: %v, Flutter's is %v", f, i, v, want[i])
			}
		}
	}
	if !m.heard {
		t.Error("nothing was heard")
	}
}

// Nothing of a song shows in the one after it.
func TestAnotherSongStartsFromNothing(t *testing.T) {
	m := &meter{}
	m.undo(1)
	e, l := &heardMusic{m: m}, &listening{resets: -1}
	now := time.Now()
	step := func(samples int) Levels {
		now = now.Add(meterTick)
		e.n += samples
		m.asked = now
		m.listen(e, l, now)
		return m.levels
	}
	for range 30 {
		step(800)
	}
	if loudest(m.levels) < 0 || m.levels == (Levels{}) {
		t.Fatal("no levels")
	}
	m.hold()
	if got := step(800); got != (Levels{}) {
		t.Errorf("held at %v", got)
	}
	m.release()
	if step(0); m.levels != (Levels{}) || e.cleared != e.n {
		t.Errorf("the next song starts at %v", m.levels)
	}
}

// Analysis goes on for a moment after the last bars asked, then ends.
func TestMeterRestsWhenNobodyLooks(t *testing.T) {
	m := &meter{running: true}
	m.undo(1)
	e, l := &heardMusic{m: m}, &listening{resets: -1}
	now := time.Now()
	m.asked = now
	if !m.listen(e, l, now.Add(meterRest)) {
		t.Error("it rests too soon")
	}
	if m.listen(e, l, now.Add(meterRest+meterTick)) || m.running {
		t.Error("it goes on with nobody looking")
	}
	if meterTick < time.Second/60 {
		t.Errorf("an analysis each %v, more than 60 a second", meterTick)
	}
}

// countingEar is a near ear: music goes on by the clock, and each look counts.
type countingEar struct {
	heardMusic
	looks int
}

func (e *countingEar) hear() (Levels, bool) { e.looks++; e.n += 800; return e.heardMusic.hear() }

// What is near is measured by who looks, once for all who look at once, and by
// nobody else.
func TestNearSoundIsMeasuredAsItIsLookedAt(t *testing.T) {
	m := &meter{near: true}
	m.undo(0.5)
	e := &countingEar{heardMusic: heardMusic{m: m}}
	m.open = func() ear { return e }
	now := time.Now()
	look := func(after time.Duration) {
		now = now.Add(after)
		m.measure(now)
		m.asked = now
	}
	for range 60 {
		look(meterTick)
		look(time.Millisecond)
	}
	if e.looks != 60 || m.running || m.levels == (Levels{}) || !m.heard {
		t.Errorf("measured %d times for 60 looks by two, levels %v", e.looks, m.levels)
	}
	m.hold()
	if look(meterTick); m.levels != (Levels{}) {
		t.Errorf("held at %v", m.levels)
	}
	m.release()
	if look(meterTick); m.levels != (Levels{}) || e.cleared == 0 {
		t.Errorf("the next song starts at %v", m.levels)
	}
	for range 60 {
		look(meterTick)
	}
	by := m.by
	if look(meterRest + 1); m.by == by {
		t.Error("it goes on from what it heard before nobody looked")
	}
}
