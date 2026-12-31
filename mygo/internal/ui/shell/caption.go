package shell

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
)

// Caption is the window behind the buttons the app draws at its top right on
// Windows, where the title bar is hidden.
type Caption struct {
	Minimize, Zoom, Close func()
	Maximized             ui.Reader[bool]
	// FullScreen tells whether the window is in full screen; nil for never.
	FullScreen ui.Reader[bool]
}

// captionFonts are the icons of Windows 11, then of Windows 10.
const captionFonts = "Segoe Fluent Icons, Segoe MDL2 Assets"

// The glyphs of the buttons in them.
const (
	glyphMinimize = "\ue921"
	glyphMaximize = "\ue922"
	glyphRestore  = "\ue923"
	glyphClose    = "\ue8bb"
)

// view draws the buttons as Windows 11 does its own.
func (c *Caption) view() {
	active := ui.Current().WindowActive()
	shown := func() bool { return c.FullScreen == nil || !c.FullScreen.Get() }
	ui.Show(shown, func() {
		ui.Row().Style(s.Position(s.Absolute), s.Top(0), s.Right(0)).Children(func() {
			captionButton(func() string { return glyphMinimize }, l10n.WindowMinimize, false, active, c.Minimize)
			captionButton(func() string {
				if c.Maximized.Get() {
					return glyphRestore
				}
				return glyphMaximize
			}, func() string {
				if c.Maximized.Get() {
					return l10n.WindowRestore()
				}
				return l10n.WindowMaximize()
			}, false, active, c.Zoom).MaximizeButton()
			captionButton(func() string { return glyphClose }, l10n.ActionClose, true, active, c.Close)
		})
	})
}

func captionButton(glyph, label func() string, closes bool, active ui.Reader[bool], click func()) ui.Element {
	over, down := s.RGBA(247, 247, 248, 0.08), s.RGBA(247, 247, 248, 0.04)
	if closes {
		over, down = s.RGBA(0xC4, 0x2B, 0x1C, 1), s.RGBA(0xC4, 0x2B, 0x1C, 0.9)
	}
	hovered := ui.NewSignal(false)
	b := ui.ButtonBase().OnClick(click).OnHover(hovered.Set).TabStop(false).Label(label)
	b.Style(
		s.Width(46), s.Height(32), s.Align(s.Center), s.Justify(s.Center),
		s.Hover(s.Background(over)), s.Pressed(s.Background(down)),
	)
	return b.Children(func() {
		ui.Text(glyph).AccessHidden(true).Style(s.Font(captionFonts), s.FontSize(10), s.Dynamic(func() s.Attr {
			switch {
			case closes && hovered.Get():
				return s.TextColor(s.RGBA(255, 255, 255, 1))
			case !active.Get():
				return s.TextColor(s.RGBA(247, 247, 248, 0.4))
			}
			return s.TextColor(theme.Ink)
		}))
	})
}
