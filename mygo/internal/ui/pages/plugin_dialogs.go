package pages

import (
	"maps"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/plugins"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// pluginDialogs are the dialogs of the plugins settings, open one at a time.
type pluginDialogs struct {
	confirmOpen *ui.Signal[bool]
	confirmOf   *ui.Signal[*confirmSpec]

	diagOpen       *ui.Signal[bool]
	diagDir, diagN *ui.Signal[string]

	settingsOpen *ui.Signal[bool]
	settingsOf   *ui.Signal[*plugins.Card]

	installOpen *ui.Signal[bool]
	link        *ui.Signal[string]
	busy        *ui.Signal[bool]
	installErr  *ui.Signal[string]
	pending     *ui.Signal[*plugins.Pending]
	installing  *ui.Signal[bool]
	localOpen   *ui.Signal[bool]
	reading     int  // counts what was read, for what comes late to be dropped
	fromLink    bool // opened on a link or a package, so cancel closes rather than goes back
}

func newPluginDialogs() *pluginDialogs {
	return &pluginDialogs{
		confirmOpen: ui.NewSignal(false), confirmOf: ui.NewSignal[*confirmSpec](nil),
		diagOpen: ui.NewSignal(false), diagDir: ui.NewSignal(""), diagN: ui.NewSignal(""),
		settingsOpen: ui.NewSignal(false), settingsOf: ui.NewSignal[*plugins.Card](nil),
		installOpen: ui.NewSignal(false), link: ui.NewSignal(""), busy: ui.NewSignal(false),
		installErr: ui.NewSignal(""), pending: ui.NewSignal[*plugins.Pending](nil), installing: ui.NewSignal(false),
		localOpen: ui.NewSignal(false),
	}
}

type confirmSpec struct {
	icon, title, message, action string
	danger                       bool
	do                           func()
}

func (p *Pages) confirm(c confirmSpec) {
	p.pd.confirmOf.Set(&c)
	p.pd.confirmOpen.Set(true)
}

// confirmDialog is the dialog of confirm, which any page may ask for.
func (p *Pages) confirmDialog() {
	d := p.pd
	ui.DynamicOn(d.confirmOf.Get, func(c *confirmSpec) {
		if c == nil {
			return
		}
		show := widget.Dialog
		if c.danger {
			show = widget.DangerDialog
		}
		show(d.confirmOpen, c.icon, c.title, func() widget.DialogAction {
			if c.message != "" {
				widget.DialogMessage(c.message)
			}
			return widget.DialogAction{Label: c.action, Do: func() { d.confirmOpen.Set(false); c.do() }}
		})
	})
}

// pluginDialogViews makes the dialogs of the plugins settings.
func (p *Pages) pluginDialogViews() {
	p.localDialog()
	p.diagnosticsDialog()
	p.settingsDialog()
	p.installDialog()
}

// ago says how long ago t was, in days, months or years.
func ago(t time.Time) string {
	d := int(time.Since(t).Hours() / 24)
	switch {
	case d <= 0:
		return l10n.TimeToday()
	case d < 30:
		return l10n.TimeDaysAgo(d)
	case d < 365:
		return l10n.TimeMonthsAgo(d / 30)
	}
	return l10n.TimeYearsAgo(d / 365)
}

type capability struct {
	label string
	ops   []string
}

// capabilityGroups are what plugins can do, in the language of now.
func capabilityGroups() []capability {
	return []capability{
		{l10n.PluginSignInAccount(), []string{"signIn"}},
		{l10n.NavHome(), []string{"home"}},
		{l10n.NavDiscover(), []string{"browse"}},
		{l10n.NavLibrary(), []string{"library"}},
		{l10n.NavSearch(), []string{"search"}},
		{l10n.CapSuggest(), []string{"suggest", "hotSearches"}},
		{l10n.ActionPlay(), []string{"stream"}},
		{l10n.CapLyrics(), []string{"lyrics"}},
		{l10n.CapPlaylist(), []string{"playlists", "playlist"}},
		{l10n.CapEditPlaylist(), []string{"createPlaylist", "renamePlaylist", "deletePlaylist", "addToPlaylist", "removeFromPlaylist", "movePlaylistTrack"}},
		{l10n.CapFavorites(), []string{"liked", "like", "savedAlbums", "saveAlbum", "followedArtists", "followArtist", "savePlaylist"}},
		{l10n.CapAlbum(), []string{"album"}},
		{l10n.CapArtist(), []string{"artist"}},
		{l10n.CapRadio(), []string{"station"}},
		{l10n.CapSimilar(), []string{"similar"}},
		{l10n.CapHistory(), []string{"recent", "played"}},
		{l10n.CapScrobble(), []string{"nowPlaying", "scrobble", "playEnded"}},
		{l10n.CapPlaybackStatus(), []string{"playback"}},
		{l10n.NpComments(), []string{"comments", "postComment", "likeComment"}},
		{l10n.NavProfile(), []string{"profile"}},
		{l10n.CapDislike(), []string{"dislike"}},
		{l10n.CapTrackMenu(), []string{"trackMenu", "menuAction"}},
	}
}

// capabilityLabels name what a plugin can do, from its ops.
func capabilityLabels(ops []string) []string {
	var out []string
	for _, g := range capabilityGroups() {
		for _, o := range g.ops {
			if slices.Contains(ops, o) {
				out = append(out, g.label)
				break
			}
		}
	}
	return out
}

func programsText(ps []string) string {
	if slices.Contains(ps, "*") {
		return l10n.PluginAnyProgram()
	}
	var names []string
	for _, x := range ps {
		n := x[strings.LastIndexByte(x, '/')+1:]
		if !slices.Contains(names, n) {
			names = append(names, n)
		}
	}
	return l10n.List(names)
}

func sectionLabel(text string) {
	ui.Text(text).Style(theme.Text(13, 600, theme.Body), s.TextColor(theme.Faint))
}

// permRow is a permission a plugin has, with what it means.
func permRow(icon, title, detail, badge string, iconColor s.Color) {
	if iconColor == (s.Color{}) {
		iconColor = theme.Ink
	}
	ui.Row().Style(s.Align(s.Center), s.Gap(16), s.Width(s.Fill)).Children(func() {
		ui.Row().Style(s.Size(36), s.Radius(18), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Background(s.RGBA(255, 255, 255, 0.08))).
			Children(func() { widget.Icon(icon, 16, iconColor) })
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				cardText(title, 14, 600, theme.Ink)
				if badge != "" {
					widget.Badge(badge, false)
				}
			})
			ui.Text(detail).Style(theme.Text(13, 500, theme.Body), s.SingleLine(false), s.LineHeight(20.0/13), s.TextColor(theme.Muted))
		})
	})
}

// permRows are the permissions of a plugin.
func permRows(perms plugins.Perms, ops []string, gap float32) {
	space := func() { ui.Box().Style(s.Height(gap)) }
	switch {
	case len(perms.Network) == 0:
		permRow("globe", l10n.PluginPermNoNetwork(), l10n.PluginPermNoNetworkDetail(), "", s.Color{})
	case slices.Contains(perms.Network, "*"):
		permRow("globe", l10n.PluginPermAnyWebsite(), l10n.PluginPermAnyWebsiteDetail(), "", warnColor)
	default:
		permRow("globe", l10n.PluginPermNetwork(), hostsText(perms.Network, false), "", s.Color{})
	}
	if slices.Contains(perms.Player, "state") {
		space()
		permRow("play", l10n.PluginPermPlayerState(), l10n.PluginPermPlayerStateDetail(), "", s.Color{})
	}
	if slices.Contains(perms.Player, "lyrics") {
		space()
		permRow("music", l10n.PluginPermPlayerLyrics(), l10n.PluginPermPlayerLyricsDetail(), "", s.Color{})
	}
	if slices.Contains(perms.Player, "control") {
		space()
		permRow("play", l10n.PluginPermPlaybackControl(), l10n.PluginPermPlaybackControlDetail(), "", s.Color{})
	}
	if slices.Contains(ops, "signIn") {
		space()
		permRow("sign-in", l10n.PluginSignInAccount(), l10n.PluginPermSignInDetail(), "", s.Color{})
	}
	if len(perms.Process) > 0 {
		space()
		permRow("terminal", l10n.PluginPermProcess(), l10n.PluginPermProcessDetail(programsText(perms.Process)), l10n.PluginPermProcessBadge(), warnColor)
	}
	if len(perms.IPC) > 0 {
		space()
		permRow("plugin", l10n.PluginPermIpc(), l10n.PluginPermIpcDetail(l10n.List(perms.IPC)), "", s.Color{})
	}
	space()
	permRow("database", l10n.PluginPermStorage(), l10n.PluginPermStorageDetail(), "", s.Color{})
}

func chips(labels []string) {
	ui.Row().Style(s.Wrap(true), s.Gap(8), s.Width(s.Fill)).Children(func() {
		for _, c := range labels {
			widget.Chip(c)
		}
	})
}

// dialogHeader is the plugin at the top of a plugin's dialog.
func (p *Pages) dialogHeader(id, name, version, sub, icon string, badges func(), close func()) {
	ui.Row().Style(s.Align(s.Center), s.Gap(16), s.Width(s.Fill)).Children(func() {
		p.pluginIcon(id, name, icon, 48, false, false)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Text(name).Style(theme.Text(18, 700, theme.Body), s.TextColor(theme.Ink), s.Shrink(1), s.MinWidth(0))
				if v := versionLabel(version); v != "" {
					ui.Box().Style(s.MarginLeft(2)).Children(func() { widget.Badge(v, false) })
				}
				if badges != nil {
					badges()
				}
			})
			cardText(sub, 13, 500, theme.Faint)
		})
		widget.RoundBtn("close", l10n.ActionClose(), close)
	})
}

// openDiagnostics shows a plugin's diagnostics log.
func (p *Pages) openDiagnostics(dir, name string) {
	p.pd.diagDir.Set(dir)
	p.pd.diagN.Set(name)
	p.pd.diagOpen.Set(true)
}

func (p *Pages) diagnosticsDialog() {
	d, m := p.pd, p.Plugins
	title := func() string { return d.diagN.Get() + " · " + l10n.PluginDiagnostics() }
	widget.FixedDialogCard(d.diagOpen, title, 680, func() {
		dir := d.diagDir.Get()
		lines := ui.NewSignalFunc(m.DiagnosticLines(dir), slices.Equal)
		place := ui.NewScrollState()
		ui.Watch(m.WatchDiagnostics, func(int, int) {
			// At the end, or nearly, what is new is followed.
			follow := ui.Untrack(place.Y) >= ui.Untrack(place.MaxY)-24
			lines.Set(m.DiagnosticLines(dir))
			if follow {
				place.ScrollTo(0, toEnd)
			}
		})
		empty := func() bool { return len(lines.Get()) == 0 }
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.NoShrink(true)).Children(func() {
			ui.Spacer()
			ready := func() bool { return !empty() }
			widget.Btn(l10n.ActionCopy(), "", widget.BtnS, widget.Secondary, ready, false, func() {
				p.Copy(m.DiagnosticsText(dir))
				p.Notify(l10n.CopiedLabel(l10n.PluginDiagnostics()))
			})
			widget.Btn(l10n.ActionClear(), "", widget.BtnS, widget.Secondary, ready, false, func() { m.ClearDiagnostics(dir) })
		})
		ui.Box().Style(s.Height(14), s.NoShrink(true))
		// As tall as the dialog may be, however little the log says.
		ui.Column().Style(s.Width(s.Fill), s.Height(diagnosticsHeight), s.Shrink(1), s.MinHeight(0)).Children(func() {
			ui.Show(empty, func() {
				ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					widget.EmptyMessage(l10n.PluginDiagnosticsEmpty(), l10n.PluginDiagnosticsEmptySub(), nil)
				})
			})
			ui.Show(func() bool { return !empty() }, func() {
				ui.Column().Style(s.Width(s.Fill), s.Shrink(1), s.MinHeight(0), s.Radius(12), s.Background(theme.Surface), s.PaddingY(4)).Children(func() {
					view := ui.ScrollView().TrackScroll(place).Style(s.Width(s.Fill), s.Shrink(1), s.MinHeight(0), s.Padding(10, 14, 28)).Children(func() {
						ui.Text(func() string { return strings.Join(lines.Get(), "\n") }).
							Style(theme.Text(12, 500, theme.Body), theme.Digits, s.LineHeight(1.5), s.SingleLine(false), s.TextColor(theme.Ink), s.Width(s.Fill)).
							Selectable()
					})
					widget.FadeEdges(view, place, 24)
				})
				place.ScrollTo(0, toEnd)
			})
		})
	})
}

// diagnosticsHeight is the room a log has in its dialog, which is more than
// is left of the dialog's greatest height.
const diagnosticsHeight = 480

// toEnd is further than anything scrolls.
const toEnd = 1 << 24

// openPluginSettings shows a plugin's settings.
func (p *Pages) openPluginSettings(c plugins.Card) {
	if c.Kind == plugins.Disabled {
		c.Ops = p.Plugins.Provides(c.Dir) // read only for who looks
	}
	p.pd.settingsOf.Set(&c)
	p.pd.settingsOpen.Set(true)
}

func (p *Pages) settingsDialog() {
	d, m := p.pd, p.Plugins
	ui.DynamicOn(d.settingsOf.Get, func(c *plugins.Card) {
		if c == nil {
			return
		}
		close := func() { d.settingsOpen.Set(false) }
		widget.BareSheet(d.settingsOpen, c.Name, func() float32 { return 560 }, func() {
			running := c.Kind == plugins.Running
			saved := m.SettingValues(c.ID)
			values := ui.NewSignalFunc(maps.Clone(saved), maps.Equal)
			shown := ui.NewSignalFunc(map[string]bool{}, maps.Equal)
			saving := ui.NewSignal(false)
			// The switches wait for the save too.
			programs := ui.NewSignal(m.ProgramsAllowed(c.ID))
			control := slices.Contains(c.Perms.Player, "control")
			original := m.ManifestOf(c.ID)
			allowed := ui.NewSignal(m.PlaybackAllowed(c.ID))
			auto := ui.NewSignal(slices.Contains(m.AutoUpdates(), c.ID))
			hasForm := control || len(c.Settings) > 0 || len(c.Perms.Process) > 0 || c.CanCheckUpdate
			syncing := ui.NewSignal(false)
			save := func() {
				if saving.Peek() {
					return
				}
				saving.Set(true)
				vals := form(c.Settings, values.Peek())
				may, self, mayPlay := programs.Peek(), auto.Peek(), allowed.Peek()
				var err error
				m.Background(func() {
					if control && !mayPlay {
						if err = m.SetAllowPlayback(original, false); err != nil {
							return
						}
					}
					if err = m.SaveSettings(c.ID, vals); err != nil {
						return
					}
					if control && mayPlay {
						if err = m.SetAllowPlayback(original, mayPlay); err != nil {
							return
						}
					}
					if may != m.ProgramsAllowed(c.ID) {
						m.SetAllowPrograms(c.ID, may)
					}
					if self != slices.Contains(m.AutoUpdates(), c.ID) {
						m.SetAutoUpdate(c.ID, self)
					}
				}, func() {
					saving.Set(false)
					if err != nil {
						p.Notify(l10n.StateSaveFailed(l10n.Explain(err)))
						return
					}
					p.Notify(l10n.StateSaved())
					close()
				})
			}
			set := func(k, v string) {
				next := maps.Clone(values.Peek())
				if next == nil {
					next = map[string]string{}
				}
				next[k] = v
				values.Set(next)
			}
			ui.Box().Style(s.Width(s.Fill), s.Padding(32, 32, 0)).Children(func() {
				p.dialogHeader(c.ID, c.Name, c.Version, c.Author, c.Icon, func() {
					if m.Chosen() == c.ID {
						widget.Badge(l10n.SourceInUse(), true)
					}
				}, close)
			})
			place := ui.NewScrollState()
			view := ui.ScrollView().TrackScroll(place).Style(s.Width(s.Fill), s.Shrink(1), s.MinHeight(0), s.Padding(28, 32)).Children(func() {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					if running && c.CanSignIn {
						sectionLabel(l10n.PluginSectionAccount())
						ui.Box().Style(s.Height(10))
						p.account(c, close)
						ui.Box().Style(s.Height(28))
					}
					if len(c.Settings) > 0 {
						sectionLabel(l10n.PluginSettingsTitle())
						for _, x := range c.Settings {
							ui.Box().Style(s.Height(16))
							p.settingItem(x, values, shown, set, save)
						}
						if running && slices.Contains(c.Ops, "testConnection") {
							ui.Box().Style(s.Height(16))
							p.testRow(c, func() map[string]string { return form(c.Settings, values.Peek()) })
						}
						ui.Box().Style(s.Height(28))
					}
					if caps := capabilityLabels(c.Ops); len(caps) > 0 {
						sectionLabel(l10n.PluginSectionCapabilities())
						ui.Box().Style(s.Height(12))
						chips(caps)
						ui.Box().Style(s.Height(28))
					}
					sectionLabel(l10n.PluginSectionPermissions())
					ui.Box().Style(s.Height(12))
					permRow("globe", l10n.PluginPermNetwork(), hostsText(c.Perms.Network, false), "", s.Color{})
					if slices.Contains(c.Perms.Player, "state") {
						ui.Box().Style(s.Height(16))
						permRow("play", l10n.PluginPermPlayerState(), l10n.PluginPermPlayerStateDetail(), "", s.Color{})
					}
					if slices.Contains(c.Perms.Player, "lyrics") {
						ui.Box().Style(s.Height(16))
						permRow("music", l10n.PluginPermPlayerLyrics(), l10n.PluginPermPlayerLyricsDetail(), "", s.Color{})
					}
					if control {
						ui.Box().Style(s.Height(16))
						ui.Row().Style(s.Align(s.Center), s.Gap(16), s.Width(s.Fill)).Children(func() {
							ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
								permRow("play", l10n.PluginPermPlaybackControl(), l10n.PluginPermPlaybackControlDetail(), "", s.Color{})
							})
							widget.Toggle(l10n.PluginPermPlaybackControl(), allowed.Get, allowed.Set)
						})
					}
					if len(c.Perms.Process) > 0 {
						ui.Box().Style(s.Height(16))
						ui.Row().Style(s.Align(s.Center), s.Gap(16), s.Width(s.Fill)).Children(func() {
							ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
								permRow("terminal", l10n.PluginPermProcess(), programsText(c.Perms.Process), "", s.Color{})
							})
							widget.Toggle(l10n.PluginPermProcess(), programs.Get, programs.Set)
						})
					}
					ui.Box().Style(s.Height(28))
					sectionLabel(l10n.PluginSectionUpdates())
					ui.Box().Style(s.Height(12))
					about, turn := l10n.PluginAutoUpdateUnsupported(), (func(bool))(nil)
					if c.CanCheckUpdate {
						about, turn = l10n.PluginAutoUpdateDetail(), auto.Set
					}
					ui.Row().Style(s.Align(s.Center), s.Gap(16), s.Width(s.Fill)).Children(func() {
						ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							permRow("download", l10n.PluginAutoUpdate(), about, "", s.Color{})
						})
						widget.Toggle(l10n.PluginAutoUpdate(), func() bool { return c.CanCheckUpdate && auto.Get() }, turn)
					})
					if c.LocalSource != "" && !c.Linked {
						ui.Box().Style(s.Height(16))
						ui.Row().Style(s.Align(s.Center), s.Gap(16), s.Width(s.Fill)).Children(func() {
							ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
								permRow("folder", l10n.PluginSyncLocal(), c.LocalSource, "", s.Color{})
							})
							ui.DynamicOn(syncing.Get, func(busy bool) {
								label := l10n.ActionSync()
								if busy {
									label = l10n.PluginSyncing()
								}
								widget.Btn(label, "", widget.BtnS, widget.Secondary, func() bool { return !syncing.Get() }, false, func() {
									syncing.Set(true)
									p.syncLocal(c.ID, c.Name, "", func(done bool) {
										if done {
											close()
										} else {
											syncing.Set(false)
										}
									})
								})
							})
						})
					}
					if !running {
						ui.Box().Style(s.Height(20))
						cardText(l10n.PluginDisabledHint(), 12, 500, theme.Faint)
					}
				})
			})
			widget.FadeTop(view, place, 24)
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.NoShrink(true), s.Background(s.RGBA(255, 255, 255, 0.06)))
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Width(s.Fill), s.NoShrink(true), s.Padding(24, 32, 32, 14)).Children(func() {
				ui.ButtonBase().Label(l10n.PluginUninstallBtn()).OnClick(func() { close(); p.confirmUninstall(c.ID, c.Name, c.Dir) }).Style(
					s.Height(48), s.PaddingX(18), s.Gap(8), s.Radius(24), s.Align(s.Center), theme.FadeColors, widget.Press(0.95),
					s.Background(s.RGBA(229, 72, 77, 0)), s.Hover(s.Background(s.RGBA(229, 72, 77, 0.12))),
				).Children(func() {
					widget.Icon("trash", 16, theme.Error)
					ui.Text(l10n.PluginUninstallBtn()).Style(theme.Text(14, 700, theme.Semi), s.TextColor(theme.Error))
				})
				ui.Spacer()
				if hasForm {
					ui.Row().Style(s.Width(96)).Children(func() {
						widget.Btn(l10n.ActionCancel(), "", widget.BtnL, widget.Secondary, nil, true, close)
					})
					ui.Row().Style(s.Width(96)).Children(func() {
						ready := func() bool { return !saving.Get() }
						ui.DynamicOn(saving.Get, func(busy bool) {
							label := l10n.ActionSave()
							if busy {
								label = l10n.ActionSaving()
							}
							widget.Btn(label, "", widget.BtnL, widget.Primary, ready, true, save)
						})
					})
				} else {
					ui.Row().Style(s.Width(96)).Children(func() {
						widget.Btn(l10n.ActionDone(), "", widget.BtnL, widget.Primary, nil, true, close)
					})
				}
			})
		})
	})
}

// form is the values to save or try: what was typed, without the spaces
// around it.
func form(settings []model.Setting, values map[string]string) map[string]string {
	out := maps.Clone(values)
	for _, x := range settings {
		if x.Type != "boolean" && (x.Type != "select" || len(x.Options) == 0) {
			out[x.Key] = strings.TrimSpace(out[x.Key])
		}
	}
	return out
}

// testRow tries the settings as they are in the dialog, and tells how it
// went beside the button.
func (p *Pages) testRow(c *plugins.Card, values func() map[string]string) {
	type result struct {
		done, ok bool
		text     string
	}
	testing, got := ui.NewSignal(false), ui.NewSignal(result{})
	try := func() {
		testing.Set(true)
		got.Set(result{})
		vals := values()
		var said string
		var err error
		p.Plugins.Background(func() { said, err = p.Plugins.TestSettings(c.ID, vals) }, func() {
			testing.Set(false)
			switch {
			case err != nil:
				got.Set(result{done: true, text: l10n.ErrorText(err)})
			case said == "":
				got.Set(result{done: true, ok: true, text: l10n.PluginTestOk()})
			default:
				got.Set(result{done: true, ok: true, text: said})
			}
		})
	}
	ui.Row().Style(s.Align(s.Start), s.Width(s.Fill)).Children(func() {
		ui.DynamicOn(testing.Get, func(busy bool) {
			label := l10n.PluginTestConnection()
			if busy {
				label = l10n.PluginTesting()
			}
			widget.Btn(label, "link", widget.BtnS, widget.Secondary, func() bool { return !testing.Get() }, false, try)
		})
		ui.DynamicOn(got.Get, func(r result) {
			if !r.done {
				return
			}
			icon, color := "warning", theme.Error
			if r.ok {
				icon, color = "check-circle", theme.Ink
			}
			ui.Row().Style(s.Margin(7, 6, 0, 12), s.NoShrink(true)).Children(func() { widget.Icon(icon, 16, color) })
			ui.Text(r.text).Style(s.MarginTop(6), s.Grow(1), s.MinWidth(0), theme.Text(13, 500, theme.Body),
				s.SingleLine(false), s.MaxLines(4), s.TextColor(color))
		})
	})
}

// settingItem is one setting of a plugin to change.
func (p *Pages) settingItem(x model.Setting, values *ui.Signal[map[string]string], shown *ui.Signal[map[string]bool], set func(k, v string), save func()) {
	label := settingLabel(x)
	help := func() {
		if x.Help != "" {
			ui.Text(x.Help).Style(theme.Text(12, 500, theme.Body), s.SingleLine(false), s.MaxLines(3), s.LineHeight(1.5), s.TextColor(theme.Faint))
		}
	}
	info := func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			cardText(label, 14, 500, theme.Ink)
			help()
		})
	}
	switch {
	case x.Type == "boolean":
		ui.Row().Style(s.Align(s.Center), s.Gap(16), s.Width(s.Fill)).Children(func() {
			info()
			widget.Toggle(label, func() bool { return values.Get()[x.Key] == "true" }, func(on bool) {
				v := ""
				if on {
					v = "true"
				}
				set(x.Key, v)
			})
		})
	case x.Type == "select" && len(x.Options) > 0:
		ui.Row().Style(s.Align(s.Center), s.Gap(16), s.Width(s.Fill)).Children(func() {
			info()
			current := func() string {
				v := values.Get()[x.Key]
				for _, o := range x.Options {
					if o.Value == v {
						if o.Label != "" {
							return o.Label
						}
						return o.Value
					}
				}
				return l10n.StatePleaseSelect()
			}
			unset := func() bool {
				v := values.Get()[x.Key]
				return !slices.ContainsFunc(x.Options, func(o model.SettingOption) bool { return o.Value == v })
			}
			widget.Dropdown(label, func() {
				ui.Row().Style(s.Width(160), s.Height(40), s.PaddingX(16), s.Radius(20), s.Align(s.Center), s.Gap(8),
					s.Background(s.RGBA(255, 255, 255, 0.08)), s.GroupHover(s.Background(s.RGBA(255, 255, 255, 0.12))), theme.FadeColors).
					Children(func() {
						ui.Text(current).Style(theme.Text(14, 500, theme.Body), s.TextColor(theme.Ink), s.When(unset, s.TextColor(theme.Faint)), s.Grow(1), s.MinWidth(0))
						widget.Icon("chevron-down", 16, theme.Muted)
					})
			}, func() []widget.Option {
				var items []widget.Option
				for _, o := range x.Options {
					name := o.Label
					if name == "" {
						name = o.Value
					}
					items = append(items, widget.Option{Label: name, Chosen: values.Peek()[x.Key] == o.Value, Choose: func() { set(x.Key, o.Value) }})
				}
				return items
			})
		})
	default:
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.Row().Style(s.Width(s.Fill)).Children(func() {
				cardText(label, 13, 500, theme.Muted).Style(s.Grow(1))
				if x.Link != "" {
					ui.ButtonBase().Label(l10n.PluginGetIt()).OnClick(func() { p.OpenURL(x.Link) }).Group().Style(s.NoShrink(true)).Children(func() {
						ui.Text(l10n.PluginGetIt()).Style(theme.Text(13, 600, theme.Body), s.TextColor(theme.Accent), s.GroupHover(s.TextColor(theme.Ink)))
					})
				}
			})
			text := ui.NewSignal(ui.Untrack(values.Get)[x.Key])
			ui.Watch(text.Get, func(v, _ string) { set(x.Key, v) })
			secret := x.Type == "password"
			var field ui.Element
			widget.FieldShell(40, func() { field.Focus() }, func() {
				in := ui.TextInputBase(text).OnSubmit(save)
				if secret {
					in = in.Password(func() bool { return !shown.Get()[x.Key] })
				}
				field = in.Label(label).Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Align(s.Center),
					theme.Text(14, 500, theme.Body), theme.Field, s.TextColor(theme.Ink))
				if secret {
					eye(func() bool { return shown.Get()[x.Key] }, func(on bool) {
						next := maps.Clone(shown.Peek())
						next[x.Key] = on
						shown.Set(next)
					})
				}
			}).Style(s.MarginTop(8))
			if x.Help != "" {
				ui.Box().Style(s.Height(6))
				help()
			}
		})
	}
}

// eye shows what is typed in the field of a password it is at the end of, or
// hides it again.
func eye(shows func() bool, show func(bool)) {
	ui.DynamicOn(shows, func(on bool) {
		icon, tip := "eye", l10n.ActionShow()
		if on {
			icon, tip = "eye-off", l10n.ActionHide()
		}
		ui.ButtonBase().Label(tip).OnClick(func() { show(!on) }).Group().Style(s.NoShrink(true), s.MarginLeft(8)).Children(func() {
			widget.Icon(icon, 16, theme.Muted).Style(s.GroupHover(s.TextColor(theme.Ink)))
		})
	})
}
