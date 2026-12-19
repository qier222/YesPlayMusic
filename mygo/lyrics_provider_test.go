package main

import (
	"reflect"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/lyrics"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	models "github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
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

func TestLyricDisplayKeepsSelectedProviderAndRawLyrics(t *testing.T) {
	for _, untimed := range []bool{false, true} {
		prefs := settings.New(platform.NewPrefsFile(t.TempDir()))
		defer prefs.Flush()
		prefs.SetLyricsProvider("external")
		live := settings.NewLive(prefs)
		want := models.Lyrics{Untimed: untimed, Lines: []models.LyricLine{
			{Start: time.Second, End: 2 * time.Second, Text: "原文", Translation: "translation",
				Words: []models.LyricWord{{Start: time.Second, Text: "原"}}},
			{Start: 2 * time.Second, Text: "sans traduction"},
		}}
		source := want
		source.Lines = append([]models.LyricLine(nil), want.Lines...)
		source.Lines[0].Words = append([]models.LyricWord(nil), want.Lines[0].Words...)
		requests := 0
		posted := make(chan func(), 1)
		load := withLyricsProvider(func(*models.Track) *models.Lyrics { return nil }, func(*models.Track) *models.Lyrics {
			if prefs.LyricsProvider() != "external" {
				return nil
			}
			requests++
			return &source
		})
		playerLyrics := lyrics.New(load, func(f func()) { posted <- f })
		playerLyrics.Show(&models.Track{ID: "song", Source: "online"})
		select {
		case apply := <-posted:
			apply()
		case <-time.After(5 * time.Second):
			t.Fatal("lyrics were not loaded")
		}
		for _, c := range []struct {
			mode              models.LyricDisplay
			text, translation string
		}{
			{models.LyricOriginal, "原文", ""},
			{models.LyricBoth, "原文", "translation"},
			{models.LyricTranslation, "translation", ""},
		} {
			live.SetLyricDisplay(c.mode)
			lines := playerLyrics.Lines().Get()
			if len(lines) != 2 {
				t.Fatalf("provider lines: %+v", lines)
			}
			first := lines[0].Display(live.LyricDisplay())
			second := lines[1].Display(live.LyricDisplay())
			if first.Text != c.text || first.Translation != c.translation || first.Untimed != untimed ||
				first.Start != time.Second || first.End != 2*time.Second || second.Text != "sans traduction" {
				t.Fatalf("mode %s: %+v, %+v", c.mode, first, second)
			}
		}
		if requests != 1 || !reflect.DeepEqual(playerLyrics.Words(), &want) {
			t.Fatalf("raw lyrics changed or were reloaded: %d requests, %+v", requests, playerLyrics.Words())
		}
	}
}
