package nowplaying

import (
	"slices"
	"strings"
	"time"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/lyrics"
)

// Match in rune space, since a shaped cluster can cover several runes.
// TTML often leaves spaces and line breaks outside its timed spans.
type cue struct {
	start, end time.Duration
	width      float32
	space      float32
}

func matchWords(line lyrics.Line) ([]cue, []int) {
	if line.Untimed || len(line.Words) < 2 || len(line.Words) > 1024 {
		return nil, nil
	}
	text := []rune(line.Text)
	owners := make([]int, len(text))
	var cues []cue
	pos := 0
	for i, w := range line.Words {
		end := w.End
		if end == 0 {
			end = line.End
			if i+1 < len(line.Words) {
				end = line.Words[i+1].Start
			}
		}
		if w.Start < line.Start || end <= w.Start || (line.End != 0 && end > line.End) ||
			(len(cues) > 0 && w.Start < cues[len(cues)-1].end) {
			return nil, nil
		}
		word := strings.TrimSpace(w.Text)
		if word == "" {
			continue
		}
		for pos < len(text) && unicode.IsSpace(text[pos]) {
			owners[pos] = max(0, len(cues)-1)
			pos++
		}
		for _, r := range word {
			if pos >= len(text) || text[pos] != r {
				return nil, nil
			}
			owners[pos] = len(cues)
			pos++
		}
		cues = append(cues, cue{start: w.Start, end: end})
	}
	if len(cues) < 2 {
		return nil, nil
	}
	for ; pos < len(text); pos++ {
		if !unicode.IsSpace(text[pos]) {
			return nil, nil
		}
		owners[pos] = len(cues) - 1
	}
	return cues, owners
}

// Each fragment borrows the glyphs from the original line. Never shape
// substrings: kerning, ligatures, fallback fonts and wrapping must agree.
type fragment struct {
	layout      ui.TextLayout
	word, first int
	left, right float32
	rtl         bool
}

func fragments(l *ui.TextLayout, cues []cue, owners []int) []fragment {
	var out []fragment
	for i, line := range l.Lines {
		for j := 0; j < len(line.Glyphs); {
			g := line.Glyphs[j]
			if g.Cluster < 0 || g.Cluster >= len(owners) {
				return nil
			}
			word := owners[g.Cluster]
			f := fragment{layout: *l, word: word, first: g.Cluster, left: line.X + g.X, right: line.X + g.X, rtl: g.RTL}
			start := j
			for ; j < len(line.Glyphs); j++ {
				h := line.Glyphs[j]
				if h.Cluster < 0 || h.Cluster >= len(owners) || h.Runes > len(owners)-h.Cluster {
					return nil
				}
				if owners[h.Cluster] != word || h.RTL != g.RTL {
					break
				}
				if h.Runes > 1 && owners[h.Cluster+h.Runes-1] != word {
					return nil
				}
				if unicode.IsSpace(l.Runes[h.Cluster]) {
					cues[word].space += h.Advance
				} else {
					cues[word].space = 0
				}
				f.first = min(f.first, h.Cluster)
				f.left = min(f.left, line.X+h.X)
				f.right = max(f.right, line.X+h.X+h.Advance)
			}
			f.layout.Lines = slices.Clone(l.Lines[i : i+1])
			f.layout.Lines[0].Glyphs = line.Glyphs[start:j]
			out = append(out, f)
		}
	}
	slices.SortFunc(out, func(a, b fragment) int { return a.first - b.first })
	for i := range out {
		f := &out[i]
		c := &cues[f.word]
		c.width += f.right - f.left
	}
	for _, c := range cues {
		if c.width <= 0 {
			return nil
		}
	}
	return out
}

type sweepSample struct {
	file                                uint64
	raw                                 time.Duration
	anchor, cachePause                  time.Time
	rate                                float64
	tracking                            bool
	position                            time.Duration
	active, running, seeking, buffering bool
}

const extrapolationLimit = 160 * time.Millisecond

// Bound extrapolation to a little over one mpv position step. A stalled
// stream must not leave the animation running on wall time.
func (s sweepSample) at(elapsed time.Duration) (time.Duration, bool) {
	if !s.running {
		return s.position, false
	}
	return s.position + time.Duration(float64(min(s.limit(), max(elapsed, 0)))*(1+s.rate)), elapsed < s.limit()
}

// A scrolling row can have consumed more samples than the UI queue.
// Continue from its painted clock when the delayed delivery catches up.
func (s sweepSample) delivered(next sweepSample, now time.Time) sweepSample {
	if s.file == 0 || next.file != s.file || s == next || (!s.running && !s.buffering) || (!next.running && !next.buffering) {
		return next
	}
	return reconcile(s, sweepSample{file: next.file, anchor: next.anchor, position: next.raw, active: true, running: true, buffering: next.buffering, cachePause: next.cachePause}, now)
}

func (v *lyricsView) primary(k lineKey, box lineBox) ui.Element {
	cues, owners := matchWords(box.Line)
	if cues == nil {
		return ui.Text(box.Text)
	}
	l := box.shaped
	parts := fragments(l, cues, owners)
	if len(parts) == 0 {
		return ui.Text(box.Text)
	}
	hidden := v.context.WindowHidden()
	inactive := func() bool { return v.shown.Get().large != k.i || hidden.Get() }
	var sample sweepSample
	var runs []*sweepRun
	el := ui.Box().Label(box.Text).Style(s.Height(box.words)).Draw(func(p *ui.Painter, r ui.Rect) {
		if !sample.active {
			p.Text(l, r.X, r.Y, white(1))
		}
	})
	// Only the active row needs a horizontal mask.
	var ink ui.Element
	var width float32
	for _, f := range parts {
		width = max(width, f.right)
	}
	el.Children(func() {
		ink = ui.Box().Hidden(inactive).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(width), s.Height(box.words))
	})
	var at time.Duration
	var reduce, animate bool
	// One mask per visual run. A wrap or a direction change starts a new
	// coordinate space, but the cursor keeps travelling in reading order.
	var offset float32
	ink.Children(func() {
		for len(parts) > 0 {
			n := 1
			for n < len(parts) && parts[n].rtl == parts[0].rtl && parts[n].layout.Lines[0].Baseline == parts[0].layout.Lines[0].Baseline {
				n++
			}
			run := &sweepRun{parts: parts[:n], offset: offset}
			for _, f := range run.parts {
				offset += f.right - f.left
			}
			parts = parts[n:]
			runs = append(runs, run)
			run.layer = ui.Box().IgnoreInput(true).Style(
				s.Position(s.Absolute), s.Left(-sweepPad), s.Top(-sweepPad),
				s.Width(width+2*sweepPad), s.Height(box.words+2*sweepPad),
			).Mask(ui.Mask{Image: &run.mask}).Draw(func(p *ui.Painter, r ui.Rect) {
				if !sample.active || reduce {
					return
				}
				// A single visual run can reuse the entire shaped line.
				if len(runs) == 1 {
					p.Text(l, r.X+sweepPad, r.Y+sweepPad, white(1))
					return
				}
				for i := range run.parts {
					p.Text(&run.parts[i].layout, r.X+sweepPad, r.Y+sweepPad, white(1))
				}
			})
		}
	})
	repaint := func() {
		for _, run := range runs {
			run.layer.Repaint()
		}
	}

	// A fresh position supersedes any scheduled wake during a rest.
	var cancel func()
	stop := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	ui.OnCleanup(stop)
	ui.Watch(func() sweepSample {
		if inactive() {
			return sweepSample{}
		}
		return v.clock.Get()
	}, func(next, prev sweepSample) {
		now := v.context.Now()
		if !next.active {
			stop()
		}
		if !next.active || next.file != prev.file || next.seeking {
			at = 0
		}
		if next.active != prev.active {
			el.Repaint()
		}
		// An outstanding display frame consumes this sample already.
		scheduled := animate && prev.running && next.running && next.position >= prev.position && next.position-prev.position <= extrapolationLimit
		sample = sample.delivered(next, now)
		if !scheduled {
			repaint()
		}
	})
	var pending bool
	ink.Draw(func(p *ui.Painter, r ui.Rect) {
		stop()
		// Row motion can paint again before the posted request runs.
		// Use the latest settled sample without requesting another frame.
		if sample.file != 0 && (sample.running || sample.buffering) {
			if m, ok := v.page.Playback.MediaProgress(); ok && m.ID == sample.file && m.At.After(sample.anchor) && (pending || m.Buffering || sample.buffering) {
				sample = reconcile(sample, sweepSample{file: m.ID, anchor: m.At, position: m.Position, active: true, running: true, buffering: m.Buffering, cachePause: m.CachePause}, p.Now())
			}
		}
		// A cache notification can precede the most recent paint.
		if sample.buffering && sample.position < at {
			sample.position = at
		}
		var moving bool
		at, moving = sample.at(p.Now().Sub(sample.anchor))
		reduce = p.ReduceMotion()
		if reduce {
			animate = false
			for _, run := range runs {
				for i := range run.parts {
					f := &run.parts[i]
					c := cues[f.word]
					opacity := float32(upcomingInk)
					if at >= c.start {
						opacity = 1
					}
					p.Text(&f.layout, r.X, r.Y, white(opacity))
				}
			}
			return
		}
		cursor, active, wake := sweepCursor(cues, at)
		for _, run := range runs {
			run.update(cursor, width)
		}
		animate = moving && active
		if animate {
			// Yield to the normal position queue as soon as it falls behind.
			// Keep one wakeup outstanding even when the decoder advances.
			if sample.file != 0 && sample.raw > v.page.Playback.Position().Peek() {
				v.boundary.Stop()
				if !pending {
					pending = true
					v.context.Post(func() { pending = false; ink.Repaint() })
				}
				return
			}
			if sample.file != 0 || !v.due.IsZero() {
				v.boundary.Start()
			}
			p.AnimationFrame()
		} else if moving && wake > 0 && sample.delay(wake) <= sample.limit()-p.Now().Sub(sample.anchor) {
			cancel = v.context.After(sample.delay(wake), repaint)
		}
	})
	return el
}

const sweepPad = 20

type sweepRun struct {
	parts  []fragment
	offset float32
	layer  ui.Element
	mask   ui.LinearGradient
}

const (
	upcomingInk = .30
	halfFeather = timedSize * .12
)

// Share a boundary between adjacent words, including during a rest.
// Split separator space between the two sweeps so the edge never jumps.
func sweepCursor(cues []cue, at time.Duration) (float32, bool, time.Duration) {
	start := float32(-halfFeather)
	var x float32
	for i, c := range cues {
		if at < c.start {
			return start, false, c.start - at
		}
		x += c.width
		end := x - c.space/2
		if i == len(cues)-1 {
			end = x + halfFeather
		}
		if at < c.end {
			progress := float32(at-c.start) / float32(c.end-c.start)
			return start + (end-start)*progress, true, 0
		}
		start = end
	}
	return start, false, 0
}

func (run *sweepRun) update(cursor, span float32) {
	f := &run.parts[0]
	angle, origin := float32(90), f.left
	if f.rtl {
		angle, origin = 270, span-f.right
	}
	run.mask.Angle = angle
	x := origin + sweepPad + cursor - run.offset
	width := span + 2*sweepPad
	// Move one smooth edge without repainting a separate word highlight.
	if run.mask.Stops == nil {
		run.mask.Stops = make([]ui.GradientStop, 9)
		for i := range run.mask.Stops {
			u := 1 - float32(i)/8
			run.mask.Stops[i].Color = white(upcomingInk + (1-upcomingInk)*u*u*(3-2*u))
		}
	}
	for i := range run.mask.Stops {
		run.mask.Stops[i].At = (x + halfFeather*(float32(i)/4-1)) / width
	}
}
