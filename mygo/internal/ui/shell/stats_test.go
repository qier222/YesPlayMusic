package shell_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// statsFunc keeps what the stats were told; Song 2 counts as
// cached.
type statsFunc struct{ w *window }

func (s statsFunc) Event(name string, p map[string]any) {
	s.w.stats = append(s.w.stats, fmt.Sprintf("%s %v", name, p))
}
func (s statsFunc) Cached(t *model.Track) bool { return t.ID == "/music/002.m4a" }

// The stats hear each page by its kind, Now Playing's tabs too, and each song
// as it starts, not as it pauses and goes on.
func TestTheStatsCountPagesAndPlays(t *testing.T) {
	w := playing(t)
	w.Click("暂停")
	w.step(time.Second)
	w.Click("播放")
	w.step(time.Second)
	w.playback.Next()
	w.step(time.Second)
	w.click("设置")
	w.step(time.Second)
	got := slices.DeleteFunc(slices.Clone(w.stats), func(s string) bool { return s == "page_open map[app_page:/library/songs]" })
	want := []string{
		"play map[from_cache:false music_source:local]",
		"play map[from_cache:true music_source:local]",
		"page_open map[app_page:/settings]",
	}
	if !slices.Equal(got, want) {
		t.Errorf("told %q, want %q", w.stats, want)
	}
	if w.stats[0] != "page_open map[app_page:/library/songs]" {
		t.Errorf("the first page %q", w.stats[0])
	}
	w.app.Navigation.OpenNowPlaying(0)
	w.step(time.Second)
	if last := w.stats[len(w.stats)-1]; last != "page_open map[app_page:/now-playing/lyrics]" {
		t.Errorf("now playing told %q", last)
	}
}
