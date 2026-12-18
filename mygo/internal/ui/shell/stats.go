package shell

import (
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// Stats is the anonymous usage stats: which pages open and which source
// plays, never which song.
type Stats interface {
	Event(name string, params map[string]any)
	// Cached reports whether the song's audio is in the cache already.
	Cached(t *model.Track) bool
}

// countUse tells the stats of each page that opens, Now Playing's tabs too,
// and of each song that starts playing.
func countUse(app App) {
	if app.Stats == nil {
		return
	}
	nav := app.Navigation
	ui.Watch(func() string {
		if nav.NowPlaying().Get() {
			return "/now-playing/" + nav.Tab().Get().Name()
		}
		return nav.Route().Get().Kind()
	}, func(page, _ string) {
		app.Stats.Event("page_open", map[string]any{"app_page": page})
	})
	// A song counts as it starts playing, once until another plays: not as
	// a queue restored at launch shows, nor as it pauses and goes on.
	type now struct {
		song    *model.Track
		playing bool
	}
	var counted *model.Track
	ui.Watch(func() now { return now{app.Playback.Current().Get(), app.Playback.Playing().Get()} }, func(v, prev now) {
		if v.song != prev.song {
			counted = nil
		}
		if v.song == nil || !v.playing || counted == v.song {
			return
		}
		counted = v.song
		app.Stats.Event("play", map[string]any{
			"music_source": v.song.Source, "from_cache": strconv.FormatBool(app.Stats.Cached(v.song)),
		})
	})
}
