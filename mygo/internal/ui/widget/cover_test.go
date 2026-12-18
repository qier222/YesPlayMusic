package widget

import (
	"image"
	"sync"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/artwork"
)

func TestCardPixelsAreEnoughAndInSteps(t *testing.T) {
	for _, c := range []struct {
		side, scale float32
		want        int
	}{{0, 2, 0}, {100, 1, 128}, {180, 2, 384}, {243, 2, 512}, {244, 2, 640}, {900, 2, pictureSide}} {
		if got := cardPixels(c.side, c.scale); got != c.want {
			t.Errorf("%v at %v×: %d, want %d", c.side, c.scale, got, c.want)
		}
	}
}

// A card reads its picture at the size it shows, not at that of a large
// cover, and once more only as it grows past it.
func TestACardReadsWhatItShows(t *testing.T) {
	var mu sync.Mutex
	var sides []int
	var posted []func()
	gate := make(chan struct{}, 10)
	art := artwork.New(func(_ string, side int) (image.Image, error) {
		<-gate
		mu.Lock()
		defer mu.Unlock()
		sides = append(sides, side)
		return image.NewRGBA(image.Rect(0, 0, side, side)), nil
	}, func(fn func()) { mu.Lock(); posted = append(posted, fn); mu.Unlock() })
	held := 0
	art.Hold = func(string) func() { held++; return func() { held-- } }

	side, there := ui.NewSignal[float32](200), ui.NewSignal(true)
	var bitmap func() *ui.Bitmap
	w := ui.NewTester(func() {
		ui.Show(there.Get, func() {
			bitmap, _ = growing(art, "a", func() int { return cardPixels(side.Get(), 2) })
		})
	}, 800, 800)
	defer w.Close()
	width := func() int {
		if b := ui.Untrack(bitmap); b != nil {
			n, _ := b.Size()
			return n
		}
		return 0
	}
	// load lets one picture be read and shown.
	load := func() {
		t.Helper()
		gate <- struct{}{}
		for end := time.Now().Add(5 * time.Second); ; time.Sleep(time.Millisecond) {
			mu.Lock()
			todo := posted
			posted = nil
			mu.Unlock()
			for _, fn := range todo {
				fn()
			}
			if len(todo) > 0 {
				w.Frame()
				return
			}
			if time.Now().After(end) {
				t.Fatal("nothing was read")
			}
		}
	}
	load()
	if width() != 512 {
		t.Fatalf("reads %d pixels for 200 at 2×", width())
	}
	side.Set(150)
	w.Frame()
	side.Set(400)
	w.Frame()
	if width() != 512 {
		t.Errorf("shows %d pixels until the larger is read", width())
	}
	load()
	if width() != 896 {
		t.Errorf("shows %d pixels for 400 at 2×", width())
	}
	if len(sides) != 2 {
		t.Errorf("read %v", sides)
	}
	if held == 0 {
		t.Error("nothing was held")
	}
	there.Set(false)
	w.Frame()
	if held != 0 {
		t.Errorf("%d still held", held)
	}
}

// Without a side given, a card measures the box it is in.
func TestACardMeasuresItsBox(t *testing.T) {
	asked := make(chan int, 10)
	art := artwork.New(func(_ string, side int) (image.Image, error) {
		asked <- side
		return image.NewRGBA(image.Rect(0, 0, side, side)), nil
	}, func(func()) {})
	w := ui.NewTester(func() {
		ui.Box().Style(s.Width(300), s.Height(200)).Children(func() {
			Card(art, "a", nil, func() float32 { return 0 })
		})
	}, 800, 800)
	defer w.Close()
	w.Frame()
	select {
	case side := <-asked:
		if want := cardPixels(300, 1); side != want {
			t.Errorf("reads %d, want %d", side, want)
		}
	case <-time.After(5 * time.Second):
		t.Error("nothing was read")
	}
}

// Cards have their pictures only about where they show: a page of hundreds
// would hold hundreds of megabytes. What a page under Now Playing had, stays.
func TestCardsFarAwayHoldNoPicture(t *testing.T) {
	held := map[string]int{}
	art := artwork.New(func(string, int) (image.Image, error) {
		return image.NewRGBA(image.Rect(0, 0, 8, 8)), nil
	}, func(func()) {})
	art.Hold = func(path string) func() { held[path]++; return func() { held[path]-- } }
	covered := ui.NewSignal(false)
	art.Cover = covered.Get
	place := ui.NewScrollState()
	var page ui.Element
	w := ui.NewTester(func() {
		page = ui.ScrollView().TrackScroll(place).Style(s.Size(s.Fill))
		page.Children(func() {
			for i := range 40 {
				ui.Box().Style(s.Size(100), s.NoShrink(true)).Children(func() {
					Card(art, string(rune('A'+i)), func() float32 { return 100 }, func() float32 { return 0 })
				})
			}
		})
	}, 400, 400)
	defer w.Close()
	w.Frame()
	w.Frame()
	count := func() int {
		n := 0
		for _, k := range held {
			n += k
		}
		return n
	}
	if n := count(); n < 4 || n > 12 || held["A"] != 1 {
		t.Errorf("at the top %d of 40 cards hold pictures", n)
	}
	w.Scroll(ui.Point{X: 50, Y: 50}, 0, 3600)
	w.Advance(time.Second)
	if n := count(); n < 4 || n > 12 || held["A"] != 0 {
		t.Errorf("at the end %d of 40 cards hold pictures", n)
	}
	before := count()
	covered.Set(true)
	page.Style(s.Invisible(true))
	w.Frame()
	w.Frame()
	if n := count(); n != before {
		t.Errorf("%d cards hold pictures under Now Playing, %d before", n, before)
	}
}
