package l10n

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// SystemLanguages lists the languages the user reads, most preferred first;
// the app sets it to what the system says.
var SystemLanguages = func() []string { return nil }

// Greeting is said by the time of day.
func Greeting(at time.Time) string {
	switch h := at.Hour(); {
	case h < 5:
		return t("greetingLateNight")
	case h < 11:
		return t("greetingMorning")
	case h < 13:
		return t("greetingNoon")
	case h < 18:
		return t("greetingAfternoon")
	}
	return t("greetingEvening")
}

// GreetingTo is Greeting to someone, whose name may be unknown.
func GreetingTo(at time.Time, name string) string {
	if name == "" {
		return Greeting(at)
	}
	if lang := Current(); strings.HasPrefix(lang, "zh") || strings.HasPrefix(lang, "ja") {
		return Greeting(at) + "，" + name
	}
	return Greeting(at) + ", " + name
}

// CommentTime is when a comment was written.
func CommentTime(when, now time.Time) string {
	if when.IsZero() {
		return ""
	}
	switch d := now.Sub(when); {
	case d < time.Minute:
		return t("timeJustNow")
	case d < time.Hour:
		return f("timeMinutesAgo", "count", num(int(d.Minutes())))
	case d < 24*time.Hour:
		return f("timeHoursAgo", "count", num(int(d.Hours())))
	case d < 30*24*time.Hour:
		return TimeDaysAgo(int(d.Hours() / 24))
	case when.Year() == now.Year():
		return f("dateMonthDay", "month", num(int(when.Month())), "day", num(when.Day()))
	}
	return f("dateYearMonthDay", "year", num(when.Year()), "month", num(int(when.Month())), "day", num(when.Day()))
}

// separators are the decimal and grouping marks of each language, by CLDR.
var separators = map[string][2]string{
	"zh": {".", ","}, "zh_Hant": {".", ","}, "en": {".", ","}, "ja": {".", ","},
	"ko": {".", ","}, "th": {".", ","}, "fr": {",", " "}, "de": {",", "."},
	"es": {",", "."}, "ru": {",", " "}, "pt": {",", "."}, "id": {",", "."},
	"it": {",", "."}, "tr": {",", "."}, "vi": {",", "."}, "pl": {",", " "},
	"nl": {",", "."},
}

func marks() [2]string {
	if m, ok := separators[Current()]; ok {
		return m
	}
	return [2]string{".", ","}
}

// Count writes a number with its thousands apart, as 1,234, the way the
// language groups digits.
func Count(n int) string {
	digits := strconv.Itoa(n)
	neg := strings.HasPrefix(digits, "-")
	digits = strings.TrimPrefix(digits, "-")
	group := marks()[1]
	// Spanish and Polish leave four-digit numbers whole.
	if (Current() == "es" || Current() == "pl") && len(digits) <= 4 {
		group = ""
	}
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	for i := range len(digits) {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteString(group)
		}
		b.WriteByte(digits[i])
	}
	return b.String()
}

// decimal writes v with at most one decimal, in the language's marks.
func decimal(v float64, keep bool) string {
	s := strconv.FormatFloat(math.Round(v*10)/10, 'f', 1, 64)
	if !keep {
		s = strings.TrimSuffix(s, ".0")
	}
	return strings.Replace(s, ".", marks()[0], 1)
}

// compact holds the short forms of thousands, millions and billions of
// the languages without myriads, by CLDR; "" leaves a number whole.
var compact = map[string][3]string{
	"en": {"K", "M", "B"},
	"fr": {" k", " M", " Md"},
	"de": {"", " Mio.", " Mrd."},
	"es": {" mil", " M", " mil M"},
	"ru": {" тыс.", " млн", " млрд"},
	"pt": {" mil", " mi", " bi"},
	"id": {" rb", " jt", " M"},
	"it": {"", " Mln", " Mrd"},
	"tr": {" B", " Mn", " Mr"},
	"vi": {" N", " Tr", " T"},
	"th": {"K", "M", "B"},
	"pl": {" tys.", " mln", " mld"},
	"nl": {"K", " mln.", " mld."},
}

// ShortCount writes a large play or comment count short: 万 and 亿 in
// Chinese and Japanese, 만 and 억 in Korean, K, M and B in English, and
// each other language's own short forms.
func ShortCount(n int) string {
	one := func(v float64) string {
		if v >= 10 {
			return strconv.Itoa(int(math.Round(v)))
		}
		return decimal(v, false)
	}
	myriad := map[string][2]string{"zh": {" 万", " 亿"}, "zh_Hant": {" 萬", " 億"}, "ja": {"万", "億"}, "ko": {"만", "억"}}
	if m, ok := myriad[Current()]; ok {
		switch {
		case n >= 100000000:
			return one(float64(n)/1e8) + m[1]
		case n >= 10000:
			return one(float64(n)/1e4) + m[0]
		}
		return strconv.Itoa(n)
	}
	units, ok := compact[Current()]
	if !ok {
		units = compact["en"]
	}
	switch {
	case n >= 1e9:
		return one(float64(n)/1e9) + units[2]
	case n >= 1e6:
		return one(float64(n)/1e6) + units[1]
	case n >= 1e3 && units[0] != "":
		return one(float64(n)/1e3) + units[0]
	}
	return strconv.Itoa(n)
}

// Bytes is a size on disk, in MB or GB, in the language's decimal mark.
func Bytes(n int64) string {
	if gb := float64(n) / (1 << 30); gb >= 1 {
		return decimal(gb, true) + " GB"
	}
	mb := float64(n) / (1 << 20)
	if mb < 10 {
		return decimal(mb, true) + " MB"
	}
	return fmt.Sprintf("%.0f MB", mb)
}

// dates holds what the home page's date line is made of in each language:
// the CLDR MMMMEEEEd pattern (M month, D day, W weekday), the months, as
// they stand in a date, and the weekdays from Sunday.
var dates = map[string]struct {
	pattern  string
	months   string
	weekdays string
}{
	"zh":      {"M月D日W", "", "星期日 星期一 星期二 星期三 星期四 星期五 星期六"},
	"zh_Hant": {"M月D日 W", "", "星期日 星期一 星期二 星期三 星期四 星期五 星期六"},
	"ja":      {"M月D日W", "", "日曜日 月曜日 火曜日 水曜日 木曜日 金曜日 土曜日"},
	"ko":      {"M월 D일 W", "", "일요일 월요일 화요일 수요일 목요일 금요일 토요일"},
	"en":      {"W, M D", "January February March April May June July August September October November December", "Sunday Monday Tuesday Wednesday Thursday Friday Saturday"},
	"fr":      {"W D M", "janvier février mars avril mai juin juillet août septembre octobre novembre décembre", "dimanche lundi mardi mercredi jeudi vendredi samedi"},
	"de":      {"W, D. M", "Januar Februar März April Mai Juni Juli August September Oktober November Dezember", "Sonntag Montag Dienstag Mittwoch Donnerstag Freitag Samstag"},
	"es":      {"W, D de M", "enero febrero marzo abril mayo junio julio agosto septiembre octubre noviembre diciembre", "domingo lunes martes miércoles jueves viernes sábado"},
	"ru":      {"W, D M", "января февраля марта апреля мая июня июля августа сентября октября ноября декабря", "воскресенье понедельник вторник среда четверг пятница суббота"},
	"pt":      {"W, D de M", "janeiro fevereiro março abril maio junho julho agosto setembro outubro novembro dezembro", "domingo segunda-feira terça-feira quarta-feira quinta-feira sexta-feira sábado"},
	"id":      {"W, D M", "Januari Februari Maret April Mei Juni Juli Agustus September Oktober November Desember", "Minggu Senin Selasa Rabu Kamis Jumat Sabtu"},
	"it":      {"W D M", "gennaio febbraio marzo aprile maggio giugno luglio agosto settembre ottobre novembre dicembre", "domenica lunedì martedì mercoledì giovedì venerdì sabato"},
	"tr":      {"D M W", "Ocak Şubat Mart Nisan Mayıs Haziran Temmuz Ağustos Eylül Ekim Kasım Aralık", "Pazar Pazartesi Salı Çarşamba Perşembe Cuma Cumartesi"},
	"vi":      {"W, D M", "tháng_1 tháng_2 tháng_3 tháng_4 tháng_5 tháng_6 tháng_7 tháng_8 tháng_9 tháng_10 tháng_11 tháng_12", "Chủ_Nhật Thứ_Hai Thứ_Ba Thứ_Tư Thứ_Năm Thứ_Sáu Thứ_Bảy"},
	"th":      {"Wที่ D M", "มกราคม กุมภาพันธ์ มีนาคม เมษายน พฤษภาคม มิถุนายน กรกฎาคม สิงหาคม กันยายน ตุลาคม พฤศจิกายน ธันวาคม", "วันอาทิตย์ วันจันทร์ วันอังคาร วันพุธ วันพฤหัสบดี วันศุกร์ วันเสาร์"},
	"pl":      {"W, D M", "stycznia lutego marca kwietnia maja czerwca lipca sierpnia września października listopada grudnia", "niedziela poniedziałek wtorek środa czwartek piątek sobota"},
	"nl":      {"W D M", "januari februari maart april mei juni juli augustus september oktober november december", "zondag maandag dinsdag woensdag donderdag vrijdag zaterdag"},
}

// HomeDate is the day over the greeting, as 12月15日星期二 or
// Tuesday, December 15.
func HomeDate(at time.Time) string {
	d, ok := dates[Current()]
	if !ok {
		d = dates["en"]
	}
	month := strconv.Itoa(int(at.Month()))
	if d.months != "" {
		month = strings.ReplaceAll(strings.Fields(d.months)[at.Month()-1], "_", " ")
	}
	weekday := strings.ReplaceAll(strings.Fields(d.weekdays)[at.Weekday()], "_", " ")
	var b strings.Builder
	for _, r := range d.pattern {
		switch r {
		case 'M':
			b.WriteString(month)
		case 'D':
			b.WriteString(strconv.Itoa(at.Day()))
		case 'W':
			b.WriteString(weekday)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
