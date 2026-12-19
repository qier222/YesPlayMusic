package pages

import (
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/shortcuts"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/assets"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

var (
	keycapFill   = s.Hex("#232328")
	conflictText = s.Hex("#FF6B81")
	conflictRed  = s.Hex("#E5484D")
	// MediaKeys tells whether the system's media keys reach the app.
	MediaKeys = true
)

// ShortcutLabel is what an action is called.
func ShortcutLabel(a shortcuts.Action) string {
	switch a {
	case shortcuts.ShowMainWindow:
		return l10n.ShortcutShowMainWindow()
	case shortcuts.PlayPause:
		return l10n.ShortcutPlayPause()
	case shortcuts.Next:
		return l10n.ActionNext()
	case shortcuts.Prev:
		return l10n.ActionPrevious()
	case shortcuts.VolumeUp:
		return l10n.ShortcutVolumeUp()
	case shortcuts.VolumeDown:
		return l10n.ShortcutVolumeDown()
	case shortcuts.Mute:
		return l10n.ShortcutMute()
	case shortcuts.LikeCurrent:
		return l10n.ShortcutLikeCurrent()
	}
	return l10n.ShortcutOpenSearch()
}

func scopeLabel(scope shortcuts.Scope) string {
	if scope == shortcuts.GlobalScope {
		return l10n.ShortcutScopeGlobal()
	}
	return l10n.ShortcutScopeApp()
}

// shortcutsTab is the shortcuts in the window and across the system, and
// the media keys.
func (p *Pages) shortcutsTab() {
	sc := p.Shortcuts
	if sc == nil {
		return
	}
	reset := ui.NewSignal(0)
	ui.Row().Style(s.Width(s.Fill), s.Gap(24), s.Align(s.Start), s.Wrap(true)).Children(func() {
		table := ui.Column().Style(s.Width(664), s.NoShrink(true))
		widget.ComeIn(table, 0)
		table.Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Text(l10n.SettingsShortcuts()).Style(s.Grow(1), theme.Text(20, 700, theme.Semi), s.TextColor(theme.Ink))
				widget.Btn(l10n.ShortcutResetDefaults(), "", widget.BtnS, widget.Secondary, nil, false, func() {
					reset.Set(reset.Peek() + 1)
					sc.Reset()
				})
			})
			ui.Row().Style(
				s.Width(s.Fill), s.Height(68), s.MarginTop(10), s.PaddingX(24), s.Radius(24), s.Background(theme.Surface), s.Align(s.Center),
			).Children(func() {
				ui.Text(l10n.ShortcutEnableGlobal()).Style(s.Grow(1), theme.Text(15, 600, theme.Body), s.TextColor(theme.Ink))
				widget.Toggle(l10n.ShortcutEnableGlobal(), func() bool { return sc.Config().GlobalEnabled }, sc.SetGlobalEnabled)
			})
			ui.Column().Style(s.Width(s.Fill), s.MarginTop(16), s.Padding(6, 24), s.Radius(24), s.Background(theme.Surface)).Children(func() {
				ui.Row().Style(s.Height(40), s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					head := func(t string, grow bool) {
						el := ui.Text(t).Style(theme.Text(12, 600, theme.Body), s.TextColor(theme.Faint))
						if grow {
							el.Style(s.Grow(1), s.MinWidth(0))
						} else {
							el.Style(s.Width(196), s.NoShrink(true))
						}
					}
					head(l10n.ShortcutColumnAction(), true)
					head(l10n.ShortcutScopeApp(), false)
					head(l10n.ShortcutScopeGlobal(), false)
				})
				settingsRule()
				for i, a := range shortcuts.Actions {
					if i > 0 {
						settingsRule()
					}
					ui.Row().Style(s.Height(56), s.Width(s.Fill), s.Align(s.Center)).Children(func() {
						ui.Text(ShortcutLabel(a)).Style(s.Grow(1), s.MinWidth(0), theme.Text(14, 600, theme.Body), s.TextColor(theme.Ink))
						for _, scope := range []shortcuts.Scope{shortcuts.AppScope, shortcuts.GlobalScope} {
							ui.Row().Style(s.Width(196), s.NoShrink(true), s.Align(s.Center)).Children(func() {
								if a.Supports(scope) {
									p.shortcutSlot(sc, scope, a, reset.Get)
								}
							})
						}
					})
				}
			})
		})
		if MediaKeys {
			media := ui.Column().Style(s.Width(360), s.NoShrink(true), s.Gap(10))
			widget.ComeIn(media, 0)
			media.Children(func() {
				ui.Text(l10n.ShortcutGroupMediaKeys()).Style(theme.Text(20, 700, theme.Semi), s.TextColor(theme.Ink))
				ui.Row().Style(s.Width(s.Fill), s.Height(68), s.PaddingX(24), s.Radius(24), s.Background(theme.Surface), s.Align(s.Center), s.Gap(12)).
					Children(func() {
						ui.Text(l10n.ShortcutMediaKeysLabel()).Style(s.Grow(1), s.MinWidth(0), theme.Text(14, 600, theme.Body), s.TextColor(theme.Ink))
						ui.Row().Style(s.Gap(6), s.NoShrink(true)).Children(func() {
							for _, icon := range []string{"previous", "play", "next"} {
								ui.Row().Style(keycapLook(7, 0.08, s.Size(26), s.Justify(s.Center))...).Children(func() {
									ui.Icon(assets.Icon(icon, 16)).Style(s.Size(15), s.TextColor(theme.Ink))
								})
							}
						})
					})
			})
		}
	})
}

func keycapLook(radius, edge float32, more ...s.Attr) []s.Attr {
	return append([]s.Attr{s.Radius(radius), s.Background(keycapFill), s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, edge)), s.Align(s.Center)}, more...)
}

// keycapSize is how keycaps look: in the table, and large in the editor.
type keycapSize struct{ height, radius, edge, font, single, padX, gap float32 }

var (
	tableKeycap  = keycapSize{height: 26, radius: 7, edge: 0.08, font: 12, single: 13, padX: 9, gap: 5}
	editorKeycap = keycapSize{height: 40, radius: 10, edge: 0.10, font: 14, single: 17, padX: 13, gap: 8}
)

func keycaps(labels []string, k keycapSize) {
	ui.Row().Style(s.Gap(k.gap), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		for _, label := range labels {
			cap := ui.Row().Style(keycapLook(k.radius, k.edge, s.Height(k.height), s.MinWidth(k.height), s.Justify(s.Center))...)
			size := k.single
			if utf8.RuneCountInString(label) != 1 {
				cap.Style(s.PaddingX(k.padX))
				size = k.font
			}
			cap.Children(func() { ui.Text(label).Style(theme.Text(size, 600, theme.Body), s.TextColor(theme.Ink)) })
		}
	})
}

// shortcutSlot is a binding in the table, which opens its editor. reset
// changes as all bindings go back to the defaults, which closes it.
func (p *Pages) shortcutSlot(sc *shortcuts.Service, scope shortcuts.Scope, a shortcuts.Action, reset func() int) {
	open := ui.NewSignal(false)
	ui.Watch(open.Get, func(on, _ bool) { sc.SetEditing(on) })
	ui.Watch(reset, func(_, _ int) { open.Set(false) })
	off := func() bool { enabled := sc.Config().GlobalEnabled; return scope == shortcuts.GlobalScope && !enabled }
	ui.Watch(off, func(off, _ bool) {
		if off {
			open.Set(false)
		}
	})
	// Unset, the dashed slot fills its column, as Flutter's aligned
	// Container does; a binding keeps to its keycaps.
	unset := func() bool { return sc.Config().Binding(scope, a) == nil }
	slot := ui.ButtonBase().Label(ShortcutLabel(a)+" · "+scopeLabel(scope)).Disabled(off).Group().
		OnClick(func() { open.Set(!open.Peek()) }).
		Style(s.When(off, s.Opacity(0.35)), s.When(unset, s.Width(s.Fill)))
	slot.Children(func() {
		ui.DynamicOn(func() *shortcuts.Binding {
			if b := sc.Config().Binding(scope, a); b != nil {
				c := *b
				return &c
			}
			return nil
		}, func(b *shortcuts.Binding) {
			if b == nil {
				ui.Row().Style(
					s.Height(28), s.Width(s.Fill), s.PaddingX(12), s.Radius(8), s.Align(s.Center), s.Justify(s.Center), s.BorderWidth(1), s.BorderStyle(s.Dashed),
					s.BorderColor(s.RGBA(255, 255, 255, 0.14)), s.TextColor(theme.Faint), theme.FadeColors,
					s.GroupHover(s.BorderColor(s.RGBA(255, 255, 255, 0.28)), s.TextColor(theme.Muted)),
					s.When(open.Get, s.BorderColor(theme.Accent), s.BorderWidth(1.5), s.Background(theme.Accent.Alpha(0.10)), s.TextColor(theme.Accent),
						s.GroupHover(s.BorderColor(theme.Accent), s.TextColor(theme.Accent))),
				).Children(func() {
					ui.Text(l10n.ShortcutUnset()).Style(theme.Text(12, 600, theme.Body))
				})
				return
			}
			ui.Row().Style(
				s.Padding(5, 7), s.Radius(10), s.Align(s.Center), theme.FadeColors,
				s.GroupHover(s.Background(s.RGBA(255, 255, 255, 0.06))),
				s.When(open.Get, s.BorderWidth(1.5), s.Background(theme.Accent.Alpha(0.10)), s.BorderColor(theme.Accent), s.GroupHover(s.Background(theme.Accent.Alpha(0.10)))),
			).Children(func() {
				keycaps(b.Caps(sc.Mac(), l10n.ShortcutSpaceKey()), tableKeycap)
				clear := ui.ButtonBase().Label(l10n.ShortcutClear()).OnClick(func() { sc.Set(scope, a, nil, false) }).Group().
					Style(s.Width(0), s.Height(18), s.Overflow(s.Clip), s.GroupHover(s.Width(18), s.MarginLeft(8)), s.When(open.Get, s.GroupHover(s.Width(0), s.MarginLeft(0))))
				clear.Children(func() {
					ui.Row().Style(s.Size(18), s.Radius(9), s.Align(s.Center), s.Justify(s.Center), s.TextColor(theme.Muted),
						s.GroupHover(s.Background(s.RGBA(255, 255, 255, 0.12)), s.TextColor(theme.Ink))).Children(func() {
						ui.Icon(assets.Icon("close", 16)).Style(s.Size(12))
					})
				})
			})
		})
	})
	ui.PopoverBase(slot, open, func(panel ui.Element) {
		panel.Style(
			s.Width(348), s.Padding(19, 21, 17, 21), s.Radius(20), s.Background(s.Hex("#1C1C20")),
			s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.10)),
			s.Shadow(s.BoxShadow{Y: 12, Blur: 38, Color: s.RGBA(0, 0, 0, 0.55)}),
			s.Y(func() float32 {
				return editorShift(slot.LayoutBounds(), panel.Size().Get().Height, ui.Current().Size().Get().Height)
			}),
		)
		shortcutEditor(sc, scope, a, func() { open.Set(false) })
	}, ui.Placement{Side: ui.SideLeft, Align: s.Center, Offset: editorGap, EdgeMargin: editorMargin})
}

const editorGap, editorMargin = 10, 16

// editorShift moves the editor from the middle of its slot, where the
// placement has it, to have the slot at 0.42 of its height.
func editorShift(slot ui.Rect, height, window float32) float32 {
	at := func(part float32) float32 {
		return max(min(slot.Y+slot.H/2-height*part, window-editorMargin-height), editorMargin)
	}
	return at(0.42) - at(0.5)
}

type draft struct {
	Ctrl, Alt, Shift, Meta bool
	Key                    string
	More                   bool
}

// shortcutEditor picks the modifiers and the main key of a binding, from
// the keys shown or the keyboard.
func shortcutEditor(sc *shortcuts.Service, scope shortcuts.Scope, a shortcuts.Action, close func()) {
	var start draft
	if b := sc.Peek().Binding(scope, a); b != nil {
		start = draft{Ctrl: b.Ctrl, Alt: b.Alt, Shift: b.Shift, Meta: b.Meta, Key: b.Key}
		if k, ok := shortcuts.KeyByID(b.Key); ok {
			start.More = k.More
		}
	}
	d := ui.NewSignal(start)
	edit := func(fn func(*draft)) {
		v := d.Peek()
		fn(&v)
		d.Set(v)
	}
	binding := func() (shortcuts.Binding, bool) {
		v := d.Get()
		b := shortcuts.Binding{Key: v.Key, Ctrl: v.Ctrl, Alt: v.Alt, Shift: v.Shift, Meta: v.Meta}
		return b, v.Key != "" && (scope != shortcuts.GlobalScope || b.HasModifier())
	}
	conflict := func() (shortcuts.Action, bool) {
		b, ok := binding()
		if !ok {
			return "", false
		}
		return sc.Config().Conflict(scope, b, a)
	}
	confirm := func() {
		b, ok := binding()
		if !ok {
			return
		}
		_, replace := conflict()
		sc.Set(scope, a, &b, replace)
		close()
	}
	keyOf := map[ui.Key]string{}
	for id, k := range ShortcutKeys {
		keyOf[k] = id
	}
	ui.Column().Label(l10n.SettingsShortcuts()).Focusable().AutoFocus().OnKey(func(k ui.KeyEvent) bool {
		if k.Key == ui.KeyEscape {
			close()
			return true
		}
		id, ok := keyOf[k.Key]
		if !ok {
			return false
		}
		key, _ := shortcuts.KeyByID(id)
		edit(func(v *draft) { v.Key, v.More = id, key.More })
		return true
	}).Style(s.Width(s.Fill)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text(ShortcutLabel(a)).Style(s.Grow(1), theme.Text(16, 700, theme.Body), s.TextColor(theme.Ink))
			ui.Text(scopeLabel(scope)).Style(theme.Text(13, 500, theme.Body), s.TextColor(theme.Faint))
		})
		ui.Row().Style(s.Width(s.Fill), s.Height(76), s.MarginTop(12), s.Radius(14), s.Background(s.Hex("#121215")), s.Align(s.Center), s.Justify(s.Center)).
			Children(func() {
				ui.DynamicOn(d.Get, func(v draft) {
					b := shortcuts.Binding{Key: v.Key, Ctrl: v.Ctrl, Alt: v.Alt, Shift: v.Shift, Meta: v.Meta}
					labels := b.Caps(sc.Mac(), l10n.ShortcutSpaceKey())
					if v.Key == "" {
						labels = labels[:len(labels)-1]
					}
					if len(labels) == 0 {
						ui.Text(l10n.ShortcutUnset()).Style(theme.Text(13, 500, theme.Body), s.TextColor(theme.Faint))
						return
					}
					keycaps(labels, editorKeycap)
				})
			})
		ui.Text(l10n.ShortcutModifiers()).Style(s.MarginTop(16), theme.Text(12, 500, theme.Body), s.TextColor(theme.Faint))
		ui.Row().Style(s.Width(s.Fill), s.MarginTop(8), s.Gap(8)).Children(func() {
			type mod struct {
				sym, mac, other string
				on              func(*draft) *bool
			}
			for _, m := range []mod{
				{"⌃", "Control", "Ctrl", func(v *draft) *bool { return &v.Ctrl }},
				{"⌥", "Option", "Alt", func(v *draft) *bool { return &v.Alt }},
				{"⇧", "Shift", "Shift", func(v *draft) *bool { return &v.Shift }},
				{"⌘", "Command", "Win", func(v *draft) *bool { return &v.Meta }},
			} {
				name := m.other
				if sc.Mac() {
					name = m.mac
				}
				on := func() bool { v := d.Get(); return *m.on(&v) }
				ui.ButtonBase().Label(name).AccessSelected(on).Group().OnClick(func() {
					edit(func(v *draft) { *m.on(v) = !*m.on(v) })
				}).Style(s.Grow(1), s.Basis(0)).Children(func() {
					height := float32(42)
					if sc.Mac() {
						height = 58
					}
					ui.Column().Style(
						s.Width(s.Fill), s.Height(height), s.Radius(12), s.Align(s.Center), s.Justify(s.Center), s.Gap(2),
						s.Background(keycapFill), s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.06)), s.TextColor(theme.Muted),
						theme.FadeColors, s.GroupHover(s.Background(s.Hex("#2B2B31")), s.TextColor(theme.Ink)),
						s.When(on, s.BorderWidth(1.5), s.Background(theme.Accent.Alpha(0.14)), s.BorderColor(theme.Accent), s.TextColor(theme.Accent),
							s.GroupHover(s.Background(theme.Accent.Alpha(0.14)), s.TextColor(theme.Accent))),
					).Children(func() {
						if sc.Mac() {
							ui.Text(m.sym).Style(theme.Text(16, 600, theme.Body))
							ui.Text(name).Style(theme.Text(11, 500, theme.Body))
						} else {
							ui.Text(name).Style(theme.Text(13, 600, theme.Body))
						}
					})
				})
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.MarginTop(16), s.Align(s.Center)).Children(func() {
			ui.Text(l10n.ShortcutMainKey()).Style(s.Grow(1), theme.Text(12, 500, theme.Body), s.TextColor(theme.Faint))
			more := func() string {
				if d.Get().More {
					return "‹ " + l10n.ShortcutCommonKeys()
				}
				return l10n.ShortcutMoreKeys() + " ›"
			}
			ui.ButtonBase().Label(l10n.ShortcutMoreKeys()).Group().OnClick(func() { edit(func(v *draft) { v.More = !v.More }) }).Children(func() {
				ui.Text(more).Style(theme.Text(12, 500, theme.Body), s.TextColor(theme.Muted), s.GroupHover(s.TextColor(theme.Ink)))
			})
		})
		ui.Box().Style(s.Width(s.Fill), s.MarginTop(8)).Children(func() {
			ui.DynamicOn(func() bool { return d.Get().More }, func(more bool) {
				chosen := func(id string) func() bool { return func() bool { return d.Get().Key == id } }
				pick := func(id string) func() { return func() { edit(func(v *draft) { v.Key = id }) } }
				if more {
					moreKeys(chosen, pick)
				} else {
					miniKeyboard(chosen, pick)
				}
			})
		})
		ui.Show(func() bool { _, ok := conflict(); return ok }, func() {
			ui.Box().Style(
				s.Width(s.Fill), s.MarginTop(12), s.Padding(9, 13), s.Radius(10),
				s.Background(conflictRed.Alpha(0x1A/255.0)), s.BorderWidth(1), s.BorderColor(conflictRed.Alpha(0x66/255.0)),
			).Children(func() {
				ui.Text(func() string {
					other, _ := conflict()
					return l10n.ShortcutConflictUsedBy(ShortcutLabel(other))
				}).Style(theme.Text(12, 600, theme.Body), s.TextColor(conflictText))
			})
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.MarginTop(14), s.Background(theme.Line))
		ui.Row().Style(s.Width(s.Fill), s.MarginTop(12), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.ButtonBase().Label(l10n.ShortcutClear()).Group().OnClick(func() { sc.Set(scope, a, nil, false); close() }).Children(func() {
				ui.Text(l10n.ShortcutClear()).Style(theme.Text(13, 500, theme.Body), s.TextColor(theme.Muted), s.GroupHover(s.TextColor(theme.Ink)))
			})
			ui.Spacer()
			widget.Btn(l10n.ActionCancel(), "", widget.BtnS, widget.Secondary, nil, false, close)
			ready := func() bool { _, ok := binding(); return ok }
			ui.DynamicOn(func() bool { _, ok := conflict(); return ok }, func(replace bool) {
				if replace {
					widget.Btn(l10n.ShortcutReplace(), "", widget.BtnS, widget.Danger, ready, false, confirm)
				} else {
					widget.Btn(l10n.ActionConfirm(), "", widget.BtnS, widget.Primary, ready, false, confirm)
				}
			})
		})
	})
}

// miniKeyboard is the common keys, laid out as on a keyboard.
func miniKeyboard(chosen func(string) func() bool, pick func(string) func()) {
	const gap, keyH, width = 4, 30, 306
	keyW := float32(width-gap*9) / 10
	pitch := keyW + gap
	row := func(ids string, center bool) {
		r := ui.Row().Style(s.Width(s.Fill), s.Gap(gap))
		if center {
			r.Style(s.Justify(s.Center))
		}
		r.Children(func() {
			for _, c := range ids {
				miniKey(string(c), string(c), keyW, keyH, chosen, pick)
			}
		})
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(gap)).Children(func() {
		row("1234567890", false)
		row("QWERTYUIOP", false)
		row("ASDFGHJKL", true)
		lettersW := keyW*7 + gap*6
		upLeft := pitch * 8
		left := max(0, (upLeft-gap-lettersW)/2)
		ui.Row().Style(s.Width(s.Fill)).Children(func() {
			ui.Box().Style(s.Width(left), s.NoShrink(true))
			ui.Row().Style(s.Gap(gap)).Children(func() {
				for _, c := range "ZXCVBNM" {
					miniKey(string(c), string(c), keyW, keyH, chosen, pick)
				}
			})
			ui.Box().Style(s.Width(max(gap, upLeft-left-lettersW)), s.NoShrink(true))
			miniKey("ArrowUp", "↑", keyW, keyH, chosen, pick)
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(gap)).Children(func() {
			miniKey("Space", l10n.ShortcutSpaceKey(), min(width, max(keyW*4, pitch*7-gap*2)), keyH, chosen, pick)
			ui.Spacer()
			miniKey("ArrowLeft", "←", keyW, keyH, chosen, pick)
			miniKey("ArrowDown", "↓", keyW, keyH, chosen, pick)
			miniKey("ArrowRight", "→", keyW, keyH, chosen, pick)
		})
	})
}

// moreKeys is the function keys and the signs.
func moreKeys(chosen func(string) func() bool, pick func(string) func()) {
	row := func(ids []string, gap float32) {
		ui.Row().Style(s.Width(s.Fill), s.Gap(gap)).Children(func() {
			for _, id := range ids {
				k, _ := shortcuts.KeyByID(id)
				miniKey(id, k.Label, 0, 32, chosen, pick)
			}
		})
	}
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		row([]string{"F1", "F2", "F3", "F4", "F5", "F6"}, 5)
		ui.Box().Style(s.Height(5))
		row([]string{"F7", "F8", "F9", "F10", "F11", "F12"}, 5)
		ui.Box().Style(s.Height(12))
		row([]string{"Minus", "Equal", "BracketLeft", "BracketRight", "Semicolon", "Quote", "Comma", "Period", "Slash"}, 4)
	})
}

// miniKey is a key to pick; a width of 0 shares the row.
func miniKey(id, label string, width, height float32, chosen func(string) func() bool, pick func(string) func()) {
	on := chosen(id)
	b := ui.ButtonBase().Label(label).AccessSelected(on).Group().OnClick(pick(id))
	if width == 0 {
		b.Style(s.Grow(1), s.Basis(0))
	} else {
		b.Style(s.Width(width), s.NoShrink(true))
	}
	b.Children(func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Height(height), s.Radius(7), s.Align(s.Center), s.Justify(s.Center),
			s.Background(keycapFill), s.TextColor(theme.Muted), theme.FadeColors,
			s.GroupHover(s.Background(s.Hex("#32323A")), s.TextColor(theme.Ink)),
			s.When(on, s.Background(theme.Accent), s.TextColor(theme.Ground), s.GroupHover(s.Background(theme.Accent), s.TextColor(theme.Ground))),
		).Children(func() {
			ui.Text(label).Style(theme.Text(12, 600, theme.Body), s.When(on, s.FontWeight(700)))
		})
	})
}
