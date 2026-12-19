package plugin

import (
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// PlayerState is what host.player.current() answers: the song playing, nil
// for none, and where it is.
func PlayerState(t *model.Track, playing bool, position, duration time.Duration, now time.Time) map[string]any {
	j := map[string]any{"track": nil, "playing": false, "position": int64(0), "updatedAt": now.UnixMilli()}
	if t == nil {
		return j
	}
	j["track"] = trackJSON(t)
	j["playing"] = playing
	if position > 0 {
		j["position"] = position.Milliseconds()
	}
	if t.Duration > 0 {
		duration = t.Duration
	}
	if duration > 0 {
		j["duration"] = duration.Milliseconds()
	}
	return j
}

// PlayerLyrics is what host.player.lyrics() answers: the lyrics of the song
// playing, nil while they load or when it has none.
func PlayerLyrics(t *model.Track, loading bool, words *model.Lyrics) map[string]any {
	j := map[string]any{"track": nil, "loading": false, "lyrics": nil}
	if t == nil {
		return j
	}
	j["track"] = trackJSON(t)
	j["loading"] = loading
	if loading || words == nil {
		return j
	}
	out := map[string]any{}
	if words.Untimed {
		out["untimed"] = true
	}
	if words.LRC != "" {
		out["lrc"] = words.LRC
	}
	if words.Translation != "" {
		out["translation"] = words.Translation
	}
	timed := func(start, end time.Duration, text string) map[string]any {
		at := map[string]any{"start": start.Milliseconds()}
		if end > 0 {
			at["end"] = end.Milliseconds()
		}
		if text != "" {
			at["text"] = text
		}
		return at
	}
	var lines []any
	for _, l := range words.Lines {
		line := timed(l.Start, l.End, l.Text)
		if l.Translation != "" {
			line["translation"] = l.Translation
		}
		var list []any
		for _, w := range l.Words {
			word := timed(w.Start, w.End, w.Text)
			word["text"] = w.Text
			list = append(list, word)
		}
		if len(list) > 0 {
			line["words"] = list
		}
		lines = append(lines, line)
	}
	if len(lines) > 0 {
		out["lines"] = lines
	}
	if len(out) > 0 {
		j["lyrics"] = out
	}
	return j
}
