package shell_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
)

// around is all that shows at the height of the tabs that order a list, by
// name: the tabs, and what is beside them.
func (w *window) around() (tabs []ui.AccessInfo, all map[string]ui.Rect) {
	all = map[string]ui.Rect{}
	for _, a := range w.AccessAll() {
		if a.Role == ui.RoleTab && a.Bounds.Y > 60 && a.Bounds.X > width/2 {
			tabs = append(tabs, a)
		}
	}
	for _, a := range w.AccessAll() {
		if len(tabs) > 0 && a.Name != "" && a.Role != ui.RoleText && a.Bounds.H < 60 && max(a.Bounds.Y-tabs[0].Bounds.Y, tabs[0].Bounds.Y-a.Bounds.Y) < 30 {
			all[a.Name] = a.Bounds
		}
	}
	return tabs, all
}

// drawn is how far what is light goes across the place of tab, from top to
// bottom in it.
func (w *window) drawn(tab ui.Rect, top, bottom float32) (left, right float32) {
	img := w.Image()
	scale := float32(img.Bounds().Dy()) / height
	left = -1
	for x := int(tab.X*scale) - 8; x < int((tab.X+tab.W)*scale)+8; x++ {
		for y := int((tab.Y + top) * scale); y < int((tab.Y+bottom)*scale); y++ {
			if r, _, _, _ := img.At(x, y).RGBA(); r>>8 > 100 {
				if left < 0 {
					left = float32(x) / scale
				}
				right = float32(x+1) / scale
			}
		}
	}
	return left, right
}

// turnsStill turns the orders by letter round and back, and wants nothing but
// the label and its line to change, at no moment.
func (w *window) turnsStill(where string, orders [][2]string) {
	w.t.Helper()
	for _, o := range orders {
		for _, to := range []string{o[0], o[1], o[0], o[1]} {
			before, all := w.around()
			at := slices.IndexFunc(before, func(a ui.AccessInfo) bool { return a.Name == o[0] || a.Name == o[1] })
			if at < 0 {
				w.t.Fatalf("%s: no %q in %v", where, o, before)
			}
			w.MoveTo(before[at].Bounds.Center())
			w.ClickAt(before[at].Bounds.Center())
			for range 20 {
				now, beside := w.around()
				if len(now) != len(before) || now[at].Name != to {
					w.t.Fatalf("%s: %q became %v, want %q", where, before[at].Name, now, to)
				}
				for i := range now {
					if now[i].Bounds != before[i].Bounds {
						w.t.Errorf("%s: to %q, %q went from %v to %v", where, to, now[i].Name, before[i].Bounds, now[i].Bounds)
					}
				}
				for name, r := range all {
					if b, ok := beside[name]; ok && b != r {
						w.t.Errorf("%s: to %q, %q went from %v to %v", where, to, name, r, b)
					}
				}
				if w.t.Failed() {
					return
				}
				w.step(16 * time.Millisecond)
			}
			tab, _ := w.around()
			r := tab[at].Bounds
			left, right := w.drawn(r, 0, r.H-5)
			if l, r := w.drawn(r, r.H-2, r.H); max(l-left, left-l, r-right, right-r) > 2 {
				w.t.Errorf("%s: the line under %q is from %v to %v, its text from %v to %v", where, to, l, r, left, right)
			}
		}
	}
}

// Turning an order round changes its label, which is not as wide in every
// language: nothing beside it moves.
func TestTurningAnOrderRoundMovesNothing(t *testing.T) {
	for _, l := range l10n.Languages {
		if l.Code == l10n.System {
			continue
		}
		t.Run(l.Code, func(t *testing.T) {
			songs := open(t)
			songs.settings.SetLang(l.Code)
			songs.wait(time.Second)
			byTitle := [2]string{l10n.SortTitleAZ(), l10n.SortTitleZA()}
			byAlbum := [2]string{l10n.SortAlbumAZ(), l10n.SortAlbumZA()}
			songs.turnsStill("the songs", [][2]string{byTitle, {l10n.SortArtistAZ(), l10n.SortArtistZA()}, byAlbum})

			l10n.Set("zh")
			list := playlistPage(t, newManage("Alpha", "Beta"))
			list.settings.SetLang(l.Code)
			list.wait(time.Second)
			list.turnsStill("a playlist", [][2]string{byTitle, byAlbum})
		})
	}
}
