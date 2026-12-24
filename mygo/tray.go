package main

import (
	"bytes"
	"image"
	"image/png"
	"log"
	"runtime"

	"github.com/egoist/mygo"
	"golang.org/x/image/draw"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/assets"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// systemTray is the icon in the Windows tray and the Linux StatusNotifier
// area, made as it first shows and removed as it hides.
type systemTray struct {
	tray *mygo.Tray
	// run does what an item asks; restore shows the window again.
	run     func(shell.TrayAction)
	restore func()
	// hidden is whether the window is hidden, with the tray the only way
	// back to it.
	hidden func() bool
}

func (t *systemTray) Show(items []shell.TrayItem, tip string) {
	if t.tray == nil {
		tray, err := mygo.NewTray(mygo.TrayOptions{ID: "main", Icon: trayIcon(), ToolTip: tip})
		if err != nil {
			log.Printf("tray: %v", err)
			return
		}
		t.tray = tray
		// A left click on Windows, or a panel's activation on Linux, shows
		// the window, as in Flutter; mygo opens the menu on a right click
		// only, on Windows too.
		tray.OnClick(t.restore)
	}
	t.tray.SetToolTip(tip)
	menu := make([]*mygo.MenuItem, len(items))
	for i, it := range items {
		if it.ID == shell.TraySeparator {
			menu[i] = &mygo.MenuItem{Type: mygo.MenuItemSeparator}
			continue
		}
		action := it.ID
		item := &mygo.MenuItem{ID: string(action), Label: it.Label, Disabled: it.Disabled, Checked: it.Checked}
		if action == shell.TrayShuffle || action == shell.TrayRepeat {
			item.Type = mygo.MenuItemCheckbox
		}
		item.Click = func(*mygo.MenuItem, *mygo.Window) { t.run(action) }
		menu[i] = item
	}
	t.tray.SetMenu(mygo.NewMenu(menu))
}

func (t *systemTray) Hide() {
	if t.tray != nil {
		t.tray.Destroy()
		t.tray = nil
	}
	// The tray was the only way back to a hidden window.
	if t.hidden() {
		t.restore()
	}
}

func (t *systemTray) shown() bool { return t != nil && t.tray != nil }

// trayIcon is the app's icon at the size of a tray icon.
func trayIcon() []byte {
	src, err := png.Decode(bytes.NewReader(assets.AppIconPNG()))
	if err != nil {
		return nil
	}
	dst := image.NewRGBA(image.Rect(0, 0, 32, 32))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)
	var b bytes.Buffer
	if png.Encode(&b, dst) != nil {
		return nil
	}
	return b.Bytes()
}

// trayed is a tray that tells whether it shows.
type trayed interface {
	shell.Tray
	shown() bool
}

// newTray gives the tray where the system has one as Flutter makes it:
// Windows and Linux, not macOS.
var newTray = func(t *systemTray) trayed {
	if runtime.GOOS == "darwin" {
		return nil
	}
	return t
}

// showWindow brings the window back, hidden or minimized, and on macOS the
// Dock icon, if closing took it away.
var showWindow = func(w *mygo.Window) {
	if w == nil {
		return
	}
	if runtime.GOOS == "darwin" {
		mygo.App.Dock.Show()
	}
	w.Show()
	if w.IsMinimized() {
		w.Restore()
	}
	w.Focus()
}

// dockHiddenOnClose tells whether closing the window takes the Dock icon with
// it: on macOS only, and while the island stays to bring the window back.
// Without the island the Dock icon is the way back.
func dockHiddenOnClose(goos string, prefs *settings.Settings) bool {
	return goos == "darwin" && prefs.On(settings.DynamicIsland)
}

// keepRunning has closing the window keep the app running while the user
// chose so, as in Flutter: the window hides on macOS, taking the Dock icon
// with it where the island can bring it back, and where the tray shows; on
// Linux without one it minimizes, so it is never stranded. Quitting closes it.
func keepRunning(w *mygo.Window, prefs *settings.Settings, tray trayed) {
	quitting := false
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { quitting = true })
	w.OnClose(func(e *mygo.CloseEvent) {
		if quitting || !prefs.On(settings.KeepRunning) {
			return
		}
		switch {
		case runtime.GOOS == "darwin":
			e.PreventDefault()
			w.Hide()
			if dockHiddenOnClose(runtime.GOOS, prefs) {
				mygo.App.Dock.Hide()
			}
		case tray != nil && tray.shown():
			e.PreventDefault()
			w.Hide()
		case runtime.GOOS == "linux":
			e.PreventDefault()
			w.Minimize()
		}
	})
	// The Dock icon clicked brings a hidden window back.
	mygo.App.OnActivate(func(visible bool) {
		if !visible {
			showWindow(w)
		}
	})
}

// opening is told the window as it opens; the e2e build drives it so.
var opening = func(*mygo.Window) {}

// singleInstance is whether a second launch hands over to the first; the
// e2e build runs beside others.
var singleInstance = true
