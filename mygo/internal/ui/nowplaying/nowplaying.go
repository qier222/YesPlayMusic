// Package nowplaying is the page about the current song, which rises over the
// others: its cover, its lyrics, what plays next and the controls.
package nowplaying

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/artwork"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/likes"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/lyrics"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/online"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

const (
	margin    = 40  // at the left, and around the controls
	leftWidth = 780 // of the column with the lyrics
	barRoom   = 110 // what the controls take at the bottom
	titleRoom = 80  // the window moves by what is above
	bodyTop   = 232 // where the lyrics begin, under the song's name
	queueTop  = 228
	barBottom = 32
	tabsTop   = 32
	infoTop   = 108
	openTime  = 560 * time.Millisecond
	closeTime = 250 * time.Millisecond
	toneTime  = 1200 * time.Millisecond

	// One part of the column fades out, and the next in when that is nearly
	// done.
	switchTime  = 156 * time.Millisecond
	switchDelay = 104 * time.Millisecond

	// In full screen, the tabs and the bar hide once the pointer has rested
	// this long.
	controlsRest = 3 * time.Second
	controlsFade = 240 * time.Millisecond
)

// Page is what Now Playing shows and controls.
type Page struct {
	Navigation *navigation.Navigation
	Playback   *playback.Playback
	Artwork    *artwork.Artwork
	Tone       *artwork.Tone
	Lyrics     *lyrics.Lyrics
	Likes      *likes.Likes
	Settings   *settings.Live
	Notify     func(text string) // tells what a menu did
	// Content is what online sources tell of the song: comments and songs
	// like it. It may be nil.
	Content *online.Content
	// SongMenu gives target the menu of a song.
	SongMenu func(target ui.Element, song func() *model.Track) (held func() bool)
	// SongMenuItems fills the More menu with the actions of its song.
	SongMenuItems func(*ui.MenuParts, *model.Track)
	// FullScreen tells whether the window is in full screen; nil in tests
	// that need none.
	FullScreen *ui.Signal[bool]
	// ToggleFullScreen requests a native window transition.
	ToggleFullScreen func()

	drafting *ui.Signal[*draft] // the comment being written, if one is
	// feeds are the comments read, and feedKeys in which order they were
	// shown.
	feeds    map[[3]string]*feed
	feedKeys [][3]string
}

// View makes the page, which comes up while Now Playing is open. covers is
// whether it hides all that is under it.
func (n *Page) View() (covers ui.Reader[bool]) {
	open := n.Navigation.NowPlaying()
	up := ui.NewAnimated(0, ui.Animation{})
	ui.Watch(open.Get, func(open, _ bool) {
		if open {
			up.Animate(1, theme.Curve(openTime, theme.Springy(0.04)))
		} else {
			up.Animate(0, theme.Curve(closeTime, theme.EaseInCubicBack))
		}
	})
	here := ui.NewMemo(func() bool { return open.Get() || up.Get() > 0 })
	// Only generate blurred backdrops while Now Playing is on screen and the
	// setting is enabled; keeping it active through the slide-down avoids a flash.
	ui.Watch(func() bool {
		return here.Get() && n.Settings != nil && n.Settings.On(settings.DynamicBackdrop)
	}, func(on, _ bool) {
		n.Tone.SetWantBackdrop(on)
	})
	// On its way down it is already closed: the page under it takes the clicks
	// and the scrolls, and another click where the one that closed it was
	// takes it back up.
	closing := ui.NewMemo(func() bool { return !open.Get() && up.Get() > 0 })
	ui.Show(here.Get, func() { n.page(up, closing.Get) })
	ui.Show(closing.Get, func() {
		ui.Box().AccessHidden(true).OnClick(func() { n.Navigation.OpenNowPlaying(n.Navigation.Tab().Peek()) }).Style(
			s.Position(s.Absolute), s.Left(margin), s.Bottom(barBottom), s.Width(button.Width), s.Height(barHeight),
		)
	})
	return ui.NewMemo(func() bool { return up.Settled() && up.Get() >= 1 })
}

func (n *Page) page(up *ui.Animated, closing func() bool) {
	n.drafting = ui.NewSignal[*draft](nil)
	ui.Shortcut(0, ui.KeyEscape, n.Navigation.CloseNowPlaying)
	ctl := newControls(n.FullScreen)
	color := func() s.Color { c := n.Tone.Color().Get(); return s.RGB(c.R, c.G, c.B) }
	// Escape is the panel's own key, with the focus in it, so that it comes
	// before the tip under the pointer, which the window's Escape closes first.
	ui.Box().IgnoreInput(closing).Label(l10n.NowPlaying()).TabStop(false).FocusRing(false).AutoFocus(ui.FocusOptions{PreventScroll: true}).
		OnShortcut(0, ui.KeyEscape, n.Navigation.CloseNowPlaying).
		OnPointerMove(func(float32, float32) { ctl.wake() }).Style(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0), s.Overflow(s.Clip),
		s.Background(color), ui.Animate(&ui.Transition{Colors: true, Animation: theme.Curve(toneTime, theme.EaseInOut)}),
		ui.LivePose(func() s.Transform { return s.Transform{YPercent: 100 * (1 - up.Get())} }),
	).Children(func() {
		// Tab keeps to the composer while it is over the rest.
		writing := func() bool { return n.drafting.Get() != nil }
		dynamic := func() bool { return n.Settings != nil && n.Settings.On(settings.DynamicBackdrop) }
		winSize := ui.Current().Size()
		ui.Box().IgnoreInput(writing).AccessHidden(writing).Style(s.Size(s.Fill)).Children(func() {
			ui.Show(dynamic, func() {
				ctx := ui.Current()
				hidden := ctx.WindowHidden()
				spin := ui.NewAnimated(0, ui.Animation{})
				shouldSpin := func() bool {
					return n.Playback.Playing().Get() && n.Tone.Backdrop().Get() != nil && !hidden.Get() && !ctx.Preferences().ReduceMotion
				}
				startSpin := func() {
					spin.Animate(spin.Peek()+360, ui.Animation{Duration: 120 * time.Second, Ease: ui.Linear})
				}
				ui.Watch(shouldSpin, func(active, prev bool) {
					if active {
						startSpin()
					} else if prev {
						if n.Tone.Backdrop().Peek() == nil || hidden.Peek() || ctx.Preferences().ReduceMotion {
							spin.Stop()
						} else {
							// Coast gently to a halt when pausing: EaseOutCubic has initial slope
							// 3*delta/duration, so 0.8° over 800ms matches the 3°/s cruise speed.
							spin.Animate(spin.Peek()+0.8, theme.Curve(800*time.Millisecond, theme.EaseOutCubic))
						}
					}
				})
				ui.Watch(spin.Settled, func(settled, _ bool) {
					if settled && n.Playback.Playing().Peek() && n.Tone.Backdrop().Peek() != nil && !hidden.Peek() && !ctx.Preferences().ReduceMotion {
						startSpin()
					}
				})
				ui.DynamicOn(n.Tone.Backdrop().Get, func(bmp *ui.Bitmap) {
					if bmp == nil {
						return
					}
					ui.Image(func() ui.ImageSource { return bmp }).Fit(ui.Cover).Style(
						s.Position(s.Absolute),
						s.Dynamic(func() s.Attr {
							sz := winSize.Get()
							// Pivot at the upper-right golden ratio (0.618 W, 0.382 H) near the cover,
							// so color waves sweep naturally across the lyrics on the left.
							cx := sz.Width * 0.618
							cy := sz.Height * 0.382
							// Inscribed circle radius >= distance to farthest corner (0, H) guarantees
							// 100% coverage at every angle on 16:9, 21:9, 32:9, or portrait windows.
							farR := math.Hypot(float64(max(cx, sz.Width-cx)), float64(max(cy, sz.Height-cy)))
							side := float32(farR*2.0) * 1.04
							return s.Of(
								s.Left(cx-side/2),
								s.Top(cy-side/2),
								s.Size(side),
							)
						}),
						ui.LivePose(ui.AnimatedPose{Rotate: spin}),
						ui.Animate(&ui.Transition{
							Opacity:      true,
							Animation:    theme.Curve(toneTime, theme.EaseInOut),
							ExitDuration: toneTime,
							ExitEase:     theme.EaseInOut,
						}),
						s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
					)
				})
				// Static dark scrim keeps lyrics and top chrome legible when a blurred
				// cover backdrop is shown, fading in sync without darkening plainTone.
				ui.Show(func() bool { return n.Tone.Backdrop().Get() != nil }, func() {
					ui.Box().PassThrough(true).Style(
						s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
						s.Background(s.RGBA(6, 6, 12, 0.22)),
						ui.Animate(&ui.Transition{
							Opacity:      true,
							Animation:    theme.Curve(toneTime, theme.EaseInOut),
							ExitDuration: toneTime,
							ExitEase:     theme.EaseInOut,
						}),
						s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
					)
				})
			})
			n.deck()
			ui.Box().DragWindow().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Height(titleRoom))
			ui.Box().PassThrough(true).Style(
				s.Position(s.Absolute), s.Left(margin), s.Top(0), s.Bottom(barRoom), s.Width(leftWidth),
			).Children(n.column)
			n.tabs(ctl)
			n.bar(ctl)
		})
		n.composer()
	})
}

// part is what fills the column at the left.
type part struct {
	kind partKind
	song string // of partSong, partComments and partSimilar, which change with it
}

type partKind int

const (
	partLyrics partKind = iota
	partQueue
	partSong // the song alone, large, for want of lyrics
	partComments
	partSimilar
)

func (n *Page) column() {
	shows := ui.NewMemo(func() part {
		song := ""
		if t := n.Playback.Current().Get(); t != nil {
			song = t.Key()
		}
		switch tab := n.Navigation.Tab().Get(); {
		case tab == navigation.Comments && n.can("comments"):
			return part{partComments, song}
		case tab == navigation.Similar && n.can("similar"):
			return part{partSimilar, song}
		case tab != navigation.Lyrics:
			return part{kind: partQueue}
		case len(n.Lyrics.Lines().Get()) == 0 && !n.Lyrics.Loading().Get():
			return part{partSong, song}
		}
		return part{kind: partLyrics}
	})
	large := func() bool { return shows.Get().kind == partSong }
	// Faded out, it is not read out either.
	ui.Box().IgnoreInput(large).AccessHidden(large).Style(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(infoTop),
		s.When(large, s.Opacity(0)),
		ui.Animate(&ui.Transition{Opacity: true, Animation: theme.Curve(200*time.Millisecond, ui.Linear)}),
	).Children(n.song)
	ui.DynamicOn(shows.Get, func(p part) {
		ui.Box().PassThrough(true).Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
			ui.Animate(&ui.Transition{
				Opacity:      true,
				Animation:    ui.Animation{Duration: switchTime, Ease: theme.EaseOutCubic, Delay: switchDelay},
				ExitDuration: switchTime, ExitEase: theme.EaseInCubic, ExitDelay: -1,
			}),
			s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
		).Children(func() {
			switch p.kind {
			case partLyrics:
				n.lyrics()
			case partQueue:
				n.queue()
			case partSong:
				n.largeSong()
			case partComments:
				n.comments()
			case partSimilar:
				n.similar()
			}
		})
	})
}

// tabs choose what the column shows.
func (n *Page) tabs(c *controls) {
	ui.Row().PassThrough(true).IgnoreInput(c.gone).AccessHidden(c.gone).Style(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(tabsTop), s.Justify(s.Center), s.Gap(8),
		ui.LiveOpacity(func() float32 { return 1 - c.hidden.Get() }),
	).Children(func() {
		n.tab(l10n.NowPlaying(), navigation.Lyrics)
		ui.Show(func() bool { return n.can("comments") }, func() { n.tab(l10n.NpComments(), navigation.Comments) })
		n.tab(l10n.Queue(), navigation.Queue)
		ui.Show(func() bool { return n.can("similar") }, func() { n.tab(l10n.NpSimilar(), navigation.Similar) })
	})
}

// can reports whether the source of the song playing has op.
func (n *Page) can(op string) bool {
	t := n.Playback.Current().Get()
	return n.Content != nil && t != nil && n.Content.SourceCan(t.Source, op)
}

func (n *Page) tab(label string, tab navigation.Tab) {
	chosen := func() bool {
		at := n.Navigation.Tab().Get()
		if at == navigation.Comments && !n.can("comments") || at == navigation.Similar && !n.can("similar") {
			at = navigation.Queue
		}
		return at == tab
	}
	fade := ui.Animate(&ui.Transition{Colors: true, Animation: theme.Curve(160*time.Millisecond, ui.Linear)})
	ui.ButtonBase().Label(label).OnClick(func() { n.Navigation.OpenNowPlaying(tab) }).Group().
		Style(widget.Press(0.95)).Children(func() {
		ui.Row().Style(
			s.Height(40), s.PaddingX(16), s.Radius(20), s.Align(s.Center), s.Background(white(0.08)),
			s.GroupHover(s.Background(white(0.12))), s.GroupPressed(s.Background(white(0.04))),
			s.When(chosen, s.Background(theme.Ink), s.GroupHover(s.Background(theme.Ink)), s.GroupPressed(s.Background(theme.Ink))), fade,
		).Children(func() {
			ui.Text(label).Style(
				theme.Text(14, 700, theme.Semi), s.TextColor(theme.Ink), s.When(chosen, s.TextColor(theme.Ground)),
			)
		})
	})
}

// controls hides the tabs and the bar of Now Playing when the pointer rests
// in full screen. Windowed, they always show.
type controls struct {
	hidden *ui.Animated // 0 shown, 1 hidden
	full   *ui.Signal[bool]
}

func newControls(full *ui.Signal[bool]) *controls {
	c := &controls{hidden: ui.NewAnimated(0, ui.Animation{}), full: full}
	if full != nil {
		ui.Watch(full.Get, func(on, _ bool) {
			if on {
				c.arm()
			} else {
				c.hidden.Jump(0)
			}
		})
	}
	return c
}

// arm hides the controls once the pointer has rested long enough.
func (c *controls) arm() {
	c.hidden.Animate(1, ui.Animation{Duration: controlsFade, Delay: controlsRest, NonMotion: true})
}

// wake shows them at once and waits for the pointer to rest again.
func (c *controls) wake() {
	if c.full == nil || !c.full.Peek() {
		return
	}
	c.hidden.Jump(0)
	c.arm()
}

// gone is whether they are hidden, or on their way out.
func (c *controls) gone() bool { return c.hidden.Get() > 0 }

// white and black are laid over the color of the cover.
func white(alpha float32) s.Color { return s.RGBA(255, 255, 255, alpha) }
func black(alpha float32) s.Color { return s.RGBA(0, 0, 0, alpha) }
