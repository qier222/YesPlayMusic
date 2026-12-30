package shell_test

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/lyrics"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// nowPlaying is a window with Now Playing open over Song 1.
func nowPlaying(t *testing.T) *window {
	t.Helper()
	w := playing(t)
	// The loader posts asynchronously; advancing the test clock alone
	// does not drain callbacks that arrive after the last step.
	w.until(func() bool { return !w.app.Lyrics.Loading().Peek() })
	w.ClickAt(w.middle("打开正在播放"))
	w.step(time.Second)
	if !w.covered() {
		t.Fatal("Now Playing is not open")
	}
	return w
}

// covered is whether Now Playing is all that shows.
func (w *window) covered() bool {
	_, under := w.shown("音乐库")
	_, now := w.shown("收起")
	return now && !under
}

func (w *window) wants(label string, shows bool) {
	w.t.Helper()
	if _, ok := w.shown(label); ok != shows {
		w.t.Errorf("%q shows: %v, want %v", label, ok, shows)
	}
}

func (w *window) top(label string) float32 {
	w.t.Helper()
	r, ok := w.shown(label)
	if !ok {
		w.t.Fatalf("%q does not show", label)
	}
	return r.Y
}

// down is how far down a button of Now Playing is, out of the window too.
func (w *window) down() float32 {
	w.t.Helper()
	r, ok := w.Find("收起")
	if !ok {
		w.t.Fatal("Now Playing is gone")
	}
	return r.Y
}

// The pages under Now Playing show while it moves, and cost nothing once it
// covers them.
func TestNowPlayingCoversThePages(t *testing.T) {
	w := playing(t)
	w.ClickAt(w.middle("打开正在播放"))
	for range 10 {
		w.Advance(20 * time.Millisecond)
		w.wants("音乐库", true)
	}
	w.Advance(time.Second)
	w.wants("音乐库", false)
	w.Key(0, ui.KeyEscape)
	w.Advance(50 * time.Millisecond)
	w.wants("音乐库", true)
	w.Advance(time.Second)
	w.wants("收起", false)
}

// Escape closes it even when the pointer rests on a button whose tip shows.
func TestEscapeClosesNowPlayingUnderATip(t *testing.T) {
	w := playing(t)
	w.ClickAt(w.middle("打开正在播放"))
	w.Advance(time.Second)
	w.MoveTo(w.middle("收起"))
	w.Advance(time.Second)
	w.Key(0, ui.KeyEscape)
	w.Advance(time.Second)
	w.wants("收起", false)

	// A menu open in it closes first.
	w.ClickAt(w.middle("打开正在播放"))
	w.Advance(time.Second)
	if err := w.Click("更多"); err != nil {
		t.Fatal(err)
	}
	w.Advance(time.Second)
	w.Key(0, ui.KeyEscape)
	w.Advance(time.Second)
	w.wants("收起", true)
	w.Key(0, ui.KeyEscape)
	w.Advance(time.Second)
	w.wants("收起", false)
}

// Closing it on its way up takes it back from where it is, and the other way
// around.
func TestNowPlayingTurnsBack(t *testing.T) {
	w := playing(t)
	w.ClickAt(w.middle("打开正在播放"))
	w.Advance(140 * time.Millisecond)
	at := w.down()
	w.Key(0, ui.KeyEscape)
	w.Frame()
	// Two frames of closing go a third of the way that is left.
	if now := w.down(); now < at || now > at+height*0.34 {
		t.Errorf("jumped from %v to %v as it turned back", at, now)
	}
	w.Advance(time.Second)
	w.wants("收起", false)
}

// It is gone a quarter of a second after it was closed, most of the way in the
// first half of that.
func TestNowPlayingClosesFast(t *testing.T) {
	w := nowPlaying(t)
	rest := w.down()
	w.ClickAt(w.middle("收起"))
	w.Advance(100 * time.Millisecond)
	if gone := w.down() - rest; gone < height*0.7 {
		t.Errorf("it went %v down in the first 120 ms, want most of %v", gone, height)
	}
	w.Advance(140 * time.Millisecond)
	if _, ok := w.Find("收起"); ok {
		t.Error("it is still there after 270 ms")
	}
}

// Another click on the way down takes it back up from where it is, with the
// button that closed it or the one that opens it.
func TestNowPlayingClosingTurnsBack(t *testing.T) {
	for _, with := range []string{"收起", "打开正在播放"} {
		t.Run(with, func(t *testing.T) {
			w := playing(t)
			opens := w.middle("打开正在播放")
			w.ClickAt(opens)
			w.Advance(time.Second)
			closes := w.middle("收起")
			again := map[string]ui.Point{"收起": closes, "打开正在播放": opens}[with]
			w.ClickAt(closes)
			w.Advance(40 * time.Millisecond)
			at := w.down()
			w.ClickAt(again)
			if now := w.down(); math.Abs(float64(now-at)) > 200 {
				t.Errorf("jumped from %v to %v as it turned back", at, now)
			}
			at = w.down()
			w.Advance(60 * time.Millisecond)
			if now := w.down(); now >= at {
				t.Errorf("it went from %v to %v, not up", at, now)
			}
			w.Advance(time.Second)
			if !w.covered() {
				t.Errorf("it did not come back: %q", w.Texts())
			}
		})
	}
}

// The page under it takes clicks and scrolls from the moment it is closed.
func TestNowPlayingClosingLeavesThePageLive(t *testing.T) {
	w := nowPlaying(t)
	w.ClickAt(w.middle("收起"))
	w.Frame()
	w.moved("a wheel on the songs", "Song 3", 0, -120, func() {
		w.SendScroll(ui.Point{X: width / 2, Y: height / 2}, ui.ScrollEvent{DY: 120, Precise: true})
	})
	w.Key(0, ui.KeyEscape) // nothing to close any more
	w.ClickAt(w.middle("搜索"))
	w.Advance(300 * time.Millisecond)
	if w.app.Navigation.Route().Peek().Page != navigation.Search {
		t.Errorf("the click did not open the search: %q", w.Texts())
	}
}

func TestQueueButtonOpensTheQueue(t *testing.T) {
	w := playing(t)
	w.ClickAt(w.middle("播放队列"))
	w.step(time.Second)
	w.wants("接下来", true)
	if err := w.Click("正在播放"); err != nil {
		t.Fatal(err)
	}
	w.step(time.Second)
	w.wants("接下来", false)
	w.wants("Line 1", true)
}

func TestLyricsFollowTheSong(t *testing.T) {
	w := nowPlaying(t)
	w.position(20 * time.Second) // Line 10
	w.Advance(2 * time.Second)
	at := w.top("Line 10")
	if at < 232 || at > 232+900*0.4 {
		t.Errorf("the line being sung is at %v", at)
	}
	w.position(26 * time.Second) // Line 12
	w.Advance(2 * time.Second)
	if now := w.top("Line 12"); math.Abs(float64(now-at)) > 1 {
		t.Errorf("the next line being sung is at %v, the one before was at %v", now, at)
	}
	// After a seek too.
	w.position(90 * time.Second) // Line 44
	w.Advance(2 * time.Second)
	if now := w.top("Line 44"); math.Abs(float64(now-at)) > 1 {
		t.Errorf("the line sung after a seek is at %v, the one before was at %v", now, at)
	}
}

func TestLyricFontReflowsNowPlaying(t *testing.T) {
	long := strings.TrimSpace(strings.Repeat("ever ", 8))
	w := playing(t, func(a *shell.App) {
		a.Lyrics = lyrics.New(func(t *model.Track) *model.Lyrics {
			l := words(t)
			if l != nil {
				l.Lines[9].Text = long
				l.Lines[9].Translation = "Translated sample"
			}
			return l
		}, a.System.Post)
	})
	w.ClickAt(w.middle("打开正在播放"))
	w.step(time.Second)
	w.position(20 * time.Second)
	w.waitFor(long)
	w.Advance(2 * time.Second)
	at, translated := w.top(long), w.top("Translated sample")
	w.settings.SetLyricFont(settings.LyricFontStandard)
	w.Advance(2 * time.Second)
	if now := w.top(long); math.Abs(float64(now-at)) > 1 {
		t.Errorf("font change moved the active line from %v to %v", at, now)
	}
	if now := w.top("Translated sample"); now >= translated {
		t.Errorf("translation did not move up when the lyric reflowed: %v >= %v", now, translated)
	}
	w.position(26 * time.Second)
	w.Advance(2 * time.Second)
	if now := w.top("Line 12"); math.Abs(float64(now-at)) > 1 {
		t.Errorf("highlight no longer follows the song: %v, want %v", now, at)
	}
}

// A song has dozens of lines, of which only those around the one being sung
// are made.
func TestOnlyLinesInViewAreMade(t *testing.T) {
	w := nowPlaying(t)
	w.position(60 * time.Second)
	w.Advance(2 * time.Second)
	lines := 0
	for i := range 60 {
		if _, ok := w.shown(fmt.Sprintf("Line %d", i+1)); ok {
			lines++
		}
	}
	if lines < 8 || lines > 30 {
		t.Errorf("%d lines of 60 are made", lines)
	}
	before := w.Stats()
	for i := range 15 {
		w.position(60*time.Second + time.Duration(i)*100*time.Millisecond)
	}
	if n := w.Stats().Made - before.Made; n != 0 {
		t.Errorf("made %d elements within a line", n)
	}
}

func TestLineClickedIsPlayed(t *testing.T) {
	w := nowPlaying(t)
	w.position(20 * time.Second)
	w.Advance(2 * time.Second)
	w.ClickAt(w.middle("Line 12"))
	if n := len(w.engine.seeks); n == 0 || w.engine.seeks[n-1] != 26*time.Second {
		t.Errorf("sought %v, want 26s", w.engine.seeks)
	}
}

func TestBrowsedLyricsComeBack(t *testing.T) {
	w := nowPlaying(t)
	w.position(20 * time.Second)
	w.Advance(2 * time.Second)
	at := w.top("Line 10")
	lyrics := ui.Point{X: 300, Y: 500}
	w.Wheel(lyrics, 0, 40, false, 0)
	w.Advance(600 * time.Millisecond)
	if now := w.top("Line 10"); math.Abs(float64(at-100-now)) > 1 {
		t.Errorf("a notch of the wheel took the line from %v to %v", at, now)
	}
	// The song goes on meanwhile.
	w.position(26 * time.Second)
	browsed := w.top("Line 12")
	w.Advance(time.Second)
	if now := w.top("Line 12"); now != browsed {
		t.Errorf("the lyrics moved from %v to %v under the user", browsed, now)
	}
	w.Advance(3 * time.Second)
	if now := w.top("Line 12"); math.Abs(float64(now-at)) > 1 {
		t.Errorf("the line being sung is at %v after browsing, want %v", now, at)
	}
}

func TestLyricsBrowsedToTheirEnds(t *testing.T) {
	w := nowPlaying(t)
	lyrics := ui.Point{X: 300, Y: 500}
	for range 80 {
		w.Wheel(lyrics, 0, 400, false, 0)
	}
	w.Advance(time.Second)
	if at := w.top("Line 60"); at < 232 || at > 700 {
		t.Errorf("the last line is at %v at the end", at)
	}
	for range 80 {
		w.Wheel(lyrics, 0, -400, false, 0)
	}
	w.Advance(time.Second)
	if at := w.top("Line 1"); at < 232 || at > 400 {
		t.Errorf("the first line is at %v at the beginning", at)
	}
}

// A song without lyrics shows its name in their place.
func TestSongWithoutLyrics(t *testing.T) {
	w := nowPlaying(t)
	w.ClickAt(w.middle("下一首"))
	w.until(func() bool { return !w.app.Lyrics.Loading().Peek() })
	w.step(time.Second)
	w.step(time.Second)
	w.wants("Line 1", false)
	if y := w.top("Song 2"); y < 300 {
		t.Errorf("the name of the song is at %v, where it goes over lyrics", y)
	}
}

func TestRepeatAndShuffleInBothBars(t *testing.T) {
	w := playing(t)
	press := func(now, next string) {
		t.Helper()
		if err := w.Click(now); err != nil {
			t.Fatal(err)
		}
		w.step(300 * time.Millisecond)
		if _, ok := w.shown(next); !ok {
			t.Errorf("after %q there is no %q", now, next)
		}
	}
	for i := range 2 {
		if i == 1 {
			w.ClickAt(w.middle("打开正在播放"))
			w.step(time.Second)
		}
		press("列表循环", "单曲循环")
		press("单曲循环", "不循环")
		press("不循环", "列表循环")
		press("随机播放", "随机播放：开")
		press("随机播放：开", "随机播放")
	}
}

func TestQueueIsReordered(t *testing.T) {
	w := playing(t)
	w.ClickAt(w.middle("播放队列"))
	w.step(time.Second)
	row := func(i int) ui.Point { return ui.Point{X: 400, Y: 270 + float32(i)*65} }
	// A double click, as the desktop sends it: the first press counts one.
	double := func(p ui.Point) { w.ClickCount(p, 1); w.ClickCount(p, 2) }
	double(row(2)) // Song 4, after which Song 5 and on play
	w.step(time.Second)
	if w.engine.loaded != "/music/004.m4a" {
		t.Fatalf("a double click played %q", w.engine.loaded)
	}
	from := row(1)
	w.Drag(from, ui.Point{X: from.X, Y: from.Y + 3*65})
	w.step(time.Second)
	var order []string
	for _, e := range w.playback.UpNext().Peek()[:5] {
		order = append(order, e.Track.Title)
	}
	if got := fmt.Sprint(order); got != "[Song 5 Song 7 Song 8 Song 6 Song 9]" {
		t.Errorf("the queue is %v", got)
	}
	double(row(2))
	w.step(time.Second)
	if w.engine.loaded != "/music/008.m4a" {
		t.Errorf("a double click played %q", w.engine.loaded)
	}
}

// The line being sung shows on the player bar while the pointer is on the
// progress.
func TestLineOnThePlayerBar(t *testing.T) {
	w := playing(t)
	w.position(time.Second)
	w.MoveTo(w.middle("播放进度"))
	w.Advance(time.Second)
	if w.HasText("Line") {
		t.Errorf("shows a line before the first is sung: %q", w.Texts())
	}
	w.position(4 * time.Second)
	w.Advance(time.Second)
	if !w.HasExactText("Line 2") {
		t.Errorf("no line in %q", w.Texts())
	}
	w.position(22500 * time.Millisecond) // the rest
	w.Advance(time.Second)
	if w.HasText("Line") {
		t.Errorf("shows a line in a rest: %q", w.Texts())
	}
}

func TestSleepTimer(t *testing.T) {
	w := nowPlaying(t)
	click := func(label string) {
		t.Helper()
		if err := w.Click(label); err != nil {
			t.Fatalf("%v in %q", err, w.Texts())
		}
		w.step(400 * time.Millisecond)
	}
	click("更多")
	click("睡眠定时")
	click("30 分钟")
	if left := time.Until(w.playback.Sleep().Peek().At); left < 29*time.Minute || left > 30*time.Minute {
		t.Errorf("sleeps in %v", left)
	}
	if !w.HasExactText("30 分钟后停止播放") {
		t.Errorf("says nothing: %q", w.Texts())
	}
	click("更多")
	click("睡眠定时")
	click("自定义…")
	w.Type("7x5")
	w.step(100 * time.Millisecond)
	click("开始")
	if left := time.Until(w.playback.Sleep().Peek().At); left < 74*time.Minute || left > 75*time.Minute {
		t.Errorf("sleeps in %v", left)
	}
}

// pluginSong plays a plugin track through the same player UI as a local file.
func pluginSong(t *testing.T) *window {
	t.Helper()
	w := openPlugins(t)
	w.addSource("src.one", `export function like({id,on}) { if (id !== "online" || typeof on !== "boolean") throw new Error("invalid like"); }
export function search() { return {tracks:[]}; }`)
	w.library(navigation.Songs)
	w.playback.PlayInOrder(playback.Songs{Tracks: []*model.Track{{Source: "src.one", ID: "online", Title: "Online song", Duration: time.Minute}}})
	w.step(time.Second)
	return w
}

func TestLocalHeartsHiddenInPlayerAndNowPlaying(t *testing.T) {
	w := playing(t)
	w.wants("喜欢", false)
	w.ClickAt(w.middle("打开正在播放"))
	w.step(time.Second)
	w.wants("喜欢", false)
	w.wants("取消喜欢", false)
}

// The heart likes the song, in either bar, and both show it.
func TestHeartLikesTheSong(t *testing.T) {
	w := pluginSong(t)
	if err := w.Click("喜欢"); err != nil {
		t.Fatal(err)
	}
	w.step(500 * time.Millisecond)
	w.wants("取消喜欢", true)
	w.ClickAt(w.middle("打开正在播放"))
	w.step(time.Second)
	w.wants("取消喜欢", true)
	if err := w.Click("取消喜欢"); err != nil {
		t.Fatal(err)
	}
	w.step(500 * time.Millisecond)
	w.wants("取消喜欢", false)
}

// fullScreenPlaying is a window playing Song 1, whose full screen state the
// test controls.
func fullScreenPlaying(t *testing.T, on bool) (*window, *ui.Signal[bool]) {
	t.Helper()
	screen := ui.NewSignal(on)
	w := playing(t, func(a *shell.App) {
		a.FullScreen = screen
		a.ToggleFullScreen = func() { screen.Set(!screen.Peek()) }
	})
	return w, screen
}

// In full screen, the tabs and the bar hide once the pointer rests, and a
// movement shows them again at once.
func TestFullScreenHidesTheControlsWhenThePointerRests(t *testing.T) {
	w, _ := fullScreenPlaying(t, true)
	w.ClickAt(w.middle("打开正在播放"))
	w.step(time.Second)
	w.MoveTo(ui.Point{X: width / 2, Y: height / 2})
	w.step(2 * time.Second)
	w.wants("收起", true)
	w.wants("播放队列", true)
	w.step(2 * time.Second)
	w.wants("收起", false)
	w.wants("播放队列", false)

	w.MoveTo(ui.Point{X: width/2 + 1, Y: height / 2})
	w.Frame()
	w.wants("收起", true)
	w.wants("播放队列", true)

	w.MoveTo(ui.Point{X: width/2 + 2, Y: height / 2})
	w.step(2 * time.Second)
	w.wants("收起", true)
	w.step(2 * time.Second)
	w.wants("收起", false)
}

// Entering full screen starts the rest, and leaving it shows the controls for
// good; in a windowed window they never hide.
func TestFullScreenTogglesAutoHide(t *testing.T) {
	w, screen := fullScreenPlaying(t, false)
	w.ClickAt(w.middle("打开正在播放"))
	w.step(time.Second)
	w.MoveTo(ui.Point{X: width / 2, Y: height / 2})
	w.step(5 * time.Second)
	w.wants("收起", true)

	screen.Set(true)
	w.step(time.Second)
	w.MoveTo(ui.Point{X: width/2 + 1, Y: height / 2})
	w.step(4 * time.Second)
	w.wants("收起", false)

	screen.Set(false)
	w.step(300 * time.Millisecond)
	w.wants("收起", true)
	w.wants("播放队列", true)
	w.step(10 * time.Second)
	w.wants("收起", true)
}

// Moving the pointer over the progress bar keeps the controls from hiding.
func TestFullScreenKeepsControlsAwakeOverTheProgress(t *testing.T) {
	w, _ := fullScreenPlaying(t, true)
	w.ClickAt(w.middle("打开正在播放"))
	w.step(time.Second)
	w.MoveTo(w.along("播放进度", 0.2, 0.5))
	for _, x := range []float32{0.3, 0.4, 0.5} {
		w.step(2 * time.Second)
		w.wants("收起", true)
		w.MoveTo(w.along("播放进度", x, 0.5))
	}
	w.step(2 * time.Second)
	w.wants("收起", true)
	w.step(2 * time.Second)
	w.wants("收起", false)
}

// The More menu enters full screen; the adjacent bar button leaves it.
func TestNowPlayingFullScreenMenuAndExitButton(t *testing.T) {
	w, screen := fullScreenPlaying(t, false)
	w.ClickAt(w.middle("打开正在播放"))
	w.step(time.Second)
	w.wants("退出全屏", false)
	w.click("更多")
	w.waitFor("进入全屏")
	if w.top("进入全屏") <= w.top("睡眠定时") {
		t.Fatal("Enter Full Screen must be below Sleep Timer")
	}
	w.click("进入全屏")
	w.Frame()
	if !screen.Peek() {
		t.Fatal("the More menu did not enter full screen")
	}
	w.step(4 * time.Second)
	w.wants("退出全屏", false)
	w.MoveTo(ui.Point{X: width / 2, Y: height / 2})
	w.Frame()
	if exit, more := w.middle("退出全屏"), w.middle("更多"); exit.X >= more.X || exit.Y != more.Y {
		t.Fatal("Exit Full Screen must be immediately to the left of More")
	}
	w.click("更多")
	w.waitFor("睡眠定时")
	w.wants("进入全屏", false)
	w.Key(0, ui.KeyEscape)
	w.step(300 * time.Millisecond)
	w.click("退出全屏")
	w.Frame()
	if screen.Peek() {
		t.Fatal("the bar button did not leave full screen")
	}
	w.wants("退出全屏", false)
}

// F11 toggles full screen with no button of the player.
func TestF11TogglesFullScreen(t *testing.T) {
	w, screen := fullScreenPlaying(t, false)
	w.Key(0, ui.KeyF11)
	w.Frame()
	if !screen.Peek() {
		t.Fatal("F11 did not enter full screen")
	}
	w.Key(0, ui.KeyF11)
	w.Frame()
	if screen.Peek() {
		t.Error("F11 did not leave full screen")
	}
}

// pixel is the color at a point of the window.
func (w *window) pixel(p ui.Point) (r, g, b uint32) {
	img := w.Image()
	scale := float32(img.Bounds().Dy()) / height
	r, g, b, _ = img.At(int(p.X*scale), int(p.Y*scale)).RGBA()
	return r >> 8, g >> 8, b >> 8
}

// The tab that was just chosen is filled while the pointer is still on it: its
// dark words are unreadable on the color of a tab under the pointer.
func TestTheChosenTabIsFilledUnderThePointer(t *testing.T) {
	w := nowPlaying(t)
	r, _ := w.shown("播放队列") // before the list of that name shows too
	w.ClickAt(w.middle("播放队列"))
	w.step(time.Second)
	if r, g, b := w.pixel(ui.Point{X: r.X + 10, Y: r.Y + r.H/2}); min(r, g, b) < 200 {
		t.Errorf("the chosen tab is %d %d %d", r, g, b)
	}
}

// The heart that was just clicked is red while the pointer is still on it.
func TestTheLikedHeartIsRedUnderThePointer(t *testing.T) {
	w := pluginSong(t)
	w.ClickAt(w.middle("喜欢"))
	w.step(time.Second)
	at := w.middle("取消喜欢")
	if r, g, _ := w.pixel(at); r < 200 || g > 150 {
		r, g, b := w.pixel(at)
		t.Errorf("the heart is %d %d %d", r, g, b)
	}
}

// Shuffle and repeat of Now Playing look the same on, in the theme's color with
// a dot, and off, in white without one. Repeating one song is on too.
func TestShuffleAndRepeatLookAlike(t *testing.T) {
	w := playing(t)
	w.ClickAt(w.middle("打开正在播放"))
	w.step(time.Second)
	// The strongest color of the icon, and of where the dot is.
	look := func(label string) (icon, dot [3]uint32) {
		t.Helper()
		w.MoveTo(ui.Point{X: 5, Y: 5})
		w.wait(600 * time.Millisecond)
		r, ok := w.shown(label)
		if !ok {
			t.Fatalf("no %q", label)
		}
		img := w.Image()
		scale := float32(img.Bounds().Dy()) / height
		brightest := func(x, y, w, h float32) (out [3]uint32) {
			for py := int(y * scale); py < int((y+h)*scale); py++ {
				for px := int(x * scale); px < int((x+w)*scale); px++ {
					r, g, b, _ := img.At(px, py).RGBA()
					if r+g+b > (out[0]+out[1]+out[2])<<8 {
						out = [3]uint32{r >> 8, g >> 8, b >> 8}
					}
				}
			}
			return out
		}
		mid := r.X + r.W/2
		return brightest(mid-14, r.Y+r.H/2-14, 28, 28), brightest(mid-2, r.Y+54, 4, 4)
	}
	press := func(label string) {
		t.Helper()
		if err := w.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	near := func(a, b [3]uint32) bool {
		for i := range a {
			if max(a[i], b[i])-min(a[i], b[i]) > 6 {
				return false
			}
		}
		return true
	}
	accent := [3]uint32{0xd6, 0xb0, 0xfa} // lilac, the theme's unless another is picked
	white := [3]uint32{255, 255, 255}

	offIcon, offDot := look("随机播放")
	press("随机播放")
	onIcon, onDot := look("随机播放：开")
	if !near(offIcon, white) || !near(onIcon, accent) || !near(onDot, accent) || near(offDot, onDot) {
		t.Fatalf("shuffle is %v dot %v, then %v dot %v", offIcon, offDot, onIcon, onDot)
	}
	for _, c := range []struct {
		label     string
		icon, dot [3]uint32
	}{{"列表循环", onIcon, onDot}, {"单曲循环", onIcon, onDot}, {"不循环", offIcon, offDot}} {
		icon, dot := look(c.label)
		if !near(icon, c.icon) || !near(dot, c.dot) {
			t.Errorf("%s is %v with the dot %v, shuffle is %v and %v", c.label, icon, dot, c.icon, c.dot)
		}
		press(c.label)
	}
}

func TestWordTimedLineInteractions(t *testing.T) {
	const text = "晴 River 晴 River 晴 River 晴 River 晴 River 晴 River"
	w := playing(t, func(a *shell.App) {
		a.Playback.SetVolume(0)
		a.Lyrics = lyrics.New(func(t *model.Track) *model.Lyrics {
			l := words(t)
			if l != nil {
				line := &l.Lines[9]
				line.Text = text
				line.Words = []model.LyricWord{
					{Start: line.Start, End: 21 * time.Second, Text: "晴 River "},
					{Start: 21 * time.Second, End: 22 * time.Second, Text: strings.TrimPrefix(text, "晴 River ")},
				}
				line.Translation = "Clear"
			}
			return l
		}, a.System.Post)
	})
	if w.engine.volume != 0 || w.playback.Volume().Peek() != 0 {
		t.Fatal("not muted")
	}
	w.ClickAt(w.middle("打开正在播放"))
	w.step(time.Second)
	w.position(20 * time.Second)
	w.waitFor(text)
	w.Advance(time.Second)
	at := w.top(text)
	if w.top("Clear") < at+80 {
		t.Fatal("translation overlaps wrapped line")
	}
	// Sample only the lyric, away from the moving transport controls.
	ink := func() uint64 {
		img := w.Image()
		var sum uint64
		for y := int(at); y < int(at)+40; y++ {
			for x := 40; x < 340; x++ {
				sum += uint64(img.RGBAAt(x, y).R)
			}
		}
		return sum
	}
	before := ink()
	made := w.Stats().Made
	w.position(20500 * time.Millisecond)
	sample := ink()
	w.Advance(60 * time.Millisecond)
	if ink() == sample {
		t.Fatal("no sweep between engine samples")
	}
	w.Advance(200 * time.Millisecond)
	stalled := ink()
	w.Advance(200 * time.Millisecond)
	if ink() != stalled {
		t.Fatal("sweep continued without position updates")
	}
	if w.Stats().Made != made {
		t.Fatal("rebuilt line while sweeping")
	}
	if ink() <= before {
		t.Fatal("word did not brighten")
	}
	w.playback.SetCurrentPlaying(false)
	w.Advance(time.Second)
	paused := ink()
	w.Advance(time.Second)
	if ink() != paused {
		t.Fatal("sweep moved while paused")
	}
	w.playback.Scrub(21 * time.Second)
	w.Frame()
	if !w.playback.Seeking().Peek() {
		t.Fatal("advanced during drag")
	}
	w.ClickAt(w.middle(text))
	if n := len(w.engine.seeks); n == 0 || w.engine.seeks[n-1] != 20*time.Second {
		t.Fatal(w.engine.seeks)
	}
	w.position(20 * time.Second)
	if w.playback.Seeking().Peek() {
		t.Fatal("did not re-anchor")
	}
	w.playback.SetCurrentPlaying(true)
	w.Wheel(ui.Point{X: 300, Y: 500}, 0, 40, false, 0)
	w.Advance(time.Second)
	if w.top(text) >= at {
		t.Fatal("did not browse")
	}
	w.Advance(4 * time.Second)
	if math.Abs(float64(w.top(text)-at)) > 1 {
		t.Fatal("did not resume following")
	}
	w.SetReduceMotion(true)
	w.position(21500 * time.Millisecond)
	w.playback.Next()
	w.step(time.Second)
	w.wants(text, false)
}

func heldWordWindow(t *testing.T) *window {
	w := playing(t, func(a *shell.App) {
		a.Playback.SetVolume(0)
		a.Lyrics = lyrics.New(func(track *model.Track) *model.Lyrics {
			l := words(track)
			if l != nil {
				for i := 7; i <= 8; i++ {
					line := &l.Lines[i]
					line.Text += "word"
					line.Words = []model.LyricWord{
						{Start: line.Start, End: line.Start + 400*time.Millisecond, Text: "Line "},
						{Start: line.Start + 400*time.Millisecond, End: line.Start + 1700*time.Millisecond, Text: strings.TrimPrefix(line.Text, "Line ")},
					}
				}
			}
			return l
		}, a.System.Post)
	})
	if w.engine.volume != 0 || w.playback.Volume().Peek() != 0 {
		t.Fatal("not muted")
	}
	w.ClickAt(w.middle("打开正在播放"))
	return w
}

func TestHeldWordKeepsGlyphPositions(t *testing.T) {
	w := heldWordWindow(t)
	w.position(16600 * time.Millisecond)
	w.waitFor("Line 8word")
	w.Advance(time.Second)

	// Once the row settles, only the mask advances. A glyph moving
	// vertically would darken pixels along its trailing edge.
	top := int(w.top("Line 8word"))
	var previous [300][70]uint8
	columns := func(ms int) [300]bool {
		img := w.Image()
		var ink [300]bool
		var peak uint8
		for x := range ink {
			for y := top; y < top+70; y++ {
				red := img.RGBAAt(x+40, y).R
				if int(previous[x][y-top]) > int(red)+1 {
					t.Fatalf("glyph lost ink at %d ms (%d, %d)", ms, x+40, y)
				}
				previous[x][y-top] = red
				peak = max(peak, red)
				if red > img.RGBAAt(40, y).R+12 {
					ink[x] = true
				}
			}
		}
		// The completed prefix stays pure white, even during the final rest.
		if want := 255; int(peak) < want-2 || int(peak) > want+2 {
			t.Fatalf("held word peak red = %d, want %d", peak, want)
		}
		return ink
	}
	before := columns(16600)
	for _, ms := range []int{17000, 17400, 17600, 17700, 17800, 17900} {
		w.position(time.Duration(ms) * time.Millisecond)
		after := columns(ms)
		for x := 1; x < len(before)-1; x++ {
			if after[x] && !before[x-1] && !before[x] && !before[x+1] {
				t.Fatalf("held word spread at %d ms, column %d", ms, x)
			}
		}
	}

}

// A held word ends before the next line. The clock must cross the gap
// without a position event at the boundary.
func TestWordTimedBoundaryBetweenReports(t *testing.T) {
	w := heldWordWindow(t)
	w.position(17800 * time.Millisecond)
	w.waitFor("Line 8word")
	w.Advance(time.Second)
	before := w.top("Line 9word")
	w.position(17920 * time.Millisecond)
	w.Advance(500 * time.Millisecond)
	if after := w.top("Line 9word"); after >= before-20 {
		t.Fatalf("next line did not move across a rest: %v to %v", before, after)
	}
}

func TestFullScreenDismiss(t *testing.T) {
	for _, collapse := range []bool{false, true} {
		t.Run(fmt.Sprintf("collapse=%t", collapse), func(t *testing.T) {
			w, screen, requests := delayedFullScreen(t, true)
			if collapse {
				w.ClickAt(w.middle("收起"))
			} else {
				w.Key(0, ui.KeyEscape)
				w.Key(0, ui.KeyEscape)
				w.Key(0, ui.KeyF11)
			}
			w.step(time.Second)
			if *requests != 1 || w.app.Navigation.NowPlaying().Peek() == collapse {
				t.Fatalf("exit requests=%d, now playing=%v", *requests, w.app.Navigation.NowPlaying().Peek())
			}
			screen.Set(false)
			w.Frame()
			if !collapse {
				w.Key(0, ui.KeyEscape)
				w.step(time.Second)
			}
			if w.app.Navigation.NowPlaying().Peek() || *requests != 1 {
				t.Fatal("failed to close after exit")
			}
		})
	}
}

func TestFullScreenEscapeLayers(t *testing.T) {
	screen := ui.NewSignal(true)
	w := playing(t, func(a *shell.App) {
		a.Playback.SetVolume(0)
		a.FullScreen = screen
		a.ToggleFullScreen = func() { screen.Set(!screen.Peek()) }
	})
	if w.engine.volume != 0 || w.playback.Volume().Peek() != 0 {
		t.Fatal("unmuted")
	}
	w.ClickAt(w.middle("打开正在播放"))
	w.step(time.Second)
	w.click("更多")
	w.waitFor("睡眠定时")
	w.Key(0, ui.KeyEscape)
	w.step(time.Second)
	if !screen.Peek() || !w.app.Navigation.NowPlaying().Peek() || w.HasExactText("睡眠定时") {
		t.Fatal("menu did not close first")
	}
	w.click("更多")
	w.click("睡眠定时")
	w.click("自定义…")
	w.waitFor("开始")
	w.Key(0, ui.KeyEscape)
	w.step(time.Second)
	if !screen.Peek() || !w.app.Navigation.NowPlaying().Peek() || w.HasExactText("开始") {
		t.Fatal("dialog did not close first")
	}
	w.KeyPress(0, ui.KeyEscape)
	w.KeyRepeat(0, ui.KeyEscape)
	w.KeyRelease(0, ui.KeyEscape)
	if screen.Peek() || !w.app.Navigation.NowPlaying().Peek() {
		t.Fatal("held Escape should only exit full screen")
	}
	w.Key(0, ui.KeyEscape)
	if w.app.Navigation.NowPlaying().Peek() {
		t.Fatal("second Escape should close Now Playing")
	}
}

func delayedFullScreen(t *testing.T, on bool) (*window, *ui.Signal[bool], *int) {
	t.Helper()
	screen := ui.NewSignal(on)
	requests := 0
	w := playing(t, func(a *shell.App) {
		a.Playback.SetVolume(0)
		a.FullScreen = screen
		a.ToggleFullScreen = func() { requests++ }
	})
	if w.engine.volume != 0 || w.playback.Volume().Peek() != 0 {
		t.Fatal("unmuted")
	}
	w.ClickAt(w.middle("打开正在播放"))
	w.step(time.Second)
	return w, screen, &requests
}

func TestFullScreenCollapseBeforeEntry(t *testing.T) {
	w, screen, requests := delayedFullScreen(t, false)
	w.click("更多")
	w.waitFor("进入全屏")
	w.click("进入全屏")
	w.ClickAt(w.middle("收起"))
	w.step(500 * time.Millisecond)
	if *requests != 1 || w.app.Navigation.NowPlaying().Peek() {
		t.Fatalf("before entry: requests=%d open=%v", *requests, w.app.Navigation.NowPlaying().Peek())
	}
	screen.Set(true)
	w.Frame()
	if *requests != 2 {
		t.Fatalf("late entry got %d requests, want entry and exit", *requests)
	}
	screen.Set(false)
	w.Frame()
	screen.Set(true)
	w.Frame()
	if *requests != 2 {
		t.Fatal("cancelled unrelated native full screen")
	}
}

func TestFullScreenRefusedExit(t *testing.T) {
	w, screen, requests := delayedFullScreen(t, true)
	w.Key(0, ui.KeyEscape)
	w.step(3 * time.Second)
	w.Key(0, ui.KeyEscape)
	w.step(time.Second)
	if *requests != 1 || w.app.Navigation.NowPlaying().Peek() {
		t.Fatalf("stuck after denial: requests=%d open=%v", *requests, w.app.Navigation.NowPlaying().Peek())
	}
	w.Key(0, ui.KeyF11)
	if *requests != 2 {
		t.Fatal("F11 cannot retry")
	}
	screen.Set(false)
	w.Frame()
	w.Key(0, ui.KeyF11)
	if *requests != 3 {
		t.Fatal("F11 cannot enter again")
	}
}

func TestFullScreenRefusedEntry(t *testing.T) {
	w, screen, requests := delayedFullScreen(t, false)
	w.click("更多")
	w.waitFor("进入全屏")
	w.click("进入全屏")
	w.ClickAt(w.middle("收起"))
	w.step(3 * time.Second)
	screen.Set(true)
	w.Frame()
	if *requests != 1 {
		t.Fatal("an expired request cancelled a later native entry")
	}
}

func TestFullScreenOutsidePlayer(t *testing.T) {
	w, screen, requests := delayedFullScreen(t, false)
	w.ClickAt(w.middle("收起"))
	w.step(time.Second)
	w.Key(0, ui.KeyF11)
	w.ClickAt(w.middle("打开正在播放"))
	w.step(500 * time.Millisecond)
	w.ClickAt(w.middle("收起"))
	screen.Set(true)
	w.step(time.Second)
	if *requests != 1 || !screen.Peek() || w.app.Navigation.NowPlaying().Peek() {
		t.Fatal("closing the player cancelled a library F11 request")
	}
}
