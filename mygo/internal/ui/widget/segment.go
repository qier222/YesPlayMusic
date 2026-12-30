package widget

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/assets"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
)

// BarTipPlace is where the tips of a player bar are: over what they tell of.
var BarTipPlace = ui.Placement{Side: ui.SideTop, Align: s.Center, Offset: 10}

// BarTip names a button of a player bar, and tells its name over it. Only
// the buttons of the bars have tips, as in Flutter.
func BarTip[V ui.StringValue](b ui.Element, label V) ui.Element {
	return b.Label(label).Tooltip(label).TooltipPlacement(BarTipPlace)
}

// PlayerSpace runs this window's Space shortcut, if bound.
type PlayerSpace func(repeated bool)

// Button leaves keyboard and assistive focus to the button. After a pointer
// press, consume plain Space even when unbound: otherwise the button would
// click again on key release.
func (space PlayerSpace) Button(b ui.Element) ui.Element {
	return b.OnKey(func(k ui.KeyEvent) bool {
		if k.Key != ui.KeySpace || k.Mods != 0 || !b.Focused() || b.FocusVisible() {
			return false
		}
		if space != nil {
			space(k.Repeat)
		}
		return true
	})
}

// SegmentLook is how the buttons of a player bar look.
type SegmentLook struct {
	Width, Height, Radius float32
	Box                   s.Attr // its shadow, if any
	Rest, Hover           s.Color
	DotTop                float32 // where the dot of one that is on lies
	// PopOn, if set, makes the icon pop as it changes, as the heart does.
	PopOn func() bool
	Space PlayerSpace
}

// SegmentState is what a button of a player bar shows.
type SegmentState struct {
	Icon, Label string
	Color       s.Color
	On          bool // marked with a dot
}

// Segment is a button of a player bar, its icon of side iconSize.
func Segment(look SegmentLook, iconSize float32, click func(), state func() SegmentState) ui.Element {
	label := func() string { return state().Label }
	color := s.Dynamic(func() s.Attr { return s.TextColor(state().Color) })
	b := BarTip(ui.ButtonBase(), label)
	if click != nil {
		look.Space.Button(b)
	}
	return b.OnClick(click).Style(
		look.Box, s.Width(look.Width), s.Height(look.Height), s.Radius(look.Radius), s.NoShrink(true),
		s.Background(look.Rest), s.Hover(s.Background(look.Hover)), theme.FadeColors,
	).Group().Children(func() {
		icon := func() {
			ui.Icon(func() *ui.SVG { return assets.Icon(state().Icon, 24) }).
				ContentTransition(ui.ContentTransition{Animation: theme.Curve(180*time.Millisecond, ui.Linear)}).
				Style(s.Size(iconSize), color, pressedIcon)
		}
		if look.PopOn != nil {
			ui.Box().Style(HeartPop(look.PopOn)).Children(icon)
		} else {
			icon()
		}
		if look.DotTop > 0 {
			dot(look, func() bool { return state().On }, func() s.Color { return state().Color })
		}
	})
}

// PlayState is for the button that plays and pauses.
func PlayState(pb *playback.Playback, color s.Color) SegmentState {
	if pb.Playing().Get() {
		return SegmentState{Icon: "pause", Label: l10n.ActionPause(), Color: color}
	}
	return SegmentState{Icon: "play", Label: l10n.ActionPlay(), Color: color}
}

// ShuffleState is for the button that shuffles, of one color while it is on
// and another while it is off.
func ShuffleState(pb *playback.Playback, on, off s.Color) SegmentState {
	if pb.Shuffle().Get() {
		return SegmentState{Icon: "shuffle", Label: l10n.ShuffleOn(), Color: on, On: true}
	}
	return SegmentState{Icon: "shuffle", Label: l10n.ActionShuffle(), Color: off}
}

// RepeatState is for the button that changes what repeats.
func RepeatState(pb *playback.Playback, on, off s.Color) SegmentState {
	switch pb.Repeat().Get() {
	case playback.RepeatAll:
		return SegmentState{Icon: "repeat", Label: l10n.RepeatAll(), Color: on, On: true}
	case playback.RepeatOne:
		return SegmentState{Icon: "repeat-one", Label: l10n.RepeatOne(), Color: on, On: true}
	default:
		return SegmentState{Icon: "repeat", Label: l10n.RepeatOff(), Color: off}
	}
}

func dot(look SegmentLook, on func() bool, color func() s.Color) {
	const side = 4
	ui.Box().IgnoreInput(true).Style(
		s.Position(s.Absolute), s.Left((look.Width-side)/2), s.Top(look.DotTop), s.Size(side), s.Radius(side/2),
		s.Background(color), s.Opacity(0), s.Scale(0.01), s.When(on, s.Opacity(1), s.Scale(1)),
		ui.Animate(&ui.Transition{
			Opacity: true, Pose: true, Animation: theme.Curve(260*time.Millisecond, theme.Springy(0.3)),
		}),
	)
}

// pressedIcon shrinks an icon while the button around it is held.
var pressedIcon = s.Of(
	ui.Animate(&ui.Transition{Pose: true, Animation: theme.Curve(pressTime, theme.Springy(0.3))}),
	s.GroupPressed(s.Scale(0.86)),
)
