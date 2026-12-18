// Package l10n holds the texts of the interface, in the languages of the arb
// files in arb/ (app_zh.arb is the template, as in the Flutter version).
package l10n

import (
	"embed"
	"encoding/json"
	"fmt"
	"path"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

const (
	AppName   = "YesPlayMusic"
	Coverflow = "Coverflow"
)

//go:embed arb/*.arb
var arbs embed.FS

// Language is one the interface can be shown in.
type Language struct {
	// Code is kept in prefs.json, as in the Flutter app.
	Code string
	// Native is the name in the language itself; empty for the system's.
	Native string
	// BCP47 is told to plugins; empty for the system's.
	BCP47 string
}

// System follows the language of the system.
const System = "system"

// Languages lists the choices of the language setting, in Flutter's order.
var Languages = []Language{
	{System, "", ""},
	{"zh", "简体中文", "zh-CN"},
	{"zh_Hant", "繁體中文", "zh-TW"},
	{"en", "English", "en"},
	{"ja", "日本語", "ja"},
	{"ko", "한국어", "ko"},
	{"fr", "Français", "fr"},
	{"de", "Deutsch", "de"},
	{"es", "Español", "es"},
	{"ru", "Русский", "ru"},
	{"pt", "Português", "pt"},
	{"id", "Bahasa Indonesia", "id"},
	{"it", "Italiano", "it"},
	{"tr", "Türkçe", "tr"},
	{"vi", "Tiếng Việt", "vi"},
	{"th", "ไทย", "th"},
	{"pl", "Polski", "pl"},
	{"nl", "Nederlands", "nl"},
}

type catalog struct {
	lang  string
	texts map[string]string
}

var current atomic.Pointer[catalog]

func init() { Set("zh") }

// Load reads the texts of a language from its arb file.
func Load(lang string) (map[string]string, error) {
	b, err := arbs.ReadFile(path.Join("arb", "app_"+lang+".arb"))
	if err != nil {
		return nil, err
	}
	var raw map[string]any
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, err
	}
	texts := make(map[string]string, len(raw))
	for k, v := range raw {
		if s, ok := v.(string); ok && !strings.HasPrefix(k, "@") {
			texts[k] = s
		}
	}
	for k, v := range goOnly[lang] {
		texts[k] = v
	}
	return texts, nil
}

// Set shows the interface in a language, by its code; System or an unknown
// code picks by the system's languages, as Resolve does.
func Set(code string) {
	lang := code
	if _, err := arbs.ReadFile(path.Join("arb", "app_"+lang+".arb")); err != nil || code == System {
		lang = Resolve(SystemLanguages())
	}
	texts, err := Load(lang)
	if err != nil {
		panic(err)
	}
	current.Store(&catalog{lang, texts})
}

// Current is the code of the language shown, never System.
func Current() string { return current.Load().lang }

// BCP47 is the tag of the language shown, for plugins.
func BCP47() string {
	switch lang := Current(); lang {
	case "zh":
		return "zh-CN"
	case "zh_Hant":
		return "zh-TW"
	default:
		return lang
	}
}

// Resolve picks the language for a list of the system's, as BCP-47 or POSIX
// tags: Traditional Chinese by script or region, else the first supported,
// else English.
func Resolve(tags []string) string {
	for _, tag := range tags {
		parts := strings.FieldsFunc(strings.SplitN(tag, ".", 2)[0], func(r rune) bool { return r == '-' || r == '_' })
		if len(parts) == 0 {
			continue
		}
		lang := strings.ToLower(parts[0])
		if lang == "zh" {
			for _, p := range parts[1:] {
				switch strings.ToLower(p) {
				case "hant", "tw", "hk", "mo":
					return "zh_Hant"
				}
			}
			return "zh"
		}
		for _, l := range Languages[1:] {
			if l.Code == lang {
				return lang
			}
		}
	}
	return "en"
}

func t(key string) string {
	if s, ok := current.Load().texts[key]; ok {
		return s
	}
	return key
}

// f fills the {name} placeholders of a text with pairs of name and value,
// choosing the form of each {name, plural, ...} by the value.
func f(key string, pairs ...string) string {
	s := t(key)
	for i := 0; i+1 < len(pairs); i += 2 {
		s = plurals(s, pairs[i], pairs[i+1])
		s = strings.ReplaceAll(s, "{"+pairs[i]+"}", pairs[i+1])
	}
	return s
}

// plurals replaces each {name, plural, =1{…} one{…} other{…}} of s with
// the form for value.
func plurals(s, name, value string) string {
	head := "{" + name + ", plural,"
	for {
		start := strings.Index(s, head)
		if start < 0 {
			return s
		}
		end, forms := start+len(head), map[string]string{}
		for {
			for end < len(s) && s[end] == ' ' {
				end++
			}
			if end >= len(s) || s[end] == '}' {
				break
			}
			open := strings.IndexByte(s[end:], '{')
			if open < 0 {
				return s
			}
			sel := strings.TrimSpace(s[end : end+open])
			depth, j := 0, end+open
			for ; j < len(s); j++ {
				if s[j] == '{' {
					depth++
				} else if s[j] == '}' {
					if depth--; depth == 0 {
						break
					}
				}
			}
			if j >= len(s) {
				return s
			}
			forms[sel] = s[end+open+1 : j]
			end = j + 1
		}
		n, _ := strconv.Atoi(value)
		form, ok := forms["="+value]
		if !ok {
			if form, ok = forms[pluralCategory(Current(), n)]; !ok {
				form = forms["other"]
			}
		}
		s = s[:start] + form + s[min(end+1, len(s)):]
	}
}

// pluralCategory is the CLDR plural category of a whole number.
func pluralCategory(lang string, n int) string {
	n10, n100 := n%10, n%100
	switch lang {
	case "ru":
		switch {
		case n10 == 1 && n100 != 11:
			return "one"
		case n10 >= 2 && n10 <= 4 && (n100 < 12 || n100 > 14):
			return "few"
		}
		return "many"
	case "pl":
		switch {
		case n == 1:
			return "one"
		case n10 >= 2 && n10 <= 4 && (n100 < 12 || n100 > 14):
			return "few"
		}
		return "many"
	case "fr", "pt":
		if n == 0 || n == 1 {
			return "one"
		}
	default:
		if n == 1 {
			return "one"
		}
	}
	return "other"
}

func num(n int) string { return strconv.Itoa(n) }

// From says where the queue came from.
func FromPrefix() string { return t("npFromPrefix") }

// Minutes counts minutes.
func Minutes(n int) string { return f("sleepMinutes", "n", num(n)) }

// SleepingIn says when the music stops.
func SleepingIn(minutes int) string { return f("toastSleepIn", "n", num(minutes)) }

// SleepOffLeft is for turning the sleep timer off with a time left.
func SleepOffLeft(left time.Duration) string {
	sec := int(left.Seconds())
	clock := fmt.Sprintf("%02d:%02d", sec/60, sec%60)
	if h := sec / 3600; h > 0 {
		clock = fmt.Sprintf("%d:%02d:%02d", h, sec/60%60, sec%60)
	}
	return SleepOff() + " · " + f("sleepLeft", "time", clock)
}

// Month names a month of a year.
func Month(year int, month time.Month) string {
	return f("dateYearMonth", "year", num(year), "month", num(int(month)))
}

// LongDuration says about how long something takes.
func LongDuration(d time.Duration) string {
	if d >= time.Hour {
		return f("durationHours", "count", num(int(d.Round(time.Hour).Hours())))
	}
	return f("durationMinutes", "count", num(int(d.Round(time.Minute).Minutes())))
}

// Clock writes a time of a song, as 3:07.
func Clock(d time.Duration) string {
	sec := int(d.Round(time.Second).Seconds())
	return fmt.Sprintf("%d:%02d", sec/60, sec%60)
}

// Date says when something happened, by the day, as seen at now.
func Date(when, now time.Time) string {
	if when.IsZero() {
		return ""
	}
	day := func(t time.Time) time.Time { return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC) }
	switch days := int(day(now).Sub(day(when)).Hours() / 24); {
	case days == 0:
		return t("timeToday")
	case days == 1:
		return t("timeYesterday")
	case days > 1 && days < 7:
		return TimeDaysAgo(days)
	case when.Year() == now.Year():
		return f("dateMonthDay", "month", num(int(when.Month())), "day", num(when.Day()))
	}
	return f("dateYearMonthDay", "year", num(when.Year()), "month", num(int(when.Month())), "day", num(when.Day()))
}

// WebSignInTitle is over the web page a plugin signs in on.
func WebSignInTitle(name string) string { return SignInDialogTitle(name) }

// SimilarQueueName names the queue of songs like one.
func SimilarQueueName(title string) string { return f("toastSimilarQueueName", "title", title) }

// StorageAPI is the size of the request cache.
func StorageAPI(size string) string { return f("storageApi", "size", size) }

// CommentLength is how long a comment is, of the most it may be.
func CommentLength(n, limit int) string { return strconv.Itoa(n) + " / " + strconv.Itoa(limit) }

// CountCommentsShort is how many comments a song has, shortened as the plays
// of a song are.
func CountCommentsShort(n int) string { return f("countComments", "count", ShortCount(n)) }

// goOnly holds texts the Go app shows that the Flutter app has no key for.
var goOnly = map[string]map[string]string{
	"zh":      {"progress": "播放进度", "volume": "音量", "portInUse": "端口已被占用"},
	"zh_Hant": {"progress": "播放進度", "volume": "音量", "portInUse": "連接埠已被占用"},
	"en":      {"progress": "Progress", "volume": "Volume", "portInUse": "the port is already in use"},
	"ja":      {"progress": "再生位置", "volume": "音量", "portInUse": "ポートはすでに使用されています"},
	"ko":      {"progress": "재생 위치", "volume": "볼륨", "portInUse": "포트가 이미 사용 중입니다"},
	"fr":      {"progress": "Progression", "volume": "Volume", "portInUse": "le port est déjà utilisé"},
	"de":      {"progress": "Fortschritt", "volume": "Lautstärke", "portInUse": "Der Port wird bereits verwendet"},
	"es":      {"progress": "Progreso", "volume": "Volumen", "portInUse": "el puerto ya está en uso"},
	"ru":      {"progress": "Прогресс", "volume": "Громкость", "portInUse": "порт уже занят"},
	"pt":      {"progress": "Progresso", "volume": "Volume", "portInUse": "a porta já está em uso"},
	"id":      {"progress": "Progres", "volume": "Volume", "portInUse": "port sudah digunakan"},
	"it":      {"progress": "Avanzamento", "volume": "Volume", "portInUse": "la porta è già in uso"},
	"tr":      {"progress": "İlerleme", "volume": "Ses", "portInUse": "bağlantı noktası zaten kullanılıyor"},
	"vi":      {"progress": "Tiến độ", "volume": "Âm lượng", "portInUse": "cổng đang được sử dụng"},
	"th":      {"progress": "ความคืบหน้า", "volume": "ระดับเสียง", "portInUse": "พอร์ตนี้ถูกใช้งานอยู่แล้ว"},
	"pl":      {"progress": "Postęp", "volume": "Głośność", "portInUse": "port jest już zajęty"},
	"nl":      {"progress": "Voortgang", "volume": "Volume", "portInUse": "de poort is al in gebruik"},
}

func Progress() string { return t("progress") }
func Volume() string   { return t("volume") }

// PortInUse is why the MCP server can't listen where another program does.
func PortInUse() string { return t("portInUse") }
