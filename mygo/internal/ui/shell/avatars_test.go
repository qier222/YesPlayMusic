package shell_test

import (
	"strings"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
)

// An artist of the library with no picture of their own shows the one of
// their page, asked for once and at most a few at a time; an artist a source
// lists twice is one row, with the picture either has, as in Flutter
// (4510911b).
func TestArtistsOfTheLibraryFindTheirPictures(t *testing.T) {
	v := newService(t)
	v.answer("library", dict{
		"tracks": []dict{
			{"id": "t1", "name": "歌一", "duration": 1000, "artists": []dict{{"id": "a1", "name": "没图的歌手"}}, "album": dict{"id": "al", "name": "专辑", "imageUrl": v.URL + "/song.jpg"}},
		},
	})
	v.answer("followedArtists", dict{
		"artists": []dict{
			{"id": "a1", "name": "没图的歌手"},
			{"id": "a2", "name": "两次的歌手"},
			{"id": "a2", "name": "两次的歌手", "imageUrl": v.URL + "/a2.jpg"},
			{"id": "a3", "name": "有图的歌手", "imageUrl": v.URL + "/a3.jpg"},
		},
	})
	v.answer("artist", dict{"artist": dict{"id": "a1", "name": "没图的歌手", "imageUrl": v.URL + "/a1.jpg"}, "tracks": []dict{}})
	w := openPlugins(t)
	w.addSource("src.one", v.plugin("library", "artist", "followedArtists"), `,"permissions":{"network":["127.0.0.1"]}`)
	w.plugins.SetSource("src.one")
	w.step(time.Second)
	w.library(navigation.Artists)
	w.until(func() bool { return w.HasText("有图的歌手") && v.times("artist") > 0 })
	w.settle()
	if got := strings.Count(w.texts(), "|两次的歌手|"); got != 1 {
		t.Errorf("an artist listed twice has %d rows: %q", got, w.Texts())
	}
	if got := v.of("artist"); len(got) != 1 || !strings.Contains(got[0], `"a1"`) {
		t.Errorf("the pages asked for: %q", got)
	}
	w.library(navigation.Songs)
	w.library(navigation.Artists)
	w.settle()
	if got := v.times("artist"); got != 1 {
		t.Errorf("the page was asked for %d times", got)
	}
}
