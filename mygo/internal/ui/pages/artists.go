package pages

import (
	"cmp"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// The look of the grid of the library's artists: cards as the home page's,
// in as many columns as its grids of cards.
const (
	artistGridSide = 40 // the room left and right of the grid
	artistCardPad  = 16
	artistCardR    = 20
	artistNameTop  = 12
	artistNameH    = 40 // about two lines of the name, for the first guess of a row
)

// artistGridRow is a row of the grid of artists; one with none is the room
// below the last.
type artistGridRow struct {
	artists []*model.Artist
	key     string
}

// artistRows cuts the artists into rows of per, with the room below the last.
func artistRows(artists []*model.Artist, per int) []artistGridRow {
	per = max(per, 1)
	rows := make([]artistGridRow, 0, (len(artists)+per-1)/per+1)
	for i := 0; i < len(artists); i += per {
		row := artists[i:min(i+per, len(artists))]
		a := row[0]
		// Of an album, an artist may have no ID.
		rows = append(rows, artistGridRow{artists: row, key: strconv.Itoa(per) + "\x00" + a.ID + "\x00" + a.Name})
	}
	return append(rows, artistGridRow{})
}

// artistCardSide is how wide a card of the grid is, in a grid as wide as
// width.
func artistCardSide(width float32) float32 { return gridSide(width - 2*artistGridSide) }

// artists shows the artists of the library, those with more songs first, as
// cards in rows: only the rows in view are made.
func (l *Library) artists(source string) {
	playing := ui.NewSelector(ui.Reader[string](ui.NewMemo(func() string {
		if t := l.Playback.Current().Get(); t != nil {
			return t.ArtistNames()
		}
		return ""
	})))
	scroll := l.scrolls.at("library/" + source + "/artists/list")
	outer := ui.Box().Style(s.Size(s.Fill))
	size := outer.Size()
	per := ui.NewMemo(func() int { return perRow(laidWidth(size) - 2*artistGridSide) })
	side := ui.NewMemo(func() float32 { return artistCardSide(laidWidth(size)) })
	rows := ui.NewMemoFunc(func() []artistGridRow { return artistRows(l.myArtists(), per.Get()) }, nil)
	outer.Children(func() {
		// The room below the last row is a row: the list makes rows only in
		// its content box, so a padding there would leave the bottom empty.
		list := ui.List(rows.Get, func(r artistGridRow) string { return r.key }, func(r artistGridRow, _ ui.ListRow) {
			if r.artists == nil {
				ui.Box().Style(s.Height(200))
				return
			}
			ui.Row().Style(s.Width(s.Fill), s.Gap(shelfGap), s.PaddingBottom(shelfGap), s.Align(s.Stretch)).Children(func() {
				for _, a := range r.artists {
					l.artistCard(a, side.Get, func() bool { return playing.Is(a.Name) })
				}
			})
		}).EstimatedRowHeight(gridSide(1000) + artistNameTop + artistNameH + shelfGap).
			Header(func(r artistGridRow) bool { return r.artists == nil }).Label(l10n.TabArtists())
		list.TrackScroll(scroll).Scrollbars(false)
		list.Style(s.Size(s.Fill), s.Padding(16, artistGridSide, 0))
		edgeFade(scroll)
	})
}

// artistCard is an artist of the library: their picture, round, over their
// name.
func (l *Library) artistCard(a *model.Artist, side func() float32, playing func() bool) {
	subtitle := ui.Untrack(func() string { return l.artistCount(a) })
	card := ui.ButtonBase().Label(a.Name).OnClick(func() {
		if a.ID != "" && (!remoteSource(a.Source) || l.Content.SourceCan(a.Source, "artist")) {
			l.open(navigation.Route{Page: navigation.Artist, ID: a.ID, Source: a.Source})
		}
	})
	held := l.contextMenu(card, func() menu { return l.mineArtistMenu(a, subtitle) })
	lit := s.Background(homeCardHover)
	avatar := func() float32 { return side() - 2*artistCardPad }
	round := func() float32 { return avatar() / 2 }
	card.Group().Style(
		s.Direction(s.Vertical), s.Align(s.Center), s.Justify(s.Start), s.Width(side), s.NoShrink(true),
		s.Padding(artistCardPad), s.Radius(artistCardR), theme.FadeColors,
		s.Background(homeCard), s.Hover(lit), s.When(held, lit), s.When(playing, lit),
	).Children(func() {
		ui.Box().Style(
			s.Size(avatar), widget.Press(0.97),
			ui.Animate(&ui.Transition{Pose: true, Animation: theme.Curve(theme.Fast, ui.Linear)}),
			s.GroupHover(s.Scale(1.03)), s.When(held, s.Scale(1.03)),
		).Children(func() {
			ui.DynamicOn(l.avatarOf(a), func(cover string) {
				if cover == "" {
					ui.Box().Style(s.Size(s.Fill), s.Radius(round), s.Overflow(s.Clip)).Children(func() { noPicture(40) })
					return
				}
				widget.Card(l.Artwork, cover, avatar, round)
			})
		})
		ui.Text(a.Name).Style(
			s.MarginTop(artistNameTop), s.Width(s.Fill), s.TextAlign(s.Center),
			theme.Text(15, 700, theme.Semi), s.SingleLine(false), s.MaxLines(2),
			s.TextColor(theme.Ink), s.When(playing, s.TextColor(theme.Accent)), theme.FadeColors,
		)
	})
}

// mineArtistMenu is the menu of an artist of the library, of the computer or of
// a source.
func (p *Pages) mineArtistMenu(a *model.Artist, subtitle string) menu {
	if !remoteSource(a.Source) {
		return p.artistMenu(a, subtitle)
	}
	m := p.remoteArtistMenu(a, true)
	m.subtitle = subtitle
	return m
}

// maxAvatars is how many artists' pages are asked for their pictures at once,
// so that scrolling fast does not flood the source.
const maxAvatars = 4

// avatars are the pictures of the artists of the library whose row would
// show the cover of a song of theirs, found on their pages as the rows show.
type avatars struct {
	found   map[string]*ui.Signal[string] // by source and ID, "" until found
	queue   []func()
	loading int
}

// avatarOf is the picture a row of an artist shows: theirs, found on their
// page when the source lists none, or else a cover of theirs. A page is asked
// for once; the source's cache keeps it for the next visit.
func (l *Library) avatarOf(a *model.Artist) func() string {
	if a.Pictured || a.ID == "" || !remoteSource(a.Source) || l.Content == nil || !l.Content.SourceCan(a.Source, "artist") {
		return func() string { return a.Cover }
	}
	av := l.avatars
	key := a.Source + "\x00" + a.ID
	found := av.found[key]
	if found == nil {
		found = ui.NewSignal("")
		av.found[key] = found
		source, id := a.Source, a.ID
		av.queue = append(av.queue, func() {
			l.Content.ArtistNow(source, id, func(page *model.ArtistPage, err error) {
				if err == nil && page != nil && page.Artist != nil {
					found.Set(page.Artist.Cover)
				}
				av.loading--
				l.nextAvatars()
			})
		})
		l.nextAvatars()
	}
	return func() string { return cmp.Or(found.Get(), a.Cover) }
}

func (l *Library) nextAvatars() {
	av := l.avatars
	for av.loading < maxAvatars && len(av.queue) > 0 {
		ask := av.queue[0]
		av.queue = av.queue[1:]
		av.loading++
		ask()
	}
}
