package main

import (
	"runtime"
	"testing"

	"github.com/egoist/mygo"
)

// The cases of the Flutter app's test/app/window_placement_test.dart, whose
// rule placeWindow keeps, in DIPs: a 1920 × 1080 primary display with a
// 40 px taskbar, and displays to its left, above it and to its right.
var (
	primaryDisplay = display(0, 0, 1920, 1040, true)
	leftDisplay    = display(-1600, 0, 1600, 860, false)
	aboveDisplay   = display(160, -900, 1600, 860, false)
	rightDisplay   = display(1920, 0, 2560, 1400, false)
)

func display(x, y, w, h int, primary bool) mygo.Display {
	return mygo.Display{WorkArea: mygo.Rectangle{X: x, Y: y, Width: w, Height: h}, ScaleFactor: 1, Primary: primary}
}

func rect(x, y, w, h int) *mygo.Rectangle { return &mygo.Rectangle{X: x, Y: y, Width: w, Height: h} }

func TestPlaceWindow(t *testing.T) {
	small := display(0, 0, 1366, 728, true)
	mid := display(0, 25, 1680, 1025, true)
	mac := display(0, 25, 1920, 1055, true)
	for _, c := range []struct {
		name     string
		saved    *mygo.Rectangle
		position bool
		displays []mygo.Display
		want     mygo.Rectangle
		how      placement
	}{
		{"nothing saved: the default size, centered on the primary", nil, true, []mygo.Display{primaryDisplay}, *rect(240, 70, 1440, 900), placeDefault},
		{"nothing saved: on the primary, listed second", nil, true, []mygo.Display{leftDisplay, primaryDisplay}, *rect(240, 70, 1440, 900), placeDefault},
		{"single display: restored exactly", rect(100, 50, 1500, 950), true, []mygo.Display{primaryDisplay}, *rect(100, 50, 1500, 950), placeRestored},
		{"display left of the primary", rect(-1500, 20, 1300, 820), true, []mygo.Display{primaryDisplay, leftDisplay}, *rect(-1500, 20, 1300, 820), placeRestored},
		{"display above the primary", rect(200, -880, 1400, 840), true, []mygo.Display{primaryDisplay, aboveDisplay}, *rect(200, -880, 1400, 840), placeRestored},
		{"across two displays still there", rect(1500, 100, 1400, 900), true, []mygo.Display{primaryDisplay, rightDisplay}, *rect(1500, 100, 1400, 900), placeRestored},
		{"display unplugged: centered on the primary", rect(-1500, 20, 1300, 820), true, []mygo.Display{primaryDisplay}, *rect(310, 110, 1300, 820), placeMoved},
		{"display unplugged: a larger window too", rect(2200, 300, 1600, 1000), true, []mygo.Display{primaryDisplay}, *rect(160, 20, 1600, 1000), placeMoved},
		{"display unplugged: the primary, not the first listed", rect(5000, 5000, 1440, 900), true, []mygo.Display{leftDisplay, primaryDisplay}, *rect(240, 70, 1440, 900), placeMoved},
		{"across onto a display that is gone", rect(1500, 100, 1400, 900), true, []mygo.Display{primaryDisplay}, *rect(520, 100, 1400, 900), placeAdjusted},
		{"lower resolution: the work area", rect(50, 40, 1440, 900), true, []mygo.Display{small}, *rect(0, 0, 1366, 728), placeAdjusted},
		{"smaller display that fits it: moved inside", rect(300, 200, 1600, 1000), true, []mygo.Display{mid}, *rect(80, 50, 1600, 1000), placeAdjusted},
		{"below the minimum size: the minimum", rect(100, 100, 800, 600), true, []mygo.Display{primaryDisplay}, *rect(100, 100, 1280, 800), placeAdjusted},
		{"title bar under the menu bar: moved down", rect(100, 0, 1440, 900), true, []mygo.Display{mac}, *rect(100, 25, 1440, 900), placeAdjusted},
		{"mostly off the right edge", rect(1700, 100, 1440, 900), true, []mygo.Display{primaryDisplay}, *rect(480, 100, 1440, 900), placeAdjusted},
		{"below the taskbar", rect(100, 400, 1440, 900), true, []mygo.Display{primaryDisplay}, *rect(100, 140, 1440, 900), placeAdjusted},
		{"a few pixels off an edge", rect(-7, 0, 1454, 907), true, []mygo.Display{primaryDisplay}, *rect(-7, 0, 1454, 907), placeRestored},
		{"title bar between displays of different heights", rect(-1500, 600, 1300, 820), true, []mygo.Display{primaryDisplay, leftDisplay}, *rect(-1500, 40, 1300, 820), placeAdjusted},
		{"no displays", rect(0, 0, 1440, 900), true, nil, mygo.Rectangle{}, placeNone},
		{"an empty display is skipped", nil, true, []mygo.Display{display(0, 0, 0, 0, true), display(0, 0, 1920, 1040, false)}, *rect(240, 70, 1440, 900), placeDefault},
		{"size only (Wayland): centered on the primary", rect(0, 0, 1500, 950), false, []mygo.Display{primaryDisplay}, *rect(210, 45, 1500, 950), placeRestored},
		{"size only (Wayland): the work area", rect(0, 0, 3000, 2000), false, []mygo.Display{primaryDisplay}, *rect(0, 0, 1920, 1040), placeAdjusted},
		{"no size: as nothing saved", rect(0, 0, 0, 900), true, []mygo.Display{primaryDisplay}, *rect(240, 70, 1440, 900), placeDefault},
		{"negative size: as nothing saved", rect(0, 0, -5, 900), true, []mygo.Display{primaryDisplay}, *rect(240, 70, 1440, 900), placeDefault},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, how := placeWindow(c.saved, c.position, c.displays)
			if got != c.want || how != c.how {
				t.Errorf("placeWindow = %+v, %d; want %+v, %d", got, how, c.want, c.how)
			}
		})
	}
}

// The first window fits the work area of the display it opens on: the
// taskbar of a 1440 × 900 or 1366 × 768 one leaves less than 1440 × 900,
// and the minimum size gives way to the work area, as the Flutter app's did.
func TestFirstWindowFitsTheWorkArea(t *testing.T) {
	for _, c := range []struct {
		name               string
		work               mygo.Display
		want               mygo.Rectangle
		minWidth, minHeigh int
	}{
		{"1920 × 1080, Windows", display(0, 0, 1920, 1032, true), *rect(240, 66, 1440, 900), 1280, 800},
		{"1440 × 900, Windows", display(0, 0, 1440, 852, true), *rect(0, 0, 1440, 852), 1280, 800},
		{"1366 × 768, Windows", display(0, 0, 1366, 720, true), *rect(0, 0, 1366, 720), 1280, 720},
		{"1440 × 900, macOS with the Dock", display(0, 25, 1440, 800, true), *rect(0, 25, 1440, 800), 1280, 800},
		{"1280 × 800, macOS", display(0, 25, 1280, 775, true), *rect(0, 25, 1280, 775), 1280, 775},
		{"1366 × 768, GNOME", display(0, 32, 1366, 736, true), *rect(0, 32, 1366, 736), 1280, 736},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("WAYLAND_DISPLAY", "")
			o := firstWindowOptions(mygo.WindowOptions{StateKey: "main"}, []mygo.Display{c.work})
			got := mygo.Rectangle{Width: o.Width, Height: o.Height}
			if o.Position != nil {
				got.X, got.Y = o.Position.X, o.Position.Y
			}
			if got != c.want || o.MinWidth != c.minWidth || o.MinHeight != c.minHeigh {
				t.Errorf("frame %+v, minimum %d × %d; want %+v, %d × %d", got, o.MinWidth, o.MinHeight, c.want, c.minWidth, c.minHeigh)
			}
		})
	}
}

func TestFirstWindowWithoutDisplays(t *testing.T) {
	o := firstWindowOptions(mygo.WindowOptions{}, nil)
	if o.Width != 1440 || o.Height != 900 || o.MinWidth != 1280 || o.MinHeight != 800 || o.Position != nil {
		t.Errorf("options %+v; want the default size, left to the system", o)
	}
}

func TestWaylandPlacesTheWindow(t *testing.T) {
	t.Setenv("WAYLAND_DISPLAY", "")
	if !positionsWindows() {
		t.Fatal("positionsWindows without Wayland = false")
	}
	if runtime.GOOS != "linux" {
		t.Skip("Wayland is Linux's")
	}
	t.Setenv("WAYLAND_DISPLAY", "wayland-0")
	t.Setenv("GDK_BACKEND", "")
	o := firstWindowOptions(mygo.WindowOptions{}, []mygo.Display{display(0, 32, 1366, 736, true)})
	if positionsWindows() || o.Position != nil || o.Width != 1366 || o.Height != 736 {
		t.Errorf("on Wayland: options %+v, positions %v; want the size alone", o, positionsWindows())
	}
	t.Setenv("GDK_BACKEND", "x11")
	if !positionsWindows() {
		t.Error("with GDK_BACKEND=x11: positionsWindows = false")
	}
}
