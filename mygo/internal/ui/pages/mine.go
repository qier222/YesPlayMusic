package pages

import (
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/online"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
)

// waiting is the source of the library while the plugin chosen still starts:
// neither its music nor that of the computer shows.
const waiting = "…"

// mineOf is the source whose music the library shows, following changes: the
// one in use, or that of the computer, also when the plugin chosen is gone.
func (p *Pages) mineOf() string {
	if p.Plugins == nil || p.Content == nil {
		return model.SourceLocal
	}
	p.Plugins.Watch()
	switch id := p.Plugins.Chosen(); {
	case id == model.SourceLocal || id == "":
		return model.SourceLocal
	case p.Plugins.Current() != nil:
		return id
	case !p.Plugins.State().Loaded:
		return waiting
	}
	return model.SourceLocal
}

// inUse is the source in use, following changes: the one chosen as it starts
// and runs, or the computer when its plugin is gone.
func (p *Pages) inUse() string {
	if id := p.mineOf(); id != waiting {
		return id
	}
	return p.Plugins.Chosen()
}

// mine is what the user keeps at the source in use, nil when the library is
// that of the computer, or the source still starts.
func (p *Pages) mine() *online.Library {
	source := p.mineOf()
	if source == model.SourceLocal || source == waiting {
		return nil
	}
	p.Content.Revision().Get() // another account has another
	return p.Content.Library(source)
}

func (p *Pages) myTracks() []*model.Track {
	if l := p.mine(); l != nil {
		return l.Tracks.Items()
	}
	if p.mineOf() == waiting {
		return nil
	}
	return p.Library.Tracks().Get()
}

func (p *Pages) myAlbums() []*model.Album {
	if l := p.mine(); l != nil {
		return l.Albums.Items()
	}
	if p.mineOf() == waiting {
		return nil
	}
	return p.Library.Albums()
}

func (p *Pages) myArtists() []*model.Artist {
	if l := p.mine(); l != nil {
		return l.Artists.Items()
	}
	if p.mineOf() == waiting {
		return nil
	}
	return p.Library.LikedArtists(p.Likes.Has)
}

func (p *Pages) hasArtistTab() bool {
	source := p.mineOf()
	return source == model.SourceLocal || (source != waiting && p.Content.SourceCan(source, "followedArtists"))
}

// myCount is how many a tab of the library has.
func (p *Pages) myCount(tab string) int {
	switch tab {
	case navigation.Folders:
		return len(p.library.folders.Get())
	case navigation.Songs:
		return len(p.myTracks())
	case navigation.Playlists:
		return len(p.Playlists.List().Get())
	case navigation.Artists:
		return len(p.myArtists())
	}
	return len(p.myAlbums())
}

// myState is whether a tab that has nothing yet is still read, and why it
// could not be.
func (p *Pages) myState(tab string) (loading bool, err error) {
	if p.mineOf() == waiting {
		return true, nil
	}
	if tab == navigation.Playlists {
		if p.mineOf() == model.SourceLocal {
			return false, nil // music files have none
		}
		return p.Playlists.Loading().Get(), p.Playlists.Err().Get()
	}
	l := p.mine()
	if l == nil {
		return p.Library.Scanning().Get(), nil
	}
	switch tab {
	case navigation.Songs:
		return l.Tracks.Loading(), l.Tracks.Err()
	case navigation.Artists:
		return l.Artists.Loading(), l.Artists.Err()
	}
	return l.Albums.Loading(), l.Albums.Err()
}

// tabCount is myCount as the tabs show it.
func (p *Pages) tabCount(tab string) string {
	n := p.myCount(tab)
	if n == 0 {
		if loading, _ := p.myState(tab); loading {
			return "…"
		}
	}
	return l10n.Count(n)
}

// retryMine reads the library of the source in use again after a failure.
func (p *Pages) retryMine() {
	p.Content.RetryLibrary(p.Plugins.Chosen())
	p.Playlists.Load()
}

// keepMine reads the library of the source in use again as it comes to show,
// and as the window comes to the front: it may have changed in the service's
// own app.
func (p *Pages) keepMine() {
	active := ui.Current().WindowActive()
	ui.Watch(func() string {
		if !active.Get() {
			return ""
		}
		return p.mineOf()
	}, func(source, _ string) {
		if source != "" {
			p.refreshMine()
		}
	})
}

func (p *Pages) refreshMine() {
	if p.Content != nil && p.Plugins != nil && p.Content.RefreshLibrary(p.Plugins.Chosen()) {
		p.Playlists.Load()
	}
}

// artistCount is what an artist of the library has there: songs, or albums
// where there are no songs.
func (p *Pages) artistCount(a *model.Artist) string {
	switch {
	case a.Songs <= 0:
		return ""
	case len(p.myTracks()) == 0:
		return l10n.CountAlbums(a.Songs)
	}
	return l10n.SongCount(a.Songs)
}
