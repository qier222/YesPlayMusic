package library

import (
	"strconv"
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

func TestSearchFindsSongsAlbumsAndArtists(t *testing.T) {
	l := New(nil, func(fn func()) { fn() })
	defer l.Close()
	tracks := []*model.Track{
		{ID: "a", Title: "Night  Drive", Artists: []model.ArtistRef{{ID: "x", Name: "The Band"}}, Album: model.AlbumRef{ID: "r", Name: "Roads"}},
		{ID: "b", Title: "晴天的歌", Artists: []model.ArtistRef{{ID: "y", Name: "歌手"}}, Album: model.AlbumRef{ID: "c", Name: "测试专辑"}},
	}
	for i := range 60 {
		tracks = append(tracks, &model.Track{ID: strconv.Itoa(i), Title: "song " + strconv.Itoa(i), Album: model.AlbumRef{ID: "many", Name: "Many"}})
	}
	l.set(tracks, groupsOf(tracks))

	if r := l.Search("  night drive ", model.SearchTracks, 0); len(r.Tracks) != 1 || r.Tracks[0].ID != "a" {
		t.Errorf("night drive found %d songs", len(r.Tracks))
	}
	if r := l.Search("band", model.SearchTracks, 0); len(r.Tracks) != 1 {
		t.Errorf("the artist found %d songs", len(r.Tracks))
	}
	if r := l.Search("测试", model.SearchAlbums, 0); len(r.Albums) != 1 || r.Albums[0].Name != "测试专辑" {
		t.Errorf("测试 found %d albums", len(r.Albums))
	}
	if r := l.Search("THE", model.SearchArtists, 0); len(r.Artists) != 1 || r.Artists[0].Name != "The Band" {
		t.Errorf("THE found %d artists", len(r.Artists))
	}
	first := l.Search("song", model.SearchTracks, 0)
	if len(first.Tracks) != 50 || !first.More || first.Total != 60 {
		t.Errorf("first page: %d songs, more %v, total %d", len(first.Tracks), first.More, first.Total)
	}
	if next := l.Search("song", model.SearchTracks, 50); len(next.Tracks) != 10 || next.More {
		t.Errorf("second page: %d songs, more %v", len(next.Tracks), next.More)
	}
	if r := l.Search(" ", model.SearchTracks, 0); len(r.Tracks) != 0 {
		t.Error("a blank search found songs")
	}
}
