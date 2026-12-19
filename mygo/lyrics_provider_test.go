package main

import (
	models "github.com/qier222/YesPlayMusic/mygo/internal/model"
	"testing"
)

func TestOriginalOrSelectedLyrics(t *testing.T) {
	for _, c := range []struct {
		source                   string
		hasOriginal, hasProvider bool
		want                     string
		calls                    string
	}{{"local", true, true, "original", "o"}, {"local", false, true, "provider", "op"}, {"online", true, true, "provider", "p"}, {"online", true, false, "original", "po"}, {"online", false, false, "", "po"}} {
		calls := ""
		read := func(name, letter string, available bool) func(*models.Track) *models.Lyrics {
			return func(*models.Track) *models.Lyrics {
				calls += letter
				if !available {
					return nil
				}
				return &models.Lyrics{Lines: []models.LyricLine{{Text: name}}}
			}
		}
		l := withLyricsProvider(read("original", "o", c.hasOriginal), read("provider", "p", c.hasProvider))(&models.Track{Source: c.source})
		got := ""
		if l != nil {
			got = l.Lines[0].Text
		}
		if got != c.want || calls != c.calls {
			t.Error(c, got, calls)
		}
	}
}
