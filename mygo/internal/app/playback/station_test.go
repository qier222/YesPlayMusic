package playback

import (
	"errors"
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// tuner answers a station's requests for songs when the test says.
type tuner struct {
	seeds []string
	done  func([]*model.Track, error)
}

func (u *tuner) more(st model.Origin, seed string, done func([]*model.Track, error)) {
	u.seeds, u.done = append(u.seeds, seed), done
}

func (u *tuner) answer(letters string) { u.done(songs(letters).Tracks, nil) }

func tuned(t *testing.T, letters string) (*bench, *tuner) {
	b, u := start(t), &tuner{}
	b.station.more = u.more
	b.PlayStation(model.Origin{ID: "fm", Name: "FM"}, songs(letters).Tracks)
	if b.repeat.Peek() != RepeatOff {
		b.CycleRepeat()
		b.CycleRepeat()
	}
	return b, u
}

func TestStationGoesOnForEver(t *testing.T) {
	b, u := tuned(t, "abcd")
	if len(u.seeds) != 0 {
		t.Fatalf("asked for more with three songs left: %q", u.seeds)
	}
	b.Next()
	b.Next()
	if len(u.seeds) != 1 || u.seeds[0] != "d" {
		t.Fatalf("asked after %q, not the last song", u.seeds)
	}
	b.Next() // asking already
	u.answer("dex")
	b.wantOrder("abcDex")
	if len(u.seeds) != 1 {
		t.Errorf("asked again with songs left: %q", u.seeds)
	}
}

func TestStationWaitsForItsNextSongs(t *testing.T) {
	b, u := tuned(t, "a")
	b.end()
	b.wantOrder("A")
	u.answer("b")
	b.wantOrder("aB")
	if !b.Playing().Peek() {
		t.Error("does not go on to the songs it waited for")
	}
}

func TestStationThatFindsNothingStops(t *testing.T) {
	b, u := tuned(t, "a")
	b.end()
	u.done(nil, errors.New("offline"))
	if b.Playing().Peek() || len(b.queue.entries) != 1 {
		t.Error("goes on with nothing to play")
	}
	b.Toggle()
	if len(u.seeds) < 2 {
		t.Error("does not ask again")
	}
}

func TestAnswerForAStationLeftIsDropped(t *testing.T) {
	b, u := tuned(t, "a")
	b.Play(songs("xyz"), 0)
	u.answer("bc")
	b.wantOrder("Xyz")
}

func TestSkipTakesASongOut(t *testing.T) {
	b, _ := tuned(t, "abcd")
	b.Skip(b.queue.entries[2].Track)
	b.wantOrder("Abd")
	b.Skip(b.Current().Peek())
	b.wantOrder("Bd")
	if !b.Playing().Peek() {
		t.Error("skipping stops the music")
	}
}

// What was skipped does not come back as shuffle is turned off.
func TestSkippedStaysAwayFromShuffle(t *testing.T) {
	b, _ := tuned(t, "abcd")
	b.ToggleShuffle()
	last := b.queue.entries[3].Track
	b.Skip(last)
	b.ToggleShuffle()
	for _, e := range b.queue.entries {
		if e.Track.ID == last.ID {
			t.Errorf("%s came back: %s", last.ID, b.order())
		}
	}
}
