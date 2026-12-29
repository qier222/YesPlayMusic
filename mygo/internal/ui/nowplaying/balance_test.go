package nowplaying

import (
	"testing"
	"time"
	"unicode"

	"github.com/egoist/mygo/ui"
)

func TestBalancedBreaks(t *testing.T) {
	for _, tc := range []struct {
		text  string
		width int
	}{
		{"雨后， Cafe\u0301 远方。", 6},
		{"Uncharacteristically", 6},
		{"晴（风）和日丽。", 5},
		{"A\u0301B\u0301C\u0301D\u0301", 2},
	} {
		rs := []rune(tc.text)
		adv := make([]float32, len(rs))
		for i, r := range rs {
			if !unicode.IsMark(r) {
				adv[i] = 1
			}
		}
		start := 0
		for _, end := range balanced(rs, adv, float32(tc.width)) {
			var width float32
			for _, a := range adv[start:end] {
				width += a
			}
			if width > float32(tc.width) || width == 0 || unicode.IsMark(rs[start]) || unicode.IsPunct(rs[start]) || rs[end-1] == '（' {
				t.Errorf("%q: bad row %q", tc.text, string(rs[start:end]))
			}
			start = end
		}
		if start != len(rs) {
			t.Errorf("%q stopped at %d", tc.text, start)
		}
	}
}

func TestOversizedWordFillsFirstRow(t *testing.T) {
	ends := balanced([]rune("abcdefghi"), []float32{1, 1, 1, 1, 1, 1, 1, 1, 1}, 6)
	if len(ends) != 2 || ends[0] != 6 || ends[1] != 9 {
		t.Fatal(ends)
	}
}

func TestSweepSharesSeparator(t *testing.T) {
	cues := []cue{{end: time.Second, width: 100, space: 10}, {start: time.Second, end: 2 * time.Second, width: 80}}
	if x, _, _ := sweepCursor(cues, time.Second/2); x != (95-halfFeather)/2 {
		t.Fatal(x)
	}
	if x, _, _ := sweepCursor(cues, time.Second); x != 95 {
		t.Fatal(x)
	}
}

func TestTimedStopMetrics(t *testing.T) {
	var c *ui.Context
	w := ui.NewTester(func() { c = ui.Current(); ui.Box() }, 760, 600)
	defer w.Close()
	style := timedStyle(false)
	shape := func(s string) *ui.TextLayout { return c.ShapeText(s, style, 1<<20) }
	for _, stop := range []string{"，", "。", "！", "？", "：", "；", "、"} {
		text := "云" + stop + " Cafe\u0301"
		raw := shape(text)
		if len(raw.Lines) != 1 || len(raw.Lines[0].Glyphs) < 4 {
			t.Fatal(text)
		}
		glyphs := raw.Lines[0].Glyphs
		original := glyphs[1]
		shift := max(float32(0), original.Advance-shape(stop).Lines[0].Glyphs[0].Advance)
		got := shapeTimed(c, text, style, 640)
		if string(got.Runes) != text || raw.Lines[0].Glyphs[1] != original || len(got.Lines) != 1 {
			t.Fatal("changed source", text)
		}
		for i, g := range got.Lines[0].Glyphs {
			if g.Cluster != glyphs[i].Cluster || g.Runes != glyphs[i].Runes {
				t.Fatal("cluster", text, i)
			}
			if g.Cluster > 1 && (g.X != glyphs[i].X-shift || g.Advance != glyphs[i].Advance) {
				t.Fatal("spacing", text, i, g.X, glyphs[i].X, shift)
			}
		}
		if shift > 1 {
			fit := shapeTimed(c, text, style, raw.Width-shift/2)
			if len(fit.Lines) != 1 || fit.Width != raw.Width-shift {
				t.Fatal("wrapped at unadjusted width", text, fit.Width, raw.Width-shift)
			}
		}
	}
	for _, s := range []string{"A, B!", "Cafe\u0301", "A B", "天。"} {
		l := shape(s)
		if compactStops(l, shape) != l {
			t.Fatal("unnecessary reflow", s)
		}
	}
}
