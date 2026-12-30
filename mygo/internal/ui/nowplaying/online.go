package nowplaying

import (
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

const commentsWidth = 570

// similar are songs like the one playing; a click plays one.
func (n *Page) similar() {
	t := ui.Untrack(n.Playback.Current().Get)
	r := n.Content.Similar(t)
	ui.Column().PassThrough(true).Style(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(queueTop), s.Bottom(0),
	).Children(func() {
		ui.Text(l10n.NpSimilarTo(t.Title)).Style(s.MarginBottom(14), theme.Text(13, 700, theme.Semi), s.TextColor(white(0.6)))
		ui.Dynamic(func() {
			var list []*model.Track
			if v := r.Value().Get(); v != nil {
				for _, x := range *v {
					if !x.Unavailable {
						list = append(list, x)
					}
				}
			}
			if len(list) == 0 {
				text := l10n.NpNoSimilar()
				if r.Loading().Get() {
					text = l10n.StateLoading()
				}
				ui.Text(text).Style(s.MarginTop(12), theme.Text(15, 600, theme.Body), s.TextColor(white(0.5)))
				return
			}
			place := ui.NewScrollState()
			list2 := ui.ScrollView().TrackScroll(place).Scrollbars(false)
			list2.Style(s.Grow(1), s.MinHeight(0), s.Width(leftWidth), s.MarginLeft(-queueInset), s.PaddingBottom(margin)).Children(func() {
				for i, song := range list {
					row := ui.Box()
					row.Children(func() { n.songRow(song, func() { n.Playback.PlayTrack(song) }) })
					widget.ComeIn(row, time.Duration(min(i, 8))*30*time.Millisecond)
				}
			})
			widget.FadeEdges(list2, place, 24)
		})
	})
}

// songRow is a song in a list over the cover's color.
func (n *Page) songRow(t *model.Track, play func()) {
	row := ui.Row().Group().Label(widget.RatingLabel(t.Title, t.ContentRating))
	held := n.SongMenu(row, func() *model.Track { return t })
	row.OnPointer(func(e ui.PointerEvent) {
		if e.Kind == ui.PointerPress && e.Button == 0 && e.Clicks == 2 {
			play()
		}
	}).Style(
		s.Width(s.Fill), s.Height(queueRow), s.PaddingX(queueInset), s.Gap(16), s.Align(s.Center), s.Radius(14),
		s.Background(black(0)), s.Hover(s.Background(black(0.16))), s.When(held, s.Background(black(0.16))), theme.FadeColors,
	).Children(func() {
		ui.Box().Style(s.Size(queueCover), s.NoShrink(true)).Children(func() {
			widget.Cover(n.Artwork, t.Cover, queueCover, 8)
			n.Space.Button(ui.ButtonBase()).Label(l10n.ActionPlay()).OnClick(play).Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Size(queueCover), s.Radius(8), s.Background(black(0.4)),
				s.Opacity(0), s.GroupHover(s.Opacity(1)), s.When(held, s.Opacity(1)), theme.FadeOpacity,
			).Children(func() { widget.Icon("play", 20, theme.White) })
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(5)).Children(func() {
			widget.RatedTitle(t.Title, t.ContentRating, theme.Text(15, 700, theme.Body), s.TextColor(theme.White))
			widget.Links(n.links().Artists(t), white(0.6), theme.White, theme.Text(12, 600, theme.Body))
		})
		ui.Text(l10n.Clock(t.Duration)).Style(theme.Text(13, 600, theme.Body), theme.Digits, s.TextColor(white(0.55)))
	})
}

// feed is the comments on a song in an order, a page at a time.
type feed struct {
	items   *ui.Signal[[]*shownComment]
	total   *ui.Signal[int]
	more    *ui.Signal[bool]
	loading *ui.Signal[bool]
	err     *ui.Signal[error]
}

// shownComment is a comment with what a click on its thumb did to it.
type shownComment struct {
	*model.Comment
	liked *ui.Signal[bool]
	likes *ui.Signal[int]
}

func shown(c *model.Comment) *shownComment {
	return &shownComment{c, ui.NewSignal(c.Liked), ui.NewSignal(c.Likes)}
}

// keptFeeds is how many feeds are remembered, the ones shown last.
const keptFeeds = 12

// feedOf is the comments on t in an order: those read before, if it was
// shown lately, or the first page, which it asks for.
func (n *Page) feedOf(t *model.Track, sort string) *feed {
	key := [3]string{t.Source, t.ID, sort}
	i := slices.Index(n.feedKeys, key)
	if i >= 0 {
		n.feedKeys = append(slices.Delete(n.feedKeys, i, i+1), key)
		return n.feeds[key]
	}
	if len(n.feedKeys) >= keptFeeds {
		delete(n.feeds, n.feedKeys[0])
		n.feedKeys = slices.Delete(n.feedKeys, 0, 1)
	}
	f := &feed{
		items: ui.NewSignalFunc[[]*shownComment](nil, nil), total: ui.NewSignal(0),
		more: ui.NewSignal(true), loading: ui.NewSignal(true), err: ui.NewSignal[error](nil),
	}
	if n.feeds == nil {
		n.feeds = map[[3]string]*feed{}
	}
	n.feeds[key], n.feedKeys = f, append(n.feedKeys, key)
	n.askComments(t, sort, f)
	return f
}

func (n *Page) loadComments(t *model.Track, sort string, f *feed) {
	if f.loading.Peek() || !f.more.Peek() {
		return
	}
	f.loading.Set(true)
	n.askComments(t, sort, f)
}

// askComments asks for the next page of f, which tells already that it loads.
func (n *Page) askComments(t *model.Track, sort string, f *feed) {
	n.Content.Comments(t, sort, len(f.items.Peek()), func(page *model.CommentPage, err error) {
		f.loading.Set(false)
		if err != nil || page == nil {
			f.more.Set(false)
			f.err.Set(err)
			return
		}
		items := slices.Clone(f.items.Peek())
		seen := map[string]bool{}
		for _, c := range items {
			seen[c.ID] = true
		}
		for _, c := range page.Comments {
			if !seen[c.ID] {
				seen[c.ID] = true
				items = append(items, shown(c))
			}
		}
		f.more.Set(page.More && len(page.Comments) > 0)
		f.total.Set(page.Total)
		f.items.Set(items)
	})
}

// comments are what listeners wrote of the song playing, the hot or the
// latest first.
func (n *Page) comments() {
	t := ui.Untrack(n.Playback.Current().Get)
	sort := ui.NewSignal("hot")
	canLike := n.Content.SourceCan(t.Source, "likeComment")
	canPost := n.Content.SourceCan(t.Source, "postComment")
	ui.Column().PassThrough(true).Style(
		s.Position(s.Absolute), s.Left(0), s.Top(queueTop), s.Bottom(0), s.Width(commentsWidth),
	).Children(func() {
		ui.DynamicOn(sort.Get, func(order string) {
			f := n.feedOf(t, order)
			ui.Row().Style(s.Height(32), s.Align(s.Center), s.Gap(16), s.NoShrink(true)).Children(func() {
				for _, o := range []struct{ key, label string }{{"hot", l10n.CommentSortHot()}, {"new", l10n.CommentSortLatest()}} {
					on := o.key == order
					ui.ButtonBase().Label(o.label).AccessSelected(func() bool { return on }).OnClick(func() { sort.Set(o.key) }).Group().Children(func() {
						look := s.Of(s.TextColor(white(0.5)), s.GroupHover(s.TextColor(white(0.75))))
						if on {
							look = s.TextColor(theme.White)
						}
						ui.Text(o.label).Style(theme.Text(14, 700, theme.Body), look, theme.FadeColors)
					})
				}
				ui.Dynamic(func() {
					if n := f.total.Get(); n > 0 {
						ui.Text(l10n.CountCommentsShort(n)).Style(s.Grow(1), s.TextAlign(s.End), theme.Text(13, 500, theme.Body), s.TextColor(white(0.5)))
					} else {
						ui.Box().Style(s.Grow(1))
					}
				})
				if canPost {
					widget.Btn(l10n.CommentWrite(), "edit", widget.BtnS, widget.Secondary, nil, false, func() { n.compose(t, f, nil) })
				}
			})
			ui.Show(func() bool { return len(f.items.Get()) == 0 }, func() {
				ui.Text(func() string {
					switch {
					case f.loading.Get() || f.more.Get():
						return l10n.StateLoading()
					case f.err.Get() != nil:
						return l10n.Why(f.err.Get(), l10n.CommentLoadFailed())
					}
					return l10n.CommentEmpty()
				}).Style(s.MarginTop(36), theme.Text(15, 600, theme.Body), s.TextColor(white(0.5)))
			}, func() {
				place := ui.NewScrollState()
				list := ui.ScrollView().TrackScroll(place).Scrollbars(false)
				laid := list.Size()
				ui.Watch(func() int {
					if laid.Get().Height > 0 && place.MaxY()-place.Y() < 400 {
						return len(f.items.Get())
					}
					return 0
				}, func(near, _ int) {
					if near > 0 {
						n.loadComments(t, order, f)
					}
				})
				list.Style(s.MarginTop(24), s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
					ui.Column().Style(s.PaddingBottom(80)).Children(func() {
						opening, i := true, 0
						ui.Current().Post(func() { opening = false })
						ui.For(f.items.Get, func(c *shownComment) string { return c.ID }, func(c *shownComment) {
							row := ui.Box().Style(s.Width(s.Fill))
							if opening {
								widget.ComeIn(row, time.Duration(min(i, 8))*30*time.Millisecond)
								i++
							}
							row.Children(func() { n.comment(t, c, canLike, func() { n.compose(t, f, c.Comment) }, canPost) })
						})
						ui.Show(f.more.Get, func() {
							ui.Text(l10n.StateLoading()).Style(s.MarginLeft(44), s.MarginTop(4), theme.Text(13, 500, theme.Body), s.TextColor(white(0.45)))
						})
					})
				})
				widget.FadeEdges(list, place, 24)
			})
		})
	})
}

func avatarOf(n *Page, c *model.Comment) { avatarSized(n, c, 32) }

func avatarSized(n *Page, c *model.Comment, side float32) {
	if c.UserIcon != "" {
		widget.Cover(n.Artwork, c.UserIcon, side, side/2)
		return
	}
	first := "?"
	for _, r := range c.UserName {
		first = strings.ToUpper(string(r))
		break
	}
	ui.Row().Style(s.Size(side), s.Radius(side/2), s.NoShrink(true), s.Background(white(0.14)), s.Align(s.Center), s.Justify(s.Center)).
		Children(func() { ui.Text(first).Style(theme.Text(side*0.42, 700, theme.Body), s.TextColor(white(0.85))) })
}

func (n *Page) comment(t *model.Track, c *shownComment, canLike bool, reply func(), canReply bool) {
	liked, likes := c.liked, c.likes
	ui.Row().Style(s.PaddingBottom(28), s.Align(s.Start), s.Width(s.Fill)).Children(func() {
		avatarOf(n, c.Comment)
		ui.Column().Style(s.MarginLeft(12), s.Grow(1), s.MinWidth(0)).Children(func() {
			name := c.UserName
			if name == "" {
				name = l10n.CommentAnonymous()
			}
			ui.Text(name).Style(theme.Text(13, 700, theme.Body), s.TextColor(theme.White))
			ui.Text(c.Text).Style(s.MarginTop(4), theme.Text(14, 500, theme.Body), s.SingleLine(false), s.LineHeight(1.57), s.TextColor(white(0.85)))
			if q := c.ReplyTo; q != nil {
				ui.Row().Style(s.MarginTop(8), s.Align(s.Stretch)).Children(func() {
					ui.Box().Style(s.Width(2), s.Radius(1), s.Background(white(0.2)), s.NoShrink(true))
					quoteText(q.UserName, q.Text, 13)
				})
			}
			ui.Row().Style(s.MarginTop(8), s.Align(s.Center)).Children(func() {
				ui.Text(l10n.CommentTime(c.Time, time.Now())).Style(s.Grow(1), theme.Text(12, 500, theme.Body), s.TextColor(white(0.45)))
				like := func() {
					if !canLike {
						return
					}
					on, before := !liked.Peek(), likes.Peek()
					liked.Set(on)
					likes.Set(max(likes.Peek()+map[bool]int{true: 1, false: -1}[on], 0))
					n.Content.LikeComment(t, c.ID, on, func(err error) {
						if err != nil {
							liked.Set(!on)
							likes.Set(before)
							if n.Notify != nil {
								n.Notify(l10n.Why(err, l10n.CommentLikeFailed()))
							}
						}
					})
				}
				b := ui.ButtonBase().Label(l10n.ActionLike()).OnClick(like).Style(s.Opacity(0.9))
				if canLike {
					b.Style(s.Hover(s.Opacity(1)))
				} else {
					b.TabStop(false).Style(s.Cursor(s.CursorDefault))
				}
				b.Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
						color := func() s.Color {
							if liked.Get() {
								return theme.Accent
							}
							return white(0.55)
						}
						ui.Dynamic(func() { widget.Icon("thumbs-up", 16, color()) })
						ui.Show(func() bool { return likes.Get() > 0 }, func() {
							ui.Dynamic(func() {
								ui.Text(l10n.ShortCount(likes.Get())).Style(theme.Text(12, 600, theme.Body), s.TextColor(color()))
							})
						})
					})
				})
				if canReply {
					ui.ButtonBase().Label(l10n.CommentReply()).OnClick(reply).Style(s.MarginLeft(20)).Group().Children(func() {
						ui.Text(l10n.CommentReply()).Style(theme.Text(12, 600, theme.Body), s.TextColor(white(0.55)), s.GroupHover(s.TextColor(white(0.85))), theme.FadeColors)
					})
				}
			})
		})
	})
}

// quoteText is what a comment replies to: who wrote it, in bold, and what.
func quoteText(name, text string, size float32) {
	ui.RichText(func() {
		if name != "" {
			ui.Text("@" + name + "：").Style(theme.Text(size, 700, theme.Body))
		}
		ui.Text(text)
	}).Style(s.MarginLeft(10), s.Padding(2, 0), theme.Text(size, 500, theme.Body), s.SingleLine(false), s.MaxLines(2), s.LineHeight(1.5), s.TextColor(white(0.6)))
}
