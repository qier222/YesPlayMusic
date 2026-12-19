package pages

import (
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playlists"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/assets"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// The orders of a playlist's songs: as the source keeps them, by title, by
// album.
const (
	playlistOwnOrder = iota
	playlistByTitle
	playlistByAlbum
)

const (
	playlistRow    = 52
	playlistRowGap = 4
)

// playlistEntry is a song at a place of a playlist. The same song may be in
// it more than once: key tells the copies apart.
type playlistEntry struct {
	key   string
	row   model.PlaylistRow
	place int // in the source's order
}

func playlistEntries(rows []model.PlaylistRow) []playlistEntry {
	seen := map[string]int{}
	out := make([]playlistEntry, len(rows))
	for i, r := range rows {
		k := r.Track.Key()
		out[i] = playlistEntry{key: k + "#" + strconv.Itoa(seen[k]), row: r, place: i}
		seen[k]++
	}
	return out
}

// orderPlaylist is the songs that match query, in an order.
func orderPlaylist(entries []playlistEntry, query string, order int, descending bool) []playlistEntry {
	q := strings.ToLower(strings.TrimSpace(query))
	var out []playlistEntry
	for _, e := range entries {
		t := e.row.Track
		if q == "" || strings.Contains(strings.ToLower(t.Title), q) ||
			strings.Contains(strings.ToLower(t.ArtistNames()), q) || strings.Contains(strings.ToLower(t.Album.Name), q) {
			out = append(out, e)
		}
	}
	if order == playlistOwnOrder {
		return out
	}
	by := func(e playlistEntry) string { return e.row.Track.Title }
	if order == playlistByAlbum {
		by = func(e playlistEntry) string { return e.row.Track.Album.Name }
	}
	slices.SortStableFunc(out, func(a, b playlistEntry) int {
		c := model.CompareText(by(a), by(b))
		if descending {
			return -c
		}
		return c
	})
	return out
}

// playlist is the page of a playlist of a source, "" for the one in use.
func (p *Pages) playlist(source, id string) {
	if source == "" {
		source = p.Content.Source()
	}
	detail := p.Playlists.Detail(source, id)
	wholePage(func() phase {
		ready := detail.Value().Get() != nil
		return phase{ready: ready, failed: !ready && detail.Err().Get() != nil}
	}, p.playlistBones, func(now phase) {
		if !now.ready {
			p.failedPage(detail.Err().Peek(), func() { p.Playlists.Detail(source, id) })
			return
		}
		pp := &playlistPage{Pages: p, source: source, id: id, detail: detail.Value(), query: ui.NewSignal(""), order: ui.NewSignal(0), descending: ui.NewSignal(false)}
		p.Likes.Check(pp.songs().Tracks...)
		pp.view()
	})
}

type playlistPage struct {
	*Pages
	source, id string
	folder     bool
	detail     ui.Reader[*model.PlaylistDetail]
	query      *ui.Signal[string]
	order      *ui.Signal[int]
	descending *ui.Signal[bool]
}

func (pp *playlistPage) info() model.Playlist {
	pl := pp.detail.Get().Playlist
	pl.ID, pl.Source = pp.id, pp.source
	return pl
}

func (pp *playlistPage) songs() playback.Songs {
	d := ui.Untrack(pp.detail.Get)
	tracks := make([]*model.Track, len(d.Rows))
	for i, r := range d.Rows {
		tracks[i] = r.Track
	}
	kind := model.FromPlaylist
	if pp.folder {
		kind = model.FromFolder
	}
	return playback.Songs{Tracks: tracks, Origin: model.Origin{Kind: kind, Name: d.Name, Source: pp.source, ID: pp.id}}
}

func (pp *playlistPage) view() {
	ui.Box().Style(s.Size(s.Fill), s.MinHeight(0)).Children(func() {
		widget.BackButton(pp.Navigation.Back).Style(s.Position(s.Absolute), s.Left(40), s.Top(20))
		panel := ui.Box().Style(s.Position(s.Absolute), s.Left(40), s.Top(84))
		widget.ComeIn(panel, 0)
		panel.Children(pp.panel)
		ui.Column().Style(
			s.Position(s.Absolute), s.Left(412), s.Right(40), s.Top(84), s.Bottom(0), s.Align(s.Stretch),
		).Children(func() {
			pp.tools()
			pp.columns()
			pp.tracks()
		})
	})
}

// panel is the card of the cover, the name and the buttons, on the cover's
// color.
func (pp *playlistPage) panel() {
	cover := ui.Untrack(pp.info).Cover
	deep := func() s.Color { return colorsOf(pp.Palettes.Of(cover)).deep }
	ui.Column().Style(
		s.Width(340), s.MinHeight(600), s.Padding(20), s.Radius(32), s.Background(deep), s.Align(s.Stretch),
	).Children(func() {
		ui.Box().Style(
			s.Size(300), s.Radius(16),
			s.Shadow(s.BoxShadow{Y: 12, Blur: 32, Spread: -8, Color: s.RGBA(0, 0, 0, 0.33)}),
		).Children(func() { widget.Cover(pp.Artwork, cover, 300, 16) })
		ui.Column().Style(s.Grow(1), s.PaddingX(4), s.Align(s.Start)).Children(func() {
			label := l10n.TabPlaylists()
			if pp.folder {
				label = l10n.TabFolders()
			}
			ui.Text(label).Style(s.MarginTop(24), theme.Text(13, 700, theme.Semi), s.TextColor(theme.White.Alpha(0.6)))
			ui.Text(func() string { return pp.info().Name }).Style(
				s.MarginTop(8), s.Width(294), playlistTitle, s.Dynamic(func() s.Attr { return theme.Heading(pp.info().Name, 34, 1.1, -2) }), s.MaxLines(3), s.TextColor(theme.White),
			)
			ui.Row().Style(s.MarginTop(12), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Row().Style(
					s.Size(24), s.Radius(12), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Hex("#6A3FB5")),
				).Children(func() {
					ui.Text(func() string {
						r, _ := utf8.DecodeRuneInString(pp.info().Owner)
						if r == utf8.RuneError {
							return "?"
						}
						return string(r)
					}).Style(theme.Text(11, 800, theme.Body), s.TextColor(theme.White))
				})
				ui.Text(pp.meta).Style(theme.Text(13, 600, theme.Body), s.TextColor(theme.White.Alpha(0.75)))
			})
			ui.Dynamic(pp.description)
			ui.Dynamic(pp.tags)
			ui.Box().Style(s.Grow(1), s.MinHeight(24))
			ui.Row().Style(s.Gap(10), s.MarginBottom(4)).Children(func() {
				widget.TallPlayPill(func() { pp.Playback.PlayInOrder(pp.songs()) })
				widget.IconButton("shuffle", l10n.ActionShuffle(), 48, func() { pp.Playback.PlayShuffled(pp.songs()) })
				if pl := ui.Untrack(pp.info); !pp.folder && pp.canSavePlaylist(pl) {
					saved := func() bool { return pp.Playlists.Saved(pp.source, pp.id) }
					widget.RoundHeart(saved, func() string {
						if saved() {
							return l10n.ActionUnsave()
						}
						return l10n.ActionSavePlaylist()
					}, func() { pp.toggleSavePlaylist(pl) })
				}
				if !pp.folder {
					more := widget.IconButton("more", l10n.ActionMore(), 48, nil)
					pp.buttonMenu(more, pp.menu)
				}
			})
		})
	})
}

var playlistTitle = s.Of(theme.Text(34, 900, theme.Wide), s.FixedLineHeight(34*1.1), s.SingleLine(false))

// descriptionLines is how many lines of the description show, so that the
// buttons stay where they are: fewer over tags, and under a long name.
func descriptionLines(pl model.Playlist) int {
	lines := 5
	if len(pl.Tags) > 0 {
		lines = 3
	}
	if len(ui.ShapeText(pl.Name, s.Of(playlistTitle, s.MaxLines(3)), 294).Lines) > 2 {
		lines = max(1, lines-2)
	}
	return lines
}

// description is what the playlist says of itself. Cut short, a click on it
// shows all of it.
func (pp *playlistPage) description() {
	pl := pp.info()
	if pl.Description == "" {
		return
	}
	look := s.Of(theme.Text(14, 500, theme.Body), s.LineHeight(22.0/14), s.SingleLine(false), s.MaxLines(descriptionLines(pl)))
	if !ui.ShapeText(pl.Description, look, 292).Truncated {
		ui.Text(pl.Description).Style(s.MarginTop(16), s.Width(292), look, s.TextColor(theme.White.Alpha(0.75)))
		return
	}
	open := ui.NewSignal(false)
	ui.ButtonBase().Label(l10n.ActionViewFullText()).OnClick(func() { open.Set(true) }).
		Group().Style(s.MarginTop(16), s.Width(292)).Children(func() {
		ui.Text(pl.Description).Style(s.Width(292), look, s.TextColor(theme.White.Alpha(0.75)), s.GroupHover(s.TextColor(theme.White)))
	})
	widget.DialogCard(open, pl.Name, 480, func() {
		ui.Text(pl.Description).Style(
			theme.Text(14, 500, theme.Body), s.LineHeight(24.0/14), s.SingleLine(false), s.TextColor(theme.Muted),
		)
	})
}

// tags are the kinds of songs in the playlist. A click on one tells how many
// are of it.
func (pp *playlistPage) tags() {
	list := pp.info().Tags
	if len(list) == 0 {
		return
	}
	ui.Row().Style(s.MarginTop(20), s.Width(292), s.Wrap(true), s.Gap(8)).Children(func() {
		for _, t := range list {
			ui.ButtonBase().Label(t.Name).OnClick(func() { pp.Notify(l10n.PlaylistTagCount(t.Name, t.Count)) }).Style(
				s.Height(30), s.PaddingX(12), s.Radius(15), s.Align(s.Center), theme.FadeColors,
				s.Background(s.RGBA(0, 0, 0, 0.2)), s.Hover(s.Background(s.RGBA(0, 0, 0, 0.35))),
			).Children(func() {
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Text(t.Name).Style(theme.Text(13, 700, theme.Semi), s.TextColor(theme.White))
					ui.Text(l10n.Count(t.Count)).Style(theme.Text(12, 600, theme.Body), s.TextColor(theme.White.Alpha(0.6)))
				})
			})
		}
	})
}

func (pp *playlistPage) meta() string {
	pl := pp.info()
	if pl.Owner != "" {
		return pl.Owner
	}
	n := pl.Count
	if n == 0 {
		n = len(pp.detail.Get().Rows)
	}
	return l10n.TrackCountShort(n)
}

func (pp *playlistPage) menu() menu {
	return pp.playlistMenu(ui.Untrack(pp.info), ui.Untrack(pp.meta),
		func() { pp.Playback.PlayInOrder(pp.songs()) },
		func() { pp.Playback.PlayShuffled(pp.songs()) })
}

// tools are the search of the songs and their orders.
func (pp *playlistPage) tools() {
	ui.Row().Style(s.Height(40), s.Align(s.Center), s.Justify(s.SpaceBetween), s.NoShrink(true)).Children(func() {
		field := ui.Row().Group()
		field.Style(
			s.Width(240), s.Height(40), s.PaddingX(16), s.Gap(10), s.Radius(20), s.Align(s.Center),
			s.Background(theme.White.Alpha(0.08)), s.GroupFocusWithin(s.Background(theme.White.Alpha(0.12))), theme.FadeColors,
		).Children(func() {
			widget.Icon("search", 16, theme.Faint)
			ui.TextInputBase(pp.query).Placeholder(l10n.PlaylistSearchHint()).Label(l10n.PlaylistSearchHint()).Style(
				s.Grow(1), s.MinWidth(0), theme.Text(14, 600, theme.Body), theme.Field, s.TextColor(theme.Ink),
			)
			ui.Show(func() bool { return pp.query.Get() != "" }, func() {
				ui.ButtonBase().Label(l10n.ActionClear()).OnClick(func() { pp.query.Set("") }).Group().Children(func() {
					ui.Icon(assets.Icon("close", 16)).Style(
						s.Size(16), s.TextColor(theme.Faint), s.GroupHover(s.TextColor(theme.Ink)), theme.FadeColors,
					)
				})
			})
		})
		widget.TextTabs(func() []widget.TextTab {
			turned := func(order int) bool { return pp.order.Get() == order && pp.descending.Get() }
			return []widget.TextTab{
				{Label: l10n.SortDefault()},
				alphaTab(l10n.SortTitleAZ(), l10n.SortTitleZA(), turned(playlistByTitle)),
				alphaTab(l10n.SortAlbumAZ(), l10n.SortAlbumZA(), turned(playlistByAlbum)),
			}
		}, pp.order.Get, func(i int) {
			if i != playlistOwnOrder && i == pp.order.Peek() {
				pp.descending.Set(!pp.descending.Peek())
				return
			}
			pp.order.Set(i)
			pp.descending.Set(false)
		})
	})
}

// columns name what the rows show.
func (pp *playlistPage) columns() {
	head := func(text string, width float32) {
		t := ui.Text(text).Style(theme.Text(12, 700, theme.Body), s.TextColor(theme.Faint))
		if width > 0 {
			t.Style(s.Width(width), s.NoShrink(true))
		}
	}
	ui.Row().Style(s.MarginTop(20), s.PaddingX(12), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		head("#", 32)
		head(l10n.PlaylistColTitle(), 336)
		head(l10n.PlaylistColAlbum(), 240)
		head(l10n.PlaylistColAdded(), 0)
		ui.Box().Style(s.Grow(1))
		widget.Icon("clock", 16, theme.Faint)
	})
	ui.Box().Style(s.MarginTop(7), s.Height(1), s.Background(theme.Line), s.NoShrink(true))
}

// canReorder reports whether the songs can be dragged to other places: only
// in the source's order, all of them shown, of a playlist the user may change.
func (pp *playlistPage) canReorder() bool {
	return !pp.folder && pp.ownPlaylist(pp.info()) && pp.Playlists.Can(pp.source, playlists.OpMove) &&
		pp.order.Get() == playlistOwnOrder && strings.TrimSpace(pp.query.Get()) == ""
}

func (pp *playlistPage) tracks() {
	entries := ui.NewMemoFunc(func() []playlistEntry { return playlistEntries(pp.detail.Get().Rows) }, nil)
	shown := ui.NewMemoFunc(func() []playlistEntry {
		return orderPlaylist(entries.Get(), pp.query.Get(), pp.order.Get(), pp.descending.Get())
	}, nil)
	ui.Box().Style(s.Grow(1), s.MinHeight(0), s.MarginX(-8)).Children(func() {
		ui.Show(func() bool { return len(shown.Get()) == 0 }, func() {
			ui.Text(func() string {
				if q := pp.query.Get(); q != "" {
					return l10n.PlaylistNoMatch(q)
				}
				return l10n.PlaylistEmpty()
			}).Style(s.Padding(51, 0, 0, 28), theme.Text(14, 600, theme.Body), s.TextColor(theme.Faint))
		}, func() {
			type key struct {
				reorder bool
				order   int
				desc    bool
			}
			ui.DynamicOn(func() key { return key{pp.canReorder(), pp.order.Get(), pp.descending.Get()} }, func(k key) {
				pp.trackList(shown, k.reorder)
			})
		})
	})
}

func (pp *playlistPage) trackList(shown *ui.Memo[[]playlistEntry], reorder bool) {
	dir := "asc"
	if ui.Untrack(pp.descending.Get) {
		dir = "desc"
	}
	scroll := pp.scrolls.at("detail/playlist/" + pp.source + "/" + pp.id + "/sort/" + strconv.Itoa(ui.Untrack(pp.order.Get)) + "/" + dir)
	opening := ui.Untrack(scroll.Y) <= 0
	ui.Current().Post(func() { opening = false })
	// The rows end with room under them, in which they scroll, as the padding
	// of Flutter's list: a list makes rows only within its own padding.
	tail := playlistEntry{place: -1}
	rows := func() []playlistEntry { return append(slices.Clip(shown.Get()), tail) }
	list := ui.List(rows, func(e playlistEntry) string { return e.key }, func(e playlistEntry, at ui.ListRow) {
		if e.place < 0 {
			ui.Box().Style(s.Height(200))
			return
		}
		if opening {
			widget.ComeIn(at.Element(), time.Duration(min(ui.Untrack(at.Index), 20))*20*time.Millisecond)
		}
		pp.track(e, at.Index, reorder)
	}).EstimatedRowHeight(playlistRow + playlistRowGap).Header(func(e playlistEntry) bool { return e.place < 0 }).
		Label(l10n.TabPlaylists()).OnActivate(pp.play)
	if reorder {
		list.MoveAnimation(theme.Curve(220*time.Millisecond, theme.EaseOutCubic)).Reorder(func(rows []int, to int) {
			if len(rows) != 1 {
				return
			}
			n := len(ui.Untrack(shown.Get))
			from := rows[0]
			if from >= n {
				return // the room at the end
			}
			to = min(to, n)
			if to > from {
				to-- // the place it ends at, once taken out
			}
			pp.Playlists.Move(pp.source, pp.id, from, to, func(err error) {
				if err != nil {
					pp.Notify(l10n.Why(err, l10n.MovePlaylistFail()))
				}
			})
		})
	}
	list.TrackScroll(scroll).Scrollbars(false)
	list.Style(s.Size(s.Fill), s.PaddingTop(11))
	trackFade(scroll)
}

// play plays the playlist from a song, or pauses or goes on with it.
func (pp *playlistPage) play(e playlistEntry) {
	if e.row.Track.Unavailable {
		return
	}
	if c := pp.Playback.Current().Peek(); c != nil && c.Key() == e.row.Track.Key() {
		pp.Playback.Toggle()
		return
	}
	pp.Playback.Play(pp.songs(), e.place)
}

// track is a row of a song of the playlist.
func (pp *playlistPage) track(e playlistEntry, index func() int, reorder bool) {
	t := e.row.Track
	current := func() bool {
		c := pp.Playback.Current().Get()
		return c != nil && c.Key() == t.Key()
	}
	play := func() { pp.play(e) }
	if t.Unavailable {
		play = nil
	}
	liked := func() bool { return pp.Likes.Has(t.Key()) }
	ui.Box().Style(s.PaddingBottom(playlistRowGap)).Children(func() {
		row := ui.Row().Group().Label(widget.RatingLabel(t.Title, t.ContentRating))
		held := pp.contextMenu(row, func() menu { return pp.playlistTrackMenu(ui.Untrack(pp.info), t) })
		row.Style(
			s.Height(playlistRow), s.PaddingX(20), s.Radius(12), s.Align(s.Center), theme.FadeColors,
			s.Background(theme.Clear(theme.Surface)), s.Hover(s.Background(theme.Surface)), s.When(held, s.Background(theme.Surface)), s.When(current, s.Background(theme.Surface)),
		).Children(func() {
			ui.DynamicOn(index, func(i int) { rowIndex(pp.Playback, i+1, 32, s.Start, theme.Faint, current, held, play) })
			widget.Cover(pp.Artwork, t.Cover, 40, 6)
			ui.Column().Style(s.MarginLeft(12), s.Width(272), s.NoShrink(true), s.Gap(5), s.Align(s.Start)).Children(func() {
				widget.RatedTitle(t.Title, t.ContentRating,
					theme.Text(15, 700, theme.Body), s.MaxWidth(272), s.TextColor(theme.Ink), s.When(t.Unavailable, s.TextColor(theme.Faint)), s.When(current, s.TextColor(theme.Accent)),
				)
				widget.Links(pp.links.Artists(t), theme.Muted, theme.Ink, theme.Text(12, 500, theme.Body), s.MaxWidth(272))
			})
			ui.Box().Style(s.MarginLeft(12), s.Width(228), s.NoShrink(true)).Children(func() {
				widget.Links(pp.links.Album(t), theme.Muted, theme.Ink, theme.Text(13, 500, theme.Body))
			})
			added := ""
			if !e.row.Added.IsZero() {
				added = l10n.Date(e.row.Added, time.Now())
			}
			ui.Text(added).Style(s.MarginLeft(12), s.Grow(1), s.MinWidth(0), theme.Text(13, 500, theme.Body), s.TextColor(theme.Faint))
			if t.FromPlugin() {
				ui.Box().Style(
					s.MarginRight(8), s.Opacity(0), s.GroupHover(s.Opacity(1)), s.When(func() bool { return held() || liked() }, s.Opacity(1)),
				).Children(func() {
					widget.HeartButton(liked, func() { pp.Likes.Toggle(t.Key()) }, 16, 28, theme.Faint, theme.Ink)
				})
			}
			ui.Text(songLength(t)).Style(theme.Text(13, 600, theme.Body), theme.Digits, s.TextColor(theme.Faint))
			if reorder {
				dragGrip(held)
			}
		})
	})
}

// dragGrip is the six dots at the end of a row that can be dragged.
func dragGrip(held func() bool) {
	ui.Column().Style(
		s.MarginLeft(8), s.Width(20), s.Height(32), s.Gap(4), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorGrab),
		theme.FadeOpacity, s.Opacity(0.45), s.GroupHover(s.Opacity(1)), s.When(held, s.Opacity(1)),
	).Children(func() {
		for range 3 {
			ui.Row().Style(s.Gap(4)).Children(func() {
				for range 2 {
					ui.Box().Style(s.Size(3), s.Radius(1.5), s.Background(theme.Faint))
				}
			})
		}
	})
}
