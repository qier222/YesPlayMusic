package main

import (
	"slices"
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
)

// The language chosen reaches mygo, whose menus say it, as a BCP 47 tag, and
// following the system tells mygo to follow it too.
func TestTheLanguageReachesTheMenus(t *testing.T) {
	var told []string
	was := setLocale
	setLocale = func(tag string) { told = append(told, tag) }
	defer func() { setLocale = was; l10n.Set("zh") }()
	for _, code := range []string{"en", "zh", "zh_Hant", "ja", "system"} {
		speak(code)
	}
	if want := []string{"en", "zh-CN", "zh-TW", "ja", ""}; !slices.Equal(told, want) {
		t.Errorf("told %q, want %q", told, want)
	}
	if l10n.Current() == "" {
		t.Error("no language shown")
	}
}
