package agent

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/plugin"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
)

// localOps are what the library does as a source, once it has songs.
var localOps = []string{"album", "artist", "home", "library", "lyrics", "search", "stream"}

// localCan reports whether the library has songs to do op with; on the main
// thread.
func (a *App) localCan(op string) bool {
	return slices.Contains(localOps, op) && a.Library != nil && len(a.Library.Tracks().Get()) > 0
}

// plugin is a loaded plugin, which tools may ask from any goroutine.
func (a *App) plugin(id string) (*plugin.Source, error) {
	if s := main(a, func() *plugin.Source { return a.Plugins.Plugin(id) }); s != nil {
		return s, nil
	}
	return nil, &model.SourceMissing{ID: id}
}

// localAlbum is an album of the library, as a source gives it.
func (a *App) localAlbum(id string) (*model.AlbumPage, error) {
	al := main(a, func() *model.Album { return a.Library.Album(id) })
	if al == nil {
		return nil, errors.New(l10n.AlbumNotFound())
	}
	return &model.AlbumPage{Album: al, Tracks: al.Tracks}, nil
}

// localArtist is an artist of the library, as a source gives them.
func (a *App) localArtist(id string) (*model.ArtistPage, error) {
	return main(a, func() pair[*model.ArtistPage, error] {
		w, ok := a.Library.Work(id)
		if !ok || w.Artist == nil {
			return pair[*model.ArtistPage, error]{nil, errors.New(l10n.LocalArtistNotFound())}
		}
		return pair[*model.ArtistPage, error]{&model.ArtistPage{Artist: w.Artist, Tracks: w.Songs, Albums: w.Albums}, nil}
	}).unpack()
}

// localHome is the library as a home page: what is new, the albums and the
// artists.
func (a *App) localHome() *model.Browse {
	return main(a, func() *model.Browse {
		recent := slices.Clone(a.Library.Tracks().Peek())
		slices.SortStableFunc(recent, func(x, y *model.Track) int { return y.Added.Compare(x.Added) })
		albums := slices.Clone(a.Library.Albums())
		slices.SortStableFunc(albums, func(x, y *model.Album) int { return model.CompareText(x.Name, y.Name) })
		return &model.Browse{Sections: []*model.Section{
			{Title: l10n.LocalRecentlyAdded(), Tracks: recent[:min(30, len(recent))]},
			{Title: l10n.TabAlbums(), Albums: albums},
			{Title: l10n.TabArtists(), Artists: a.Library.Artists()},
		}}
	})
}

// localLibrary is all the library has of a kind, from an offset on.
func (a *App) localLibrary(kind model.SearchKind, offset, limit int) *model.SearchResult {
	return main(a, func() *model.SearchResult {
		r := &model.SearchResult{}
		n := 0
		switch kind {
		case model.SearchAlbums:
			r.Albums = page(a.Library.Albums(), offset)
			n = len(r.Albums)
		case model.SearchArtists:
			r.Artists = page(a.Library.Artists(), offset)
			n = len(r.Artists)
		default:
			r.Tracks = page(a.Library.Tracks().Peek(), offset)
			n = len(r.Tracks)
		}
		r.More = n > limit
		return r
	})
}

// localTrack is a song of the library with all that is known of it, nil when
// it has none of the ID.
func (a *App) localTrack(id string) *model.Track {
	return main(a, func() *model.Track {
		if a.Library == nil {
			return nil
		}
		for _, t := range a.Library.Tracks().Peek() {
			if t.ID == id {
				return t
			}
		}
		return nil
	})
}

// released is when an album came out, as its source writes it.
func released(al *model.Album) string {
	if al.Year > 0 {
		return cmp.Or(al.Released, fmt.Sprint(al.Year))
	}
	return al.Released
}

// albumRow is an album in a list of them.
func albumRow(al *model.Album, artist bool) map[string]any {
	m := map[string]any{"id": al.ID, "name": al.Name}
	if artist {
		m["artist"] = albumArtist(al)
	}
	if r := released(al); r != "" {
		m["released"] = r
	}
	return m
}

func rows[T any](list []T, most int, row func(T) map[string]any) []map[string]any {
	out := []map[string]any{}
	for _, x := range list[:min(most, len(list))] {
		out = append(out, row(x))
	}
	return out
}
