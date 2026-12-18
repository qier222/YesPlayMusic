package lyrics

import (
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

func TestPlace(t *testing.T) {
	lines := visible(&model.Lyrics{Lines: []model.LyricLine{
		{Start: 2 * time.Second, Text: "Before"},
		{Start: 10 * time.Second},
		{Start: 12 * time.Second},
		{Start: 15 * time.Second, Text: "After"},
		{Start: 20 * time.Second},
	}})
	if len(lines) != 2 {
		t.Fatalf("%d lines, want those with words only", len(lines))
	}
	for _, c := range []struct {
		at           time.Duration
		last, active int
	}{
		{0, -1, -1}, {1999 * time.Millisecond, -1, -1}, {2 * time.Second, 0, 0},
		{9999 * time.Millisecond, 0, 0}, {10 * time.Second, 0, -1}, {13 * time.Second, 0, -1},
		{15 * time.Second, 1, 1}, {20 * time.Second, 1, -1}, {time.Hour, 1, -1},
	} {
		if p := At(lines, c.at); p.Last != c.last || p.Active() != c.active {
			t.Errorf("at %v: last %d, active %d, want %d, %d", c.at, p.Last, p.Active(), c.last, c.active)
		}
	}
	if p := At(nil, time.Second); p.Last != -1 || p.Active() != -1 {
		t.Errorf("without lyrics: %+v", p)
	}
	if p := At([]Line{{Text: "At once"}}, 0); p.Active() != 0 {
		t.Errorf("a line at 0 is not sung at the start: %+v", p)
	}
}

func TestShowDropsTheLyricsOfAnEarlierSong(t *testing.T) {
	posts := make(chan func())
	slow := make(chan struct{})
	l := New(func(song *model.Track) *model.Lyrics {
		if song.ID == "slow" {
			<-slow
		}
		return &model.Lyrics{Lines: []model.LyricLine{{Text: song.ID}}}
	}, func(fn func()) { posts <- fn })

	l.Show(&model.Track{ID: "slow"})
	l.Show(&model.Track{ID: "fast"})
	if !l.Loading().Peek() {
		t.Error("does not tell that it loads")
	}
	(<-posts)()
	close(slow)
	(<-posts)()
	if got := l.Lines().Peek(); len(got) != 1 || got[0].Text != "fast" || l.Loading().Peek() {
		t.Errorf("shows %v", got)
	}
	l.Show(nil)
	if got := l.Lines().Peek(); len(got) != 0 {
		t.Errorf("without a song shows %v", got)
	}
}

// A rescan can bring a new .lrc for the song that plays.
func TestReloadReadsTheSongAgain(t *testing.T) {
	text := "before"
	posts := make(chan func(), 2)
	l := New(func(*model.Track) *model.Lyrics { return &model.Lyrics{Lines: []model.LyricLine{{Text: text}}} }, func(fn func()) { posts <- fn })
	l.Show(&model.Track{ID: "a"})
	(<-posts)()
	text = "after"
	l.Reload()
	if got := l.Lines().Peek(); len(got) != 1 || got[0].Text != "before" {
		t.Errorf("shows %v while it reloads", got)
	}
	(<-posts)()
	if got := l.Lines().Peek(); len(got) != 1 || got[0].Text != "after" {
		t.Errorf("shows %v after the reload", got)
	}
}
