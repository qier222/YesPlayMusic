package shell

import (
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
)

// Dock is the app's icon in the macOS Dock.
type Dock interface {
	// ShowArt shows a cover, PNG or JPEG, in the icon's place.
	ShowArt(art []byte)
	// Restore brings back the app's own icon.
	Restore()
}

type dockState struct {
	on, playing bool
	cover       string
}

// showDock shows the cover of the song in the Dock while it plays, as
// Flutter: paused, without a cover or turned off, the icon is the app's.
func showDock(app App) {
	d := app.Dock
	if d == nil || app.MediaArt == nil {
		return
	}
	pb := app.Playback
	shown := false
	var want dockState
	ui.Watch(func() dockState {
		st := dockState{on: app.Settings == nil || app.Settings.On(settings.DockArt), playing: pb.Playing().Get()}
		if t := pb.Current().Get(); t != nil {
			st.cover = t.Cover
		}
		return st
	}, func(st, _ dockState) {
		want = st
		if !st.on || !st.playing || st.cover == "" {
			if shown {
				d.Restore()
				shown = false
			}
			return
		}
		app.MediaArt(st.cover, func(art []byte) {
			if want != st {
				return
			}
			if art == nil {
				if shown {
					d.Restore()
					shown = false
				}
				return
			}
			d.ShowArt(art)
			shown = true
		})
	})
}
