package pages

import "testing"

func TestModeStackFits(t *testing.T) {
	for _, tc := range []struct {
		window float32
		covers int
	}{{800, 0}, {960, 1}, {1080, 2}, {1280, 3}, {1440, 3}} {
		// Rail, page insets and the gap between the two cards.
		width := (tc.window - 72 - 2*40 - 24) / 2
		count, reserve := modeStack(width)
		if count != tc.covers || width-reserve-48 < 180 {
			t.Errorf("window %g: got %d covers and %g for text", tc.window, count, width-reserve-48)
		}
		if tc.window >= 1280 && reserve != 300 {
			t.Errorf("changed the regular layout at %g", tc.window)
		}
	}
}
