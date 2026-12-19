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
