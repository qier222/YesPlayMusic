package shell_test

import (
	"runtime"
	"time"

	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
)

// The general settings show every section, and change what they say they do.
func TestGeneralSettingsChangeTheChoices(t *testing.T) {
	w := open(t)
	w.click("设置")
	for _, want := range []string{"外观", "歌词", "存储", "播放", "均衡器", "主题色", "语言", "音乐库默认页面", "音量均衡", "关闭窗口后继续在后台运行", "切歌时发送系统通知"} {
		if !w.HasExactText(want) {
			t.Errorf("no %q: %q", want, w.Texts())
		}
	}
	w.click("玫瑰")
	w.click("迷你播放器始终显示歌词")
	w.click("关闭窗口后继续在后台运行")
	if w.settings.Swatch() != 4 || !w.settings.On(settings.MiniLyric) || w.settings.On(settings.KeepRunning) {
		t.Errorf("choices: swatch %d, mini lyric %v, keep running %v", w.settings.Swatch(), w.settings.On(settings.MiniLyric), w.settings.On(settings.KeepRunning))
	}
	w.settings.Flush()
	if r := settings.New(w.prefs); r.Swatch() != 4 || !r.On(settings.MiniLyric) || r.On(settings.KeepRunning) {
		t.Errorf("not kept: %+v", r.Prefs())
	}
}

func TestLyricFontSettings(t *testing.T) {
	w := open(t)
	w.click("设置")
	w.wants("晨光 · Morning light", true)
	w.step(time.Second)
	box, ok := w.shown("晨光 · Morning light")
	if !ok {
		t.Fatal("no lyric font preview")
	}
	before := w.Image()
	w.click("歌词字体")
	w.click("标准半粗")
	w.step(time.Second)
	w.wants("晨光 · Morning light", true)
	after := w.Image()
	scale := float32(after.Bounds().Dy()) / height
	changed := 0
	for y := int(box.Y * scale); y < int((box.Y+box.H)*scale); y++ {
		for x := int(box.X * scale); x < int((box.X+box.W)*scale); x++ {
			if after.At(x, y) != before.At(x, y) {
				changed++
			}
		}
	}
	if changed < 30 {
		t.Errorf("switching fonts changed only %d preview pixels", changed)
	}
	w.settings.Flush()
	if got := settings.New(w.prefs).LyricFont(); got != settings.LyricFontStandard {
		t.Errorf("reloaded lyric font = %q", got)
	}
	w.click("歌词字体")
	w.click("宽体特粗（默认）")
	w.settings.Flush()
	if got := settings.New(w.prefs).LyricFont(); got != settings.LyricFontWide {
		t.Errorf("reloaded default lyric font = %q", got)
	}
}

// Choosing a language shows the window in it at once, on the same page.
func TestALanguageChosenShowsAtOnce(t *testing.T) {
	w := open(t)
	w.click("设置")
	w.click("语言")
	w.click("English")
	w.until(func() bool { return w.HasExactText("Appearance") })
	for _, want := range []string{"Settings", "General", "Language", "English", "Equalizer"} {
		if !w.HasExactText(want) {
			t.Errorf("no %q: %q", want, w.Texts())
		}
	}
	w.click("Language")
	w.click("日本語")
	w.until(func() bool { return w.HasExactText("外観") })
	if w.settings.Lang() != "ja" {
		t.Errorf("lang %q", w.settings.Lang())
	}
}

// The library opens on the tab chosen.
func TestTheLibraryOpensOnTheTabChosen(t *testing.T) {
	w := open(t)
	w.click("设置")
	w.click("音乐库默认页面")
	w.click("歌单")
	w.click("音乐库")
	w.until(func() bool { return w.HasExactText("歌单") })
	if got := w.settings.LibraryDefaultTab(); got != "playlists" {
		t.Errorf("tab %q", got)
	}
}

// The settings page paints in English with nothing playing, in the time its
// fade takes, rather than staying blank beside the rail.
func TestTheSettingsPaintInEnglishWithNothingPlaying(t *testing.T) {
	w := open(t)
	w.settings.SetLang("en")
	w.until(func() bool { return w.HasExactText("Settings") })
	if err := w.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	w.step(400 * time.Millisecond)
	img := w.Image()
	scale := float32(img.Bounds().Dy()) / height
	bright := 0
	for y := int(120 * scale); y < int((height-120)*scale); y += 2 {
		for x := int(200 * scale); x < int(width*scale); x += 2 {
			if r, g, b, _ := img.At(x, y).RGBA(); min(r, g, b)>>8 > 200 {
				bright++
			}
		}
	}
	if bright < 200 {
		t.Errorf("the settings page is blank (%d bright points): %q", bright, w.Texts())
	}
}

// The settings title keeps Flutter's place: a Latin title at 72, a Chinese
// one 8 higher, as Flutter's Archivo strut lifts the fallback font.
func TestTheSettingsTitleSitsByScript(t *testing.T) {
	w := open(t)
	w.click("设置")
	zh, _ := w.Find("设置")
	w.settings.SetLang("en")
	w.until(func() bool { return w.HasExactText("Appearance") })
	en, _ := w.Find("Settings")
	if en.Y-zh.Y != 8 {
		t.Errorf("titles at %v (en) and %v (zh)", en.Y, zh.Y)
	}
}

func TestIslandDisplayPicker(t *testing.T) {
	w := open(t)
	w.click("设置")
	const label = "灵动岛显示位置"
	if runtime.GOOS != "darwin" {
		if w.HasExactText(label) {
			t.Fatal("macOS-only setting shown")
		}
		return
	}
	if !w.HasExactText("优先内建刘海屏") {
		t.Fatal("no default display label")
	}
	w.click(label)
	w.click("主显示器")
	if !w.settings.IslandPrimaryDisplay() {
		t.Fatal("primary display not selected")
	}
	w.click(label)
	w.click("优先内建刘海屏")
	if w.settings.IslandPrimaryDisplay() {
		t.Fatal("notched display no longer selectable")
	}
}
