package pages

import "testing"

// The hashes Dart gives these strings, read from the Dart VM.
func TestPluginColorsFollowDartsHash(t *testing.T) {
	for id, want := range map[string]uint32{
		"test.fake-source": 470438285, "yesplaymusic.lyrics-bridge": 601409972, "a": 170824770, "网易云": 310772277,
	} {
		if got := dartHash(id); got != want {
			t.Errorf("%s: %d, want %d", id, got, want)
		}
	}
}
