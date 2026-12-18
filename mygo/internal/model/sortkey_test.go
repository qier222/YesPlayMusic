package model

import (
	"slices"
	"strings"
	"testing"
)

func sorted(names ...string) []string {
	SortByText(names, func(s string) string { return s }, false)
	return names
}

func TestSortByPinyin(t *testing.T) {
	for _, c := range []struct{ in, want []string }{
		{[]string{"王菲", "阿信", "林俊杰", "蔡依林"}, []string{"阿信", "蔡依林", "林俊杰", "王菲"}},
		// ai, chen yi xun, fan te xi, ye hui mei, zhou jie lun
		{[]string{"周杰倫", "陳奕迅", "愛", "葉惠美", "范特西"}, []string{"愛", "陳奕迅", "范特西", "葉惠美", "周杰倫"}},
		// chong qing, not zhong qing; yin yue after yin hang, not yin le
		{[]string{"稻香", "重庆森林", "音乐", "银行", "长安"}, []string{"长安", "重庆森林", "稻香", "银行", "音乐"}},
		{
			[]string{"Cherry", "陈", "banana", "白", "apple", "爱", "Delta", "稻"},
			[]string{"爱", "apple", "白", "banana", "陈", "Cherry", "稻", "Delta"},
		},
		{[]string{"banana", "Apple", "cherry", "apple", "BANANA"}, []string{"Apple", "apple", "BANANA", "banana", "cherry"}},
		{[]string{"柏", "百", "白"}, []string{"柏", "白", "百"}},
	} {
		if got := sorted(slices.Clone(c.in)...); !slices.Equal(got, c.want) {
			t.Errorf("%q sorted to %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSortSpacesAndOtherScripts(t *testing.T) {
	got := sorted("  七里香  ", "阿信", "  Apple", "apple  ", "   ", "")
	if strings.TrimSpace(got[0]+got[1]) != "" || !slices.Equal(got[2:], []string{"阿信", "  Apple", "apple  ", "  七里香  "}) {
		t.Errorf("got %q", got)
	}
	got = sorted("🎵 Music", "사랑", "あいう", "七里香", "1989", "!Intro", "Alpha")
	at := func(s string) int { return slices.Index(got, s) }
	if !(at("!Intro") < at("1989") && at("1989") < at("Alpha") && at("Alpha") < at("七里香") && at("七里香") < at("あいう")) {
		t.Errorf("got %q", got)
	}
}

func TestSortKeepsTiesInOrder(t *testing.T) {
	type record struct {
		name string
		id   int
	}
	for _, descending := range []bool{false, true} {
		var records []record
		for i := range 60 {
			name := "安静"
			if i%2 == 0 {
				name = "七里香"
			}
			records = append(records, record{name, i})
		}
		SortByText(records, func(r record) string { return r.name }, descending)
		first, last := "安静", "七里香"
		if descending {
			first, last = last, first
		}
		if records[0].name != first || records[59].name != last {
			t.Errorf("descending %v: %v first, %v last", descending, records[0], records[59])
		}
		prev := map[string]int{"安静": -1, "七里香": -1}
		for _, r := range records {
			if r.id < prev[r.name] {
				t.Fatalf("descending %v: ties out of order", descending)
			}
			prev[r.name] = r.id
		}
	}
}

func TestSortInitial(t *testing.T) {
	for in, want := range map[string]string{"apple": "A", "周杰伦": "Z", "陳奕迅": "C", "1989": "#", "": "#", "あい": "#"} {
		if got := SortInitial(in); got != want {
			t.Errorf("%q is under %q, want %q", in, got, want)
		}
	}
}
