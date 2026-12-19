package shell_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// coverflow opens Coverflow on the songs.
func coverflow(t *testing.T) *window {
	t.Helper()
	w := open(t)
	if err := w.Click("Coverflow"); err != nil {
		t.Fatal(err)
	}
	w.step(time.Second)
	if _, ok := w.AccessNamed("Coverflow"); !ok {
		t.Fatalf("no Coverflow in %q", w.Texts())
	}
	return w
}

// front is the title under the front cover.
func (w *window) front() string {
	w.t.Helper()
	for _, a := range w.AccessAll() {
		if a.Role == ui.RoleText && strings.HasPrefix(a.Name, "Song ") {
			return a.Name
		}
	}
	w.t.Fatalf("no title in %q", w.Texts())
	return ""
}

func (w *window) wantFront(want string) {
	w.t.Helper()
	w.step(time.Second)
	if got := w.front(); got != want {
		w.t.Errorf("%q is at the front, want %q", got, want)
	}
}

func TestCoverflowFillsTheWindow(t *testing.T) {
	w := coverflow(t)
	if r, _ := w.Find("Coverflow"); r.X != 0 || r.W != width {
		t.Errorf("the page is at %v", r)
	}
	if _, ok := w.shown("音乐库"); ok {
		t.Error("the rail shows")
	}
	w.Key(0, ui.KeyEscape)
	w.step(time.Second)
	if _, ok := w.shown("音乐库"); !ok {
		t.Errorf("Escape did not go back: %q", w.Texts())
	}
}

func TestCoverflowMovesByKeysWheelAndDrags(t *testing.T) {
	w := coverflow(t)
	w.wantFront("Song 1")
	w.Key(0, ui.KeyRight)
	w.Key(0, ui.KeyRight)
	w.wantFront("Song 3")
	w.Key(0, ui.KeyLeft)
	w.wantFront("Song 2")

	middle := ui.Point{X: width / 2, Y: height / 2}
	w.SendScroll(middle, ui.ScrollEvent{DY: 40})
	w.wantFront("Song 3")
	w.SendScroll(middle, ui.ScrollEvent{DY: 2}) // too little to move
	w.wantFront("Song 3")

	// A drag of two covers' pace, slow enough not to fling.
	from := ui.Point{X: width/2 + 100, Y: 300}
	w.PressButton(from, 0, 1)
	for i := 1; i <= 12; i++ {
		w.MoveTo(ui.Point{X: from.X - float32(i)*20, Y: from.Y})
		w.step(50 * time.Millisecond)
	}
	w.step(200 * time.Millisecond)
	w.ReleaseButton(ui.Point{X: from.X - 240, Y: from.Y}, 0)
	w.wantFront("Song 5")
}

func TestCoverflowSideCoverClickedComesToTheFront(t *testing.T) {
	w := coverflow(t)
	w.ClickAt(w.middle("Song 2"))
	w.wantFront("Song 2")
	if w.engine.loaded != "" {
		t.Errorf("a click played %q", w.engine.loaded)
	}
}

func TestCoverflowFollowsTheSongThatPlays(t *testing.T) {
	w := coverflow(t)
	w.Hover("Song 1")
	w.step(time.Second)
	if err := w.Click("播放"); err != nil {
		t.Fatal(err)
	}
	w.step(time.Second)
	if w.engine.loaded != "/music/001.m4a" {
		t.Fatalf("the front button loaded %q", w.engine.loaded)
	}
	w.playback.Next()
	w.wantFront("Song 2")
	w.playback.Next()
	w.wantFront("Song 3")
}

func TestArtistCoverflowShufflesTheArtist(t *testing.T) {
	w := coverflow(t)
	w.likes.Toggle(w.app.Library.Tracks().Peek()[0].Key())
	if err := w.Click("艺人"); err != nil {
		t.Fatal(err)
	}
	w.step(time.Second)
	if err := w.Hover("Artist"); err != nil {
		t.Fatal(err)
	}
	w.step(time.Second)
	if err := w.Click("播放"); err != nil {
		t.Fatal(err)
	}
	w.step(time.Second)
	if !w.playback.Shuffle().Peek() || len(w.playback.UpNext().Peek()) != songs/2-1 { // every other song is a guest's
		t.Errorf("shuffle %v with %d to come", w.playback.Shuffle().Peek(), len(w.playback.UpNext().Peek()))
	}
	if o := w.playback.Origin().Peek(); !strings.Contains(o.Name, "Artist") {
		t.Errorf("plays from %+v", o)
	}
}

// Coverflow's player bar begins with 收起, which goes back; with nothing to
// play it is all the bar has.
func TestCoverflowCollapses(t *testing.T) {
	w := coverflow(t)
	if _, ok := w.shown("收起"); !ok {
		t.Fatalf("no 收起 without a song: %q", w.Texts())
	}
	if _, ok := w.shown("播放队列"); ok {
		t.Error("the bar shows without a song")
	}
	if err := w.Click("收起"); err != nil {
		t.Fatal(err)
	}
	w.step(time.Second)
	if _, ok := w.shown("音乐库"); !ok {
		t.Errorf("收起 did not go back: %q", w.Texts())
	}

	w = playing(t)
	if _, ok := w.shown("收起"); ok {
		t.Error("收起 is in the library's bar")
	}
	if err := w.Click("Coverflow"); err != nil {
		t.Fatal(err)
	}
	w.step(time.Second)
	collapse, ok := w.shown("收起")
	queue, _ := w.shown("播放队列")
	if !ok || collapse.X >= queue.X {
		t.Errorf("收起 at %v, the queue at %v", collapse, queue)
	}
}

// A drag that begins on the front cover's button moves the covers, as
// anywhere on the strip, and plays nothing.
func TestCoverflowDragsFromThePlayButton(t *testing.T) {
	w := coverflow(t)
	w.wantFront("Song 1")
	if err := w.Hover("Coverflow"); err != nil {
		t.Fatal(err)
	}
	w.MoveTo(ui.Point{X: width / 2, Y: height / 2})
	w.step(time.Second)
	from, ok := w.shown("播放")
	if !ok {
		t.Fatalf("no 播放 on the front cover: %q", w.Texts())
	}
	at := ui.Point{X: from.X + from.W/2, Y: from.Y + from.H/2}
	w.PressButton(at, 0, 1)
	for i := 1; i <= 12; i++ {
		w.MoveTo(ui.Point{X: at.X - float32(i)*20, Y: at.Y})
		w.step(50 * time.Millisecond)
	}
	w.step(200 * time.Millisecond)
	w.ReleaseButton(ui.Point{X: at.X - 240, Y: at.Y}, 0)
	w.wantFront("Song 3") // two covers' pace
	if w.engine.loaded != "" {
		t.Errorf("the drag played %q", w.engine.loaded)
	}
	w.Key(0, ui.KeyLeft) // the arrows still move it
	w.wantFront("Song 2")
}

// fingers moves a touchpad's fingers over Coverflow, dx in every frame of
// 16 ms, and lifts them after rest; momentum is what macOS goes on with.
func (w *window) fingers(dx, dy float32, moves int, rest time.Duration, momentum []float32) {
	p := ui.Point{X: width / 2, Y: height / 2}
	w.SendScroll(p, ui.ScrollEvent{Precise: true, Phase: ui.ScrollBegan})
	for range moves {
		w.SendScroll(p, ui.ScrollEvent{Precise: true, Phase: ui.ScrollMoved, DX: dx, DY: dy})
	}
	if rest > 0 {
		w.step(rest)
	}
	w.SendScroll(p, ui.ScrollEvent{Precise: true, Phase: ui.ScrollEnded})
	for _, d := range momentum {
		w.SendScroll(p, ui.ScrollEvent{Precise: true, Momentum: true, DX: d})
	}
}

// momentum is what macOS sends after a swipe that ended at dx each frame.
func momentum(dx float32) []float32 {
	var out []float32
	for ; dx > 0.5 || dx < -0.5; dx *= 0.9 {
		out = append(out, dx)
	}
	return out
}

// A touchpad moves Coverflow as a drag does, one cover every 120 DIPs at this
// size, and not by a cover for every scroll it sends.
func TestCoverflowFollowsATouchpad(t *testing.T) {
	t.Run("slow", func(t *testing.T) {
		w := coverflow(t)
		w.fingers(6, 0, 40, 200*time.Millisecond, nil) // 240, then still
		w.wantFront("Song 3")
		w.fingers(-6, 0, 20, 200*time.Millisecond, nil)
		w.wantFront("Song 2")
	})
	t.Run("a swipe with momentum", func(t *testing.T) {
		w := coverflow(t)
		// 192 at 1500 a second: 1.6 covers, and 1.9 of fling. The momentum
		// adds nothing.
		w.fingers(24, 0, 8, 0, momentum(24))
		w.wantFront("Song 4")
	})
	t.Run("up and down", func(t *testing.T) {
		w := coverflow(t)
		w.fingers(1, 6, 20, 200*time.Millisecond, nil)
		w.wantFront("Song 2")
	})
	t.Run("too little", func(t *testing.T) {
		w := coverflow(t)
		w.fingers(2, 0, 20, 200*time.Millisecond, nil)
		w.wantFront("Song 1")
	})
	t.Run("past the first", func(t *testing.T) {
		w := coverflow(t)
		w.fingers(-20, 0, 20, 0, momentum(-20))
		w.wantFront("Song 1")
	})
	t.Run("without phases", func(t *testing.T) {
		w := coverflow(t)
		for range 30 {
			w.SendScroll(ui.Point{X: width / 2, Y: height / 2}, ui.ScrollEvent{Precise: true, DX: 4})
		}
		w.wantFront("Song 2") // 120, then a fling of a third of a cover
	})
}
