package lyrics

import (
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

func TestDisplayPreservesUntranslatedLinesAndTiming(t *testing.T) {
	for _, tt := range []struct {
		d                        model.LyricDisplay
		from, primary, secondary string
	}{
		{model.LyricOriginal, "translation", "original", ""},
		{model.LyricBoth, "translation", "original", "translation"},
		{model.LyricTranslation, "translation", "translation", ""},
		{model.LyricTranslation, "", "original", ""},
		{model.LyricTranslation, "  ", "original", ""},
		{"future", "translation", "original", "translation"},
	} {
		source := Line{Start: time.Second, End: 3 * time.Second, Text: "original", Translation: tt.from}
		line := source.Display(tt.d)
		if line.Start != source.Start || line.End != source.End || line.Text != tt.primary || line.Translation != tt.secondary {
			t.Errorf("%q %q: %+v", tt.d, tt.from, line)
		}
	}
}

func TestWordTimesFollowOriginalAcrossPauses(t *testing.T) {
	song := model.ParseLyrics("[00:00]first\n[00:01]\n[00:02]<00:02>晴<00:03>空<00:04>", "[00:02]clear sky")
	lines := visible(song)
	if len(lines) != 2 || lines[0].End != time.Second {
		t.Fatal(lines)
	}
	line := lines[1]
	if len(line.Display(model.LyricTranslation).Words) != 0 {
		t.Fatal("translated text kept original timings")
	}
	line.Translation = ""
	for _, mode := range []model.LyricDisplay{model.LyricOriginal, model.LyricBoth, model.LyricTranslation} {
		got := line.Display(mode).Words
		if len(got) != 2 || got[1].Start != 3*time.Second || got[1].Text != "空" {
			t.Fatal(got)
		}
	}
}
