package pages

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/mcpserver"
	"github.com/qier222/YesPlayMusic/mygo/internal/mcp"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// The dot of the server: running, or failed.
var (
	runningColor = s.Hex("#30A46C")
	failedColor  = s.Hex("#E5484D")
)

// mcpStatus is the line under the switch: why the server failed, where it
// runs, or that it is off.
func mcpStatus(m *mcpserver.Service) string {
	switch {
	case m.Err() != nil:
		return l10n.McpPortStartFailed(m.Config().Port, l10n.Explain(m.Err()))
	case m.Running():
		return l10n.McpRunning(m.Config().Endpoint())
	}
	return l10n.McpStopped()
}

func mcpLazyHint(m *mcpserver.Service) string {
	core, lazy := m.Counts()
	if m.Config().Lazy {
		return l10n.McpLazyHintOn(core, lazy)
	}
	return l10n.McpLazyHintOff(core + lazy)
}

// mcpTab is the MCP server's switches and the config clients copy, as
// Flutter's. The stdio bridge's card shows where the bridge is there to run.
func (p *Pages) mcpTab() {
	m := p.MCP
	if m == nil {
		return
	}
	set := func(change func(*mcp.Config)) func(bool) {
		return func(bool) {
			c := m.Config()
			change(&c)
			m.SetConfig(c)
		}
	}
	copyText := func(text, label string) {
		if p.Copy != nil {
			p.Copy(text)
		}
		p.Notify(l10n.McpCopiedLabel(label))
	}
	ui.Row().Style(s.Gap(24), s.Align(s.Start)).Children(func() {
		ui.Column().Style(s.Width(512), s.NoShrink(true), s.Gap(28)).Children(func() {
			settingsSection("MCP Server", func() {
				settingsRow(72, l10n.McpEnableLocal(), l10n.McpEnableHint(), nil, func() {
					widget.Toggle(l10n.McpEnableLocal(), func() bool { return m.Config().Enabled }, set(func(c *mcp.Config) { c.Enabled = !c.Enabled }))
				})
				settingsRule()
				ui.Row().Style(s.Width(s.Fill), s.PaddingY(14), s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Size(8), s.Radius(4), s.NoShrink(true), s.Background(theme.Faint),
						s.When(m.Running, s.Background(runningColor)),
						s.When(func() bool { return m.Err() != nil }, s.Background(failedColor)))
					ui.Text(func() string { return mcpStatus(m) }).Style(s.Grow(1), s.MinWidth(0), theme.Text(13, 600, theme.Body), s.TextColor(theme.Muted))
					ui.Show(m.Running, func() {
						ui.Text(func() string { return l10n.McpSessions(m.Sessions()) }).Style(s.NoShrink(true), theme.Text(12, 600, theme.Body), theme.Digits, s.TextColor(theme.Faint))
					})
				})
				settingsRule()
				settingsRow(68, l10n.McpListenPort(), l10n.McpPortHint(), nil, func() {
					port := ui.NewSignal(strconv.Itoa(ui.Untrack(m.Config).Port))
					ui.Watch(func() int { return m.Config().Port }, func(v, _ int) { port.Set(strconv.Itoa(v)) })
					apply := func() {
						valid, changed := m.SetPort(port.Peek())
						switch {
						case !valid:
							p.Notify(l10n.McpPortRangeError())
							port.Set(strconv.Itoa(m.Config().Port))
						case changed:
							p.Notify(l10n.McpPortUpdated(m.Config().Port))
						}
					}
					ui.Row().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.TextInputBase(port).Placeholder(strconv.Itoa(mcp.DefaultPort)).OnSubmit(apply).Label(l10n.McpListenPort()).Style(
							s.Width(96), s.Height(36), s.PaddingX(12), s.Radius(18), s.Background(s.RGBA(255, 255, 255, 0.08)),
							s.Align(s.Center), theme.Text(13, 600, theme.Body), theme.Field, s.TextColor(theme.Ink))
						widget.Btn(l10n.ActionApply(), "", widget.BtnS, widget.Secondary, nil, false, apply)
					})
				})
				settingsRule()
				ui.Row().Style(s.Width(s.Fill)).Children(func() {
					// The hint counts the tools, which follow the switch.
					ui.DynamicOn(func() string { return mcpLazyHint(m) }, func(hint string) {
						settingsRow(74, l10n.McpLazyMode(), hint, nil, func() {
							widget.Toggle(l10n.McpLazyMode(), func() bool { return m.Config().Lazy }, set(func(c *mcp.Config) { c.Lazy = !c.Lazy }))
						})
					})
				})
				settingsRule()
				settingsRow(72, l10n.McpReadOnly(), l10n.McpReadOnlyHint(), nil, func() {
					widget.Toggle(l10n.McpReadOnly(), func() bool { return m.Config().ReadOnly }, set(func(c *mcp.Config) { c.ReadOnly = !c.ReadOnly }))
				})
			})
			settingsSection(l10n.McpAuthSection(), func() {
				settingsRow(72, l10n.McpRequireToken(), l10n.McpRequireTokenHint(), nil, func() {
					widget.Toggle(l10n.McpRequireToken(), func() bool { return m.Config().RequireAuth }, set(func(c *mcp.Config) { c.RequireAuth = !c.RequireAuth }))
				})
				ui.Show(func() bool { c := m.Config(); return c.RequireAuth && c.Token != "" }, func() {
					settingsRule()
					ui.Row().Style(s.Width(s.Fill), s.PaddingY(16), s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Text(func() string { return m.Config().MaskedToken() }).Style(s.Grow(1), s.MinWidth(0), theme.Text(13, 600, theme.Body), theme.Digits, s.TextColor(theme.Muted))
						widget.Btn(l10n.ActionCopy(), "", widget.BtnS, widget.Secondary, nil, false, func() { copyText(m.Config().Token, "Bearer Token") })
						widget.Btn(l10n.ActionReset(), "", widget.BtnS, widget.Secondary, nil, false, m.ResetToken)
					})
				})
			})
		})
		ui.Column().Style(s.Width(512), s.NoShrink(true), s.Gap(28)).Children(func() {
			settingsSection(l10n.McpHttpConfigTitle(), func() {
				ui.Column().Style(s.Width(s.Fill), s.PaddingY(18), s.Gap(12)).Children(func() {
					ui.Text(l10n.McpHttpConfigDesc()).Style(s.Width(s.Fill), theme.Text(13, 500, theme.Body), s.SingleLine(false), s.MaxLines(2), s.TextColor(theme.Muted))
					ui.Text(func() string { return m.Config().HTTPClientConfig() }).Style(
						s.Width(s.Fill), s.Padding(14), s.Radius(12), s.Background(s.RGBA(255, 255, 255, 0.05)),
						theme.Text(12, 500, theme.Body), s.SingleLine(false), s.MaxLines(12), s.FixedLineHeight(17), s.TextColor(theme.Ink))
					ui.Row().Style(s.MarginTop(2)).Children(func() {
						widget.Btn(l10n.McpCopyHttpConfig(), "", widget.BtnM, widget.Primary, nil, false, func() {
							copyText(m.Config().HTTPClientConfig(), l10n.McpHttpConfigLabel())
						})
					})
				})
			})
			ui.Show(func() bool { return m.Bridge != "" }, func() {
				settingsSection(l10n.McpStdioConfigTitle(), func() {
					ui.Column().Style(s.Width(s.Fill), s.PaddingY(18), s.Gap(12)).Children(func() {
						ui.Text(l10n.McpStdioConfigDesc()).Style(s.Width(s.Fill), theme.Text(13, 500, theme.Body), s.SingleLine(false), s.MaxLines(2), s.TextColor(theme.Muted))
						ui.Text(func() string { return m.Config().StdioBridgeConfig(m.Bridge) }).Style(
							s.Width(s.Fill), s.Padding(14), s.Radius(12), s.Background(s.RGBA(255, 255, 255, 0.05)),
							theme.Text(12, 500, theme.Body), s.SingleLine(false), s.MaxLines(14), s.FixedLineHeight(17), s.TextColor(theme.Ink))
						ui.Row().Style(s.MarginTop(2)).Children(func() {
							widget.Btn(l10n.McpCopyStdioConfig(), "", widget.BtnM, widget.Secondary, nil, false, func() {
								copyText(m.Config().StdioBridgeConfig(m.Bridge), l10n.McpStdioConfigLabel())
							})
						})
					})
				})
			})
		})
	})
}
