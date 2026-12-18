package widget

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
)

const (
	barCount  = 6
	barWidth  = 2
	barGap    = 1.2
	barHeight = 16
	barWiden  = 0.145 // how much wider a bar of full height is
	barBeat   = 160 * time.Millisecond

	// barFPS is as often as the levels change, and as Flutter moves its bars.
	barFPS = 60
	// barLead is how long before it is due a frame is asked for: less than a
	// refresh of the display, which shows it at the first one after. One asked
	// for as it is due, at the moment of a refresh, would come one too late.
	barLead = 6 * time.Millisecond
)

var (
	barsPlay  = settlingIn(0.325, 0.83)
	barsPause = settlingIn(0.6, 1)
)

// pull is how a spring moves what hangs on it.
type pull struct{ omega, damping float64 }

// settlingIn is a spring that comes to rest in about the given seconds. It
// overshoots with a damping below 1, and takes none above.
func settlingIn(seconds, damping float64) pull { return pull{8.95 / seconds, damping} }

// BarLevels tells how high each bar reaches right now, from 0 to 1, or false
// while that is not known.
type BarLevels func() ([barCount]float64, bool)

// PlayingBars marks the current song: bars that follow its sound while it plays
// and rest as dots while it is paused. Without levels they dance on their own.
func PlayingBars(playing ui.Reader[bool], levels BarLevels) {
	drawBars(playing, levels, 0, theme.Accent)
}

// WhiteBars are PlayingBars to lie over a picture.
func WhiteBars(playing ui.Reader[bool], levels BarLevels) {
	drawBars(playing, levels, 0, s.Hex("#FFFFFF"))
}

// RestingBars are PlayingBars that keep the shape of a wave while paused, rest
// of its height, where dots alone would not read as bars.
func RestingBars(playing ui.Reader[bool], levels BarLevels, rest float32) {
	drawBars(playing, levels, rest, theme.Accent)
}

func drawBars(playing ui.Reader[bool], levels BarLevels, rest float32, color s.Color) {
	b := &bars{rest: rest, levels: levels, color: color, ctx: ui.Current()}
	b.settle(b.dance())
	el := ui.Box().Style(s.Size(18)).AccessHidden(true).Draw(b.draw)
	b.el, b.inView, b.hidden = el, el.InView(ui.InViewOptions{}), b.ctx.WindowHidden()
	ui.Watch(playing.Get, func(now, _ bool) {
		b.playing = now
		el.Repaint()
	})
	// Looking stops while nothing of the bars shows, and the frame they show
	// in again starts it anew.
	ui.Watch(b.hidden.Get, func(now, _ bool) {
		if !now {
			el.Repaint()
		}
	})
}

type bars struct {
	playing bool
	rest    float32
	color   s.Color
	levels  BarLevels
	last    time.Time
	due     time.Time // when the next frame is
	clock   time.Duration
	height  [barCount]spring

	// What the last frame drew, and whether it drew the same as the one
	// before: then the bars look before each frame due whether they would
	// draw anything else, and paint only then.
	drawn  [barCount]shape
	still  bool
	looked bool // a look moved the bars on for the frame it asked for
	// Whether they went on moving then.
	lookMoving bool
	ctx        *ui.Context
	el         ui.Element
	inView     ui.Reader[bool]
	hidden     ui.Reader[bool]
	look       func() // cancels the next look
}

// shape is what a bar puts on screen: its box in device pixels, as the
// painter rounds it, and the radius of its corners in pixels. Two frames of
// the same shapes paint the same pixels.
type shape struct{ x0, y0, x1, y1, radius float32 }

type spring struct{ at, velocity float32 }

func (b *bars) draw(p *ui.Painter, r ui.Rect) {
	if b.look != nil {
		b.look()
		b.look = nil
	}
	moving := false
	if p.ReduceMotion() {
		b.settle(b.dance())
	} else if b.looked {
		// A look moved them on to what they show now, a little before.
		moving = b.lookMoving
	} else {
		moving = b.step(p.Now())
	}
	b.looked = false
	scale := p.Scale()
	var drawn [barCount]shape
	for i := range b.height {
		box, radius := b.box(r, i)
		p.Fill(box, b.color, radius)
		drawn[i] = shapeOf(box, radius, scale)
	}
	b.still, b.drawn = drawn == b.drawn, drawn
	if !moving {
		return
	}
	if b.still {
		// Nothing changed on screen: look first, and paint only for what does.
		b.lookAfter(b.next(p.Now()), r, scale)
	} else {
		p.RepaintAfter(b.next(p.Now()))
	}
}

// box is where bar i is drawn in r, with the radius of its corners, in DIPs.
func (b *bars) box(r ui.Rect, i int) (ui.Rect, float32) {
	const pitch = barWidth + barGap
	left := r.X + (r.W-(barCount*pitch-barGap))/2
	level := min(max(b.height[i].at, 0), 1)
	w := float32(barWidth * (1 + barWiden*level))
	h := barWidth + (barHeight-barWidth)*level
	center := left + float32(i)*pitch + barWidth/2
	return ui.Rect{X: center - w/2, Y: r.Y + (r.H-h)/2, W: w, H: h}, w / 2
}

// shapeOf is the shape Painter.Fill gives box at scale pixels a DIP: its edges
// rounded to whole pixels, halves up.
func shapeOf(box ui.Rect, radius, scale float32) shape {
	round := func(v float32) float32 { return float32(math.Floor(float64(v) + 0.5)) }
	return shape{round(box.X * scale), round(box.Y * scale), round((box.X + box.W) * scale), round((box.Y + box.H) * scale), radius * scale}
}

// lookAfter moves the bars on d from now, without a frame, and asks for one
// only if they would draw anything else; else it looks again a frame later.
// It stops while the bars do not show: the frame that shows them again goes
// on from there.
func (b *bars) lookAfter(d time.Duration, r ui.Rect, scale float32) {
	b.look = b.ctx.After(d, func() {
		b.look = nil
		if b.hidden.Get() || !b.inView.Get() || b.el.Bounds().Empty() {
			return
		}
		now := b.ctx.Now()
		moving := b.step(now)
		for i := range b.height {
			if box, radius := b.box(r, i); shapeOf(box, radius, scale) != b.drawn[i] {
				b.looked, b.lookMoving = true, moving
				b.el.Repaint()
				return
			}
		}
		if moving {
			b.lookAfter(b.next(now), r, scale)
		}
	})
}

// next is how long after now to ask for the next frame. The frames are due at a
// steady pace, whenever the display showed the last one: on one that can't show
// 60 evenly, as at 144 Hz, some stay a refresh longer than others.
func (b *bars) next(now time.Time) time.Duration {
	const every = time.Second / barFPS
	if wait := b.due.Sub(now); wait <= barLead || wait > 2*every {
		b.due = b.due.Add(every)
		if wait += every; wait <= barLead || wait > 2*every {
			b.due, wait = now.Add(every), every // the first, or after a pause
		}
	}
	return b.due.Sub(now) - barLead
}

// step moves the bars on to now and tells whether they go on moving.
func (b *bars) step(now time.Time) bool {
	// After a rest, or out of view for a while, go on as if from the last frame.
	dt := min(now.Sub(b.last), time.Second/30)
	b.last = now
	b.clock += dt
	to, moving := barsPause, b.playing
	if b.playing {
		to = barsPlay
	}
	targets := b.targets()
	for i, target := range targets {
		v := &b.height[i]
		v.advance(target, dt, to)
		moving = moving || abs(v.at-target) > 0.001 || abs(v.velocity) > 0.002
	}
	if !moving {
		b.settle(targets)
	}
	return moving
}

func (b *bars) settle(at [barCount]float32) {
	for i, target := range at {
		b.height[i] = spring{at: target}
	}
}

// targets are the heights the bars head for: those of the sound, if it is
// known.
func (b *bars) targets() [barCount]float32 {
	if b.playing && b.levels != nil {
		if heard, ok := b.levels(); ok {
			var to [barCount]float32
			for i, v := range heard {
				to[i] = float32(v)
			}
			return to
		}
	}
	return b.dance()
}

// dance is a wave with other heights each beat, or the still one of a pause.
func (b *bars) dance() (to [barCount]float32) {
	for i := range to {
		if b.playing {
			to[i] = wave(int(b.clock/barBeat)+1, i)
		} else if b.rest > 0 {
			to[i] = wave(1, i) * b.rest
		}
	}
	return to
}

// wave is the height of a bar at a beat.
func wave(beat, i int) float32 {
	at, bar := float64(beat), float64(i)
	v := math.Sin(at*1.7+bar*2.1)*0.6 + math.Sin(at*0.9+bar*1.3)*0.4
	return float32(0.28 + 0.72*math.Abs(v))
}

// advance solves the spring rather than adding up small steps, so how often it
// is drawn changes nothing.
func (v *spring) advance(target float32, d time.Duration, p pull) {
	dt, off, speed := d.Seconds(), float64(v.at-target), float64(v.velocity)
	fall := math.Exp(-p.damping * p.omega * dt)
	if p.damping < 1 {
		turn := p.omega * math.Sqrt(1-p.damping*p.damping)
		sin, cos := math.Sincos(turn * dt)
		b := (speed + p.damping*p.omega*off) / turn
		at := fall * (off*cos + b*sin)
		v.at = target + float32(at)
		v.velocity = float32(-p.damping*p.omega*at + fall*turn*(b*cos-off*sin))
		return
	}
	b := speed + p.omega*off
	v.at = target + float32(fall*(off+b*dt))
	v.velocity = float32(fall * (b - p.omega*(off+b*dt)))
}

func abs(x float32) float32 { return max(x, -x) }
