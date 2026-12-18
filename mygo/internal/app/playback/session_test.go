package playback

import (
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
)

func TestSessionComesBack(t *testing.T) {
	b := start(t)
	s := songs("abcdef")
	s.Origin = model.Origin{Kind: model.FromAlbum, Name: "Album"}
	b.Play(s, 1)
	b.ToggleShuffle()
	b.CycleRepeat()
	b.at(42 * time.Second)
	order := b.order()
	b.Close()

	again := startWith(t, b.session)
	again.wantOrder(order)
	again.want("b", false) // nothing sounds
	if at := again.Position().Peek(); at != 42*time.Second {
		t.Errorf("at %v", at)
	}
	if again.Duration().Peek() != time.Minute || again.Repeat().Peek() != RepeatOne || !again.Shuffle().Peek() {
		t.Errorf("duration %v, repeat %v, shuffle %v",
			again.Duration().Peek(), again.Repeat().Peek(), again.Shuffle().Peek())
	}
	if again.Origin().Peek() != s.Origin {
		t.Errorf("from %+v", again.Origin().Peek())
	}
	again.Seek(50 * time.Second)
	again.Toggle()
	again.want("b", true, "load b", "from 50s, paused false")
	again.ToggleShuffle()
	again.wantOrder("aBcdef")
}

// The app may be opened and quit, or end, without playing anything.
func TestPlaceOutlastsARunWithoutPlaying(t *testing.T) {
	b := start(t)
	b.Play(songs("abc"), 1)
	b.at(42 * time.Second)
	b.Close()
	for range 2 {
		b = startWith(t, b.session)
		b.Close()
	}
	if at := startWith(t, b.session).Position().Peek(); at != 42*time.Second {
		t.Errorf("at %v", at)
	}
}

func TestClearedSessionStaysEmpty(t *testing.T) {
	b := playing(t, "abc", 1)
	b.Clear()
	b.Close()
	startWith(t, b.session).want("", false)
}

func TestDamagedSession(t *testing.T) {
	tracks := songs("abc").Tracks
	for name, m := range map[string]*memory{
		"places": {
			queue: platform.Queue{Tracks: tracks, Unshuffled: []int{0, 0, 7}},
			place: platform.Place{Index: 1, Shuffle: true},
		},
		"index and position": {
			queue: platform.Queue{Tracks: tracks[:2]},
			place: platform.Place{Index: 9, Position: time.Hour, Repeat: "never"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			b := startWith(t, m)
			b.want("b", false)
			if b.Position().Peek() > time.Minute || b.Repeat().Peek() != RepeatAll {
				t.Errorf("at %v, repeats %v", b.Position().Peek(), b.Repeat().Peek())
			}
			if b.Shuffle().Peek() {
				b.ToggleShuffle()
				b.wantOrder("aBc")
			}
		})
	}
}
