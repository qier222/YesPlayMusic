package nowplaying

import (
	"math"
	"testing"
)

func TestCoverKeepsOffTheLyrics(t *testing.T) {
	var last float32
	for _, size := range [][2]float32{{1280, 720}, {1440, 900}, {1728, 1117}, {2560, 1440}} {
		p := coverPlace(size[0], size[1])
		// The corners of the turned cover.
		sin, cos := math.Sincos(tilt * math.Pi / 180)
		reach := p.side / 2 * float32(cos+sin)
		if left := p.left + p.side/2 - reach; left < coverLeft-0.5 && p.side > 200 {
			t.Errorf("at %v the cover begins at %v, over the lyrics that end at %v", size, left, coverLeft)
		}
		if middle, want := p.top+p.side/2, (titleRoom+size[1]-barRoom)/2; math.Abs(float64(middle-want)) > 0.5 {
			t.Errorf("at %v its middle is at %v, want %v", size, middle, want)
		}
		if p.side <= last {
			t.Errorf("at %v it is %v large, no more than %v in a smaller window", size, p.side, last)
		}
		last = p.side
	}
}

// A card that is sent away before it has come goes from where it is.
func TestCardsMoveWithoutJumps(t *testing.T) {
	near := func(a, b look) bool {
		for _, d := range []float32{a.x - b.x, a.y - b.y, (a.turn - b.turn) / 90, a.scale - b.scale, a.opacity - b.opacity} {
			if math.Abs(float64(d)) > 0.06 {
				return false
			}
		}
		return true
	}
	const steps = 200
	for _, back := range []bool{false, true} {
		for _, how := range []leaving{pulled, sinks} {
			if g := going(0, how); !near(g, look{scale: 1, opacity: 1}) {
				t.Errorf("leaving %v begins with a jump to %+v", how, g)
			}
			for i := range steps {
				a, b := float32(i)/steps, float32(i+1)/steps
				if x, y := coming(a, back), coming(b, back); !near(x, y) {
					t.Errorf("coming (back %v) jumps from %+v to %+v", back, x, y)
				}
				if x, y := going(a, how), going(b, how); !near(x, y) {
					t.Errorf("leaving %v jumps from %+v to %+v", how, x, y)
				}
			}
			if g := going(1, how); g.opacity > 0.01 {
				t.Errorf("leaving %v ends with opacity %v", how, g.opacity)
			}
		}
		if c := coming(1, back); !near(c, look{scale: 1, opacity: 1}) {
			t.Errorf("coming (back %v) ends at %+v", back, c)
		}
	}
}
