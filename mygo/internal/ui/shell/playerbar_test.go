package shell_test

import (
	"fmt"
	"io/fs"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/player"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// playing is a window playing Song 1, of 200 seconds.
func playing(t *testing.T, changes ...func(*shell.App)) *window {
	t.Helper()
	w := openWith(t, nil, changes...)
	w.ClickCount(w.middle("Song 1"), 2)
	w.step(time.Second)
	if w.engine.loaded != "/music/001.m4a" {
		t.Fatalf("a double click loaded %q", w.engine.loaded)
	}
	return w
}

// A pointer click changes the song. Space still belongs to the window,
// unless the user deliberately focuses the button with the keyboard.
func TestNextClickLeavesSpaceForPlayback(t *testing.T) {
	w := playing(t)
	w.Click("下一首")
	w.step(time.Second)
	if got := w.playback.Current().Peek().Title; got != "Song 2" {
		t.Fatalf("click selected %q", got)
	}
	w.Key(0, ui.KeySpace)
	w.step(time.Second)
	if got := w.playback.Current().Peek().Title; got != "Song 2" || w.playback.Playing().Peek() {
		t.Fatalf("Space left %q playing=%v, want Song 2 paused", got, w.playback.Playing().Peek())
	}
}

func TestKeyboardCanStillActivateNext(t *testing.T) {
	w := playing(t)
	for range 80 {
		w.Key(0, ui.KeyTab)
		if w.Focused("下一首") {
			w.Key(0, ui.KeySpace)
			w.step(time.Second)
			if got := w.playback.Current().Peek().Title; got != "Song 2" {
				t.Fatalf("Space on Next selected %q", got)
			}
			return
		}
	}
	t.Fatal("Tab never reached Next")
}

// along is a point of a control, at a fraction of its width and height.
func (w *window) along(label string, x, y float32) ui.Point {
	w.t.Helper()
	r, ok := w.Find(label)
	if !ok {
		w.t.Fatalf("no %q", label)
	}
	return ui.Point{X: r.X + r.W*x, Y: r.Y + r.H*y}
}

// The player tells its position many times a second, also while the user drags
// the progress. Nothing it changes may take the drag out of the user's hands.
func TestDragProgressWhileItPlays(t *testing.T) {
	w := playing(t)
	made := w.Stats().Made
	w.Press(w.along("播放进度", 0.1, 0.5), 0)
	const steps = 80
	for i := range steps {
		at := 0.1 + 0.8*float32(i+1)/steps
		w.MoveTo(w.along("播放进度", at, 0.5))
		w.position(time.Duration(i) * 100 * time.Millisecond)
		want := time.Duration(float64(at) * float64(200*time.Second))
		if got := w.playback.Position().Peek(); (got - want).Abs() > 100*time.Millisecond {
			t.Fatalf("step %d: shows %v, the pointer is at %v", i, got, want)
		}
	}
	if len(w.engine.seeks) != 0 {
		t.Errorf("sought %v during the drag", w.engine.seeks)
	}
	w.Release(w.along("播放进度", 0.9, 0.5))
	if len(w.engine.seeks) != 1 || w.engine.seeks[0].Round(time.Second) != 180*time.Second {
		t.Errorf("sought %v, want 3m0s once", w.engine.seeks)
	}
	if n := w.Stats().Made - made; n != 0 {
		t.Errorf("made %d elements anew", n)
	}
	w.position(181 * time.Second)
	if !w.HasExactText("3:01") {
		t.Errorf("does not go on after the drag: %q", w.Texts())
	}
}

func TestDragProgressToItsEnds(t *testing.T) {
	w := playing(t)
	for _, c := range []struct {
		to   float32
		want time.Duration
	}{{2, 200 * time.Second}, {-1, 0}} {
		w.engine.seeks = nil
		w.Drag(w.along("播放进度", 0.5, 0.5), w.along("播放进度", c.to, 0.5))
		if len(w.engine.seeks) != 1 || w.engine.seeks[0] != c.want {
			t.Errorf("sought %v, want %v", w.engine.seeks, c.want)
		}
	}
}

func TestDragVolumeWhileItPlays(t *testing.T) {
	w := playing(t)
	w.MoveTo(w.middle("音量"))
	w.step(time.Second) // it opens
	w.Press(w.along("音量", 0.5, 0.9), 0)
	w.MoveTo(w.along("音量", 0.5, 0.85))
	made := w.Stats().Made
	for i := range 40 {
		at := 0.85 - 0.75*float32(i+1)/40
		w.MoveTo(w.along("音量", 0.5, at))
		w.position(time.Duration(i) * 100 * time.Millisecond)
		if got, want := w.engine.volume, 1-float64(at); math.Abs(got-want) > 0.01 {
			t.Fatalf("step %d: volume %v, want %v", i, got, want)
		}
	}
	for _, c := range []struct {
		at   float32
		want float64
	}{{-1, 1}, {2, 0}, {0.5, 0.5}} {
		w.MoveTo(w.along("音量", 0.5, c.at))
		if math.Abs(w.engine.volume-c.want) > 0.01 {
			t.Errorf("at %v of the slider: volume %v, want %v", c.at, w.engine.volume, c.want)
		}
	}
	if n := w.Stats().Made - made; n != 0 {
		t.Errorf("made %d elements anew", n)
	}
	w.Release(w.along("音量", 0.5, 0.5))
	if w.playback.Muted().Peek() {
		t.Error("the end of the drag muted")
	}
}

func TestScrollVolume(t *testing.T) {
	for _, now := range []bool{false, true} {
		name := "player bar"
		if now {
			name = "Now Playing"
		}
		t.Run(name, func(t *testing.T) {
			w := playing(t)
			if now {
				w.ClickAt(w.middle("打开正在播放"))
				w.step(time.Second)
			}
			scroll := func(name string, e ui.ScrollEvent, want float64, muted bool) {
				t.Helper()
				w.SendScroll(w.middle("音量"), e)
				if got := w.playback.Volume().Peek(); math.Abs(got-want) > 1e-9 {
					t.Errorf("%s: volume %v, want %v", name, got, want)
				}
				if got := w.playback.Muted().Peek(); got != muted {
					t.Errorf("%s: muted %v, want %v", name, got, muted)
				}
			}
			// Whatever the OS or the desktop's scroll speed makes a notch,
			// one wheel event is one fixed step.
			for _, notch := range []float32{1, 40, 50, 99, 250} {
				w.playback.SetVolume(0.5)
				if !w.playback.Muted().Peek() {
					w.playback.ToggleMute()
				}
				scroll(fmt.Sprintf("horizontal %v", notch), ui.ScrollEvent{DX: notch}, 0.5, true)
				scroll("gesture boundary", ui.ScrollEvent{Phase: ui.ScrollBegan}, 0.5, true)
				scroll(fmt.Sprintf("wheel up %v", notch), ui.ScrollEvent{DY: -notch}, 0.55, false)
				scroll(fmt.Sprintf("wheel down %v", notch), ui.ScrollEvent{DY: notch}, 0.5, false)
				scroll(fmt.Sprintf("two notches in one event %v", notch), ui.ScrollEvent{DY: 2 * notch}, 0.45, false)
			}

			w.playback.SetVolume(0.5)
			scroll("small touchpad move", ui.ScrollEvent{DY: -3, Precise: true}, 0.505, false)
			scroll("touchpad gesture", ui.ScrollEvent{DY: 6, Phase: ui.ScrollMoved}, 0.495, false)
			scroll("large precise move", ui.ScrollEvent{DY: 250, Precise: true}, 0.445, false)

			w.playback.SetVolume(0.98)
			scroll("clamp high", ui.ScrollEvent{DY: -50}, 1, false)
			w.playback.SetVolume(0.02)
			scroll("clamp low", ui.ScrollEvent{DY: 50}, 0, true)
		})
	}
}

// With macOS's natural scrolling the system turns the scrolls around, and the
// volume still goes up as the wheel or the fingers do.
func TestScrollVolumeWithNaturalScrolling(t *testing.T) {
	for _, now := range []bool{false, true} {
		name := "player bar"
		if now {
			name = "Now Playing"
		}
		t.Run(name, func(t *testing.T) {
			natural := true
			w := playing(t, func(a *shell.App) { a.NaturalScrolling = func() bool { return natural } })
			if now {
				w.ClickAt(w.middle("打开正在播放"))
				w.step(time.Second)
			}
			scroll := func(name string, e ui.ScrollEvent, want float64) {
				t.Helper()
				w.SendScroll(w.middle("音量"), e)
				if got := w.playback.Volume().Peek(); math.Abs(got-want) > 1e-9 {
					t.Errorf("%s: volume %v, want %v", name, got, want)
				}
			}
			w.playback.SetVolume(0.5)
			scroll("wheel up", ui.ScrollEvent{DY: 40}, 0.55)
			scroll("wheel down", ui.ScrollEvent{DY: -40}, 0.5)
			scroll("fingers up", ui.ScrollEvent{DY: 6, Phase: ui.ScrollMoved, Precise: true}, 0.51)
			scroll("fingers down", ui.ScrollEvent{DY: -6, Phase: ui.ScrollMoved, Precise: true}, 0.5)

			natural = false
			scroll("wheel up, natural scrolling turned off", ui.ScrollEvent{DY: -40}, 0.55)
		})
	}
}

func TestVolumeIconMutes(t *testing.T) {
	w := playing(t)
	w.ClickAt(w.middle("音量"))
	if w.engine.volume != 0 || !w.playback.Muted().Peek() {
		t.Errorf("volume %v after a click on the icon", w.engine.volume)
	}
	w.step(time.Second) // it opens under the pointer
	w.ClickAt(w.along("音量", 0.5, 0.9))
	if w.engine.volume != 0.5 {
		t.Errorf("volume %v after another", w.engine.volume)
	}
}

// What the position changes must stay cheap: it comes ten times a second for
// as long as music plays.
func TestPositionMakesNothing(t *testing.T) {
	w := playing(t)
	w.step(time.Second)
	before := w.Stats()
	for i := range 50 {
		w.position(time.Duration(i) * 100 * time.Millisecond)
	}
	after := w.Stats()
	if n := after.Made - before.Made; n != 0 {
		t.Errorf("made %d elements", n)
	}
	// The time shown changes once a second, and two lines are sung.
	if n := after.Shaped - before.Shaped; n > 7 {
		t.Errorf("shaped %d texts in 5 seconds", n)
	}
	if n := after.Restyled - before.Restyled; n != 0 {
		t.Errorf("restyled %d elements", n)
	}
}

func TestQueueGoesOn(t *testing.T) {
	w := playing(t)
	current := func(want string) {
		t.Helper()
		w.step(time.Second)
		if w.engine.loaded != want {
			t.Errorf("plays %q, want %q", w.engine.loaded, want)
		}
	}
	w.ClickAt(w.middle("下一首"))
	current("/music/002.m4a")
	w.playback.Handle(player.Event{Kind: player.EventEnded, ID: w.engine.load})
	current("/music/003.m4a")
	w.ClickAt(w.middle("上一首"))
	current("/music/002.m4a")
	if err := w.Click("暂停"); err != nil || !w.engine.paused {
		t.Errorf("not paused: %v", err)
	}
}

func TestFailureSaysWhy(t *testing.T) {
	for _, c := range []struct {
		err  error
		says string
	}{
		{fmt.Errorf("loading: %w", fs.ErrNotExist), "文件已被移动或删除"},
		{&model.SourceError{Kind: model.SourceUnavailable, Reason: "没有版权"}, "没有版权"},
		{&model.SourceError{Kind: model.SourceUnavailable}, "无法播放「Song 1」"},
	} {
		w := playing(t)
		w.playback.Handle(player.Event{Kind: player.EventFailed, ID: w.engine.load, Err: c.err})
		w.step(100 * time.Millisecond)
		if !w.HasExactText(c.says) {
			t.Errorf("%v says %q", c.err, w.Texts())
		}
	}
}

func TestFailureShows(t *testing.T) {
	w := playing(t)
	w.playback.Handle(player.Event{Kind: player.EventFailed, ID: w.engine.load, Err: noFile{}})
	w.step(100 * time.Millisecond)
	if !w.HasExactText("无法播放「Song 1」") {
		t.Errorf("says nothing: %q", w.Texts())
	}
	w.step(3 * time.Second)
	if w.HasExactText("无法播放「Song 1」") {
		t.Error("the message stays")
	}
}

type noFile struct{}

func (noFile) Error() string { return "no such file" }
