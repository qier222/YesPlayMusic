package shell_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// holding keeps the service from answering an op until what it returns is
// called.
func (v *service) holding(ops ...string) (answer func()) {
	gate := make(chan struct{})
	v.mu.Lock()
	defer v.mu.Unlock()
	for _, op := range ops {
		v.hold[op] = gate
	}
	return func() {
		v.mu.Lock()
		defer v.mu.Unlock()
		for _, op := range ops {
			delete(v.hold, op)
		}
		close(gate)
	}
}

// outlined is whether something faint, neither the ground nor a picture,
// shows at a point: the outline of what loads.
func (w *window) outlined(x, y float32) bool {
	r, g, b := w.pixel(ui.Point{X: x, Y: y})
	return r > 18 && r < 45 && g > 18 && g < 45 && b > 18 && b < 45
}

func (w *window) wait(d time.Duration) {
	for ; d > 0; d -= 50 * time.Millisecond {
		w.step(50 * time.Millisecond)
	}
}

// Pages that load show their outline, in the places their content takes, then
// the content, or why there is none and a button that tries again.
func TestPagesThatLoadShowTheirOutline(t *testing.T) {
	album := dict{"id": "x", "name": "来了的内容", "artists": []dict{{"id": "ar", "name": "歌手"}}}
	for _, c := range []struct {
		op     string
		at     navigation.Route
		points [][2]float32 // on the outline
		answer dict
	}{
		{"home", navigation.Route{Page: navigation.Home}, [][2]float32{{300, 250}, {1000, 250}, {200, 420}}, section("来了的内容")},
		{"browse", navigation.Route{Page: navigation.Discover}, [][2]float32{{130, 158}, {200, 350}, {400, 620}}, section("来了的内容")},
		{"album", navigation.Route{Page: navigation.Album, ID: "x", Source: "src.one"}, [][2]float32{{200, 200}, {170, 685}, {660, 171}}, dict{"album": album, "tracks": []dict{}}},
		{"artist", navigation.Route{Page: navigation.Artist, ID: "x", Source: "src.one"}, [][2]float32{{186, 165}, {300, 500}}, dict{"artist": dict{"id": "x", "name": "来了的内容"}}},
		{"playlist", navigation.Route{Page: navigation.Playlist, ID: "x", Source: "src.one"}, [][2]float32{{120, 300}, {300, 250}, {600, 104}}, dict{"id": "x", "name": "来了的内容", "tracks": []dict{}}},
	} {
		t.Run(c.op, func(t *testing.T) {
			v := newService(t)
			w := openSources(t)
			w.addSource("src.one", v.plugin("home", "browse", "album", "artist", "playlist", "search"), toItself)
			v.fail(c.op, "服务器在休息")
			answer := v.holding(c.op)
			w.use("src.one")
			w.app.Navigation.Go(c.at)
			w.wait(600 * time.Millisecond)
			outline := func() {
				t.Helper()
				if strings.Contains(w.texts(), "正在加载") {
					t.Errorf("the page says it loads: %s", w.texts())
				}
				for _, p := range c.points {
					if !w.outlined(p[0], p[1]) {
						r, g, b := w.pixel(ui.Point{X: p[0], Y: p[1]})
						t.Errorf("no outline at %v: %d %d %d", p, r, g, b)
					}
				}
			}
			outline()
			answer()
			w.until(func() bool { return strings.Contains(w.texts(), "服务器在休息") })
			w.wait(400 * time.Millisecond)
			if c.op != "browse" && w.outlined(c.points[0][0], c.points[0][1]) {
				t.Error("the outline stays though the page failed")
			}

			v.answer(c.op, c.answer)
			answer = v.holding(c.op)
			w.click("重试")
			w.wait(600 * time.Millisecond)
			outline()
			answer()
			w.until(func() bool { return strings.Contains(w.texts(), "来了的内容") })
			w.wait(400 * time.Millisecond)
			if n := strings.Count(w.texts(), "重试"); n != 0 {
				t.Errorf("the page still offers to try again: %s", w.texts())
			}
		})
	}
}

// The outline of home does not scroll, and is of the sections it had last,
// also after the app was closed.
func TestTheOutlineOfHomeIsThatOfLastTime(t *testing.T) {
	v := newService(t)
	lists := []dict{{"id": "1", "name": "榜一"}, {"id": "2", "name": "榜二"}}
	v.answer("home", dict{"sections": []dict{{"title": "排行", "style": "charts", "playlists": lists}}})
	body := v.plugin("home", "search")
	w := openSources(t)
	w.addSource("src.one", body, toItself)
	w.use("src.one")
	w.click("首页")
	w.until(func() bool { return w.HasText("榜二") })
	w.settings.Flush()
	kept := w.settings

	answer := v.holding("home")
	defer answer()
	w = openWith(t, nil, withPlaylists, func(app *shell.App) { app.Settings = kept })
	w.click("设置")
	w.click("插件")
	w.addSource("src.one", body, toItself)
	w.use("src.one")
	w.click("首页")
	w.wait(600 * time.Millisecond)
	// Two of four charts: a home not seen before has two cards as wide as the
	// page, and songs below.
	outline := func() {
		t.Helper()
		if !w.outlined(200, 350) || !w.outlined(600, 350) || w.outlined(900, 350) || w.outlined(200, 560) {
			t.Error("the outline is not that of the charts home had")
		}
	}
	outline()
	w.Scroll(ui.Point{X: 700, Y: 400}, 0, 300)
	w.wait(300 * time.Millisecond)
	outline()
}

// While another page of Discover loads its tabs stay, the one chosen lit at
// once. Filters stay when one of them was chosen, and go with their tab.
func TestDiscoverKeepsItsTabsWhileItLoads(t *testing.T) {
	v := newService(t)
	page := func(title, tab, filter string) dict {
		choice := func(name, page string) dict {
			return dict{"title": name, "page": page, "selected": page == tab || page == filter}
		}
		return dict{
			"tabs":     []dict{choice("推荐", "a"), choice("歌单", "b")},
			"filters":  [][]dict{{choice("热门", "hot"), choice("最新", "new")}},
			"sections": []dict{{"title": title, "style": "shelf", "albums": []dict{{"id": "a", "name": "专辑"}}}},
		}
	}
	v.answer("browse", page("第一页", "a", "hot"))
	w := openSources(t)
	w.addSource("src.one", v.plugin("browse", "search"), toItself)
	w.use("src.one")
	w.click("发现")
	w.until(func() bool { return w.HasText("第一页") })
	w.wait(400 * time.Millisecond)
	lit := func(tab string) bool {
		r, ok := w.shown(tab)
		if !ok {
			return false
		}
		c, _, _ := w.pixel(ui.Point{X: r.X + 6, Y: r.Y + r.H/2})
		return c > 200
	}
	if !lit("推荐") || lit("歌单") {
		t.Fatal("the first tab is not lit")
	}

	v.answer("browse", page("第二页", "a", "new"))
	answer := v.holding("browse")
	w.click("最新")
	w.wait(600 * time.Millisecond)
	if !lit("推荐") || !w.HasText("热门") || w.HasText("第一页") {
		t.Errorf("as a filter loads: %s", w.texts())
	}
	answer()
	w.until(func() bool { return w.HasText("第二页") })

	v.answer("browse", page("第三页", "b", "hot"))
	answer = v.holding("browse")
	w.click("歌单")
	w.wait(600 * time.Millisecond)
	if lit("推荐") || !lit("歌单") || w.HasText("热门") || w.HasText("第二页") {
		t.Errorf("as a tab loads: %s", w.texts())
	}
	// As many rows of filters as the pages of Discover had, outlined.
	answer()
	w.until(func() bool { return w.HasText("第三页") })
	if !w.HasText("热门") {
		t.Errorf("the filters did not come back: %s", w.texts())
	}
}
