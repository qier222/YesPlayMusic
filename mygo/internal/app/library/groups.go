package library

import (
	"cmp"
	"slices"
	"strings"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// groups are the albums and artists of the songs, made at once with them.
type groups struct {
	albums  []*model.Album  // by artist, then year
	artists []*model.Artist // most songs first
	album   map[string]*model.Album
	artist  map[string]*model.Artist
}

// groupsOf finds the albums and artists of tracks, which come newest first.
func groupsOf(tracks []*model.Track) groups {
	g := groups{album: map[string]*model.Album{}, artist: map[string]*model.Artist{}}
	for _, t := range tracks {
		if t.Album.ID != "" {
			a := g.album[t.Album.ID]
			if a == nil {
				a = &model.Album{ID: t.Album.ID, Name: t.Album.Name, Artist: t.AlbumArtist, Added: t.Added}
				if t.AlbumArtist != "" {
					a.ArtistID = artistID(t.AlbumArtist)
				}
				g.album[a.ID] = a
				g.albums = append(g.albums, a)
			}
			a.Tracks = append(a.Tracks, t)
			if t.Added.After(a.Added) {
				a.Added = t.Added
			}
		}
		g.addArtists(t)
	}
	for _, a := range g.albums {
		slices.SortStableFunc(a.Tracks, func(x, y *model.Track) int {
			return cmp.Or(cmp.Compare(x.Disc, y.Disc), cmp.Compare(x.Number, y.Number), strings.Compare(x.ID, y.ID))
		})
		a.Year = a.Tracks[0].Year
		for _, t := range a.Tracks {
			if t.Cover != "" {
				a.Cover = t.Cover
				break
			}
		}
	}
	model.SortByText(g.albums, func(a *model.Album) string { return a.Name }, false)
	keys := make(map[*model.Album]string, len(g.albums))
	for _, a := range g.albums {
		keys[a] = model.SortKey(a.Artist)
	}
	slices.SortStableFunc(g.albums, func(x, y *model.Album) int {
		return cmp.Or(strings.Compare(keys[x], keys[y]), cmp.Compare(x.Year, y.Year))
	})
	g.sortArtists()
	return g
}

func (g *groups) addArtists(t *model.Track) {
	for _, ref := range t.Artists {
		a := g.artist[ref.ID]
		if a == nil {
			a = &model.Artist{ID: ref.ID, Name: ref.Name}
			g.artist[a.ID] = a
			g.artists = append(g.artists, a)
		}
		a.Songs++
		if a.Cover == "" {
			a.Cover = t.Cover
		}
	}
}

func (g *groups) sortArtists() {
	model.SortByText(g.artists, func(a *model.Artist) string { return a.Name }, false)
	slices.SortStableFunc(g.artists, func(x, y *model.Artist) int { return cmp.Compare(y.Songs, x.Songs) })
}

func artistID(name string) string {
	return "ar:" + strings.Join(strings.Fields(strings.ToLower(name)), " ")
}

// ArtistWork is what an artist has in the library.
type ArtistWork struct {
	Artist *model.Artist
	Songs  []*model.Track // newest first
	Albums []*model.Album // newest release first
}

// workOf finds the songs an artist sings, and the albums with those songs
// or by the artist.
func (g groups) workOf(id string, tracks []*model.Track) (ArtistWork, bool) {
	w := ArtistWork{Artist: g.artist[id]}
	seen := map[string]bool{}
	addAlbum := func(albumID string) {
		if a := g.album[albumID]; a != nil && !seen[albumID] {
			seen[albumID] = true
			w.Albums = append(w.Albums, a)
		}
	}
	for _, t := range tracks {
		if slices.ContainsFunc(t.Artists, func(a model.ArtistRef) bool { return a.ID == id }) {
			w.Songs = append(w.Songs, t)
			addAlbum(t.Album.ID)
		}
	}
	// The library lists the newest first; an artist's songs go by file, the
	// order in which the folders are read.
	slices.SortStableFunc(w.Songs, func(x, y *model.Track) int { return cmp.Compare(x.ID, y.ID) })
	for _, a := range g.albums {
		if a.ArtistID == id {
			addAlbum(a.ID)
		}
	}
	if w.Artist == nil {
		if len(w.Albums) == 0 {
			return ArtistWork{}, false
		}
		w.Artist = &model.Artist{ID: id, Name: w.Albums[0].Artist, Cover: w.Albums[0].Cover}
	}
	// A year only, of which the unknown comes last.
	slices.SortStableFunc(w.Albums, func(x, y *model.Album) int { return cmp.Compare(y.Year, x.Year) })
	return w, true
}
