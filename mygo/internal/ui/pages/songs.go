package pages

import (
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/artwork"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/assets"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/links"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// songList is the list of songs with the timeline beside it.
type songList struct {
	timeline *ui.Memo[*songTimeline]
	playback *playback.Playback
	artwork  *artwork.Artwork
	scroll   *ui.ScrollState
	play     func(index int)
	links    links.Links
	liked    func(t *model.Track) bool
	like     func(t *model.Track)
	menu     func(row ui.Element, t *model.Track) (held func() bool) // gives a row its menu
}

func (l songList) view() {
	current := ui.NewSelector(ui.Reader[string](ui.NewMemo(func() string {
		if t := l.playback.Current().Get(); t != nil {
			return t.Key()
		}
		return ""
	})))
	// Only the rows that the page opens with come in one after the other.
	// Those that scrolling makes are there at once.
	opening := ui.Untrack(l.scroll.Y) <= 0
	ui.Current().Post(func() { opening = false })

	ui.Box().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
		// The room for the last song to come clear of the player bar is a
		// row: rows under the list's padding would be clipped, and none would
		// slide under the bar.
		rows := ui.NewMemoFunc(func() []songRow { return append(slices.Clip(l.timeline.Get().rows), songRow{end: true}) }, nil)
		list := ui.List(rows.Get, songRow.key, func(r songRow, at ui.ListRow) {
			place := ui.Untrack(at.Index)
			if r.end {
				ui.Box().Style(s.Height(songsBottom))
				return
			}
			if opening {
				widget.ComeIn(at.Element(), time.Duration(min(place, 12))*25*time.Millisecond)
			}
			if r.track == nil {
				monthRow(r, place)
				return
			}
			l.songRow(r, func() bool { return current.Is(r.track.Key()) })
		}).EstimatedRowHeight(songHeight).Label(l10n.TabSongs())
		list.TrackScroll(l.scroll).Scrollbars(false)
		list.Style(
			s.Size(s.Fill), s.PaddingTop(songsTop), s.PaddingLeft(32), s.PaddingRight(122),
		)
		edgeFade(l.scroll)
		yearScrubber(l.timeline, l.scroll)
	})
}

func monthRow(r songRow, place int) {
	text := s.Of(theme.Text(12, 500, theme.Body), s.TextColor(theme.Faint))
	ui.Row().Style(
		s.Height(r.height(place)), s.Padding(0, 8, 17), s.Align(s.End), s.Justify(s.SpaceBetween),
	).Children(func() {
		ui.Text(r.section.title).Style(text)
		ui.Text(l10n.TrackCount(r.count)).Style(text)
	})
}

func (l songList) songRow(r songRow, current func() bool) {
	t := r.track
	play := func() {
		if t.Unavailable {
			return
		}
		if cur := l.playback.Current().Peek(); cur != nil && cur.Key() == t.Key() {
			l.playback.Toggle()
			return
		}
		l.play(r.index)
	}
	detail := theme.Text(13, 500, theme.Body)
	row := ui.Row().Group().Label(widget.RatingLabel(t.Title, t.ContentRating)).OnPointer(func(e ui.PointerEvent) {
		if e.Kind == ui.PointerPress && e.Button == 0 && e.Clicks == 2 {
			play()
		}
	})
	held := func() bool { return false }
	if l.menu != nil {
		held = l.menu(row, t)
	}
	row.Style(
		s.Height(songHeight), s.Radius(14), s.Align(s.Center), theme.FadeColors,
		s.Background(theme.Clear(theme.Surface)), s.Hover(s.Background(theme.Surface)), s.When(held, s.Background(theme.Surface)),
		s.When(current, s.Background(theme.Surface)),
	).Children(func() {
		l.indexCell(r, current, held, play)
		widget.Cover(l.artwork, t.Cover, 40, 8)
		ui.Column().Style(s.Width(456), s.MarginLeft(12), s.Gap(4)).Children(func() {
			widget.RatedTitle(t.Title, t.ContentRating,
				theme.Text(15, 700, theme.Semi), s.TextColor(theme.Ink), s.When(t.Unavailable, s.TextColor(theme.Faint)),
				s.When(current, s.TextColor(theme.Accent)),
			)
			widget.Links(l.links.Artists(t), theme.Muted, theme.Ink, detail)
		})
		ui.Box().Style(s.Width(300), s.NoShrink(true)).Children(func() { widget.Links(l.links.Album(t), theme.Muted, theme.Ink, detail) })
		faint := s.Of(theme.Text(13, 500, theme.Body), s.TextColor(theme.Faint))
		ui.Text(l10n.Date(t.Added, time.Now())).Style(faint, s.Grow(1), s.Basis(0), s.MinWidth(0))
		liked := func() bool { return l.liked(t) }
		if t.FromPlugin() {
			ui.Box().Style(theme.FadeOpacity, s.NoShrink(true), s.Opacity(0), s.GroupHover(s.Opacity(1)), s.When(func() bool { return held() || liked() }, s.Opacity(1))).Children(func() {
				widget.HeartButton(liked, func() { l.like(t) }, 16, 28, theme.Muted, theme.Ink)
			})
		}
		ui.Text(songLength(t)).Style(
			faint, theme.Digits, s.Width(36), s.NoShrink(true), s.TextAlign(s.End), s.Margin(0, 8),
		)
	})
}

// songCover is the cover of a song in a row, a Group: a button that plays it
// while the pointer is over the row. rest shows on it otherwise, or is nil.
func (p *Pages) songCover(t *model.Track, radius float32, shade float32, icon int, current, held func() bool, play func(), rest func()) {
	playing := func() bool { return current() && p.Playback.Playing().Get() }
	over := s.Of(
		s.Position(s.Absolute), s.Insets(0), s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Radius(radius),
		s.Background(s.RGBA(0, 0, 0, shade)),
	)
	ui.Box().Style(s.Size(40), s.NoShrink(true)).Children(func() {
		widget.Cover(p.Artwork, t.Cover, 40, radius)
		if t.Unavailable {
			return
		}
		if rest != nil {
			ui.Show(current, func() {
				ui.Box().IgnoreInput(true).Style(over, s.GroupHover(s.Opacity(0)), s.When(held, s.Opacity(0))).Children(rest)
			})
		}
		ui.ButtonBase().TabStop(false).Label(func() string {
			if playing() {
				return l10n.ActionPause()
			}
			return l10n.ActionPlay()
		}).OnClick(play).Style(over, s.Opacity(0), s.GroupHover(s.Opacity(1)), s.When(held, s.Opacity(1))).Children(func() {
			ui.Icon(func() *ui.SVG {
				if playing() {
					return assets.Icon("pause", icon)
				}
				return assets.Icon("play", icon)
			}).Style(s.Size(float32(icon)), s.TextColor(theme.White))
		})
	})
}

// dimUnavailable fades the row of a song its source can't play.
func dimUnavailable(t *model.Track) s.Attr {
	if t.Unavailable {
		return s.Opacity(0.4)
	}
	return s.Of()
}

func songLength(t *model.Track) string {
	if t.Duration == 0 {
		return ""
	}
	return l10n.Clock(t.Duration)
}

// indexCell is the number of the song, the bars of the current one, or a
// button to play while the pointer is over the row.
func (l songList) indexCell(r songRow, current, held func() bool, play func()) {
	if r.track.Unavailable {
		play = nil
	}
	rowIndex(l.playback, r.index+1, 48, s.Center, theme.Faint, current, held, play)
}

// rowIndex is the number of a song in a list, the bars of the current one,
// or a button to play while the pointer is over its row, a Group. A song
// that can't play, for which play is nil, keeps its number.
func rowIndex(pb *playback.Playback, n int, width float32, at s.Alignment, color s.Color, current, held func() bool, play func()) {
	playing := func() bool { return current() && pb.Playing().Get() }
	if play == nil {
		ui.Row().Style(s.Width(width), s.NoShrink(true), s.Justify(at)).Children(func() {
			ui.Textf("%d", n).Style(theme.Text(13, 600, theme.Body), theme.Digits, s.TextColor(color))
		})
		return
	}
	middle := s.Of(
		s.Position(s.Absolute), s.Insets(0), s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(at),
		theme.FadeOpacity,
	)
	ui.ButtonBase().TabStop(false).Label(func() string {
		if playing() {
			return l10n.ActionPause()
		}
		return l10n.ActionPlay()
	}).OnClick(play).Style(s.Width(width), s.Height(s.Fill), s.NoShrink(true)).Children(func() {
		ui.Box().Style(middle, s.GroupHover(s.Opacity(0)), s.When(held, s.Opacity(0))).Children(func() {
			ui.Show(current, func() {
				widget.PlayingBars(pb.Playing(), pb.Levels)
			}, func() {
				ui.Textf("%d", n).Style(theme.Text(13, 600, theme.Body), theme.Digits, s.TextColor(color))
			})
		})
		ui.Box().Style(middle, s.Opacity(0), s.GroupHover(s.Opacity(1)), s.When(held, s.Opacity(1))).Children(func() {
			ui.Icon(func() *ui.SVG {
				if playing() {
					return assets.Icon("pause", 16)
				}
				return assets.Icon("play", 16)
			}).Style(s.Size(16), s.TextColor(theme.Ink))
		})
	})
}

// edgeFade lets the rows fade out at the top and the bottom of the list,
// unless it ends there.
func edgeFade(scroll *ui.ScrollState) {
	const size = 24
	edge := func(angle float32, at s.Attr, beyond func() float32) {
		ui.Box().IgnoreInput(true).Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Height(size), at,
			ui.GradientFill(ui.LinearGradient{From: theme.Ground, To: theme.Clear(theme.Ground), Angle: angle}),
			ui.LiveOpacity(func() float32 { return min(max(beyond()/size, 0), 1) }),
		)
	}
	edge(180, s.Top(0), scroll.Y)
	edge(0, s.Bottom(0), func() float32 { return scroll.MaxY() - scroll.Y() })
}
