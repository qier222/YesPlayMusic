package pages

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/plugins"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/assets"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

var switcherFade = ui.Animate(&ui.Transition{Colors: true, Animation: theme.Curve(160*time.Millisecond, ui.Linear)})

// sourceChoices are the music sources to choose from: local music first.
func (p *Pages) sourceChoices() []plugins.SourceChoice {
	return append([]plugins.SourceChoice{{ID: "local", Name: l10n.SourceLocal()}}, p.Plugins.Sources()...)
}

// sourceLine is the small line under a source's name, and its color.
func (p *Pages) sourceLine(id string) (string, s.Color) {
	if id == "local" {
		switch {
		case p.Library.Scanning().Get():
			if n := p.Library.Scanned().Get(); n > 0 {
				return l10n.SourceScanningCount(n), theme.Faint
			}
			return l10n.SourceScanning(), theme.Faint
		case len(p.Library.Folders().Get()) == 0:
			return l10n.SourceNoFolders(), theme.Faint
		}
		return l10n.CountAlbums(len(p.Library.Albums())), theme.Faint
	}
	for _, c := range p.Plugins.Cards() {
		if c.ID != id || c.Kind != plugins.Running {
			continue
		}
		switch a := p.Plugins.Account(id); {
		case c.MissingSetting != "":
			return l10n.PluginNeedSetting(c.MissingSetting), warnColor
		case a != nil:
			return l10n.PluginSignedInAs(a.Name), theme.Faint
		case c.CanSignIn:
			return l10n.StateNotSignedIn(), theme.Faint
		}
		return c.Author, theme.Faint
	}
	return "", theme.Faint
}

// SourceAvatar is the avatar at the bottom of the rail: who is signed in to
// the music source, or its icon. It opens the menu of sources.
func (p *Pages) SourceAvatar() {
	open := ui.NewSignal(false)
	b := ui.ButtonBase().Label(l10n.SourceMusicSource()).Group().
		OnClick(func() { open.Set(!open.Peek()) }).
		OnPointer(func(e ui.PointerEvent) {
			if e.Kind == ui.PointerPress && e.Button == 1 {
				open.Set(true)
			}
		})
	b.Style(widget.Press(0.92), s.NoShrink(true), s.MarginTop(12)).Children(func() {
		ui.Box().Style(s.Size(40)).Children(func() {
			ui.Dynamic(func() {
				p.Plugins.Watch()
				id := p.Plugins.Chosen()
				var c plugins.SourceChoice
				for _, x := range p.sourceChoices() {
					if x.ID == id {
						c = x
					}
				}
				if c.ID == "" {
					c = plugins.SourceChoice{ID: "local", Name: l10n.SourceLocal()}
				}
				img := ""
				if a := p.Plugins.Account(c.ID); a != nil {
					img = a.Image
				}
				if img != "" {
					widget.Cover(p.Artwork, img, 40, 20)
					ui.Box().Style(s.Position(s.Absolute), s.Right(-4), s.Bottom(-4), s.Padding(2), s.Radius(7), s.Background(theme.Ground)).
						Children(func() { p.roundSourceIcon(c, 16, false) })
				} else {
					p.roundSourceIcon(c, 40, true)
				}
			})
			ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Size(40), s.Radius(20), switcherFade,
				s.Background(s.RGBA(255, 255, 255, 0)), s.GroupHover(s.Background(s.RGBA(255, 255, 255, 0.12))))
		})
	})
	ui.PopoverBase(b, open, func(panel ui.Element) {
		panel.Style(
			s.Width(300), s.Padding(9), s.Radius(18), s.Background(s.Hex("#17171A")),
			s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.08)),
			s.Shadow(s.BoxShadow{Y: 12, Blur: 38, Color: s.RGBA(0, 0, 0, 0.5)}),
			ui.Animate(&ui.Transition{Opacity: true, Pose: true, Animation: theme.Curve(160*time.Millisecond, theme.EaseOutCubic)}),
			s.Enter(s.Opacity(0), s.X(-6)), s.Exit(),
		)
		close := func() { open.Set(false) }
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.Text(l10n.SourceMusicSource()).Style(s.Padding(8, 10), theme.Text(13, 600, theme.Body), s.TextColor(theme.Faint))
			ui.Dynamic(func() {
				chosen := p.inUse()
				for _, c := range p.sourceChoices() {
					p.switcherRow(c, chosen == c.ID, func() { close(); p.useSource(c) })
				}
			})
			ui.Box().Style(s.Height(1), s.Margin(4), s.Background(s.RGBA(255, 255, 255, 0.08)))
			ui.Show(func() bool { p.Plugins.Watch(); return p.Content.SourceCan(p.Plugins.Chosen(), "profile") }, func() {
				switcherAction("user", l10n.NavProfile(), func() {
					close()
					p.open(navigation.Route{Page: navigation.Profile})
				})
			})
			switcherAction("plugin", l10n.ActionManagePlugins(), func() {
				close()
				p.settingsTab.Set(tabPlugins)
				p.open(navigation.Route{Page: navigation.Settings})
			})
		})
	}, ui.Placement{Side: ui.SideRight, Align: s.End, Offset: 12})
}

// switcherAction is a row under the sources that goes elsewhere.
func switcherAction(icon, label string, act func()) {
	ui.ButtonBase().Label(label).Group().OnClick(act).Style(s.Width(s.Fill)).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Height(40), s.PaddingX(18), s.Gap(12), s.Radius(10), s.Align(s.Center), switcherFade,
			s.TextColor(theme.Muted), s.GroupHover(s.Background(s.RGBA(255, 255, 255, 0.06)), s.TextColor(theme.Ink)),
		).Children(func() {
			ui.Icon(assets.Icon(icon, 16)).Style(s.Size(16), s.NoShrink(true))
			ui.Text(label).Style(theme.Text(13, 500, theme.Body))
		})
	})
}

// roundSourceIcon is sourceIcon, round when round is set.
func (p *Pages) roundSourceIcon(c plugins.SourceChoice, size float32, round bool) {
	if !round {
		p.sourceIcon(c, size)
		return
	}
	ui.Box().Style(s.Size(size), s.Radius(size/2), s.Overflow(s.Clip)).Children(func() { p.sourceIcon(c, size) })
}

func (p *Pages) switcherRow(c plugins.SourceChoice, chosen bool, choose func()) {
	ui.ButtonBase().Label(c.Name).AccessSelected(func() bool { return chosen }).Group().OnClick(choose).
		Style(s.Width(s.Fill)).Children(func() {
		bg := s.RGBA(255, 255, 255, 0)
		if chosen {
			bg = s.RGBA(255, 255, 255, 0.06)
		}
		ui.Row().Style(
			s.Width(s.Fill), s.Height(56), s.PaddingX(10), s.Radius(12), s.Align(s.Center), switcherFade,
			s.Background(bg), s.GroupHover(s.Background(s.RGBA(255, 255, 255, 0.06))),
		).Children(func() {
			p.sourceIcon(c, 32)
			ui.Column().Style(s.MarginLeft(12), s.Grow(1), s.MinWidth(0), s.Justify(s.Center)).Children(func() {
				weight := 500
				if chosen {
					weight = 600
				}
				ui.Text(c.Name).Style(theme.Text(14, weight, theme.Body), s.TextColor(theme.Ink))
				ui.Dynamic(func() {
					if line, color := p.sourceLine(c.ID); line != "" {
						ui.Text(line).Style(s.MarginTop(2), theme.Text(12, 500, theme.Body), s.TextColor(color))
					}
				})
			})
			if chosen {
				ui.Box().Style(s.Width(8))
				widget.Icon("check", 16, theme.Accent)
			}
		})
	})
}
