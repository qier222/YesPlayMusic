package shell

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/lyrics"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

const (
	segmentHeight = 64
	segmentRadius = 22
)

var (
	segmentShadow = s.BoxShadow{
		Y: 12, Blur: 38, Spread: -8, // the blur is as soft as one of 32 in the design
		Color: s.RGBA(0, 0, 0, 0.63),
	}

	// segment is the box of a part of the player bar.
	segment = s.Of(
		s.Height(segmentHeight), s.Radius(segmentRadius), s.NoShrink(true),
		s.Background(theme.Floating), s.Shadow(segmentShadow),
	)
)

// fadeHeight is how far up the page fades under the bar, as far as where a
// page scrolled to its end ends.
const fadeHeight = 110

// The fades of what ends in the ground's color and, in Coverflow, in black.
var groundFade, blackFade = bottomFade(theme.Ground), bottomFade(s.RGB(0, 0, 0))

// bottomFade lets the page, which ends in c, fade out under the bar.
func bottomFade(c s.Color) s.Attr {
	return ui.GradientFill(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
		{Color: theme.Clear(c)},
		{Color: c.Alpha(0.9), At: 0.45},
		{Color: c, At: 1},
	}})
}

// songMenu gives target the menu of a song.
type songMenu = func(target ui.Element, song func() *model.Track) (held func() bool)

// hasBar reports whether playerBar shows.
func hasBar(app App) bool { return app.Playback.Current().Get() != nil || full(app.Navigation) }

// playerBar floats over the bottom of the page while there is a song. In
// Coverflow it begins with a way back, which stays without a song.
func playerBar(app App, menu songMenu) {
	pb := app.Playback
	empty := func() bool { return pb.Current().Get() == nil }
	ui.Show(func() bool { return hasBar(app) }, func() {
		ui.Box().PassThrough(true).Style(
			s.Position(s.Absolute), s.Right(0), s.Bottom(0), s.Height(260),
			s.Left(func() float32 {
				if full(app.Navigation) {
					return 0
				}
				return railWidth
			}),
		).Children(func() {
			ui.Box().PassThrough(true).Style(
				s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0), s.Height(fadeHeight),
				s.Dynamic(func() s.Attr {
					if full(app.Navigation) {
						return blackFade
					}
					return groundFade
				}),
			)
			ui.Row().PassThrough(true).Style(
				s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(16),
				s.Justify(s.Center), s.Align(s.End), s.Gap(6),
			).Children(func() {
				ui.Show(func() bool { return full(app.Navigation) }, func() {
					widget.Segment(button, 24, app.Navigation.Back, func() widget.SegmentState {
						return widget.SegmentState{Icon: "chevron-down", Label: l10n.ActionCollapse(), Color: theme.Ink}
					})
				})
				ui.Show(func() bool { return !empty() }, func() {
					nowSegment(app, menu)
					progressSegment(pb, app.Lyrics, func() bool { return app.Settings != nil && app.Settings.On(settings.MiniLyric) })
					shuffleSegment(pb)
					controlsSegment(pb)
					repeatSegment(pb)
					volumeSegment(pb)
					fullScreenSegment(app)
					queueSegment(app.Navigation)
				})
			})
		})
	})
}

// nowSegment shows the current song, and opens Now Playing.
func nowSegment(app App, menu songMenu) {
	text := func(of func(*model.Track) string) func() string {
		return func() string {
			if t := app.Playback.Current().Get(); t != nil {
				return of(t)
			}
			return ""
		}
	}
	liked := func() bool {
		t := app.Playback.Current().Get()
		return t != nil && app.Likes.Has(t.Key())
	}
	toggle := func() {
		if t := app.Playback.Current().Peek(); t != nil {
			app.Likes.Toggle(t.Key())
		}
	}
	// The heart is beside the button that opens Now Playing, not in it: a
	// button in a button is not one of its own to assistive technology.
	// What opens Now Playing is told over the middle of the whole segment.
	row := ui.Row().Group().Tooltip(l10n.OpenNowPlaying()).TooltipPlacement(widget.BarTipPlace)
	menu(row, app.Playback.Current().Get)
	row.Style(
		segment, s.Width(264), s.PaddingRight(16), s.Align(s.Center),
		s.Hover(s.Background(theme.Hover)), theme.FadeColors,
	).Children(func() {
		nowButton(app, text)
		widget.BarTip(widget.HeartButton(liked, toggle, 20, 32, theme.Muted, theme.Ink), func() string { return widget.HeartLabel(liked()) })
	})
}

func nowButton(app App, text func(of func(*model.Track) string) func() string) {
	ui.ButtonBase().Label(l10n.OpenNowPlaying()).
		OnClick(func() { app.Navigation.OpenNowPlaying(navigation.Lyrics) }).Style(
		s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Padding(8), s.Gap(12), s.Align(s.Center),
	).Children(func() {
		ui.Box().Style(s.Size(48), s.NoShrink(true), s.Radius(14), s.Overflow(s.Clip)).Children(func() {
			cover := func() string { return text(func(t *model.Track) string { return t.Cover })() }
			ui.DynamicOn(cover, func(path string) {
				ui.Box().Style(
					s.Position(s.Absolute), s.Left(0), s.Top(0),
					ui.Animate(&ui.Transition{Opacity: true, Animation: theme.Curve(300*time.Millisecond, ui.Linear)}),
					s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
				).Children(func() { widget.Cover(app.Artwork, path, 48, 14) })
			})
			ui.Row().Style(
				s.Size(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Background(s.RGBA(0, 0, 0, 0.6)),
				s.Opacity(0), s.GroupHover(s.Opacity(1)), theme.FadeOpacity,
			).Children(func() {
				widget.Icon("chevron-up", 24, theme.White).Style(
					s.Y(7), s.GroupHover(s.Y(0)),
					ui.Animate(&ui.Transition{Pose: true, Animation: theme.Curve(200*time.Millisecond, ui.Linear)}),
				)
			})
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
			ui.Text(text(func(t *model.Track) string { return t.Title })).
				Style(theme.Text(15, 700, theme.Body), s.TextColor(theme.Ink))
			ui.Text(text((*model.Track).ArtistNames)).
				Style(theme.Text(13, 500, theme.Body), s.TextColor(theme.Muted))
		})
	})
}

// progressSegment shows how far the song is, and the line of the lyrics being
// sung, always or only while the pointer is over it.
func progressSegment(pb *playback.Playback, words *lyrics.Lyrics, always func() bool) {
	b := widget.NewProgress(pb, widget.ProgressLook{
		Box:       s.Of(segment, s.Width(300)),
		Radius:    segmentRadius,
		LineInset: 12,
		Played:    s.RGBA(255, 255, 255, 0.18),
		Ahead:     s.RGBA(255, 255, 255, 0.08),
		Pointer:   theme.Ink,
		Tip:       s.Of(s.Background(theme.Tip), s.Shadow(s.BoxShadow{Y: 6, Blur: 19.5, Color: s.RGBA(0, 0, 0, 0.4)})),
	})
	active := ui.NewMemo(func() int { return lyrics.At(words.Lines().Get(), pb.Position().Get()).Active() })
	line := func() string {
		if i, lines := active.Get(), words.Lines().Get(); i >= 0 && i < len(lines) {
			return lines[i].Text
		}
		return ""
	}
	sung := ui.NewMemo(func() bool { return (always() || b.Touched()) && line() != "" })

	ease := theme.Curve(260*time.Millisecond, theme.EaseOutCubic)
	text := s.Of(theme.Text(12, 600, theme.Body), theme.Digits)
	b.View(func() {
		ui.Text(line).Style(
			s.Position(s.Absolute), s.Left(18), s.Right(18), s.Top(13),
			theme.Text(14, 600, theme.Body), s.TextColor(theme.Ink),
			s.Opacity(0), s.Y(7), s.When(sung, s.Opacity(1), s.Y(0)),
			ui.Animate(&ui.Transition{Opacity: true, Pose: true, Animation: ease}),
		)
		// The times make room for the line above them.
		ui.Row().Style(
			s.Size(s.Fill), s.PaddingX(18), s.Align(s.Center), s.Justify(s.SpaceBetween),
			s.When(sung, s.Y(11)), ui.Animate(&ui.Transition{Pose: true, Animation: ease}),
		).Children(func() {
			ui.Text(b.Elapsed).Style(
				text, s.TextColor(theme.Ink), s.When(sung, s.TextColor(theme.Muted)),
				ui.Animate(&ui.Transition{Colors: true, Animation: ease}),
			)
			ui.Text(b.Total).Style(text, s.TextColor(theme.Muted))
		})
	})
}

// button is a part of the player bar that is a button, or of the same kind as
// one.
var button = widget.SegmentLook{
	Width: 52, Height: segmentHeight, Radius: segmentRadius,
	Box: s.Shadow(segmentShadow), Rest: theme.Floating, Hover: theme.Hover, DotTop: 46,
}

// controlsSegment holds the buttons that go through the queue.
func controlsSegment(pb *playback.Playback) {
	look := button
	look.Box, look.Rest, look.DotTop = s.Of(), theme.Clear(theme.Hover), 0
	fixed := func(icon, label string) func() widget.SegmentState {
		return func() widget.SegmentState { return widget.SegmentState{Icon: icon, Label: label, Color: theme.Ink} }
	}
	ui.Row().Style(segment, s.Width(3*look.Width)).Children(func() {
		widget.Segment(look, 24, pb.Previous, fixed("previous", l10n.ActionPrevious()))
		widget.Segment(look, 28, pb.Toggle, func() widget.SegmentState { return widget.PlayState(pb, theme.Ink) })
		widget.Segment(look, 24, pb.Next, fixed("next", l10n.ActionNext()))
	})
}

func shuffleSegment(pb *playback.Playback) {
	widget.Segment(button, 24, pb.ToggleShuffle, func() widget.SegmentState {
		return widget.ShuffleState(pb, theme.Accent, theme.Muted)
	})
}

func repeatSegment(pb *playback.Playback) {
	widget.Segment(button, 24, pb.CycleRepeat, func() widget.SegmentState {
		return widget.RepeatState(pb, theme.Accent, theme.Muted)
	})
}

// fullScreenSegment enters the full-screen player, as NetEase Cloud Music's
// button of the player bar does; once there, it leaves full screen.
func fullScreenSegment(app App) {
	widget.Segment(button, 24, func() {
		if app.fullScreen() {
			app.toggleFullScreen()
			return
		}
		app.Navigation.OpenNowPlaying(navigation.Lyrics)
		app.toggleFullScreen()
	}, func() widget.SegmentState {
		if app.fullScreen() {
			return widget.SegmentState{Icon: "fullscreen-exit", Label: l10n.ActionExitFullScreen(), Color: theme.Ink}
		}
		return widget.SegmentState{Icon: "fullscreen", Label: l10n.ActionFullScreen(), Color: theme.Ink}
	})
}

func queueSegment(nav *navigation.Navigation) {
	widget.Segment(button, 24, func() { nav.OpenNowPlaying(navigation.Queue) }, func() widget.SegmentState {
		return widget.SegmentState{Icon: "queue", Label: l10n.Queue(), Color: theme.Ink}
	})
}

func volumeSegment(pb *playback.Playback) {
	widget.Volume(pb, widget.VolumeLook{
		Width: 52, Height: segmentHeight, Radius: segmentRadius,
		Box:  s.Of(s.Background(theme.Floating), s.Shadow(segmentShadow)),
		Fill: s.RGBA(255, 255, 255, 0.18),
		Icon: theme.Ink, IconFilled: theme.Ink,
		Number: func(_, dragged bool) s.Color {
			if dragged {
				return theme.Muted
			}
			return s.Hex("#C4C4CC")
		},
	})
}
