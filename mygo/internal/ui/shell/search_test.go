package shell_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
)

// With no plugin chosen, the search looks in the library.
func TestSearchLooksInTheLibrary(t *testing.T) {
	w := open(t)
	w.Key(ui.Cmd, ui.KeyF)
	w.until(func() bool { return w.Focused("搜索歌曲、专辑、歌手和歌单") })
	w.Type("song 42")
	w.Key(0, ui.KeyEnter)
	w.until(func() bool { return w.HasExactText("Song 42") })
	if w.HasText("这个插件不支持搜索") {
		t.Error("the library was not searched")
	}
}

// Suggestions fade in as they come down to their place, in 120 ms, and go at
// once.
func TestSuggestionsComeIn(t *testing.T) {
	w := withSource(t, shop+`export function suggest({ query }) { return [query + "一", query + "二"]; }`)
	w.Key(ui.Cmd, ui.KeyF)
	w.wait(time.Second)
	w.Type("词")
	name := l10n.SearchSuggestions()
	// light is how light the panel is, in the room over its first row.
	light := func(r ui.Rect) float32 {
		c := w.Image().RGBAAt(int(r.X+r.W/2), int(r.Y)+4)
		return float32(c.R)
	}
	var first ui.Rect
	w.until(func() bool {
		r, ok := w.shown(name)
		first = r
		return ok
	})
	var tops, lights []float32
	for range 3 {
		r, ok := w.shown(name)
		if !ok {
			t.Fatal("the suggestions went")
		}
		tops, lights = append(tops, r.Y), append(lights, light(r))
		w.step(40 * time.Millisecond)
	}
	w.step(200 * time.Millisecond)
	end, _ := w.shown(name)
	if from := end.Y - first.Y; from < 1 || from > 4.01 {
		t.Errorf("they come from %v over their place", from)
	}
	for i := 1; i < len(tops); i++ {
		if tops[i] <= tops[i-1] || lights[i] <= lights[i-1] {
			t.Errorf("their tops were %v and their lights %v", tops, lights)
		}
	}
	if light(end) <= lights[0] {
		t.Errorf("they were as light as %v, and are in the end %v", lights[0], light(end))
	}
	w.Key(0, ui.KeyEscape)
	w.step(time.Millisecond)
	if _, ok := w.shown(name); ok {
		t.Error("they still show as they close")
	}
}
