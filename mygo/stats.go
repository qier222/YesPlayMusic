package main

import (
	"runtime"
	"strconv"

	"github.com/egoist/mygo"

	"github.com/qier222/YesPlayMusic/mygo/internal/analytics"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/about"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/library"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/mcpserver"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/online"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/plugins"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	models "github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
)

// measurementID is the GA4 stream the anonymous stats go to. Only a release
// sets it (-ldflags "-X main.measurementID=G-…"): other builds and tests send
// nothing.
var measurementID = ""

// statsEndpoint is where the stats go; the e2e build points it at a fake.
var statsEndpoint = analytics.Collect

func newStats(dataDir, version string) *analytics.Client {
	endpoint := statsEndpoint
	if measurementID == "" {
		endpoint = ""
	}
	locale := ""
	if l := mygo.App.PreferredLanguages(); len(l) > 0 {
		locale = l[0]
	}
	return analytics.New(analytics.Options{
		Endpoint: endpoint, MeasurementID: measurementID, AppVersion: version,
		File:      dataDir + "/analytics.json",
		Locale:    locale,
		UserAgent: analytics.UserAgent(runtime.GOOS),
		Screen: func() string {
			b := mygo.Screen.PrimaryDisplay().Bounds
			if b.Width <= 0 || b.Height <= 0 {
				return ""
			}
			return strconv.Itoa(b.Width) + "x" + strconv.Itoa(b.Height)
		},
	})
}

// shellStats is what the interface tells the stats.
type shellStats struct {
	c       *analytics.Client
	streams *online.Streams
}

func (s shellStats) Event(name string, p map[string]any) { s.c.Event(name, p) }

func (s shellStats) Cached(t *models.Track) bool {
	return t.Source != models.SourceLocal && s.streams.Audio.Has(s.streams.Key(t))
}

// daily are the events sent each day, as Flutter's app_active and snapshot:
// the system, the settings and the plugins. On the main thread.
type daily struct {
	window   func() *mygo.Window
	prefs    *settings.Settings
	updater  *about.Updater
	songs    *library.Library
	plugins  *plugins.Manager
	mcp      *mcpserver.Service
	language func() string
}

func (d daily) events() []analytics.Event {
	active := map[string]any{
		"os": osName(runtime.GOOS), "os_version": platform.OSVersion(), "arch": archName(runtime.GOARCH),
		"auto_check_update": strconv.FormatBool(d.updater.AutoCheck()),
	}
	if l := mygo.App.PreferredLanguages(); len(l) > 0 {
		active["system_locale"] = l[0]
	}
	if w := d.window(); w != nil {
		b := w.Bounds()
		disp := mygo.Screen.DisplayMatching(b)
		if disp.ScaleFactor > 0 {
			active["display_scale"] = analytics.Scale(disp.ScaleFactor)
		}
		if b.Width > 0 {
			active["window_size"] = analytics.WindowSize(float64(b.Width))
		}
	}
	st := d.plugins.State()
	swatch := settings.Swatches[d.prefs.Swatch()]
	out := []analytics.Event{
		{Name: "app_active", Params: active},
		{Name: "settings_state", Params: map[string]any{
			"ui_language":        d.language(),
			"music_source":       d.prefs.Source(),
			"theme_mode":         "dark",
			"accent_swatch":      swatch,
			"local_library_size": analytics.LibrarySize(len(d.songs.Tracks().Peek())),
			"mini_lyric":         strconv.FormatBool(d.prefs.On(settings.MiniLyric)),
			"minimize_to_tray":   strconv.FormatBool(d.prefs.On(settings.KeepRunning)),
			"mcp_enabled":        strconv.FormatBool(d.mcp.Config().Enabled),
			"plugin_count":       len(st.Plugins) + len(st.Disabled),
		}},
	}
	for _, s := range st.Plugins {
		out = append(out, analytics.Event{Name: "plugin_state", Params: map[string]any{
			"plugin_id": s.Info().ID, "plugin_version": s.Info().Version, "plugin_enabled": "true",
		}})
	}
	for _, m := range st.Disabled {
		out = append(out, analytics.Event{Name: "plugin_state", Params: map[string]any{
			"plugin_id": m.Info.ID, "plugin_version": m.Info.Version, "plugin_enabled": "false",
		}})
	}
	return out
}

// osName and archName are the system and processor as Flutter's stats name
// them.
func osName(goos string) string {
	if goos == "darwin" {
		return "macos"
	}
	return goos
}

func archName(goarch string) string {
	if goarch == "amd64" {
		return "x64"
	}
	return goarch
}

type analyticsEvent = analytics.Event
