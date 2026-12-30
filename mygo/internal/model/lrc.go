package model

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// translationSlack is how far apart in time a line and its translation may be
// in two files.
const translationSlack = 100 * time.Millisecond

var (
	lineStamp  = regexp.MustCompile(`^\s*\[(\d{1,3}):(\d{1,2})(?:[.:](\d{1,3}))?\]`)
	wordStamp  = regexp.MustCompile(`<(\d{1,3}):(\d{1,2})(?:[.:](\d{1,3}))?>`)
	lrcOffset  = regexp.MustCompile(`(?i)^\s*\[offset:\s*([+-]?\d+)\s*\]`)
	lineBreaks = regexp.MustCompile(`\r?\n`)
)

// ParseLyrics reads lyrics in the LRC format. The translation may come apart,
// or as a second line at the same time as the first.
func ParseLyrics(lrc, translation string) *Lyrics {
	lines := parseLRC(lrc)
	var translated []LyricLine
	if translation != "" {
		translated = parseLRC(translation)
		translated = slices.DeleteFunc(translated, func(l LyricLine) bool { return l.Text == "" })
	} else {
		lines, translated = splitTranslation(lines)
	}
	for i := range lines {
		lines[i].Translation = closest(translated, lines[i].Start)
		if i+1 < len(lines) {
			lines[i].End = lines[i+1].Start
		}
	}
	return &Lyrics{LRC: lrc, Translation: translation, Lines: lines}
}

// parseLRC returns the lines with a time in their order, those of the same
// time as they are in the file.
func parseLRC(text string) []LyricLine {
	rows := lineBreaks.Split(strings.TrimPrefix(text, "\ufeff"), -1)
	offset := offsetOf(rows)
	var lines []LyricLine
	for _, rest := range rows {
		var starts []time.Duration
		for m := lineStamp.FindStringSubmatch(rest); m != nil; m = lineStamp.FindStringSubmatch(rest) {
			starts = append(starts, stampTime(m[1], m[2], m[3]))
			rest = rest[len(m[0]):]
		}
		rest = strings.TrimRight(rest, " \t\r")
		sung := strings.TrimSpace(wordStamp.ReplaceAllString(rest, ""))
		for _, start := range starts {
			lines = append(lines, LyricLine{Start: max(start-offset, 0), Text: sung, Words: wordsOf(rest, start, offset)})
		}
	}
	slices.SortStableFunc(lines, func(a, b LyricLine) int { return cmp.Compare(a.Start, b.Start) })
	return lines
}

// wordsOf are the words of a line that starts at a time, with theirs. A time
// after the last word only ends it.
func wordsOf(line string, start, offset time.Duration) []LyricWord {
	stamps := wordStamp.FindAllStringSubmatchIndex(line, -1)
	if len(stamps) == 0 {
		return nil
	}
	at := func(i int) time.Duration {
		m := stamps[i]
		part := func(g int) string {
			if m[2*g] < 0 {
				return ""
			}
			return line[m[2*g]:m[2*g+1]]
		}
		return stampTime(part(1), part(2), part(3))
	}
	var words []LyricWord
	if before := line[:stamps[0][0]]; strings.TrimSpace(before) != "" {
		words = append(words, LyricWord{Start: start - offset, End: max(start, at(0)) - offset, Text: before})
	}
	for i, m := range stamps {
		word := LyricWord{Start: at(i) - offset}
		if i+1 < len(stamps) {
			word.End, word.Text = at(i+1)-offset, line[m[1]:stamps[i+1][0]]
		} else {
			word.Text = line[m[1]:]
		}
		if word.Text != "" {
			words = append(words, word)
		}
	}
	return words
}

// offsetOf is how much earlier than written the lines are, as the last tag of
// it says.
func offsetOf(rows []string) time.Duration {
	for _, row := range slices.Backward(rows) {
		if m := lrcOffset.FindStringSubmatch(row); m != nil {
			ms, err := strconv.ParseInt(m[1], 10, 32)
			if err != nil {
				return 0 // weeks or more, which no one means
			}
			return time.Duration(ms) * time.Millisecond
		}
	}
	return 0
}

func stampTime(minutes, seconds, fraction string) time.Duration {
	number := func(s string) time.Duration { n, _ := strconv.Atoi(s); return time.Duration(n) }
	millis := number((fraction + "000")[:3]) // .5 is half a second
	return number(minutes)*time.Minute + number(seconds)*time.Second + millis*time.Millisecond
}

// splitTranslation takes out each second line at the same time, which
// translates the first.
func splitTranslation(lines []LyricLine) (sung, translated []LyricLine) {
	for _, l := range lines {
		if n := len(sung); n > 0 && sung[n-1].Start == l.Start && sung[n-1].Text != "" && l.Text != "" &&
			(len(translated) == 0 || translated[len(translated)-1].Start != l.Start) {
			translated = append(translated, l)
			continue
		}
		sung = append(sung, l)
	}
	return sung, translated
}

// closest is the text of the line next to a time, the earlier of two as close.
// Of lines at the same time it is the last. It is empty when none is close
// enough.
func closest(lines []LyricLine, at time.Duration) string {
	var found LyricLine
	best := translationSlack + 1
	for _, l := range lines {
		distance := (l.Start - at).Abs()
		if distance < best || distance == best && l.Start == found.Start {
			found, best = l, distance
		}
	}
	return found.Text
}
