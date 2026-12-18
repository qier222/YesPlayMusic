package widget

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FadeEdges fades a scroll container out over size at its top and bottom, as
// far as more of it lies beyond them.
func FadeEdges(el ui.Element, place *ui.ScrollState, size float32) { fadeEnds(el, place, size, true) }

// FadeTop is FadeEdges for the top alone.
func FadeTop(el ui.Element, place *ui.ScrollState, size float32) { fadeEnds(el, place, size, false) }

func fadeEnds(el ui.Element, place *ui.ScrollState, size float32, both bool) {
	height := el.Size()
	share := func(beyond float32) float32 { return min(max(beyond/size, 0), 1) }
	top := func() float32 { return share(place.Y()) }
	bottom := func() float32 {
		if !both {
			return 0
		}
		return share(place.MaxY() - place.Y())
	}
	mask := func() {
		h := ui.Untrack(height.Get).Height
		if h <= 0 {
			return
		}
		at := min(size/h, 0.5)
		el.Mask(ui.Mask{Image: ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
			{Color: s.RGBA(0, 0, 0, 1-ui.Untrack(top))},
			{Color: s.RGBA(0, 0, 0, 1), At: at},
			{Color: s.RGBA(0, 0, 0, 1), At: 1 - at},
			{Color: s.RGBA(0, 0, 0, 1-ui.Untrack(bottom)), At: 1},
		}}})
	}
	ui.Watch(top, func(float32, float32) { mask() })
	ui.Watch(bottom, func(float32, float32) { mask() })
	ui.Watch(height.Get, func(ui.Size, ui.Size) { mask() })
}
