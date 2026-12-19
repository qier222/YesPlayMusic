package model

import (
	"strings"
	"testing"
	"time"
)

func TestProviderFormats(t *testing.T) {
	for _, c := range []struct{ name, body string }{
		{"lrc", "[00:01.00]<00:01.00>one <00:01.50>two<00:02.00>"},
		{"yrc", "[1000,1000](1000,500,0)one (1500,500,0)two"},
		{"qrc", "[1000,1000]one (1000,500)two(1500,500)"},
		{"ttml", `<tt xmlns="http://www.w3.org/ns/ttml"><body begin="00:00:01"><div><p begin="0s" dur="1s"><span begin="0ms" dur="500ms">one </span><span begin="0.5s" end="1s">two</span></p></div></body></tt>`},
	} {
		l := ParseProviderLyrics(c.name, c.body, "")
		if l == nil || len(l.Lines) != 1 {
			t.Fatalf("%s: %+v", c.name, l)
		}
		line := l.Lines[0]
		if line.Start != time.Second || line.Text != "one two" || len(line.Words) != 2 || line.Words[1].Text != "two" || line.Words[1].Start != 1500*time.Millisecond || line.Words[1].End != 2*time.Second {
			t.Errorf("%s: %+v", c.name, line)
		}
	}
	l := ParseProviderLyrics("text", "one\ntwo", "")
	if !l.Untimed || len(l.Lines) != 2 {
		t.Fatal(l)
	}
	for _, c := range [][2]string{{"ttml", "<tt><p>no timing</p></tt>"}, {"ttml", `<tt><p begin="15f">frame</p></tt>`}, {"ttml", "<tt><p>"}, {"ttml", "<!DOCTYPE x><tt/>"}, {"qrc", "[0,1](0,1)text"}, {"lrc", strings.Repeat("[00:01]", 5000) + "x"}, {"text", strings.Repeat("x", MaxLyricsBytes+1)}, {"unknown", "x"}} {
		if l := ParseProviderLyrics(c[0], c[1], ""); l != nil {
			t.Errorf("accepted invalid %s", c[0])
		}
	}
}
