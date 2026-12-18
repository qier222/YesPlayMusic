package widget

import (
	"encoding/json"
	"math"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestBarsFollowTheSound(t *testing.T) {
	heard, known := [barCount]float64{0.9, 0.1, 0.5, 0, 1, 0.3}, true
	b := &bars{playing: true, levels: func() ([barCount]float64, bool) { return heard, known }}
	now := time.Now()
	run := func(d time.Duration) (moving bool) {
		for end := now.Add(d); now.Before(end); {
			now = now.Add(time.Second / barFPS)
			moving = b.step(now)
		}
		return moving
	}
	if !run(2 * time.Second) {
		t.Error("the bars stopped while the song plays")
	}
	for i, v := range b.height {
		if abs(v.at-float32(heard[i])) > 0.01 {
			t.Errorf("bar %d is at %v, the sound at %v", i, v.at, heard[i])
		}
	}
	known = false
	if run(2 * time.Second); b.targets() != b.dance() {
		t.Error("the bars do not dance on their own without levels")
	}
	b.playing, known = false, true
	if run(3 * time.Second) {
		t.Error("the bars move on while paused")
	}
	for i, v := range b.height {
		if v.at != 0 {
			t.Errorf("bar %d rests at %v", i, v.at)
		}
	}
}

// testdata/flutter_bars.json has the heights of Flutter's CapsuleSprings, 60 a
// second: for 20 frames each of three sounds, then paused.
func TestBarsMoveAsFlutters(t *testing.T) {
	data, err := os.ReadFile("testdata/flutter_bars.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden [][barCount]float32
	if err := json.Unmarshal(data, &golden); err != nil || len(golden) != 120 {
		t.Fatal("no golden", err)
	}
	var heard [barCount]float64
	now := time.Now()
	b := &bars{last: now, levels: func() ([barCount]float64, bool) { return heard, true }}
	for f, want := range golden {
		b.playing = f < 60
		for i := range heard {
			heard[i] = float64((i*3+f/20*5)%11) / 10
		}
		now = now.Add(time.Second / 60)
		b.step(now)
		for i, v := range b.height {
			if abs(v.at-want[i]) > 2e-3 {
				t.Fatalf("frame %d, bar %d: %v, Flutter's is %v", f, i, v.at, want[i])
			}
		}
	}
	if barFPS != 60 {
		t.Errorf("drawn %d times a second, Flutter's 60", barFPS)
	}
}

// On any display the bars show 60 frames a second, or as many as it has: never
// more, and none of them skipped for the frame before having come late.
func TestBarsKeepTheirPaceOnAnyDisplay(t *testing.T) {
	for _, hz := range []float64{50, 59.94, 60, 75, 100, 120, 144, 165, 240} {
		b := &bars{playing: true}
		start := time.Now()
		now, frames := start, 0
		for now.Sub(start) < 10*time.Second {
			frames++
			// The frame begins a little after the refresh, and the one it asks
			// for waits for the first refresh after that.
			ask := now.Add(300 * time.Microsecond)
			ask = ask.Add(b.next(ask)).Add(200 * time.Microsecond)
			now = start.Add(time.Duration(math.Ceil(ask.Sub(start).Seconds()*hz) / hz * float64(time.Second)))
		}
		if got, want := float64(frames)/10, min(hz, barFPS); math.Abs(got-want) > 1 {
			t.Errorf("at %v Hz: %v frames a second, want %v", hz, got, want)
		}
	}
}

// The bars ask for their levels once a frame, which is also what keeps the
// sound being analysed: at most 60 times a second while the song plays, and
// not at all once it is paused or they are gone.
func TestBarsDrawAtMost60TimesASecond(t *testing.T) {
	drawn := 0
	playing, shown := ui.NewSignal(true), ui.NewSignal(true)
	w := ui.NewTester(func() {
		ui.Show(shown.Get, func() {
			PlayingBars(playing, func() ([barCount]float64, bool) { drawn++; return [barCount]float64{0.5}, true })
		})
	}, 100, 100)
	defer w.Close()
	second := func() int { drawn = 0; w.Advance(time.Second); return drawn }
	if n := second(); n < 55 || n > 61 {
		t.Errorf("drawn %d times in a second", n)
	}
	playing.Set(false)
	second()
	if n := second(); n != 0 {
		t.Errorf("drawn %d times a second while paused", n)
	}
	playing.Set(true)
	if n := second(); n < 30 {
		t.Errorf("drawn %d times a second as it plays on", n)
	}
	shown.Set(false)
	second()
	if n, timers := second(), w.Timers(); n != 0 || timers != 0 {
		t.Errorf("drawn %d times a second when gone, with %d timers", n, timers)
	}
}

// Bars that draw nothing new paint no frames: through a silence of the song
// they rest, and the frame the sound comes back in shows it.
func TestBarsPaintNothingWhileStill(t *testing.T) {
	var heard [barCount]float64
	loud := false
	w := ui.NewTester(func() {
		PlayingBars(ui.NewSignal(true), func() ([barCount]float64, bool) {
			if loud {
				for i := range heard {
					heard[i] = math.Mod(heard[i]+0.37+0.1*float64(i), 1)
				}
			}
			return heard, true
		})
	}, 100, 100)
	defer w.Close()
	frames := func(d time.Duration) int {
		before := w.Stats().Frames
		w.Advance(d)
		return int(w.Stats().Frames - before)
	}
	frames(2 * time.Second) // they settle into the silence
	if n := frames(time.Second); n != 0 {
		t.Errorf("%d frames a second through a silence", n)
	}
	loud = true
	if n := frames(time.Second / 20); n < 2 {
		t.Errorf("%d frames in the 50 ms after the sound came back", n)
	}
	if n := frames(time.Second); n < 55 || n > 61 {
		t.Errorf("%d frames a second as the bars move", n)
	}
}
