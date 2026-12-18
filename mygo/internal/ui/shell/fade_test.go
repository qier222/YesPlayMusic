package shell

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestFadeIsFlutters checks the fade under the bar against Flutter's
// MiniPlayer: 110 high, from clear to 90% at 45% of the way and to whole at
// the bottom, mixed at an even pace between them.
func TestFadeIsFlutters(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Size(s.Fill), s.Background(s.RGB(255, 255, 255))).Children(func() {
			ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0), s.Height(fadeHeight), blackFade)
		})
	}, 20, 200)
	defer tt.Close()
	img := tt.Image()
	top := 200 - fadeHeight
	for y := 0; y < 200; y++ {
		a := 0.0 // Flutter's alpha at the pixel's center
		if y >= top {
			p := (float64(y-top) + 0.5) / fadeHeight
			if p < 0.45 {
				a = 0.9 * p / 0.45
			} else {
				a = 0.9 + 0.1*(p-0.45)/0.55
			}
		}
		want := 255 * (1 - a)
		got := float64(img.RGBAAt(10, y).G)
		if math.Abs(got-want) > 1 {
			t.Fatalf("at %d: %v, Flutter's is %.1f", y, got, want)
		}
	}
}
