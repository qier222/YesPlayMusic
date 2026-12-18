package library

import (
	"strings"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// searchPage is how many results a search gives at a time, as the Flutter
// version's local source.
const searchPage = 50

// SearchKinds are what Search finds.
var SearchKinds = []model.SearchKind{model.SearchTracks, model.SearchAlbums, model.SearchArtists}

// Search finds the songs, albums or artists whose names have q, from offset.
func (l *Library) Search(q string, kind model.SearchKind, offset int) *model.SearchResult {
	q = foldQuery(q)
	r := &model.SearchResult{}
	if q == "" {
		return r
	}
	has := func(s string) bool { return strings.Contains(foldQuery(s), q) }
	switch kind {
	case model.SearchTracks:
		var all []*model.Track
		for _, t := range l.tracks.Peek() {
			if has(t.Title) || has(t.Album.Name) || hasArtist(t.Artists, has) {
				all = append(all, t)
			}
		}
		r.Tracks, r.More, r.Total = page(all, offset)
	case model.SearchAlbums:
		var all []*model.Album
		for _, a := range l.groups.Peek().albums {
			if has(a.Name) || has(a.Artist) {
				all = append(all, a)
			}
		}
		r.Albums, r.More, r.Total = page(all, offset)
	case model.SearchArtists:
		var all []*model.Artist
		for _, a := range l.groups.Peek().artists {
			if has(a.Name) {
				all = append(all, a)
			}
		}
		r.Artists, r.More, r.Total = page(all, offset)
	}
	return r
}

func hasArtist(artists []model.ArtistRef, has func(string) bool) bool {
	for _, a := range artists {
		if has(a.Name) {
			return true
		}
	}
	return false
}

func page[T any](all []T, offset int) ([]T, bool, int) {
	if offset >= len(all) {
		return nil, false, len(all)
	}
	end := min(offset+searchPage, len(all))
	return all[offset:end], end < len(all), len(all)
}

func foldQuery(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), " ")
}
