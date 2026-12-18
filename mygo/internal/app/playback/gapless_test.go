package playback

import (
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/player"
)

func (b *bench) advance() {
	b.Handle(player.Event{Kind: player.EventAdvanced, ID: b.engine.queued})
}

func TestNextSongIsQueuedNearTheEnd(t *testing.T) {
	b := playing(t, "abc", 0)
	b.at(29 * time.Second)
	b.want("a", true)
	b.at(31 * time.Second)
	b.at(32 * time.Second)
	b.want("a", true, "queue b")
	b.advance()
	b.want("b", true)
	if b.Position().Peek() != 0 {
		t.Errorf("starts at %v", b.Position().Peek())
	}
	b.at(time.Second) // of the new file
	if b.Position().Peek() != time.Second {
		t.Error("the position does not follow")
	}
	b.at(31 * time.Second)
	b.want("b", true, "queue c")
}

func TestQueuedSongStartsOver(t *testing.T) {
	b := playing(t, "ab", 1)
	b.at(40 * time.Second)
	b.want("b", true, "queue a")
	b.CycleRepeat()
	b.want("b", true, "unqueue") // one
	b.CycleRepeat()
	b.want("b", true) // off
	b.CycleRepeat()
	b.want("b", true, "queue a")
	b.advance()
	b.want("a", true)
}

func TestQueuedSongFollowsChanges(t *testing.T) {
	b := playing(t, "abc", 0)
	b.at(40 * time.Second)
	b.engine.calls = nil
	b.PlayNext(song("x"))
	b.want("a", true, "unqueue", "queue x")
	b.Enqueue(song("y"))
	b.want("a", true)
	b.Remove(b.entry("x"))
	b.want("a", true, "unqueue", "queue b")
	b.Move(b.entry("c"), b.entry("b"))
	b.want("a", true, "unqueue", "queue c")
	b.SetGainMode(model.GainOff)
	b.want("a", true, "gain no", "unqueue", "queue c")
	b.Seek(0)
	b.want("a", true, "seek 0s", "unqueue")
	b.at(40 * time.Second)
	b.want("a", true, "queue c")
	b.Toggle()
	b.want("a", false, "unqueue", "paused true")
	b.Toggle()
	b.want("a", true, "queue c", "paused false")
	b.SleepAfterSong()
	b.want("a", true, "unqueue")
}

// The engine may go on to a song just as it is taken back.
func TestQueuedSongTakenBackTooLate(t *testing.T) {
	b := playing(t, "abc", 0)
	b.at(40 * time.Second)
	b.Move(b.entry("c"), b.entry("b"))
	b.Handle(player.Event{Kind: player.EventAdvanced, ID: b.engine.queued - 1})
	b.want("c", true, "queue b", "unqueue", "queue c", "load c")
}

func TestQueuedSongIsForgottenByAnother(t *testing.T) {
	b := playing(t, "abc", 0)
	b.at(40 * time.Second)
	late := b.engine.queued
	b.PlayEntry(b.entry("c"))
	b.Handle(player.Event{Kind: player.EventAdvanced, ID: late})
	b.want("c", true, "queue b", "load c")
}

func TestQueuedSongCannotBePlayed(t *testing.T) {
	b := playing(t, "abc", 0)
	b.at(40 * time.Second)
	b.advance()
	b.breaks()
	b.want("c", true, "queue b", "load c")
}

func TestOnlySongIsNotQueued(t *testing.T) {
	b := playing(t, "a", 0)
	b.at(50 * time.Second)
	b.want("a", true)
	b.end()
	b.want("a", true, "load a")
}

// Taken back too late before a stop after the song, the queued song must not
// play on under a paused interface.
func TestQueuedSongTakenBackTooLateBeforeSleep(t *testing.T) {
	b := playing(t, "abc", 0)
	b.at(40 * time.Second)
	late := b.engine.queued
	b.SleepAfterSong()
	b.Handle(player.Event{Kind: player.EventAdvanced, ID: late})
	b.want("b", false, "queue b", "unqueue", "stop")
}

// The same for the last song, taken out of the queue too late.
func TestLastQueuedSongRemovedTooLate(t *testing.T) {
	b := playing(t, "ab", 0)
	b.CycleRepeat()
	b.CycleRepeat() // off
	b.engine.calls = nil
	b.at(40 * time.Second)
	late := b.engine.queued
	b.Remove(b.entry("b"))
	b.Handle(player.Event{Kind: player.EventAdvanced, ID: late})
	b.want("a", false, "queue b", "unqueue", "stop")
}

// A tag can be wrong about the length, as for a VBR MP3 without a header. The
// length that the engine reads takes its place.
func TestEngineDurationOverridesTheTag(t *testing.T) {
	b := playing(t, "abc", 0)
	b.Handle(player.Event{Kind: player.EventDuration, ID: b.file, Time: 3 * time.Minute})
	if d := b.Duration().Peek(); d != 3*time.Minute {
		t.Fatalf("duration is %v", d)
	}
	b.Seek(2 * time.Minute)
	b.at(140 * time.Second) // 40 s left: not yet
	b.want("a", true, "seek 2m0s")
	b.at(155 * time.Second)
	b.want("a", true, "queue b")
}
