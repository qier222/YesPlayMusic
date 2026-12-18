package pages

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/plugins"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/assets"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

const (
	docsURL        = "https://github.com/qier222/YesPlayMusic/blob/main/docs/plugins.md"
	findPluginsURL = "https://github.com/search?q=topic%3Ayesplaymusic-plugin&type=repositories"
)

var warnColor = s.Hex("#F5B14C")

type official struct{ id, name, link, desc string }

func officialPlugins() []official {
	return []official{
		{"yesplaymusic.jellyfin", "Jellyfin", "github.com/qier222/ypm-plugin-jellyfin", l10n.OfficialJellyfinDesc()},
		{"yesplaymusic.plex", "Plex", "github.com/qier222/ypm-plugin-plex", l10n.OfficialPlexDesc()},
		{"yesplaymusic.subsonic", "Subsonic", "github.com/qier222/ypm-plugin-subsonic", l10n.OfficialSubsonicDesc()},
		{"yesplaymusic.emby", "Emby", "github.com/qier222/ypm-plugin-emby", l10n.OfficialEmbyDesc()},
		{"yesplaymusic.webdav", "WebDAV", "github.com/qier222/ypm-plugin-webdav", l10n.OfficialWebdavDesc()},
		{"yesplaymusic.lastfm", "Last.fm", "github.com/qier222/ypm-plugin-lastfm", l10n.OfficialLastfmDesc()},
		{"yesplaymusic.listenbrainz", "ListenBrainz", "github.com/qier222/ypm-plugin-listenbrainz", l10n.OfficialListenbrainzDesc()},
		{"yesplaymusic.discord", "Discord", "github.com/qier222/ypm-plugin-discord", l10n.OfficialDiscordDesc()},
	}
}

// versionLabel puts a v before a version that has none.
func versionLabel(v string) string {
	if v == "" || strings.HasPrefix(v, "v") {
		return v
	}
	return "v" + v
}

// dartHash is Dart's String.hashCode, by which Flutter picks a plugin's
// color: the same plugin has the same color in both.
func dartHash(id string) uint32 {
	var h uint32
	for _, c := range utf16.Encode([]rune(id)) {
		h += uint32(c)
		h += h << 10
		h ^= h >> 6
	}
	h += h << 3
	h ^= h >> 11
	h += h << 15
	h &= 1<<30 - 1
	if h == 0 {
		h = 1
	}
	return h
}

var letterColors = []s.Color{s.Hex("#6E56CF"), s.Hex("#2F7D6D"), s.Hex("#B4532A"), s.Hex("#2F7DE1"), s.Hex("#B84C72")}

// pluginIcon is a plugin's icon: its own picture, the one the app has of an
// official plugin, or the first letter of its name on a color.
func (p *Pages) pluginIcon(id, name, image string, size float32, dim, bundled bool) {
	radius := size * 0.28
	box := ui.Box().Style(s.Size(size), s.Radius(radius), s.Overflow(s.Clip), s.NoShrink(true), s.When(dim, s.Opacity(0.5)))
	box.Children(func() {
		switch src := assets.PluginIcon(id); {
		case image != "":
			widget.Cover(p.Artwork, image, size, radius)
		case bundled && src != nil:
			ui.Image(func() ui.ImageSource { return src }).Fit(ui.Cover).Style(s.Size(size))
		default:
			letter := "P"
			if t := strings.TrimSpace(name); t != "" {
				r, _ := utf8.DecodeRuneInString(t)
				letter = string(unicode.ToUpper(r))
			}
			ui.Row().Style(s.Size(size), s.Align(s.Center), s.Justify(s.Center), s.Background(letterColors[dartHash(id)%uint32(len(letterColors))])).
				Children(func() { ui.Text(letter).Style(theme.Text(size*0.42, 800, theme.Body), s.TextColor(theme.White)) })
		}
	})
}

// sourceIcon is the icon of a music source: a note for local music.
func (p *Pages) sourceIcon(c plugins.SourceChoice, size float32) {
	if c.ID == "local" {
		ui.Row().Style(s.Size(size), s.Radius(size*0.28), s.Align(s.Center), s.Justify(s.Center), s.Background(theme.Raised), s.NoShrink(true)).
			Children(func() {
				n := 16
				if size >= 36 {
					n = 20
				}
				widget.Icon("music", n, theme.Ink)
			})
		return
	}
	p.pluginIcon(c.ID, c.Name, c.Icon, size, false, false)
}

// pluginsTab is the plugins category of the settings page.
func (p *Pages) pluginsTab() {
	m := p.Plugins
	tab := ui.Column().Style(s.MaxWidth(1048), s.Width(s.Fill))
	widget.ComeIn(tab, 0)
	tab.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(l10n.SettingsPlugins()).Style(theme.Text(20, 700, theme.Semi), s.TextColor(theme.Ink), s.Grow(1))
			widget.Btn(l10n.PluginFind(), "search", widget.BtnM, widget.Secondary, nil, false, func() { p.OpenURL(findPluginsURL) })
			widget.Btn(l10n.PluginInstallTitle(), "", widget.BtnM, widget.Primary, nil, false, func() { p.openInstall("") })
		})
		ui.Box().Style(s.Height(24))
		p.sourcePicker()
		ui.Box().Style(s.Height(40))
		ui.Dynamic(func() {
			m.Watch()
			cards := m.Cards()
			ui.Row().Style(s.Align(s.Center)).Children(func() {
				official := func() bool { return p.officialTab.Get() }
				p.textTab(l10n.PluginTabInstalled(), 1+len(cards), func() bool { return !official() }, func() { p.officialTab.Set(false) })
				ui.Box().Style(s.Width(32))
				p.textTab(l10n.PluginTabOfficial(), len(officialPlugins()), official, func() { p.officialTab.Set(true) })
				ui.Spacer()
				widget.Btn(l10n.PluginOpenDir(), "folder", widget.BtnS, widget.Secondary, nil, false, func() { p.OpenPath(m.PluginsDir()) })
				ui.Box().Style(s.Width(8))
				widget.Btn(l10n.ActionReload(), "refresh", widget.BtnS, widget.Secondary, nil, false, p.reloadPlugins)
			})
			ui.Box().Style(s.Height(20))
			ui.DynamicOn(p.officialTab.Get, func(official bool) {
				if official {
					p.officialGrid(cards)
				} else {
					p.installedGrid(cards)
				}
			})
		})
		ui.Row().Style(s.MarginTop(24), s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Text(l10n.PluginThirdPartyHint()).Style(theme.Text(13, 500, theme.Body), s.TextColor(theme.Faint))
			ui.ButtonBase().Label(l10n.PluginDevDocs()).OnClick(func() { p.OpenURL(docsURL) }).Group().Children(func() {
				ui.Text(l10n.PluginDevDocs()).Style(theme.Text(13, 600, theme.Body), s.TextColor(theme.Accent), s.GroupHover(s.TextColor(theme.Ink)))
			})
		})
	})
}

func (p *Pages) reloadPlugins() {
	m := p.Plugins
	m.Background(m.Load, func() { p.Notify(l10n.PluginsLoadedToast(len(m.State().Plugins))) })
}

// textTab is a tab of text with a count after it.
func (p *Pages) textTab(label string, count int, chosen func() bool, choose func()) {
	ui.ButtonBase().Label(label).AccessSelected(chosen).OnClick(choose).Group().Children(func() {
		ui.Row().Style(s.Align(s.Baseline), s.Gap(6)).Children(func() {
			idle := s.RGBA(255, 255, 255, 0.4)
			ui.Text(label).Style(theme.Text(20, 700, theme.Semi), s.TextColor(idle), s.GroupHover(s.TextColor(theme.Ink)), s.When(chosen, s.TextColor(theme.Ink)))
			ui.Text(strconv.Itoa(count)).Style(theme.Text(13, 600, theme.Body), theme.Digits, s.TextColor(idle), s.GroupHover(s.TextColor(theme.Ink)), s.When(chosen, s.TextColor(theme.Faint)))
		})
	})
}

// grid lays cards out in rows of n of the same height.
func grid(n int, cards []func()) {
	ui.Column().Style(s.Gap(16), s.Width(s.Fill)).Children(func() {
		for i := 0; i < len(cards); i += n {
			ui.Row().Style(s.Gap(16), s.Align(s.Stretch), s.Width(s.Fill)).Children(func() {
				for j := i; j < i+n; j++ {
					ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
						if j < len(cards) {
							cards[j]()
						}
					})
				}
			})
		}
	})
}

func (p *Pages) installedGrid(cards []plugins.Card) {
	views := []func(){func() { ui.Dynamic(p.localCard) }}
	for _, c := range cards {
		views = append(views, func() { p.pluginCard(c) })
	}
	if len(cards) == 0 {
		views = append(views, p.emptyCard)
	}
	grid(2, views)
}

func (p *Pages) officialGrid(cards []plugins.Card) {
	installed := map[string]bool{}
	for _, c := range cards {
		if c.Kind != plugins.Failed {
			installed[c.ID] = true
		}
	}
	var views []func()
	for _, o := range officialPlugins() {
		views = append(views, func() { p.officialCard(o, installed[o.id]) })
	}
	views = append(views, p.linkInstallCard)
	grid(3, views)
}

func cardText(text string, size float32, weight int, color s.Color) ui.Element {
	return ui.Text(text).Style(theme.Text(size, weight, theme.Body), s.TextColor(color), s.MinWidth(0))
}

func (p *Pages) officialCard(o official, installed bool) {
	ui.Column().Style(s.Padding(24), s.Radius(24), s.Background(theme.Surface), s.Grow(1)).Children(func() {
		ui.Row().Style(s.Align(s.Start)).Children(func() {
			p.pluginIcon(o.id, o.name, "", 48, false, true)
			ui.Spacer()
			if installed {
				ui.Row().Style(s.Height(32), s.Gap(4), s.Align(s.Center)).Children(func() {
					widget.Icon("check", 16, theme.Faint)
					cardText(l10n.PluginTabInstalled(), 13, 500, theme.Faint)
				})
			} else {
				widget.Btn(l10n.ActionInstall(), "", widget.BtnS, widget.Primary, nil, false, func() { p.openInstall(o.link) })
			}
		})
		cardText(o.name, 16, 600, theme.Ink).Style(s.MarginTop(20))
		cardText(o.desc, 13, 500, theme.Faint).Style(s.MarginTop(4))
	})
}

func (p *Pages) linkInstallCard() {
	ui.ButtonBase().Label(l10n.PluginInstallFromLink()).OnClick(func() { p.openInstall("") }).Group().
		Style(widget.Press(0.92), s.Grow(1)).Children(func() {
		ui.Column().Style(
			s.Padding(24), s.Radius(24), s.Grow(1), s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.12)),
			s.Background(theme.Clear(theme.Surface)), s.GroupHover(s.Background(theme.Surface)), theme.FadeColors,
		).Children(func() {
			ui.Row().Style(s.Size(48), s.Radius(24), s.Align(s.Center), s.Justify(s.Center), s.Background(s.RGBA(255, 255, 255, 0.08))).
				Children(func() { widget.Icon("link", 24, theme.Ink) })
			cardText(l10n.PluginInstallFromLink(), 16, 600, theme.Ink).Style(s.MarginTop(20))
			cardText(l10n.PluginInstallFromLinkHint(), 13, 500, theme.Faint).Style(s.MarginTop(4))
		})
	})
}

// sourcePicker is the row of music sources to choose from.
func (p *Pages) sourcePicker() {
	ui.Row().Style(s.Align(s.Start), s.Gap(20)).Children(func() {
		ui.Row().Style(s.Height(44), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			cardText(l10n.SourceMusicSource(), 14, 600, theme.Muted)
		})
		ui.Row().Style(s.Wrap(true), s.Gap(8), s.Grow(1)).Children(func() {
			ui.Dynamic(func() {
				choices := append([]plugins.SourceChoice{{ID: "local", Name: l10n.SourceLocal()}}, p.Plugins.Sources()...)
				chosen := p.inUse()
				for _, c := range choices {
					p.sourcePill(c, chosen == c.ID)
				}
			})
		})
	})
}

func (p *Pages) sourcePill(c plugins.SourceChoice, chosen bool) {
	ui.ButtonBase().Label(c.Name).AccessSelected(func() bool { return chosen }).OnClick(func() { p.useSource(c) }).Group().
		Style(widget.Press(0.92)).Children(func() {
		bg := s.RGBA(255, 255, 255, 0.06)
		if chosen {
			bg = s.RGBA(255, 255, 255, 0.12)
		}
		ui.Row().Style(
			s.Height(44), s.Padding(0, 18, 0, 13), s.Radius(22), s.Align(s.Center), s.Background(bg),
			s.GroupHover(s.Background(s.RGBA(255, 255, 255, 0.12))), theme.FadeColors,
		).Children(func() {
			dot := ui.Row().Style(s.Size(18), s.Radius(9), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true))
			if chosen {
				dot.Style(s.Background(theme.Ink)).Children(func() { widget.Icon("check", 16, theme.Ground) })
			} else {
				dot.Style(s.BorderWidth(1.5), s.BorderColor(s.RGBA(255, 255, 255, 0.3)))
			}
			ui.Box().Style(s.Width(10))
			p.sourceIcon(c, 24)
			ui.Box().Style(s.Width(8))
			weight := 500
			if chosen {
				weight = 600
			}
			cardText(c.Name, 14, weight, theme.Ink)
			if _, color := p.sourceLine(c.ID); color == warnColor {
				ui.Box().Style(s.Width(8))
				widget.Icon("warning", 16, warnColor)
			}
		})
	})
}

func (p *Pages) useSource(c plugins.SourceChoice) {
	if p.inUse() == c.ID {
		return // local music too, in place of a plugin that is gone
	}
	p.Plugins.SetSource(c.ID)
	p.Notify(l10n.SourceSwitchedTo(c.Name))
}

// status is the line at the bottom of a card.
type status struct {
	icon, text string
	color      s.Color
}

type cardSpec struct {
	icon               func()
	name, author, desc string
	badges             []func()
	dim                bool
	err                string
	status             status
	actions            []func()
	settings           func()
	menu               func() menu
}

// card is the frame of a plugin's card: what it is, and a status line with
// what can be done with it.
func (p *Pages) card(c cardSpec) {
	ui.Column().Style(s.Radius(24), s.Background(theme.Surface), s.Grow(1)).Children(func() {
		ui.Column().Style(s.Padding(24, 24, 20)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(16)).Children(func() {
				c.icon()
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
						color := theme.Ink
						if c.dim {
							color = theme.Muted
						}
						ui.Text(c.name).Style(theme.Text(16, 700, theme.Body), s.TextColor(color), s.MinWidth(0), s.Shrink(1))
						for _, b := range c.badges {
							b()
						}
					})
					cardText(c.author, 13, 500, theme.Faint)
				})
			})
			if c.desc != "" {
				ui.Text(c.desc).Style(s.MarginTop(16), theme.Text(13, 500, theme.Body), s.SingleLine(false), s.MaxLines(2),
					s.LineHeight(20.0/13), s.TextColor(theme.Muted))
			}
			if c.err != "" {
				ui.Text(c.err).Style(s.MarginTop(16), theme.Text(13, 500, theme.Body), s.SingleLine(false), s.MaxLines(3),
					s.LineHeight(20.0/13), s.TextColor(theme.Error))
			}
		})
		ui.Spacer()
		ui.Box().Style(s.Height(1), s.Background(s.RGBA(255, 255, 255, 0.06)))
		ui.Row().Style(s.Height(56), s.PaddingX(24), s.Align(s.Center), s.Gap(8)).Children(func() {
			color := c.status.color
			if color == (s.Color{}) {
				color = theme.Faint
			}
			widget.Icon(c.status.icon, 16, color)
			cardText(c.status.text, 13, 500, color).Style(s.Grow(1))
			for _, a := range c.actions {
				a()
			}
			if c.settings != nil {
				widget.Btn(l10n.NavSettings(), "gear", widget.BtnS, widget.Secondary, nil, false, c.settings)
			}
			if c.menu != nil {
				more := widget.RoundBtn("more", l10n.ActionMore(), func() {})
				p.buttonMenu(more, c.menu)
			}
		})
	})
}

func (p *Pages) localCard() {
	isCurrent := p.inUse() == model.SourceLocal
	folders := len(p.Library.Folders().Get())
	albums := len(p.Library.Albums())
	text := l10n.SourceNoFolders()
	switch {
	case p.Library.Scanning().Get():
		text, _ = p.sourceLine("local")
	case folders > 0:
		text = l10n.SourceFolderAlbums(folders, albums)
	}
	p.card(cardSpec{
		icon: func() { p.sourceIcon(plugins.SourceChoice{ID: "local"}, 48) },
		name: l10n.SourceLocal(),
		badges: []func(){
			func() { widget.Badge(l10n.SourceBuiltIn(), false) },
			func() {
				if isCurrent {
					widget.Badge(l10n.SourceInUse(), true)
				}
			},
		},
		author: "YesPlayMusic", desc: l10n.SourceLocalDesc(),
		status:   status{icon: "folder", text: text},
		settings: func() { p.pd.localOpen.Set(true) },
		menu: func() menu {
			scan := menuEntry{icon: "repeat", label: l10n.SourceRescan(), do: p.Library.Rescan}
			if p.Library.Scanning().Peek() {
				scan = menuEntry{icon: "close", label: l10n.SourceCancelScan(), do: p.Library.Cancel}
			}
			return menu{groups: [][]menuEntry{{{icon: "plus", label: l10n.SourceAddFolderEllipsis(), do: p.addFolder}, scan}}}
		},
	})
}

func (p *Pages) emptyCard() {
	ui.Column().Style(s.Padding(24), s.Radius(24), s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.08)), s.Grow(1),
		s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		widget.Icon("plugin", 24, theme.Faint)
		cardText(l10n.PluginEmptyTitle(), 15, 700, theme.Ink).Style(s.MarginTop(12))
		cardText(l10n.PluginEmptyHint(), 13, 500, theme.Faint).Style(s.MarginTop(6))
		ui.Box().Style(s.Height(16))
		widget.Btn(l10n.PluginInstallTitle(), "", widget.BtnS, widget.Secondary, nil, false, func() { p.openInstall("") })
	})
}

// hostsText says which websites a plugin may reach; short lists two at most.
func hostsText(network []string, short bool) string {
	if len(network) == 0 {
		return l10n.PluginPermNoNetwork()
	}
	var shown []string
	server := false
	for _, h := range network {
		if h == "*" {
			return l10n.PluginPermAnyWebsiteFull()
		}
		if plugins.ServerSetting(h) {
			server = true
		} else {
			shown = append(shown, h)
		}
	}
	if short {
		list := shown
		if server {
			list = append(list, l10n.PluginYourServer())
		}
		head := l10n.List(list[:min(2, len(list))])
		if len(list) > 2 {
			return l10n.PluginCanAccessHostsMore(head, len(list))
		}
		return l10n.PluginCanAccessHosts(head)
	}
	if len(shown) == 0 {
		return l10n.PluginOnlyYourServer()
	}
	if server {
		return l10n.PluginAndYourServer(l10n.List(shown))
	}
	return l10n.List(shown)
}

func (p *Pages) pluginCard(c plugins.Card) {
	m := p.Plugins
	ver := versionLabel(c.Version)
	switch c.Kind {
	case plugins.Running:
		st := status{icon: "globe", text: hostsText(c.Perms.Network, true)}
		switch {
		case c.Update != "":
			st = status{icon: "download", text: l10n.PluginUpdateAvailable(versionLabel(c.Update))}
		case c.MissingSetting != "":
			st = status{icon: "warning", text: l10n.PluginNeedSetting(c.MissingSetting), color: warnColor}
		case c.CanSignIn && m.Account(c.ID) != nil:
			st = status{icon: "user", text: l10n.PluginSignedInAs(m.Account(c.ID).Name)}
		case c.CanSignIn:
			st = status{icon: "user", text: l10n.StateNotSignedIn()}
		}
		current := m.Chosen() == c.ID
		p.card(cardSpec{
			icon: func() { p.pluginIcon(c.ID, c.Name, c.Icon, 48, false, false) },
			name: c.Name, author: c.Author, desc: c.Description,
			badges: []func(){
				func() {
					if ver != "" {
						widget.Badge(ver, false)
					}
				},
				func() {
					if current {
						widget.Badge(l10n.SourceInUse(), true)
					}
				},
				func() {
					if c.Update != "" {
						widget.Badge(l10n.PluginHasUpdate(), true)
					}
				},
			},
			status:   st,
			actions:  p.updateAction(c),
			settings: func() { p.openPluginSettings(c) },
			menu: func() menu {
				return menu{groups: [][]menuEntry{
					append(p.accountEntry(c),
						menuEntry{icon: "gear", label: l10n.PluginSettingsEllipsis(), do: func() { p.openPluginSettings(c) }},
						menuEntry{icon: "terminal", label: l10n.PluginDiagnostics(), do: func() { p.openDiagnostics(c.Dir, c.Name) }},
					),
					append(append([]menuEntry{
						{icon: "pause", label: l10n.PluginDisable(), do: func() {
							m.Background(func() { m.SetEnabled(c.ID, false) }, func() { p.Notify(l10n.PluginDisabledToast(c.Name)) })
						}},
					}, p.syncEntry(c)...),
						menuEntry{icon: "download", label: l10n.PluginCheckUpdate(), disabled: !c.CanCheckUpdate, do: func() { p.checkUpdate(c) }},
						menuEntry{icon: "folder", label: l10n.SourceShowInFileManager(), do: func() { p.OpenPath(c.Dir) }},
						menuEntry{icon: "refresh", label: l10n.PluginReload(), do: p.reloadPlugins},
					),
					{{icon: "trash", label: l10n.PluginUninstallEllipsis(), danger: true, do: func() { p.confirmUninstall(c.ID, c.Name, c.Dir) }}},
				}}
			},
		})
	case plugins.Disabled:
		st := status{icon: "pause", text: l10n.PluginDisabledBadge()}
		if c.Update != "" {
			st = status{icon: "download", text: l10n.PluginUpdateAvailable(versionLabel(c.Update))}
		}
		actions := append(p.updateAction(c), func() {
			widget.Btn(l10n.ActionEnable(), "", widget.BtnS, widget.Secondary, nil, false, func() {
				m.Background(func() { m.SetEnabled(c.ID, true) }, func() { p.Notify(l10n.PluginEnabledToast(c.Name)) })
			})
		})
		p.card(cardSpec{
			icon: func() { p.pluginIcon(c.ID, c.Name, c.Icon, 48, true, false) },
			name: c.Name, author: c.Author, desc: c.Description, dim: true,
			badges: []func(){
				func() {
					if ver != "" {
						widget.Badge(ver, false)
					}
				},
				func() { widget.Badge(l10n.PluginDisabledBadge(), false) },
			},
			status: st, actions: actions,
			settings: func() { p.openPluginSettings(c) },
			menu: func() menu {
				return menu{groups: [][]menuEntry{
					append(append([]menuEntry{
						{icon: "terminal", label: l10n.PluginDiagnostics(), do: func() { p.openDiagnostics(c.Dir, c.Name) }},
					}, p.syncEntry(c)...),
						menuEntry{icon: "download", label: l10n.PluginCheckUpdate(), disabled: !c.CanCheckUpdate, do: func() { p.checkUpdate(c) }},
						menuEntry{icon: "folder", label: l10n.SourceShowInFileManager(), do: func() { p.OpenPath(c.Dir) }},
					),
					{{icon: "trash", label: l10n.PluginUninstallEllipsis(), danger: true, do: func() { p.confirmUninstall(c.ID, c.Name, c.Dir) }}},
				}}
			},
		})
	case plugins.Failed:
		p.card(cardSpec{
			icon: func() { p.pluginIcon(c.Name, c.Name, "", 48, true, false) },
			name: c.Name, author: c.Author, err: c.Error, dim: true,
			badges: []func(){func() { widget.Badge(l10n.PluginNotLoadedBadge(), false) }},
			status: status{icon: "warning", text: l10n.PluginNotLoadedStatus(), color: theme.Error},
			actions: []func(){func() {
				widget.Btn(l10n.ActionReload(), "", widget.BtnS, widget.Secondary, nil, false, p.reloadPlugins)
			}},
			menu: func() menu {
				return menu{groups: [][]menuEntry{
					{
						{icon: "terminal", label: l10n.PluginDiagnostics(), do: func() { p.openDiagnostics(c.Dir, c.Name) }},
						{icon: "folder", label: l10n.SourceShowInFileManager(), do: func() { p.OpenPath(c.Dir) }},
					},
					{{icon: "trash", label: l10n.PluginDeleteEllipsis(), danger: true, do: func() { p.confirmUninstall("", c.Name, c.Dir) }}},
				}}
			},
		})
	}
}

// accountEntry signs in to or out of a running plugin that can.
func (p *Pages) accountEntry(c plugins.Card) []menuEntry {
	switch {
	case !c.CanSignIn:
		return nil
	case p.Plugins.Account(c.ID) == nil:
		return []menuEntry{{icon: "user", label: l10n.PluginSignInAccount(), do: func() { p.signIn(c.ID) }}}
	}
	return []menuEntry{{icon: "user", label: l10n.ActionSignOut(), do: func() { p.confirmSignOut(c.ID, c.Name, nil) }}}
}

func (p *Pages) updateAction(c plugins.Card) []func() {
	if c.Update == "" || c.UpdateOrigin == "" {
		return nil
	}
	return []func(){func() {
		widget.Btn(l10n.ActionUpdate(), "", widget.BtnS, widget.Secondary, nil, false, func() { p.openInstall(c.UpdateOrigin) })
	}}
}

func (p *Pages) syncEntry(c plugins.Card) []menuEntry {
	if c.Linked || c.LocalSource == "" {
		return nil
	}
	return []menuEntry{{icon: "refresh", label: l10n.PluginSyncLocal(), do: func() { p.syncLocal(c.ID, c.Name, "", nil) }}}
}

func (p *Pages) checkUpdate(c plugins.Card) {
	m := p.Plugins
	var v string
	var err error
	m.Background(func() { v, err = m.CheckUpdate(c.ID) }, func() {
		switch {
		case err != nil:
			p.Notify(l10n.PluginUpdateCheckFailed(l10n.Explain(err)))
		case v == "":
			p.Notify(l10n.PluginUpToDate(c.Name))
		default:
			p.Notify(l10n.PluginUpdateFoundToast(c.Name, versionLabel(v)))
		}
	})
}

func (p *Pages) confirmUninstall(id, name, dir string) {
	p.confirm(confirmSpec{
		icon: "trash", title: l10n.PluginUninstallTitle(name), message: l10n.PluginUninstallMessage(),
		action: l10n.ActionUninstall(), danger: true,
		do: func() {
			m := p.Plugins
			m.Background(func() { m.Uninstall(id, dir) }, func() { p.Notify(l10n.PluginUninstalled(name)) })
		},
	})
}

// settingLabel is a setting's label, or its key without one.
func settingLabel(x model.Setting) string {
	if x.Label != "" {
		return x.Label
	}
	return x.Key
}
