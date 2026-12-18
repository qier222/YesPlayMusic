package shell_test

import (
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/player"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

type fakeMedia struct {
	shown   []shell.MediaInfo
	cleared int
}

func (m *fakeMedia) Show(i shell.MediaInfo) { m.shown = append(m.shown, i) }
func (m *fakeMedia) Clear()                 { m.cleared++ }

func (m *fakeMedia) last() shell.MediaInfo { return m.shown[len(m.shown)-1] }

// The controls show the song as it starts, again as it pauses or jumps, and
// not as it only goes on.
func TestTheMediaControlsFollowWhatPlays(t *testing.T) {
	w := playing(t)
	if len(w.media.shown) == 0 {
		t.Fatal("nothing shown")
	}
	got := w.media.last()
	if got.Title != "Song 1" || !got.Playing || string(got.Art) == "" {
		t.Fatalf("shown %+v", got)
	}
	n := len(w.media.shown)
	w.playback.Handle(player.Event{Kind: player.EventPosition, ID: w.engine.load, Time: 500 * time.Millisecond})
	w.step(0)
	if len(w.media.shown) != n {
		t.Errorf("shown again as it went on: %+v", w.media.last())
	}
	w.playback.Handle(player.Event{Kind: player.EventPosition, ID: w.engine.load, Time: 40 * time.Second})
	w.step(0)
	if len(w.media.shown) != n+1 || w.media.last().Position != 40*time.Second {
		t.Errorf("a jump not shown: %d", len(w.media.shown)-n)
	}
	w.Click("暂停")
	w.step(0)
	if w.media.last().Playing {
		t.Error("shown playing after a pause")
	}
}

// The media keys and the controls play, pause, stop, skip and seek.
func TestTheMediaKeysDriveThePlayback(t *testing.T) {
	w := playing(t)
	app := w.app
	shell.RunMedia(app, shell.MediaPause, 0)
	if !w.engine.paused {
		t.Error("not paused")
	}
	shell.RunMedia(app, shell.MediaPause, 0)
	if !w.engine.paused {
		t.Error("a second pause played")
	}
	shell.RunMedia(app, shell.MediaPlay, 0)
	if w.engine.paused {
		t.Error("not playing")
	}
	shell.RunMedia(app, shell.MediaSeek, 30*time.Second)
	if s := w.engine.seeks; len(s) == 0 || s[len(s)-1] != 30*time.Second {
		t.Errorf("seeks %v", s)
	}
	shell.RunMedia(app, shell.MediaNext, 0)
	w.step(time.Second)
	if w.engine.loaded != "/music/002.m4a" {
		t.Errorf("next loaded %q", w.engine.loaded)
	}
	shell.RunMedia(app, shell.MediaStop, 0)
	if !w.engine.paused || w.playback.Position().Peek() != 0 {
		t.Error("not stopped")
	}
}
