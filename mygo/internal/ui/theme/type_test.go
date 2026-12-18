package theme

import "testing"

func TestInFallback(t *testing.T) {
	for text, want := range map[string]bool{
		"设置": true, "Настройки": true, "설정": true, "晚风，": true,
		"Einstellungen": false, "Réglages": false, "Song 晚风": false, "晚风 2": false, "…": false, "": false,
	} {
		if got := InFallback(text); got != want {
			t.Errorf("%q: %v", text, got)
		}
	}
}
