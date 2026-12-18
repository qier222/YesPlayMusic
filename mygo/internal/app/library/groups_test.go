package library

import (
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

func track(id, album, albumArtist string, disc, number, year int, cover string, artists ...string) *model.Track {
	t := &model.Track{ID: id, Title: id, Disc: disc, Number: number, Year: year, Cover: cover, AlbumArtist: albumArtist,
		Added: time.Date(2020, 1, number, 0, 0, 0, 0, time.UTC)}
	if album != "" {
		t.Album = model.AlbumRef{ID: "al:" + album, Name: album}
	}
	for _, a := range artists {
		t.Artists = append(t.Artists, model.ArtistRef{ID: artistID(a), Name: a})
	}
	return t
}

func TestGroups(t *testing.T) {
	tracks := []*model.Track{
		track("b2", "Blue", "Zed", 1, 2, 2001, "", "Zed"),
		track("a1", "Apple", "Amy", 1, 1, 2010, "", "Amy", "Zed"),
		track("b1", "Blue", "Zed", 1, 1, 2001, "", "Zed"),
		track("b0", "Blue", "Zed", 2, 1, 2001, "blue.jpg", "Zed"),
		track("x", "", "", 0, 0, 0, "x.jpg", "Amy"),
		track("o", "Old", "Zed", 1, 1, 1990, "", "Guest"),
	}
	g := groupsOf(tracks)
	var names []string
	for _, a := range g.albums {
		names = append(names, a.Name)
	}
	if want := "[Apple Old Blue]"; fmt(names) != want {
		t.Errorf("albums %v, want %s (by artist, then year)", names, want)
	}
	blue := g.album["al:Blue"]
	if fmt(ids(blue.Tracks)) != "[b1 b2 b0]" || blue.Cover != "blue.jpg" || blue.Year != 2001 || blue.ArtistID != "ar:zed" {
		t.Errorf("blue is %+v", blue)
	}
	if a := g.artists; len(a) != 3 || a[0].Name != "Zed" || a[0].Songs != 4 || a[1].Name != "Amy" || a[1].Cover != "x.jpg" {
		t.Errorf("artists %+v %+v", a[0], a[1])
	}
	w, ok := g.workOf("ar:zed", tracks)
	if !ok || len(w.Songs) != 4 || len(w.Albums) != 3 || w.Albums[0].Name != "Apple" || w.Albums[2].Name != "Old" {
		t.Errorf("work of Zed: %+v", w)
	}
	// The newest song comes first in the library; the artist's are in file order.
	if got := fmt(ids(w.Songs)); got != "[a1 b0 b1 b2]" {
		t.Errorf("songs of Zed %s, want them by file", got)
	}
	if _, ok := g.workOf("ar:nobody", tracks); ok {
		t.Error("found work of nobody")
	}
}

func ids(tracks []*model.Track) []string {
	var out []string
	for _, t := range tracks {
		out = append(out, t.ID)
	}
	return out
}

func fmt(s []string) string {
	out := "["
	for i, v := range s {
		if i > 0 {
			out += " "
		}
		out += v
	}
	return out + "]"
}
