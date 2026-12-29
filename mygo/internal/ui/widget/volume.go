package widget

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/assets"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
)

const (
	volumeOpen = 160
	// scrollRange is the precise scroll distance from silent to full.
	scrollRange = 600
	wheelStep   = 0.05
	// dragSlop is how far the pointer moves before a press is a drag.
	dragSlop = 2
)

// VolumeLook is how a volume button looks where it is.
type VolumeLook struct {
	Width, Height, Radius float32 // at rest
	Box                   s.Attr  // its background and shadow
	Fill                  s.Color // as high as the volume
	Icon, IconFilled      s.Color // the icon, and what of it the fill reaches
	// Number is the color of the number, when the fill reaches it and while
	// the volume is dragged.
	Number func(filled, dragged bool) s.Color
}

// volume is a button that grows into a slider under the pointer.
type volume struct {
	pb       *playback.Playback
	look     VolumeLook
	hovered  *ui.Signal[bool]
	dragging *ui.Signal[bool]
	height   *ui.Animated
	pressY   float32
}

// Volume shows the volume and changes it. natural tells whether the system
// turns scrolls around (macOS's natural scrolling); it may be nil.
func Volume(pb *playback.Playback, look VolumeLook, natural func() bool) {
	v := &volume{pb: pb, look: look, hovered: ui.NewSignal(false), dragging: ui.NewSignal(false)}
	v.height = ui.AnimateTo(func() float32 {
		if v.hovered.Get() || v.dragging.Get() {
			return volumeOpen
		}
		return look.Height
	}, theme.Curve(380*time.Millisecond, theme.Springy(0.12)))

	el := ui.Box().Role(ui.RoleSlider).Label(l10n.Volume()).Range(0, 1, v.audible).Value(v.text).
		Style(
			look.Box, s.Width(look.Width), s.Radius(look.Radius), s.NoShrink(true), s.Cursor(s.CursorPointer),
			s.Dynamic(func() s.Attr { return s.Height(v.height.Get()) }),
		).
		Draw(v.draw).
		OnHover(v.hovered.Set).
		OnPointer(v.drag).
		OnScroll(func(e ui.ScrollEvent) bool {
			if d := volumeScroll(e, natural != nil && natural()); d != 0 {
				pb.ChangeVolume(d)
			}
			return true
		})
	ui.Watch(v.audible, func(float64, float64) { el.Repaint() })
	ui.Watch(v.dragging.Get, func(bool, bool) { el.Repaint() })
}

// volumeScroll distinguishes the wheel from a continuous scroll using
// MyGo's input metadata, not the size or timing of the events. Turning the
// wheel up or moving the fingers up is louder, as the slider fills upward;
// natural says the system turned the scroll around, so its sign is the
// other way.
func volumeScroll(e ui.ScrollEvent, natural bool) float64 {
	dy := float64(e.DY)
	if dy == 0 {
		return 0
	}
	if natural {
		dy = -dy
	}
	if e.Precise || e.Momentum || e.Phase != ui.ScrollNoPhase {
		// A touchpad, or a fraction of a notch. One event never moves
		// more than a notch does, however the system scales its deltas.
		return math.Copysign(math.Min(math.Abs(dy)/scrollRange, wheelStep), -dy)
	}
	// One step per wheel event, whatever its size: Windows deltas include
	// the user's lines-per-notch setting, macOS non-precise deltas are
	// AppKit lines, and on Linux the compositor may scale whole notches by
	// the desktop's scroll speed (KDE's, for one).
	return math.Copysign(wheelStep, -dy)
}

func (v *volume) audible() float64 {
	if v.pb.Muted().Get() {
		return 0
	}
	return v.pb.Volume().Get()
}

func (v *volume) text() string {
	if a := v.audible(); a > 0 {
		return fmt.Sprint(math.Round(a * 100))
	}
	return l10n.Muted()
}

func (v *volume) draw(p *ui.Painter, r ui.Rect) {
	const iconSide = 24
	audible, dragged := ui.Untrack(v.audible), v.dragging.Peek()
	fill := ui.Rect{X: r.X, W: r.W, H: r.H * float32(audible)}
	fill.Y = r.Y + r.H - fill.H
	name := "volume"
	if audible == 0 {
		name = "mute"
	}
	icon := func(c s.Color) {
		p.Icon(assets.Icon(name, iconSide), ui.Rect{
			X: r.X + (r.W-iconSide)/2, Y: r.Y + r.H - (v.look.Height+iconSide)/2, W: iconSide, H: iconSide,
		}, c)
	}
	p.Clip(r, v.look.Radius, func() {
		p.Fill(fill, v.look.Fill, 0)
		if dragged {
			p.Fill(ui.Rect{X: r.X + 12, Y: fill.Y - 1, W: r.W - 24, H: 2}, theme.Accent, 1)
		}
		if shown := v.numberShown(r.H); shown > 0 {
			l := p.ShapeText(ui.Untrack(v.text), s.Of(theme.Text(13, 800, theme.Body), theme.Digits), 0)
			c := v.look.Number(fill.H > r.H-36, dragged)
			p.Text(l, r.X+(r.W-l.Width)/2, r.Y+16, c.Alpha(float32(c.A)/255*shown))
		}
		icon(v.look.Icon)
		if v.look.IconFilled != v.look.Icon {
			p.Clip(fill, 0, func() { icon(v.look.IconFilled) })
		}
	})
}

// numberShown fades the number in, from a quarter to three quarters of the way
// the slider opens.
func (v *volume) numberShown(height float32) float32 {
	span := volumeOpen - v.look.Height
	return min(max((height-v.look.Height-span/4)/(span/2), 0), 1)
}

// drag takes a click on the icon to mute, a click above it and any drag to set
// the volume.
func (v *volume) drag(e ui.PointerEvent) {
	if e.Button != 0 {
		return
	}
	set := func() { v.pb.SetVolume(1 - float64(e.Y/v.height.Peek())) }
	switch e.Kind {
	case ui.PointerPress:
		v.pressY = e.Y
	case ui.PointerMove:
		if !v.dragging.Peek() && abs(e.Y-v.pressY) >= dragSlop {
			v.dragging.Set(true)
		}
		if v.dragging.Peek() {
			set()
		}
	case ui.PointerRelease:
		switch {
		case v.dragging.Peek():
			v.dragging.Set(false)
		case e.Y > v.height.Peek()-v.look.Height:
			v.pb.ToggleMute()
		default:
			set()
		}
	case ui.PointerCancel:
		v.dragging.Set(false)
	}
}
