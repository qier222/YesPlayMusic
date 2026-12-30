package widget

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
)

const (
	menuWidth  = 248
	menuRow    = 34
	menuMargin = 8 // least room between a menu and the window's edges
	menuPad    = 7 // the 1 of its border in it, as a Flutter decoration's
	menuGap    = 10
	rowMargin  = 6
)

// MenuPanel fills the panel of a menu with items, which scroll where the
// window has no room for all of them. The menu grows from what opened it.
//
// shift is where it goes from where its placement has it. It goes there at
// once, in a live pose: one in its style would slide as the menu comes in.
func MenuPanel(panel ui.Element, shift s.Attr, items func()) {
	// A menu opened by the pointer can have focus before any item does.
	// Keep Space in that menu without taking it from a focused item.
	panel.OnKey(func(k ui.KeyEvent) bool { return k.Key == ui.KeySpace && k.Mods == 0 && panel.Focused() })
	menuPanel(panel, shift, ui.NewScrollState(), 16, nil, items)
}

// menuPanel is MenuPanel, scrolled to place and fading over fade where there
// is more, with what under makes under it.
func menuPanel(panel ui.Element, shift s.Attr, place *ui.ScrollState, fade float32, under, items func()) {
	size := ui.Current().Size()
	panel.Style(
		s.Width(menuWidth), s.MaxHeight(func() s.Length { return s.Length(size.Get().Height - 2*menuMargin) }),
		s.PaddingY(menuPad), s.PaddingX(1), s.Radius(14), s.Background(s.Hex("#17171A")),
		s.Shadow(
			s.BoxShadow{Y: 12, Blur: 38, Color: s.RGBA(0, 0, 0, 0.5)},
			s.BoxShadow{Spread: 1, Inset: true, Color: s.RGBA(255, 255, 255, 0.08)}, // the border, in the padding
		),
		ui.Animate(&ui.Transition{
			Opacity: true, Pose: true, Animation: theme.Curve(160*time.Millisecond, theme.EaseOutCubic),
		}),
		s.Enter(s.Opacity(0), s.Scale(0.96)), s.Exit(), shift,
	)
	panel.Children(func() {
		if under != nil {
			under()
		}
		view := ui.ScrollView().TrackScroll(place).Style(s.Width(s.Fill), s.Shrink(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(items)
		})
		FadeEdges(view, place, fade)
	})
}

// MenuHeight is how high a menu of rows is, with lines between some of them
// and what it is about over them.
func MenuHeight(rows, lines int, header bool) float32 {
	h := float32(2*menuPad + rows*menuRow + lines*9)
	if header {
		h += 64
	}
	return h
}

// panelHeight is how high a panel is, or will be before it is laid out.
func panelHeight(panel ui.Element, first float32) float32 {
	if h := panel.Size().Get().Height; h > 0 {
		return h
	}
	return first
}

// AtPointer places a context menu just past the pointer, with AtPointerShift.
var AtPointer = ui.Placement{Side: ui.SideRight, Align: s.Start, Offset: 2, EdgeMargin: menuMargin}

// AtPointerShift moves a menu down past the pointer, as far as there is room.
func AtPointerShift(panel ui.Element) s.Attr {
	size := ui.Current().Size()
	return ui.LivePose(func() s.Transform {
		h, win := panelHeight(panel, 0), size.Get()
		if h == 0 {
			return s.Transform{Y: 2}
		}
		return s.Transform{Y: min(max(win.Height-menuMargin-h-panel.LayoutBounds().Y, 0), 2)}
	})
}

// BelowButton places the menu of a button below it, with BelowButtonShift.
// The placement keeps the menu in the window, over the button when it must,
// rather than above it or less high.
var BelowButton = ui.Placement{Side: ui.SideRight, Align: s.Start, EdgeMargin: menuMargin}

// BelowButtonShift moves a menu, height high at first, from where BelowButton
// has it.
func BelowButtonShift(panel, button ui.Element, height float32) s.Attr {
	// Where the button shows: the shelf of albums, for one, is scaled.
	b, size := button.Bounds(), ui.Current().Size()
	gap := float32(2 + 6) // and the 6 are the button's, scaled with it
	if w := button.LayoutBounds().W; w > 0 {
		gap = 2 + 6*b.W/w
	}
	place := func() (x, y, h float32) {
		win := size.Get()
		h = min(panelHeight(panel, height), win.Height-2*menuMargin)
		x, y = b.X+2, max(min(b.Y+b.H+gap, win.Height-menuMargin-h), menuMargin)
		if x+menuWidth > win.Width-menuMargin {
			x = b.X - menuWidth - 2
		}
		return x, y, h
	}
	// It grows from the corner at the button, or from where the button is
	// behind it.
	x, y, h := b.X, b.Y, height
	ui.Untrack(func() bool { x, y, h = place(); return true })
	from := min(max((b.Y+b.H/2-y)/h, 0), 1)
	across := float32(0)
	if x < b.X {
		across = 1
	}
	return s.Of(s.Origin(across, from), ui.LivePose(func() s.Transform {
		x, y, h := place()
		at, win := button.Bounds(), size.Get()
		atX := at.X + at.W
		if menuWidth > win.Width-menuMargin-atX && at.X > win.Width-atX {
			atX = at.X - menuWidth
		}
		return s.Transform{X: x - atX, Y: y - menuTop(at.Y, h, win.Height)}
	}))
}

// BesideRow places a submenu beside its row, with besideRowShift.
var BesideRow = ui.Placement{Side: ui.SideRight, Align: s.Start, Offset: rowMargin + menuGap, EdgeMargin: menuMargin}

// besideRowShift lines the first item of a submenu height high up with its
// row, or its last where it has more room above the row. A submenu may learn
// its items as it shows, and moves above then when there is no room below.
func besideRowShift(row ui.Element, height func() float32) s.Attr {
	b, win := row.Bounds(), ui.Untrack(ui.Current().Size().Get)
	down, up := win.Height-menuMargin-(b.Y-rowMargin), b.Y+b.H+rowMargin-menuMargin
	above := func() bool { return height() > down && up > down }
	room := func() float32 {
		if above() {
			return min(up, win.Height-2*menuMargin)
		}
		return min(down, win.Height-2*menuMargin)
	}
	return s.Of(s.Dynamic(func() s.Attr { return s.MaxHeight(room()) }), ui.LivePose(func() s.Transform {
		h := min(height(), room())
		y := b.Y - rowMargin
		if above() {
			y = b.Y + b.H + rowMargin - h
		}
		return s.Transform{Y: y - menuTop(b.Y, h, win.Height)}
	}))
}

// menuTop is where a placement beside an element shown at y has a menu.
func menuTop(y, height, window float32) float32 {
	return max(min(y, window-menuMargin-height), menuMargin)
}

// MenuRow is what an item of a menu shows.
type MenuRow struct {
	Icon, Label string // Icon before the label, "" for none
	Danger      bool   // for what cannot be undone
	Checked     bool
	Disabled    bool
	// Open tells whether the submenu of the item shows, nil for an item
	// without one.
	Open func() bool
}

// MenuItem fills an item of a menu.
func MenuItem(item ui.Element, r MenuRow) ui.Element {
	text, tint := theme.Ink, theme.Muted
	switch {
	case r.Disabled:
		text, tint = theme.Faint, theme.Faint
		item.Disabled(true)
	case r.Danger:
		text, tint = Heart, Heart
	}
	lit := s.Background(s.Hex("#232327"))
	item.Style(
		s.Direction(s.Horizontal), s.Height(menuRow), s.NoShrink(true), s.Margin(0, rowMargin), s.PaddingX(10), s.Radius(8), s.Align(s.Center),
		s.Background(theme.Clear(theme.Raised)), s.Focused(lit),
		ui.Animate(&ui.Transition{Colors: true, Animation: theme.Curve(80*time.Millisecond, ui.Linear)}),
	)
	if r.Open != nil {
		item.Style(s.When(r.Open, lit))
	}
	return item.Label(r.Label).Children(func() {
		if r.Icon != "" {
			Icon(r.Icon, 20, tint).Style(s.MarginRight(10))
		}
		ui.Text(r.Label).Style(s.Grow(1), s.MinWidth(0), theme.Text(14, 600, theme.Body), s.TextColor(text))
		if r.Open != nil {
			Icon("chevron-right", 16, theme.Faint)
		}
		if r.Checked {
			Icon("check", 16, theme.Accent)
		}
	})
}

// Submenu opens a menu beside a row of menu. items makes what is in it, and
// may tell its height as it changes; height is the one at first, 0 for not
// known yet.
func Submenu(menu *ui.MenuParts, r MenuRow, height float32, items func(sub *ui.MenuParts, height func(float32))) {
	sub := menu.Submenu()
	open := ui.NewSignal(false)
	r.Open = open.Get
	MenuItem(sub.Trigger, r)
	sub.Popup(func(panel ui.Element) {
		open.Set(true)
		ui.OnCleanup(func() { open.Set(false) })
		tall := ui.NewSignal(height)
		MenuPanel(panel, besideRowShift(sub.Trigger, tall.Get), func() { items(sub, tall.Set) })
	}, BesideRow)
}

// MenuLine parts the items of a menu.
func MenuLine(line ui.Element) {
	line.Style(s.Height(1), s.NoShrink(true), s.Margin(4, 12), s.Background(s.RGBA(255, 255, 255, 0.08)))
}

// MenuHeader is what a menu is about, over its items.
func MenuHeader(cover func(side, radius float32), title, subtitle string) {
	ui.Row().Style(s.Padding(16, 12, 12), s.Gap(10), s.NoShrink(true), s.Align(s.Center)).Children(func() {
		if cover != nil {
			cover(36, 0)
		}
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Text(title).Style(theme.Text(14, 700, theme.Body), theme.WholeLine(title, 14), s.TextColor(theme.Ink))
			ui.Text(subtitle).Style(theme.Text(12, 500, theme.Body), theme.WholeLine(subtitle, 12), s.TextColor(theme.Muted))
		})
	})
}
