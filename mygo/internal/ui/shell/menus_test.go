package shell_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/library"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// panels are the menus and dropdowns that show, a submenu after its menu,
// where they are drawn at the moment.
func (w *window) panels() []ui.Rect {
	var out []ui.Rect
	for _, a := range w.AccessAll() {
		if a.Role == ui.RoleMenu || a.Role == ui.RoleList && a.Bounds.W > 200 && a.Bounds.W < 249 {
			out = append(out, a.Bounds)
		}
	}
	return out
}

// A menu grows from what opened it: while it comes in it is within the place
// it ends at, and against the sides it opens from. It is gone as it closes.
func TestMenusGrowFromWhatOpenedThem(t *testing.T) {
	w := playing(t)
	song := w.place("Song 4")
	more := func() ui.Point { return w.middle(l10n.ActionMore()) }
	for _, c := range []struct {
		name        string
		at          func() ui.Point // gets there, and tells where to click
		click       func(ui.Point)
		right, down bool // the sides the menu opens to
	}{
		{"at the pointer", func() ui.Point { return song }, w.RightClickAt, true, true},
		{"at the right edge", func() ui.Point { return ui.Point{X: 1300, Y: song.Y} }, w.RightClickAt, false, true},
		{"under a button", func() ui.Point {
			w.app.Navigation.Go(navigation.Route{Page: navigation.Settings})
			w.wait(time.Second)
			p := w.place("跟随系统")
			return ui.Point{X: p.X + 10, Y: p.Y + 8}
		}, w.ClickAt, true, true},
		{"over a button at the bottom", func() ui.Point {
			w.app.Navigation.Back()
			w.wait(time.Second)
			w.ClickAt(w.middle("打开正在播放"))
			w.wait(time.Second)
			return more()
		}, w.ClickAt, false, false},
		{"beside a row at the bottom", func() ui.Point {
			w.ClickAt(more())
			w.wait(600 * time.Millisecond)
			return w.middle(l10n.SleepTimer())
		}, w.ClickAt, false, false},
	} {
		at, had := c.at(), len(w.panels())
		w.MoveTo(at)
		c.click(at)
		var early []ui.Rect
		for range 4 { // at 16 to 136 of 160 ms
			d := 40 * time.Millisecond
			if early == nil {
				d = 16 * time.Millisecond
			}
			w.step(d)
			if p := w.panels(); len(p) > had {
				early = append(early, p[had])
			}
		}
		w.step(400 * time.Millisecond)
		if len(early) != 4 || len(w.panels()) != had+1 {
			t.Fatalf("%s: no menu", c.name)
		}
		end := w.panels()[had]
		if early[0].W > end.W*0.995 || early[0].W < end.W*0.95 {
			t.Errorf("%s: the menu is %v wide as it comes, %v in the end", c.name, early[0].W, end.W)
		}
		for i, r := range early {
			left, top := r.X-end.X, r.Y-end.Y
			right, bottom := end.X+end.W-r.X-r.W, end.Y+end.H-r.Y-r.H
			if min(left, top, right, bottom) < -0.5 {
				t.Errorf("%s: frame %d has the menu at %v, outside of %v", c.name, i, r, end)
			}
			if c.right && left > 0.5 || !c.right && right > 0.5 || c.down && top > 0.5 || !c.down && bottom > end.H*0.02 {
				t.Errorf("%s: frame %d has the menu at %v, off the side it opens from of %v", c.name, i, r, end)
			}
		}
		for len(w.panels()) > 0 {
			n := len(w.panels())
			w.Key(0, ui.KeyEscape)
			w.step(time.Millisecond)
			if len(w.panels()) >= n {
				t.Fatalf("%s: the menu still shows as it closes", c.name)
			}
		}
		w.wait(300 * time.Millisecond)
	}
}

// A menu is where its button shows, though the shelf of albums is scaled, and
// in the window, with as much of it as there is room for.
func TestMenusStayInTheWindow(t *testing.T) {
	const margin, gap, wide = 8, 2, 248
	w := openWith(t, nil, func(a *shell.App) {
		a.Library = library.New(discs{}, a.System.Post)
		a.Library.Open(nil, false)
	})
	open := func(page navigation.Route, width, height float32) {
		w.Resize(width, height)
		w.app.Navigation.Go(page)
		w.wait(time.Second)
	}
	check := func(name string, height, left, top float32) float32 {
		t.Helper()
		w.wait(time.Second)
		p := w.panels()
		if len(p) != 1 {
			t.Fatalf("%s: %d menus", name, len(p))
		}
		r := p[0]
		top = max(min(top, height-margin-r.H), margin)
		if max(r.X-left, left-r.X, r.Y-top, top-r.Y) > 1 || r.Y+r.H > height-margin+1 {
			t.Errorf("%s: the menu is at %v, want it at %v, %v", name, r, left, top)
		}
		w.Key(0, ui.KeyEscape)
		w.wait(time.Second)
		return r.H
	}
	albums := w.app.Navigation.Library()
	albums.Tab = navigation.Albums
	for _, height := range []float32{620, 900, 1200, 1500} {
		open(albums, width, height)
		b, ok := w.shown(l10n.ActionMore())
		if !ok {
			t.Fatal("no album is open")
		}
		w.ClickAt(b.Center())
		check(fmt.Sprintf("an album, %v high", height), height, b.X+gap, b.Y+b.H+6*b.W/40+gap)
	}
	songs := albums
	songs.Tab = navigation.Songs
	for _, at := range []struct{ height, x float32 }{{1200, 400}, {1200, 1250}, {276, 400}, {276, 1250}} {
		open(songs, width, at.height)
		p := ui.Point{X: at.x, Y: w.place("Song 1 of Disc 00").Y}
		w.RightClickAt(p)
		left := p.X + gap
		if left+wide > width-margin {
			left = p.X - gap - wide
		}
		h := check(fmt.Sprintf("a song at %v, %v high", at.x, at.height), at.height, left, p.Y+gap)
		if at.height < height && h != at.height-2*margin {
			t.Errorf("a song at %v, %v high: the menu is %v high", at.x, at.height, h)
		}
	}
}
