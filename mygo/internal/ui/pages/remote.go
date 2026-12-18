package pages

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/library"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/online"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// remoteSource reports whether a route's source is an online one.
func remoteSource(source string) bool { return source != "" && source != model.SourceLocal }

// artistPicture is an artist's own picture: the library has none, only
// covers of their songs.
func artistPicture(a *model.Artist) string {
	if remoteSource(a.Source) {
		return a.Cover
	}
	return ""
}

// loaded shows what r gives once it is there, and until then the outline of
// the page, or why it could not.
func loaded[T any](p *Pages, r *online.Result[T], bones func(), show func(*T)) {
	wholePage(func() phase { return phaseOf(r, "") }, bones, func(now phase) {
		if now.ready {
			show(r.Value().Peek())
			return
		}
		p.failedPage(r.Err().Peek(), r.Retry)
	})
}

func (p *Pages) failedPage(err error, retry func()) {
	ui.Column().Style(s.Size(s.Fill), s.Padding(20, 40, 0, 0), s.Align(s.Start)).Children(func() {
		widget.BackButton(p.Navigation.Back)
		failure(err, retry)
	})
}

// remoteArtist is the page of an artist of an online source.
func (p *Pages) remoteArtist(source, id string) {
	loaded(p, p.Content.Artist(source, id), p.artistBones, func(v *model.ArtistPage) {
		a := *v.Artist
		if a.ID == "" {
			a.ID, a.Source = id, source
		}
		p.Likes.Check(v.Tracks...)
		// Newest release first, as Flutter shows them, whatever order the source keeps.
		albums := slices.Clone(v.Albums)
		slices.SortStableFunc(albums, func(x, y *model.Album) int { return strings.Compare(y.Released, x.Released) })
		p.artistView(id, library.ArtistWork{Artist: &a, Songs: v.Tracks, Albums: albums}, v.Related)
	})
}
