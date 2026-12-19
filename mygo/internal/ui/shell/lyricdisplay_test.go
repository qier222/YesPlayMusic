package shell_test

import (
	"math"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// Changing the display in Settings updates the current song without switching
// sources, seeking, or altering the timing or the data plugins can read.
func TestChooseLyricDisplayContent(t *testing.T) {
	w := playing(t)
	w.position(2 * time.Second)
	w.click("设置")
	w.until(func() bool { return w.HasExactText("原文＋译文") })
	w.click("迷你播放器始终显示歌词")
	w.until(func() bool { return w.HasExactText("Line 1 · 第一行") })
	choose := func(label string) {
		w.click("显示内容")
		w.click(label)
	}
	choose("仅译文")
	w.until(func() bool { return w.HasExactText("第一行") && !w.HasExactText("Line 1 · 第一行") })
	w.settings.Flush()
	if got := settings.NewLive(settings.New(w.prefs)).LyricDisplay(); got != model.LyricTranslation {
		t.Fatalf("saved lyric choice %q", got)
	}
	show := func() {
		w.ClickAt(w.middle("打开正在播放"))
		w.step(time.Second)
		if !w.covered() {
			t.Fatal("Now Playing is not open")
		}
	}
	show()
	w.wants("Line 1", false)
	w.wants("第一行", true)
	w.wants("Line 2", true) // there is no translation of this line
	w.ClickAt(w.middle("Line 2"))
	if n := len(w.engine.seeks); n == 0 || w.engine.seeks[n-1] != 4*time.Second {
		t.Fatalf("untranslated line sought %v", w.engine.seeks)
	}
	w.position(2 * time.Second)
	w.step(time.Second)
	w.ClickAt(w.middle("第一行"))
	if n := len(w.engine.seeks); n == 0 || w.engine.seeks[n-1] != 2*time.Second {
		t.Fatalf("translation sought %v", w.engine.seeks)
	}
	// Compare the same active glyphs before and after a translated line above
	// them changes height. This measures the anchor, not the different font
	// metrics of Latin and Chinese characters.
	w.position(4 * time.Second)
	w.step(time.Second)
	at := w.top("Line 2")
	w.settings.SetLyricDisplay(model.LyricOriginal)
	w.step(time.Second)
	w.wants("第一行", false)
	w.wants("Line 1", true)
	if now := w.top("Line 2"); math.Abs(float64(now-at)) > 2 {
		t.Errorf("line anchor moved: %v -> %v", at, now)
	}
	w.click("收起")
	w.step(time.Second)
	choose("原文＋译文")
	show()
	w.wants("Line 1", true)
	w.wants("第一行", true)
	raw := w.app.Lyrics.Words().Lines[0]
	if raw.Text != "Line 1" || raw.Translation != "第一行" || raw.Start != 2*time.Second {
		t.Fatalf("source line changed: %+v", raw)
	}
}
