package pages

import (
	"errors"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/plugins"
	"github.com/qier222/YesPlayMusic/mygo/internal/plugin"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// openInstall opens the install dialog, reading link at once when given.
func (p *Pages) openInstall(link string) {
	d := p.pd
	p.dropPending()
	d.link.Set(link)
	d.installErr.Set("")
	d.busy.Set(false)
	d.installing.Set(false)
	d.fromLink = link != ""
	d.installOpen.Set(true)
	if link != "" {
		p.readPlugin(func() (*plugins.Pending, error) { return p.Plugins.Read(link) })
	}
}

// review opens the install dialog on a package already read.
func (p *Pages) review(pk *plugins.Pending) {
	d := p.pd
	p.dropPending()
	d.installErr.Set("")
	d.busy.Set(false)
	d.installing.Set(false)
	d.fromLink = true
	d.pending.Set(pk)
	d.installOpen.Set(true)
}

func (p *Pages) dropPending() {
	if pk := p.pd.pending.Peek(); pk != nil {
		go pk.Discard()
		p.pd.pending.Set(nil)
	}
}

func (p *Pages) closeInstall() {
	p.pd.installOpen.Set(false)
	p.dropPending()
}

func (p *Pages) readPlugin(read func() (*plugins.Pending, error)) {
	d := p.pd
	d.busy.Set(true)
	d.installErr.Set("")
	var pk *plugins.Pending
	var err error
	d.reading++
	gen := d.reading
	p.Plugins.Background(func() { pk, err = read() }, func() {
		// Closed meanwhile, or asked for something else.
		if late := gen != d.reading; late || !d.installOpen.Peek() {
			if !late {
				d.busy.Set(false)
			}
			if pk != nil {
				go pk.Discard()
			}
			return
		}
		d.busy.Set(false)
		if err != nil {
			d.installErr.Set(l10n.Explain(err))
			return
		}
		d.pending.Set(pk)
	})
}

func (p *Pages) installDialog() {
	d := p.pd
	ui.Watch(d.installOpen.Get, func(open, was bool) {
		if was && !open {
			p.dropPending()
		}
	})
	review := func() bool { return d.pending.Get() != nil }
	width := func() float32 {
		if review() {
			return 560
		}
		return 400
	}
	widget.BareSheet(d.installOpen, l10n.PluginInstallTitle(), width, func() {
		ui.DynamicOn(review, func(review bool) {
			step := func(width float32) ui.Element {
				return ui.Column().Style(s.Width(width-2), s.Shrink(1), s.MinHeight(0), s.Enter(s.Opacity(0)),
					ui.Animate(&ui.Transition{Opacity: true, Animation: theme.Curve(160*time.Millisecond, ui.Linear)}))
			}
			if review {
				// The focus, gone with the field of the first step.
				step(560).TabStop(false).FocusRing(false).AutoFocus().Children(func() { p.reviewStep(d.pending.Peek()) })
			} else {
				step(400).Style(s.Padding(32)).Children(p.linkStep)
			}
		})
	})
}

// linkStep asks where the plugin is: a link, a folder or a .zip.
func (p *Pages) linkStep() {
	d := p.pd
	submit := func() {
		link := strings.TrimSpace(d.link.Peek())
		if link == "" || d.busy.Peek() {
			return
		}
		p.readPlugin(func() (*plugins.Pending, error) { return p.Plugins.Read(link) })
	}
	ui.Column().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
		ui.Row().Style(s.Size(64), s.Radius(32), s.Align(s.Center), s.Justify(s.Center), s.Background(s.RGBA(255, 255, 255, 0.08))).
			Children(func() {
				ui.Show(d.busy.Get, func() { widget.Spinner(24) })
				ui.Show(func() bool { return !d.busy.Get() }, func() { widget.Icon("link", 24, theme.Ink) })
			})
		ui.Text(l10n.PluginInstallTitle()).Style(s.MarginTop(20), theme.Text(20, 700, theme.Body), s.SingleLine(false), s.TextAlign(s.Center), s.TextColor(theme.Ink))
		widget.DialogMessage(l10n.PluginInstallPrompt())
	})
	var field ui.Element
	typed := func() bool { return strings.TrimSpace(d.link.Get()) != "" }
	widget.FieldShell(48, func() { field.Focus() }, func() {
		field = ui.TextInputBase(d.link).Placeholder(l10n.PluginInstallPlaceholder()).OnSubmit(submit).Label(l10n.PluginInstallPlaceholder()).
			Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Align(s.Center), theme.Text(15, 500, theme.Body), theme.Field, s.TextColor(theme.Ink))
		if !d.fromLink {
			field.AutoFocus()
		}
		ui.Show(typed, func() {
			ui.ButtonBase().Label(l10n.ActionClear()).OnClick(func() { d.link.Set(""); d.installErr.Set("") }).Group().
				Style(s.NoShrink(true), s.MarginLeft(8)).Children(func() {
				widget.Icon("close", 16, theme.Muted).Style(s.GroupHover(s.TextColor(theme.Ink)))
			})
		})
	}).Style(s.MarginTop(24))
	ui.Text(func() string {
		if e := d.installErr.Get(); e != "" {
			return e
		}
		return l10n.PluginInstallSupportHint()
	}).Style(s.MarginTop(10), s.Width(s.Fill), theme.Text(12, 500, theme.Body), s.SingleLine(false), s.LineHeight(1.5),
		s.TextColor(s.RGBA(255, 255, 255, 0.4)), s.When(func() bool { return d.installErr.Get() != "" }, s.TextColor(theme.Error)))
	line := func(inset float32) {
		ui.Box().Style(s.Height(1), s.Align(s.Stretch), s.MarginLeft(inset), s.NoShrink(true), s.Background(s.RGBA(255, 255, 255, 0.06)))
	}
	row := func(icon, label string, click func()) {
		ui.ButtonBase().Label(label).Disabled(d.busy.Get).OnClick(click).Group().Style(s.Width(s.Fill)).Children(func() {
			ui.Row().Style(s.Height(40), s.PaddingX(12), s.Radius(8), s.Align(s.Center), s.Gap(12), s.Width(s.Fill),
				s.Background(theme.Clear(theme.White)), s.GroupHover(s.Background(s.RGBA(255, 255, 255, 0.06))), theme.FadeColors).
				Children(func() {
					widget.Icon(icon, 16, theme.Faint).Style(s.GroupHover(s.TextColor(theme.Muted)))
					ui.Text(label).Style(theme.Text(13, 500, theme.Body), s.TextColor(theme.Muted), s.GroupHover(s.TextColor(theme.Ink)))
				})
		})
	}
	ui.Box().Style(s.Height(14))
	line(0)
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		row("folder", l10n.PluginInstallFromLocal(), func() {
			p.PickFolder(func(dir string) {
				if dir != "" {
					p.readPlugin(func() (*plugins.Pending, error) { return p.Plugins.ReadFolder(dir) })
				}
			})
		})
		line(40)
		row("download", l10n.PluginInstallFromZip(), func() {
			p.PickZip(func(file string) {
				if file != "" {
					p.readPlugin(func() (*plugins.Pending, error) { return p.Plugins.ReadZip(file) })
				}
			})
		})
	})
	line(0)
	ui.DynamicOn(d.busy.Get, func(busy bool) {
		label := l10n.PluginNextStep()
		if busy {
			label = l10n.PluginReading()
		}
		widget.DialogButtons(l10n.ActionCancel(), p.closeInstall, label, submit,
			func() bool { return typed() && !d.busy.Get() }, false)
	})
}

// reviewStep shows what a plugin needs and does before installing it.
func (p *Pages) reviewStep(pk *plugins.Pending) {
	d := p.pd
	v := pk.PackageView
	ui.Box().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(32, 32, 0)).Children(func() {
		p.dialogHeader(v.ID, v.Name, v.Version, firstNonEmpty(v.Author, v.ID), v.Icon, func() {
			if v.Installed != "" {
				widget.Badge(strings.TrimSpace(l10n.PluginInstalledVersion(versionLabel(v.Installed))), false)
			}
		}, p.closeInstall)
	})
	release := ""
	switch {
	case v.Release != "":
		release = "Release " + v.Release
		if !v.Published.IsZero() {
			release += l10n.PluginPublishedAgo(ago(v.Published))
		}
	case v.Local && v.LocalZip:
		release = l10n.PluginLocalZip()
	case v.Local:
		release = l10n.PluginLocalFolder()
	case v.GitHub:
		release = l10n.PluginLatestCode()
	}
	blocked := ""
	if v.Blocked != "" {
		blocked = l10n.PluginErrMinAppVersion(v.Blocked, p.Plugins.AppVersion())
	}
	place := ui.NewScrollState()
	view := ui.ScrollView().TrackScroll(place).Style(s.Width(s.Fill), s.Shrink(1), s.MinHeight(0), s.Padding(20, 32, 0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.Row().Style(s.Height(44), s.PaddingX(16), s.Radius(22), s.Background(s.RGBA(255, 255, 255, 0.08)), s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).
				Children(func() {
					icon := "link"
					if v.Local {
						icon = "folder"
					}
					widget.Icon(icon, 16, theme.Muted)
					cardText(v.Source, 13, 500, theme.Ink).Style(s.Grow(1))
					if release != "" {
						cardText(release, 13, 500, theme.Faint).Style(s.MarginLeft(4), s.NoShrink(true))
					}
				})
			if v.Description != "" {
				ui.Text(v.Description).Style(s.MarginTop(16), theme.Text(13, 500, theme.Body), s.SingleLine(false), s.LineHeight(20.0/13), s.TextColor(theme.Muted))
			}
			if blocked != "" {
				ui.Row().Style(s.MarginTop(16), s.Gap(8), s.Align(s.Center)).Children(func() {
					widget.Icon("warning", 16, theme.Error)
					ui.Text(blocked).Style(theme.Text(13, 500, theme.Body), s.SingleLine(false), s.MaxLines(2), s.TextColor(theme.Error), s.Grow(1), s.MinWidth(0))
				})
			}
			if v.Conflict {
				name := firstNonEmpty(v.InstalledName, v.ID)
				text := l10n.PluginIdConflictUnknown(name)
				if v.ConflictFrom != "" {
					text = l10n.PluginIdConflict(name, v.ConflictFrom)
				}
				ui.Row().Style(s.MarginTop(16), s.Gap(8), s.Align(s.Start)).Children(func() {
					ui.Box().Style(s.MarginTop(2)).Children(func() { widget.Icon("warning", 16, warnColor) })
					ui.Text(text).Style(theme.Text(13, 500, theme.Body), s.SingleLine(false), s.LineHeight(20.0/13), s.TextColor(warnColor), s.Grow(1), s.MinWidth(0))
				})
			}
			ui.Box().Style(s.Height(28))
			sectionLabel(l10n.PluginPermissionsNeeded())
			ui.Box().Style(s.Height(14))
			permRows(v.Perms, v.Ops, 18)
			ui.Box().Style(s.Height(28))
			sectionLabel(l10n.PluginCapabilitiesProvided())
			ui.Box().Style(s.Height(14))
			if caps := capabilityLabels(v.Ops); len(caps) == 0 {
				cardText(l10n.StateNone(), 13, 500, theme.Faint)
			} else {
				chips(caps)
			}
			ui.Box().Style(s.Height(28))
			ui.Text(l10n.PluginTrustHint()).Style(theme.Text(12, 500, theme.Body), s.MaxWidth(s.Percent(100)), s.TextColor(s.RGBA(255, 255, 255, 0.4)))
		})
	})
	widget.FadeEdges(view, place, 24)
	back := l10n.ActionCancel()
	onBack := p.closeInstall
	if !d.fromLink {
		back = l10n.ActionBack()
		onBack = func() { p.dropPending() }
	}
	ui.DynamicOn(d.installing.Get, func(installing bool) {
		label := l10n.ActionInstall()
		switch {
		case installing:
			label = l10n.PluginInstalling()
		case v.Conflict:
			label = l10n.ActionReplace()
		case v.Installed != "":
			label = l10n.ActionUpdate()
		}
		ui.Box().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(0, 32, 32)).Children(func() {
			widget.DialogButtonsAt(16, back, onBack, label, func() { p.installPending(pk) },
				func() bool { return blocked == "" && !d.installing.Get() }, false)
		})
	})
}

func (p *Pages) installPending(pk *plugins.Pending) {
	d, m := p.pd, p.Plugins
	if d.installing.Peek() {
		return
	}
	d.installing.Set(true)
	updated := pk.Installed != "" && !pk.Conflict
	var err error
	m.Background(func() { err = m.InstallPending(pk) }, func() {
		d.installing.Set(false)
		if err != nil {
			p.Notify(l10n.PluginInstallFailed(l10n.Explain(err)))
			return
		}
		d.pending.Set(nil) // installed, so nothing to discard
		d.installOpen.Set(false)
		if updated {
			p.Notify(l10n.PluginUpdatedToast(pk.Name))
		} else {
			p.Notify(l10n.PluginInstalledToast(pk.Name))
		}
	})
}

// syncLocal copies a plugin again from the folder it was installed from, or
// from dir when given. ended, if not nil, is told when it is over, and whether
// what asked for it is over too: the plugin is copied, or another dialog takes
// its place.
func (p *Pages) syncLocal(id, name, dir string, ended func(done bool)) {
	m := p.Plugins
	var (
		st  plugins.SyncStatus
		pk  *plugins.Pending
		err error
	)
	m.Background(func() { st, _, pk, err = m.SyncView(id, dir) }, func() {
		var ie *plugin.InstallError
		if ended != nil {
			ended(err == nil)
		}
		switch {
		case errors.As(err, &ie) && ie.Kind == plugin.InstallSyncIDMismatch:
			p.Notify(l10n.PluginErrSyncIdMismatch(ie.Detail, id))
		case ie != nil:
			p.Notify(l10n.Explain(ie))
		case err != nil:
			p.Notify(l10n.PluginInstallFailed(l10n.Explain(err)))
		case st == plugins.MissingSource:
			p.confirm(confirmSpec{
				icon: "folder", title: l10n.PluginLocalSourceMissingTitle(), message: l10n.PluginLocalSourceMissingMessage(),
				action: l10n.PluginChooseFolder(),
				do: func() {
					p.PickFolder(func(picked string) {
						if picked != "" {
							p.syncLocal(id, name, picked, nil)
						}
					})
				},
			})
		case st == plugins.NeedsReview:
			p.review(pk)
		default:
			p.Notify(l10n.PluginSyncedToast(name))
		}
	})
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
