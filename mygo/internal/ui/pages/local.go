package pages

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// addFolder asks for a folder to scan too.
func (p *Pages) addFolder() {
	if p.PickFolder == nil {
		return
	}
	p.PickFolder(func(dir string) {
		if dir != "" && !p.Library.AddFolder(dir) {
			p.Notify(l10n.SourceFolderAlreadyScanned())
		}
	})
}

// localDialog is the local music's settings: the folders scanned, as
// Flutter's.
func (p *Pages) localDialog() {
	lib := p.Library
	widget.FixedDialogCard(p.pd.localOpen, l10n.SourceLocal(), 520, func() {
		sectionLabel(l10n.SourceMusicFolders())
		ui.Box().Style(s.Height(8), s.NoShrink(true))
		place := ui.NewScrollState()
		view := ui.ScrollView().TrackScroll(place).Style(s.Width(s.Fill), s.Shrink(1), s.MinHeight(0)).Children(func() {
			ui.Dynamic(func() {
				folders := lib.Folders().Get()
				if len(folders) == 0 {
					ui.Text(l10n.SourceNoFoldersAdded()).Style(s.PaddingY(12), theme.Text(13, 500, theme.Body), s.TextColor(theme.Muted))
				}
				for _, f := range folders {
					ui.Row().Style(s.Height(44), s.Width(s.Fill), s.Align(s.Center)).Children(func() {
						widget.Icon("folder", 16, theme.Faint)
						ui.Box().Style(s.Width(10), s.NoShrink(true))
						ui.ButtonBase().Label(l10n.SourceOpenInFileManager()).OnClick(func() {
							if p.OpenPath != nil {
								p.OpenPath(f)
							}
						}).Group().Style(s.Grow(1), s.MinWidth(0), s.Justify(s.Start)).Children(func() {
							ui.Text(f).Style(theme.Text(13, 500, theme.Body), s.TextColor(theme.Muted), s.GroupHover(s.TextColor(theme.Ink)))
						})
						ui.Show(func() bool { return !lib.Scanning().Get() && slices.Contains(lib.Unreadable().Get(), f) }, func() {
							ui.Text(l10n.SourceFolderUnreadable()).Style(s.MarginLeft(12), s.MinWidth(0), theme.Text(12, 500, theme.Body), s.TextColor(warnColor))
						})
						ui.Box().Style(s.Width(12), s.NoShrink(true))
						widget.RoundBtn("close", l10n.SourceStopScanningFolder(), func() { lib.RemoveFolder(f) })
					})
				}
			})
		})
		widget.FadeEdges(view, place, 24)
		ui.Row().Style(s.MarginTop(20), s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(func() {
			widget.Btn(l10n.SourceAddFolder(), "plus", widget.BtnS, widget.Secondary, nil, false, p.addFolder)
			ui.DynamicOn(lib.Scanning().Get, func(scanning bool) {
				label := l10n.SourceRescan()
				if scanning {
					label = l10n.SourceScanning()
				}
				widget.Btn(label, "refresh", widget.BtnS, widget.Secondary, func() bool { return !lib.Scanning().Get() }, false, lib.Rescan)
				if scanning {
					widget.Btn(l10n.SourceCancelScan(), "", widget.BtnS, widget.Secondary, nil, false, lib.Cancel)
				}
			})
		})
	})
}
