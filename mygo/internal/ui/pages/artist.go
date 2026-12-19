package pages

import (
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/library"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/assets"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

const (
	hotShown     = 5   // hot tracks shown until all are asked for
	discsPerPage = 6   // album cards in the width of the page
	discGap      = 20  // between album cards
	discText     = 67  // the room under a cover, for the name and the year
	stickyAfter  = 200 // scrolled past the name, the header sticks
)

// artist is the page of an artist of the library: their songs and the
// albums with them. The library knows no picture of an artist, nor singles
// and EPs apart from albums, so there is no picture and one tab.
func (p *Pages) artist(id string) {
	work, ok := p.Library.Work(id)
	if !ok {
		notFound(p, l10n.ArtistNotFound())
		return
	}
	p.artistView(id, work, nil)
}

func (p *Pages) artistView(id string, work library.ArtistWork, similar []*model.Artist) {
	a := work.Artist
	scroll := p.scrolls.at("detail/artist/" + a.Source + "/" + id + "/page")
	sticky := ui.NewMemo(func() bool { return scroll.Y() > stickyAfter })
	hot := playback.Songs{Tracks: work.Songs, Origin: model.Origin{Kind: model.FromLibrary, Name: l10n.HotTracksOf(a.Name)}}
	play := func() {
		if len(hot.Tracks) > 0 {
			p.Playback.PlayInOrder(hot)
		}
	}

	ui.Box().Style(s.Size(s.Fill), s.MinHeight(0)).Children(func() {
		view := ui.ScrollView().TrackScroll(scroll).Scrollbars(false)
		p.touchpad.overPage(view, scroll)
		view.Style(s.Size(s.Fill)).Children(func() {
			ui.Column().Style(s.Padding(20, 40, 140), s.Align(s.Stretch), s.Width(s.Fill)).Children(func() {
				widget.BackButton(p.Navigation.Back).Style(s.AlignSelf(s.Start))
				head := ui.Row().Style(s.MarginTop(32), s.Align(s.Center))
				head.Children(func() {
					avatar(p, artistPicture(a), 148)
					ui.Column().Style(s.MarginLeft(32), s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(4)).Children(func() {
						ui.Text(l10n.TabArtists()).Style(theme.Text(13, 700, theme.Semi), s.TextColor(theme.Muted))
						ui.Text(a.Name).Style(theme.Text(60, 900, theme.Wide), s.TextColor(theme.Ink), s.Translate(-2, 0))
					})
					widget.TallPlayPill(play)
					p.followButton(a, widget.TallSoftPill)
				})
				widget.ComeIn(head, 0)
				if len(work.Albums) > 0 || len(work.Songs) > 0 {
					top := ui.Row().Style(s.MarginTop(48), s.Align(s.Start))
					top.Children(func() { p.artistTop(work, hot) })
					widget.ComeIn(top, 60*time.Millisecond)
				}
				if len(work.Albums) > 0 {
					p.artistDiscs(id, work.Albums)
				}
				if len(similar) > 0 {
					p.similarArtists(a.Source, similar)
				}
			})
		})
		edgeFade(scroll)
		p.artistSticky(a, sticky, play)
	})
}

// avatar is the round picture of an artist, a plain circle without one.
func avatar(p *Pages, cover string, side float32) {
	if cover != "" {
		widget.Cover(p.Artwork, cover, side, side/2)
		return
	}
	ui.Box().Style(s.Size(side), s.Radius(side/2), s.NoShrink(true), s.Background(theme.Raised))
}

// artistSticky is the bar that stays at the top once the name scrolls away.
func (p *Pages) artistSticky(a *model.Artist, sticky *ui.Memo[bool], play func()) {
	shown := ui.NewAnimated(float32(0), ui.Animation{})
	ui.Watch(sticky.Get, func(on, _ bool) {
		to := float32(0)
		if on {
			to = 1
		}
		shown.Animate(to, theme.Curve(180*time.Millisecond, theme.EaseOut))
	})
	bar := ui.Row()
	bar.Style(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Height(80), s.PaddingX(40), s.Gap(12),
		s.Align(s.Center), s.Background(theme.Ground), s.BorderWidth(0, 0, 1, 0), s.BorderColor(theme.Line),
		ui.LiveOpacity(shown.Get),
		ui.LivePose(func() s.Transform { return s.Transform{Y: -12 * (1 - shown.Get())} }),
	).Children(func() {
		widget.BackButton(p.Navigation.Back)
		avatar(p, artistPicture(a), 40)
		ui.Text(a.Name).Style(theme.Text(20, 800, theme.Wide), s.TextColor(theme.Ink), s.Grow(1), s.Basis(0), s.MinWidth(0))
		ui.Row().Children(func() {
			widget.PlayPill(play)
			p.followButton(a, widget.SoftPill)
		})
	})
	ui.Effect(func() { bar.IgnoreInput(!sticky.Get()) })
}

// artistTop is the latest release beside the songs of the artist.
func (p *Pages) artistTop(work library.ArtistWork, hot playback.Songs) {
	if len(work.Albums) > 0 {
		ui.Column().Style(s.Width(400), s.NoShrink(true), s.MarginRight(56)).Children(func() {
			sectionTitle(l10n.ArtistLatest(), "", nil)
			p.latestCard(work.Albums[0])
		})
	}
	if len(hot.Tracks) == 0 {
		return
	}
	all := ui.NewSignal(false)
	ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
		var toggle func()
		if len(hot.Tracks) > hotShown {
			toggle = func() { all.Set(!all.Peek()) }
		}
		sectionTitle(l10n.ArtistHotTracks(), "", toggle, func() string {
			if all.Get() {
				return l10n.ActionCollapse()
			}
			return l10n.ActionAll()
		})
		ui.Column().Style(s.MarginTop(14), s.MarginX(-12), s.Translate(-12, 0), s.Gap(4)).Children(func() {
			type row struct {
				t *model.Track
				i int
			}
			rows := func() []row {
				n := len(hot.Tracks)
				if !all.Get() {
					n = min(n, hotShown)
				}
				out := make([]row, n)
				for i := range out {
					out[i] = row{hot.Tracks[i], i}
				}
				return out
			}
			ui.For(rows, func(r row) int { return r.i }, func(r row) { p.hotRow(hot, r.t, r.i) })
		})
	})
}

// sectionTitle is the title over a part of a page, with a button at its end
// when act is set.
func sectionTitle(title, count string, act func(), label ...func() string) {
	ui.Row().Style(s.Height(28), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		ui.Text(title).Style(theme.Text(20, 700, theme.Semi), s.TextColor(theme.Ink))
		if count != "" {
			ui.Text(count).Style(theme.Text(14, 700, theme.Body), s.TextColor(theme.Faint), s.MarginLeft(8))
		}
		ui.Box().Style(s.Grow(1))
		if act == nil {
			return
		}
		text := func() string { return l10n.ActionAll() }
		if len(label) > 0 {
			text = label[0]
		}
		ui.ButtonBase().Label(text).OnClick(act).Group().Children(func() {
			ui.Text(text).Style(
				theme.Text(14, 700, theme.Semi), s.TextColor(theme.Muted), s.GroupHover(s.TextColor(theme.Ink)), theme.FadeColors,
			)
		})
	})
}

// whitePlay is the white round button that plays what it is on.
func whitePlay(side float32, icon int, play func()) ui.Element {
	return ui.ButtonBase().Label(l10n.ActionPlay()).OnClick(play).Group().
		Style(widget.Press(0.94), s.GroupHover(s.Scale(1.08)), s.NoShrink(true)).
		Children(func() {
			ui.Row().Style(s.Size(side), s.Radius(side/2), s.Background(theme.White), s.Align(s.Center), s.Justify(s.Center)).
				Children(func() { widget.Icon("play", icon, theme.Ground) })
		})
}

// albumKind says what kind of release an album is.
func albumKind(a *model.Album) string {
	switch strings.ToLower(a.Kind) {
	case "single":
		return l10n.AlbumKindSingle()
	case "ep":
		return "EP"
	case "compilation":
		return l10n.AlbumKindCompilation()
	}
	return l10n.AlbumKind()
}

// releasedOn is the day an album came out, or the year when that is all that
// is known.
func releasedOn(a *model.Album) string {
	if d, err := time.Parse("2006-01-02", a.Released); err == nil {
		return l10n.DateYearMonthDay(d.Year(), int(d.Month()), d.Day())
	}
	if a.Year > 0 {
		return l10n.Year(a.Year)
	}
	return ""
}

// latestCard is the newest album of the artist on its cover's color.
func (p *Pages) latestCard(a *model.Album) {
	deep := func() s.Color { return colorsOf(p.Palettes.Of(a.Cover)).deep }
	lift := ui.NewAnimated(float32(0), ui.Animation{})
	card := ui.ButtonBase().Label(widget.RatingLabel(a.Name, a.ContentRating)).OnClick(func() {
		p.open(navigation.Route{Page: navigation.Album, ID: a.ID, Source: a.Source})
	}).OnHover(func(on bool) {
		to := float32(0)
		if on {
			to = 1
		}
		lift.Animate(to, theme.Curve(200*time.Millisecond, theme.EaseOut))
	})
	p.contextMenu(card, func() menu { return p.albumMenu(a) })
	card.Style(
		s.MarginTop(16), s.Width(400), s.Height(276), s.Padding(22), s.Radius(28), s.Background(deep),
		s.Direction(s.Vertical), s.Align(s.Stretch),
		s.Shadow(func() s.BoxShadow {
			return s.BoxShadow{Y: 16, Blur: 47, Spread: -10, Color: s.RGBA(0, 0, 0, 0.5*lift.Get())}
		}),
		ui.LivePose(func() s.Transform { return s.Transform{Y: -4 * lift.Get()} }),
	).Children(func() {
		ui.Row().Style(s.Align(s.Start)).Children(func() {
			widget.Cover(p.Artwork, a.Cover, 140, 14)
			ui.Column().Style(s.MarginLeft(22), s.PaddingTop(4)).Children(func() {
				widget.RatedTitle(albumKind(a), a.ContentRating, theme.Text(12, 700, theme.Semi), s.TextColor(theme.White.Alpha(0.65)))
				dim := s.Of(theme.Text(13, 600, theme.Body), s.TextColor(theme.White.Alpha(0.85)))
				ui.Text(releasedOn(a)).Style(dim, s.MarginTop(8))
				if a.Count > 0 {
					ui.Text(l10n.CountTracks(a.Count)).Style(dim, s.MarginTop(4))
				}
			})
		})
		ui.Box().Style(s.Grow(1))
		ui.Row().Style(s.Align(s.End)).Children(func() {
			ui.Text(a.Name).Style(
				theme.Text(26, 900, theme.Wide), s.SingleLine(false), s.MaxLines(2), s.LineHeight(28./26),
				s.TextColor(theme.White), s.Grow(1), s.Basis(0), s.MinWidth(0),
			)
			whitePlay(56, 24, func() { p.playArtistAlbum(a) })
		})
	})
}

// hotRow is a song of the artist, its number large.
func (p *Pages) hotRow(hot playback.Songs, t *model.Track, i int) {
	current := func() bool {
		c := p.Playback.Current().Get()
		return c != nil && c.Key() == t.Key()
	}
	playing := func() bool { return current() && p.Playback.Playing().Get() }
	play := func() {
		if current() {
			p.Playback.Toggle()
			return
		}
		p.Playback.Play(hot, i)
	}
	liked := func() bool { return p.Likes.Has(t.Key()) }
	over := ui.NewSignal(false)
	row := ui.Row().Group().Label(widget.RatingLabel(t.Title, t.ContentRating)).OnHover(over.Set).OnPointer(func(e ui.PointerEvent) {
		if e.Kind == ui.PointerPress && e.Button == 0 && e.Clicks == 2 {
			play()
		}
	})
	held := p.contextMenu(row, func() menu { return p.trackMenu(t) })
	row.Style(
		s.Height(52), s.PaddingLeft(28), s.PaddingRight(16), s.Radius(14), s.Align(s.Center), theme.FadeColors,
		s.Background(theme.Clear(theme.Surface)), s.Hover(s.Background(theme.Surface)), s.When(held, s.Background(theme.Surface)), s.When(current, s.Background(theme.Surface)),
	).Children(func() {
		ui.Text(strconv.Itoa(i+1)).Style(
			theme.Text(26, 900, theme.Wide), s.Width(26), s.TextAlign(s.Center), s.NoShrink(true), theme.FadeColors,
			s.TextColor(theme.Faint), s.GroupHover(s.TextColor(theme.Ink)), s.When(held, s.TextColor(theme.Ink)), s.When(current, s.TextColor(theme.Accent)),
		)
		ui.Box().Style(s.MarginLeft(14), s.NoShrink(true)).Children(func() { widget.Cover(p.Artwork, t.Cover, 40, 6) })
		ui.Column().Style(s.MarginLeft(14), s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(3)).Children(func() {
			widget.RatedTitle(t.Title, t.ContentRating, theme.Text(15, 700, theme.Body), s.TextColor(theme.Ink), s.When(current, s.TextColor(theme.Accent)))
			widget.Links(p.links.Album(t), theme.Muted, theme.Ink, theme.Text(12, 500, theme.Body))
		})
		ui.Show(func() bool { return t.FromPlugin() && (over.Get() || held() || liked()) }, func() {
			widget.HeartButton(liked, func() { p.Likes.Toggle(t.Key()) }, 16, 16, theme.Muted, theme.Ink)
		})
		ui.Show(func() bool { return over.Get() || held() }, func() {
			label := func() string {
				if playing() {
					return l10n.ActionPause()
				}
				return l10n.ActionPlay()
			}
			ui.ButtonBase().Label(label).OnClick(play).Style(s.MarginLeft(14)).Children(func() {
				ui.Icon(func() *ui.SVG {
					if playing() {
						return assets.Icon("pause", 16)
					}
					return assets.Icon("play", 16)
				}).Style(s.Size(16), s.TextColor(theme.Ink))
			})
		})
		ui.Text(songLength(t)).Style(theme.Text(13, 600, theme.Body), theme.Digits, s.TextColor(theme.Faint), s.MarginLeft(14))
	})
	p.contextMenu(row, func() menu { return p.trackMenu(t) })
}

// discGroup is a tab of an artist's discs: albums, or singles and EPs.
type discGroup struct {
	title  string
	albums []*model.Album
}

// discGroups splits the discs as Flutter does; a tab without discs is left out.
func discGroups(albums []*model.Album) []discGroup {
	var full, singles []*model.Album
	for _, a := range albums {
		if a.Kind == "single" || a.Kind == "ep" {
			singles = append(singles, a)
		} else {
			full = append(full, a)
		}
	}
	var out []discGroup
	for _, g := range []discGroup{{l10n.TabAlbums(), full}, {l10n.ArtistSinglesAndEps(), singles}} {
		if len(g.albums) > 0 {
			out = append(out, g)
		}
	}
	return out
}

// artistDiscs are the discs of the artist in tabs, a page of six at a time.
func (p *Pages) artistDiscs(id string, albums []*model.Album) {
	groups := discGroups(albums)
	tab := ui.NewSignal(0)
	scrollOf := func(i int) *ui.ScrollState {
		return p.scrolls.at("detail/artist/" + id + "/discs/" + strconv.Itoa(i))
	}
	var width ui.Reader[ui.Size]
	view := func() float32 { return width.Peek().Width }
	side := func() float32 { return max((laidWidth(width)-discGap*(discsPerPage-1))/discsPerPage, 0) }
	ui.Row().Style(s.MarginTop(36), s.Height(28), s.Align(s.End), s.Gap(28)).Children(func() {
		for i, g := range groups {
			on := func() bool { return tab.Get() == i }
			ui.ButtonBase().Label(g.title).OnClick(func() { tab.Set(i) }).Group().Children(func() {
				ui.Row().Style(s.Align(s.Baseline), s.Gap(6)).Children(func() {
					ui.Text(g.title).Style(theme.Text(20, 700, theme.Semi), s.TextColor(theme.Faint),
						s.GroupHover(s.TextColor(theme.Muted)), s.When(on, s.TextColor(theme.Ink)), theme.FadeColors)
					ui.Text(strconv.Itoa(len(g.albums))).Style(theme.Text(13, 700, theme.Body), s.TextColor(theme.Faint),
						s.When(on, s.TextColor(theme.Muted)), theme.FadeColors)
				})
			})
		}
		ui.Box().Style(s.Grow(1))
		ui.Dynamic(func() {
			if i := tab.Get(); len(groups[i].albums) > discsPerPage {
				// The title's row, 28 high, holds them, as in Flutter.
				ui.Box().Style(s.MarginRight(2)).Children(func() { discPager(scrollOf(i), 28, 8, 1, view) })
			}
		})
	})
	strip := ui.Box()
	width = strip.Size()
	strip.Style(s.MarginTop(16), s.Width(s.Fill)).Children(func() {
		ui.Dynamic(func() {
			i := tab.Get()
			row := ui.Row().TrackScroll(scrollOf(i)).Scrollbars(false)
			p.touchpad.overRow(row, scrollOf(i))
			row.Style(
				s.Width(s.Fill), s.Height(func() float32 { return side() + discText }), s.Overflow(s.ScrollX), s.Gap(discGap), s.Align(s.Start),
			).Children(func() {
				for i, a := range groups[i].albums {
					card := ui.Column()
					card.Style(s.Width(side), s.NoShrink(true))
					card.Children(func() { p.discCard(a, side) })
					widget.ComeIn(card, time.Duration(min(i, discsPerPage))*30*time.Millisecond)
				}
			})
			fadeSidesBy(scrollOf(i), func() float32 { return 24 }, func(beyond float32) float32 { return min(max(beyond/24, 0), 1) })
		})
	})
}

// discPager pages the albums a width at a time.
func discPager(scroll *ui.ScrollState, side, gap, dim float32, view func() float32) {
	step := func(dir float32) {
		w := view()
		to := min(max(scroll.X()+dir*(w+discGap), 0), scroll.MaxX())
		scroll.ScrollTo(to, scroll.Y(), theme.Curve(420*time.Millisecond, theme.EaseOut))
	}
	ui.Row().Style(s.Gap(gap)).Children(func() {
		widget.IconButtonUnless(func() bool { return scroll.X() <= 0 }, dim, "chevron-left", l10n.ActionPrevPage(), side, func() { step(-1) })
		widget.IconButtonUnless(func() bool { return scroll.X() >= scroll.MaxX()-1 }, dim, "chevron-right", l10n.ActionNextPage(), side, func() { step(1) })
	})
}

// discCard is an album in the row of an artist's albums.
func (p *Pages) discCard(a *model.Album, side func() float32) {
	card := ui.ButtonBase().Label(widget.RatingLabel(a.Name, a.ContentRating)).OnClick(func() {
		p.open(navigation.Route{Page: navigation.Album, ID: a.ID, Source: a.Source})
	}).Group()
	held := p.contextMenu(card, func() menu { return p.albumMenu(a) })
	card.Style(s.Direction(s.Vertical), s.Align(s.Stretch)).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.AspectRatio(1), s.Radius(14), s.Overflow(s.Clip)).Children(func() {
			ui.Box().Style(s.Size(s.Fill), ui.Animate(&ui.Transition{Pose: true, Animation: theme.Curve(400*time.Millisecond, theme.EaseOut)}),
				s.GroupHover(s.Scale(1.05)), s.When(held, s.Scale(1.05))).Children(func() {
				widget.Card(p.Artwork, a.Cover, side, func() float32 { return 0 })
			})
			ui.Box().Style(
				s.Position(s.Absolute), s.Right(12), s.Bottom(12), s.Opacity(0), s.GroupHover(s.Opacity(1)), s.When(held, s.Opacity(1)),
				// It comes up a fifth of itself.
				s.Y(8.8), s.GroupHover(s.Y(0)), s.When(held, s.Y(0)),
				ui.Animate(&ui.Transition{Pose: true, Opacity: true, Animation: theme.Curve(180*time.Millisecond, ui.Linear)}),
			).Children(func() {
				whitePlay(44, 20, func() { p.playArtistAlbum(a) })
			})
		})
		ui.Box().Style(s.MarginTop(10)).Children(func() {
			widget.RatedTitle(a.Name, a.ContentRating, theme.Text(14, 700, theme.Semi), s.TextColor(theme.Ink))
		})
		year := ""
		if a.Year > 0 {
			year = strconv.Itoa(a.Year)
		}
		ui.Text(year).Style(theme.Text(12, 600, theme.Body), s.TextColor(theme.Faint), s.MarginTop(6))
	})
}

// followButton follows an artist of a source that lets the user, as in
// Flutter: it shows the change at once and takes it back if the source fails.
func (p *Pages) followButton(a *model.Artist, pill func(icon, label string, click func())) {
	if !p.canFollow(a) {
		return
	}
	following := p.marks.sure(artistKey(a), a.Following)
	ui.Box().Style(s.MarginLeft(10)).Children(func() {
		ui.Dynamic(func() {
			icon, label := "plus", l10n.ActionFollow()
			if following.Get() {
				icon, label = "check", l10n.ActionFollowing()
			}
			pill(icon, label, func() {
				p.toggleFollow(a, func(on bool, err error) {
					if err != nil && on {
						p.Notify(l10n.Why(err, l10n.ArtistFollowFailed()))
					} else if err != nil {
						p.Notify(l10n.Why(err, l10n.ArtistUnfollowFailed()))
					}
				})
				if following.Peek() {
					p.Notify(l10n.ArtistFollowed(a.Name))
				} else {
					p.Notify(l10n.ArtistUnfollowed())
				}
			})
		})
	})
}

// similarArtists is a row of up to eight artists like this one, as a source
// tells them.
func (p *Pages) similarArtists(source string, similar []*model.Artist) {
	ui.Column().Style(s.MarginTop(40), s.Gap(12)).Children(func() {
		sectionTitle(l10n.ArtistSimilar(), "", nil)
		ui.Row().Style(s.Justify(s.SpaceBetween)).Children(func() {
			for _, r := range similar[:min(8, len(similar))] {
				b := ui.ButtonBase().Label(r.Name)
				if r.ID != "" {
					b.OnClick(func() { p.open(navigation.Route{Page: navigation.Artist, ID: r.ID, Source: source}) })
				}
				held := p.contextMenu(b, func() menu {
					return p.remoteArtistMenu(&model.Artist{Source: source, ID: r.ID, Name: r.Name, Cover: artistPicture(r)}, false)
				})
				b.Group().Style(s.Width(128), widget.Press(0.97)).Children(func() {
					ui.Column().Style(s.Align(s.Center), s.Gap(10), s.Width(s.Fill)).Children(func() {
						ui.Box().Style(s.Size(128), s.Radius(64), s.Overflow(s.Clip), s.GroupHover(s.Scale(1.05)), s.When(held, s.Scale(1.05)), coverGrow).Children(func() {
							widget.Cover(p.Artwork, artistPicture(r), 128, 64)
						})
						ui.Text(r.Name).Style(theme.Text(13, 700, theme.Semi), s.TextColor(theme.Ink), s.MaxLines(1))
					})
				})
			}
		})
	})
}
