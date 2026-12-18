package shell_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// dropdown finds the button that opens the choices of label: what opens the
// hint about it has the same name.
func (w *window) dropdown(label string) (at ui.Rect, shows bool) {
	for _, a := range w.AccessAll() {
		if a.Name == label && a.Role != ui.RoleText && a.Bounds.W >= 160 {
			return a.Bounds, !a.Offscreen
		}
	}
	return ui.Rect{}, false
}

// choices are the panel of the dropdown that shows, and what is in it.
func (w *window) choices() (panel ui.Rect, items []ui.AccessInfo) {
	for _, a := range w.AccessAll() {
		switch a.Role {
		case ui.RoleMenu, ui.RoleList:
			panel = a.Bounds
		case ui.RoleMenuItem, ui.RoleListItem:
			items = append(items, a)
		}
	}
	return panel, items
}

const (
	dropGap    = 8
	dropMargin = 8
	dropMost   = 320
	dropRow    = 34
	dropPad    = 7
)

// wantDropdown tells what is wrong with where the dropdown of label shows.
func (w *window) wantDropdown(win ui.Size, name, label, chosen string, count int) {
	w.t.Helper()
	b, _ := w.dropdown(label)
	p, items := w.choices()
	if p.H == 0 || len(items) != count {
		w.t.Errorf("%s: %d choices in %v, want %d", name, len(items), p, count)
		return
	}
	bad := func(format string, args ...any) {
		w.t.Helper()
		w.t.Errorf("%s: button %v, panel %v: %s", name, b, p, fmt.Sprintf(format, args...))
	}
	near := func(a, b float32) bool { return max(a-b, b-a) <= 0.6 }
	if p.Y < b.Y+b.H && p.Y+p.H > b.Y && p.X < b.X+b.W && p.X+p.W > b.X {
		bad("it covers the button")
	}
	if p.X < dropMargin-0.1 || p.Y < dropMargin-0.1 || p.X+p.W > win.Width-dropMargin+0.1 || p.Y+p.H > win.Height-dropMargin+0.1 {
		bad("it leaves the window %v", win)
	}
	whole := float32(2*dropPad + dropRow*count)
	below, above := win.Height-dropMargin-b.Y-b.H-dropGap, b.Y-dropGap-dropMargin
	up := min(whole, dropMost) > below && above > below
	if up && !near(p.Y+p.H, b.Y-dropGap) || !up && !near(p.Y, b.Y+b.H+dropGap) {
		bad("it is not %d from the button, up: %v", dropGap, up)
	}
	left := b.X
	if left+p.W > win.Width-dropMargin {
		left = b.X + b.W - p.W
	}
	if !near(p.X, left) {
		bad("its left is not %v", left)
	}
	if room := max(below, above); whole <= min(room, dropMost) {
		if !near(p.H, whole) {
			bad("it is not %v high, with room for all", whole)
		}
	} else if rows := (p.H - 2*dropPad) / dropRow; p.H > dropMost+0.1 || !near((rows-float32(int(rows)))*dropRow, dropRow/2) {
		bad("it shows %v rows", rows)
	}
	for _, it := range items {
		if it.Name == chosen && (it.Bounds.Y < p.Y+dropPad-0.6 || it.Bounds.Y+it.Bounds.H > p.Y+p.H-dropPad+0.6) {
			bad("%q, chosen, is out of sight at %v", chosen, it.Bounds)
		}
	}
}

// Every dropdown opens below its button, or over it where there is more room,
// never on it, and shows what is chosen.
func TestDropdownsOpenBesideTheirButtons(t *testing.T) {
	w := openWith(t, nil, func(a *shell.App) {
		limit := int64(0)
		a.Caches.Limit, a.Caches.SetLimit = func() int64 { return limit }, func(n int64) { limit = n }
	})
	eq := w.playback.Equalizer().Peek()
	eq.Preset = model.PresetCustom
	w.playback.SetEqualizer(eq)
	w.app.Navigation.Go(navigation.Route{Page: navigation.Settings})
	w.wait(time.Second)
	type pick struct {
		label  func() string
		chosen string
		count  int
	}
	picks := []pick{
		{l10n.SettingsLanguage, l10n.LangSystem(), len(l10n.Languages)},
		{l10n.SettingsLibraryDefaultPage, l10n.TabAlbums(), 3},
		{l10n.SettingsReplayGain, l10n.GainModeSmart(), 4},
		{l10n.StorageCacheLimit, l10n.StorageUnlimited(), 6},
		{l10n.SettingsEqualizer, l10n.EqPresetCustom(), 10},
	}
	opened := map[string]int{}
	for _, size := range []ui.Size{{Width: 1280, Height: 800}, {Width: 1440, Height: 900}, {Width: 1920, Height: 1080}, {Width: 1280, Height: 520}} {
		w.Resize(size.Width, size.Height)
		w.wait(time.Second)
		at := ui.Point{X: size.Width / 2, Y: size.Height / 2}
		w.Scroll(at, 0, -5000)
		w.wait(time.Second)
		for scrolled := 0; scrolled <= 300; scrolled += 100 {
			for _, c := range picks {
				b, shows := w.dropdown(c.label())
				if !shows || b.Y < 170 || b.Y+b.H > size.Height-100 {
					continue // not all in view, or under the player
				}
				name := fmt.Sprintf("%s, %vx%v, scrolled %d", c.label(), size.Width, size.Height, scrolled)
				w.MoveTo(b.Center())
				w.ClickAt(b.Center())
				w.wait(400 * time.Millisecond)
				w.wantDropdown(size, name, c.label(), c.chosen, c.count)
				p, _ := w.choices()
				t.Logf("%s | button %.0f,%.0f %.0fx%.0f | panel %.0f,%.0f %.0fx%.0f", name, b.X, b.Y, b.W, b.H, p.X, p.Y, p.W, p.H)
				opened[c.label()]++
				w.Key(0, ui.KeyEscape)
				w.wait(400 * time.Millisecond)
			}
			w.MoveTo(at)
			w.Scroll(at, 0, 100)
			w.wait(500 * time.Millisecond)
		}
	}
	for _, c := range picks {
		if opened[c.label()] < 4 {
			t.Errorf("%s was opened %d times", c.label(), opened[c.label()])
		}
	}
}

// The choices scroll, by the wheel and as the keys move, and the page under
// them does not.
func TestDropdownsScrollAlone(t *testing.T) {
	w := open(t)
	w.Resize(1280, 800)
	w.app.Navigation.Go(navigation.Route{Page: navigation.Settings})
	w.wait(time.Second)
	b, _ := w.dropdown(l10n.SettingsLanguage())
	w.MoveTo(b.Center())
	w.ClickAt(b.Center())
	w.wait(400 * time.Millisecond)
	still := func(what string) {
		t.Helper()
		if now, _ := w.dropdown(l10n.SettingsLanguage()); now != b {
			t.Errorf("%s: the button went from %v to %v", what, b, now)
		}
	}
	p, items := w.choices()
	first := items[0].Bounds.Y
	for range 12 {
		w.Scroll(p.Center(), 0, 300)
		w.wait(200 * time.Millisecond)
	}
	still("scrolled past the end")
	_, items = w.choices()
	if last := items[len(items)-1].Bounds; max(last.Y+last.H-p.Y-p.H+dropPad, p.Y+p.H-dropPad-last.Y-last.H) > 1 {
		t.Errorf("scrolled to the end, the last choice is at %v in %v", last, p)
	}
	w.Scroll(ui.Point{X: 1000, Y: 400}, 0, 300)
	w.wait(400 * time.Millisecond)
	still("scrolled beside them")
	for range 12 {
		w.Scroll(p.Center(), 0, -300)
		w.wait(200 * time.Millisecond)
	}
	if _, items = w.choices(); items[0].Bounds.Y != first {
		t.Errorf("scrolled back, the first choice is at %v, was at %v", items[0].Bounds.Y, first)
	}
	// The one with the focus always shows, with none of it in the fade.
	for i, key := range append(slices.Repeat([]ui.Key{ui.KeyDown}, len(items)-1), slices.Repeat([]ui.Key{ui.KeyUp}, len(items)-1)...) {
		w.Key(0, key)
		w.wait(100 * time.Millisecond)
		_, r, ok := w.focus()
		fade := float32(dropRow / 2)
		if i == len(items)-2 || i == 2*len(items)-3 {
			fade = 0 // at an end
		}
		if !ok || r.Y < p.Y+dropPad+fade-1 || r.Y+r.H > p.Y+p.H-dropPad-fade+1 {
			t.Errorf("key %d: the focus is at %v in %v", i, r, p)
		}
	}
	still("moved by the keys")
	// A press on the button closes them, as one beside them does.
	for _, at := range []ui.Point{b.Center(), {X: 1000, Y: 700}} {
		if p, _ := w.choices(); p.H == 0 {
			w.ClickAt(b.Center())
			w.wait(400 * time.Millisecond)
		}
		w.ClickAt(at)
		w.wait(400 * time.Millisecond)
		if p, _ := w.choices(); p.H != 0 {
			t.Errorf("a press at %v left the choices", at)
		}
	}
}

// Those of a plugin's settings are the same dropdowns, in a dialog, and all
// of them grow from the side of their button.
func TestDropdownsOfAPlugin(t *testing.T) {
	const ask = `,"settings":[{"key":"a","label":"头"%s},{"key":"b","label":"中"%[1]s},{"key":"c","label":"尾"%[1]s}]`
	options := `,"type":"select","default":"o11","options":[`
	for i := range 12 {
		options += fmt.Sprintf(`{"value":"o%d","label":"选项%d"},`, i, i)
	}
	w := openPlugins(t)
	w.addSource("test.picks", `export const search = () => ({ tracks: [] });`, fmt.Sprintf(ask, options[:len(options)-1]+"]"))
	for _, size := range []ui.Size{{Width: 1280, Height: 800}, {Width: 1440, Height: 900}, {Width: 1920, Height: 1080}} {
		w.Resize(size.Width, size.Height)
		w.wait(4 * time.Second)
		w.clickLast("设置") // of its card
		w.wait(time.Second)
		for _, label := range []string{"头", "中", "尾"} {
			b, shows := w.dropdown(label)
			if !shows {
				t.Fatalf("no dropdown %q in %q", label, w.Texts())
			}
			w.ClickAt(b.Center())
			w.step(40 * time.Millisecond)
			early, _ := w.choices()
			w.wait(400 * time.Millisecond)
			name := fmt.Sprintf("%s, %vx%v", label, size.Width, size.Height)
			w.wantDropdown(size, name, label, "选项11", 12)
			end, _ := w.choices()
			t.Logf("%s | button %.0f,%.0f %.0fx%.0f | panel %.0f,%.0f %.0fx%.0f", name, b.X, b.Y, b.W, b.H, end.X, end.Y, end.W, end.H)
			side, was := end.Y, early.Y
			if end.Y < b.Y {
				side, was = end.Y+end.H, early.Y+early.H
			}
			if early.H >= end.H || max(side-was, was-side) > 0.6 {
				t.Errorf("%s: it grows from %v to %v", name, early, end)
			}
			w.Key(0, ui.KeyEscape)
			w.wait(400 * time.Millisecond)
		}
		w.Key(0, ui.KeyEscape)
		w.wait(time.Second)
	}
}
