package library

import (
	"encoding/binary"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

const (
	localELRC = "[00:02.00]<00:02.00>云<00:02.25>舟<00:03.00>"
	localTTML = `<tt><body begin="1s"><div><p begin="1s" dur="1s"><span begin="0s" dur="250ms">云</span><span begin="250ms" end="1s">舟</span></p></div></body></tt>`
	localYRC  = "[2000,1000](2000,250,0)云(2250,750,0)舟"
	localQRC  = "[2000,1000]云(2000,250)舟(2250,750)"
)

func TestTimedSidecars(t *testing.T) {
	for _, tc := range []struct {
		ext, text string
		order     binary.AppendByteOrder
	}{
		{".eLrC", localELRC, nil}, {".TTml", localTTML, binary.LittleEndian},
		{".YrC", localYRC, binary.BigEndian}, {".QRC", localQRC, nil},
	} {
		t.Run(tc.ext, func(t *testing.T) {
			base := filepath.Join(t.TempDir(), "02. Tide")
			song := base + ".wav"
			writeWAV(t, song, nil)
			data := []byte("\ufeff" + tc.text)
			if tc.order != nil {
				data = nil
				for _, u := range utf16.Encode([]rune("\ufeff" + tc.text)) {
					data = tc.order.AppendUint16(data, u)
				}
			}
			write(t, base+tc.ext, data)
			write(t, base+".Trans.LrC", []byte("[00:02]Skiff"))
			for _, read := range []func(string) *model.Lyrics{Lyrics, LyricsWithText} {
				got := read(song)
				if got == nil || got.Untimed || len(got.Lines) != 1 {
					t.Fatalf("missing timed lyrics: %+v", got)
				}
				line := got.Lines[0]
				want := []model.LyricWord{
					{Start: 2 * time.Second, End: 2250 * time.Millisecond, Text: "云"},
					{Start: 2250 * time.Millisecond, End: 3 * time.Second, Text: "舟"},
				}
				if line.Start != 2*time.Second || line.Text != "云舟" || !slices.Equal(line.Words, want) {
					t.Errorf("wrong words: %+v", line)
				}
				if tc.text == localELRC && line.Translation != "Skiff" {
					t.Errorf("missing translation: %+v", line)
				}
			}
		})
	}
}

func TestSidecarFallback(t *testing.T) {
	base := filepath.Join(t.TempDir(), "Tide")
	song := base + ".wav"
	writeWAV(t, song, map[string][]string{"LYRICS": {"[00:02]embedded"}})
	put := func(ext, body string) { write(t, base+ext, []byte(body)) }
	check := func(want string) {
		t.Helper()
		for _, read := range []func(string) *model.Lyrics{Lyrics, LyricsWithText} {
			if got := show(read(song)); got != "2 "+want+"\n" {
				t.Errorf("got %q, want %q", got, want)
			}
		}
	}
	put("s.elrc", localELRC)
	put(".qrc.xml", localQRC)
	put(".lrc", "[ar:metadata]")
	put(".elrc", "[00:02]too large"+strings.Repeat("x", model.MaxLyricsBytes))
	put(".ttml", "<!DOCTYPE x><tt/>")
	put(".yrc", "[2000,1000]bad")
	put(".qrc", "<QrcInfos>"+localQRC+"</QrcInfos>")
	check("embedded")
	put(".qrc", strings.ReplaceAll(localQRC, "云", "Q"))
	check("Q舟")
	put(".yrc", strings.ReplaceAll(localYRC, "云", "Y"))
	check("Y舟")
	put(".ttml", strings.ReplaceAll(localTTML, "云", "T"))
	check("T舟")
	put(".elrc", localELRC)
	check("云舟")
	put(".lrc", "[00:02]original")
	check("original")
	put(".lrc", "local plain text")
	if got := LyricsWithText(song); got == nil || !got.Untimed || got.Lines[0].Text != "local plain text" {
		t.Errorf("lost local text: %+v", got)
	}
}

func TestSidecarLimits(t *testing.T) {
	base := filepath.Join(t.TempDir(), "Tide")
	song := base + ".wav"
	writeWAV(t, song, nil)
	for _, tc := range []struct{ ext, body string }{
		{".qrc", "[2000,1000]a\x00b(2000,250)"},
		{".elrc", "\ufeff[00:02]bad\xff"},
		{".ttml", "<tt><body>"},
		{".yrc", strings.Repeat(localYRC+"\n", model.MaxLyricsLines+1)},
		{".elrc", localELRC + strings.Repeat(" ", model.MaxLyricsBytes)},
	} {
		write(t, base+tc.ext, []byte(tc.body))
		if l := LyricsWithText(song); l != nil {
			t.Fatalf("invalid %s blocked online fallback", tc.ext)
		}
	}
	write(t, base+".elrc", []byte(localELRC))
	write(t, base+".trans.lrc", []byte("[00:02]"+strings.Repeat("a", 9000)))
	if got := show(Lyrics(song)); got != "2 云舟\n" {
		t.Errorf("invalid translation hid the original: %q", got)
	}
}
