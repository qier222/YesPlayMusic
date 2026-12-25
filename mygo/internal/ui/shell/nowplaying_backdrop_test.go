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
// visible color variation and rotating the backdrop shifts sampled pixels.
func splitCover(path string, side int) (image.Image, error) {
	if path == "fail" {
		return nil, errors.New("corrupt cover")
	}
	if side <= 0 {
		side = 64
	}
	left, right := color.RGBA{240, 40, 70, 255}, color.RGBA{20, 170, 240, 255}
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

func TestNowPlayingDynamicBackdropRotatesAndStopsWhenPaused(t *testing.T) {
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

	// While playing, advancing time rotates the backdrop and shifts pixels.
	step(15 * time.Second)
	t1 := snapshotAt(w.Image(), backdropSamples)
	if sameSnap(t0, t1, 4) {
		t.Fatalf("expected backdrop pixels to rotate during playback, stayed %v -> %v", t0, t1)
	}

	// Pausing coasts to a halt; once settled, pixels and animation stay idle.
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
	if !sameSnap(p0, p1, 0) {
		t.Fatalf("expected backdrop pixels to stop changing while paused, got %v -> %v", p0, p1)
	}

	// Resuming playback restarts smooth rotation.
	w.playback.Toggle()
	if !w.playback.Playing().Peek() {
		t.Fatal("expected playback to resume")
	}
	step(15 * time.Second)
	p2 := snapshotAt(w.Image(), backdropSamples)
	if sameSnap(p1, p2, 4) {
		t.Fatalf("expected backdrop to resume rotating after unpausing, stayed %v -> %v", p1, p2)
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

	// Toggling the backdrop on while paused must not trigger a spin animation.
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
	if w.Animating() || w.FrameRequested() {
		t.Fatalf("expected zero animation for failed cover playing track (animating=%v frameRequested=%v)", w.Animating(), w.FrameRequested())
	}

	// Transitioning from an actively spinning valid cover back to a coverless track
	// must stop spinning and settle cleanly.
	w.playback.Next()
	w.until(func() bool { return largeLoads.Load() >= 1 && w.app.Tone.Backdrop().Peek() != nil })
	step(2 * time.Second)
	if !w.Animating() {
		t.Fatal("expected valid cover to be spinning")
	}
	w.playback.Next()
	step(2 * time.Second)
	if w.Animating() || w.FrameRequested() {
		t.Fatalf("expected spinning to stop after switching to coverless track (animating=%v frameRequested=%v)", w.Animating(), w.FrameRequested())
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

	// ReduceMotion keeps the blurred backdrop visible but stops all rotation
	// without looping on Settled.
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

	// Disabling ReduceMotion resumes rotation.
	w.SetReduceMotion(false)
	step(15 * time.Second)
	r2 := snapshotAt(w.Image(), backdropSamples)
	if sameSnap(r1, r2, 4) {
		t.Fatalf("expected backdrop to resume rotating after ReduceMotion off, stayed %v -> %v", r1, r2)
	}

	// Hiding the window (minimized / tray) stops background rotation.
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

	// Restoring the window resumes rotation seamlessly.
	w.SetWindowHidden(false)
	step(15 * time.Second)
	h2 := snapshotAt(w.Image(), backdropSamples)
	if sameSnap(h1, h2, 4) {
		t.Fatalf("expected backdrop to resume rotating when window returns, stayed %v -> %v", h1, h2)
	}
}

func TestNowPlayingDynamicBackdropWrapsAndSwitchesAcrossClose(t *testing.T) {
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

	// Advance past a full 120s revolution and verify rotation continues seamlessly.
	step(125 * time.Second)
	afterWrap := snapshotAt(w.Image(), backdropSamples)
	step(15 * time.Second)
	later := snapshotAt(w.Image(), backdropSamples)
	if sameSnap(afterWrap, later, 4) {
		t.Fatalf("expected backdrop to keep rotating past 120s wrap, stayed %v -> %v", afterWrap, later)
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
		step(15 * time.Second) // oblique rotation (~45°)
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
