package shell_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/library"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	files "github.com/qier222/YesPlayMusic/mygo/internal/library"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// shelves is a source whose home, Discover and artist have rows that scroll
// sideways on a page that scrolls up and down.
const shelves = `
const list = (name, n) => Array.from({ length: n }, (_, i) => ({ id: name + i, name: name + " " + i }));
const sections = ["A", "B", "C", "D", "E", "F"].map((x) => ({ title: "Shelf " + x, style: "shelf", playlists: list(x, 40) }));
const tabs = Array.from({ length: 30 }, (_, i) => ({ id: "t" + i, title: "Tab " + i, page: "t" + i, selected: i == 0 }));
export function home() { return { sections }; }
export function browse() { return { tabs, sections }; }
export function search() { return {}; }
const a = { id: "ar", name: "Artist" };
const song = (i) => ({ id: "s" + i, name: "Song " + i, duration: 1000, artists: [a], album: { id: "al", name: "Disc" } });
export function artist() {
  return { artist: a, tracks: Array.from({ length: 10 }, (_, i) => song(i)),
    albums: Array.from({ length: 30 }, (_, i) => ({ id: "al" + i, name: "Disc " + i, artists: [a], type: "album" })) };
}
`

// swipe is a touchpad's gesture at p: each move, then the momentum after the
// fingers lift, as macOS tells them.
func (w *window) swipe(p ui.Point, moves, momentum [][2]float32) {
	w.SendScroll(p, ui.ScrollEvent{Precise: true, Phase: ui.ScrollBegan})
	for _, m := range moves {
		w.SendScroll(p, ui.ScrollEvent{Precise: true, Phase: ui.ScrollMoved, DX: m[0], DY: m[1]})
	}
	w.SendScroll(p, ui.ScrollEvent{Precise: true, Phase: ui.ScrollEnded})
	for _, m := range momentum {
		w.SendScroll(p, ui.ScrollEvent{Precise: true, Momentum: true, DX: m[0], DY: m[1]})
	}
	w.step(50 * time.Millisecond)
}

// place is where a label is, shown or scrolled out of sight.
func (w *window) place(label string) ui.Point {
	w.t.Helper()
	r, ok := w.Find(label)
	if !ok {
		w.t.Fatalf("no %q in %q", label, w.Texts())
	}
	return ui.Point{X: r.X, Y: r.Y}
}

// moved runs scroll and wants label to have moved by (dx, dy).
func (w *window) moved(what, label string, dx, dy float32, scroll func()) {
	w.t.Helper()
	from := w.place(label)
	scroll()
	to := w.place(label)
	if x, y := to.X-from.X, to.Y-from.Y; x < dx-1 || x > dx+1 || y < dy-1 || y > dy+1 {
		w.t.Errorf("%s: %q moved by (%v, %v), want (%v, %v)", what, label, x, y, dx, dy)
	}
}

func times(n int, x, y float32) [][2]float32 {
	out := make([][2]float32, n)
	for i := range out {
		out[i] = [2]float32{x, y}
	}
	return out
}

// rows are the pages with rows that scroll sideways, and a label in one.
var rows = []struct {
	name, label string
	open        navigation.Route
}{
	{"home", "A 0", navigation.Route{Page: navigation.Home}},
	{"discover", "A 0", navigation.Route{Page: navigation.Discover}},
	{"tabs", "Tab 1", navigation.Route{Page: navigation.Discover}},
	{"artist", "Disc 3", navigation.Route{Page: navigation.Artist, ID: "ar", Source: "test.source"}},
}

func eachRow(t *testing.T, check func(w *window, label string, at ui.Point)) {
	for _, r := range rows {
		t.Run(r.name, func(t *testing.T) {
			w := withSource(t, shelves)
			w.app.Navigation.Go(r.open)
			w.waitFor(r.label)
			w.step(2 * time.Second)
			at := w.place(r.label)
			if at.Y > height-200 {
				w.SendScroll(ui.Point{X: width / 2, Y: 300}, ui.ScrollEvent{DY: at.Y - (height - 200)})
				w.step(2 * time.Second)
				at = w.place(r.label)
			}
			at = ui.Point{X: at.X + 10, Y: at.Y + 5}
			w.MoveTo(at) // what grows under the pointer has grown
			w.step(time.Second)
			check(w, r.label, at)
		})
	}
}

func TestAVerticalGestureOverARowScrollsOnlyThePage(t *testing.T) {
	eachRow(t, func(w *window, label string, at ui.Point) {
		w.moved("slanted", label, 0, -60, func() { w.swipe(at, times(10, 2, 4), times(10, 1, 2)) })
		w.moved("back", label, 0, 60, func() { w.swipe(at, times(10, -2, -4), times(10, -1, -2)) })
		w.moved("sideways at first", label, 0, -50, func() {
			w.swipe(at, append([][2]float32{{1, 0}, {1, 2}}, times(6, 1, 8)...), nil)
		})
	})
}

func TestASidewaysGestureScrollsOnlyTheRow(t *testing.T) {
	eachRow(t, func(w *window, label string, at ui.Point) {
		w.moved("slanted", label, -90, 0, func() { w.swipe(at, times(10, 6, 3), times(10, 3, 1)) })
		w.moved("momentum down", label, -60, 0, func() { w.swipe(at, times(10, 6, 3), times(10, 0, 4)) })
	})
}

func TestAGestureKeepsItsAxisOverOtherRows(t *testing.T) {
	w := withSource(t, shelves)
	w.app.Navigation.Go(navigation.Route{Page: navigation.Home})
	w.waitFor("A 0")
	w.step(2 * time.Second)
	a, b := w.place("A 0"), w.place("B 0")
	over, next := ui.Point{X: a.X + 10, Y: a.Y + 5}, ui.Point{X: b.X + 10, Y: min(b.Y+5, height-120)}
	send := func(p ui.Point, e ui.ScrollEvent) {
		e.Precise = true
		w.SendScroll(p, e)
	}
	// Up and down, though it goes sideways over the next row.
	w.moved("down", "B 0", 0, -100, func() {
		send(over, ui.ScrollEvent{Phase: ui.ScrollBegan})
		send(over, ui.ScrollEvent{Phase: ui.ScrollMoved, DY: 20})
		send(next, ui.ScrollEvent{Phase: ui.ScrollMoved, DX: 30, DY: 40})
		w.step(400 * time.Millisecond) // the fingers rest
		send(next, ui.ScrollEvent{Phase: ui.ScrollMoved, DX: 30, DY: 10})
		send(next, ui.ScrollEvent{Phase: ui.ScrollEnded})
		send(next, ui.ScrollEvent{Momentum: true, DX: 40, DY: 30})
		w.step(50 * time.Millisecond)
	})
	// Sideways, the row it began over, not the next one.
	rest := w.place("B 0")
	w.moved("sideways", "A 0", -90, 0, func() {
		at := ui.Point{X: over.X, Y: w.place("A 0").Y + 5}
		send(at, ui.ScrollEvent{Phase: ui.ScrollBegan})
		send(at, ui.ScrollEvent{Phase: ui.ScrollMoved, DX: 30})
		send(ui.Point{X: at.X, Y: rest.Y + 5}, ui.ScrollEvent{Phase: ui.ScrollMoved, DX: 30, DY: 20})
		send(ui.Point{X: at.X, Y: rest.Y + 5}, ui.ScrollEvent{Phase: ui.ScrollEnded})
		send(ui.Point{X: at.X, Y: rest.Y + 5}, ui.ScrollEvent{Momentum: true, DX: 30, DY: 20})
		w.step(50 * time.Millisecond)
	})
	if got := w.place("B 0"); got != rest {
		t.Errorf("the next row moved from %v to %v", rest, got)
	}
	// The next gesture chooses anew.
	w.moved("the next gesture", "A 0", 0, -40, func() {
		w.swipe(ui.Point{X: over.X, Y: w.place("A 0").Y + 5}, times(10, 0, 4), nil)
	})
}

// Platforms that do not tell a gesture's phases: one ends as scrolls stop.
func TestAGestureWithoutPhasesKeepsItsAxis(t *testing.T) {
	eachRow(t, func(w *window, label string, at ui.Point) {
		w.moved("down", label, 0, -60, func() {
			for range 10 {
				w.Scroll(at, 2, 6)
			}
		})
		w.step(300 * time.Millisecond)
		w.moved("sideways", label, -60, 0, func() {
			now := w.place(label)
			for range 10 {
				w.Scroll(ui.Point{X: now.X + 10, Y: now.Y + 5}, 6, 2)
			}
		})
	})
}

func TestAWheelScrollsARowAsBefore(t *testing.T) {
	eachRow(t, func(w *window, label string, at ui.Point) {
		wheel := func(e ui.ScrollEvent) func() {
			return func() { w.SendScroll(at, e); w.step(2 * time.Second) }
		}
		w.moved("wheel", label, 0, -40, wheel(ui.ScrollEvent{DY: 40}))
		w.moved("wheel back", label, 0, 40, wheel(ui.ScrollEvent{DY: -40}))
		w.moved("tilted wheel", label, -40, 0, wheel(ui.ScrollEvent{DX: 40}))
		w.HoldModifiers(ui.Shift)
		w.moved("wheel with Shift", label, -40, 0, wheel(ui.ScrollEvent{DY: 40, Mods: ui.Shift}))
	})
}

// discs is a library of forty albums of a song each.
type discs struct{ scanned }

func (discs) Scan(context.Context, []string, bool, func(int)) (files.Result, error) {
	var tracks []*model.Track
	for i := range 40 {
		name := fmt.Sprintf("Disc %02d", i)
		tracks = append(tracks, &model.Track{
			Source: model.SourceLocal, ID: "/music/" + name + ".m4a", Title: "Song 1 of " + name, Duration: 200 * time.Second,
			Artists: []model.ArtistRef{{ID: "ar", Name: "Artist"}}, Album: model.AlbumRef{ID: "al:" + name, Name: name},
		})
	}
	return files.Result{Tracks: tracks, Changed: true}, nil
}

func TestAVerticalGestureLeavesTheShelfOfAlbums(t *testing.T) {
	w := openWith(t, nil, func(a *shell.App) {
		a.Library = library.New(discs{}, a.System.Post)
		a.Library.Open(nil, false)
	})
	w.app.Navigation.Go(navigation.Route{Page: navigation.Library, Tab: navigation.Albums})
	w.step(2 * time.Second)
	at := ui.Point{X: width / 2, Y: height / 2}
	const disc = "Disc 03"
	from := w.place(disc)
	w.swipe(at, times(40, 4, 12), times(10, 2, 6))
	w.step(2 * time.Second)
	if to := w.place(disc); to != from {
		t.Errorf("up and down: %q went from %v to %v", disc, from, to)
	}
	w.swipe(at, times(40, 12, 4), times(10, 6, 2))
	w.step(2 * time.Second)
	if to := w.place(disc); to.X >= from.X {
		t.Errorf("sideways: %q went from %v to %v", disc, from, to)
	}
}
