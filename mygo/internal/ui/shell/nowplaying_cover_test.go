package shell_test

import (
	"image"
	"image/color"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/artwork"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/player"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// plainCovers are covers of one color each, by their path.
var plainCovers = map[string]color.RGBA{
	"red": {220, 40, 40, 255}, "blue": {40, 60, 220, 255}, "green": {60, 200, 60, 255},
}

func plainCover(path string, _ int) (image.Image, error) {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for i := range 64 * 64 {
		img.Set(i%64, i/64, plainCovers[path])
	}
	return img, nil
}

// near tells whether two colors are within d of each other in each channel.
func near(a, b color.RGBA, d int) bool {
	for _, p := range [][2]uint8{{a.R, b.R}, {a.G, b.G}, {a.B, b.B}} {
		if x := int(p[0]) - int(p[1]); x > d || x < -d {
			return false
		}
	}
	return true
}

// Each song of Now Playing shows its own cover, and the page takes its
// color, however the song changes: Next, Previous, the end of the one before
// or a click in the queue. The cover that goes is
// seen on its way, not swapped at once.
func TestNowPlayingShowsTheCoverOfTheSongThatPlays(t *testing.T) {
	// Covers and their tones load on goroutines of their own, which a busy
	// machine runs late: before each look, every cover asked for has been
	// handed to the window.
	var loads, posts atomic.Int64
	load := func(path string, side int) (image.Image, error) { loads.Add(1); return plainCover(path, side) }
	w := launch(t, nil, func(app *shell.App) {
		post := app.System.Post
		counted := func(fn func()) { post(fn); posts.Add(1) }
		app.Artwork = artwork.New(load, counted)
		app.Tone = artwork.NewTone(load, counted)
	})
	step := func(d time.Duration) {
		t.Helper()
		for end := time.Now().Add(5 * time.Second); ; {
			time.Sleep(5 * time.Millisecond)
			if loads.Load() == posts.Load() {
				break
			}
			if time.Now().After(end) {
				t.Fatalf("%d covers loaded, %d handed over", loads.Load(), posts.Load())
			}
		}
		w.step(d)
	}
	var songs []*model.Track
	for _, c := range []string{"red", "blue", "green"} {
		songs = append(songs, &model.Track{Source: "test", ID: c, Title: "Song " + c, Cover: c, Duration: 3 * time.Minute, Album: model.AlbumRef{ID: c}})
	}
	w.playback.PlayInOrder(playback.Songs{Tracks: songs})
	w.app.Navigation.OpenNowPlaying(navigation.Lyrics)
	step(2 * time.Second)

	// The middle of the cover, and a place of the page beside the lyrics.
	cover, page := ui.Point{X: 1165, Y: 437}, ui.Point{X: 20, Y: 600}
	at := func(p ui.Point) color.RGBA { return w.Image().RGBAAt(int(p.X), int(p.Y)) }
	shows := func(how, want string) {
		t.Helper()
		step(2 * time.Second)
		if got := at(cover); !near(got, plainCovers[want], 12) {
			t.Errorf("after %s the cover is %v, want %s %v", how, got, want, plainCovers[want])
		}
	}
	tones := map[string]color.RGBA{"red": at(page)}
	shows("opening", "red")

	w.playback.Next()
	step(280 * time.Millisecond) // with the frame it ends on, 296 ms
	if got := at(cover); near(got, plainCovers["red"], 12) || near(got, plainCovers["blue"], 12) {
		t.Errorf("296 ms after Next the middle of the cover is %v, not between the two", got)
	}
	shows("Next", "blue")
	tones["blue"] = at(page)
	if near(tones["blue"], tones["red"], 8) {
		t.Errorf("the page kept its color %v after Next", tones["red"])
	}

	w.playback.Previous()
	shows("Previous", "red")
	if got := at(page); !near(got, tones["red"], 2) {
		t.Errorf("after Previous the page is %v, want %v", got, tones["red"])
	}

	w.playback.Handle(player.Event{Kind: player.EventEnded, ID: w.engine.load})
	shows("the end of a song", "blue")

	w.app.Navigation.OpenNowPlaying(navigation.Queue)
	step(time.Second)
	w.ClickCount(w.middle("Song green"), 2)
	shows("a click in the queue", "green")
	if got := at(page); near(got, tones["blue"], 8) {
		t.Errorf("after a click in the queue the page kept its color %v", got)
	}

	// Many changes in a row leave the last cover alone on the deck.
	w.app.Navigation.OpenNowPlaying(navigation.Lyrics)
	for range 5 {
		w.playback.Previous()
		step(100 * time.Millisecond)
		w.playback.Next()
		step(100 * time.Millisecond)
	}
	shows("many changes", "green")
}
