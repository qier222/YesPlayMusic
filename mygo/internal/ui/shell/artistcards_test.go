package shell_test

import (
	"image"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/artwork"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// The artists of the library, those the source follows, are cards in rows,
// each with the artist's picture over their name, as many in a row as the
// window has room for; a click on one opens their page.
func TestArtistsOfTheLibraryAreCards(t *testing.T) {
	v := newService(t)
	long := strings.Repeat("很长很长的名字", 8)
	v.answer("followedArtists", dict{
		"more": false,
		"artists": []dict{
			{"id": "a1", "name": "歌手一", "imageUrl": v.URL + "/a1.jpg"},
			{"id": "a2", "name": "歌手二", "imageUrl": v.URL + "/a2.jpg"},
			{"id": "a3", "name": long, "imageUrl": v.URL + "/a3.jpg"},
			{"id": "a4", "name": "没图的歌手"},
		},
	})
	var mu sync.Mutex
	var read []string
	picture := func(u string, _ int) (image.Image, error) {
		mu.Lock()
		read = append(read, u)
		mu.Unlock()
		return image.NewRGBA(image.Rect(0, 0, 64, 64)), nil
	}
	w := openPlugins(t, func(app *shell.App) { app.Artwork = artwork.New(picture, app.System.Post) })
	w.addSource("src.one", v.plugin("followedArtists", "artist"), `,"permissions":{"network":["127.0.0.1"]}`)
	w.plugins.SetSource("src.one")
	w.step(time.Second)
	w.library(navigation.Artists)
	w.until(func() bool { return w.HasText("歌手一") })
	w.settle()

	one, _ := w.shown("歌手一")
	two, _ := w.shown("歌手二")
	if one.Y != two.Y || two.X <= one.X+one.W || one.W != two.W {
		t.Errorf("not side by side in a row: %v and %v", one, two)
	}
	// The picture is as wide as the card less its sides, the name below it.
	if one.H <= one.W {
		t.Errorf("a card of %v has no room for a picture over the name", one)
	}
	if far, _ := w.shown(long); far.W != one.W || far.H > one.H+20 {
		t.Errorf("a long name made its card %v, beside %v", far, one)
	}
	mu.Lock()
	for _, u := range []string{"/a1.jpg", "/a2.jpg"} {
		if !slices.Contains(read, v.URL+u) {
			t.Errorf("the picture %s was not shown: %q", u, read)
		}
	}
	mu.Unlock()

	// Three to a row at the least, narrower in a narrower window.
	w.Resize(760, height)
	w.settle()
	one, _ = w.shown("歌手一")
	far, _ := w.shown(long)
	if one.W >= two.W || far.Y != one.Y {
		t.Errorf("in a narrower window the cards are %v and %v, were %v", one, far, two)
	}

	w.click("歌手二")
	w.step(time.Second)
	if r := w.app.Navigation.Route().Peek(); r.Page != navigation.Artist || r.ID != "a2" || r.Source != "src.one" {
		t.Errorf("went to %+v", r)
	}
}
