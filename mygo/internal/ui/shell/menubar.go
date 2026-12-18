package shell

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/shortcuts"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/pages"
)

// MenuBar is the macOS menu bar, which has the app's menus between the
// system's: the app menu and Window.
type MenuBar interface {
	// Set shows settings in the app menu, then the menus, and closing the
	// window first in Window.
	Set(settings, closeWindow MenuBarItem, menus []MenuBarMenu)
}

// MenuBarMenu is a menu of the menu bar.
type MenuBarMenu struct {
	Label string
	Items []MenuBarItem
}

// MenuBarItem is an item of a menu; one with no label is a separator.
type MenuBarItem struct {
	Label string
	// Keys is the shortcut written out, empty when there is none.
	Keys string
	Run  func()
}

// MenuBarMenus are the Playback and View menus, as the Flutter version's,
// with the shortcuts the window takes.
func MenuBarMenus(app App) (settings, closeWindow MenuBarItem, menus []MenuBarMenu) {
	pb := app.Playback
	bound := func(a shortcuts.Action) MenuBarItem {
		it := MenuBarItem{Label: pages.ShortcutLabel(a), Run: func() { RunShortcut(app, a) }}
		if app.Shortcuts != nil {
			if b := app.Shortcuts.Peek().App[a]; b != nil {
				if key, ok := pages.ShortcutKeys[b.Key]; ok {
					it.Keys = ui.ShortcutText(pages.ShortcutMods(*b), key)
				}
			}
		}
		return it
	}
	fixed := func(label string, mods ui.Modifiers, key ui.Key, run func()) MenuBarItem {
		return MenuBarItem{Label: label, Keys: ui.ShortcutText(mods, key), Run: run}
	}
	nav := app.Navigation
	playback := []MenuBarItem{
		bound(shortcuts.PlayPause), bound(shortcuts.Next), bound(shortcuts.Prev), {},
		fixed(l10n.ShortcutSeekForward(), ui.Shift, ui.KeyRight, func() { app.seekBy(seekStep) }),
		fixed(l10n.ShortcutSeekBackward(), ui.Shift, ui.KeyLeft, func() { app.seekBy(-seekStep) }), {},
		bound(shortcuts.VolumeUp), bound(shortcuts.VolumeDown), bound(shortcuts.Mute), {},
		fixed(l10n.ActionShuffle(), ui.Cmd, ui.KeyS, pb.ToggleShuffle),
		fixed(l10n.ShortcutRepeat(), ui.Cmd, ui.KeyR, pb.CycleRepeat),
		bound(shortcuts.LikeCurrent),
	}
	search := bound(shortcuts.Search)
	search.Label = l10n.NavSearch()
	view := []MenuBarItem{
		fixed(l10n.NpTitle(), ui.Cmd, ui.KeyP, app.toggleNowPlaying),
		search, {},
		fixed(l10n.ShortcutBack(), ui.Cmd, ui.KeyBracketLeft, nav.Back),
		fixed(l10n.ShortcutForward(), ui.Cmd, ui.KeyBracketRight, nav.Forward), {},
	}
	for i, r := range app.tabs() {
		it := MenuBarItem{Label: tabLabel(r), Run: func() { app.goTab(r) }}
		if i < len(tabKeys) {
			it.Keys = ui.ShortcutText(ui.Cmd, tabKeys[i])
		}
		view = append(view, it)
	}
	settings = fixed(l10n.MenuBarSettings(), ui.Cmd, ui.KeyComma, app.openSettings)
	closeWindow = fixed(l10n.ActionClose(), ui.Cmd, ui.KeyW, app.closeWindow)
	return settings, closeWindow, []MenuBarMenu{
		{Label: l10n.ShortcutGroupPlayback(), Items: playback},
		{Label: l10n.MenuBarView(), Items: view},
	}
}

func tabLabel(r navigation.Route) string {
	switch r.Page {
	case navigation.Home:
		return l10n.NavHome()
	case navigation.Discover:
		return l10n.NavDiscover()
	case navigation.Search:
		return l10n.NavSearchPage()
	}
	return l10n.NavLibrary()
}

// showMenuBar keeps the menu bar in the language, with the shortcuts and the
// tabs of the source.
func showMenuBar(app App) {
	mb := app.MenuBar
	if mb == nil {
		return
	}
	type state struct {
		key             string
		settings, close MenuBarItem
		menus           []MenuBarMenu
	}
	ui.WatchFunc(func() state {
		app.language()
		if app.Shortcuts != nil {
			app.Shortcuts.Version()
		}
		settings, closeWindow, menus := MenuBarMenus(app)
		var b strings.Builder
		b.WriteString(settings.Label + "\x00" + settings.Keys + "\x00" + closeWindow.Label)
		for _, m := range menus {
			b.WriteString("\x01" + m.Label)
			for _, it := range m.Items {
				b.WriteString("\x02" + it.Label + "\x00" + it.Keys)
			}
		}
		return state{key: b.String(), settings: settings, close: closeWindow, menus: menus}
	}, func(st, _ state) {
		mb.Set(st.settings, st.close, st.menus)
	}, func(a, b state) bool { return a.key == b.key })
}
