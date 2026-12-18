package pages

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

const artistHeight = 56

// artists lists the artists of the library, those with more songs first.
func (l *Library) artists(source string) {
	playing := ui.NewSelector(ui.Reader[string](ui.NewMemo(func() string {
		if t := l.Playback.Current().Get(); t != nil {
			return t.ArtistNames()
		}
		return ""
	})))
	scroll := l.scrolls.at("library/" + source + "/artists/list")
	ui.Box().Style(s.Size(s.Fill)).Children(func() {
		// The room below the last artist is a row: the list makes rows only in
		// its content box, so a padding there would leave the bottom empty.
		rows := func() []*model.Artist { return append(slices.Clip(l.myArtists()), nil) }
		list := ui.List(rows, func(a *model.Artist) string {
			if a == nil {
				return ""
			}
			return a.ID + "\x00" + a.Name // of an album, they may have no ID
		}, func(a *model.Artist, _ ui.ListRow) {
			if a == nil {
				ui.Box().Style(s.Height(200))
				return
			}
			l.artistRow(a, func() bool { return playing.Is(a.Name) })
		}).EstimatedRowHeight(artistHeight).Header(func(a *model.Artist) bool { return a == nil }).Label(l10n.TabArtists())
		list.TrackScroll(scroll).Scrollbars(false)
		list.Style(s.Size(s.Fill), s.Padding(16, 122, 0, 32))
		edgeFade(scroll)
	})
}

func (l *Library) artistRow(a *model.Artist, playing func() bool) {
	subtitle := ui.Untrack(func() string { return l.artistCount(a) })
	row := ui.ButtonBase().Label(a.Name).OnClick(func() {
		if a.ID != "" {
			l.open(navigation.Route{Page: navigation.Artist, ID: a.ID, Source: a.Source})
		}
	})
	held := l.contextMenu(row, func() menu { return l.mineArtistMenu(a, subtitle) })
	row.Group().Style(
		s.Height(artistHeight), s.PaddingX(8), s.Gap(14), s.Align(s.Center), s.Radius(14),
		s.Background(s.Transparent), s.GroupHover(s.Background(theme.Surface)), s.When(held, s.Background(theme.Surface)),
		s.When(playing, s.Background(theme.Surface)), theme.FadeColors,
	).Children(func() {
		ui.Box().Style(widget.Press(0.94), s.GroupHover(s.Scale(1.06)), s.When(held, s.Scale(1.06))).Children(func() {
			if a.Cover == "" {
				ui.Box().Style(s.Size(44), s.Radius(22), s.Overflow(s.Clip)).Children(func() { noPicture(18) })
				return
			}
			widget.Cover(l.Artwork, a.Cover, 44, 22)
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
			ui.Text(a.Name).Style(
				theme.Text(15, 700, theme.Semi), s.TextColor(theme.Ink), s.When(playing, s.TextColor(theme.Accent)),
			)
			if subtitle != "" {
				ui.Text(subtitle).Style(theme.Text(13, 500, theme.Body), s.TextColor(theme.Muted))
			}
		})
	})
}

// mineArtistMenu is the menu of an artist of the library, of the computer or of
// a source.
func (p *Pages) mineArtistMenu(a *model.Artist, subtitle string) menu {
	if !remoteSource(a.Source) {
		return p.artistMenu(a, subtitle)
	}
	m := p.remoteArtistMenu(a, false)
	m.subtitle = subtitle
	return m
}
