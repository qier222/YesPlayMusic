package shell_test

import (
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

type noticeFunc func(shell.TrackNotice)

func (f noticeFunc) Notify(n shell.TrackNotice) { f(n) }

// A song started tells its title, artist and cover, under the one ID.
func TestASongStartedIsTold(t *testing.T) {
	w := playing(t)
	if len(w.notices) != 1 {
		t.Fatalf("%d notices", len(w.notices))
	}
	n := w.notices[0]
	if n.ID != shell.TrackNoticeID || n.Title != "Song 1" || n.Body != "Artist" || string(n.Art) != "art of 0" {
		t.Errorf("notice %+v", n)
	}
}

// Pausing and playing again tells nothing; the next song does.
func TestOnlyANewSongIsTold(t *testing.T) {
	w := playing(t)
	w.Click("暂停")
	w.step(time.Second)
	w.Click("播放")
	w.step(time.Second)
	if len(w.notices) != 1 {
		t.Fatalf("a pause and play told %d", len(w.notices)-1)
	}
	w.playback.Next()
	w.step(time.Second)
	if len(w.notices) != 2 || w.notices[1].Title != "Song 2" || w.notices[1].Body != "Guest 00" {
		t.Fatalf("next told %+v", w.notices)
	}
}

// Turned off, nothing is told; turned on again, the song skipped meanwhile
// is not told late.
func TestTurnedOffNothingIsTold(t *testing.T) {
	w := open(t)
	w.settings.Set(settings.TrackChangeNotification, false)
	w.ClickCount(w.middle("Song 1"), 2)
	w.step(time.Second)
	w.playback.Next()
	w.step(time.Second)
	if len(w.notices) != 0 {
		t.Fatalf("told %+v while off", w.notices)
	}
	w.settings.Set(settings.TrackChangeNotification, true)
	w.step(time.Second)
	if len(w.notices) != 0 {
		t.Fatalf("told late %+v", w.notices)
	}
	w.playback.Next()
	w.step(time.Second)
	if len(w.notices) != 1 || w.notices[0].Title != "Song 3" {
		t.Fatalf("told %+v after turning it on", w.notices)
	}
}

// The song a run left is not told as it is resumed; the next one is.
func TestTheSongRestoredIsNotTold(t *testing.T) {
	restored = []*model.Track{
		{Source: model.SourceLocal, ID: "/music/r1.m4a", Title: "Restored Song", Duration: 180 * time.Second},
		{Source: model.SourceLocal, ID: "/music/r2.m4a", Title: "Next Song", Duration: 180 * time.Second},
	}
	t.Cleanup(func() { restored = nil })
	w := open(t)
	if c := w.playback.Current().Peek(); c == nil || c.Title != "Restored Song" || w.playback.Playing().Peek() {
		t.Fatalf("restored %+v", c)
	}
	w.playback.Toggle()
	w.step(time.Second)
	if len(w.notices) != 0 {
		t.Fatalf("resuming told %+v", w.notices)
	}
	w.playback.Next()
	w.step(time.Second)
	if len(w.notices) != 1 || w.notices[0].Title != "Next Song" || w.notices[0].Body != "" {
		t.Fatalf("next told %+v", w.notices)
	}
}

// Quick skips tell only of the song they end on.
func TestQuickSkipsTellTheLastSong(t *testing.T) {
	w := playing(t)
	w.playback.Next()
	w.step(100 * time.Millisecond)
	w.playback.Next()
	w.step(100 * time.Millisecond)
	w.playback.Next()
	w.step(time.Second)
	if len(w.notices) != 2 || w.notices[1].Title != "Song 4" {
		t.Fatalf("told %+v", w.notices)
	}
}

// A cover that can't be read still lets the song be told.
func TestASongWithoutItsCoverIsTold(t *testing.T) {
	w := open(t)
	w.noArt = true
	w.ClickCount(w.middle("Song 1"), 2)
	w.step(time.Second)
	if len(w.notices) != 1 || w.notices[0].Art != nil {
		t.Fatalf("told %+v", w.notices)
	}
}
