package player

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

// The vectors of testdata/alwave_short_pulse_6bands.json are from
// apple-like-waves (https://github.com/kmgcc/apple-like-waves), MIT License,
// Copyright (c) 2026 apple-like-waves contributors.
func TestAnalyzerGoldenVectors(t *testing.T) {
	data, err := os.ReadFile("testdata/alwave_short_pulse_6bands.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden struct {
		Steps []struct {
			DT     float64
			PCM    []float32
			Output Levels
		}
	}
	if err := json.Unmarshal(data, &golden); err != nil || len(golden.Steps) == 0 {
		t.Fatal("no vectors", err)
	}
	var a analyzer
	var pcm [window]float32
	for i, s := range golden.Steps {
		copy(pcm[:], pcm[len(s.PCM):])
		copy(pcm[window-len(s.PCM):], s.PCM)
		for band, got := range a.step(&pcm, 48000, s.DT) {
			if math.Abs(got-s.Output[band]) > 1e-4 {
				t.Errorf("step %d, band %d: %v, want %v", i, band, got, s.Output[band])
			}
		}
	}
}

func sine(hz, amp float64) *[window]float32 {
	pcm := new([window]float32)
	for i := range pcm {
		pcm[i] = float32(amp * math.Sin(2*math.Pi*hz*float64(i)/48000))
	}
	return pcm
}

func TestToneLightsItsBand(t *testing.T) {
	for band, hz := range []float64{50, 120, 300, 900, 2500, 7000} {
		var a analyzer
		var out Levels
		for range 120 {
			out = a.step(sine(hz, 0.5), 48000, 1.0/60)
		}
		if loudest(out) != band || out[band] < 0.2 || out[band] > 1 {
			t.Errorf("%v Hz: %v", hz, out)
		}
	}
}

func TestBeatJumpsThenSettles(t *testing.T) {
	var a analyzer
	for range 120 {
		a.step(sine(900, 0.02), 48000, 1.0/60)
	}
	hit := a.step(sine(900, 0.2), 48000, 1.0/60)[3]
	var rest Levels
	for range 120 {
		rest = a.step(sine(900, 0.2), 48000, 1.0/60)
	}
	if hit <= rest[3] {
		t.Errorf("a beat reached %v, the same sound held %v", hit, rest[3])
	}
	if got := a.stepBands(Levels{}, 1.0/60); got != (Levels{}) {
		t.Errorf("silence gave %v", got)
	}
}

func loudest(l Levels) int {
	best := 0
	for i, v := range l {
		if v > l[best] {
			best = i
		}
	}
	return best
}

// It runs 60 times a second while the bars move.
func TestAnalysisLeavesNoGarbage(t *testing.T) {
	var a analyzer
	pcm := sine(300, 0.5)
	a.step(pcm, 48000, 1.0/60)
	if n := testing.AllocsPerRun(100, func() { a.step(pcm, 48000, 1.0/60) }); n != 0 {
		t.Errorf("an analysis allocates %v times", n)
	}
}

// The spectrum is that of the definition, for sound of every pitch.
func TestMagnitudesAreThoseOfTheTransform(t *testing.T) {
	pcm := new([window]float32)
	for i := range pcm {
		pcm[i] = beat(i) + float32(math.Sin(float64(i*i%977)))/3
	}
	var got [window / 2]float64
	magnitudes(pcm, &got)
	at := func(k int) (re, im float64) {
		for i, v := range pcm {
			hann := 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/window)
			sin, cos := math.Sincos(-2 * math.Pi * float64(i*k%window) / window)
			re, im = re+float64(v)*hann*cos, im+float64(v)*hann*sin
		}
		return re, im
	}
	for k, v := range got {
		re, im := at(k)
		if k == 0 {
			im, _ = at(window / 2) // the highest is real, and kept with the lowest
		}
		if want := math.Hypot(re, im) * 2 / (window / 2); math.Abs(v-want) > 1e-12 {
			t.Fatalf("%d: %v, want %v", k, v, want)
		}
	}
}

func BenchmarkMagnitudes(b *testing.B) {
	pcm, out := sine(900, 0.5), new([window / 2]float64)
	for b.Loop() {
		magnitudes(pcm, out)
	}
}
