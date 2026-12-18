package shell

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
)

// toastTime is how long a message shows.
const toastTime = 1800 * time.Millisecond

// message is what a toast says. Two of the same text are not the same message.
type message struct {
	number int // from 1 on, 0 for none
	text   string
}

// toaster shows one message at a time.
type toaster struct {
	c     *ui.Context
	shown *ui.Signal[message]
	last  int
}

func newToaster() *toaster {
	return &toaster{c: ui.Current(), shown: ui.NewSignal(message{})}
}

// Show tells something for a while, in place of what it told before.
func (t *toaster) Show(text string) {
	t.last++
	m := message{t.last, text}
	t.shown.Set(m)
	t.c.After(toastTime, func() {
		if t.shown.Peek() == m {
			t.shown.Set(message{})
		}
	})
}

// tellFailures shows a message for each song that cannot be played.
func (t *toaster) tellFailures(pb *playback.Playback) {
	ui.Watch(func() int { return pb.Failed().Get().Count }, func(count, _ int) {
		if count > 0 {
			switch f := pb.Failed().Peek(); {
			case f.Gone:
				t.Show(l10n.LocalFileMovedOrDeleted())
			default:
				t.Show(l10n.Why(f.Err, l10n.CannotPlay(f.Track.Title)))
			}
		}
	})
}

// view shows the messages, 12 over the player bar, or low in the window
// while bar says there is none.
func (t *toaster) view(nav *navigation.Navigation, bar func() bool) {
	ui.Row().IgnoreInput(true).Style(
		s.Position(s.Absolute), s.Right(0), s.Justify(s.Center),
		s.Dynamic(func() s.Attr {
			if nav.NowPlaying().Get() {
				return s.Of(s.Left(0), s.Bottom(116))
			}
			if !bar() {
				return s.Of(s.Left(railWidth), s.Bottom(32))
			}
			// Coverflow has no rail. Without a song its bar is the way back
			// alone, in the middle, so messages stay over it there too, where
			// Flutter's, 32 from the bottom, cover it.
			if full(nav) {
				return s.Of(s.Left(0), s.Bottom(92))
			}
			return s.Of(s.Left(railWidth), s.Bottom(92))
		}),
	).Children(func() {
		ui.DynamicOn(t.shown.Get, func(m message) {
			if m.number == 0 {
				return
			}
			ui.Row().Role(ui.RoleAlert).Style(
				s.Height(36), s.MaxWidth(560), s.PaddingX(18), s.Radius(18), s.Align(s.Center), s.Background(theme.Tip),
				s.Shadow(s.BoxShadow{Y: 6, Blur: 19.5, Color: s.RGBA(0, 0, 0, 0.4)}),
				ui.Animate(&ui.Transition{
					Opacity: true, Pose: true, Animation: theme.Curve(200*time.Millisecond, ui.Linear),
				}),
				s.Enter(s.Opacity(0), s.Y(18)), s.Exit(s.Opacity(0), s.Y(18)),
			).Children(func() {
				ui.Text(m.text).Style(theme.Text(13, 700, theme.Body), s.TextColor(theme.Ink))
			})
		})
	})
}
