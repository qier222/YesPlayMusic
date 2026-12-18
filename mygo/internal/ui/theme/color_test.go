package theme

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A window that loses the focus draws its accent in see-through white, so
// a cover's tint shows through it: on the ground it is as bright as mygo's
// gray #71717A, on a red it is reddish, and it is the accent again as the
// window comes back.
func TestTheAccentTurnsSeeThroughWhiteWhenTheWindowIsNotActive(t *testing.T) {
	accent := s.Hex("#D6B0FA")
	red := s.Hex("#7A2A1A")
	tr := ui.NewTester(func() {
		ui.Current().SetTheme(Window(accent))
		ui.Row().Children(func() {
			for _, under := range []s.Color{Ground, red} {
				ui.Column().Style(s.Width(40), s.Height(40), s.Background(under)).Children(func() {
					ui.Column().Style(s.Width(40), s.Height(40), s.Background(Accent))
				})
			}
		})
	}, 80, 40)
	over := func(under s.Color) [3]uint8 {
		a := float32(108) / 255
		mix := func(c uint8) uint8 { return uint8(float32(c) + (255-float32(c))*a + 0.5) }
		return [3]uint8{mix(under.R), mix(under.G), mix(under.B)}
	}
	near := func(c [3]uint8, r, g, b uint8) bool {
		d := func(x, y uint8) int { return max(int(x)-int(y), int(y)-int(x)) }
		return d(c[0], r) <= 1 && d(c[1], g) <= 1 && d(c[2], b) <= 1
	}
	for _, active := range []bool{true, false, true} {
		tr.SetWindowActive(active)
		tr.Frame()
		img := tr.Image()
		for i, under := range []s.Color{Ground, red} {
			c := img.RGBAAt(20+40*i, 20)
			want := [3]uint8{accent.R, accent.G, accent.B}
			if !active {
				want = over(under)
			}
			if !near(want, c.R, c.G, c.B) {
				t.Errorf("active=%v over %v: %v, want %v", active, under, c, want)
			}
		}
	}
	if InactiveAccent.R != 255 || InactiveAccent.G != 255 || InactiveAccent.B != 255 || InactiveAccent.A != 108 {
		t.Errorf("InactiveAccent = %+v, want white at 108/255", InactiveAccent)
	}
}
