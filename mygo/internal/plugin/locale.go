package plugin

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
)

var tagSeparator = regexp.MustCompile(`[-_]`)

// LoadLocale reads the plugin's locales/<language>.json, falling back as
// docs/plugins.md describes: Traditional Chinese never falls back to
// Simplified, and other languages try their base and region files.
func LoadLocale(dir, language string) map[string]string {
	locales := filepath.Join(dir, "locales")
	if st, err := os.Stat(locales); err != nil || !st.IsDir() {
		return map[string]string{}
	}
	for _, tag := range localeCandidates(language) {
		if m := readJSONMap(filepath.Join(locales, tag+".json")); m != nil {
			return m
		}
	}
	base := strings.ToLower(tagSeparator.Split(strings.TrimSpace(language), -1)[0])
	if base != "" && base != "zh" {
		re := regexp.MustCompile(`(?i)^` + regexp.QuoteMeta(base) + `[-_].+\.json$`)
		entries, _ := os.ReadDir(locales)
		var names []string
		for _, e := range entries {
			if e.Type().IsRegular() && re.MatchString(e.Name()) {
				names = append(names, e.Name())
			}
		}
		slices.Sort(names)
		for _, n := range names {
			if m := readJSONMap(filepath.Join(locales, n)); m != nil {
				return m
			}
		}
	}
	return map[string]string{}
}

func localeCandidates(language string) []string {
	raw := strings.TrimSpace(language)
	if raw == "" {
		return nil
	}
	var out []string
	add := func(tag string) {
		if tag != "" && !slices.Contains(out, tag) {
			out = append(out, tag)
		}
	}
	addBoth := func(tag string) {
		add(tag)
		add(strings.ReplaceAll(tag, "-", "_"))
		add(strings.ReplaceAll(tag, "_", "-"))
	}
	addBoth(raw)
	parts := tagSeparator.Split(raw, -1)
	base := strings.ToLower(parts[0])
	if base == "zh" {
		hant := false
		for _, s := range parts[1:] {
			switch strings.ToLower(s) {
			case "tw", "hk", "mo", "hant":
				hant = true
			}
		}
		tags := []string{"zh-CN", "zh-Hans", "zh"}
		if hant {
			tags = []string{"zh-TW", "zh-Hant", "zh-HK", "zh"}
		}
		for _, t := range tags {
			addBoth(t)
		}
	} else if len(parts) > 1 {
		add(base)
	}
	return out
}

func readJSONMap(path string) map[string]string {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var j map[string]any
	if json.Unmarshal(b, &j) != nil || j == nil {
		return nil
	}
	m := make(map[string]string, len(j))
	for k, v := range j {
		m[k] = str(v)
	}
	return m
}

type localeKey struct{ dir, language string }

var (
	localesMu sync.Mutex
	locales   = map[localeKey]map[string]string{}
)

// Translate gives text in language from the plugin's locale files, or text
// itself without a translation. Files are read once until ClearLocales.
func Translate(dir, language, text string) string {
	if text == "" || dir == "" {
		return text
	}
	localesMu.Lock()
	k := localeKey{dir, language}
	m, ok := locales[k]
	if !ok {
		m = LoadLocale(dir, language)
		locales[k] = m
	}
	localesMu.Unlock()
	if t, ok := m[text]; ok {
		return t
	}
	return text
}

// ClearLocales forgets the files read for a plugin folder, or for all of
// them when dir is empty.
func ClearLocales(dir string) {
	localesMu.Lock()
	defer localesMu.Unlock()
	for k := range locales {
		if dir == "" || k.dir == dir {
			delete(locales, k)
		}
	}
}
