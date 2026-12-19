package theme

import (
	"math"
	"runtime"
	"strings"
	"unicode"

	s "github.com/egoist/mygo/style"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/assets"
)

// Face is a width of the typeface.
type Face string

const (
	Body Face = "Archivo"             // weights 400 to 900
	Semi Face = "ArchivoSemiExpanded" // weights 600 to 800
	Wide Face = "ArchivoExpanded"     // weights 700 to 900
)

const fallbackFonts = ", PingFang SC, PingFang TC, Hiragino Sans GB, Hiragino Sans, " +
	"Apple SD Gothic Neo, Heiti SC, Microsoft YaHei, Noto Sans CJK SC"

// Text is the style of a line of text, cut with an ellipsis where it does not
// fit.
func Text(size float32, weight int, face Face) s.Attr {
	return s.Of(
		s.Font(assets.FontFamily(string(face), face.nearest(weight))+fallbackFonts),
		s.FontSize(size),
		// The family has a single weight, so this one only picks the face of
		// the Chinese, Japanese and Korean characters in the fallback fonts.
		s.FontWeight(s.Weight(cjkWeight(size, weight))),
		s.SingleLine(true),
	)
}

// LyricText is the main lyrics' typeface, also used by the settings preview.
func LyricText(size float32, standard bool) s.Attr {
	if standard {
		return Text(size, 600, Body)
	}
	return Text(size, 900, Wide)
}

// Field is the caret and the hint of a text field.
var Field = s.Of(s.CaretColor(Accent), s.CaretWidth(2), s.PlaceholderColor(Faint))

// nearest is the weight of the face closest to weight, as a weight it lacks
// would leave the text to a fallback font.
func (f Face) nearest(weight int) int {
	lo, hi := 400, 900
	switch f {
	case Semi:
		lo, hi = 600, 800
	case Wide:
		lo, hi = 700, 900
	}
	return min(max(weight, lo), hi)
}

// Digits makes the digits one width, for numbers that change or line up.
var Digits = s.FontFeatures("tnum")

// cjkWeight is the weight that Chinese characters show at beside Latin ones of
// weight: those of macOS look heavier than Archivo's, the more so when small.
func cjkWeight(size float32, weight int) int {
	if runtime.GOOS != "darwin" {
		return weight
	}
	switch {
	case size > 16:
		return min(weight, 600)
	case weight >= 600:
		return 500
	case weight == 500:
		return 400
	}
	return weight
}

// Heading is the line height of a heading in text, less than its fonts ask
// for, and its place, x aside: Flutter takes from above and below a line by
// the font's own ascent and descent, mygo evenly, which leaves Chinese and
// Russian lower.
func Heading(text string, size, height, x float32) s.Attr {
	return s.Of(s.FixedLineHeight(size*height), s.Translate(x, Raise(text, size, height)))
}

// Raise is how far Flutter has text above where mygo does, as a negative
// offset, in lines height times its size.
func Raise(text string, size, height float32) float32 {
	if InFallback(text) {
		return -size * (0.36 - 0.257*height)
	}
	return 0
}

// WholeLine gives a line of text with letters from the fallback fonts a whole
// height, as Flutter rounds it and mygo does not.
func WholeLine(text string, size float32) s.Attr {
	if strings.ContainsFunc(text, fallbackLetter) {
		return s.FixedLineHeight(float32(math.Round(float64(size) * 1.4)))
	}
	return s.Of()
}

// InFallback tells whether all the letters of text come from the fallback
// fonts, as Archivo has only Latin ones.
func InFallback(text string) bool {
	found := false
	for _, r := range text {
		if fallbackLetter(r) {
			found = true
		} else if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return false
		}
	}
	return found
}

func fallbackLetter(r rune) bool {
	return r >= 0x2e80 || unicode.IsLetter(r) && !unicode.Is(unicode.Latin, r)
}
