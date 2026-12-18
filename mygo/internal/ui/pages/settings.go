package pages

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/assets"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// settingsTab is a category of the settings page.
type settingsTab int

const (
	tabGeneral settingsTab = iota
	tabShortcuts
	tabPlugins
	tabMCP
	tabAbout
)

// settings is the settings page: its categories on the left, the chosen one's
// settings on the right.
func (p *Pages) settings() {
	tabs := []struct {
		tab         settingsTab
		icon, label string
	}{
		{tabGeneral, "gear", l10n.SettingsGeneral()},
		{tabShortcuts, "keyboard", l10n.SettingsShortcuts()},
		{tabPlugins, "plugin", l10n.SettingsPlugins()},
		{tabMCP, "mcp", "MCP"},
		{tabAbout, "info", l10n.SettingsAbout()},
	}
	place := p.scrolls.at("settings")
	ui.Box().Style(s.Size(s.Fill)).Children(func() {
		widget.BackButton(p.Navigation.Back).Style(s.Position(s.Absolute), s.Left(40), s.Top(20))
		// Flutter fixes the line to Archivo's height, which text from
		// the fallback fonts sits 8 higher in than in a line of its own; Latin
		// keeps its place.
		title := l10n.NavSettings()
		top := float32(72)
		if theme.InFallback(title) {
			top = 64
		}
		ui.Text(title).Style(
			s.Position(s.Absolute), s.Left(38), s.Top(top), theme.Text(44, 800, theme.Wide), s.TextColor(theme.Ink),
		)
		ui.Column().Style(s.Position(s.Absolute), s.Left(40), s.Top(148), s.Width(200), s.Gap(8)).Children(func() {
			for _, t := range tabs {
				chosen := func() bool { return p.settingsTab.Get() == t.tab }
				ui.ButtonBase().Label(t.label).AccessSelected(chosen).OnClick(func() {
					if p.settingsTab.Peek() != t.tab {
						place.ScrollTo(0, 0)
						p.settingsTab.Set(t.tab)
					}
				}).Group().
					Style(s.Width(s.Fill)).Children(func() {
					ui.Row().Style(
						s.Width(s.Fill), s.Height(40), s.PaddingX(14), s.Gap(10), s.Radius(20), s.Align(s.Center),
						s.Background(theme.Clear(theme.Surface)), s.TextColor(theme.Muted),
						s.GroupHover(s.Background(theme.Surface), s.TextColor(theme.Ink)),
						s.When(chosen, s.Background(theme.Raised), s.TextColor(theme.Ink), s.GroupHover(s.Background(theme.Raised))),
						ui.Animate(&ui.Transition{Colors: true, Animation: theme.Curve(160*time.Millisecond, ui.Linear)}),
					).Children(func() {
						ui.Icon(assets.Icon(t.icon, 20)).Style(s.Size(20), s.NoShrink(true))
						ui.Text(t.label).Style(theme.Text(15, 500, theme.Semi), s.MinWidth(0))
					})
				})
			}
		})
		view := ui.ScrollView().TrackScroll(place).Scrollbars(false).Style(
			s.Position(s.Absolute), s.Left(280), s.Right(0), s.Top(140), s.Bottom(0),
		)
		widget.FadeEdges(view, place, 24)
		view.Children(func() {
			ui.Column().Style(s.Padding(8, 40, 140, 0), s.Width(s.Fill)).Children(func() {
				ui.DynamicOn(p.settingsTab.Get, func(t settingsTab) {
					ui.Column().Style(s.Width(s.Fill), widget.FadeIn(200*time.Millisecond)).Children(func() {
						switch t {
						case tabPlugins:
							p.pluginsTab()
						case tabGeneral:
							p.generalTab()
						case tabShortcuts:
							p.shortcutsTab()
						case tabMCP:
							p.mcpTab()
						case tabAbout:
							p.aboutTab()
						}
					})
				})
			})
		})
		p.pluginDialogViews()
	})
}
