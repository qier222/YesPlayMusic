package shell

import (
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// startWithSource begins at the page of the source in use: its Home, or its
// Discover, or the library. Another source begins there anew, as the pages
// gone through are of the one left.
func startWithSource(app App) {
	if app.Content == nil {
		return
	}
	nav := app.Navigation
	if app.Settings != nil && app.Plugins.Chosen() != model.SourceLocal {
		if at, ok := navigation.Start(app.Settings.Start()); ok {
			nav.StartAt(at)
		}
	}
	type source struct {
		id             string
		starting       bool
		home, discover bool
	}
	ui.Watch(func() source {
		app.Plugins.Watch()
		return source{app.Plugins.Chosen(), app.Plugins.Starting(), app.hasTab("home"), app.hasTab("browse")}
	}, func(now, before source) {
		start := nav.Library()
		if now.home {
			start = navigation.Route{Page: navigation.Home}
		} else if now.discover {
			start = navigation.Route{Page: navigation.Discover}
		}
		first := before == source{}
		switch {
		case !first && now.id != before.id:
			nav.CloseNowPlaying()
			nav.Restart(start)
		case (first || before.starting) && !now.starting && now.id != model.SourceLocal:
			nav.StartAt(start)
		}
		if first || now.starting {
			return
		}
		if app.Settings != nil {
			app.Settings.SetStart(start.Kind())
		}
		// A plugin loaded again, or gone, may not have the page that shows.
		if at := nav.Route().Peek().Page; at == navigation.Home && !now.home || at == navigation.Discover && !now.discover {
			nav.Replace(nav.Library())
		}
	})
}
