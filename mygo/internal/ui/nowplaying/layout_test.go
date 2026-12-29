package nowplaying

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/lyrics"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// made lays out lyrics whose lines are as high as they are long: one large
// line of 44 for each ten letters, and 23 for a translation.
func made(texts ...string) *layout {
	var lines []lyrics.Line
	for _, t := range texts {
		words, translation, _ := strings.Cut(t, "|")
		lines = append(lines, lyrics.Line{Text: words, Translation: translation})
	}
	words := func(t string, _ bool) (float32, *ui.TextLayout) { return float32(len(t)/10+1) * 44, nil }
	return newLayout(lines, words, func(string, bool) float32 { return 23 }, model.LyricBoth)
}

func TestLinesNeverOverlap(t *testing.T) {
	l := made("one", "a long line that takes several|with a translation", "three|and a translation", "four")
	for large := -1; large < len(l.lines); large++ {
		for i := 1; i < len(l.lines); i++ {
			if end := l.top(i-1, large) + l.height(i-1, large); l.top(i, large) < end+lineGap-0.01 {
				t.Errorf("line %d begins at %v while %d is large, the one before ends at %v", i, l.top(i, large), large, end)
			}
		}
	}
}

// Only what is after the large line moves as it grows: what was sung stays.
func TestOneLineGrows(t *testing.T) {
	l := made("one", "a long line that takes several|with a translation", "three")
	if l.top(0, 1) != l.top(0, -1) || l.top(1, 1) != l.top(1, -1) {
		t.Error("the lines up to the large one moved")
	}
	if got, want := l.top(2, 1)-l.top(2, -1), l.lines[1].large-l.lines[1].small; max(got-want, want-got) > 0.01 {
		t.Errorf("the line after moved by %v, want %v", got, want)
	}
}

func TestLinesInView(t *testing.T) {
	var texts []string
	for i := range 200 {
		texts = append(texts, strings.Repeat("word ", i%7+1)+fmt.Sprint("|", i)[:i%2*2])
	}
	l := made(texts...)
	for _, large := range []int{-1, 0, 57, 199} {
		for from := float32(-400); from < l.lines[199].top+400; from += 93 {
			to := from + 640
			first, end := l.between(large, from, to)
			for i := range l.lines {
				shows := l.top(i, large)+l.height(i, large) >= from && l.top(i, large) <= to
				if shows != (i >= first && i < end) {
					t.Fatalf("from %v with %d large: line %d shows: %v, but got %d to %d", from, large, i, shows, first, end)
				}
			}
		}
	}
}

func TestNoLines(t *testing.T) {
	if first, end := made().between(-1, 0, 100); first != 0 || end != 0 {
		t.Errorf("got %d to %d", first, end)
	}
}

func TestBackdropFrameMatchesStationaryCover(t *testing.T) {
	for _, size := range [][2]float32{{1440, 900}, {2560, 720}, {500, 900}, {900, 900}} {
		w, h := size[0], size[1]
		x, y, side := backdropFrame(w, h)
		if x > 0 || y > 0 || x+side < w || y+side < h {
			t.Fatalf("uncovered corner at %vx%v", w, h)
		}
		// At zero rotation the original inscribed circle extends 4% past
		// the bottom-left corner, the farthest one from the pivot.
		want := 2 * 1.04 * 0.618 * math.Hypot(float64(w), float64(h))
		if math.Abs(float64(side)-want) > 0.001 || math.Abs(float64((x+side/2)/w)-0.618) > 1e-6 || math.Abs(float64((y+side/2)/h)-0.382) > 1e-6 {
			t.Fatalf("unexpected cover framing at %vx%v: %v,%v side %v", w, h, x, y, side)
		}
	}
}

func TestTimedTranslationPitch(t *testing.T) {
	line := lyrics.Line{Text: "AB", Translation: "晴", End: 2 * time.Second, Words: []model.LyricWord{{Text: "A", End: time.Second}, {Text: "B", Start: time.Second, End: 2 * time.Second}}}
	for _, tc := range []struct {
		mode  model.LyricDisplay
		pitch float32
		timed bool
	}{
		{model.LyricBoth, 301.65, true},
		{model.LyricOriginal, 255.5, true},
		{model.LyricTranslation, 78, false},
	} {
		l := newLayout([]lyrics.Line{line, line}, func(text string, timed bool) (float32, *ui.TextLayout) {
			if timed {
				return 213, nil
			}
			if text != "晴" {
				t.Fatal(text)
			}
			return 44, nil
		}, func(string, bool) float32 { return 46.15 }, tc.mode)
		if tc.timed && (l.height(0, -1) != l.height(0, 0) || l.top(1, 0) != l.top(1, 1)) {
			t.Fatal("timed focus changed row height or pitch")
		}
		if got := l.top(1, 0); got < tc.pitch-.01 || got > tc.pitch+.01 || l.lines[0].timed != tc.timed {
			t.Error(tc, got)
		}
	}
}
