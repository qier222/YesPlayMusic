package shell

import (
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
)

// Taskbar is the row of buttons under the window's preview on the Windows
// taskbar. RunTray does what they ask.
type Taskbar interface {
	Show(TaskbarState)
}

// TaskbarState is what the buttons show. They hide while it is not Active,
// as nothing plays then.
type TaskbarState struct {
	Active, Playing, Liked bool
	// What each button does, as its tooltip.
	Previous, PlayPause, Next, Like string
}

func showTaskbar(app App) {
	bar := app.Taskbar
	if bar == nil {
		return
	}
	ui.Watch(func() TaskbarState {
		app.language()
		st := TaskbarState{Previous: l10n.ActionPrev(), PlayPause: l10n.ActionPlay(), Next: l10n.ActionNext(), Like: l10n.ActionLike()}
		t := app.Playback.Current().Get()
		if t == nil {
			return st
		}
		st.Active = true
		if !t.FromPlugin() {
			st.Like = ""
		}
		if app.Playback.Playing().Get() {
			st.Playing, st.PlayPause = true, l10n.ActionPause()
		}
		if t.FromPlugin() && app.Likes != nil && app.Likes.Has(t.Key()) {
			st.Liked, st.Like = true, l10n.ActionUnlike()
		}
		return st
	}, func(st, _ TaskbarState) { bar.Show(st) })
}
