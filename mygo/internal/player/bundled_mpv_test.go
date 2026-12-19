package player

import (
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The packaging job runs this test next to the app's actual Frameworks.
// Unlike normal developer tests, a missing or unloadable library is a failure.
func TestBundledMPVStereo(t *testing.T) {
	if os.Getenv("YPM_TEST_BUNDLED_MPV") != "1" {
		t.Skip("run by the macOS package jobs")
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "darwin" {
		if _, err := os.Stat(filepath.Join(filepath.Dir(exe), "..", "Frameworks", "libmpv.2.dylib")); err != nil {
			t.Fatal(err)
		}
	}
	m, err := openMPV([][2]string{{"config", "no"}, {"ao", "null"}, {"vid", "no"}})
	if err != nil {
		t.Fatal(err)
	}
	version := strings.Fields(property(m, "mpv-version"))
	m.terminate(m.handle)
	if len(version) != 2 || version[0] != "mpv" || strings.TrimPrefix(version[1], "v") != "0.42.0" {
		t.Fatalf("expected mpv 0.42.0, got %q", version)
	}
	// Alternating left-only/right-only segments. A collapsed or swapped pair
	// fails this even if the decoder reports a nominal stereo channel layout.
	const rate = 44100
	// Give the PCM sink time to drain on a fast, headless runner. With a
	// one-second clip its 65536-frame buffer can cover the entire clip.
	const frames = 5 * rate
	input := make([]int16, 2*frames)
	for i := 0; i < frames; i++ {
		channel := 0
		if i >= frames/2 {
			channel = 1
		}
		input[2*i+channel] = int16(12000 * math.Sin(2*math.Pi*440*float64(i)/rate))
	}
	got := record(t, writeWAV(t, 2, rate, input), "", nil)
	if len(got) < 2*(frames/2+rate) {
		t.Fatalf("short stereo recording: %d samples", len(got))
	}
	for half := 0; half < 2; half++ {
		var energy [2]float64
		for i := rate/4 + half*frames/2; i < rate*3/4+half*frames/2; i++ {
			for ch := range energy {
				v := float64(got[2*i+ch])
				energy[ch] += v * v
			}
		}
		if energy[half] == 0 || energy[half] < 100*energy[1-half] {
			t.Fatalf("half %d: channels not isolated, energies %v", half, energy)
		}
	}
}
