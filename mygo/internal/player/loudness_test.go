package player

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// record plays a file into another one rather than to a device, and returns
// the samples. at, unless nil, is called once the first of it is filtered.
func record(t *testing.T, path, filters string, at func(*mpv)) []int16 {
	t.Helper()
	out := filepath.Join(t.TempDir(), "out.raw")
	m, err := openMPV([][2]string{
		{"config", "no"}, {"terminal", "no"}, {"vid", "no"}, {"idle", "once"}, {"load-scripts", "no"},
		{"ao", "pcm"}, {"ao-pcm-file", out}, {"ao-pcm-waveheader", "no"}, {"audio-format", "s16"},
		{"pause", "yes"}, {"af", filters},
	})
	if err != nil {
		if os.Getenv("YPM_TEST_BUNDLED_MPV") == "1" {
			t.Fatal(err)
		}
		t.Skip("no libmpv here")
	}
	defer m.terminate(m.handle)
	if ao := property(m, "options/ao"); ao != "pcm" {
		t.Fatalf("would play to %q", ao)
	}
	if err := m.check(m.observe(m.handle, 0, "time-pos", formatDouble)); err != nil {
		t.Fatal(err)
	}
	if _, err := m.load(path, "replace"); err != nil {
		t.Fatal(err)
	}
	for {
		ev := m.waitEvent(m.handle, 5)
		switch ev.ID {
		case 0:
			t.Fatal("the recording stalled")
		case eventPlaybackRestart:
			if at != nil {
				at(m)
			}
			if err := m.set("pause", "no"); err != nil {
				t.Fatal(err)
			}
		case eventEndFile:
			if _, err := m.command("", "stop"); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(out)
			if err != nil {
				t.Fatal(err)
			}
			samples := make([]int16, len(data)/2)
			if _, err := binary.Decode(data, binary.LittleEndian, samples); err != nil {
				t.Fatal(err)
			}
			return samples
		}
	}
}

// level is how loud the samples are, in decibels.
func level(samples []int16) float64 {
	sum := 0.0
	for _, s := range samples {
		sum += float64(s) * float64(s)
	}
	return 10 * math.Log10(sum/float64(len(samples)))
}

func tone(hertz int) func(float64) float64 {
	return func(s float64) float64 { return 0.05 * math.Sin(2*math.Pi*float64(hertz)*s) }
}

// The equalizer must do what it says with the libmpv at hand: how filters are
// named and commanded has changed between versions of FFmpeg.
func TestEqualizerIsHeard(t *testing.T) {
	const band = 5 // 1000 Hz
	file := wave(t, 10*time.Second, tone(model.EqualizerBands[band]))
	plain := level(record(t, file, "", nil))
	var up, down model.Gains
	up[band], down[band] = 9, -6
	if got := level(record(t, file, equalizerFilters(up), nil)) - plain; math.Abs(got-9) > 0.5 {
		t.Errorf("+9 dB makes it %.1f dB louder", got)
	}
	tuned := record(t, file, equalizerFilters(up), func(m *mpv) {
		if !tune(m, up, down) {
			t.Error("libmpv takes no gain while it plays")
		}
	})
	if got := level(tuned[len(tuned)*9/10:]) - plain; math.Abs(got+6) > 0.5 {
		t.Errorf("-6 dB while it plays makes it %.1f dB louder", got)
	}
}
