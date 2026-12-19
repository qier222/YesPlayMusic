package playback

import (
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// Each transition ends exactly one play, including plays too short to scrobble.
func TestPlayEndedTransitions(t *testing.T) {
	for _, tc := range []struct {
		name string
		end  func(*bench)
	}{
		{"switch", func(b *bench) { b.Next() }},
		{"clear", func(b *bench) { b.Clear() }},
		{"end", func(b *bench) { b.end() }},
		{"gapless", func(b *bench) { b.advance() }},
		{"repeat", func(b *bench) { b.CycleRepeat(); b.end() }},
		{"failed", func(b *bench) { b.breaks() }},
		{"last-next", func(b *bench) {
			b.Remove(b.entry("b"))
			for b.Repeat().Peek() != RepeatOff {
				b.CycleRepeat()
			}
			b.Next()
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := playing(t, "ab", 0)
			first := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			b.listening.now = func() time.Time { return first }
			var n int
			b.Report(Reports{Ended: func(track *model.Track, started time.Time, heard time.Duration) {
				n++
				if track.ID != "a" || started != first || heard != 3*time.Second {
					t.Errorf("ended: %s, %v, %v", track.ID, started, heard)
				}
			}})
			b.at(0)
			b.at(time.Second)
			b.Seek(2 * time.Second) // A short, forward seek is not listening.
			b.at(2 * time.Second)
			b.at(3 * time.Second)
			b.Toggle()
			b.at(4 * time.Second) // position update arriving while paused
			b.Toggle()
			b.Seek(55 * time.Second) // also arm the next song
			b.at(55 * time.Second)
			b.at(56 * time.Second)
			if n != 0 {
				t.Fatal("pause or seek ended the play")
			}
			tc.end(b)
			if n != 1 {
				t.Fatalf("got %d endings, want 1", n)
			}
			b.Clear() // no second report, even when the next play never started
			if n != 1 {
				t.Errorf("got %d endings after clearing", n)
			}
		})
	}
}
