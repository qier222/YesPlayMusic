package plugin

import (
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

func TestPlayerStateMatchesFlutter(t *testing.T) {
	now := time.UnixMilli(1700000000000)
	if j := PlayerState(nil, true, time.Second, time.Minute, now); j["track"] != nil || j["playing"] != false || j["position"] != int64(0) || j["updatedAt"] != now.UnixMilli() {
		t.Errorf("nothing playing: %v", j)
	}
	tr := &model.Track{ID: "1", Source: "s", Title: "Song"}
	j := PlayerState(tr, true, 1500*time.Millisecond, 3*time.Minute, now)
	if j["playing"] != true || j["position"] != int64(1500) || j["duration"] != int64(180000) {
		t.Errorf("%v", j)
	}
	if tj, _ := j["track"].(map[string]any); tj["id"] != "1" || tj["name"] != "Song" {
		t.Errorf("track %v", j["track"])
	}
	tr.Duration = 2 * time.Minute
	if j := PlayerState(tr, false, 0, 3*time.Minute, now); j["duration"] != int64(120000) {
		t.Errorf("the song's own duration comes first: %v", j)
	}
}

func TestPlayerLyrics(t *testing.T) {
	tr := &model.Track{ID: "1", Source: "s", Title: "Song"}
	if j := PlayerLyrics(tr, true, nil); j["loading"] != true || j["lyrics"] != nil {
		t.Errorf("loading: %v", j)
	}
	j := PlayerLyrics(tr, false, &model.Lyrics{Lines: []model.LyricLine{{Start: time.Second, End: 2 * time.Second, Text: "a", Translation: "b"}, {Start: 3 * time.Second, Text: "c"}}})
	lines := j["lyrics"].(map[string]any)["lines"].([]any)
	first, second := lines[0].(map[string]any), lines[1].(map[string]any)
	if first["start"] != int64(1000) || first["end"] != int64(2000) || first["text"] != "a" || first["translation"] != "b" {
		t.Errorf("%v", first)
	}
	if _, ok := second["end"]; ok || second["text"] != "c" {
		t.Errorf("%v", second)
	}
}
