package main

import (
	"os"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
)

// The main window's size, as the Flutter app's (native/window_placement.h
// before 3.2), in DIPs.
const (
	windowWidth     = 1440
	windowHeight    = 900
	windowMinWidth  = 1280
	windowMinHeight = 800
)

// How much of a restored window must show to count as within reach: its
// title bar's strip on a work area with at least titleGrab of it there, and
// visibleShare of its area on the work areas.
const (
	titleHeight  = 32
	titleGrab    = 120
	visibleShare = 0.9
)

// placement tells what placeWindow did, as YPM_PLACE_* did.
type placement int

const (
	placeNone     placement = iota - 1 // no display: left to the system
	placeDefault                       // nothing saved: the default size, centered
	placeRestored                      // kept as it was
	placeAdjusted                      // sized to its display, or moved inside it
	placeMoved                         // off every display: centered on the primary
)

// placeWindow is where the main window goes, by the rule of the Flutter app
// (ypm_window_place). saved is the window's frame, or nil without one;
// withPosition tells that its position counts, which it does not on Wayland,
// where the compositor places windows. A size beyond the work area of the
// display it goes on takes the work area, even below the minimum size: the
// whole window shows on a 1366 × 768 screen.
func placeWindow(saved *mygo.Rectangle, withPosition bool, displays []mygo.Display) (mygo.Rectangle, placement) {
	home := -1
	for i, d := range displays {
		if usable(d) && (home < 0 || d.Primary && !displays[home].Primary) {
			home = i
		}
	}
	if home < 0 {
		return mygo.Rectangle{}, placeNone
	}
	primary := displays[home].WorkArea
	if saved == nil || saved.Width <= 0 || saved.Height <= 0 {
		return centered(windowWidth, windowHeight, primary), placeDefault
	}
	if !withPosition {
		r := centered(saved.Width, saved.Height, primary)
		if r.Width == saved.Width && r.Height == saved.Height {
			return r, placeRestored
		}
		return r, placeAdjusted
	}
	// The display it was on: the one it overlaps most, the primary on a tie.
	target, most := -1, 0
	for n := range displays {
		i := n
		switch {
		case n == 0:
			i = home
		case n <= home:
			i = n - 1
		}
		if !usable(displays[i]) {
			continue
		}
		if a := overlap(*saved, displays[i].WorkArea); a > most {
			target, most = i, a
		}
	}
	if target < 0 {
		return centered(saved.Width, saved.Height, primary), placeMoved
	}
	work := displays[target].WorkArea
	r := *saved
	r.Width = fitSize(r.Width, windowMinWidth, work.Width)
	r.Height = fitSize(r.Height, windowMinHeight, work.Height)
	if r == *saved && reachable(r, displays) {
		return r, placeRestored
	}
	return inside(r, work), placeAdjusted
}

// minimumSize is the main window's minimum size on a display with the work
// area work: no more than the work area, as the Flutter app's on Linux, so
// that the window can fit it.
func minimumSize(work mygo.Rectangle) (width, height int) {
	if work.Width <= 0 || work.Height <= 0 {
		return windowMinWidth, windowMinHeight
	}
	return min(windowMinWidth, work.Width), min(windowMinHeight, work.Height)
}

// displayOf is the display of displays that r overlaps most, the primary
// without one.
func displayOf(r mygo.Rectangle, displays []mygo.Display) (mygo.Display, bool) {
	best, most := -1, 0
	for i, d := range displays {
		if !usable(d) {
			continue
		}
		if a := overlap(r, d.WorkArea); a > most || best < 0 || a == most && d.Primary {
			best, most = i, a
		}
	}
	if best < 0 {
		return mygo.Display{}, false
	}
	return displays[best], true
}

// positionsWindows tells that the system gives windows the positions asked
// for, which Wayland compositors do not.
func positionsWindows() bool {
	if runtime.GOOS != "linux" || os.Getenv("WAYLAND_DISPLAY") == "" {
		return true
	}
	return strings.HasPrefix(os.Getenv("GDK_BACKEND"), "x11")
}

// firstWindowOptions sizes the main window for its first launch: the
// default size, no larger than the primary display's work area, centered
// on it. A saved frame takes the place of the size and position.
func firstWindowOptions(o mygo.WindowOptions, displays []mygo.Display) mygo.WindowOptions {
	r, how := placeWindow(nil, true, displays)
	if how == placeNone {
		o.Width, o.Height = windowWidth, windowHeight
		o.MinWidth, o.MinHeight = windowMinWidth, windowMinHeight
		return o
	}
	o.Width, o.Height = r.Width, r.Height
	if positionsWindows() {
		o.Position = &mygo.Point{X: r.X, Y: r.Y}
	}
	d, _ := displayOf(r, displays)
	o.MinWidth, o.MinHeight = minimumSize(d.WorkArea)
	return o
}

// fitWindow keeps w's frame on the displays as the Flutter app did: a
// frame saved on a display that is gone or smaller now, or partly out of
// reach, comes back inside a work area. A maximized or full-screen window
// fills its display already.
func fitWindow(w *mygo.Window) {
	displays := mygo.Screen.Displays()
	if w.IsMaximized() || w.IsFullScreen() {
		keepMinimumSize(w, displays)
		return
	}
	b := w.Bounds()
	r, how := placeWindow(&b, positionsWindows(), displays)
	if how == placeNone {
		return
	}
	d, _ := displayOf(r, displays)
	// Before the frame: a minimum size beyond the work area would make the
	// window taller than it again.
	w.SetMinimumSize(minimumSize(d.WorkArea))
	switch {
	case r == b:
	case positionsWindows():
		w.SetBounds(r)
	case r.Width != b.Width || r.Height != b.Height:
		w.SetSize(r.Width, r.Height)
	}
}

// A move between connected displays doesn't change their configuration.
// On macOS, follow the window too, using the last reported work areas.
func watchWindowDisplays(w *mygo.Window) {
	if runtime.GOOS != "darwin" {
		mygo.Screen.OnDisplaysChanged(func() { keepMinimumSize(w, mygo.Screen.Displays()) })
		return
	}
	displays := mygo.Screen.Displays()
	var last windowFit
	update := func() { last.fit(w, displays) }
	update()
	mygo.Screen.OnDisplaysChanged(func() { displays = mygo.Screen.Displays(); update() })
	w.OnMove(update)
	w.OnResize(update)
	w.OnLeaveFullScreen(update)
	w.OnUnmaximize(update)
}

type windowFit struct {
	work                mygo.Rectangle
	minWidth, minHeight int
}

// Do not grow a window carried back from a smaller display. Its usual
// minimum applies again once the user has grown it to that size.
func (last *windowFit) fit(w interface {
	Bounds() mygo.Rectangle
	IsFullScreen() bool
	IsMaximized() bool
	SetMinimumSize(int, int)
	SetBounds(mygo.Rectangle)
}, displays []mygo.Display) {
	b := w.Bounds()
	d, ok := displayOf(b, displays)
	if !ok || overlap(b, d.WorkArea) == 0 {
		return
	}
	work := d.WorkArea
	mw, mh := minimumSize(work)
	mw, mh = min(mw, b.Width), min(mh, b.Height)
	changed := work != last.work
	resizeLimit := mw != last.minWidth || mh != last.minHeight
	if !changed && !resizeLimit {
		return
	}
	if w.IsFullScreen() || w.IsMaximized() {
		return
	}
	// Record the change before SetBounds can fire another move or resize.
	*last = windowFit{work, mw, mh}
	if resizeLimit {
		w.SetMinimumSize(mw, mh)
	}
	if changed && (b.Width > work.Width || b.Height > work.Height) {
		b.Width = min(b.Width, work.Width)
		b.Height = min(b.Height, work.Height)
		w.SetBounds(inside(b, work))
	}
}

// keepMinimumSize sets w's minimum size for the display it is on.
func keepMinimumSize(w *mygo.Window, displays []mygo.Display) {
	if d, ok := displayOf(w.Bounds(), displays); ok {
		w.SetMinimumSize(minimumSize(d.WorkArea))
	}
}

func usable(d mygo.Display) bool { return d.WorkArea.Width > 0 && d.WorkArea.Height > 0 }

// centered is a window of width × height, no larger than work, centered
// on it (ypm_wp_center).
func centered(width, height int, work mygo.Rectangle) mygo.Rectangle {
	w := fitSize(width, windowMinWidth, work.Width)
	h := fitSize(height, windowMinHeight, work.Height)
	return mygo.Rectangle{X: work.X + (work.Width-w)/2, Y: work.Y + (work.Height-h)/2, Width: w, Height: h}
}

// fitSize grows size to least, then shrinks it to most: the work area wins
// over the minimum size.
func fitSize(size, least, most int) int { return min(max(size, least), most) }

// inside moves r, no larger than work, fully inside it.
func inside(r, work mygo.Rectangle) mygo.Rectangle {
	r.X = max(work.X, min(r.X, work.X+work.Width-r.Width))
	r.Y = max(work.Y, min(r.Y, work.Y+work.Height-r.Height))
	return r
}

// reachable tells that enough of r shows on the displays' work areas to
// reach it (ypm_wp_reachable): most of it, and its title bar's strip with
// enough of it to grab.
func reachable(r mygo.Rectangle, displays []mygo.Display) bool {
	visible, grab := 0, 0
	for _, d := range displays {
		if !usable(d) {
			continue
		}
		w := d.WorkArea
		visible += overlap(r, w)
		if r.Y >= w.Y && r.Y+titleHeight <= w.Y+w.Height {
			grab += span(r.X, r.X+r.Width, w.X, w.X+w.Width)
		}
	}
	return float64(visible) >= float64(r.Width)*float64(r.Height)*visibleShare &&
		grab >= min(titleGrab, r.Width)
}

func span(a0, a1, b0, b1 int) int { return max(0, min(a1, b1)-max(a0, b0)) }

func overlap(a, b mygo.Rectangle) int {
	return span(a.X, a.X+a.Width, b.X, b.X+b.Width) * span(a.Y, a.Y+a.Height, b.Y, b.Y+b.Height)
}
