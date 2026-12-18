package playback

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func sorted(s string) string {
	letters := strings.Split(strings.ToLower(s), "")
	slices.Sort(letters)
	return strings.Join(letters, "")
}

func TestShuffleKeepsWhatPlayed(t *testing.T) {
	const all = "abcdefghijklmnopqrst"
	b := playing(t, all, 3)
	b.ToggleShuffle()
	got := b.order()
	if !strings.HasPrefix(got, "abcD") || strings.EqualFold(got, all) || sorted(got) != all {
		t.Errorf("shuffled to %q", got)
	}
	b.Next()
	now := b.Current().Peek().ID
	b.ToggleShuffle()
	b.wantOrder(strings.Replace(all, now, strings.ToUpper(now), 1))
	if b.Current().Peek().ID != now {
		t.Error("the song changed")
	}
}

func TestUnshuffleAfterEdits(t *testing.T) {
	b := playing(t, "abcdef", 0)
	b.ToggleShuffle()
	b.Enqueue(song("x"), song("a")) // the same song again is another entry
	b.PlayNext(song("y"))
	b.Remove(b.entry("c"))
	b.ToggleShuffle()
	b.wantOrder("Abdefyxa")
}

func TestPlayFollowsShuffle(t *testing.T) {
	const all = "abcdefghijklmnopqrst"
	b := playing(t, "a", 0)
	b.ToggleShuffle()
	b.Play(songs(all), 2)
	if got := b.order(); !strings.HasPrefix(got, "abC") || strings.EqualFold(got, all) {
		t.Errorf("plays %q", got)
	}
	b.PlayInOrder(songs(all))
	b.wantOrder("A" + all[1:])
	if b.Shuffle().Peek() {
		t.Error("still shuffles")
	}
	first := map[string]bool{}
	for range 20 {
		b.PlayShuffled(songs(all))
		first[b.Current().Peek().ID] = true
	}
	if !b.Shuffle().Peek() || len(first) < 2 || b.queue.index != 0 {
		t.Errorf("shuffled play starts with %v, at %d", first, b.queue.index)
	}
	b.ToggleShuffle()
	if sorted(b.order()) != all || strings.ToLower(b.order()) != all {
		t.Errorf("unshuffled to %q", b.order())
	}
}

func TestAddToTheQueue(t *testing.T) {
	b := playing(t, "abc", 1)
	b.PlayNext(song("x"))
	b.PlayNext(song("y"))
	b.Enqueue(song("z"))
	b.wantOrder("aByxcz")
	b.want("b", true)
	b.PlayTrack(song("x")) // is there
	b.want("x", true, "load x")
	b.wantOrder("abyXcz")
	b.PlayTrack(song("w"))
	b.wantOrder("abyxWcz")
}

func TestAddToAnEmptyQueue(t *testing.T) {
	b := start(t)
	b.PlayNext(song("a"))
	b.want("a", false)
	b.Enqueue(song("b"))
	b.wantOrder("Ab")
	b.Toggle()
	b.want("a", true, "load a")
}

func TestRemove(t *testing.T) {
	b := playing(t, "abcde", 2)
	b.Remove(b.entry("a"))
	b.wantOrder("bCde")
	b.Remove(b.entry("e"))
	b.Remove(12345) // is gone already
	b.wantOrder("bCd")
	b.want("c", true)
	b.Remove(b.entry("c"))
	b.want("d", true, "load d")
	b.Toggle()
	b.engine.calls = nil
	b.Remove(b.entry("d")) // was the last
	b.want("b", false, "stop")
	b.Toggle()
	b.want("b", true, "load b")
	b.Remove(b.entry("b"))
	b.want("", false, "stop")
	b.Toggle()
	b.Next()
	b.Previous()
	b.want("", false)
}

func TestMove(t *testing.T) {
	b := playing(t, "abcdef", 1)
	move := func(id, before, want string) {
		t.Helper()
		to := uint64(0)
		if before != "" {
			to = b.entry(before)
		}
		b.Move(b.entry(id), to)
		b.wantOrder(want)
	}
	move("f", "c", "aBfcde")
	move("f", "e", "aBcdfe")
	move("c", "", "aBdfec")
	move("d", "d", "aBdfec")
	move("d", "b", "aBdfec") // what played stays where it is
	move("a", "e", "aBdfec")
	b.want("b", true)
	if up := b.UpNext().Peek(); len(up) != 4 || up[0].Track.ID != "d" {
		t.Errorf("up next: %v", up)
	}
}

func TestClear(t *testing.T) {
	b := playing(t, "abc", 1)
	b.at(10 * time.Second)
	b.Clear()
	b.want("", false, "stop")
	if b.Position().Peek() != 0 || len(b.UpNext().Peek()) != 0 {
		t.Error("something is left")
	}
}

// A song that cannot be played is passed over, but never all of them again
// and again.
func TestFailuresSkip(t *testing.T) {
	b := playing(t, "abc", 0)
	b.breaks()
	b.want("b", true, "load b")
	b.breaks()
	b.want("c", true, "load c")
	b.breaks()
	b.want("c", false, "stop")
	if f := b.Failed().Peek(); f.Count != 3 || f.Track.ID != "c" {
		t.Errorf("failure %+v", f)
	}
	b.Next() // the user tries again
	b.want("a", true, "load a")
	b.at(time.Second) // and one plays
	b.end()
	b.breaks()
	b.want("c", true, "load b", "load c")
}

func TestFailureAtTheEndStops(t *testing.T) {
	b := playing(t, "ab", 1)
	b.CycleRepeat()
	b.CycleRepeat()
	b.breaks()
	b.want("b", false, "stop")
}

func TestFailureOfTheOnlySongStops(t *testing.T) {
	b := playing(t, "a", 0)
	b.CycleRepeat()
	b.breaks()
	b.want("a", false, "stop")
}

func TestFailureWhileRepeatingOneGoesOn(t *testing.T) {
	b := playing(t, "ab", 0)
	b.CycleRepeat()
	b.breaks()
	b.want("b", true, "load b")
}

func TestFailureOfTheChosenSongStops(t *testing.T) {
	b := playing(t, "abc", 0)
	b.PlayEntry(b.entry("b"))
	b.breaks()
	b.want("b", false, "load b", "stop")
	b.PlayTrack(song("c"))
	b.at(time.Second)
	b.end()
	b.want("a", true, "load c", "load a")
	b.breaks() // came by itself
	b.want("b", true, "load b")
}

func TestFailureWhilePausedWaits(t *testing.T) {
	b := playing(t, "ab", 0)
	b.Toggle()
	b.breaks()
	b.want("a", false, "paused true", "stop")
}
