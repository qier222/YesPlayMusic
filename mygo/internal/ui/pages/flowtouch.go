package pages

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// How a touchpad, a drag and a wheel move Coverflow: what to change for
// another feel.
const (
	// flowTouchpadSpeed is how far the covers go for what the fingers do: at 1
	// they go as far as a drag of as many DIPs, one cover every flowPace, as
	// in the Flutter version.
	flowTouchpadSpeed = 1.0
	// flowFling is for how long, in seconds, the covers go on at the speed the
	// fingers or the pointer had as they lifted.
	flowFling = 0.15
	// flowOver is how far past the first and the last cover they go, in covers.
	flowOver = 0.4
	// flowWheelLeast is the least of a wheel's step that moves a cover.
	flowWheelLeast = 4
)

// flowTouch is the touchpad's gesture on Coverflow.
type flowTouch struct {
	gesture
	on      bool // the fingers hold the covers
	gone    float32
	samples []dragSample
	turn    int // counts the scrolls, to tell when they stop
}

// scroll moves by a cover with each step of a wheel, and follows a touchpad.
func (cf *coverflow) scroll(e ui.ScrollEvent) bool {
	if e.Precise {
		cf.touch(e)
		return true
	}
	d := e.DY
	if abs32(e.DX) > abs32(e.DY) {
		d = e.DX
	}
	if abs32(d) > flowWheelLeast {
		step := 1
		if d < 0 {
			step = -1
		}
		cf.goTo(cf.target + step)
	}
	return true
}

// touch has the covers follow the fingers, and stop at one as they lift, as a
// drag does. The momentum the system goes on with is not followed: it would
// add to the fling. Up and down works as sideways does, as with a wheel.
func (cf *coverflow) touch(e ui.ScrollEvent) {
	t := &cf.touched
	n, m := len(cf.items.Peek()), cf.metrics.Peek()
	if e.Momentum || n == 0 || m.pace <= 0 || cf.samples != nil {
		return
	}
	now := cf.ctx.Now()
	_, by, began := t.feed(e, now)
	if began {
		t.on, t.gone, t.samples = false, 0, []dragSample{{now, 0}}
	}
	if by != 0 {
		t.on = true
		t.gone += by * flowTouchpadSpeed
		cf.pos.Jump(min(max(cf.pos.Peek()+by*flowTouchpadSpeed/m.pace, -flowOver), float32(n-1)+flowOver))
	}
	t.samples = append(t.samples, dragSample{now, t.gone})
	t.turn++
	switch e.Phase {
	case ui.ScrollEnded, ui.ScrollCanceled:
		cf.lift(now)
	case ui.ScrollNoPhase: // it ends as no more come
		turn := t.turn
		cf.ctx.After(axisGap, func() {
			if turn == t.turn {
				cf.lift(now)
			}
		})
	}
}

// lift ends the touchpad's gesture.
func (cf *coverflow) lift(now time.Time) {
	t := &cf.touched
	if !t.on || cf.samples != nil {
		return
	}
	t.on = false
	v := velocityOf(t.samples, now)
	cf.goTo(int(math.Round(float64(cf.pos.Peek() + v/cf.metrics.Peek().pace*flowFling))))
}
