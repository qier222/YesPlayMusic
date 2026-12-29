package nowplaying

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/lyrics"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
)

const (
	lyricsWidth = 760
	wordsSize   = 40
	wordsHeight = 1.1 // of a line, in sizes

	translationSize   = 18
	translationHeight = 1.3

	anchorAt = 0.3 // of the height, where the line being sung lies

	browseTime = 3 * time.Second // after the last scroll until the song is followed again

	wheelSpeed    = 2.5
	touchpadSpeed = 2
)

const (
	timedSize     = 50
	timedInset    = 50
	timedWidth    = lyricsWidth - 2*timedInset - .4*timedSize
	timedLeading  = 1.42
	focusDelay    = 50 * time.Millisecond
	focusDuration = 120 * time.Millisecond
)

func timedStyle(standard bool) s.Attr {
	weight := s.Weight(700)
	if standard {
		weight = 600
	}
	return s.Of(s.Font("system-ui"), s.FontSize(timedSize), s.FontWeight(weight), s.FixedLineHeight(timedSize*timedLeading), s.SingleLine(false), s.TextColor(theme.White))
}

func wordsStyle(standard bool) s.Attr {
	return s.Of(
		theme.LyricText(wordsSize, standard), s.SingleLine(false), s.FixedLineHeight(wordsSize*wordsHeight),
		s.TextColor(theme.White),
	)
}

var (
	timedTranslation = s.Of(s.Font("system-ui"), s.FontSize(32.5), s.FontWeight(600), s.FixedLineHeight(32.5*timedLeading), s.SingleLine(false), s.TextColor(white(.685)))
	translationStyle = s.Of(
		theme.Text(translationSize, 700, theme.Body), s.SingleLine(false), s.FixedLineHeight(translationSize*translationHeight), s.TextColor(white(0.85)),
	)

	// How the lines move: to the next line, as the large line shrinks for
	// browsing, and after a notch of the wheel.
	wordMove   = rowSpring(15)
	entrance   = rowSpring(14.2)
	followMove = theme.Curve(700*time.Millisecond, theme.Springy(0.08))
	resize     = theme.Curve(520*time.Millisecond, theme.EaseOutCubic)
	wheelMove  = theme.Curve(90*time.Millisecond, ui.Linear)

	lyricsFade = ui.Mask{Image: ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
		{Color: black(0)}, {Color: black(1), At: 0.08}, {Color: black(1), At: 0.86}, {Color: black(0), At: 1},
	}}}
)

// lyricsView shows the lyrics around the line being sung. Scrolling them turns
// to browsing: all lines are small, and stay where the user leaves them.
type lyricsView struct {
	page     *Page
	context  *ui.Context
	layout   ui.Reader[*layout]
	place    ui.Reader[lyrics.Place]
	clock    ui.Reader[sweepSample]
	boundary *ui.FrameLoop
	due      time.Time
	height   ui.Reader[float32] // of the room for them
	shown    ui.Reader[window]
	browsing *ui.Signal[bool]
	browsed  *ui.Signal[float32] // the offset while browsing

	entry   time.Time
	began   time.Time // the browsing
	byWheel bool      // the last scroll
	cancel  func()    // stops the wait to follow again
}

// window is what of the lyrics shows.
type window struct {
	large  int     // the line that is large, -1 for none
	offset float32 // of the top of the room in the lyrics
}

func (n *Page) lyrics() {
	c := ui.Current()
	v := &lyricsView{page: n, context: c, browsing: ui.NewSignal(false), browsed: ui.NewSignal[float32](0)}
	v.layout = ui.NewMemo(func() *layout {
		standard := n.Settings != nil && n.Settings.LyricFont() == settings.LyricFontStandard
		lines := n.Lyrics.Lines().Get()
		plain, timed := wordsStyle(standard), timedStyle(standard)
		l := newLayout(lines, func(text string, word bool) (float32, *ui.TextLayout) {
			if word {
				l := shapeTimed(c, text, timed, timedWidth)
				return l.Height, l
			}
			return c.ShapeText(text, plain, lyricsWidth).Height, nil
		}, func(text string, timed bool) float32 {
			if timed {
				return c.ShapeText(text, timedTranslation, timedWidth).Height
			}
			return c.ShapeText(text, translationStyle, lyricsWidth).Height
		}, n.Settings.LyricDisplay())
		l.standard = standard
		return l
	})
	v.followClock()
	v.height = ui.NewMemo(func() float32 { return max(c.Size().Get().Height-bodyTop-barRoom, 0) })
	v.shown = ui.NewMemo(v.window)
	ui.Watch(v.layout.Get, v.relayout)

	ui.Box().Mask(lyricsFade).OnScroll(v.scroll).Style(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(bodyTop), s.Bottom(0), s.Overflow(s.Clip),
	).Children(func() {
		ui.For(v.near, func(k lineKey) [2]int64 { return [2]int64{k.of.gen, int64(k.i)} }, v.line)
	})
}

// relayout keeps the browsed line in place when the same lyrics reflow.
func (v *lyricsView) relayout(next, prev *layout) {
	if prev == nil || next.sheet == nil || next.sheet != prev.sheet {
		v.entry = v.context.Now()
		v.follow()
		return
	}
	if v.browsing.Peek() {
		offset := v.browsed.Peek()
		at, _ := prev.between(-1, offset+v.height.Peek()*anchorAt, offset+v.height.Peek()*anchorAt)
		at = min(at, len(prev.lines)-1)
		v.browsed.Set(offset + next.top(at, -1) - prev.top(at, -1))
	}
}

func (v *lyricsView) window() window {
	if v.browsing.Get() {
		return window{large: -1, offset: v.browsed.Get()}
	}
	active := v.active()
	return window{large: active, offset: v.followed(active)}
}

// active is the line being sung, -1 for none.
func (v *lyricsView) active() int { return v.within(v.place.Get().Active()) }

// last is the last line reached, or the first one before that.
func (v *lyricsView) last() int { return max(v.within(v.place.Get().Last), 0) }

// within keeps a line among those laid out: as the lyrics change, they and the
// place in them do not change at once.
func (v *lyricsView) within(line int) int { return min(line, len(v.layout.Get().lines)-1) }

// followed is the offset that has the last line reached where it belongs.
func (v *lyricsView) followed(large int) float32 {
	l := v.layout.Get()
	if len(l.lines) == 0 {
		return 0
	}
	anchor := float32(anchorAt)
	if l.lines[v.last()].timed {
		anchor = .32
	}
	return l.top(v.last(), large) - v.height.Get()*anchor
}

// lineKey is a line of a song's lyrics.
type lineKey struct {
	of *layout
	i  int
}

// near are the lines that show, and those that may come into view while they
// all move.
func (v *lyricsView) near() []lineKey {
	l, w := v.layout.Get(), v.shown.Get()
	spare := max(280, l.growth+l.tallest+lineGap+80)
	first, end := l.between(w.large, w.offset-spare, w.offset+v.height.Get()+spare)
	keys := make([]lineKey, 0, end-first)
	for i := first; i < end; i++ {
		keys = append(keys, lineKey{l, i})
	}
	return keys
}

func (v *lyricsView) line(k lineKey) {
	box, hovered := k.of.lines[k.i], ui.NewSignal(false)
	top := func() float32 {
		w := v.shown.Get()
		return k.of.top(k.i, w.large) - w.offset
	}
	initial := ui.Untrack(top)
	entering := box.timed && v.entry.Equal(v.context.Now()) && !v.browsing.Peek() && v.page.Playback.Playing().Peek()
	if entering {
		initial = 2 * v.height.Peek()
	}
	y := ui.NewAnimated(initial, ui.Animation{})
	ui.Watch(top, func(to, previous float32) {
		if box.timed && !v.browsing.Peek() && max(to-previous, previous-to) > v.height.Peek() {
			entering = false
			y.Jump(to)
			return
		}
		if entering {
			entering = false
			motion := entrance
			motion.Delay = time.Duration(min(5, max(0, k.i-v.shown.Peek().large))) * 40 * time.Millisecond
			y.Animate(to, motion)
			return
		}
		v.move(y, to, k)
	})
	var large *ui.Animated
	if !box.timed {
		large = ui.AnimateTo(func() float32 {
			if v.shown.Get().large == k.i {
				return 1
			}
			return 0
		}, resize)
	}
	fade := theme.Curve(260*time.Millisecond, ui.Linear)
	if box.timed {
		fade = theme.Curve(260*time.Millisecond, ui.CubicBezier(.55, 0, .45, 1))
	}
	opacity := ui.AnimateTo(func() float32 {
		if box.timed {
			if v.browsing.Get() || hovered.Get() {
				return .72
			}
			if v.shown.Get().large == k.i {
				// Start the outgoing fade at the completed mask's opacity.
				return 1
			}
			return .235
		}
		return v.opacity(k.i, hovered.Get())
	}, fade)
	scale := func(small float32) float32 {
		if box.timed {
			return 1
		}
		return small + (1-small)*large.Get()
	}

	ui.Box().OnHover(hovered.Set).OnClick(func() {
		if !box.Untimed {
			v.follow()
			v.page.Playback.Seek(box.Start)
		}
	}).Style(
		s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(lyricsWidth), s.Cursor(s.CursorPointer),
		s.Height(func() float32 { return k.of.height(k.i, v.shown.Get().large) }),
		ui.LiveOpacity(func() float32 {
			a := opacity.Get()
			if box.timed && v.shown.Get().large == k.i && !hovered.Get() && !v.browsing.Get() {
				// The active mask supplies the ink opacity.
				return 1
			}
			return a
		}),
		ui.LivePose(func() s.Transform { return s.Transform{Y: y.Get()} }),
	).Children(func() {
		part := s.Of(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(lyricsWidth), s.Origin(0, 0))
		style := wordsStyle(k.of.standard)
		raise := theme.Raise(box.Text, wordsSize, wordsHeight)
		var primary ui.Element
		if box.timed {
			style = timedStyle(k.of.standard)
			raise = 15

			// Cache filtered neighbours while the active row sweeps.
			// The same layer isolates the two masks.
			const pad = sweepPad
			primary = ui.Box().Cache().Style(s.Height(box.words + 2*pad)).Children(func() {
				row := v.primary(k, box).Style(s.Position(s.Absolute), s.Left(pad), s.Top(pad), s.Width(timedWidth), style)
				v.blurRow(row, k, hovered)
			})
			part = s.Of(s.Position(s.Absolute), s.Left(timedInset-pad), s.Top(-pad), s.Width(timedWidth+2*pad), s.Origin(float32(pad)/(timedWidth+2*pad), pad/(box.words+2*pad)))
		} else {
			primary = v.primary(k, box)
		}
		primary.IgnoreInput(true).Style(
			part, style, ui.LivePose(func() s.Transform {
				k := scale(wordsSmall)
				return s.Transform{Y: raise * k, Scale: k}
			}),
		)
		if box.Translation != "" {
			if box.timed {
				tr := ui.Text(box.Translation).IgnoreInput(true).Style(s.Position(s.Absolute), s.Left(timedInset), s.Top(0), s.Width(timedWidth), s.Origin(0, 0), timedTranslation, ui.LivePose(func() s.Transform {
					return s.Transform{Y: box.words + 19, Scale: 1}
				}))
				v.blurRow(tr, k, hovered)
				return
			}
			ui.Text(box.Translation).IgnoreInput(true).Style(
				part, translationStyle,
				ui.LivePose(func() s.Transform {
					k := scale(translationSmall)
					raise := theme.Raise(box.Translation, translationSize, translationHeight) * k
					return s.Transform{Y: box.words*scale(wordsSmall) + translationGap + raise, Scale: k}
				}),
			)
		}
	})
}

// Cut off the subpixel tail so a stalled player can go idle.
func rowSpring(damping float64) ui.Animation {
	const duration = 900 * time.Millisecond
	spring := ui.SpringOptions{Mass: .9, Damping: damping, Stiffness: 90}
	return theme.Curve(duration, func(t float32) float32 {
		if t >= 1 {
			return 1
		}
		return float32(spring.Progress(time.Duration(t * float32(duration))))
	})
}

// A change propagates from the exiting row through the next few rows.
func rowDelay(row, focus int) time.Duration {
	return time.Duration(min(5, max(0, row-focus+1))) * focusDelay
}

func (v *lyricsView) blurRow(el ui.Element, k lineKey, hovered *ui.Signal[bool]) {
	target := func() float32 {
		if v.context.Preferences().ReduceMotion || v.browsing.Get() || hovered.Get() || v.shown.Get().large == k.i {
			return 0
		}
		if k.i == v.last() {
			return 2.4
		}
		return 3.1
	}
	blur := ui.NewAnimated(ui.Untrack(target), ui.Animation{})
	ui.Watch(target, func(to, prev float32) {
		motion := theme.Curve(focusDuration, ui.CubicBezier(.25, .1, .25, 1))
		if !v.browsing.Peek() && !hovered.Peek() {
			if to == 0 {
				motion.Delay = rowDelay(k.i, v.shown.Peek().large)
			} else if prev == 0 {
				motion.Delay = 200 * time.Millisecond
			}
		}
		blur.Animate(to, motion)
	})
	el.Blur(func() float64 { return float64(blur.Get()) })
}

// move takes a line to where it belongs, as fast as what moved it asks for.
func (v *lyricsView) move(y *ui.Animated, to float32, k lineKey) {
	switch {
	case !v.browsing.Peek():
		motion := followMove
		if active := v.shown.Peek().large; active >= 0 && active < len(k.of.lines) && k.of.lines[active].timed {
			motion = wordMove
			// Let the following rows catch up in sequence, even on a long seek.
			motion.Delay = 14*time.Millisecond + rowDelay(k.i, active)
		}
		y.Animate(to, motion)
	case v.context.Now().Sub(v.began) < resize.Duration:
		y.Animate(to, resize)
	case v.byWheel:
		y.Animate(to, wheelMove)
	default:
		y.Jump(to) // it sticks to the fingers
	}
}

// opacity fades the lines with their distance from the one being sung. While
// the user browses they are all easy to read.
func (v *lyricsView) opacity(i int, hovered bool) float32 {
	if lines := v.layout.Get().lines; len(lines) > 0 && lines[0].Untimed {
		return .85
	}
	distance := max(i-v.last(), v.last()-i)
	if v.active() < 0 {
		distance++
	}
	var o float32
	switch {
	case distance == 0:
		return 1
	case v.browsing.Get():
		o = 0.45
	case distance == 1:
		o = 0.5
	case distance == 2:
		o = 0.3
	default:
		o = 0.18
	}
	if hovered {
		return max(o, 0.75)
	}
	return o
}

// scroll browses the lyrics.
func (v *lyricsView) scroll(e ui.ScrollEvent) bool {
	l := v.layout.Peek()
	if len(l.lines) == 0 || e.DY == 0 {
		return e.DY != 0
	}
	if !v.browsing.Peek() {
		// The large line shrinks where it is, and those after it close up.
		v.began = v.context.Now()
		v.browsed.Set(ui.Untrack(func() float32 { return v.followed(-1) }))
		v.browsing.Set(true)
	}
	v.byWheel = !e.Precise
	by := e.DY * wheelSpeed
	if e.Precise {
		by = e.DY * touchpadSpeed
	}
	height := v.height.Peek()
	first := -(height*0.08 + 24) // the first line is out of the fade
	last := max(first, l.top(len(l.lines)-1, -1)-height*anchorAt)
	v.browsed.Set(min(max(v.browsed.Peek()+by, first), last))
	if v.cancel != nil {
		v.cancel()
	}
	if !l.lines[0].Untimed {
		v.cancel = v.context.After(browseTime, v.follow)
	}
	return true
}

// follow goes back to the line being sung.
func (v *lyricsView) follow() {
	if v.cancel != nil {
		v.cancel()
		v.cancel = nil
	}
	v.browsing.Set(false)
}
