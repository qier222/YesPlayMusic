package plugin

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func writeLocale(t *testing.T, dir, name, text string) {
	t.Helper()
	p := filepath.Join(dir, "locales", name)
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func wantLocale(t *testing.T, dir, lang string, want map[string]string) {
	t.Helper()
	if got := LoadLocale(dir, lang); !reflect.DeepEqual(got, want) {
		t.Errorf("%s: %v, want %v", lang, got, want)
	}
}

func TestLocaleExactAndUnderscore(t *testing.T) {
	dir := t.TempDir()
	writeLocale(t, dir, "zh-CN.json", `{"Hello": "你好"}`)
	writeLocale(t, dir, "en.json", `{"你好": "Hello"}`)
	wantLocale(t, dir, "zh-CN", map[string]string{"Hello": "你好"})
	wantLocale(t, dir, "en", map[string]string{"你好": "Hello"})
	writeLocale(t, dir, "zh_TW.json", `{"Hello": "哈囉"}`)
	wantLocale(t, dir, "zh-TW", map[string]string{"Hello": "哈囉"})
}

func TestLocaleTraditionalNeverFallsBackToSimplified(t *testing.T) {
	dir := t.TempDir()
	writeLocale(t, dir, "zh-CN.json", `{"Hello": "简体"}`)
	wantLocale(t, dir, "zh-TW", map[string]string{})
	writeLocale(t, dir, "zh.json", `{"Hello": "通用中文"}`)
	wantLocale(t, dir, "zh-TW", map[string]string{"Hello": "通用中文"})
	writeLocale(t, dir, "zh-Hant.json", `{"Hello": "繁體"}`)
	wantLocale(t, dir, "zh-TW", map[string]string{"Hello": "繁體"})
}

func TestLocaleSimplifiedFallsBackToHansThenZh(t *testing.T) {
	dir := t.TempDir()
	writeLocale(t, dir, "zh.json", `{"Hello": "通用"}`)
	wantLocale(t, dir, "zh-CN", map[string]string{"Hello": "通用"})
	writeLocale(t, dir, "zh-Hans.json", `{"Hello": "简体"}`)
	wantLocale(t, dir, "zh-CN", map[string]string{"Hello": "简体"})
}

func TestLocaleOtherLanguagesUseBaseAndRegion(t *testing.T) {
	dir := t.TempDir()
	writeLocale(t, dir, "en-US.json", `{"歌曲": "Track"}`)
	wantLocale(t, dir, "en", map[string]string{"歌曲": "Track"})
	writeLocale(t, dir, "ja.json", `{"歌曲": "トラック"}`)
	wantLocale(t, dir, "ja-JP", map[string]string{"歌曲": "トラック"})
}

func TestTranslateCachesUntilCleared(t *testing.T) {
	dir := t.TempDir()
	t.Cleanup(func() { ClearLocales("") })
	if Translate(dir, "en", "Test") != "Test" {
		t.Error("no folder")
	}
	ClearLocales(dir)
	writeLocale(t, dir, "en.json", `{"设置": "Settings"}`)
	if Translate(dir, "en", "设置") != "Settings" || Translate(dir, "en", "未翻译") != "未翻译" {
		t.Error("translate")
	}
	writeLocale(t, dir, "en.json", `{"设置": "Preferences"}`)
	if Translate(dir, "en", "设置") != "Settings" {
		t.Error("cache was not used")
	}
	ClearLocales(dir)
	if Translate(dir, "en", "设置") != "Preferences" {
		t.Error("cache was not cleared")
	}
	ClearLocales(dir)
	writeLocale(t, dir, "en.json", `{not json`)
	if Translate(dir, "en", "Test") != "Test" {
		t.Error("broken json")
	}
}
