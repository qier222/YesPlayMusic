package model

import (
	"cmp"
	"encoding/xml"
	"io"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const MaxLyricsBytes = 256 << 10
const MaxLyricsLines = 2048

// ParseProviderLyrics accepts explicitly tagged, bounded text. Unknown and
// malformed formats are misses, never instructions to try more providers.
func ParseProviderLyrics(format, text, translation string) *Lyrics {
	if len(text)+len(translation) > MaxLyricsBytes || !utf8.ValidString(text) || strings.TrimSpace(text) == "" || strings.Count(text, "\n") > MaxLyricsLines {
		return nil
	}
	text = strings.TrimPrefix(text, "\ufeff")
	var l *Lyrics
	switch strings.ToLower(format) {
	case "text", "plain":
		l = &Lyrics{Untimed: true}
		for _, s := range strings.Split(text, "\n") {
			if s = strings.TrimSpace(s); s != "" {
				l.Lines = append(l.Lines, LyricLine{Text: s})
			}
		}
	case "lrc", "elrc":
		// LRC supports repeated line stamps; bound expanded work, not just input.
		for _, part := range []string{text, translation} {
			if strings.Count(part, "[") > MaxLyricsLines || strings.Count(part, "\n") > MaxLyricsLines {
				return nil
			}
			for _, row := range strings.Split(part, "\n") {
				if len(row) > 8192 || strings.Count(row, "[") > 8 {
					return nil
				}
			}
		}
		l = ParseLyrics(text, translation)
	case "yrc", "qrc":
		l = karaoke(text, strings.EqualFold(format, "qrc"))
	case "ttml":
		l = timedXML(text)
	default:
		return nil
	}
	if l != nil && len(l.Lines) <= MaxLyricsLines {
		for _, line := range l.Lines {
			if strings.TrimSpace(line.Text) != "" {
				return l
			}
		}
	}
	return nil
}

var karaokeLine = regexp.MustCompile("^\\[(\\d{1,9}),(\\d{1,9})\\]")
var karaokeWord = regexp.MustCompile("\\((\\d{1,9}),(\\d{1,9})(?:,\\d+)?\\)")

func millis(s string) time.Duration {
	n, _ := strconv.ParseInt(s, 10, 64)
	return time.Duration(n) * time.Millisecond
}
func karaoke(text string, suffix bool) *Lyrics {
	l := &Lyrics{}
	for _, row := range strings.Split(text, "\n") {
		row = strings.TrimSpace(row)
		m := karaokeLine.FindStringSubmatch(row)
		if m == nil {
			if row != "" && !strings.HasPrefix(row, "[") {
				return nil
			}
			continue
		}
		start := millis(m[1])
		line := LyricLine{Start: start, End: start + millis(m[2])}
		body := row[len(m[0]):]
		marks := karaokeWord.FindAllStringSubmatchIndex(body, 1025)
		if len(marks) == 0 || len(marks) > 1024 {
			return nil
		}
		var whole strings.Builder
		prev := 0
		for i, v := range marks {
			var word string
			if suffix {
				word = body[prev:v[0]]
			} else {
				if i == 0 && v[0] != 0 {
					return nil
				}
				end := len(body)
				if i+1 < len(marks) {
					end = marks[i+1][0]
				}
				word = body[v[1]:end]
			}
			at := millis(body[v[2]:v[3]])
			if at < line.Start || i > 0 && at < line.Words[i-1].Start {
				return nil
			}
			line.Words = append(line.Words, LyricWord{Start: at, End: at + millis(body[v[4]:v[5]]), Text: word})
			whole.WriteString(word)
			prev = v[1]
		}
		if suffix && prev != len(body) {
			return nil
		}
		line.Text = whole.String()
		l.Lines = append(l.Lines, line)
	}
	slices.SortStableFunc(l.Lines, func(a, b LyricLine) int { return cmp.Compare(a.Start, b.Start) })
	return l
}

// A deliberately small TTML media-time profile: clock times and h/m/s/ms
// offsets, nested relative timing, line and span intervals. No frame/tick
// clocks, external resources, document types or styling.
func clock(s string) (time.Duration, bool) {
	seconds := 0.0
	if strings.Contains(s, ":") {
		p := strings.Split(s, ":")
		if len(p) != 3 {
			return 0, false
		}
		for i, x := range p {
			v, e := strconv.ParseFloat(x, 64)
			if e != nil || v < 0 || i > 0 && v >= 60 || i < 2 && v != math.Trunc(v) {
				return 0, false
			}
			seconds = seconds*60 + v
		}
	} else {
		unit := ""
		for _, u := range []string{"ms", "s", "m", "h"} {
			if strings.HasSuffix(s, u) {
				unit = u
				break
			}
		}
		if unit == "" {
			return 0, false
		}
		n, e := strconv.ParseFloat(strings.TrimSuffix(s, unit), 64)
		if e != nil {
			return 0, false
		}
		seconds = n * map[string]float64{"ms": .001, "s": 1, "m": 60, "h": 3600}[unit]
	}
	if math.IsNaN(seconds) || math.IsInf(seconds, 0) || seconds < 0 || seconds > 7*24*3600 {
		return 0, false
	}
	return time.Duration(math.Round(seconds * float64(time.Second))), true
}
func timedXML(text string) *Lyrics {
	type frame struct {
		name       string
		start, end time.Duration
		timed      bool
		word       int
	}
	var stack []frame
	var line *LyricLine
	var paragraph strings.Builder
	d := xml.NewDecoder(strings.NewReader(text))
	out := &Lyrics{}
	root := false
	for {
		tok, e := d.Token()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil
		}
		switch v := tok.(type) {
		case xml.Directive:
			return nil
		case xml.StartElement:
			if len(stack) >= 32 {
				return nil
			}
			f := frame{name: v.Name.Local, word: -1}
			if len(stack) == 0 {
				if root || f.name != "tt" {
					return nil
				}
				root = true
			}
			parent := time.Duration(0)
			if len(stack) > 0 {
				p := stack[len(stack)-1]
				parent = p.start
				f.start = parent
				f.end = p.end
				f.word = p.word
				f.timed = p.timed
			}
			var dur time.Duration
			hasDur := false
			explicit := false
			for _, a := range v.Attr {
				switch a.Name.Local {
				case "timeContainer":
					if a.Value != "par" {
						return nil
					}
				case "timeBase":
					if a.Value != "media" {
						return nil
					}
				case "begin", "end", "dur":
					t, ok := clock(a.Value)
					if !ok {
						return nil
					}
					switch a.Name.Local {
					case "begin":
						f.start = parent + t
						f.timed = true
						explicit = true
					case "end":
						f.end = parent + t
					case "dur":
						dur = t
						hasDur = true
					}
				}
			}
			if hasDur {
				f.end = f.start + dur
			}
			if f.end != 0 && f.end < f.start {
				return nil
			}
			switch f.name {
			case "p":
				if line != nil || len(out.Lines) >= MaxLyricsLines {
					return nil
				}
				line = &LyricLine{Start: f.start, End: f.end}
				paragraph.Reset()
			case "span":
				if line != nil && explicit {
					if len(line.Words) >= 1024 {
						return nil
					}
					f.word = len(line.Words)
					line.Words = append(line.Words, LyricWord{Start: f.start, End: f.end})
					if len(line.Words) == 1 && !stack[len(stack)-1].timed {
						line.Start = f.start
					}
				}
			case "br":
				if line != nil {
					paragraph.WriteByte('\n')
				}
			}
			stack = append(stack, f)
		case xml.CharData:
			if line != nil {
				paragraph.Write(v)
				w := stack[len(stack)-1].word
				if w >= 0 {
					if len(line.Words[w].Text)+len(v) > 8192 {
						return nil
					}
					line.Words[w].Text += string(v)
				}
			}
		case xml.EndElement:
			f := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if f.name == "p" {
				if !f.timed && len(line.Words) == 0 {
					return nil
				}
				line.Text = strings.TrimSpace(paragraph.String())
				out.Lines = append(out.Lines, *line)
				line = nil
			}
		}
	}
	slices.SortStableFunc(out.Lines, func(a, b LyricLine) int { return cmp.Compare(a.Start, b.Start) })
	return out
}
