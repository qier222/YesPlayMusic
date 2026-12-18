package main

import (
	"runtime"

	"github.com/egoist/mygo"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// appMenu is the macOS menu bar.
type appMenu struct{}

// newMenuBar is the menu bar of macOS. Windows and Linux windows would get
// mygo's menu bar under their title bar, which the Flutter version has not.
func newMenuBar() shell.MenuBar {
	if runtime.GOOS != "darwin" {
		return nil
	}
	return appMenu{}
}

func (appMenu) Set(settings, closeWindow shell.MenuBarItem, menus []shell.MenuBarMenu) {
	app := []*mygo.MenuItem{
		{Role: mygo.RoleAbout}, mygo.Separator(),
		menuItem(settings), mygo.Separator(),
		{Role: mygo.RoleHide}, {Role: mygo.RoleHideOthers}, {Role: mygo.RoleUnhide}, mygo.Separator(),
		{Role: mygo.RoleQuit},
	}
	// The Edit menu stays, unlike in Flutter: text fields get their copy and
	// paste keys through it.
	bar := []*mygo.MenuItem{{Label: l10n.AppName, Submenu: app}, {Role: mygo.RoleEditMenu}}
	for _, m := range menus {
		items := make([]*mygo.MenuItem, len(m.Items))
		for i, it := range m.Items {
			items[i] = menuItem(it)
		}
		bar = append(bar, &mygo.MenuItem{Label: m.Label, Submenu: items})
	}
	bar = append(bar, &mygo.MenuItem{Label: l10n.MenuBarWindow(), Submenu: []*mygo.MenuItem{
		menuItem(closeWindow), mygo.Separator(),
		{Role: mygo.RoleMinimize}, {Role: mygo.RoleZoom}, {Role: mygo.RoleToggleFullScreen},
	}})
	mygo.App.SetMenu(mygo.NewMenu(bar))
}

// menuItem shows the item's shortcut as a badge, not an accelerator: the
// window takes the keys, so a text field gets them first, as in the window
// alone, and they don't run twice.
func menuItem(it shell.MenuBarItem) *mygo.MenuItem {
	if it.Label == "" {
		return mygo.Separator()
	}
	run := it.Run
	return &mygo.MenuItem{Label: it.Label, Badge: it.Keys, Click: func(*mygo.MenuItem, *mygo.Window) { run() }}
}
