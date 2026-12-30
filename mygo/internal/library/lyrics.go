package library

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"go.senan.xyz/taglib"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// Lyrics reads timed lyrics from a file beside the song, then from its tags.
func Lyrics(song string) *model.Lyrics { return readLyrics(song, false) }

// LyricsWithText also accepts untimed local lyrics, so opting into a provider
// does not send metadata for a song whose lyrics are already present.
func LyricsWithText(song string) *model.Lyrics { return readLyrics(song, true) }

func readLyrics(song string, plain bool) *model.Lyrics {
	files := sidecars{base: strings.TrimSuffix(song, filepath.Ext(song))}
	if lrc, ok := files.read(".lrc", false); ok {
		translation, _ := files.read(".trans.lrc", false)
		words := model.ParseLyrics(lrc, translation)
		for _, line := range words.Lines {
			if strings.TrimSpace(line.Text) != "" {
				return words
			}
		}
		if plain {
			if words := plainLyrics(lrc); words != nil {
				return words
			}
		}
	}
	for _, format := range []string{"elrc", "ttml", "yrc", "qrc"} {
		text, ok := files.read("."+format, true)
		if !ok || strings.ContainsRune(text, 0) {
			continue
		}
		if format == "elrc" {
			// An invalid or oversized translation must not hide the original.
			if translation, ok := files.read(".trans.lrc", true); ok {
				if words := model.ParseProviderLyrics(format, text, translation); words != nil {
					return words
				}
			}
		}
		if words := model.ParseProviderLyrics(format, text, ""); words != nil {
			return words
		}
	}
	tags, err := taglib.ReadTags(song)
	if err != nil {
		return nil
	}
	for _, embedded := range tags[taglib.Lyrics] {
		if words := model.ParseLyrics(embedded, ""); len(words.Lines) > 0 {
			return words
		}
		if plain {
			if words := plainLyrics(embedded); words != nil {
				return words
			}
		}
	}
	return nil
}

// Prefer the exact name, then other spellings of the extension in
// filename order. List the directory at most once across all formats.
type sidecars struct {
	base       string
	extensions []string
}

func (s *sidecars) read(extension string, bounded bool) (string, bool) {
	if s.extensions == nil || slices.Contains(s.extensions, extension) {
		if text, ok := readText(s.base+extension, bounded); ok {
			return text, true
		}
	}
	if s.extensions == nil {
		entries, _ := os.ReadDir(filepath.Dir(s.base))
		name := filepath.Base(s.base)
		s.extensions = []string{}
		for _, e := range entries {
			if rest, ok := strings.CutPrefix(e.Name(), name); ok && strings.HasPrefix(rest, ".") {
				s.extensions = append(s.extensions, rest)
			}
		}
	}
	for _, ext := range s.extensions {
		if ext != extension && strings.EqualFold(ext, extension) {
			if text, ok := readText(s.base+ext, bounded); ok {
				return text, true
			}
		}
	}
	return "", false
}

// Bound new formats before decoding as well as in ParseProviderLyrics.
// Keep existing local LRC files independent of the provider size limit.
func readText(path string, bounded bool) (string, bool) {
	var data []byte
	var err error
	if bounded {
		info, e := os.Lstat(path)
		if e != nil || !info.Mode().IsRegular() || info.Size() > model.MaxLyricsBytes {
			return "", false
		}
		f, e := os.Open(path)
		if e != nil {
			return "", false
		}
		defer f.Close()
		data, err = io.ReadAll(io.LimitReader(f, model.MaxLyricsBytes+1))
		if len(data) > model.MaxLyricsBytes {
			return "", false
		}
	} else {
		data, err = os.ReadFile(path)
	}
	if err != nil {
		return "", false
	}
	if rest, ok := bytes.CutPrefix(data, []byte{0xff, 0xfe}); ok {
		return decodeUTF16(rest, binary.LittleEndian), !bounded || len(rest)%2 == 0
	}
	if rest, ok := bytes.CutPrefix(data, []byte{0xfe, 0xff}); ok {
		return decodeUTF16(rest, binary.BigEndian), !bounded || len(rest)%2 == 0
	}
	text, marked := strings.CutPrefix(string(data), "\ufeff")
	if (!marked || bounded) && !utf8.ValidString(text) {
		return "", false // in an older encoding, which would show as garbage
	}
	return strings.ToValidUTF8(text, "�"), true
}

func decodeUTF16(data []byte, order binary.ByteOrder) string {
	units := make([]uint16, len(data)/2)
	for i := range units {
		units[i] = order.Uint16(data[2*i:])
	}
	return string(utf16.Decode(units))
}

// Metadata-only LRC and malformed time tags are not plain lyrics.
func plainLyrics(s string) *model.Lyrics {
	if strings.HasPrefix(strings.TrimSpace(s), "[") {
		return nil
	}
	return model.ParseProviderLyrics("text", s, "")
}
