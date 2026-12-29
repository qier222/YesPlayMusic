package nowplaying

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/lyrics"
)

// Keep one media clock across row changes. Position events can be batched
// or delayed on the UI thread. Repaying a small error over several frames
// avoids reversing the mask or jumping straight to the next sample.
func reconcile(old, next sweepSample, now time.Time) sweepSample {
	if next.file != 0 && next.anchor.IsZero() && next.running {
		// No settled sample for this load yet. Do not spend the initial
		// extrapolation budget while the audio device is still opening.
		next.running = false
		next.raw = next.position
		return next
	}
	// Cache pause is timestamped by the decoder. Freeze once, even when
	// draining audio still produces a final position. Re-anchor at the
	// first fresh position after refill without reversing the mask.
	if next.buffering && next.running {
		next.raw = next.position
		next.running = false
		if old.file == next.file && old.active && !old.seeking {
			at := next.cachePause
			if at.IsZero() {
				at = next.anchor
			}
			next.position, _ = old.at(at.Sub(old.anchor))
		}
		return next
	}
	// A scrolling row may have seen the hold while the shared clock
	// missed it. Keep the last pause boundary on subsequent samples so
	// that a row change cannot restore the pre-refill extrapolation.
	if next.running && old.file == next.file && !next.seeking && (old.buffering || next.cachePause.After(old.anchor)) {
		next.raw = next.position
		held, _ := old.at(next.cachePause.Sub(old.anchor))
		next.position = max(held, next.position)
		return next
	}
	// A pause freezes the displayed position. On resume an old sample
	// must not count the paused interval as time spent playing.
	stale := old.file == next.file && !next.anchor.After(old.anchor)
	resume := !old.running && stale
	if next.anchor.IsZero() || !next.running || resume {
		next.anchor = now
	} else if stale {
		return old
	}
	next.raw = next.position
	if old.file != next.file || !old.active || !next.active || old.seeking || next.seeking {
		return next
	}
	elapsed := next.anchor.Sub(old.anchor)
	predicted, _ := old.at(elapsed)
	if old.raw == next.raw || next.file != 0 && (!next.running || resume) {
		next.position = predicted
		return next
	}
	delta := next.raw - predicted
	if old.running && next.running && next.raw > old.raw && delta < extrapolationLimit && delta > -trackingLimit && (elapsed <= old.limit() || delta < 0) {
		next.position = predicted
		// Late reports are often followed immediately by a newer one.
		next.rate = min(.06, max(-.04, float64(delta)/float64(time.Second)))
		next.tracking = true
	}
	return next
}

// A main-thread delivery can contain two or three 100 ms position
// reports. Never run beyond that window without fresh media evidence.
const trackingLimit = 320 * time.Millisecond

func (s sweepSample) limit() time.Duration {
	if s.tracking {
		return trackingLimit
	}
	return extrapolationLimit
}

func (s sweepSample) delay(d time.Duration) time.Duration {
	return time.Duration(float64(d) / (1 + s.rate))
}

// Schedule only the next timed boundary, even while no word is moving.
// Ordinary line lyrics continue to use player positions directly.
func (v *lyricsView) followClock() {
	player := v.page.Playback
	clock := ui.NewSignal(sweepSample{})
	place := ui.NewSignal(lyrics.Place{Last: -1})
	v.clock, v.place = clock, place
	// A host timer may be delivered after several frames. While the
	// current row is already animating, check the same deadline before
	// painting. Keep the timer as the sole wakeup for a resting row.
	var advance func()
	// Read the decoder only on timed animation frames. While starting, wait
	// for PLAYBACK_RESTART instead of advancing from the Play command.
	fresh := ui.NewSignal(time.Time{})
	var waiting time.Time
	var live bool
	v.boundary = ui.OnFrame(func(f ui.Frame) bool {
		if live {
			if m, ok := player.MediaProgress(); ok && m.At.After(clock.Peek().anchor) {
				fresh.Set(m.At)
			}
		}
		if v.due.IsZero() {
			s := clock.Peek()
			return live && (f.Now.Before(waiting) || s.running && f.Now.Sub(s.anchor) < s.limit())
		}
		if f.Now.Before(v.due) {
			return true
		}
		advance()
		return false
	})
	v.boundary.Stop()
	type observation struct {
		sample sweepSample
		layout *layout
	}
	ui.Watch(func() observation {
		seek := player.Seeking().Get()
		s := sweepSample{position: player.Position().Get(), active: !v.context.WindowHidden().Get(), running: player.Playing().Get() && !seek, seeking: seek}
		l := v.layout.Get()
		if s.active && !seek {
			i := lyrics.At(v.page.Lyrics.Lines().Get(), s.position).Last
			if l.needsClock(i) {
				fresh.Get()
				if m, ok := player.MediaProgress(); ok {
					s.file = m.ID
					s.anchor = m.At
					if !m.At.IsZero() && s.running {
						s.position = m.Position
						s.buffering = m.Buffering
						s.cachePause = m.CachePause
					}
				}
			}
		}
		return observation{s, l}
	}, func(n, prev observation) {
		now := v.context.Now()
		old := clock.Peek()
		if n.layout != prev.layout {
			old = sweepSample{}
		}
		live = n.sample.file != 0 && n.sample.running
		waiting = time.Time{}
		s := reconcile(old, n.sample, now)
		if live && s.anchor.IsZero() {
			waiting = now.Add(trackingLimit)
		}
		clock.Set(s)
		lines := v.page.Lyrics.Lines().Peek()
		var cancel func()
		ui.OnCleanup(func() {
			v.boundary.Stop()
			v.due = time.Time{}
			advance = nil
			if cancel != nil {
				cancel()
			}
		})
		var update func()
		update = func() {
			elapsed := v.context.Now().Sub(s.anchor)
			at, moving := s.at(elapsed)
			pos := lyrics.At(lines, at)
			if !s.active || !n.layout.needsClock(pos.Last) {
				place.Set(lyrics.At(lines, s.raw))
				return
			}
			place.Set(pos)
			if !moving {
				return
			}
			var boundary time.Duration
			if i := pos.Last + 1; i < len(lines) {
				boundary = lines[i].Start
			}
			if pos.Singing && lines[pos.Last].End > at && (boundary == 0 || lines[pos.Last].End < boundary) {
				boundary = lines[pos.Last].End
			}
			if boundary > at {
				wait := max(time.Millisecond, s.delay(boundary-at))
				if elapsed+wait <= s.limit() {
					v.due = s.anchor.Add(elapsed + wait)
					advance = func() {
						cancel()
						v.due = time.Time{}
						update()
					}
					cancel = v.context.After(wait, func() {
						v.due = time.Time{}
						update()
					})
				}
			}
		}
		update()
		if !waiting.IsZero() {
			v.boundary.Start()
		}
	})
}
