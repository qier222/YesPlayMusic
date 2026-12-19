package pages

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/assets"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// hitsKept is how many results opened are remembered.
const hitsKept = 8

// The kinds of results, as the Flutter app writes them.
const (
	hitTrack    = "track"
	hitAlbum    = "album"
	hitArtist   = "artist"
	hitPlaylist = "playlist"
)

func sameHits(a, b []model.SearchHit) bool {
	return slices.EqualFunc(a, b, func(x, y model.SearchHit) bool { return x == y })
}

func trackHit(t *model.Track) model.SearchHit {
	return model.SearchHit{Kind: hitTrack, Source: t.Source, ID: t.ID, Title: t.Title, Sub: t.ArtistNames(), Cover: t.Cover, Track: t, ContentRating: t.ContentRating}
}

// rememberHit puts a result opened first among those remembered.
func (p *Pages) rememberHit(h model.SearchHit) {
	list := slices.DeleteFunc(slices.Clone(p.search.hits.Peek()), func(x model.SearchHit) bool { return x.Key() == h.Key() })
	list = append([]model.SearchHit{h}, list...)
	p.search.hits.Set(list[:min(len(list), hitsKept)])
	p.keepSearches()
}

func (p *Pages) forgetHit(h model.SearchHit) {
	p.search.hits.Set(slices.DeleteFunc(slices.Clone(p.search.hits.Peek()), func(x model.SearchHit) bool { return x.Key() == h.Key() }))
	p.keepSearches()
}

// hitTrackNow is the song of a hit: as the library has it now when it is a
// file, whose cover and tags may have changed since.
func (p *Pages) hitTrackNow(h model.SearchHit) *model.Track {
	if h.Source == model.SourceLocal {
		for _, t := range ui.Untrack(p.Library.Tracks().Get) {
			if t.ID == h.ID {
				return t
			}
		}
	}
	return h.Track
}

func (p *Pages) openHit(h model.SearchHit) {
	p.rememberHit(h)
	source := h.Source
	if source == model.SourceLocal {
		source = ""
	}
	switch h.Kind {
	case hitTrack:
		if t := p.hitTrackNow(h); t != nil {
			p.Playback.PlayTrack(t)
		}
	case hitAlbum:
		p.open(navigation.Route{Page: navigation.Album, ID: h.ID, Source: source})
	case hitArtist:
		p.open(navigation.Route{Page: navigation.Artist, ID: h.ID, Source: source})
	case hitPlaylist:
		p.open(navigation.Route{Page: navigation.Playlist, ID: h.ID, Source: source})
	}
}

// hitMenu is the menu of what a hit is, with false when it has none.
func (p *Pages) hitMenu(h model.SearchHit) (menu, bool) {
	local := h.Source == model.SourceLocal
	switch h.Kind {
	case hitTrack:
		if t := p.hitTrackNow(h); t != nil {
			return p.trackMenu(t), true
		}
	case hitAlbum:
		if !local {
			return p.albumMenu(&model.Album{Source: h.Source, ID: h.ID, Name: h.Title, Artist: h.Sub, Cover: h.Cover}), true
		}
		if a := p.Library.Album(h.ID); a != nil {
			return p.albumMenu(a), true
		}
	case hitArtist:
		if !local {
			return p.remoteArtistMenu(&model.Artist{Source: h.Source, ID: h.ID, Name: h.Title, Cover: h.Cover}, false), true
		}
		if work, ok := p.Library.Work(h.ID); ok {
			return p.artistMenu(work.Artist, ""), true
		}
	case hitPlaylist:
		return p.remotePlaylistMenu(model.Playlist{Source: h.Source, ID: h.ID, Name: h.Title, Cover: h.Cover, Owner: h.Sub}, h.Sub), true
	}
	return menu{}, false
}

// searchHits are the results opened lately, in two columns.
func (p *Pages) searchHits(hits []model.SearchHit) {
	columns(len(hits), func(i int) { p.hitRow(hits[i]) })
}

func (p *Pages) hitRow(h model.SearchHit) {
	cover := h.Cover
	if h.Kind == hitTrack {
		if t := p.hitTrackNow(h); t != nil {
			cover = t.Cover
		}
	}
	radius, icon := float32(8), "music"
	if h.Kind == hitArtist {
		radius, icon = 22, "user"
	}
	over := ui.NewSignal(false)
	rating := h.ContentRating
	if h.Track != nil {
		rating = h.Track.ContentRating
	}
	row := ui.ButtonBase().Label(widget.RatingLabel(h.Title, rating)).OnHover(over.Set).OnClick(func() { p.openHit(h) })
	held := func() bool { return false }
	if ui.Untrack(func() bool { _, ok := p.hitMenu(h); return ok }) {
		held = p.contextMenu(row, func() menu { m, _ := p.hitMenu(h); return m })
	}
	row.Group().Style(
		s.Height(60), s.MarginBottom(4), s.PaddingX(8), s.Radius(12), s.Align(s.Center), theme.FadeColors,
		s.Background(theme.Clear(theme.Surface)), s.Hover(s.Background(theme.Surface)), s.When(held, s.Background(theme.Surface)),
	).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Grow(1), s.MinWidth(0)).Children(func() {
			if cover == "" {
				ui.Row().Style(
					s.Size(44), s.Radius(radius), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Background(theme.Raised),
				).Children(func() { widget.Icon(icon, 16, theme.Faint) })
			} else {
				widget.Cover(p.Artwork, cover, 44, radius)
			}
			ui.Column().Style(s.MarginX(12), s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				widget.RatedTitle(h.Title, rating, theme.Text(15, 700, theme.Semi), s.TextColor(theme.Ink))
				if h.Sub != "" {
					ui.Text(h.Sub).Style(theme.Text(13, 500, theme.Body), s.TextColor(theme.Muted))
				}
			})
			if kind := hitKind(h.Kind); kind != "" {
				widget.Badge(kind, false)
			}
			// It takes room only while the pointer is on the row.
			ui.Show(func() bool { return over.Get() || held() }, func() {
				ui.ButtonBase().Label(l10n.SearchRemoveHistory()).TabStop(false).
					OnClick(func() { p.forgetHit(h) }).Style(s.PaddingLeft(12), s.TextColor(theme.Muted), s.Hover(s.TextColor(theme.Ink))).
					Children(func() { ui.Icon(assets.Icon("close", 16)).Style(s.Size(16)) })
			})
		})
	})
}

func hitKind(kind string) string {
	switch kind {
	case hitTrack:
		return l10n.TabSongs()
	case hitAlbum:
		return l10n.TabAlbums()
	case hitArtist:
		return l10n.TabArtistSearch()
	case hitPlaylist:
		return l10n.TabPlaylists()
	}
	return ""
}
