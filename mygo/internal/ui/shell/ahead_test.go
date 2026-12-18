package shell_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/artwork"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/cache"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// gallery is a made-up server of covers, each address a picture.
type gallery struct {
	*httptest.Server
	mu   sync.Mutex
	gave []string
}

func newGallery(t *testing.T) *gallery {
	var b bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for i := range 64 * 64 {
		img.Set(i%64, i/64, color.RGBA{200, 40, 40, 255})
	}
	_ = jpeg.Encode(&b, img, nil)
	g := &gallery{}
	g.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		g.mu.Lock()
		g.gave = append(g.gave, r.URL.Path)
		g.mu.Unlock()
		_, _ = w.Write(b.Bytes())
	}))
	t.Cleanup(g.Close)
	return g
}

func (g *gallery) given() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := slices.Clone(g.gave)
	slices.Sort(out)
	return out
}

// sizes is an item as a plugin gives it, with a cover in three sizes.
func (g *gallery) sizes(name string, item dict) dict {
	at := func(size string) string { return fmt.Sprintf("%s/%s/%s", g.URL, name, size) }
	item["imageUrl"] = at("original")
	item["images"] = dict{"small": at("small"), "medium": at("medium"), "large": at("large")}
	return item
}

// Covers come in the smallest size that is enough for how large they show: a
// list downloads the small ones, and only what shows large the large ones.
func TestCoversComeInTheSizeTheyShow(t *testing.T) {
	g, v := newGallery(t), newService(t)
	song := func(id string, album dict) dict {
		return dict{"id": id, "name": "歌 " + id, "duration": 1000, "artists": []dict{{"id": "ar", "name": "歌手"}}, "album": album}
	}
	plain := dict{"id": "x", "name": "只有一种", "imageUrl": g.URL + "/plain/original"}
	v.answer("artist", dict{"artist": g.sizes("singer", dict{"id": "ar", "name": "歌手"}),
		"tracks": []dict{song("1", g.sizes("one", dict{"id": "a1", "name": "专辑一"})), song("2", plain)}})
	thumbs := cache.NewThumbs(t.TempDir())
	w := openWith(t, nil, func(app *shell.App) {
		app.Artwork = artwork.New(thumbs.Load, app.System.Post)
		app.Artwork.Hold = thumbs.Hold
		app.Palettes = artwork.NewPalettes(thumbs.Sample, app.System.Post, noColors{})
		app.Tone = artwork.NewTone(thumbs.Sample, app.System.Post)
	})
	w.click("设置")
	w.click("插件")
	w.addSource("src.one", v.plugin("artist", "search"), `,"permissions":{"network":["127.0.0.1"]}`)
	w.app.Navigation.Go(navigation.Route{Page: navigation.Artist, ID: "ar", Source: "src.one"})
	w.until(func() bool { return w.HasText("歌 1") && len(g.given()) >= 3 })
	w.settle()
	got := g.given()
	if !slices.Contains(got, "/one/small") || slices.Contains(got, "/one/original") || slices.Contains(got, "/one/medium") || slices.Contains(got, "/one/large") {
		t.Errorf("a row of a list downloads %q", got)
	}
	if !slices.Contains(got, "/plain/original") {
		t.Errorf("a cover of one size is not downloaded: %q", got)
	}
	if slices.Contains(got, "/singer/original") {
		t.Errorf("the picture of the page is not a size of it: %q", got)
	}

	// Playing, it shows on the bar too, and large in Now Playing.
	w.doubleClick("歌 1")
	w.settle()
	if got := g.given(); slices.Contains(got, "/one/large") {
		t.Errorf("the player bar downloads %q", got)
	}
	w.click("打开正在播放")
	w.until(func() bool { return slices.Contains(g.given(), "/one/large") })
	if got := g.given(); slices.Contains(got, "/one/original") {
		t.Errorf("Now Playing downloads %q", got)
	}
}

// idling has the first pages fetched ahead at once, and again after every.
func idling(every time.Duration) func(app *shell.App) {
	return func(app *shell.App) { app.Content.IdleAfter, app.Content.IdleEvery = 20*time.Millisecond, every }
}

func openIdling(t *testing.T, every time.Duration) *window {
	w := openWith(t, nil, withPlaylists, idling(every))
	w.click("设置")
	w.click("插件")
	return w
}

func section(title string) dict {
	return dict{"sections": []dict{{"title": title, "albums": []dict{{"id": "a", "name": "专辑"}}}}}
}

// Home and Discover of the source in use are there before they are opened, and
// opening them asks for nothing more.
func TestFirstPagesAreFetchedAhead(t *testing.T) {
	v, other := newService(t), newService(t)
	v.answer("home", section("先取的首页"))
	v.answer("browse", section("先取的发现"))
	w := openIdling(t, time.Hour)
	w.addSource("src.two", other.plugin("home", "browse", "search"), toItself)
	w.addSource("src.one", v.plugin("home", "browse", "search"), toItself)
	w.settle()
	if n := v.times("home") + other.times("home"); n != 0 {
		t.Errorf("with the local music in use, sources were asked %d times", n)
	}
	w.use("src.one")
	w.until(func() bool { return v.times("browse") == 1 })
	w.settle()
	w.app.Navigation.Go(navigation.Route{Page: navigation.Home})
	w.step(50 * time.Millisecond)
	if !w.HasText("先取的首页") {
		t.Errorf("Home opens on %q", w.Texts())
	}
	w.app.Navigation.Go(navigation.Route{Page: navigation.Discover})
	w.step(50 * time.Millisecond)
	if !w.HasText("先取的发现") {
		t.Errorf("Discover opens on %q", w.Texts())
	}
	w.settle()
	if h, b, o := v.times("home"), v.times("browse"), other.times("home"); h != 1 || b != 1 || o != 0 {
		t.Errorf("asked %d times for Home, %d for Discover, and the other source %d", h, b, o)
	}
}

// What is fetched ahead waits for the song playing and for the page that
// shows.
func TestFetchingAheadWaitsItsTurn(t *testing.T) {
	v := newService(t)
	v.answer("home", section("首页"))
	hold := make(chan struct{})
	v.hold["album"] = hold
	v.answer("album", dict{"album": dict{"id": "a", "name": "专辑"}})
	w := openIdling(t, time.Hour)
	var loading atomic.Bool
	loading.Store(true)
	w.content.Busy = loading.Load
	w.addSource("src.one", v.plugin("home", "album", "search"), toItself)
	w.use("src.one")
	w.settle()
	if n := v.times("home"); n != 0 {
		t.Errorf("asked %d times while the song playing is fetched", n)
	}
	w.app.Navigation.Go(navigation.Route{Page: navigation.Album, ID: "a", Source: "src.one"})
	w.until(func() bool { return v.times("album") == 1 })
	loading.Store(false)
	w.settle()
	if n := v.times("home"); n != 0 {
		t.Errorf("asked %d times while the page that shows is fetched", n)
	}
	close(hold)
	w.until(func() bool { return v.times("home") == 1 })
}

// The page that shows is renewed every so often, a failure leaves it be, and
// a source no longer in use is let alone.
func TestFirstPagesAreKeptNew(t *testing.T) {
	v := newService(t)
	v.answer("home", section("先前的"))
	w := openIdling(t, 50*time.Millisecond)
	var late atomic.Int64
	w.content.Data.Now = func() time.Time { return time.Now().Add(time.Duration(late.Load())) }
	w.addSource("src.one", v.plugin("home", "search"), toItself)
	w.use("src.one")
	w.app.Navigation.Go(navigation.Route{Page: navigation.Home})
	w.until(func() bool { return w.HasText("先前的") })
	w.settle()
	if n := v.times("home"); n != 1 {
		t.Errorf("asked %d times for what is still new", n)
	}
	v.answer("home", section("后来的"))
	late.Add(int64(2 * time.Hour))
	w.until(func() bool { return w.HasText("后来的") && !w.HasText("先前的") })

	v.fail("home", "断网了")
	n := v.times("home")
	late.Add(int64(2 * time.Hour))
	w.until(func() bool { return v.times("home") > n })
	w.settle()
	if !w.HasText("后来的") || w.HasText("断网了") {
		t.Errorf("after a failure the page shows %q", w.Texts())
	}
	if n := v.times("home") - n; n != 1 {
		t.Errorf("a source that fails was asked %d times", n)
	}

	w.use("local")
	w.settle()
	n = v.times("home")
	late.Add(int64(2 * time.Hour))
	w.settle()
	if v.times("home") != n {
		t.Error("a source not in use was asked")
	}
}
