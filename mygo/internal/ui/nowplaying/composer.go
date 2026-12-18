package nowplaying

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// commentLimit is the most characters a comment may have.
const commentLimit = 1000

// draft is a comment being written: on the song, or a reply to a comment.
type draft struct {
	track   *model.Track
	feed    *feed
	replyTo *model.Comment
}

// compose opens the composer over the whole window.
func (n *Page) compose(t *model.Track, f *feed, replyTo *model.Comment) {
	if n.drafting != nil {
		n.drafting.Set(&draft{t, f, replyTo})
	}
}

// composer is where a comment is written, while one is.
func (n *Page) composer() {
	ui.DynamicOn(n.drafting.Get, func(d *draft) {
		if d != nil {
			n.writing(d)
		}
	})
}

func (n *Page) writing(d *draft) {
	text := ui.NewSignal("")
	sending := ui.NewSignal(false)
	shut := func() { n.drafting.Set(nil) }
	ready := func() bool { return strings.TrimSpace(text.Get()) != "" && !sending.Get() }
	r, t := d.replyTo, d.track
	send := func() {
		if !ui.Untrack(ready) {
			return
		}
		sending.Set(true)
		replyTo := ""
		if r != nil {
			replyTo = r.ID
		}
		n.Content.PostComment(t, strings.TrimSpace(text.Peek()), replyTo, func(c *model.Comment, err error) {
			if err != nil {
				n.notify(l10n.Why(err, l10n.CommentPostFailed()))
				sending.Set(false)
				return
			}
			d.feed.total.Set(d.feed.total.Peek() + 1)
			if c != nil {
				d.feed.items.Set(append([]*shownComment{shown(c)}, d.feed.items.Peek()...))
			}
			if r == nil {
				n.notify(l10n.CommentPosted())
			} else {
				n.notify(l10n.CommentReplyPosted())
			}
			shut()
		})
	}
	var field *ui.TextAreaElement
	ui.Box().OnShortcut(0, ui.KeyEscape, shut).OnClick(func() { field.Focus() }).Style(
		style.Position(style.Absolute), style.Left(0), style.Right(0), style.Top(0), style.Bottom(0),
		style.Background(style.Hex("#0B0B0DF2")),
		ui.Animate(&ui.Transition{Opacity: true, Animation: theme.Curve(200*time.Millisecond, theme.EaseOutCubic)}),
		style.Enter(style.Opacity(0)), style.Exit(style.Opacity(0)),
	).Children(func() {
		ui.Box().DragWindow().Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Top(0), style.Height(72))
		ui.Column().Style(
			style.Position(style.Absolute), style.Left(120), style.Right(120), style.Top(152), style.Bottom(168),
		).Children(func() {
			ui.Row().Style(style.Align(style.Center), style.Width(style.Fill)).Children(func() {
				if r == nil {
					widget.Cover(n.Artwork, t.Cover, 56, 8)
				} else {
					avatarSized(n, r, 56)
				}
				ui.Column().Style(style.MarginLeft(16), style.Grow(1), style.MinWidth(0)).Children(func() {
					head, name := l10n.CommentWriteTo(), t.Title
					if r != nil {
						head, name = l10n.CommentReply(), r.UserName
					}
					ui.Text(head).Style(theme.Text(13, 600, theme.Body), style.TextColor(white(0.6)))
					ui.Text(name).Style(style.MarginTop(4), theme.Text(22, 700, theme.Wide), style.TextColor(theme.White))
				})
			})
			if r != nil {
				ui.Row().Style(style.MarginTop(20), style.MaxWidth(900), style.Align(style.Stretch)).Children(func() {
					ui.Box().Style(style.Width(2), style.Radius(1), style.Background(white(0.2)), style.NoShrink(true))
					quoteText(r.UserName, r.Text, 15)
				})
			}
			hint := l10n.CommentPlaceholder()
			if r != nil {
				hint = l10n.CommentReplyPlaceholder(r.UserName)
			}
			field = ui.TextAreaBase(text).Placeholder(hint).MaxLength(commentLimit).OnSubmit(send)
			field.Label(hint).AutoFocus().Scrollbars(false).Style(
				style.MarginTop(40), style.Width(style.Fill), style.MaxWidth(900), style.Grow(1), style.MinHeight(0),
				theme.Text(30, 700, theme.Body), style.LineHeight(1.5), style.TextColor(theme.White),
				style.PlaceholderColor(white(0.3)), style.CaretColor(theme.Accent), style.CaretWidth(3),
			)
		})
		ui.Row().Style(
			style.Position(style.Absolute), style.Left(120), style.Right(120), style.Bottom(168), style.Height(48), style.Align(style.Center), style.Gap(8),
		).Children(func() {
			ui.Dynamic(func() {
				ui.Text(l10n.CommentLength(utf8.RuneCountInString(text.Get()), commentLimit)).Style(style.Grow(1), theme.Text(13, 600, theme.Body), style.TextColor(white(0.6)))
			})
			widget.Btn(l10n.ActionCancel(), "", widget.BtnL, widget.Secondary, nil, false, shut)
			ui.Dynamic(func() {
				label := l10n.CommentPost()
				switch {
				case sending.Get():
					label = l10n.CommentPosting()
				case r != nil:
					label = l10n.CommentReply()
				}
				widget.Btn(label, "", widget.BtnL, widget.Primary, ready, false, send)
			})
		})
	})
}

func (n *Page) notify(text string) {
	if n.Notify != nil {
		n.Notify(text)
	}
}
