package pages

import (
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	// axisAfter is how far, in DIPs, a touchpad's gesture goes before it keeps
	// to an axis: its first move is often a pixel to the side.
	axisAfter = 3
	// axisSideways is how many times farther sideways than up or down a
	// gesture goes to count as sideways.
	axisSideways = 1.5
	// axisGap is how long without scrolls ends a gesture where the platform
	// does not tell its phases.
	axisGap = 150 * time.Millisecond
)

type axis uint8

const (
	axisUnknown axis = iota
	axisVertical
	axisHorizontal
)

// gesture keeps a touchpad's gesture to the axis it began along, through the
// momentum after the fingers lift, wherever the pointer goes meanwhile.
type gesture struct {
	axis  axis
	x, y  float32 // how far it went before it kept to an axis
	ended bool    // the fingers lifted: only momentum may follow
	last  time.Time
}

// feed takes the next scroll of a touchpad. It returns the axis the gesture
// keeps to and how far to scroll along it, which holds what came before the
// axis was known. began tells the first scroll of a gesture.
func (g *gesture) feed(e ui.ScrollEvent, now time.Time) (to axis, by float32, began bool) {
	switch e.Phase {
	case ui.ScrollBegan:
		began = true
	case ui.ScrollMoved:
		began = g.ended
	case ui.ScrollNoPhase:
		began = now.Sub(g.last) > axisGap
	}
	if began {
		*g = gesture{}
	}
	g.last = now
	g.ended = g.ended || e.Phase == ui.ScrollEnded || e.Phase == ui.ScrollCanceled
	if g.axis == axisUnknown {
		g.x, g.y = g.x+e.DX, g.y+e.DY
		if max(abs32(g.x), abs32(g.y)) < axisAfter && !g.ended {
			return axisUnknown, 0, began
		}
		if g.x == 0 && g.y == 0 {
			return axisUnknown, 0, began
		}
		if abs32(g.x) >= axisSideways*abs32(g.y) {
			g.axis = axisHorizontal
			return g.axis, g.x, began
		}
		g.axis = axisVertical
		return g.axis, g.y, began
	}
	if g.axis == axisHorizontal {
		return g.axis, e.DX, began
	}
	return g.axis, e.DY, began
}

// touchpad scrolls a page and the rows in it that scroll sideways: a gesture
// scrolls only the page or only the row it began over. The scroll containers
// do not keep them apart by themselves: a row takes any scroll that goes a
// little sideways, and the page gets none of it.
type touchpad struct {
	gesture
	over *ui.ScrollState // the row under the scroll being handled
	row  *ui.ScrollState // the row the gesture scrolls
	page scrolled
	side scrolled
}

// scrolled is where a container has been scrolled to, as its ScrollState tells
// only with the next frame, which several scrolls may come before.
type scrolled struct {
	state    *ui.ScrollState
	seen, at float32
}

func (c *scrolled) from(state *ui.ScrollState, shown float32) float32 {
	if c.state != state || c.seen != shown {
		c.state, c.seen, c.at = state, shown, shown
	}
	return c.at
}

// overRow has el, a row that scrolls sideways, scroll by the gestures of the
// page it is on.
func (t *touchpad) overRow(el ui.Element, row *ui.ScrollState) {
	el.OnScroll(func(ui.ScrollEvent) bool {
		t.over = row
		return false // the page's to handle
	})
}

// overPage handles a touchpad over el, a page that scrolls up and down. A
// wheel, and Shift, are left to the scroll containers.
func (t *touchpad) overPage(el ui.Element, page *ui.ScrollState) {
	ctx := ui.Current()
	el.OnScroll(func(e ui.ScrollEvent) bool {
		over := t.over
		t.over = nil
		if !e.Precise || e.Mods&ui.Shift != 0 {
			return false
		}
		before := t.axis
		to, by, began := t.feed(e, ctx.Now())
		if began || before == axisUnknown {
			t.row = over
		}
		switch to {
		case axisVertical:
			at := min(max(t.page.from(page, page.Y())+by, 0), page.MaxY())
			if at != t.page.at {
				t.page.at = at
				page.ScrollTo(page.X(), at)
			}
		case axisHorizontal:
			if t.row == nil {
				return true
			}
			at := min(max(t.side.from(t.row, t.row.X())+by, 0), t.row.MaxX())
			if at != t.side.at {
				t.side.at = at
				t.row.ScrollTo(at, t.row.Y())
			}
		}
		return true
	})
}
