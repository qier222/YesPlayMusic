package shell

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/assets"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

const railWidth = 72

// rail is the column of pages. It has no background, for the page to show
// under it.
func rail(nav *navigation.Navigation, can func(op string) bool, avatar func()) {
	on := ui.NewSelector(ui.Reader[navigation.Page](ui.NewMemo(func() navigation.Page {
		switch p := nav.Route().Get().Page; p {
		case navigation.Album, navigation.Playlist:
			return navigation.Library
		default:
			return p
		}
	})))
	button := func(icon, label string, to navigation.Route) {
		railButton(icon, label, func() bool { return on.Is(to.Page) }, func() { nav.Go(to) })
	}
	ui.Column().DragWindow().Style(
		s.Position(s.Absolute), s.Left(0), s.Top(0), s.Bottom(0), s.Width(railWidth),
		s.Padding(92, 0, 24), s.Align(s.Center),
	).Children(func() {
		ui.Row().Style(
			s.Size(40), s.Radius(14), s.Align(s.Center), s.Justify(s.Center),
			s.Background(theme.Ink), s.MarginBottom(36), s.NoShrink(true),
		).Children(func() {
			ui.Icon(assets.Icon("logo", 24)).Style(s.Size(22), s.TextColor(theme.Ground))
		})
		ui.Show(func() bool { return can("home") }, func() {
			button("home", l10n.NavHome(), navigation.Route{Page: navigation.Home})
			ui.Box().Style(s.Height(8))
		})
		ui.Show(func() bool { return can("browse") }, func() {
			button("compass", l10n.NavDiscover(), navigation.Route{Page: navigation.Discover})
			ui.Box().Style(s.Height(8))
		})
		railButton("library", l10n.NavLibrary(), func() bool { return on.Is(navigation.Library) }, func() { nav.Go(nav.Library()) })
		ui.Box().Style(s.Height(8))
		button("search", l10n.NavSearch(), navigation.Route{Page: navigation.Search})
		ui.Spacer()
		button("gear", l10n.NavSettings(), navigation.Route{Page: navigation.Settings})
		avatar()
	})
}

var railFade = ui.Animate(&ui.Transition{Colors: true, Animation: theme.Curve(160*time.Millisecond, ui.Linear)})

func railButton(icon, label string, active func() bool, click func()) {
	ui.ButtonBase().Label(label).AccessSelected(active).OnClick(click).Group().
		Style(widget.Press(0.92), s.NoShrink(true)).
		Children(func() {
			ui.Row().Style(
				s.Size(48), s.Radius(16), s.Align(s.Center), s.Justify(s.Center), railFade,
				s.Background(theme.Clear(theme.Glass(theme.Surface))), s.TextColor(theme.RailIcon),
				s.GroupHover(s.Background(theme.Glass(theme.Surface)), s.TextColor(theme.RailIconActive)),
				s.When(active,
					s.Background(theme.Glass(theme.Raised)), s.TextColor(theme.RailIconActive),
					s.GroupHover(s.Background(theme.Glass(theme.Raised))),
				),
			).Children(func() { ui.Icon(assets.Icon(icon, 24)).Style(s.Size(24)) })
		})
}
