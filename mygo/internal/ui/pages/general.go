package pages

import (
	"fmt"
	"math"
	"runtime"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// SwatchColors are the accent colors of settings.Swatches, as Flutter's dark
// ones.
var SwatchColors = []s.Color{
	s.Hex("#D6B0FA"), s.Hex("#8EC5FF"), s.Hex("#8FE3C0"), s.Hex("#F6C453"), s.Hex("#FF9EB5"), s.Hex("#FF9A5C"),
}

// goos is the system the app runs on; tests set it to show what each one
// shows.
var goos = runtime.GOOS

// generalTab is the general settings, in two columns as Flutter's.
func (p *Pages) generalTab() {
	ui.Row().Style(s.MaxWidth(1048), s.Width(s.Fill), s.Gap(24), s.Align(s.Start)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(28)).Children(func() {
			if p.Settings != nil {
				settingsSection(l10n.SettingsAppearance(), p.appearance)
				settingsSection(l10n.SettingsLyrics(), p.lyricsChoices)
			}
			settingsSection(l10n.SettingsStorage(), p.storage)
		})
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(28)).Children(func() {
			if p.Settings != nil {
				settingsSection(l10n.SettingsPlayback(), p.playbackChoices)
			}
			if p.Playback != nil {
				settingsSection(l10n.SettingsEqualizer(), p.equalizer)
			}
		})
	})
}

// settingsSection is a title over a card.
func settingsSection(title string, body func()) {
	section := ui.Column().Style(s.Width(s.Fill), s.Gap(10))
	widget.ComeIn(section, 0)
	section.Children(func() {
		ui.Text(title).Style(theme.Text(20, 700, theme.Semi), s.TextColor(theme.Ink))
		ui.Column().Style(s.Width(s.Fill), s.PaddingX(24), s.Radius(24), s.Background(theme.Surface)).Children(body)
	})
}

func settingsRule() { ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(theme.Line)) }

// settingsRow is a label, with a hint under it, and what sets it on the right.
func settingsRow(height float32, label, hint string, info func(), right func()) {
	ui.Row().Style(s.Height(height), s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Justify(s.Center), s.Gap(4)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
				ui.Text(label).Style(s.MinWidth(0), theme.Text(15, 700, theme.Body), s.TextColor(theme.Ink))
				if info != nil {
					ui.ButtonBase().Label(label).OnClick(info).Group().Style(s.NoShrink(true)).Children(func() {
						ui.Box().Style(s.TextColor(theme.Faint), s.GroupHover(s.TextColor(theme.Ink))).Children(func() {
							widget.Icon("info", 16, theme.Faint)
						})
					})
				}
			})
			if hint != "" {
				ui.Text(hint).Style(theme.Text(12, 500, theme.Body), s.TextColor(theme.Faint))
			}
		})
		right()
	})
}

// pick is a pill that opens a dropdown of choices, as Flutter's _Pick.
func pick(label string, current func() string, options func() []widget.Option) {
	widget.Dropdown(label, func() {
		ui.Row().Style(
			s.Width(172), s.Height(40), s.PaddingX(16), s.Radius(20), s.Align(s.Center),
			s.Background(s.RGBA(255, 255, 255, 0.08)), s.GroupHover(s.Background(s.RGBA(255, 255, 255, 0.12))), theme.FadeColors,
		).Children(func() {
			ui.Text(current).Style(s.Grow(1), s.MinWidth(0), theme.Text(13, 700, theme.Semi), s.TextColor(theme.Ink))
			widget.Icon("chevron-down", 16, theme.Muted)
		})
	}, options).Style(s.NoShrink(true))
}

func swatchNames() []string {
	return []string{l10n.SwatchLilac(), l10n.SwatchSky(), l10n.SwatchMint(), l10n.SwatchSun(), l10n.SwatchRose(), l10n.SwatchFlame()}
}

func languageName(code string) string {
	if code == l10n.System {
		return l10n.LangSystem()
	}
	for _, l := range l10n.Languages {
		if l.Code == code {
			return l.Native
		}
	}
	return code
}

func libraryTabName(tab string) string {
	switch tab {
	case "songs":
		return l10n.TabSongs()
	case "playlists":
		return l10n.TabPlaylists()
	case "artists":
		return l10n.TabArtists()
	case "folders":
		return l10n.TabFolders()
	}
	return l10n.TabAlbums()
}

// appearance is the accent color, the language and where the library opens.
func (p *Pages) appearance() {
	set := p.Settings
	ui.Box().Style(s.PaddingY(10), s.Width(s.Fill)).Children(func() {
		settingsRow(52, l10n.SettingsAccentColor(), "", nil, func() {
			ui.Row().Style(s.Gap(6), s.NoShrink(true)).Children(func() {
				for i, c := range SwatchColors {
					name := swatchNames()[i]
					on := func() bool { return set.Swatch() == i }
					ui.ButtonBase().Label(name).AccessSelected(on).OnClick(func() { set.SetSwatch(i) }).Group().Children(func() {
						ui.Row().Style(
							s.Size(32), s.Radius(16), s.Align(s.Center), s.Justify(s.Center),
							s.BorderWidth(2), s.BorderColor(theme.Clear(theme.Ink)), s.When(on, s.BorderColor(theme.Ink)), theme.FadeColors,
						).Children(func() {
							ui.Box().Style(
								s.Size(24), s.Radius(12), s.Background(c),
								s.GroupHover(s.Scale(1.12)), s.When(on, s.GroupHover(s.Scale(1))),
								ui.Animate(&ui.Transition{Pose: true, Animation: theme.Curve(260*time.Millisecond, theme.Springy(0.3))}),
							)
						})
					})
				}
			})
		})
	})
	settingsRule()
	settingsRow(64, l10n.SettingsLanguage(), "", nil, func() {
		pick(l10n.SettingsLanguage(), func() string { return languageName(set.Lang()) }, func() []widget.Option {
			var items []widget.Option
			for _, l := range l10n.Languages {
				items = append(items, widget.Option{Label: languageName(l.Code), Chosen: set.Lang() == l.Code, Choose: func() { set.SetLang(l.Code) }})
			}
			return items
		})
	})
	settingsRule()
	settingsRow(64, l10n.SettingsLibraryDefaultPage(), "", nil, func() {
		current := func() string { return p.library.visibleTab(set.LibraryDefaultTab()) }
		pick(l10n.SettingsLibraryDefaultPage(), func() string { return libraryTabName(current()) }, func() []widget.Option {
			var items []widget.Option
			chosen := current()
			for _, tab := range settings.LibraryTabs {
				if p.library.visibleTab(tab) != tab {
					continue
				}
				items = append(items, widget.Option{Label: libraryTabName(tab), Chosen: chosen == tab, Choose: func() {
					set.SetLibraryDefaultTab(tab)
					p.Navigation.SetLibraryTab(tab)
				}})
			}
			return items
		})
	})
	settingsRule()
	settingsRow(64, l10n.SettingsLibraryFolders(), "", nil, func() {
		widget.Toggle(l10n.SettingsLibraryFolders(), func() bool { return set.On(settings.ShowLibraryFolders) }, func(v bool) { set.Set(settings.ShowLibraryFolders, v) })
	})
	settingsRule()
	settingsRow(70, l10n.SettingsDynamicBackdrop(), l10n.SettingsDynamicBackdropHint(), nil, func() {
		widget.Toggle(l10n.SettingsDynamicBackdrop(), func() bool { return set.On(settings.DynamicBackdrop) }, func(v bool) { set.Set(settings.DynamicBackdrop, v) })
	})
}

func lyricFontName(font settings.LyricFont) string {
	if font == settings.LyricFontStandard {
		return l10n.LyricFontStandard()
	}
	return l10n.LyricFontWide()
}

// lyricsChoices are the font of the main lyrics and whether the mini player
// always shows the line sung.
func (p *Pages) lyricsChoices() {
	set := p.Settings
	settingsRow(70, l10n.LyricsSource(), l10n.LyricsSourceHint(), nil, func() {
		pick(l10n.LyricsSource(), func() string {
			id := set.LyricsProvider()
			if p.Plugins != nil {
				p.Plugins.Watch()
				for _, v := range p.Plugins.LyricsProviders() {
					if v.ID == id {
						return v.Name
					}
				}
			}
			// Disabled or removed providers resolve to the original, not another plugin.
			return l10n.LyricsOriginal()
		}, func() []widget.Option {
			id := set.LyricsProvider()
			opts := []widget.Option{{Label: l10n.LyricsOriginal(), Chosen: id == "", Choose: func() { set.SetLyricsProvider("") }}}
			if p.Plugins != nil {
				for _, v := range p.Plugins.LyricsProviders() {
					opts = append(opts, widget.Option{Label: v.Name, Chosen: v.ID == id, Choose: func() { set.SetLyricsProvider(v.ID) }})
				}
			}
			return opts
		})
	})
	settingsRule()
	name := func(d model.LyricDisplay) string {
		switch d {
		case model.LyricOriginal:
			return l10n.LyricOriginalOnly()
		case model.LyricTranslation:
			return l10n.LyricTranslationOnly()
		default:
			return l10n.LyricBoth()
		}
	}
	settingsRow(64, l10n.LyricDisplayContent(), "", nil, func() {
		pick(l10n.LyricDisplayContent(), func() string { return name(set.LyricDisplay()) }, func() []widget.Option {
			var opts []widget.Option
			for _, d := range []model.LyricDisplay{model.LyricOriginal, model.LyricBoth, model.LyricTranslation} {
				opts = append(opts, widget.Option{Label: name(d), Chosen: d == set.LyricDisplay(), Choose: func() { set.SetLyricDisplay(d) }})
			}
			return opts
		})
	})
	settingsRule()
	ui.Row().Style(s.Height(56), s.Width(s.Fill), s.Align(s.Center)).Children(func() {
		ui.Text(l10n.SettingsMiniLyric()).Style(s.Grow(1), s.MinWidth(0), theme.Text(13, 600, theme.Body), s.TextColor(theme.Muted))
		widget.Toggle(l10n.SettingsMiniLyric(), func() bool { return set.On(settings.MiniLyric) }, func(v bool) { set.Set(settings.MiniLyric, v) })
	})
	settingsRule()
	settingsRow(64, l10n.SettingsLyricFont(), "", nil, func() {
		pick(l10n.SettingsLyricFont(), func() string { return lyricFontName(set.LyricFont()) }, func() []widget.Option {
			var items []widget.Option
			for _, font := range []settings.LyricFont{settings.LyricFontWide, settings.LyricFontStandard} {
				items = append(items, widget.Option{Label: lyricFontName(font), Chosen: set.LyricFont() == font, Choose: func() { set.SetLyricFont(font) }})
			}
			return items
		})
	})
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(42), s.MarginBottom(16), s.PaddingX(12), s.Align(s.Center),
		s.Radius(10), s.Background(s.RGBA(255, 255, 255, 0.05)),
	).Children(func() {
		ui.Text(l10n.LyricFontPreview()).Style(s.Grow(1), s.MinWidth(0), s.TextColor(theme.White),
			s.Dynamic(func() s.Attr { return theme.LyricText(23, set.LyricFont() == settings.LyricFontStandard) }),
		)
	})
}

func gainModeName(m model.GainMode) string {
	switch m {
	case model.GainOff:
		return l10n.GainModeOff()
	case model.GainTrack:
		return l10n.GainModeTrack()
	case model.GainAlbum:
		return l10n.GainModeAlbum()
	}
	return l10n.GainModeSmart()
}

// playbackChoices are what the app does around playing, and ReplayGain.
func (p *Pages) playbackChoices() {
	set := p.Settings
	toggle := func(label, hint string, t settings.Toggle) {
		settingsRow(66, label, hint, nil, func() {
			widget.Toggle(label, func() bool { return set.On(t) }, func(v bool) { set.Set(t, v) })
		})
	}
	toggle(l10n.SettingsKeepRunning(), "", settings.KeepRunning)
	toggle(l10n.SettingsTrackChangeNotification(), "", settings.TrackChangeNotification)
	if goos == "darwin" {
		toggle(l10n.SettingsDynamicIsland(), l10n.SettingsDynamicIslandHint(), settings.DynamicIsland)
		settingsRow(64, l10n.IslandDisplay(), "", nil, func() {
			label := func(primary bool) string {
				if primary {
					return l10n.IslandPrimary()
				}
				return l10n.IslandPreferNotch()
			}
			pick(l10n.IslandDisplay(), func() string { return label(set.IslandPrimaryDisplay()) }, func() []widget.Option {
				var opts []widget.Option
				for _, primary := range []bool{false, true} {
					opts = append(opts, widget.Option{Label: label(primary), Chosen: set.IslandPrimaryDisplay() == primary, Choose: func() { set.SetIslandPrimaryDisplay(primary) }})
				}
				return opts
			})
		})
		toggle(l10n.SettingsDockArt(), "", settings.DockArt)
	}
	settingsRule()
	if p.Playback == nil {
		return
	}
	info := ui.NewSignal(false)
	settingsRow(66, l10n.SettingsReplayGain(), "", func() { info.Set(true) }, func() {
		pick(l10n.SettingsReplayGain(), func() string { return gainModeName(p.Playback.GainMode().Get()) }, func() []widget.Option {
			var items []widget.Option
			for _, m := range []model.GainMode{model.GainOff, model.GainTrack, model.GainAlbum, model.GainSmart} {
				items = append(items, widget.Option{Label: gainModeName(m), Chosen: gainModeName(p.Playback.GainMode().Peek()) == gainModeName(m), Choose: func() { p.Playback.SetGainMode(m) }})
			}
			return items
		})
	})
	widget.DialogCard(info, l10n.SettingsReplayGain(), 480, func() {
		muted := func(text string, size, height float32, c s.Color) {
			ui.Text(text).Style(theme.Text(size, 500, theme.Body), s.LineHeight(height/size), s.SingleLine(false), s.TextColor(c), s.Width(s.Fill))
		}
		ui.Text(l10n.SettingsReplayGainHint()).Style(theme.Text(14, 500, theme.Body), s.TextColor(theme.Muted), s.MaxWidth(s.Fill))
		for _, row := range []struct {
			mode model.GainMode
			info string
		}{
			{model.GainSmart, l10n.GainModeSmartInfo()}, {model.GainTrack, l10n.GainModeTrackInfo()},
			{model.GainAlbum, l10n.GainModeAlbumInfo()}, {model.GainOff, l10n.GainModeOffInfo()},
		} {
			ui.Text(gainModeName(row.mode)).Style(s.MarginTop(18), theme.Text(14, 700, theme.Body), s.TextColor(theme.Ink))
			ui.Box().Style(s.MarginTop(4), s.Width(s.Fill)).Children(func() { muted(row.info, 14, 22, theme.Muted) })
		}
		ui.Box().Style(s.MarginTop(20), s.Width(s.Fill)).Children(func() { muted(l10n.GainModeNote(), 12, 18, theme.Faint) })
	})
}

var eqPresets = []string{model.PresetFlat, "pop", "rock", "vocal", "bassBoost", "trebleBoost", "classical", "jazz", "electronic", model.PresetCustom}

func eqPresetName(name string) string {
	switch name {
	case "pop":
		return l10n.EqPresetPop()
	case "rock":
		return l10n.EqPresetRock()
	case "vocal":
		return l10n.EqPresetVocal()
	case "bassBoost":
		return l10n.EqPresetBassBoost()
	case "trebleBoost":
		return l10n.EqPresetTrebleBoost()
	case "classical":
		return l10n.EqPresetClassical()
	case "jazz":
		return l10n.EqPresetJazz()
	case "electronic":
		return l10n.EqPresetElectronic()
	case model.PresetCustom:
		return l10n.EqPresetCustom()
	}
	return l10n.EqPresetFlat()
}

// shownGains are the gains the bands show: those of the preset, even while
// the equalizer is off.
func shownGains(e model.Equalizer) model.Gains {
	if e.Preset == model.PresetCustom {
		return e.Custom
	}
	return model.EqualizerPresets[e.Preset]
}

// equalizer is the preset and the switch, over the ten bands.
func (p *Pages) equalizer() {
	pb := p.Playback
	eq := pb.Equalizer()
	ui.Row().Style(s.Height(72), s.Width(s.Fill), s.Align(s.Center)).Children(func() {
		pick(l10n.SettingsEqualizer(), func() string { return eqPresetName(eq.Get().Preset) }, func() []widget.Option {
			var items []widget.Option
			for _, name := range eqPresets {
				items = append(items, widget.Option{Label: eqPresetName(name), Chosen: eqPresetName(eq.Peek().Preset) == eqPresetName(name), Choose: func() {
					e := eq.Peek()
					e.Preset, e.Enabled = name, true
					pb.SetEqualizer(e)
				}})
			}
			return items
		})
		ui.Spacer()
		ui.Show(func() bool { e := eq.Get(); return e.Enabled && shownGains(e) != model.Gains{} }, func() {
			ui.ButtonBase().Label(l10n.ActionReset()).OnClick(func() {
				e := eq.Peek()
				e.Preset, e.Custom = model.PresetFlat, model.Gains{}
				pb.SetEqualizer(e)
			}).Group().Style(s.MarginRight(12)).Children(func() {
				ui.Row().Style(
					s.Height(32), s.PaddingX(12), s.Radius(16), s.Align(s.Center),
					s.Background(theme.Clear(theme.Hover)), s.GroupHover(s.Background(theme.Hover)), theme.FadeColors,
				).Children(func() {
					ui.Text(l10n.ActionReset()).Style(theme.Text(13, 700, theme.Body), s.TextColor(theme.Muted))
				})
			})
		})
		widget.Toggle(l10n.SettingsEqualizer(), func() bool { return eq.Get().Enabled }, func(v bool) {
			e := eq.Peek()
			e.Enabled = v
			pb.SetEqualizer(e)
		})
	})
	settingsRule()
	on := func() bool { return eq.Get().Enabled }
	ui.Row().Style(
		s.Padding(18, 0, 16, 0), s.Width(s.Fill), s.Justify(s.SpaceBetween),
		s.Opacity(0.4), s.When(on, s.Opacity(1)),
		ui.Animate(&ui.Transition{Opacity: true, Animation: theme.Curve(160*time.Millisecond, ui.Linear)}),
	).IgnoreInput(func() bool { return !on() }).Children(func() {
		for i := range model.EqualizerBands {
			eqBand(i, func() float64 { return shownGains(eq.Get())[i] }, func(db float64) {
				e := eq.Peek()
				g := shownGains(e)
				g[i] = db
				e.Preset, e.Custom = model.PresetCustom, g
				pb.SetEqualizer(e)
			})
		}
	})
}

const (
	eqBandHeight = 160
	eqBandWidth  = 28
	// eqTrackpadStep is how far a touchpad moves for each half decibel.
	eqTrackpadStep = 20
)

func clampDB(v float64) float64 { return min(max(v, -model.MaxGain), model.MaxGain) }

func dbLabel(db float64) string {
	if db == 0 {
		return "0"
	}
	sign := ""
	if db > 0 {
		sign = "+"
	}
	if db == math.Round(db) {
		return sign + strconv.Itoa(int(db))
	}
	return sign + strconv.FormatFloat(db, 'f', 1, 64)
}

func bandLabel(hz int) string {
	if hz >= 1000 {
		return fmt.Sprintf("%dk", hz/1000)
	}
	return strconv.Itoa(hz)
}

// eqBand is one band: a bar filled up or down from 0 dB. A drag, a click or
// the wheel sets it, in half decibels; a double click sets it back to 0.
func eqBand(i int, db func() float64, set func(float64)) {
	dragging := ui.NewSignal(false)
	pressed, from := false, float32(0)
	var travel float64
	at := func(y float32) {
		v := (1-float64(y)/eqBandHeight)*2*model.MaxGain - model.MaxGain
		if snapped := clampDB(math.Round(v*2) / 2); snapped != db() {
			set(snapped)
		}
	}
	step := func(n int) {
		if v := clampDB(ui.Untrack(db) + float64(n)*0.5); v != ui.Untrack(db) {
			set(v)
		}
	}
	ui.Column().Style(s.Align(s.Center), s.MinWidth(0), s.Shrink(1)).Children(func() {
		ui.Text(func() string { return dbLabel(db()) }).Style(
			s.Width(40), s.TextAlign(s.Center), theme.Text(12, 700, theme.Body), theme.Digits,
			s.TextColor(theme.Muted), s.When(dragging.Get, s.TextColor(theme.Ink)),
		)
		hz := model.EqualizerBands[i]
		bar := ui.Box().Role(ui.RoleSlider).Label(bandLabel(hz)).Range(-model.MaxGain, model.MaxGain, db).Value(func() string { return dbLabel(db()) }).
			Style(s.MarginTop(8), s.Width(eqBandWidth), s.Height(eqBandHeight), s.Radius(12), s.Background(s.RGBA(255, 255, 255, 0.06)), s.Cursor(s.CursorPointer))
		bar.Draw(func(pt *ui.Painter, r ui.Rect) {
			v := ui.Untrack(db)
			mid := r.H / 2
			edge := mid - float32(v/model.MaxGain)*mid
			pt.Clip(r, 12, func() {
				pt.Fill(ui.Rect{X: r.X, Y: r.Y + mid - 0.5, W: r.W, H: 1}, theme.Line, 0)
				top, h := min(edge, mid), float32(math.Abs(float64(edge-mid)))
				pt.Fill(ui.Rect{X: r.X, Y: r.Y + top, W: r.W, H: h}, s.RGBA(255, 255, 255, 0.18), 0)
				if dragging.Peek() {
					pt.Fill(ui.Rect{X: r.X + 6, Y: r.Y + edge - 1, W: r.W - 12, H: 2}, theme.Accent, 1)
				}
			})
		}).OnPointer(func(e ui.PointerEvent) {
			if e.Button != 0 {
				return
			}
			switch e.Kind {
			case ui.PointerPress:
				if e.Clicks >= 2 {
					set(0)
					return
				}
				pressed, from = true, e.Y
			case ui.PointerMove:
				if pressed && !dragging.Peek() && max(e.Y-from, from-e.Y) > 1 {
					dragging.Set(true)
				}
				if dragging.Peek() {
					at(e.Y)
				}
			case ui.PointerRelease:
				if pressed && !dragging.Peek() {
					at(e.Y)
				}
				pressed = false
				dragging.Set(false)
			case ui.PointerCancel:
				pressed = false
				dragging.Set(false)
			}
		}).OnScroll(func(e ui.ScrollEvent) bool {
			if e.DY == 0 {
				return false
			}
			if !e.Precise {
				if e.DY < 0 {
					step(1)
				} else {
					step(-1)
				}
				return true
			}
			up := float64(-e.DY)
			if travel != 0 && (travel > 0) != (up > 0) {
				travel = 0
			}
			travel += up
			if n := int(travel / eqTrackpadStep); n != 0 {
				travel -= float64(n) * eqTrackpadStep
				step(n)
			}
			return true
		})
		ui.Watch(db, func(float64, float64) { bar.Repaint() })
		ui.Watch(dragging.Get, func(bool, bool) { bar.Repaint() })
		ui.Text(bandLabel(hz)).Style(s.MarginTop(8), theme.Text(12, 600, theme.Body), theme.Digits, s.TextColor(theme.Faint))
	})
}
