package player

import (
	"math"
	"math/bits"
	"sync"
)

// The analysis is a port of apple-like-waves
// (https://github.com/kmgcc/apple-like-waves), MIT License,
// Copyright (c) 2026 apple-like-waves contributors, with its default tuning.

// Bands is how many parts of the spectrum Levels tells apart, from the lowest
// to the highest.
const Bands = 6

// Levels are heights from 0 to 1, one for each band.
type Levels [Bands]float64

const (
	window = 2048 // samples

	punchBase    = 1.05
	gateLow      = 0.35
	slowTau      = 0.8 // seconds
	deadbandLow  = 0.01
	deadbandHigh = 0.06
)

var (
	bandEdges   = [Bands + 1]float64{20, 81, 170, 527, 1500, 4500, 10000} // Hz
	bandGain    = Levels{0.706, 0.706, 0.433, 0.433, 0.339, 0.300}
	bandPower   = Levels{1.15, 0.85, 0.75, 0.85, 0.70, 0.75}
	bandPunch   = Levels{3.45, 2.07, 3.45, 11.5, 1.38, 1.38}
	calibration = Levels{1.828, 1.765, 1.324, 1.351, 1.369, 1.424}
	lookBack    = [3]float64{0.5, 0.3, 0.2}
)

// analyzer turns how loud each band is into heights that jump at a beat.
type analyzer struct {
	history [len(lookBack)]Levels // latest first
	slow    Levels
}

// stepBands moves on by dt seconds with the loudness of each band.
func (a *analyzer) stepBands(loud Levels, dt float64) Levels {
	var value, out Levels
	for i, v := range loud {
		value[i] = clamp01(math.Pow(max(v*bandGain[i], 0), bandPower[i]))
	}
	alpha := 1 - math.Exp(-min(max(dt, 0.001), 0.2)/slowTau)
	for i, v := range value {
		a.slow[i] += (v - a.slow[i]) * alpha
		ref := 0.0
		for t, share := range lookBack {
			ref += share * a.history[t][i]
		}
		rise := max(v-ref, 0)
		amount := bandPunch[i]*clamp01(1-a.slow[i]/gateLow) + punchBase
		out[i] = clamp01(v + amount*rise*clamp01((rise-deadbandLow)/(deadbandHigh-deadbandLow)))
	}
	copy(a.history[1:], a.history[:])
	a.history[0] = value
	return out
}

// step moves on by dt seconds with the latest samples at a rate per second.
func (a *analyzer) step(pcm *[window]float32, rate, dt float64) Levels {
	return a.stepBands(bandsOf(pcm, rate), dt)
}

// bandsOf is how loud each band of the samples is.
func bandsOf(pcm *[window]float32, rate float64) Levels {
	const scale = 2 * 1.632993161855452 // 2·√(8/3)
	var out Levels
	band := 0
	var heard [window / 2]float64
	magnitudes(pcm, &heard)
	for i, m := range &heard {
		f := float64(i) * rate / window
		if lo, hi := bandEdges[band], bandEdges[band+1]; f < lo || f > hi {
			for band+1 < Bands && f >= bandEdges[band+1] {
				band++
			}
			// What lies outside spills in, weighted down by the width.
			out[band] += m / (hi - lo)
		} else {
			out[band] += m
		}
	}
	for i := range out {
		out[i] *= scale / calibration[i]
	}
	return out
}

type waveTable struct {
	hann    [window]float64
	turns   [window / 2]complex128 // of the circle, by 1/window each
	swapped [window / 2]uint16     // each index with its bits reversed
}

// waves are the sines every analysis needs, worked out once: they took most of
// its time.
var waves = sync.OnceValue(func() *waveTable {
	w := new(waveTable)
	for i := range w.hann {
		w.hann[i] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/window)
	}
	for i := range w.turns {
		sin, cos := math.Sincos(-2 * math.Pi * float64(i) / window)
		w.turns[i] = complex(cos, sin)
		w.swapped[i] = bits.Reverse16(uint16(i)) >> 6 // of 10 bits
	}
	return w
})

// magnitudes puts the spectrum of the samples under a Hann window in out, scaled
// as Apple's vDSP does.
func magnitudes(pcm *[window]float32, out *[window / 2]float64) {
	// The samples are real, so half as many complex numbers hold them: the
	// even ones and, as the imaginary parts, the odd ones. Their spectra come
	// apart again by the symmetry each has.
	const n = window / 2
	x, known := new([n]complex128), waves()
	for i, j := range &known.swapped {
		x[j%n] = complex(float64(pcm[2*i])*known.hann[2*i], float64(pcm[2*i+1])*known.hann[2*i+1])
	}
	for i := 0; i < n; i += 2 {
		x[i], x[i+1] = x[i]+x[i+1], x[i]-x[i+1]
	}
	for size := 4; size <= n; size *= 2 {
		half := size / 2
		for from := 0; from < n; from += size {
			low, high := x[from:from+half], x[from+half:from+size]
			high = high[:len(low)]
			for j := range low {
				t := known.turns[j*(window/size)%n] * high[j]
				low[j], high[j] = low[j]+t, low[j]-t
			}
		}
	}
	const scale = 2.0 / n
	length := func(re, im float64) float64 { return scale * math.Sqrt(re*re+im*im) }
	out[0] = length(real(x[0])+imag(x[0]), real(x[0])-imag(x[0]))
	for k := 1; k < n; k++ {
		a, b := x[k], x[n-k]
		even := complex(real(a)+real(b), imag(a)-imag(b))
		odd := complex(imag(a)+imag(b), real(b)-real(a)) * known.turns[k]
		out[k] = length((real(even)+real(odd))/2, (imag(even)+imag(odd))/2)
	}
}

func clamp01(v float64) float64 { return min(max(v, 0), 1) }
