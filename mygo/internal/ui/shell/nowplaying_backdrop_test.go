package shell_test

import (
	"errors"
	"image"
	"image/color"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/artwork"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// splitCover returns a high-contrast two-tone cover so that blurring preserves
// visible color variation after scaling to the viewport.
func splitCover(path string, side int) (image.Image, error) {
	if path == "fail" {
		return nil, errors.New("corrupt cover")
	}
	if side <= 0 {
		side = 64
	}
	left, right := color.RGBA{240, 40, 70, 255}, color.RGBA{20, 170, 240, 255}
	if path == "dark" {
		left = color.RGBA{0, 0, 0, 255}
		right = left
	}
	if path == "navy" {
		left = color.RGBA{12, 24, 54, 255}
		right = left
	}
	if path == "light" {
		left = color.RGBA{255, 255, 255, 255}
		right = left
	}
	if path == "alt" {
		left, right = color.RGBA{40, 230, 90, 255}, color.RGBA{240, 180, 20, 255}
	}
	img := image.NewRGBA(image.Rect(0, 0, side, side))
	for y := range side {
		for x := range side {
			if x < side/2 {
				img.SetRGBA(x, y, left)
			} else {
				img.SetRGBA(x, y, right)
			}
		}
	}
	return img, nil
}

// backdropSamples are background pixels clear of the cover, lyrics, and controls.
var backdropSamples = []ui.Point{
	{X: 20, Y: 100},
	{X: 20, Y: 350},
	{X: 20, Y: 600},
	{X: 20, Y: 820},
	{X: 500, Y: 20},
	{X: 1410, Y: 20},
}

func snapshotAt(img *image.RGBA, pts []ui.Point) []color.RGBA {
	out := make([]color.RGBA, len(pts))
	for i, p := range pts {
		out[i] = img.RGBAAt(int(p.X), int(p.Y))
	}
	return out
}

func sameSnap(a, b []color.RGBA, d int) bool {
	for i := range a {
		if !near(a[i], b[i], d) {
			return false
		}
	}
	return true
}

func hasVariation(snap []color.RGBA, d int) bool {
	for i := 1; i < len(snap); i++ {
		if !near(snap[0], snap[i], d) {
			return true
		}
	}
	return false
}

func launchBackdrop(t *testing.T) (w *window, step func(time.Duration), backdropLoads *atomic.Int64) {
	t.Helper()
	var loads, posts, largeLoads atomic.Int64
	load := func(path string, side int) (image.Image, error) {
		loads.Add(1)
		if side == 240 {
			largeLoads.Add(1)
		}
		return splitCover(path, side)
	}
	w = launch(t, nil, func(app *shell.App) {
		post := app.System.Post
		counted := func(fn func()) { post(fn); posts.Add(1) }
		app.Artwork = artwork.New(splitCover, post)
		app.Tone = artwork.NewTone(load, counted)
	})
	step = func(d time.Duration) {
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
	return w, step, &largeLoads
}

func TestNowPlayingDynamicBackdropStaticDuringPlaybackAndPause(t *testing.T) {
	w, step, largeLoads := launchBackdrop(t)
	song := &model.Track{
		Source: "test", ID: "split", Title: "Song Split", Cover: "split",
		Duration: 3 * time.Minute, Album: model.AlbumRef{ID: "split"},
	}

	// Even with DynamicBackdrop enabled, playing while Now Playing is closed
	// must not trigger any 240px backdrop loads.
	w.settings.Set(settings.DynamicBackdrop, true)
	w.playback.PlayInOrder(playback.Songs{Tracks: []*model.Track{song}})
	step(500 * time.Millisecond)
	if n := largeLoads.Load(); n != 0 {
		t.Fatalf("expected 0 backdrop loads while Now Playing is closed, got %d", n)
	}

	// Disable before opening Now Playing to verify the default flat tone first.
	w.settings.Set(settings.DynamicBackdrop, false)
	w.app.Navigation.OpenNowPlaying(navigation.Lyrics)
	step(2 * time.Second)
	flat := snapshotAt(w.Image(), backdropSamples)
	if hasVariation(flat, 2) {
		t.Fatalf("expected flat tone backdrop while disabled, got %v", flat)
	}

	// Enabling DynamicBackdrop lazily loads 240px and renders spatial variation.
	w.settings.Set(settings.DynamicBackdrop, true)
	w.until(func() bool { return largeLoads.Load() >= 1 && w.app.Tone.Backdrop().Peek() != nil })
	step(2 * time.Second)
	if n := largeLoads.Load(); n != 1 {
		t.Fatalf("expected 1 backdrop load after enabling, got %d", n)
	}
	t0 := snapshotAt(w.Image(), backdropSamples)
	if !hasVariation(t0, 6) {
		t.Fatalf("expected blurred backdrop with color variation after enabling, got %v", t0)
	}

	// The background neither requests more frames nor changes while playing.
	frames := w.Stats().Frames
	step(15 * time.Second)
	t1 := snapshotAt(w.Image(), backdropSamples)
	if !sameSnap(t0, t1, 0) || w.Animating() || w.FrameRequested() || w.Stats().Frames != frames {
		t.Fatalf("expected still background during playback, got %v -> %v with %d additional frames", t0, t1, w.Stats().Frames-frames)
	}

	// Pause changes the controls only.
	w.playback.Toggle()
	if w.playback.Playing().Peek() {
		t.Fatal("expected playback to be paused")
	}
	step(2 * time.Second)
	if w.Animating() {
		t.Fatal("expected no active animation after pause settle")
	}
	p0 := snapshotAt(w.Image(), backdropSamples)
	step(15 * time.Second)
	p1 := snapshotAt(w.Image(), backdropSamples)
	if !sameSnap(t1, p0, 0) || !sameSnap(p0, p1, 0) {
		t.Fatalf("expected backdrop pixels to stop changing while paused, got %v -> %v", p0, p1)
	}

	// Resuming does not move the background.
	w.playback.Toggle()
	if !w.playback.Playing().Peek() {
		t.Fatal("expected playback to resume")
	}
	step(15 * time.Second)
	p2 := snapshotAt(w.Image(), backdropSamples)
	if !sameSnap(p1, p2, 0) || w.Animating() || w.FrameRequested() {
		t.Fatalf("expected still backdrop after resuming, got %v -> %v", p1, p2)
	}

	// Disabling DynamicBackdrop while playing returns to flat tone and stops animation.
	w.settings.Set(settings.DynamicBackdrop, false)
	step(2 * time.Second)
	if w.Animating() || w.FrameRequested() {
		t.Fatalf("expected zero animation after disabling backdrop (animating=%v frameRequested=%v)", w.Animating(), w.FrameRequested())
	}
	if off := snapshotAt(w.Image(), backdropSamples); hasVariation(off, 2) {
		t.Fatalf("expected flat tone after disabling backdrop, got %v", off)
	}
	if notes := append(w.OwnedWrites(), w.Untracked()...); len(notes) > 0 {
		t.Fatalf("reactive hygiene violations: %v", notes)
	}
}

func TestNowPlayingDynamicBackdropNoRedrawWhenOpenedPaused(t *testing.T) {
	w, step, largeLoads := launchBackdrop(t)
	w.app.Navigation.OpenNowPlaying(navigation.Lyrics)
	step(2 * time.Second)
	if w.playback.Playing().Peek() {
		t.Fatal("expected playback to start paused")
	}
	if w.Animating() {
		t.Fatal("expected Now Playing open animation to have settled")
	}

	// Toggling the backdrop on while paused must not request frames.
	w.settings.Set(settings.DynamicBackdrop, true)
	w.Frame()
	if w.Animating() || w.FrameRequested() {
		t.Fatalf("expected zero backdrop animation/redraw when toggled paused (animating=%v frameRequested=%v)", w.Animating(), w.FrameRequested())
	}

	// Closing, loading a paused song with a real cover, and reopening Now Playing
	// must render the blurred backdrop and settle with zero ongoing redraws.
	w.app.Navigation.CloseNowPlaying()
	step(time.Second)
	song := &model.Track{
		Source: "test", ID: "paused", Title: "Song Paused", Cover: "paused",
		Duration: 3 * time.Minute, Album: model.AlbumRef{ID: "paused"},
	}
	w.playback.PlayInOrder(playback.Songs{Tracks: []*model.Track{song}})
	w.playback.Toggle() // pause before opening Now Playing
	if w.playback.Playing().Peek() {
		t.Fatal("expected song to be paused")
	}
	w.app.Navigation.OpenNowPlaying(navigation.Lyrics)
	w.until(func() bool { return largeLoads.Load() >= 1 && w.app.Tone.Backdrop().Peek() != nil })
	step(2 * time.Second)
	if w.Animating() || w.FrameRequested() {
		t.Fatalf("expected settled paused Now Playing with real cover (animating=%v frameRequested=%v)", w.Animating(), w.FrameRequested())
	}
	p0 := snapshotAt(w.Image(), backdropSamples)
	if !hasVariation(p0, 6) {
		t.Fatalf("expected rendered blurred backdrop before asserting stillness, got %v", p0)
	}
	step(15 * time.Second)
	p1 := snapshotAt(w.Image(), backdropSamples)
	if !sameSnap(p0, p1, 0) {
		t.Fatalf("expected static backdrop when opened paused, got %v -> %v", p0, p1)
	}
}

func TestNowPlayingDynamicBackdropIdleWhenCoverMissingOrFailing(t *testing.T) {
	w, step, largeLoads := launchBackdrop(t)
	songs := []*model.Track{
		{Source: "test", ID: "nocover", Title: "No Cover", Cover: "", Duration: 3 * time.Minute},
		{Source: "test", ID: "fail", Title: "Broken Cover", Cover: "fail", Duration: 3 * time.Minute},
		{Source: "test", ID: "split", Title: "Valid Cover", Cover: "split", Duration: 3 * time.Minute, Album: model.AlbumRef{ID: "split"}},
		{Source: "test", ID: "nocover2", Title: "No Cover 2", Cover: "", Duration: 3 * time.Minute},
	}
	w.settings.Set(settings.DynamicBackdrop, true)
	w.playback.PlayInOrder(playback.Songs{Tracks: songs})
	w.app.Navigation.OpenNowPlaying(navigation.Lyrics)
	step(2 * time.Second)

	if w.Animating() || w.FrameRequested() {
		t.Fatalf("expected zero animation for coverless playing track (animating=%v frameRequested=%v)", w.Animating(), w.FrameRequested())
	}

	w.playback.Next()
	step(2 * time.Second)
	if w.Animating() || w.FrameRequested() || w.app.Tone.Backdrop().Peek() != nil || hasVariation(snapshotAt(w.Image(), backdropSamples), 2) {
		t.Fatalf("expected zero animation for failed cover playing track (animating=%v frameRequested=%v)", w.Animating(), w.FrameRequested())
	}

	// A valid cover must clear when switching to a coverless track.
	w.playback.Next()
	w.until(func() bool { return largeLoads.Load() >= 1 && w.app.Tone.Backdrop().Peek() != nil })
	step(2 * time.Second)
	if w.Animating() || w.FrameRequested() || !hasVariation(snapshotAt(w.Image(), backdropSamples), 6) {
		t.Fatal("expected a static cover image")
	}
	w.playback.Next()
	step(2 * time.Second)
	if w.Animating() || w.FrameRequested() || w.app.Tone.Backdrop().Peek() != nil || hasVariation(snapshotAt(w.Image(), backdropSamples), 2) {
		t.Fatalf("expected a plain background for the coverless track (animating=%v frameRequested=%v)", w.Animating(), w.FrameRequested())
	}
}

func TestNowPlayingDynamicBackdropRespectsReduceMotionAndWindowHidden(t *testing.T) {
	w, step, largeLoads := launchBackdrop(t)
	song := &model.Track{
		Source: "test", ID: "split", Title: "Song Split", Cover: "split",
		Duration: 3 * time.Minute, Album: model.AlbumRef{ID: "split"},
	}
	w.settings.Set(settings.DynamicBackdrop, true)
	w.playback.PlayInOrder(playback.Songs{Tracks: []*model.Track{song}})
	w.app.Navigation.OpenNowPlaying(navigation.Lyrics)
	w.until(func() bool { return largeLoads.Load() >= 1 && w.app.Tone.Backdrop().Peek() != nil })
	step(2 * time.Second)

	// The same image stays visible under either motion preference.
	w.SetReduceMotion(true)
	step(200 * time.Millisecond)
	if w.Animating() || w.FrameRequested() {
		t.Fatalf("expected zero animation under ReduceMotion (animating=%v frameRequested=%v)", w.Animating(), w.FrameRequested())
	}
	r0 := snapshotAt(w.Image(), backdropSamples)
	if !hasVariation(r0, 6) {
		t.Fatalf("expected blurred backdrop to stay visible under ReduceMotion, got %v", r0)
	}
	step(15 * time.Second)
	r1 := snapshotAt(w.Image(), backdropSamples)
	if !sameSnap(r0, r1, 0) {
		t.Fatalf("expected backdrop to stay still under ReduceMotion, got %v -> %v", r0, r1)
	}

	// Changing the preference must not restart an animation.
	w.SetReduceMotion(false)
	step(15 * time.Second)
	r2 := snapshotAt(w.Image(), backdropSamples)
	if !sameSnap(r1, r2, 0) || w.Animating() || w.FrameRequested() {
		t.Fatalf("unexpected change with ReduceMotion off %v -> %v", r1, r2)
	}

	// Hiding and restoring the window retains the cover.
	w.SetWindowHidden(true)
	step(200 * time.Millisecond)
	if w.Animating() || w.FrameRequested() {
		t.Fatalf("expected zero animation while window is hidden (animating=%v frameRequested=%v)", w.Animating(), w.FrameRequested())
	}
	h0 := snapshotAt(w.Image(), backdropSamples)
	step(15 * time.Second)
	h1 := snapshotAt(w.Image(), backdropSamples)
	if !sameSnap(h0, h1, 0) {
		t.Fatalf("expected backdrop to pause while window is hidden, got %v -> %v", h0, h1)
	}

	// No second load on restore.
	w.SetWindowHidden(false)
	step(15 * time.Second)
	h2 := snapshotAt(w.Image(), backdropSamples)
	if !sameSnap(h1, h2, 0) || largeLoads.Load() != 1 || w.Animating() || w.FrameRequested() {
		t.Fatalf("unexpected change when window returns %v -> %v", h1, h2)
	}
}

func TestNowPlayingDynamicBackdropRemainsStillAndSwitchesAcrossClose(t *testing.T) {
	w, step, largeLoads := launchBackdrop(t)
	songs := []*model.Track{
		{Source: "test", ID: "split", Title: "Song Split", Cover: "split", Duration: 5 * time.Minute, Album: model.AlbumRef{ID: "split"}},
		{Source: "test", ID: "alt", Title: "Song Alt", Cover: "alt", Duration: 5 * time.Minute, Album: model.AlbumRef{ID: "alt"}},
	}
	w.settings.Set(settings.DynamicBackdrop, true)
	w.playback.PlayInOrder(playback.Songs{Tracks: songs})
	w.app.Navigation.OpenNowPlaying(navigation.Lyrics)
	w.until(func() bool { return largeLoads.Load() >= 1 && w.app.Tone.Backdrop().Peek() != nil })
	step(2 * time.Second)

	// Even a long playback session leaves the cover exactly where it was.
	before := snapshotAt(w.Image(), backdropSamples)
	step(125 * time.Second)
	after := snapshotAt(w.Image(), backdropSamples)
	step(15 * time.Second)
	later := snapshotAt(w.Image(), backdropSamples)
	if !sameSnap(before, after, 0) || !sameSnap(after, later, 0) || w.Animating() || w.FrameRequested() {
		t.Fatalf("background moved during long playback %v -> %v", after, later)
	}

	// Close Now Playing, switch to a new cover while closed (must do 0 backdrop loads),
	// then reopen Now Playing and verify the new cover's backdrop loads and renders.
	w.app.Navigation.CloseNowPlaying()
	step(time.Second)
	loadsBefore := largeLoads.Load()
	w.playback.Next()
	step(500 * time.Millisecond)
	if largeLoads.Load() != loadsBefore {
		t.Fatalf("expected 0 backdrop loads while closed, got %d -> %d", loadsBefore, largeLoads.Load())
	}

	w.app.Navigation.OpenNowPlaying(navigation.Lyrics)
	w.until(func() bool { return largeLoads.Load() > loadsBefore && w.app.Tone.Backdrop().Peek() != nil })
	step(2 * time.Second)
	altSnap := snapshotAt(w.Image(), backdropSamples)
	if sameSnap(later, altSnap, 6) {
		t.Fatalf("expected new song's backdrop after reopening, stayed %v -> %v", later, altSnap)
	}
}

func TestNowPlayingDynamicBackdropCoversExtremeAspects(t *testing.T) {
	w, step, largeLoads := launchBackdrop(t)
	song := &model.Track{
		Source: "test", ID: "split", Title: "Song Split", Cover: "split",
		Duration: 3 * time.Minute, Album: model.AlbumRef{ID: "split"},
	}
	w.playback.PlayInOrder(playback.Songs{Tracks: []*model.Track{song}})
	w.app.Navigation.OpenNowPlaying(navigation.Lyrics)
	step(2 * time.Second)

	for _, sz := range [][2]float32{{2560, 720}, {500, 900}} {
		w.Resize(sz[0], sz[1])
		w.settings.Set(settings.DynamicBackdrop, false)
		step(2 * time.Second)
		corners := []ui.Point{
			{X: 2, Y: 2},
			{X: sz[0] - 3, Y: 2},
			{X: 2, Y: sz[1] - 3},
			{X: sz[0] - 3, Y: sz[1] - 3},
		}
		flatCorners := snapshotAt(w.Image(), corners)
		if hasVariation(flatCorners, 2) {
			t.Fatalf("at %vx%v expected flat baseline before enabling, got %v", sz[0], sz[1], flatCorners)
		}

		w.settings.Set(settings.DynamicBackdrop, true)
		w.until(func() bool { return largeLoads.Load() >= 1 && w.app.Tone.Backdrop().Peek() != nil })
		step(2 * time.Second)
		dynCorners := snapshotAt(w.Image(), corners)
		if !hasVariation(dynCorners, 4) {
			t.Fatalf("at %vx%v corners collapsed to flat color %v (flat baseline %v)", sz[0], sz[1], dynCorners, flatCorners)
		}
		for i, c := range dynCorners {
			if near(c, flatCorners[i], 2) {
				t.Fatalf("at %vx%v corner %v matched flat tone baseline %v (possible uncovered corner)", sz[0], sz[1], corners[i], c)
			}
		}
	}
}

func TestNowPlayingDynamicBackdropSkipsHiddenSongs(t *testing.T) {
	w, step, loads := launchBackdrop(t)
	w.settings.Set(settings.DynamicBackdrop, true)
	w.playback.PlayInOrder(playback.Songs{Tracks: []*model.Track{
		{Source: "test", ID: "1", Title: "First", Cover: "split", Duration: time.Minute},
		{Source: "test", ID: "2", Title: "Skipped", Cover: "unused", Duration: time.Minute},
		{Source: "test", ID: "3", Title: "Last", Cover: "alt", Duration: time.Minute},
	}})
	w.app.Navigation.OpenNowPlaying(navigation.Queue)
	w.until(func() bool { return w.app.Tone.Backdrop().Peek() != nil })
	step(2 * time.Second)
	first := w.app.Tone.Backdrop().Peek()
	w.SetWindowHidden(true)
	step(time.Second)
	w.playback.Next()
	step(time.Second)
	w.playback.Next()
	step(time.Second)
	if loads.Load() != 1 || w.FrameRequested() {
		t.Fatalf("hidden: loads=%d animation=%v requested=%v", loads.Load(), w.Animating(), w.FrameRequested())
	}
	if d, ok := w.NextTimer(); ok && d <= time.Second {
		t.Fatalf("hidden backdrop timer still due in %v", d)
	}
	w.SetWindowHidden(false)
	w.until(func() bool { b := w.app.Tone.Backdrop().Peek(); return b != nil && b != first })
	step(2 * time.Second)
	if loads.Load() != 2 || w.playback.Current().Peek().Cover != "alt" {
		t.Fatalf("expected one load for the last song, total=%d", loads.Load())
	}
	w.app.Navigation.CloseNowPlaying()
	step(time.Second)
	if d, ok := w.NextTimer(); ok && d <= time.Second {
		t.Fatalf("closed backdrop timer still due in %v", d)
	}
}

func TestNowPlayingDynamicBackdropControlContrast(t *testing.T) {
	for _, cover := range []string{"dark", "navy", "light"} {
		t.Run(cover, func(t *testing.T) {
			w, step, _ := launchBackdrop(t)
			song := &model.Track{Source: "test", ID: cover, Title: "contrast", Cover: cover, Duration: time.Minute}
			w.settings.Set(settings.DynamicBackdrop, true)
			w.playback.PlayInOrder(playback.Songs{Tracks: []*model.Track{song}})
			w.playback.Toggle()
			w.app.Navigation.OpenNowPlaying(navigation.Queue)
			w.until(func() bool { return w.app.Tone.Backdrop().Peek() != nil })
			step(2 * time.Second)
			img := w.Image()
			// At 1440×900, the unplayed track starts 32+72 points above the bottom.
			y := img.Bounds().Dy() - 104
			outside, edge, inside := img.RGBAAt(300, y-3), img.RGBAAt(300, y), img.RGBAAt(300, y+8)
			// The original 22% black fill over true black must remain black.
			if cover == "dark" {
				black := color.RGBA{A: 255}
				if outside != black || edge != black || inside != black {
					t.Fatalf("black lifted or outlined: %v %v %v", outside, edge, inside)
				}
				return
			}
			if cover == "navy" && (!near(outside, color.RGBA{12, 24, 54, 255}, 1) || !near(inside, color.RGBA{9, 19, 42, 255}, 2)) {
				t.Fatalf("expected original navy and 22%% black control fill: %v %v", outside, inside)
			}
			if near(inside, outside, 8) || !near(edge, inside, 3) || inside.G > 110 {
				t.Fatalf("expected a uniform, legible unplayed track: outside=%v edge=%v inside=%v", outside, edge, inside)
			}
		})
	}
}

func TestNowPlayingDynamicBackdropUpdatesOnVisibleTrackChange(t *testing.T) {
	w, step, loads := launchBackdrop(t)
	w.settings.Set(settings.DynamicBackdrop, true)
	w.playback.PlayInOrder(playback.Songs{Tracks: []*model.Track{
		{Source: "test", ID: "first", Title: "First", Cover: "split", Duration: time.Minute},
		{Source: "test", ID: "alt", Title: "Second", Cover: "alt", Duration: time.Minute},
	}})
	w.app.Navigation.OpenNowPlaying(navigation.Queue)
	w.until(func() bool { return w.app.Tone.Backdrop().Peek() != nil })
	step(2 * time.Second)
	first := w.app.Tone.Backdrop().Peek()
	a := snapshotAt(w.Image(), backdropSamples)
	w.playback.Next()
	w.until(func() bool { b := w.app.Tone.Backdrop().Peek(); return b != nil && b != first })
	step(2 * time.Second)
	b := snapshotAt(w.Image(), backdropSamples)
	if loads.Load() != 2 || sameSnap(a, b, 6) || w.Animating() || w.FrameRequested() {
		t.Fatalf("expected new still image on song change: %v -> %v, loads=%d", a, b, loads.Load())
	}
}

func TestNowPlayingDefaultsToCoverTone(t *testing.T) {
	w, step, loads := launchBackdrop(t)
	if w.settings.On(settings.DynamicBackdrop) {
		t.Fatal("blur enabled on a fresh install")
	}
	initial := w.app.Tone.Color().Peek()
	w.app.Tone.Follow("split")
	w.until(func() bool { return w.app.Tone.Color().Peek() != initial })
	w.app.Navigation.OpenNowPlaying(navigation.Lyrics)
	step(2 * time.Second)
	want := w.app.Tone.Color().Peek()
	for _, pixel := range snapshotAt(w.Image(), backdropSamples) {
		if !near(pixel, want, 2) {
			t.Fatalf("background %v, want cover tone %v", pixel, want)
		}
	}
	if loads.Load() != 0 || w.app.Tone.Backdrop().Peek() != nil {
		t.Fatalf("default requested %d blurred samples", loads.Load())
	}
}

func TestBackdropSwitchPersistsInBothDirections(t *testing.T) {
	w := open(t)
	w.click("设置")
	for _, want := range []bool{true, false} {
		w.click("模糊背景")
		if got := w.settings.On(settings.DynamicBackdrop); got != want {
			t.Fatalf("live blur=%v, want %v", got, want)
		}
		w.settings.Flush()
		if got := settings.New(w.prefs).On(settings.DynamicBackdrop); got != want {
			t.Fatalf("after restart: blur=%v, want %v", got, want)
		}
	}
}
