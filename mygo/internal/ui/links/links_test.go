package links

import (
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

func TestNamesOpenTheirPages(t *testing.T) {
	nav := navigation.New()
	l := Links{Navigation: nav}
	song := &model.Track{Source: model.SourceLocal, Title: "Song", Album: model.AlbumRef{ID: "al", Name: "Album"},
		Artists: []model.ArtistRef{{ID: "a1", Name: "One"}, {Name: "Two"}}}
	artists := l.Artists(song)
	if len(artists) != 3 || artists[1].Text != ", " || artists[1].Open != nil || artists[2].Open != nil {
		t.Fatalf("artists %+v", artists)
	}
	nav.OpenNowPlaying(navigation.Lyrics)
	artists[0].Open()
	if r := nav.Route().Peek(); r.Page != navigation.Artist || r.ID != "a1" || nav.NowPlaying().Peek() {
		t.Errorf("at %+v", r)
	}
	l.Title(song)[0].Open()
	if r := nav.Route().Peek(); r.Page != navigation.Album || r.ID != "al" {
		t.Errorf("at %+v", r)
	}
	// No plugin is there to show its pages.
	song.Source = "gone"
	if l.Album(song)[0].Open != nil {
		t.Error("links to a source that is gone")
	}
}

func TestFrom(t *testing.T) {
	l := Links{Navigation: navigation.New()}
	for _, x := range []struct {
		o     model.Origin
		parts int
		opens bool
	}{
		{model.Origin{Kind: model.FromAlbum, ID: "al", Name: "Album"}, 2, true},
		{model.Origin{Kind: model.FromPlaylist, Name: "Songs like these"}, 2, false},
		{model.Origin{Kind: model.FromStation, ID: "fm", Name: "FM"}, 2, false},
		{model.Origin{Kind: model.FromLibrary}, 2, false},
		{model.Origin{}, 0, false},
	} {
		got := l.From(x.o)
		if len(got) != x.parts || x.parts > 0 && (got[1].Open != nil) != x.opens {
			t.Errorf("%+v gives %+v", x.o, got)
		}
	}
}
