package nowplaying

import (
	"sort"
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/lyrics"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

const (
	// Every line is laid out at the size that it is sung at. The others show
	// scaled down, so that no line breaks elsewhere when its turn comes.
	wordsSmall       = 0.55
	translationSmall = 0.8

	lineGap        = 34 // between the lines
	translationGap = 8  // between a line and its translation
)

// layout is where the lines of the lyrics lie under each other.
type layout struct {
	lines []lineBox
	// growth is the most that a line grows by as it is sung, and tallest the
	// height of the tallest small line.
	growth, tallest float32
	// gen tells layouts apart in the keys of their lines, which are printed
	// in the accessibility tree.
	gen      int64
	sheet    *lyrics.Line // the same slice of lyrics, before and after reflow
	standard bool
}

var layouts atomic.Int64

type lineBox struct {
	lyrics.Line
	timed        bool
	shaped       *ui.TextLayout
	top          float32 // with all lines small
	words        float32 // the height of the words alone, large
	small, large float32 // the height with the translation
}

// newLayout lays the lines out. The functions give the heights of the words
// and of a translation, both large.
func newLayout(lines []lyrics.Line, words func(string, bool) (float32, *ui.TextLayout), translation func(string, bool) float32, mode model.LyricDisplay) *layout {
	l := &layout{lines: make([]lineBox, len(lines)), gen: layouts.Add(1)}
	if len(lines) != 0 {
		l.sheet = &lines[0]
	}
	var y float32
	for i, raw := range lines {
		line := raw.Display(mode)
		cues, _ := matchWords(line)
		b := lineBox{Line: line, top: y, timed: len(cues) > 0}
		b.words, b.shaped = words(line.Text, b.timed)
		b.small, b.large = b.words*wordsSmall, b.words
		if line.Translation != "" {
			h := translation(line.Translation, b.timed)
			if b.timed {
				b.large += h
			} else {
				b.small += translationGap + h*translationSmall
				b.large += translationGap + h
			}
		}
		// Timed rows keep the same pitch even when focus changes.
		if b.timed {
			b.large += 8.5
			b.small = b.large
		}
		l.growth, l.tallest = max(l.growth, b.large-b.small), max(l.tallest, b.small)
		y += b.small + lineGap
		l.lines[i] = b
	}
	return l
}

// Keep the clock running through the transition into a timed line.
func (l *layout) needsClock(last int) bool {
	timed := func(i int) bool { return i >= 0 && i < len(l.lines) && l.lines[i].timed }
	return timed(last) || timed(last+1)
}

// top is where a line begins while the line large, or none for -1, is large.
func (l *layout) top(i, large int) float32 {
	y := l.lines[i].top
	if large >= 0 && i > large {
		y += l.lines[large].large - l.lines[large].small
	}
	return y
}

func (l *layout) height(i, large int) float32 {
	if i == large {
		return l.lines[i].large
	}
	return l.lines[i].small
}

// between are the lines from one height to another: those from first up to
// but not including end.
func (l *layout) between(large int, from, to float32) (first, end int) {
	first = sort.Search(len(l.lines), func(i int) bool { return l.top(i, large)+l.height(i, large) >= from })
	end = sort.Search(len(l.lines), func(i int) bool { return l.top(i, large) > to })
	return first, max(first, end)
}
