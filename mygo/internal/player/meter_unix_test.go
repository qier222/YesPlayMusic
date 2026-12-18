//go:build darwin || linux

package player

import (
	"math"
	"testing"
	"time"
)

func TestBandVolumes(t *testing.T) {
	meta := map[string]string{"lavfi.astats.1.RMS_level": "-3"}
	if _, ok := bandVolumes(meta); ok {
		t.Error("read the bands without any")
	}
	for i, v := range []string{"0", "-20", "-inf", "nan", "-40.5", "-6"} {
		meta["lavfi.astats."+string(rune('3'+i))+".RMS_level"] = v
	}
	got, ok := bandVolumes(meta)
	if !ok || got[0] != filterScale[0] || math.Abs(got[1]-filterScale[1]/10) > 1e-9 || got[2] != 0 || got[3] != 0 {
		t.Errorf("read %v, %v", got, ok)
	}
}

// What comes out of the meter is what libmpv plays to two speakers without it.
func TestMeterKeepsTheSound(t *testing.T) {
	const rate, length = 44100, 4 // seconds: libmpv must not be done with it at once
	for _, channels := range []int{1, 2, 6} {
		samples := make([]int16, channels*rate*length)
		for i := range samples {
			c, at := i%channels, float64(i/channels)/rate
			samples[i] = int16(3000 * math.Sin(2*math.Pi*200*float64(c+1)*at))
		}
		file := writeWAV(t, channels, rate, samples)
		plain, metered := record(t, file, "format=channels=stereo", nil), record(t, file, meterFilter(), nil)
		if len(plain) < rate*length || len(metered) != len(plain) {
			t.Fatalf("%d channels: recorded %d and %d samples", channels, len(plain), len(metered))
		}
		for i, want := range plain {
			if got := metered[i]; got-want > 1 || want-got > 1 {
				t.Fatalf("%d channels: sample %d is %d, want %d", channels, i, got, want)
			}
		}
	}
}

func TestLevelsFollowTheSound(t *testing.T) {
	p, events := startMuted(t)
	p.SetVolume(1)
	// Two seconds of silence, then a tone in the third band.
	file := wave(t, 5*time.Second, func(s float64) float64 {
		if s < 2 {
			return 0
		}
		return 0.5 * math.Sin(2*math.Pi*300*s)
	})
	p.Load(File{ID: 1, Path: file, Gain: GainOff}, time.Second, false)
	var got Levels
	for deadline := time.After(6 * time.Second); got[2] < 0.1; {
		select {
		case <-events:
		case <-time.After(5 * time.Millisecond):
		case <-deadline:
			t.Fatal("the levels never rose")
		}
		got, _ = p.Levels()
	}
	if loudest(got) != 2 {
		t.Errorf("300 Hz lights %v", got)
	}
	p.handleMu.Lock()
	heard, err := p.handle.getFloat("audio-pts")
	p.handleMu.Unlock()
	if err != nil || math.Abs(heard-2) > 0.15 {
		t.Errorf("rose %v s into the file (%v), the sound starts at 2 s", heard, err)
	}
	p.Stop()
	for range 100 {
		if got, ok := p.Levels(); ok && got == (Levels{}) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Error("the levels outlast the song")
}
