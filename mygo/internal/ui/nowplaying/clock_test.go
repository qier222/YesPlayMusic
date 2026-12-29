package nowplaying

import (
	"testing"
	"time"
)

func TestRollingClockAcrossBatchedReports(t *testing.T) {
	ms := time.Millisecond
	now := time.Unix(0, 0)
	sample := func(at int) sweepSample {
		return sweepSample{position: time.Duration(at) * ms, active: true, running: true}
	}
	old := reconcile(sweepSample{}, sample(1000), now)
	for _, pair := range [][2]int{{107, 1107}, {252, 1213}, {0, 1320}, {52, 1420}, {110, 1529}} {
		dt := time.Duration(pair[0]) * ms
		want, _ := old.at(dt)
		now = now.Add(dt)
		next := reconcile(old, sample(pair[1]), now)
		if next.position != want || next.rate < -.04 || next.rate > .06 {
			t.Fatal(pair, next, want)
		}
		old = next
	}
	end, moving := old.at(time.Second)
	if moving || end > old.position+340*ms {
		t.Fatal("ran on without media", end)
	}
	if later, _ := old.at(time.Minute); later != end {
		t.Fatal("buffering moved", later, end)
	}
}
func TestLyricClockReanchors(t *testing.T) {
	now := time.Unix(0, 0)
	s := sweepSample{active: true, running: true, position: time.Second, raw: time.Second, anchor: now}
	paused := reconcile(s, sweepSample{active: true, position: s.position}, now.Add(50*time.Millisecond))
	resumed := reconcile(paused, s, now.Add(time.Hour))
	if at, _ := paused.at(time.Hour); at != 1050*time.Millisecond || resumed.position != at {
		t.Fatal(paused, resumed)
	}
	for _, to := range []time.Duration{900 * time.Millisecond, 1100 * time.Millisecond, 8 * time.Second} {
		drag := reconcile(s, sweepSample{position: to, active: true, seeking: true}, now.Add(40*time.Millisecond))
		if at, m := drag.at(time.Second); m || at != to {
			t.Fatal(drag)
		}
		next := reconcile(drag, sweepSample{position: to, active: true, running: true}, now.Add(time.Second))
		if next.position != to || next.rate != 0 {
			t.Fatal(next)
		}
	}
}

func TestPositionBatchSlack(t *testing.T) {
	now := time.Unix(0, 0)
	s := sweepSample{position: time.Second, raw: time.Second, anchor: now, running: true, active: true}
	for _, dt := range []time.Duration{103 * time.Millisecond, 312 * time.Millisecond, 50 * time.Microsecond, 75 * time.Microsecond, 105 * time.Millisecond} {
		at, moving := s.at(dt)
		if !moving {
			t.Fatalf("stalled after %v at %v", dt, at)
		}
		now = now.Add(dt)
		s = reconcile(s, sweepSample{position: s.raw + 105*time.Millisecond, running: true, active: true}, now)
		if s.position != at {
			t.Fatalf("jump at %v: %v to %v", dt, at, s.position)
		}
	}
}

// The engine restarts at 168 ms. The first 113 ms position is produced at
// 282 ms but the UI queue only drains at 552 ms.
func TestSweepUsesMediaTimeBeforeQueuedDelivery(t *testing.T) {
	start := time.Unix(1000, 0)
	ms := time.Millisecond
	var s sweepSample
	for _, pair := range [][2]int{{168, 0}, {282, 113}, {405, 237}, {529, 359}, {655, 483}} {
		report := start.Add(time.Duration(pair[0]) * ms)
		now := report.Add(7 * ms)
		next := sweepSample{active: true, running: true, position: time.Duration(pair[1]) * ms, anchor: report}
		s = reconcile(s, next, now)
		at, moving := s.at(now.Sub(s.anchor))
		want := now.Sub(start) - 168*ms
		if !moving || at < want-3*ms || at > want+3*ms {
			t.Fatalf("report %v got %v want %v", pair, at, want)
		}
	}
	// A queued position must not reset the clock or renew its lease.
	stale := sweepSample{active: true, running: true, position: 113 * ms, anchor: start.Add(282 * ms)}
	if got := reconcile(s, stale, start.Add(710*ms)); got != s {
		t.Fatal("late delivery", got)
	}
	if _, moving := s.at(321 * ms); moving {
		t.Fatal("buffering")
	}
}

func TestSweepLongNoteAcrossQueuedBatches(t *testing.T) {
	start := time.Unix(1000, 0)
	ms := time.Millisecond
	var s sweepSample
	var last time.Duration
	for frame := 0; frame < 150; frame++ {
		dt := time.Duration(frame) * 8 * ms
		report := dt / (127 * ms) * (127 * ms)
		now := start.Add(dt)
		s = reconcile(s, sweepSample{file: 9, active: true, running: true, position: time.Second + report, anchor: start.Add(report)}, now)
		at, moving := s.at(now.Sub(s.anchor))
		if !moving || frame > 0 && at-last != 8*ms {
			t.Fatal(frame, at, last)
		}
		last = at
	}
	next := reconcile(s, sweepSample{file: 10, active: true, running: true, anchor: start.Add(1200 * ms)}, start.Add(1200*ms))
	if next.position != 0 {
		t.Fatal("new song", next)
	}
}

func TestSweepWaitsForRestartAndFreezesOnPause(t *testing.T) {
	now := time.Unix(900, 0)
	ms := time.Millisecond
	playing := sweepSample{active: true, running: true, file: 4}
	pending := reconcile(sweepSample{}, playing, now)
	if at, moving := pending.at(time.Second); at != 0 || moving {
		t.Fatal("device opening", at)
	}
	playing.anchor = now.Add(150 * ms)
	s := reconcile(pending, playing, now.Add(156*ms))
	if at, moving := s.at(6 * ms); !moving || at != 6*ms {
		t.Fatal("restart", at)
	}
	pause := playing
	pause.running = false
	held := reconcile(s, pause, now.Add(230*ms))
	resumed := reconcile(held, playing, now.Add(time.Hour))
	if at, moving := held.at(time.Hour); moving || at != 80*ms || resumed.position != at || resumed.anchor != now.Add(time.Hour) {
		t.Fatal(held, resumed)
	}
}

func TestSweepCacheHoldAndFreshRestart(t *testing.T) {
	start := time.Unix(1000, 0)
	ms := time.Millisecond
	s := sweepSample{file: 1, active: true, running: true, tracking: true, anchor: start, position: 4289 * ms, raw: 4289 * ms}
	hold := sweepSample{file: 1, active: true, running: true, buffering: true, anchor: start.Add(45 * ms), position: s.raw}
	held := reconcile(s, hold, start.Add(280*ms))
	if at, moving := held.at(4 * time.Second); moving || at != 4334*ms {
		t.Fatal("delayed cache pause", at, moving)
	}
	hold.anchor = start.Add(170 * ms)
	hold.position = 4352 * ms
	if got := reconcile(held, hold, hold.anchor); got.position != held.position || got.running {
		t.Fatal("draining audio", got)
	}
	for _, raw := range []time.Duration{4320 * ms, 4450 * ms} {
		resumed := sweepSample{file: 1, active: true, running: true, anchor: start.Add(4 * time.Second), position: raw}
		got := reconcile(held, resumed, resumed.anchor)
		if got.position != max(raw, held.position) || !got.running || got.buffering {
			t.Fatal(got)
		}
	}
	for _, reset := range []sweepSample{{}, {active: true, position: time.Second, seeking: true}, {active: true, file: 2, running: true, anchor: start.Add(time.Second)}} {
		if got := held.delivered(reset, start); got != reset {
			t.Fatal("held across reset", got)
		}
	}
	if got := reconcile(s, sweepSample{active: true, file: 1, running: false, position: s.raw}, start.Add(60*ms)); got.running || got.buffering {
		t.Fatal("user pause", got)
	}
}

func TestSweepCacheDuringQueuedRowPaint(t *testing.T) {
	ms := time.Millisecond
	start := time.Unix(1000, 0)
	s := sweepSample{file: 7, active: true, running: true, tracking: true, anchor: start, position: 4289 * ms, raw: 4289 * ms}
	// The row sampled the decoder before the delayed clock watcher ran.
	held := reconcile(s, sweepSample{file: 7, active: true, running: true, buffering: true, anchor: start.Add(33 * ms), position: s.raw}, start.Add(40*ms))
	late := held
	late.position = 4556 * ms
	if got := held.delivered(late, start.Add(270*ms)); got.position != 4322*ms || !got.buffering || got.running {
		t.Fatal("late cache report", got)
	}
	restored := sweepSample{file: 7, active: true, running: true, anchor: start.Add(3600 * ms), position: 4609 * ms, raw: 4438 * ms}
	if got := held.delivered(restored, restored.anchor); got.position != restored.raw || got.buffering || !got.running {
		t.Fatal("refill kept stale prediction", got)
	}
}

func TestSweepRowChangeAfterMissedCachePause(t *testing.T) {
	ms := time.Millisecond
	start := time.Unix(1000, 0)
	old := sweepSample{file: 3, active: true, running: true, anchor: start, position: 4289 * ms, raw: 4289 * ms, tracking: true}
	// The cache pause and refill both happened before the UI ran again.
	next := sweepSample{file: 3, active: true, running: true, anchor: start.Add(3600 * ms), position: 4428 * ms, cachePause: start.Add(33 * ms)}
	s := reconcile(old, next, next.anchor)
	if s.position != next.position {
		t.Fatal("pre-buffer extrapolation survived", s)
	}
	for i := 1; i <= 11; i++ {
		next.anchor = next.anchor.Add(125 * ms)
		next.position += 125 * ms
		s = reconcile(s, next, next.anchor)
		if s.position != next.position || !s.tracking {
			t.Fatal(i, s)
		}
	}
}
