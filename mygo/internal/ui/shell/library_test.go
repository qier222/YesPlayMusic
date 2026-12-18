package shell_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestListMakesOnlyTheRowsInView(t *testing.T) {
	w := open(t)
	if w.HasExactText("Song 30") {
		t.Error("made a row far below")
	}
	at := w.middle("Song 1")
	for range 10 {
		w.Wheel(at, 0, 200, true, 0)
		w.step(16 * time.Millisecond)
	}
	if !w.HasExactText("Song 36") || w.HasExactText("Song 1") {
		t.Errorf("scrolled to %q", w.Texts())
	}
}

func TestListKeepsItsPlace(t *testing.T) {
	w := open(t)
	w.Wheel(w.middle("Song 1"), 0, 800, true, 0)
	w.step(time.Second)
	before, _ := w.Find("Song 20")
	// The library opens on its first tab, as the rail always goes there.
	for _, page := range []string{"搜索", "音乐库", "歌曲"} {
		if err := w.Click(page); err != nil {
			t.Fatal(err)
		}
		w.step(time.Second)
	}
	if after, ok := w.Find("Song 20"); !ok || after.Y != before.Y {
		t.Errorf("Song 20 was at %v and is at %v", before, after)
	}
}

func TestDoubleClickPausesTheCurrentSong(t *testing.T) {
	w := playing(t)
	row := w.along("Artist", 0.5, 0.5) // the first one, of Song 1
	w.ClickCount(row, 2)
	if !w.engine.paused {
		t.Error("goes on")
	}
	w.ClickCount(row, 2)
	if w.engine.paused || w.engine.load != 1 {
		t.Error("does not go on where it was")
	}
}

func TestClickDoesNotPlay(t *testing.T) {
	w := open(t)
	w.ClickAt(w.middle("Song 2"))
	if w.engine.loaded != "" {
		t.Errorf("plays %q", w.engine.loaded)
	}
}

func TestScrubberGoesToAPlace(t *testing.T) {
	w := open(t)
	// The ruler is right of the list: its last tick is the end.
	w.ClickAt(ui.Point{X: width - 24 - 44 + 10, Y: 170 + 24 + 55*9.786 + 1})
	w.step(time.Second)
	if !w.HasExactText("Song 60") {
		t.Errorf("did not get to the end: %q", w.Texts())
	}
}

// In development MyGo notes misuses of signals, which show old values or
// rebuild what should stay.
func TestSignalsAreUsedWell(t *testing.T) {
	w := playing(t)
	for _, page := range []string{"设置", "搜索", "音乐库"} {
		if err := w.Click(page); err != nil {
			t.Fatal(err)
		}
		w.step(time.Second)
	}
	for name, notes := range map[string][]string{
		"untracked reads": w.Untracked(), "memos of views gone": w.DisposedMemos(),
		"writes in computations": w.OwnedWrites(), "effects that follow nothing": w.StaticEffects(),
	} {
		if len(notes) != 0 {
			t.Errorf("%s: %q", name, notes)
		}
	}
}

// A song's menu opens just past the pointer, as Flutter's does.
func TestMenuOpensBesideThePointer(t *testing.T) {
	w := open(t)
	at := w.middle("Song 3")
	w.RightClickAt(at)
	w.step(300 * time.Millisecond)
	var panel ui.Rect
	for _, a := range w.AccessAll() {
		switch {
		case a.Role == ui.RoleMenu:
			panel = a.Bounds
			if panel.X != at.X+2 || panel.Y != at.Y+2 {
				t.Errorf("the menu is at %v, the pointer at %v", panel, at)
			}
		case a.Role == ui.RoleMenuItem && panel.W > 0:
			// Its border takes room, as a Flutter decoration's: 1, then 6.
			if a.Bounds.X != panel.X+7 {
				t.Errorf("the first item is at %v in %v", a.Bounds, panel)
			}
			return
		}
	}
	t.Errorf("no menu: %q", w.Texts())
}
