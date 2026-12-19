package library

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"go.senan.xyz/taglib"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// Lyrics reads the lyrics of a song: those in the .lrc file beside it, with a
// translation in a .trans.lrc file, else those in its tags. It returns nil
// for a song without them, or when they have no times.
func Lyrics(song string) *model.Lyrics { return readLyrics(song, false) }

// LyricsWithText also accepts untimed local lyrics, so opting into a provider
// does not send metadata for a song whose lyrics are already present.
func LyricsWithText(song string) *model.Lyrics { return readLyrics(song, true) }
func readLyrics(song string, plain bool) *model.Lyrics {
	base := strings.TrimSuffix(song, filepath.Ext(song))
	if lrc, ok := readBeside(base, ".lrc"); ok {
		translation, _ := readBeside(base, ".trans.lrc")
		if l := model.ParseLyrics(lrc, translation); !plain || len(l.Lines) > 0 {
			return l
		}
		if words := plainLyrics(lrc); words != nil {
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

// readBeside reads the file named base with the extension, in any case of its
// letters.
func readBeside(base, extension string) (string, bool) {
	if text, ok := readText(base + extension); ok {
		return text, true
	}
	entries, err := os.ReadDir(filepath.Dir(base))
	if err != nil {
		return "", false
	}
	for _, e := range entries {
		rest, ok := strings.CutPrefix(e.Name(), filepath.Base(base))
		if !ok || !strings.EqualFold(rest, extension) {
			continue
		}
		if text, ok := readText(filepath.Join(filepath.Dir(base), e.Name())); ok {
			return text, true
		}
	}
	return "", false
}

// readText reads a file in UTF-8, or in UTF-16 with a mark of its byte order.
func readText(path string) (string, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	if rest, ok := bytes.CutPrefix(data, []byte{0xff, 0xfe}); ok {
		return decodeUTF16(rest, binary.LittleEndian), true
	}
	if rest, ok := bytes.CutPrefix(data, []byte{0xfe, 0xff}); ok {
		return decodeUTF16(rest, binary.BigEndian), true
	}
	text, marked := strings.CutPrefix(string(data), "\ufeff")
	if !marked && !utf8.ValidString(text) {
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
