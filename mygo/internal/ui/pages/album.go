package pages

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// The colors of the text of an album page. The cover's color is under them,
// where a solid gray would clash with it, so they are white with the opacity
// that gives Muted and Faint on black, as in Flutter.
var (
	detailMuted = theme.White.Alpha(161.0 / 255)
	detailFaint = theme.White.Alpha(133.0 / 255)
)

// barInset is the room at the bottom of a page that the player bar covers.
const barInset = 110

// album is the page of an album of the library.
func (p *Pages) album(id string) {
	a := p.Library.Album(id)
	if a == nil {
		notFound(p, l10n.AlbumNotFound())
		return
	}
	p.albumView(a)
}

// remoteAlbum is the page of an album of an online source.
func (p *Pages) remoteAlbum(source, id string) {
	loaded(p, p.Content.Album(source, id), p.albumBones, func(v *model.AlbumPage) {
		a := *v.Album
		// What the source can't play isn't in the list, as in Flutter.
		a.Tracks = slices.DeleteFunc(slices.Clone(v.Tracks), func(t *model.Track) bool { return t.Unavailable })
		if a.ID == "" {
			a.ID, a.Source = id, source
		}
		p.Likes.Check(v.Tracks...)
		p.albumView(&a)
	})
}

func (p *Pages) albumView(a *model.Album) {
	ui.Box().Style(s.Size(s.Fill), s.MinHeight(0)).Children(func() {
		p.coverWash(a.Cover)
		ui.Row().Style(s.Size(s.Fill), s.PaddingX(40), s.Align(s.Start)).Children(func() {
			p.albumSide(a)
			p.albumTracks(a)
		})
	})
}

// washStops fade c into the ground's color as Flutter's gradient does, which
// mixes its colors unpremultiplied: the color turns to the ground's as it
// clears. Mixed premultiplied, as here, more stops make that curve.
func washStops(c s.Color) []ui.GradientStop {
	stops := []ui.GradientStop{{Color: c}}
	const n = 8
	for i := 0; i <= n; i++ {
		t := float32(i) / n
		stops = append(stops, ui.GradientStop{Color: mix(c, theme.Ground, t).Alpha(0.55 * (1 - t)), At: 0.45 + 0.55*t})
	}
	return stops
}

// notFound is the page of what the library no longer has.
func notFound(p *Pages, text string) {
	ui.Column().Style(s.Size(s.Fill), s.Padding(20, 40, 0), s.Align(s.Start)).Children(func() {
		widget.BackButton(p.Navigation.Back)
		ui.Text(text).Style(theme.Text(15, 600, theme.Body), s.TextColor(theme.Faint), s.MarginTop(48))
	})
}

// coverWash is the color of the cover, washing down the top of the page. It
// reaches under the rail and past the page's slide, so that no edge of it
// shows as pages change.
func (p *Pages) coverWash(cover string) {
	deep := func() s.Color { return colorsOf(p.Palettes.Of(cover)).deep }
	ui.Box().IgnoreInput(true).Style(
		s.Position(s.Absolute), s.Left(-96), s.Right(-24), s.Top(0), s.Height(640),
	).Children(func() {
		ui.DynamicOn(deep, func(c s.Color) {
			ui.Box().Style(s.Size(s.Fill), ui.GradientFill(ui.LinearGradient{Angle: 180, Stops: washStops(c)}))
		})
	})
}

func (p *Pages) albumSongs(a *model.Album) playback.Songs {
	return playback.Songs{Tracks: a.Tracks, Origin: model.Origin{Kind: model.FromAlbum, Name: a.Name, Source: a.Source, ID: a.ID}}
}

// albumSide is the column of the cover, the title and the buttons.
func (p *Pages) albumSide(a *model.Album) {
	bottom := func() float32 {
		if p.Playback.Current().Get() != nil {
			return barInset
		}
		return 0
	}
	ui.Column().Style(
		s.Width(400), s.Height(s.Fill), s.NoShrink(true), s.Align(s.Start), s.PaddingBottom(bottom),
	).Children(func() {
		widget.BackButton(p.Navigation.Back).Style(s.MarginTop(20))
		detailCover(p, a.Cover)
		kind := albumKind(a)
		if a.Year > 0 {
			kind += " · " + strconv.Itoa(a.Year)
		}
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.MarginTop(16), s.NoShrink(true)).Children(func() {
			ui.Text(kind).Style(theme.Text(13, 700, theme.Semi), s.TextColor(detailMuted))
			widget.ExplicitBadge(a.ContentRating)
		})
		size := float32(72)
		if len([]rune(a.Name)) > 9 {
			size = 44
		}
		ui.Text(a.Name).Label(widget.RatingLabel(a.Name, a.ContentRating)).Style(
			theme.Text(size, 900, theme.Wide), s.SingleLine(false), s.MaxLines(2), theme.Heading(a.Name, size, 1.05, -3),
			s.Width(s.Fill), s.MarginTop(8), s.NoShrink(true), s.TextColor(theme.Ink),
		)
		p.albumArtist(a)
		ui.Row().Style(s.Gap(10), s.MarginTop(24), s.NoShrink(true)).Children(func() {
			songs := p.albumSongs(a)
			widget.TallPlayPill(func() { p.Playback.PlayInOrder(songs) })
			widget.IconButton("shuffle", l10n.ActionShuffle(), 48, func() { p.Playback.PlayShuffled(songs) })
			saved, toggle := p.albumSaving(a)
			widget.RoundHeart(saved, func() string {
				if saved() {
					return l10n.ActionUnsave()
				}
				return l10n.ActionSaveAlbum()
			}, toggle)
			more := widget.IconButton("more", l10n.ActionMore(), 48, nil)
			p.buttonMenu(more, func() menu { return p.albumMenu(a) })
		})
	})
}

// detailCover is the cover of a detail page, as large as the column lets it
// be up to 400, smaller when the window is low.
func detailCover(p *Pages, cover string) {
	box := ui.Box()
	size := box.Size()
	scale := func() float32 { return size.Get().Width / 400 }
	box.Style(
		s.MarginTop(36), s.Width(s.Fill), s.MaxWidth(400), s.AspectRatio(1), s.Shrink(1), s.MinHeight(0),
		s.Radius(func() float32 { return 20 * scale() }),
		s.Shadow(func() s.BoxShadow {
			k := scale()
			return s.BoxShadow{Y: 24 * k, Blur: 70.5 * k, Spread: -10 * k, Color: s.RGBA(0, 0, 0, 0.67)}
		}),
	).Children(func() {
		widget.Picture(p.Artwork, cover, func() float32 { return 20 * scale() })
	})
	widget.ComeIn(box, 0)
}

// albumArtist is the picture and the name of who the album is by, which go
// to their page.
func (p *Pages) albumArtist(a *model.Album) {
	var cover string
	if work, ok := p.Library.Work(a.ArtistID); ok && a.ArtistID != "" {
		cover = work.Artist.Cover
	}
	name := a.Artist
	if len(a.Artists) > 1 {
		names := make([]string, len(a.Artists))
		for i, x := range a.Artists {
			names[i] = x.Name
		}
		name = strings.Join(names, ", ")
	}
	// An album rarely tells the picture of its artist: their page has it.
	picture := func() string { return cover }
	if a.Source != "" && a.ArtistID != "" && p.Content.SourceCan(a.Source, "artist") {
		page := p.Content.Artist(a.Source, a.ArtistID)
		picture = func() string {
			if v := page.Value().Get(); v != nil && v.Artist != nil {
				return v.Artist.Cover
			}
			return ""
		}
	}
	row := ui.ButtonBase().Label(name).Group()
	if a.ArtistID != "" {
		row.OnClick(func() { p.open(navigation.Route{Page: navigation.Artist, ID: a.ArtistID, Source: a.Source}) })
	} else {
		row.TabStop(false)
	}
	row.Style(s.MarginTop(12), s.NoShrink(true), s.MaxWidth(s.Fill)).Children(func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.DynamicOn(picture, func(cover string) {
				if cover != "" {
					widget.Cover(p.Artwork, cover, 28, 14)
					return
				}
				ui.Row().Style(
					s.Size(28), s.Radius(14), s.NoShrink(true), s.Background(theme.Raised),
					s.Align(s.Center), s.Justify(s.Center),
				).Children(func() { widget.Icon("user", 16, detailFaint) })
			})
			label := ui.Text(name).Style(
				theme.Text(15, 700, theme.Semi), s.SingleLine(false), s.MaxLines(2), s.TextColor(theme.Ink),
				theme.FadeColors, s.MinWidth(0),
			)
			if a.ArtistID != "" {
				label.Style(s.GroupHover(s.TextColor(theme.Accent)))
			}
		})
	})
}

// albumTracks is the header of the tracks and their list, which alone
// scrolls.
func (p *Pages) albumTracks(a *model.Album) {
	var total time.Duration
	for _, t := range a.Tracks {
		total += t.Duration
	}
	minutes := int(math.Round(total.Seconds() / 60))
	scroll := p.scrolls.at("detail/album/" + a.ID + "/tracks")
	opening := ui.Untrack(scroll.Y) <= 0
	ui.Current().Post(func() { opening = false })

	ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill), s.MarginLeft(64), s.PaddingTop(96)).Children(func() {
		ui.Row().Style(s.Height(28), s.Align(s.Center), s.Justify(s.SpaceBetween), s.NoShrink(true)).Children(func() {
			ui.Text(l10n.AlbumTracks()).Style(theme.Text(20, 700, theme.Semi), s.TextColor(theme.Ink))
			ui.Text(l10n.AlbumLength(len(a.Tracks), minutes)).Style(theme.Text(13, 600, theme.Body), s.TextColor(detailFaint))
		})
		ui.Box().Style(s.Height(1), s.Width(s.Fill), s.MarginTop(12), s.Background(theme.Line), s.NoShrink(true))
		ui.Box().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
			type row struct {
				track *model.Track
				i     int // -1 for the footer
			}
			rows := make([]row, 0, len(a.Tracks)+1)
			for i, t := range a.Tracks {
				rows = append(rows, row{t, i})
			}
			rows = append(rows, row{i: -1})
			list := ui.List(func() []row { return rows }, func(r row) int { return r.i }, func(r row, at ui.ListRow) {
				if r.i < 0 {
					albumFooter(a)
					return
				}
				if opening {
					widget.ComeIn(at.Element(), time.Duration(min(r.i, 14))*20*time.Millisecond)
				}
				p.albumTrack(a, r.track, r.i)
			}).EstimatedRowHeight(48).Label(l10n.AlbumTracks())
			list.TrackScroll(scroll).Scrollbars(false)
			list.Style(s.Size(s.Fill), s.PaddingTop(12))
			trackFade(scroll)
		})
	})
}

// trackFade fades the tracks out at the bottom of their list only: they
// start under a line.
func trackFade(scroll *ui.ScrollState) {
	const size = 24
	ui.Box().IgnoreInput(true).Style(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Height(size), s.Bottom(0),
		ui.GradientFill(ui.LinearGradient{From: theme.Ground, To: theme.Clear(theme.Ground), Angle: 0}),
		ui.LiveOpacity(func() float32 {
			return min(max((scroll.MaxY()-scroll.Y())/size, 0), 1)
		}),
	)
}

// albumFooter ends the list with room under it, in which the rows scroll, as
// the padding of Flutter's list: a list makes rows only within its own padding.
func albumFooter(a *model.Album) {
	ui.Box().Style(s.PaddingTop(22), s.PaddingBottom(200)).Children(func() {
		if text := albumFooterText(a); text != "" {
			ui.Text(text).Style(
				theme.Text(12, 500, theme.Body), s.SingleLine(false), s.LineHeight(1.67), s.TextColor(detailFaint),
			)
		}
	})
}

// albumFooterText is the release date, or only the year when that is all
// that is known, and the copyright on the next line.
func albumFooterText(a *model.Album) string {
	var lines []string
	if d, err := time.Parse("2006-01-02", a.Released); err == nil {
		lines = append(lines, l10n.AlbumReleasedOn(l10n.DateYearMonthDay(d.Year(), int(d.Month()), d.Day())))
	} else if a.Year > 0 {
		lines = append(lines, l10n.ReleasedIn(a.Year))
	}
	if a.Copyright != "" {
		lines = append(lines, a.Copyright)
	}
	return strings.Join(lines, "\n")
}

// albumTrack is a row of a track on its album's page.
func (p *Pages) albumTrack(a *model.Album, t *model.Track, i int) {
	current := func() bool {
		c := p.Playback.Current().Get()
		return c != nil && c.Key() == t.Key()
	}
	play := func() {
		if current() {
			p.Playback.Toggle()
			return
		}
		p.Playback.Play(p.albumSongs(a), i)
	}
	liked := func() bool { return p.Likes.Has(t.Key()) }
	ui.Box().Style(s.PaddingBottom(2)).Children(func() {
		over := ui.NewSignal(false)
		row := ui.Row().Group().Label(widget.RatingLabel(t.Title, t.ContentRating)).OnHover(over.Set).OnPointer(func(e ui.PointerEvent) {
			if e.Kind == ui.PointerPress && e.Button == 0 && e.Clicks == 2 {
				play()
			}
		})
		held := p.contextMenu(row, func() menu { return p.trackMenu(t) })
		row.Style(
			s.Height(46), s.PaddingX(10), s.Radius(12), s.Align(s.Center), theme.FadeColors,
			s.Background(theme.Clear(theme.White)), s.Hover(s.Background(theme.White.Alpha(0.05))), s.When(held, s.Background(theme.White.Alpha(0.05))),
			s.When(current, s.Background(theme.White.Alpha(0.08))),
		).Children(func() {
			rowIndex(p.Playback, i+1, 26, s.Center, detailFaint, current, held, play)
			ui.Text(t.Title).Style(
				theme.Text(15, 700, theme.Body), s.TextColor(theme.Ink), s.When(current, s.TextColor(theme.Accent)),
				s.MarginLeft(10), s.Grow(1), s.Basis(0), s.MinWidth(0),
			)
			if t.ContentRating == model.ContentExplicit {
				ui.Box().Style(s.MarginX(8), s.NoShrink(true)).Children(func() { widget.ExplicitBadge(t.ContentRating) })
			}
			// It takes room only while it shows.
			ui.Show(func() bool { return t.FromPlugin() && (over.Get() || held() || liked()) }, func() {
				ui.Box().Style(s.MarginRight(8), s.NoShrink(true)).Children(func() {
					widget.HeartButton(liked, func() { p.Likes.Toggle(t.Key()) }, 16, 28, detailFaint, theme.Ink)
				})
			})
			ui.Text(songLength(t)).Style(theme.Text(13, 600, theme.Body), theme.Digits, s.TextColor(detailFaint))
		})
	})
}

// albumSaving tells whether an album is saved and saves it or takes it out.
// The app keeps the albums saved; a source that saves albums keeps its own,
// and the change goes back when it fails there, as in Flutter.
func (p *Pages) albumSaving(a *model.Album) (saved func() bool, toggle func()) {
	if !p.canSaveAlbum(a) {
		return func() bool { return p.saved.Has(a.ID) }, func() {
			p.saved.Toggle(a.ID)
			if p.saved.Has(a.ID) {
				p.Notify(l10n.AlbumSaved(a.Name))
			} else {
				p.Notify(l10n.AlbumUnsaved())
			}
		}
	}
	return p.marks.sure(albumKey(a), a.Saved).Get, func() { p.toggleSaveAlbum(a) }
}
