package shell

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/shortcuts"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/pages"
)

// RunShortcut does what a shortcut's action does.
func RunShortcut(app App, a shortcuts.Action) {
	pb := app.Playback
	switch a {
	case shortcuts.PlayPause:
		pb.Toggle()
	case shortcuts.Next:
		pb.Next()
	case shortcuts.Prev:
		pb.Previous()
	case shortcuts.VolumeUp, shortcuts.VolumeDown:
		step := 0.1
		if a == shortcuts.VolumeDown {
			step = -step
		}
		pb.SetVolume(min(1, max(0, pb.Volume().Peek()+step)))
	case shortcuts.Mute:
		pb.ToggleMute()
	case shortcuts.LikeCurrent:
		if t := pb.Current().Peek(); t != nil && app.Likes != nil {
			app.Likes.Toggle(t.Key())
		}
	case shortcuts.ShowMainWindow:
		if app.ShowMainWindow != nil {
			app.ShowMainWindow()
		}
	case shortcuts.Search:
		app.Navigation.FocusSearch()
	}
}

// keys listens to the shortcuts in the window: the user's first, then those
// built in that no binding of theirs takes. While a field takes text only
// searching works, as in Flutter.
func keys(app App, root ui.Element) {
	sc := app.Shortcuts
	if sc == nil {
		return
	}
	c := ui.Current()

	// MyGo activates a focused button before window shortcuts. After a
	// click, give the bound Space key priority as it bubbles up. Tab
	// returns Space to the button the keyboard user chose.
	pointerFocus := false
	root.OnPressInside(func() { pointerFocus = root.FocusWithin() })
	root.OnFocusLeave(func() {
		// Switching windows leaves the same control focused on return.
		if !root.FocusWithin() {
			pointerFocus = false
		}
	})
	root.OnKey(func(k ui.KeyEvent) bool {
		if k.Key == ui.KeyTab && k.Mods&^ui.Shift == 0 {
			pointerFocus = false
		}
		if !pointerFocus || k.Key != ui.KeySpace || k.Mods != 0 || sc.Editing() || c.FocusTakesText() {
			return false
		}
		a, bound := sc.Peek().Conflict(shortcuts.AppScope, shortcuts.Binding{Key: "Space"}, "")
		if bound && (!k.Repeat || a.Repeatable()) {
			RunShortcut(app, a)
		}
		return bound
	})

	nav := app.Navigation
	ui.DynamicOn(sc.Version, func(int) {
		cfg := sc.Peek()
		taken := map[[2]int]bool{}
		typing := false // whether those bound work while a field takes text
		bind := func(mods ui.Modifiers, key ui.Key, repeatable bool, fn func()) {
			typing := typing
			if taken[[2]int{int(mods), int(key)}] {
				return
			}
			taken[[2]int{int(mods), int(key)}] = true
			ui.Shortcut(mods, key, func() {
				if sc.Editing() || !typing && c.FocusTakesText() || !repeatable && c.ShortcutRepeated() {
					return
				}
				fn()
			})
		}
		for _, a := range shortcuts.Actions {
			b := cfg.App[a]
			if b == nil {
				continue
			}
			if key, ok := pages.ShortcutKeys[b.Key]; ok {
				typing = a.WhileTyping()
				bind(pages.ShortcutMods(*b), key, a.Repeatable(), func() { RunShortcut(app, a) })
			}
		}
		// Cmd+W closes the window as its close button does, while typing
		// too, as in every macOS app; Ctrl+W elsewhere, as in Flutter.
		typing = true
		bind(ui.Cmd, ui.KeyW, false, app.closeWindow)
		typing = false
		bind(ui.Shift, ui.KeyRight, true, func() { app.seekBy(seekStep) })
		bind(ui.Shift, ui.KeyLeft, true, func() { app.seekBy(-seekStep) })
		bind(ui.Cmd, ui.KeyS, false, app.Playback.ToggleShuffle)
		bind(ui.Cmd, ui.KeyR, false, app.Playback.CycleRepeat)
		bind(ui.Cmd, ui.KeyP, false, app.toggleNowPlaying)
		// F11 toggles full screen while typing too, as the window's own
		// system key does on Windows and Linux.
		typing = true
		bind(0, ui.KeyF11, false, app.toggleFullScreen)
		typing = false
		bind(ui.Cmd, ui.KeyBracketLeft, false, nav.Back)
		bind(ui.Cmd, ui.KeyBracketRight, false, nav.Forward)
		bind(ui.Cmd, ui.KeyComma, false, app.openSettings)
		for i, key := range tabKeys {
			bind(ui.Cmd, key, false, func() {
				if tabs := app.tabs(); i < len(tabs) {
					app.goTab(tabs[i])
				}
			})
		}
	})
}

// seekStep is how far Shift and an arrow move in the song.
const seekStep = 5 * time.Second

// tabKeys go to the tabs of the sidebar with Cmd.
var tabKeys = []ui.Key{ui.Key1, ui.Key2, ui.Key3, ui.Key4}

func (app App) seekBy(by time.Duration) {
	pb := app.Playback
	if pb.Current().Peek() != nil {
		pb.Seek(max(0, pb.Position().Peek()+by))
	}
}

func (app App) toggleNowPlaying() {
	nav := app.Navigation
	if nav.NowPlaying().Peek() {
		nav.CloseNowPlaying()
	} else {
		nav.OpenNowPlaying(nav.Tab().Peek())
	}
}

func (app App) closeWindow() {
	if app.CloseWindow != nil {
		app.CloseWindow()
	}
}

func (app App) toggleFullScreen() {
	if app.ToggleFullScreen != nil {
		app.ToggleFullScreen()
	}
}

func (app App) openSettings() {
	app.Navigation.CloseNowPlaying()
	app.Navigation.Go(navigation.Route{Page: navigation.Settings})
}

// tabs are the pages of the sidebar, in its order.
func (app App) tabs() []navigation.Route {
	var tabs []navigation.Route
	if app.hasTab("home") {
		tabs = append(tabs, navigation.Route{Page: navigation.Home})
	}
	if app.hasTab("browse") {
		tabs = append(tabs, navigation.Route{Page: navigation.Discover})
	}
	return append(tabs, app.Navigation.Library(), navigation.Route{Page: navigation.Search})
}

func (app App) goTab(r navigation.Route) {
	app.Navigation.CloseNowPlaying()
	app.Navigation.Go(r)
}
