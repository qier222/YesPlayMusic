package playback

import (
	"math"
	"testing"
	"time"
)

func TestSleepFadesAndPauses(t *testing.T) {
	b := playing(t, "ab", 0)
	now := time.Unix(1000, 0)
	b.sleep.now = func() time.Time { return now }
	b.SleepAfter(time.Minute)
	after := func(d time.Duration, fade float64) {
		t.Helper()
		now = time.Unix(1000, 0).Add(d)
		b.sleepOn()
		if math.Abs(b.engine.fade-fade) > 1e-9 {
			t.Errorf("after %v it plays at %v, want %v", d, b.engine.fade, fade)
		}
	}
	after(39*time.Second, 1)
	after(50*time.Second, 0.25)
	after(55*time.Second, 0.0625)
	b.want("a", true)
	after(time.Minute, 1)
	b.want("a", false, "paused true")
	if b.Sleep().Peek() != (Sleep{}) {
		t.Error("the timer is still set")
	}
	b.sleepOn() // a step that was on its way
	b.want("a", false)
}

func TestSleepIsCanceledWhileItFades(t *testing.T) {
	b := playing(t, "ab", 0)
	b.SleepAfter(10 * time.Second)
	if b.engine.fade > 0.26 {
		t.Errorf("does not fade: %v", b.engine.fade)
	}
	b.CancelSleep()
	if b.engine.fade != 1 {
		t.Errorf("stays at %v", b.engine.fade)
	}
}

func TestSleepAfterTheSong(t *testing.T) {
	b := playing(t, "ab", 0)
	b.SleepAfter(time.Hour)
	b.SleepAfterSong()
	if s := b.Sleep().Peek(); !s.AfterSong || !s.At.IsZero() {
		t.Errorf("set to %+v", s)
	}
	b.end()
	b.want("b", false, "stop")
	if b.Sleep().Peek().AfterSong {
		t.Error("the timer is still set")
	}
	b.Toggle()
	b.want("b", true, "load b")
}
