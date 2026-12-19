package pages

import (
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playlists"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
)

// marks are the albums saved and the artists followed in their sources, by
// kind, source and ID: the same wherever one shows.
type marks struct {
	on   map[string]*ui.Signal[bool]
	busy map[string]bool
}

func newMarks() *marks { return &marks{on: map[string]*ui.Signal[bool]{}, busy: map[string]bool{}} }

// at is whether the thing of key is marked, as first told by a list that
// shows it.
func (m *marks) at(key string, on bool) *ui.Signal[bool] {
	sig, ok := m.on[key]
	if !ok {
		sig = ui.NewSignal(on)
		m.on[key] = sig
	}
	return sig
}

// sure is at with what the page of the thing tells, which lists may not know.
func (m *marks) sure(key string, on bool) *ui.Signal[bool] {
	sig := m.at(key, on)
	if !m.busy[key] {
		sig.Set(on)
	}
	return sig
}

// toggle turns a mark round at once, and back when change fails. done is
// told how it went.
func (m *marks) toggle(key string, sig *ui.Signal[bool], change func(on bool, done func(error)), done func(on bool, err error)) {
	if m.busy[key] {
		return
	}
	m.busy[key] = true
	on := !sig.Peek()
	sig.Set(on)
	change(on, func(err error) {
		delete(m.busy, key)
		if err != nil {
			sig.Set(!on)
		}
		done(on, err)
	})
}

func albumKey(a *model.Album) string   { return "album:" + a.Source + "/" + a.ID }
func artistKey(a *model.Artist) string { return "artist:" + a.Source + "/" + a.ID }

// canSaveAlbum reports whether an album's source keeps the albums saved.
func (p *Pages) canSaveAlbum(a *model.Album) bool {
	return remoteSource(a.Source) && p.Content != nil && p.Content.SourceCan(a.Source, "saveAlbum")
}

func (p *Pages) toggleSaveAlbum(a *model.Album) {
	key := albumKey(a)
	p.marks.toggle(key, p.marks.at(key, a.Saved), func(on bool, done func(error)) {
		p.Content.SaveAlbum(a.Source, a.ID, on, done)
	}, func(on bool, err error) {
		if err == nil {
			p.Content.AlbumSaved(a, on)
		}
		switch {
		case err == nil && on:
			p.Notify(l10n.AlbumSaved(a.Name))
		case err == nil:
			p.Notify(l10n.AlbumUnsaved())
		case on:
			p.Notify(l10n.Why(err, l10n.ToastSaveAlbumFailed()))
		default:
			p.Notify(l10n.Why(err, l10n.ToastUnsaveAlbumFailed()))
		}
	})
}

func (p *Pages) canFollow(a *model.Artist) bool {
	return a.ID != "" && remoteSource(a.Source) && p.Content != nil && p.Content.SourceCan(a.Source, "followedArtists") && p.Content.SourceCan(a.Source, "followArtist")
}

func (p *Pages) toggleFollow(a *model.Artist, done func(on bool, err error)) {
	key := artistKey(a)
	p.marks.toggle(key, p.marks.at(key, a.Following), func(on bool, done func(error)) {
		p.Content.FollowArtist(a.Source, a.ID, on, done)
	}, done)
}

// playAlbum plays an album, whose songs are found first when a card has none.
func (p *Pages) playAlbum(a *model.Album, shuffled bool) {
	p.playAlbumOr(a, shuffled, func(err error) string { return l10n.Why(err, l10n.ToastPlayAlbumFailed()) })
}

// playArtistAlbum plays an album from the page of its artist.
func (p *Pages) playArtistAlbum(a *model.Album) {
	p.playAlbumOr(a, false, func(error) string { return l10n.RemotePlayAlbumFailed() })
}

// playAlbumOr plays an album, or shows what failed says of why it can't.
func (p *Pages) playAlbumOr(a *model.Album, shuffled bool, failed func(error) string) {
	play := func(a *model.Album) {
		if shuffled {
			p.Playback.PlayShuffled(p.albumSongs(a))
		} else {
			p.Playback.PlayInOrder(p.albumSongs(a))
		}
	}
	if len(a.Tracks) > 0 || !remoteSource(a.Source) || p.Content == nil {
		play(a)
		return
	}
	stays := p.Playback.Staying()
	p.Content.AlbumNow(a.Source, a.ID, func(v *model.AlbumPage, err error) {
		if !stays() {
			return
		}
		if err != nil || len(v.Tracks) == 0 {
			p.Notify(failed(err))
			return
		}
		full := *a
		full.Tracks = v.Tracks
		play(&full)
	})
}

// playArtist plays the songs of an artist of a source.
func (p *Pages) playArtist(a *model.Artist, shuffled bool) {
	stays := p.Playback.Staying()
	p.Content.ArtistNow(a.Source, a.ID, func(v *model.ArtistPage, err error) {
		if !stays() {
			return
		}
		if err != nil {
			p.Notify(l10n.Why(err, l10n.ErrorText(err)))
			return
		}
		songs := playback.Songs{Origin: model.Origin{Kind: model.FromLibrary, Name: a.Name}}
		for _, t := range v.Tracks {
			if !t.Unavailable {
				songs.Tracks = append(songs.Tracks, t)
			}
		}
		if len(songs.Tracks) == 0 {
			return
		}
		if shuffled {
			p.Playback.PlayShuffled(songs)
		} else {
			p.Playback.PlayInOrder(songs)
		}
	})
}

// remoteArtistMenu is the menu of an artist of a source. follow offers to
// follow them.
func (p *Pages) remoteArtistMenu(a *model.Artist, follow bool) menu {
	m := menu{title: a.Name, cover: a.Cover, round: true}
	if a.ID == "" {
		return m
	}
	hasPage := p.Content.SourceCan(a.Source, "artist")
	if hasPage {
		m.groups = [][]menuEntry{{
			{id: "play", icon: "play", label: l10n.ActionPlay(), do: func() { p.playArtist(a, false) }},
			{icon: "shuffle", label: l10n.ActionShuffle(), do: func() { p.playArtist(a, true) }},
		}}
	}
	var more []menuEntry
	if follow && p.canFollow(a) {
		icon, label := "plus", l10n.ActionFollow()
		if p.marks.at(artistKey(a), a.Following).Peek() {
			icon, label = "check", l10n.ActionUnfollow()
		}
		more = append(more, menuEntry{icon: icon, label: label, do: func() { p.toggleFollow(a, p.followFailed) }})
	}
	if hasPage {
		more = append(more, menuEntry{icon: "user", label: l10n.ViewArtist(), do: func() {
			p.open(navigation.Route{Page: navigation.Artist, ID: a.ID, Source: a.Source})
		}})
	}
	m.groups = append(m.groups, more)
	return m
}

func (p *Pages) followFailed(_ bool, err error) {
	if err != nil {
		p.Notify(l10n.Why(err, l10n.ErrorText(err)))
	}
}

// canSavePlaylist reports whether a playlist is someone else's that can be
// put in the user's library.
func (p *Pages) canSavePlaylist(pl model.Playlist) bool {
	return pl.ID != "" && !pl.Mine && !pl.Fixed && p.Playlists.Can(pl.Source, playlists.OpSave)
}

func (p *Pages) toggleSavePlaylist(pl model.Playlist) {
	p.Playlists.ToggleSave(pl, func(on bool, err error) {
		switch {
		case err == nil && on:
			p.Notify(l10n.ToastPlaylistSaved(pl.Name))
		case err == nil:
			p.Notify(l10n.ToastPlaylistUnsaved())
		case on:
			p.Notify(l10n.Why(err, l10n.ToastSavePlaylistFailed()))
		default:
			p.Notify(l10n.Why(err, l10n.ToastUnsavePlaylistFailed()))
		}
	})
}

// remotePlaylistMenu is the menu of a playlist on a card, with meta under its
// name.
func (p *Pages) remotePlaylistMenu(pl model.Playlist, meta string) menu {
	return p.playlistMenu(pl, meta, func() { p.playPlaylist(pl.Source, pl.ID, false) }, func() { p.playPlaylist(pl.Source, pl.ID, true) })
}
