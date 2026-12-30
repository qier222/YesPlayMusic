package library

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// show writes lines as "1.05 text/translation", a line each.
func show(words *model.Lyrics) string {
	if words == nil {
		return ""
	}
	var b strings.Builder
	for _, l := range words.Lines {
		fmt.Fprintf(&b, "%v %s", l.Start.Seconds(), l.Text)
		if l.Translation != "" {
			fmt.Fprintf(&b, "/%s", l.Translation)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func TestParseLyrics(t *testing.T) {
	for _, c := range []struct{ name, lrc, translation, want string }{
		{"repeated stamps", "[ti:Song]\n[00:10.5][00:01.05]chorus\n[00:05.123]verse\r\nno time", "",
			"1.05 chorus\n5.123 verse\n10.5 chorus\n"},
		{"stamps apart", "[00:02.00] [00:18.00]chorus", "", "2 chorus\n18 chorus\n"},
		{"leading BOM", "\ufeff[00:01]a\n[00:02]b", "", "1 a\n2 b\n"},
		{"translation with BOM", "[00:01]a", "\ufeff[00:01]A", "1 a/A\n"},
		{"offset with BOM", "\ufeff[offset:+500]\n[00:02]b", "", "1.5 b\n"},
		{"offset", "[offset:+500]\n[00:00.20]a\n[00:02.00]b", "", "0 a\n1.5 b\n"},
		{"offset at the end", "[00:02.00]b\n[offset:-500]", "", "2.5 b\n"},
		{"offset too large", "[offset:+500]\n[offset:99999999999999999999]\n[00:01.00]a", "", "1 a\n"},
		{"words", "[00:01.00]<00:01.00>Moon <00:01.50>river<00:02.00>", "", "1 Moon river\n"},
		{"text before the first word", "[00:02.000]Open <00:02.800>the <00:03.100>door", "", "2 Open the door\n"},
		{"broken words", "[00:02.00]Open <00:xx>the <00:03.10>door", "", "2 Open <00:xx>the door\n"},
		{"pauses", "[00:01.00]a\n[00:02.00]\n[00:03.00]b", "", "1 a\n2 \n3 b\n"},
		{"second line translates", "[00:01.00]Moon river\n[00:01.00]月亮河\n[00:04.00]Wider\n[00:04.00]更<00:04.50>宽", "",
			"1 Moon river/月亮河\n4 Wider/更宽\n"},
		{"translation apart", "[00:01.00]Moon river\n[00:04.00]Wider", "[00:01.04]月亮河\n[00:09.00]不相干",
			"1 Moon river/月亮河\n4 Wider\n"},
		{"closest translation", "[00:01.10]A\n[00:02.10]B\n[00:03.10]C\n[00:04.10]D\n[00:05.10]E",
			"[00:01.12]closest\n[00:01.02]farther\n[00:02.15]later\n[00:02.05]earlier\n[00:03.05]near\n" +
				"[00:03.10]exact\n[00:04.00]limit\n[00:05.201]too far",
			"1.1 A/closest\n2.1 B/earlier\n3.1 C/exact\n4.1 D/limit\n5.1 E\n"},
	} {
		if got := show(model.ParseLyrics(c.lrc, c.translation)); got != c.want {
			t.Errorf("%s: got\n%swant\n%s", c.name, got, c.want)
		}
	}
}

func TestLinesOfTheSameTimeKeepTheirOrder(t *testing.T) {
	var lrc, want strings.Builder
	for i := 1; i <= 20; i++ {
		fmt.Fprintf(&lrc, "[00:%02d.00]Line %d\n[00:%02d.00]Translation %d\n", i, i, i, i)
		fmt.Fprintf(&want, "%d Line %d/Translation %d\n", i, i, i)
	}
	if got := show(model.ParseLyrics(lrc.String(), "")); got != want.String() {
		t.Errorf("got\n%s", got)
	}
}

func TestLyricsOfASong(t *testing.T) {
	dir := t.TempDir()
	song := filepath.Join(dir, "01. Song.wav")
	check := func(what, want string) {
		t.Helper()
		if got := show(Lyrics(song)); got != want {
			t.Errorf("%s: got %q, want %q", what, got, want)
		}
	}
	writeWAV(t, song, nil)
	check("none", "")
	writeWAV(t, song, map[string][]string{"LYRICS": {"[00:01.00]embedded\n[00:01.00]嵌入"}})
	check("in the tags", "1 embedded/嵌入\n")
	writeWAV(t, song, map[string][]string{"LYRICS": {"Plain words\nwithout times"}})
	check("without times", "")
	if l := LyricsWithText(song); l == nil || !l.Untimed || len(l.Lines) != 2 || l.Lines[0].Text != "Plain words" {
		t.Errorf("untimed embedded lyrics: %+v", l)
	}
	write(t, filepath.Join(dir, "01. Song.LRC"), []byte("untimed sidecar"))
	if l := LyricsWithText(song); l == nil || !l.Untimed || l.Lines[0].Text != "untimed sidecar" {
		t.Errorf("untimed sidecar: %+v", l)
	}

	write(t, filepath.Join(dir, "01. Song.LRC"), []byte("[00:02.00]upper case"))
	write(t, filepath.Join(dir, "01. Songs.lrc"), []byte("[00:02.00]of another song"))
	check("beside, in upper case", "2 upper case\n")

	utf16 := func(mark []byte, high, low int) []byte {
		data := slices.Clone(mark)
		for _, u := range []uint16{'[', '0', '0', ':', '0', '1', ']', 0x665a, 0xd83c, 0xdfb5} {
			pair := [2]byte{}
			pair[high], pair[low] = byte(u>>8), byte(u)
			data = append(data, pair[:]...)
		}
		return data
	}
	for name, data := range map[string][]byte{
		"UTF-8 with a mark": append([]byte{0xef, 0xbb, 0xbf}, "[00:01]晚🎵"...),
		"UTF-16 LE":         utf16([]byte{0xff, 0xfe}, 1, 0),
		"UTF-16 BE":         utf16([]byte{0xfe, 0xff}, 0, 1),
	} {
		write(t, filepath.Join(dir, "01. Song.LRC"), data)
		check(name, "1 晚🎵\n")
	}
	write(t, filepath.Join(dir, "01. Song.LRC"), []byte("[00:01]\xcd\xed\xb7\xe7")) // GBK
	check("an unreadable file", "")
	write(t, filepath.Join(dir, "01. Song.LRC"), []byte("[00:01.00]night"))
	write(t, filepath.Join(dir, "01. Song.trans.lrc"), []byte("[00:01.05]晚"))
	check("with a translation", "1 night/晚\n")
	if lines := Lyrics(song); lines.Lines[0].Start != time.Second {
		t.Errorf("starts at %v", lines.Lines[0].Start)
	}
}
