// Package links makes the names of a song's album and artists, and of where
// the queue came from, open their pages.
package links

import (
	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/online"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// Links opens pages, closing Now Playing over them. Content may be nil
// without online sources.
type Links struct {
	Navigation *navigation.Navigation
	Content    *online.Content
}

// Can is whether source has pages of a kind: the library has all.
func (l Links) Can(source, op string) bool {
	return source == "" || source == model.SourceLocal || l.Content != nil && l.Content.SourceCan(source, op)
}

func (l Links) part(text string, page navigation.Page, op, source, id string) widget.LinkPart {
	p := widget.LinkPart{Text: text}
	if id != "" && l.Can(source, op) {
		p.Open = func() {
			l.Navigation.CloseNowPlaying()
			l.Navigation.Go(navigation.Route{Page: page, ID: id, Source: source})
		}
	}
	return p
}

// Title is a song's title, which opens its album.
func (l Links) Title(t *model.Track) []widget.LinkPart {
	return []widget.LinkPart{l.part(t.Title, navigation.Album, "album", t.Source, t.Album.ID)}
}

// Album is the name of a song's album, which opens it.
func (l Links) Album(t *model.Track) []widget.LinkPart {
	return []widget.LinkPart{l.part(t.Album.Name, navigation.Album, "album", t.Source, t.Album.ID)}
}

// Artists are a song's artists, each opening their own page.
func (l Links) Artists(t *model.Track) []widget.LinkPart {
	var out []widget.LinkPart
	for i, a := range t.Artists {
		if i > 0 {
			out = append(out, widget.LinkPart{Text: ", "})
		}
		out = append(out, l.part(a.Name, navigation.Artist, "artist", t.Source, a.ID))
	}
	return out
}

// From says where the queue came from, and opens it when it is an album or a
// playlist. It is nil when that is not known.
func (l Links) From(o model.Origin) []widget.LinkPart {
	name := o.Name
	if o.Kind == model.FromLibrary {
		name = l10n.NavLibrary()
	}
	if name == "" {
		return nil
	}
	part := widget.LinkPart{Text: name}
	switch o.Kind {
	case model.FromAlbum:
		part = l.part(name, navigation.Album, "album", o.Source, o.ID)
	case model.FromFolder:
		if o.ID != "" {
			part.Open = func() {
				l.Navigation.CloseNowPlaying()
				l.Navigation.Go(navigation.Route{Page: navigation.Folder, ID: o.ID, Source: model.SourceLocal})
			}
		}
	case model.FromPlaylist:
		part = l.part(name, navigation.Playlist, "playlist", o.Source, o.ID)
	}
	return []widget.LinkPart{{Text: l10n.FromPrefix()}, part}
}
