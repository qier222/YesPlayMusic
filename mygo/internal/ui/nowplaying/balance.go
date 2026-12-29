package nowplaying

import (
	"slices"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Native word boundaries help balance wrapped Han lyrics.
var hanTokens func(string, func(int, int))

// Core Text can leave a full cell after a CJK stop inside a run, but
// uses the narrower terminal glyph when the stop is shaped separately.
// Keep the actual space after it. Only replace single-rune clusters when
// the selected font really provides a more compact isolated form.
func compactStops(l *ui.TextLayout, shape func(string) *ui.TextLayout) *ui.TextLayout {
	if len(l.Lines) != 1 || l.Lines[0].RTL {
		return l
	}
	line := l.Lines[0]
	var removed float32
	for i, g := range line.Glyphs {
		if g.RTL {
			return l
		}
		x := g.X - removed
		if removed > 0 {
			line.Glyphs[i].X = x
		}
		if g.Runes != 1 || g.Cluster < 0 || g.Cluster >= len(l.Runes)-1 {
			continue
		}
		r := l.Runes[g.Cluster]
		if !(r >= 0x3000 && r <= 0x303f || r >= 0xff01 && r <= 0xff60) || !unicode.Is(unicode.Po, r) {
			continue
		}
		if i > 0 && line.Glyphs[i-1].Cluster == g.Cluster || i+1 < len(line.Glyphs) && line.Glyphs[i+1].Cluster == g.Cluster {
			continue
		}
		stop := shape(string(r))
		if len(stop.Lines) != 1 || len(stop.Lines[0].Glyphs) != 1 {
			continue
		}
		single := stop.Lines[0].Glyphs[0]
		if single.Advance <= 0 || single.Advance >= g.Advance || single.Runes != 1 {
			continue
		}
		if removed == 0 {
			line.Glyphs = slices.Clone(line.Glyphs)
		}
		single.X += x
		single.Y += line.Baseline - stop.Lines[0].Baseline
		single.Cluster = g.Cluster
		line.Glyphs[i] = single
		removed += g.Advance - single.Advance
	}
	if removed == 0 {
		return l
	}
	out := *l
	out.Lines = slices.Clone(l.Lines)
	line.Width -= removed
	out.Lines[0] = line
	out.Width = line.Width
	return &out
}

// Choose breaks between shaped clusters. Preserve the original rune
// coordinates so a timed span may continue on the next visual row.
func shapeTimed(c *ui.Context, text string, style s.Attr, width float32) *ui.TextLayout {
	base := c.ShapeText(text, style, width)
	shape := func(t string) *ui.TextLayout { return c.ShapeText(t, style, 1<<20) }
	if len(base.Lines) < 2 {
		return compactStops(base, shape)
	}
	if len(base.Runes) > 4096 {
		return base
	}
	full := compactStops(shape(text), shape)
	if len(full.Lines) != 1 {
		return base
	}
	advances := make([]float32, len(full.Runes))
	for _, g := range full.Lines[0].Glyphs {
		if g.RTL || g.Cluster < 0 || g.Cluster >= len(advances) {
			return base
		}
		advances[g.Cluster] += g.Advance
	}
	ends := balanced(full.Runes, advances, width)
	if len(ends) == 1 && full.Width <= width {
		return full
	}
	if len(ends) < 2 {
		return base
	}
	out := *base
	out.Lines = nil
	out.Height, out.Width = 0, 0
	start := 0
	for _, end := range ends {
		stop := end
		for stop > start && unicode.IsSpace(full.Runes[stop-1]) {
			stop--
		}
		for start < stop && unicode.IsSpace(full.Runes[start]) {
			start++
		}
		if stop > start {
			row := compactStops(shape(string(full.Runes[start:stop])), shape)
			if len(row.Lines) != 1 || row.Width > width+.5 {
				return base
			}
			line := row.Lines[0]
			line.Glyphs = slices.Clone(line.Glyphs)
			for i := range line.Glyphs {
				g := &line.Glyphs[i]
				g.Cluster += start
				g.Y += out.Height
			}
			line.Start += start
			line.End += start
			line.Y += out.Height
			line.Baseline += out.Height
			out.Lines = append(out.Lines, line)
			out.Height += line.Height
			out.Width = max(out.Width, line.Width)
		}
		start = end
	}
	if len(out.Lines) == 0 {
		return base
	}
	return &out
}

func balanced(text []rune, adv []float32, width float32) []int {
	n := len(text)
	const inf = 1e20
	costs := make([]float32, n+1)
	next := make([]int, n+1)
	joined := make([]bool, n)
	if hanTokens != nil {
		for i := 0; i < n; {
			if !unicode.Is(unicode.Han, text[i]) || text[i] > 0xffff {
				i++
				continue
			}
			j := i + 1
			for j < n && unicode.Is(unicode.Han, text[j]) && text[j] <= 0xffff {
				j++
			}
			if j-i > 1 {
				hanTokens(string(text[i:j]), func(a, b int) {
					for h := i + a + 1; h < i+b; h++ {
						joined[h] = true
					}
				})
			}
			i = j
		}
	}
	for i := n - 1; i >= 0; i-- {
		costs[i] = inf
		var used float32
		for j := i + 1; j <= n; j++ {
			used += adv[j-1]
			if used > width && j > i+1 {
				break
			}
			if j < n && (adv[j] == 0 || unicode.IsMark(text[j]) || text[j-1] == 0x200d) {
				continue
			}
			gap := 1 - used/width
			cost := gap*gap + costs[j]
			if j < n {
				left, right := text[j-1], text[j]
				switch {
				case unicode.Is(unicode.Pe, right) || unicode.Is(unicode.Pf, right) || unicode.Is(unicode.Po, right) || unicode.Is(unicode.Ps, left):
					cost += 8
				case unicode.IsPunct(left):
					cost -= .36
				case unicode.IsSpace(left):
					cost -= .16
				case unicode.IsSpace(right):
					cost += .1
				case joined[j]:
					cost += .8
				case unicode.In(right, unicode.Han, unicode.Hiragana, unicode.Katakana) || unicode.Is(unicode.Han, left):
					cost += .0225
				default:
					// Only split an unbroken word as a last resort. Fill
					// its first fragment before balancing the remainder.
					cost += 10 + 4*gap
				}
			}
			if cost < costs[i] {
				next[i] = j
				costs[i] = cost
			}
		}
	}
	var ends []int
	for i := 0; i < n; {
		if next[i] <= i {
			return nil
		}
		i = next[i]
		ends = append(ends, i)
	}
	return ends
}
