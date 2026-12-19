package nowplaying

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/links"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

func (n *Page) links() links.Links { return links.Links{Navigation: n.Navigation, Content: n.Content} }

// from says where the queue came from, over the song.
func (n *Page) from(gap float32, style s.Attr) {
	ui.DynamicOn(n.Playback.Origin().Get, func(o model.Origin) {
		if parts := n.links().From(o); parts != nil {
			widget.Links(parts, white(0.6), theme.White, style, s.MarginBottom(gap))
		}
	})
}

// song names the current song over the lyrics and the queue.
func (n *Page) song() {
	ui.Column().Style(s.Align(s.Start)).Children(func() {
		n.from(4, theme.Text(13, 700, theme.Semi))
		ui.DynamicOn(n.Playback.Current().Get, func(t *model.Track) {
			if t == nil {
				return
			}
			widget.Links(n.links().Title(t), theme.White, theme.White, theme.Text(22, 900, theme.Wide))
			widget.Links(n.links().Artists(t), white(0.65), theme.White, s.MarginTop(6), theme.Text(13, 600, theme.Body))
		})
		ui.Box().Style(s.MarginTop(22), s.Width(48), s.Height(3), s.Radius(1.5), s.Background(white(0.35)))
	})
}

// largeSong names the current song in large letters, where it has no lyrics.
func (n *Page) largeSong() {
	song := n.Playback.Current().Peek()
	if song == nil {
		return
	}
	ui.Column().Style(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0), s.Justify(s.Center),
		s.PaddingBottom(14), // a little over the middle
	).Children(func() {
		n.largeWords(song)
	})
}

func (n *Page) largeWords(song *model.Track) {
	if ui.Untrack(func() bool { return n.links().From(n.Playback.Origin().Get()) != nil }) {
		fadeIn(0, s.Align(s.Start)).Children(func() { n.from(6, theme.Text(18, 700, theme.Semi)) })
	}
	fadeIn(60*time.Millisecond, s.Of(s.Align(s.Start), s.MarginBottom(14))).Children(func() {
		widget.Links(n.links().Title(song), theme.White, theme.White,
			theme.Text(64, 900, theme.Wide), s.SingleLine(false), s.MaxLines(2), theme.Heading(song.Title, 64, 1.05, 0))
		widget.ExplicitBadge(song.ContentRating)
	})
	fadeIn(120*time.Millisecond, s.Align(s.Start)).Children(func() {
		widget.Links(n.links().Artists(song), white(0.75), theme.White, theme.Text(24, 700, theme.Semi))
	})
}

// fadeIn is a box whose content comes up as it appears, after a delay.
func fadeIn(delay time.Duration, style s.Attr) ui.Element {
	box := ui.Column().Style(style)
	widget.ComeIn(box, delay)
	return box
}
