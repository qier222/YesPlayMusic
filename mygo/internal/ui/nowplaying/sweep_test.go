package nowplaying

import (
	"slices"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/lyrics"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

func TestMatchWords(t *testing.T) {
	line := lyrics.Line{Text: "晴\n River", End: 3 * time.Second, Words: []model.LyricWord{{Text: "晴 "}, {Text: "River", Start: time.Second}}}
	cues, owners := matchWords(line)
	if len(cues) != 2 || cues[0].end != time.Second || cues[1].end != line.End || !slices.Equal(owners, []int{0, 0, 0, 1, 1, 1, 1, 1}) {
		t.Fatal(cues, owners)
	}
	if line.Words[0].End != 0 {
		t.Fatal("changed source")
	}
	for _, change := range []func(*lyrics.Line){
		func(l *lyrics.Line) { l.Untimed = true },
		func(l *lyrics.Line) { l.End = 0 },
		func(l *lyrics.Line) { l.Text = "other" },
		func(l *lyrics.Line) { l.Words[0].End = 2 * time.Second },
		func(l *lyrics.Line) { l.Words[1].Start = 0 },
		func(l *lyrics.Line) { l.Words[1].End = 4 * time.Second },
		func(l *lyrics.Line) { l.Words = nil },
		func(l *lyrics.Line) { l.Words = []model.LyricWord{{Text: l.Text}} },
	} {
		bad := line
		bad.Words = slices.Clone(line.Words)
		change(&bad)
		if got, _ := matchWords(bad); got != nil {
			t.Errorf("accepted %+v", bad)
		}
	}
}

func TestSweepStopsBetweenSamples(t *testing.T) {
	s := sweepSample{position: time.Second, running: true}
	if at, moving := s.at(50 * time.Millisecond); !moving || at != 1050*time.Millisecond {
		t.Fatal(at, moving)
	}
	if at, moving := s.at(time.Minute); moving || at != 1160*time.Millisecond {
		t.Fatal(at, moving)
	}
	s.running = false
	if at, moving := s.at(time.Minute); moving || at != time.Second {
		t.Fatal(at, moving)
	}
}

func TestSweepKeepsSungInkAcrossWordsAndRests(t *testing.T) {
	ms := time.Millisecond
	cues := []cue{{start: 100 * ms, end: 400 * ms, width: 50}, {start: 400 * ms, end: 1600 * ms, width: 130, space: 10}, {start: 1800 * ms, end: 2100 * ms, width: 50}}
	for _, rtl := range []bool{false, true} {
		r := sweepRun{offset: 50, parts: []fragment{{left: 10, right: 220, rtl: rtl}}}
		prev := float32(-halfFeather)
		for i := 0; i <= 2200; i++ {
			x, active, wake := sweepCursor(cues, time.Duration(i)*ms)
			if x < prev || x-prev > .25 {
				t.Fatalf("cursor jumped at %d ms: %v to %v", i, prev, x)
			}
			if i == 400 && x != 50 || i >= 1600 && i <= 1800 && x != 175 || i >= 2100 && x != 230+halfFeather {
				t.Fatal(i, x)
			}
			if i == 1600 && (active || wake != 200*ms) {
				t.Fatal(active, wake)
			}
			r.update(x, 230)
			g := r.mask
			if (g.Angle == 270) != rtl || g.Stops[0].Color.A != 255 || g.Stops[len(g.Stops)-1].Color.A != white(.30).A {
				t.Fatal(g)
			}
			for j := 1; j < len(g.Stops); j++ {
				a, b := g.Stops[j-1], g.Stops[j]
				if b.At <= a.At || b.Color.A > a.Color.A {
					t.Fatal("second highlight", g)
				}
			}
			prev = x
		}
	}
	if rowDelay(4, 4) != 50*ms || rowDelay(9, 4) != 250*ms {
		t.Fatal("unexpected cascade")
	}
}

func TestSweepDeliveryAfterRowMotion(t *testing.T) {
	ms := time.Millisecond
	now := time.Unix(1000, 0)
	painted := sweepSample{file: 1, active: true, running: true, anchor: now, position: 15751 * ms, raw: 15760 * ms, tracking: true}
	queued := painted
	queued.position = queued.raw
	if got := painted.delivered(queued, now.Add(63*ms)); got != painted {
		t.Fatal("duplicate delivery moved the mask", got)
	}
	queued.anchor = now.Add(127 * ms)
	queued.raw += 127 * ms
	queued.position = queued.raw
	got := painted.delivered(queued, queued.anchor)
	if got.position != painted.position+127*ms {
		t.Fatal("later delivery lost the painted correction", got)
	}
	for _, reset := range []sweepSample{{}, {file: 1, active: true, position: 2 * time.Second, seeking: true}, {file: 1, active: true, position: 3 * time.Second}, {file: 2, active: true, running: true, anchor: now}} {
		if got := painted.delivered(reset, now); got != reset {
			t.Fatal("ignored reset", got)
		}
	}
}
