package nowplaying

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

const (
	queueRow   = 65
	queueInset = 10 // from the edge of a row to its cover, which lines up with the label
	queueCover = 45
)

// queue is the list of what plays next. A double click plays a song of it,
// and a drag puts it elsewhere.
func (n *Page) queue() {
	next := n.Playback.UpNext()
	ui.Column().PassThrough(true).Style(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(queueTop), s.Bottom(0),
	).Children(func() {
		ui.Text(l10n.UpNext()).Style(s.MarginBottom(14), theme.Text(13, 700, theme.Semi), s.TextColor(white(0.6)))
		ui.Show(func() bool { return len(next.Get()) == 0 }, func() {
			ui.Text(l10n.QueueEmpty()).Style(s.MarginTop(12), theme.Text(15, 600, theme.Body), s.TextColor(white(0.5)))
		}, func() { n.queueList(next) })
	})
}

func (n *Page) queueList(next ui.Reader[[]playback.Entry]) {
	place := ui.NewScrollState()
	opening := true
	ui.Current().Post(func() { opening = false })
	list := ui.List(next.Get, func(e playback.Entry) uint64 { return e.ID }, func(e playback.Entry, at ui.ListRow) {
		if opening {
			widget.ComeIn(at.Element(), time.Duration(min(ui.Untrack(at.Index), 8))*30*time.Millisecond)
		}
		n.queued(e)
	})
	list.RowHeight(queueRow).OnActivate(func(e playback.Entry) { n.Playback.PlayEntry(e.ID) }).
		MoveAnimation(theme.Curve(220*time.Millisecond, theme.EaseOutCubic)).
		Reorder(func(rows []int, to int) {
			entries := next.Peek()
			var before uint64 // the end
			if to < len(entries) {
				before = entries[to].ID
			}
			for _, i := range rows {
				n.Playback.Move(entries[i].ID, before)
			}
		}).
		Label(l10n.Queue()).
		Style(s.Grow(1), s.MinHeight(0), s.Width(leftWidth), s.MarginLeft(-queueInset), s.PaddingBottom(margin))
	list.TrackScroll(place).Scrollbars(false)
	widget.FadeEdges(list.Element, place, 24)
}

func (n *Page) queued(e playback.Entry) {
	t := e.Track
	play := func() { n.Playback.PlayEntry(e.ID) }
	row := ui.Row().Group()
	held := n.SongMenu(row, func() *model.Track { return t })
	row.Style(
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
