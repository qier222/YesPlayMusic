package plugin

import (
	"encoding/json"
	"strings"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// LookupLyrics gives an explicitly selected provider descriptive metadata only.
// In particular never reuse trackJSON: local track IDs are absolute file paths.
func (s *Source) LookupLyrics(t *model.Track) (*model.Lyrics, error) {
	artists := []string{}
	for _, a := range t.Artists {
		if a.Name != "" {
			artists = append(artists, a.Name)
		}
	}
	value, err := s.call(OpLookupLyrics, obj{"title": t.Title, "artists": artists, "album": t.Album.Name, "duration": t.Duration.Milliseconds()})
	if err != nil {
		return nil, err
	}
	j, _ := value.(obj)
	return lookupResult(j), nil
}

func lookupResult(j obj) *model.Lyrics {
	// Bound both structured and raw forms before any format expansion.
	b, err := json.Marshal(j)
	if err != nil || len(b) > model.MaxLyricsBytes {
		return nil
	}
	if format := str(j["format"]); format != "" {
		return model.ParseProviderLyrics(format, str(j["text"]), str(j["translation"]))
	}
	if raw, ok := j["lines"].([]any); ok && len(raw) > 0 {
		if len(raw) > model.MaxLyricsLines {
			return nil
		}
		for _, v := range raw {
			line, ok := v.(obj)
			if !ok {
				return nil
			}
			if !providerTime(line) {
				return nil
			}
			if w := line["words"]; w != nil {
				list, ok := w.([]any)
				if !ok || len(list) > 1024 {
					return nil
				}
				for _, v := range list {
					w, ok := v.(obj)
					if !ok {
						return nil
					}
					if !providerTime(w) {
						return nil
					}
				}
			}
		}
		l := lyricsOf(j)
		for i, line := range l.Lines {
			if line.Start < 0 || i > 0 && line.Start < l.Lines[i-1].Start || line.End != 0 && line.End < line.Start {
				return nil
			}
		}
		for _, line := range l.Lines {
			if strings.TrimSpace(line.Text) != "" {
				return l
			}
		}
		return nil
	}
	return model.ParseProviderLyrics("lrc", str(j["lrc"]), str(j["translation"]))
}

// Integers in a finite, representable song interval before duration conversion.
func providerTime(j obj) bool {
	const maxMS = 7 * 24 * 3600 * 1000
	start, ok := j["start"].(float64)
	if !ok || !(start >= 0 && start <= maxMS) || start != float64(int64(start)) {
		return false
	}
	if j["end"] == nil {
		return true
	}
	end, ok := j["end"].(float64)
	return ok && end >= start && end <= maxMS && end == float64(int64(end))
}
