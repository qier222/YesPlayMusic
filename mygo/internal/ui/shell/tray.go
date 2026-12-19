package shell

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
)

// Tray is the icon in the Windows tray and the Linux StatusNotifier area.
// It shows only while closing the window keeps the app running, as in
// Flutter; macOS has none.
type Tray interface {
	// Show shows the icon with its menu, and tip as its tooltip.
	Show(items []TrayItem, tip string)
	Hide()
}

// TrayItem is one row of the tray menu; one with no ID is a separator.
type TrayItem struct {
	ID       TrayAction
	Label    string
	Checked  bool
	Disabled bool
	// Default is the item a click on the icon does.
	Default bool
}

// TrayAction names what a tray item does.
type TrayAction string

const (
	TraySeparator  TrayAction = ""
	TrayNowPlaying TrayAction = "now"
	TrayPlayPause  TrayAction = "playPause"
	TrayPrevious   TrayAction = "previous"
	TrayNext       TrayAction = "next"
	TrayLike       TrayAction = "like"
	TrayShuffle    TrayAction = "shuffle"
	TrayRepeat     TrayAction = "repeat"
	TrayShowWindow TrayAction = "show"
	TrayQuit       TrayAction = "quit"
)

// TrayMenu is the tray menu for what plays now: its controls while a song
// is loaded, then showing the window and quitting.
func TrayMenu(app App) []TrayItem {
	var items []TrayItem
	pb := app.Playback
	if t := pb.Current().Get(); t != nil {
		if header := TrayTip(t, 64); t.Title != "" {
			items = append(items, TrayItem{ID: TrayNowPlaying, Label: header, Disabled: true}, TrayItem{})
		}
		play := l10n.ActionPlay()
		if pb.Playing().Get() {
			play = l10n.ActionPause()
		}
		like := l10n.ActionLike()
		if app.Likes != nil && app.Likes.Has(t.Key()) {
			like = l10n.ActionUnlike()
		}
		repeat := l10n.MiniRepeatOn()
		if pb.Repeat().Get() == playback.RepeatOne {
			repeat = l10n.MiniRepeatOne()
		}
		items = append(items,
			TrayItem{ID: TrayPlayPause, Label: play},
			TrayItem{ID: TrayPrevious, Label: l10n.ActionPrev()},
			TrayItem{ID: TrayNext, Label: l10n.ActionNext()})
		if t.FromPlugin() {
			items = append(items, TrayItem{ID: TrayLike, Label: like})
		}
		items = append(items,
			TrayItem{},
			TrayItem{ID: TrayShuffle, Label: l10n.ActionShuffle(), Checked: pb.Shuffle().Get()},
			TrayItem{ID: TrayRepeat, Label: repeat, Checked: pb.Repeat().Get() != playback.RepeatOff},
			TrayItem{},
		)
	}
	return append(items,
		TrayItem{ID: TrayShowWindow, Label: l10n.TrayShowWindow(), Default: true},
		TrayItem{},
		TrayItem{ID: TrayQuit, Label: l10n.TrayQuit()},
	)
}

// TrayTip names a song as the tray does, "title - artist", cut to max
// characters ending in "..."; the app's name when there is none.
func TrayTip(t *model.Track, max int) string {
	if t == nil || t.Title == "" {
		return l10n.AppName
	}
	full := t.Title
	if a := t.ArtistNames(); a != "" {
		full += " - " + a
	}
	if r := []rune(full); len(r) > max {
		full = string(r[:max-3]) + "..."
	}
	return full
}

// RunTray does what a playback item of the tray menu asks; showing the
// window and quitting are the system's.
func RunTray(app App, a TrayAction) {
	pb := app.Playback
	switch a {
	case TrayPlayPause:
		pb.Toggle()
	case TrayPrevious:
		pb.Previous()
	case TrayNext:
		pb.Next()
	case TrayLike:
		if t := pb.Current().Peek(); t.FromPlugin() && app.Likes != nil {
			app.Likes.Toggle(t.Key())
		}
	case TrayShuffle:
		pb.ToggleShuffle()
	case TrayRepeat:
		pb.CycleRepeat()
	}
}

// keepsRunning tells whether closing the window keeps the app running; on
// until turned off.
func (app App) keepsRunning() bool {
	return app.Settings == nil || app.Settings.On(settings.KeepRunning)
}

type trayState struct {
	shown bool
	key   string
	items []TrayItem
	tip   string
}

// showTray keeps the tray showing the menu for what plays, while the app
// keeps running with its window closed.
func showTray(app App) {
	tr := app.Tray
	if tr == nil {
		return
	}
	shown := false
	ui.WatchFunc(func() trayState {
		app.language()
		if !app.keepsRunning() {
			return trayState{}
		}
		items := TrayMenu(app)
		var b strings.Builder
		for _, it := range items {
			b.WriteString(string(it.ID) + "\x00" + it.Label + "\x00")
			if it.Checked {
				b.WriteString("x")
			}
			b.WriteString("\x01")
		}
		tip := TrayTip(app.Playback.Current().Get(), 127)
		b.WriteString(tip)
		return trayState{shown: true, key: b.String(), items: items, tip: tip}
	}, func(st, _ trayState) {
		switch {
		case st.shown:
			tr.Show(st.items, st.tip)
			shown = true
		case shown:
			tr.Hide()
			shown = false
		}
	}, func(a, b trayState) bool { return a.shown == b.shown && a.key == b.key })
}
