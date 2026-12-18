package playback

import (
	"slices"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
	"github.com/qier222/YesPlayMusic/mygo/internal/player"
)

// Another music source takes no song over: nothing plays or is queued, and
// the order from before a shuffle is gone. How songs play stays as it was.
func TestLeavingASourceClearsTheQueue(t *testing.T) {
	b := start(t)
	s := songs("abcdef")
	s.Origin = model.Origin{Kind: model.FromAlbum, Name: "Album"}
	b.Play(s, 1)
	b.ToggleShuffle()
	b.CycleRepeat()
	b.at(42 * time.Second)
	b.engine.calls = nil
	b.Leave()
	b.want("", false, "stop")
	if len(b.UpNext().Peek()) != 0 || b.Origin().Peek() != (model.Origin{}) || b.Position().Peek() != 0 || b.Duration().Peek() != 0 {
		t.Errorf("left %v of %+v at %v of %v", b.UpNext().Peek(), b.Origin().Peek(), b.Position().Peek(), b.Duration().Peek())
	}
	if !b.Shuffle().Peek() || b.Repeat().Peek() != RepeatOne {
		t.Errorf("shuffle %v, repeat %v", b.Shuffle().Peek(), b.Repeat().Peek())
	}
	b.Toggle() // a media key finds nothing to play
	b.Next()
	b.want("", false)
	b.Play(songs("xyz"), 0)
	b.ToggleShuffle()
	b.wantOrder("Xyz")
}

// The app may end the moment after, without a chance to save.
func TestAClearedQueueIsNotBackAfterACrash(t *testing.T) {
	file := platform.NewSessionFile(t.TempDir())
	open := func() *Playback {
		p := New(&recorder{}, Options{SaveSound: func(Sound) {}, Session: file, Post: func(func()) {}})
		t.Cleanup(p.Close)
		return p
	}
	p := open()
	p.Play(songs("abc"), 1)
	p.ToggleShuffle()
	p.saver.flush()
	if open().Current().Peek() == nil {
		t.Fatal("the queue was not saved")
	}
	p.Leave()
	if q := open(); q.Current().Peek() != nil || len(q.UpNext().Peek()) != 0 {
		t.Errorf("%v is back", q.Current().Peek())
	}
}

// The stream of a song still looked for as its source is left does not play.
func TestAStreamFoundAfterLeavingDoesNotPlay(t *testing.T) {
	o := startOnline(t)
	o.Play(onlineSongs("a", "b"), 0)
	o.Leave()
	o.engine.calls = nil
	close(o.src.gate)
	o.run()
	o.want("", false)
}

// The engine may go on to the song armed for no gap just as it is stopped.
func TestAnArmedSongDoesNotPlayAfterLeaving(t *testing.T) {
	b := playing(t, "abc", 0)
	b.at(45 * time.Second)
	if !slices.Contains(b.engine.calls, "queue b") {
		t.Fatalf("not armed: %q", b.engine.calls)
	}
	song := b.engine.loaded
	b.engine.calls = nil
	b.Leave()
	b.advance()
	b.Handle(player.Event{Kind: player.EventPosition, ID: song, Time: 50 * time.Second})
	b.Handle(player.Event{Kind: player.EventEnded, ID: song})
	b.want("", false, "stop")
	if b.Position().Peek() != 0 {
		t.Errorf("at %v", b.Position().Peek())
	}
}

func TestAStationLeftGetsNoMoreSongs(t *testing.T) {
	b, u := tuned(t, "a")
	b.Next() // waits for them
	b.Leave()
	u.answer("bc")
	b.want("", false, "load a", "stop")
}

// The sleep timer runs on, for what plays next.
func TestTheSleepTimerOutlastsTheSource(t *testing.T) {
	b := playing(t, "ab", 0)
	b.SleepAfter(time.Hour)
	at := b.Sleep().Peek()
	b.Leave()
	if b.Sleep().Peek() != at || at.At.IsZero() {
		t.Errorf("sleeps at %v, was %v", b.Sleep().Peek(), at)
	}
	b.SleepAfterSong()
	b.Leave()
	if !b.Sleep().Peek().AfterSong {
		t.Error("does not sleep after the song anymore")
	}
}

func TestStaying(t *testing.T) {
	b := start(t)
	stays := b.Staying()
	b.Play(songs("a"), 0)
	b.Clear() // by the user, who may have songs on their way
	if !stays() {
		t.Error("left by clearing the queue")
	}
	b.Leave()
	if stays() || !b.Staying()() {
		t.Error("leaving is not noticed, or for good")
	}
}
