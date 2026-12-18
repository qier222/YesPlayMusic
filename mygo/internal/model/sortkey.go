package model

import (
	"cmp"
	"slices"
	"strings"
	"unicode"

	"github.com/mozillazg/go-pinyin"
)

// phrases are readings that the first reading of each character gets wrong.
// The dictionary has single characters only.
var phrases = map[string]string{
	"重庆": "chong qing", "重来": "chong lai", "重逢": "chong feng", "重新": "chong xin",
	"音乐": "yin yue", "乐队": "yue dui", "乐团": "yue tuan", "乐章": "yue zhang",
	"银行": "yin hang", "行业": "hang ye", "长大": "zhang da", "成长": "cheng zhang",
	"还是": "hai shi", "还有": "hai you", "了解": "liao jie", "朝阳": "zhao yang",
	"单于": "chan yu", "传记": "zhuan ji", "觉醒": "jue xing", "睡觉": "shui jiao",
	"弹琴": "tan qin", "子弹": "zi dan", "地方": "di fang", "大地": "da di",
}

// readings replace the first reading in the dictionary where the other one is
// the usual one.
var readings = map[rune]string{'长': "chang", '乐': "le", '行': "xing", '还': "huan", '了': "le", '和': "he"}

const longestPhrase = 2

var pinyinArgs = pinyin.NewArgs()

// SortKey is how a name sorts from A to Z: Latin letters without case, and
// Chinese as Pinyin without tones, so that both interleave.
func SortKey(text string) string {
	text = strings.TrimSpace(text)
	runes := []rune(text)
	han := slices.ContainsFunc(runes, isHan)
	if !han {
		return strings.Join(strings.Fields(strings.ToLower(text)), " ")
	}
	var b strings.Builder
	space, afterHan := false, false
	for i := 0; i < len(runes); {
		r := runes[i]
		if unicode.IsSpace(r) {
			space = true
			i++
			continue
		}
		if isHan(r) {
			if b.Len() > 0 {
				b.WriteByte(' ')
			}
			space = false
			n := 1
			for n < longestPhrase && i+n < len(runes) && isHan(runes[i+n]) {
				n++
			}
			read := false
			for ; n >= 2; n-- {
				if p, ok := phrases[string(runes[i:i+n])]; ok {
					b.WriteString(p)
					i += n
					read = true
					break
				}
			}
			if !read {
				if p, ok := readings[r]; ok {
					b.WriteString(p)
				} else if p := pinyin.SinglePinyin(r, pinyinArgs); len(p) > 0 {
					b.WriteString(p[0])
				} else {
					b.WriteRune(r)
				}
				i++
			}
			afterHan = true
			continue
		}
		if b.Len() > 0 && (space || afterHan) {
			b.WriteByte(' ')
		}
		space, afterHan = false, false
		b.WriteRune(unicode.ToLower(r))
		i++
	}
	return b.String()
}

func isHan(r rune) bool { return unicode.Is(unicode.Han, r) }

// CompareText orders names from A to Z by SortKey. Equal keys fall back on
// the names, for the same order each time.
func CompareText(a, b string) int {
	return cmp.Or(
		strings.Compare(SortKey(a), SortKey(b)),
		strings.Compare(strings.TrimSpace(a), strings.TrimSpace(b)),
		strings.Compare(a, b),
	)
}

// SortInitial is the letter that a name is listed under from A to Z, or "#"
// for one that starts with no letter.
func SortInitial(text string) string {
	key := SortKey(text)
	if key != "" && key[0] >= 'a' && key[0] <= 'z' {
		return string(key[0] - 'a' + 'A')
	}
	return "#"
}

// SortByText sorts items by the name that key gives, from A to Z or from Z to
// A. Items of the same name keep their order either way.
func SortByText[T any](items []T, key func(T) string, descending bool) {
	type keyed struct {
		key, trimmed, raw string
		item              T
	}
	all := make([]keyed, len(items))
	for i, item := range items {
		raw := key(item)
		all[i] = keyed{SortKey(raw), strings.TrimSpace(raw), raw, item}
	}
	slices.SortStableFunc(all, func(a, b keyed) int {
		c := cmp.Or(strings.Compare(a.key, b.key), strings.Compare(a.trimmed, b.trimmed), strings.Compare(a.raw, b.raw))
		if descending {
			return -c
		}
		return c
	})
	for i := range all {
		items[i] = all[i].item
	}
}
