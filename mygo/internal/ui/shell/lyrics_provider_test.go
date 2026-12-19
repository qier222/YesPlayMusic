package shell_test

import (
	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"testing"
)

func TestSettingsChooseStandaloneLyricsProvider(t *testing.T) {
	w := openPlugins(t)
	w.addSource("words.test", `export function lookupLyrics(){return {format:"text",text:"example"}}`)
	w.addSource("music.test", `export function lyrics(){return {lrc:""}}`)
	w.click("通用")
	w.click("歌词来源")
	if w.HasExactText("music.test") {
		t.Fatal("source-only plugin in lyrics picker")
	}
	w.click("words.test")
	if w.settings.LyricsProvider() != "words.test" {
		t.Fatal(w.settings.LyricsProvider())
	}
	w.settings.Flush()
	if settings.New(w.prefs).LyricsProvider() != "words.test" {
		t.Fatal("selection not saved")
	}
	w.click("歌词来源")
	w.click("歌曲原有歌词")
	if w.settings.LyricsProvider() != "" {
		t.Fatal("did not restore original")
	}
}
