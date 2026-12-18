package widget

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	dropGap  = 8   // between a dropdown and its button
	dropHigh = 320 // the most a dropdown is high, all of nine rows
	dropFade = 6   // at its ends, short for the half of a row there to show
)

// Option is one of the choices of a dropdown.
type Option struct {
	Label  string
	Chosen bool
	Choose func()
}

// Dropdown is a button that opens what options gives to choose one of. They
// show below the button, or over it where there is more room, and never on
// it; with more of them than fit, they scroll.
func Dropdown(label string, button func(), options func() []Option) ui.Element {
	chosen := ui.NewSignal(-1)
	open := ui.NewSignal(false)
	drop := ui.SelectBaseOpen(chosen, open)
	drop.Popup(func(panel ui.Element) {
		all := options()
		at := -1
		for i, o := range all {
			if o.Chosen {
				at = i
			}
		}
		chosen.Set(at)
		place := ui.NewScrollState()
		high := ui.Untrack(func() dropPlace { return placeDrop(drop.Trigger.Bounds(), ui.Current().Size().Get(), len(all)) }).height
		// What is chosen is in the middle, as far as the ends let it.
		place.ScrollTo(0, max(0, float32(at)*menuRow+menuRow/2-(high-2*menuPad)/2))
		// What is around it stays as it is until it closes.
		around := func() {
			const far = 10000
			ui.Box().Style(s.Position(s.Absolute), s.Left(-far), s.Top(-far), s.Size(2*far)).
				OnScroll(func(ui.ScrollEvent) bool { return true }).
				OnPointer(func(e ui.PointerEvent) {
					if e.Kind == ui.PointerPress {
						open.Set(false)
					}
				})
		}
		menuPanel(panel, dropShift(drop.Trigger, len(all)), place, dropFade, around, func() {
			rows := make([]ui.Element, len(all))
			for i, o := range all {
				rows[i] = MenuItem(drop.Item(i), MenuRow{Label: o.Label, Checked: o.Chosen}).OnClick(o.Choose).
					OnKey(func(k ui.KeyEvent) bool {
						to := i
						switch k.Key {
						case ui.KeyUp:
							to--
						case ui.KeyDown:
							to++
						}
						if to != i && to >= 0 && to < len(rows) {
							// With half of the row past it, for its own
							// not to be in the fade of the edge.
							rows[to].Reveal(ui.Rect{Y: -menuRow / 2, W: 1, H: 2 * menuRow})
						}
						return false
					})
			}
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: dropGap, EdgeMargin: menuMargin})
	return drop.Trigger.Label(label).Group().Children(button)
}

// dropPlace is where a dropdown goes.
type dropPlace struct {
	height float32 // the most it is high
	up     bool    // over the button
	end    bool    // in line with the right of the button, not its left
}

// placeDrop places a dropdown of rows by its button at b.
func placeDrop(b ui.Rect, window ui.Size, rows int) dropPlace {
	below := window.Height - menuMargin - (b.Y + b.H + dropGap)
	above := b.Y - dropGap - menuMargin
	whole := float32(2*menuPad + rows*menuRow)
	p := dropPlace{height: whole, up: min(whole, dropHigh) > below && above > below, end: b.X+menuWidth > window.Width-menuMargin}
	room := below
	if p.up {
		room = above
	}
	if room = min(room, dropHigh); whole > room {
		// Half of a row tells that there are more.
		n := max(int((room-2*menuPad-menuRow/2)/menuRow), 0)
		p.height = float32(2*menuPad + n*menuRow + menuRow/2)
	}
	return p
}

// dropShift sizes a dropdown to its room and has it grow from its button.
// Its placement keeps it on the side of the button that placeDrop says.
func dropShift(button ui.Element, rows int) s.Attr {
	size := ui.Current().Size()
	place := func() dropPlace { return placeDrop(button.Bounds(), size.Get(), rows) }
	p := ui.Untrack(place)
	var across, from float32
	if p.end {
		across = 1
	}
	if p.up {
		from = 1
	}
	return s.Of(
		s.MaxHeight(func() s.Length { return s.Length(place().height) }), s.Origin(across, from),
		ui.LivePose(func() s.Transform {
			if b, win := button.Bounds(), size.Get(); place().end {
				return s.Transform{X: b.X + b.W - menuWidth - min(b.X, win.Width-menuMargin-menuWidth)}
			}
			return s.Transform{}
		}),
	)
}
