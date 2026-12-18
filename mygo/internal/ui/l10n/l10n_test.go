package l10n

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

func codes() []string {
	var out []string
	for _, l := range Languages[1:] {
		out = append(out, l.Code)
	}
	return out
}

func TestEveryLanguageHasEveryKey(t *testing.T) {
	zh, err := Load("zh")
	if err != nil {
		t.Fatal(err)
	}
	ph := regexp.MustCompile(`\{\w+\}`)
	for _, code := range codes() {
		texts, err := Load(code)
		if err != nil {
			t.Fatalf("%s: %v", code, err)
		}
		for k, v := range zh {
			got, ok := texts[k]
			if !ok {
				t.Errorf("%s lacks %s", code, k)
				continue
			}
			want := ph.FindAllString(v, -1)
			have := ph.FindAllString(got, -1)
			sort.Strings(want)
			sort.Strings(have)
			if !slices.Equal(slices.Compact(want), slices.Compact(have)) {
				t.Errorf("%s %s has placeholders %v, zh %v", code, k, have, want)
			}
		}
		for k := range texts {
			if _, ok := zh[k]; !ok {
				t.Errorf("%s has %s, which zh lacks", code, k)
			}
		}
	}
}

func TestEveryKeyTheAppAsksForExists(t *testing.T) {
	zh, _ := Load("zh")
	files, _ := filepath.Glob("*.go")
	key := regexp.MustCompile(`\b[tf]\("(\w+)"`)
	n := 0
	for _, name := range files {
		b, _ := os.ReadFile(name)
		for _, m := range key.FindAllSubmatch(b, -1) {
			n++
			if _, ok := zh[string(m[1])]; !ok {
				t.Errorf("%s asks for %s, which the arb files lack", name, m[1])
			}
		}
	}
	if n < 400 {
		t.Errorf("only %d keys found", n)
	}
}

func TestTheArbFilesAreFlutters(t *testing.T) {
	flutter, _ := filepath.Glob("../../../../lib/l10n/*.arb")
	if len(flutter) == 0 {
		t.Skip("the Flutter app is not beside this one")
	}
	ours, _ := filepath.Glob("arb/*.arb")
	if len(ours) != len(flutter) || len(ours) != len(Languages)-1 {
		t.Fatalf("%d arb files here, %d in Flutter, %d languages", len(ours), len(flutter), len(Languages)-1)
	}
	for _, p := range flutter {
		a, _ := os.ReadFile(p)
		b, err := os.ReadFile(filepath.Join("arb", filepath.Base(p)))
		if err != nil || !bytes.Equal(a, b) {
			t.Errorf("arb/%s differs from Flutter's; copy lib/l10n/*.arb again", filepath.Base(p))
		}
	}
}

func TestSettingTheLanguageChangesTheTexts(t *testing.T) {
	defer Set("zh")
	for code, want := range map[string]string{"zh": "设置", "en": "Settings", "ja": "設定", "zh_Hant": "設定"} {
		Set(code)
		if got := NavSettings(); got != want || Current() != code {
			t.Errorf("%s: %q, want %q", code, got, want)
		}
	}
	Set("en")
	if got := PluginUninstallTitle("X"); got != `Uninstall "X"?` {
		t.Errorf("placeholder: %q", got)
	}
}

func TestResolveFollowsFlutter(t *testing.T) {
	for in, want := range map[string]string{
		"zh-Hant-TW": "zh_Hant", "zh_HK.UTF-8": "zh_Hant", "zh-Hans-CN": "zh", "ja-JP": "ja",
		"pt-BR": "pt", "he-IL": "en", "": "en", "en_US.UTF-8": "en",
	} {
		if got := Resolve([]string{in}); got != want {
			t.Errorf("%q: %s, want %s", in, got, want)
		}
	}
	if got := Resolve([]string{"he", "de-AT"}); got != "de" {
		t.Errorf("second choice: %s", got)
	}
}

func TestGreetingToSomeone(t *testing.T) {
	defer Set("zh")
	at := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	for lang, between := range map[string]string{"zh": "，", "zh_Hant": "，", "ja": "，", "en": ", ", "de": ", "} {
		Set(lang)
		if got, want := GreetingTo(at, "Max"), Greeting(at)+between+"Max"; got != want {
			t.Errorf("%s: %q, want %q", lang, got, want)
		}
	}
	if got := GreetingTo(at, ""); got != Greeting(at) {
		t.Errorf("without a name: %q", got)
	}
}

func TestFormatsFollowTheLanguage(t *testing.T) {
	defer Set("zh")
	day := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	for _, c := range []struct{ lang, date, count, short, size string }{
		{"zh", "12月15日星期二", "1,234,567", "1.2 万", "1.5 GB"},
		{"zh_Hant", "12月15日 星期二", "1,234,567", "1.2 萬", "1.5 GB"},
		{"en", "Tuesday, December 15", "1,234,567", "12K", "1.5 GB"},
		{"ja", "12月15日火曜日", "1,234,567", "1.2万", "1.5 GB"},
		{"de", "Dienstag, 15. Dezember", "1.234.567", "12000", "1,5 GB"},
		{"ru", "вторник, 15 декабря", "1 234 567", "12 тыс.", "1,5 GB"},
	} {
		Set(c.lang)
		if got := HomeDate(day); got != c.date {
			t.Errorf("%s date %q, want %q", c.lang, got, c.date)
		}
		if got := Count(1234567); got != c.count {
			t.Errorf("%s count %q, want %q", c.lang, got, c.count)
		}
		short := 12000
		if c.lang == "zh" || c.lang == "zh_Hant" || c.lang == "ja" {
			short = 12345
		}
		if got := ShortCount(short); got != c.short {
			t.Errorf("%s short %q, want %q", c.lang, got, c.short)
		}
		if got := Bytes(3 << 29); got != c.size {
			t.Errorf("%s size %q, want %q", c.lang, got, c.size)
		}
	}
}

func TestGoOnlyTextsAreInEveryLanguage(t *testing.T) {
	for _, code := range codes() {
		if len(goOnly[code]) != len(goOnly["zh"]) {
			t.Errorf("%s has %d Go-only texts, zh %d", code, len(goOnly[code]), len(goOnly["zh"]))
		}
	}
}

func TestPluralFormsFollowCLDR(t *testing.T) {
	defer Set("zh")
	Set("pl")
	for n, want := range map[int]string{1: "1 utwór", 2: "2 utwory", 5: "5 utworów", 22: "22 utwory"} {
		if got := SourceScanningCount(n); !strings.Contains(got, want) {
			t.Errorf("pl %d: %q", n, got)
		}
	}
	Set("en")
	if got := SourceScanningCount(1); got != "Scanning… 1 song" {
		t.Errorf("en 1: %q", got)
	}
	if got := SourceScanningCount(3); got != "Scanning… 3 songs" {
		t.Errorf("en 3: %q", got)
	}
}

func TestShortCountsMatchFlutter(t *testing.T) {
	defer Set("zh")
	for _, c := range []struct {
		lang string
		n    int
		want string
	}{
		{"zh", 12500, "1.3 万"}, {"zh_Hant", 12500, "1.3 萬"}, {"ja", 12500, "1.3万"}, {"ko", 12500, "1.3만"},
		{"en", 12500, "13K"}, {"en", 1500000, "1.5M"}, {"de", 1200000, "1,2\u00a0Mio."}, {"ru", 1200000, "1,2\u00a0млн"},
	} {
		Set(c.lang)
		if got := ShortCount(c.n); got != c.want {
			t.Errorf("%s %d: %q, want %q", c.lang, c.n, got, c.want)
		}
	}
	Set("fr")
	if got := Bytes(5 << 20); got != "5,0 MB" {
		t.Errorf("fr: %q", got)
	}
	Set("zh")
	if got := Bytes(320 << 20); got != "320 MB" {
		t.Errorf("zh: %q", got)
	}
}
