// Package shell is the window around the pages: the rail on the left and the
// player bar at the bottom.
package shell

import (
	"strings"

	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/about"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/artwork"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/library"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/likes"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/lyrics"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/mcpserver"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/online"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playlists"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/plugins"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/shortcuts"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/plugin"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/nowplaying"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/pages"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
)

// App is what the window shows and controls.
type App struct {
	Navigation *navigation.Navigation
	Library    *library.Library
	Playback   *playback.Playback
	Artwork    *artwork.Artwork
	Tone       *artwork.Tone
	Palettes   *artwork.Palettes
	Lyrics     *lyrics.Lyrics
	Likes      *likes.Likes
	Content    *online.Content
	// Ahead is told what plays and what comes next, to fetch it ahead; it
	// may be nil.
	Ahead     func(current *model.Track, upcoming []*model.Track, playing bool)
	Playlists *playlists.Playlists
	Plugins   *plugins.Manager
	System    pages.System
	// Toasts is given what shows a toast, for what is told off the window.
	Toasts func(show func(string))
	Caches pages.Caches
	// Settings are the user's choices; nil in tests that need none.
	Settings *settings.Live
	// Shortcuts are the user's keys; nil in tests that need none.
	Shortcuts *shortcuts.Service
	Updater   *about.Updater
	Analytics *about.Analytics
	// Stats hears what the anonymous usage stats count; nil sends none.
	Stats Stats
	MCP   *mcpserver.Service
	// Media shows what plays in the system's controls, and MediaArt reads
	// a cover for them, done on the main thread with nil for none; nil in
	// tests that need none.
	Media    Media
	MediaArt func(cover string, done func([]byte))
	// Tray is the tray icon and its menu; nil where there is none.
	Tray Tray
	// Taskbar is the buttons on the Windows taskbar; nil elsewhere.
	Taskbar Taskbar
	// MenuBar is the menu bar; nil where there is none.
	MenuBar MenuBar
	// Notifier tells of each song as it starts; nil for none.
	Notifier Notifier
	// Dock shows the cover in the macOS Dock; nil elsewhere.
	Dock Dock
	// Island is the player around the notch; nil for none.
	Island Island
	// Caption is the window for the buttons the app draws; nil where the
	// system draws them.
	Caption *Caption
	// CloseWindow closes the window as its close button does, so keeping
	// the app running applies; nil for none.
	CloseWindow func()
	// FullScreen tells whether the window is in full screen; ToggleFullScreen
	// enters or leaves it. Both may be nil in tests.
	FullScreen       *ui.Signal[bool]
	ToggleFullScreen func()
	// ShowMainWindow restores and focuses the current window without navigating.
	ShowMainWindow func()
	// NaturalScrolling tells whether the system turns scrolls around, as
	// macOS's natural scrolling does; nil for never.
	NaturalScrolling func() bool
	// AppVersion is the version running; LogDir the folder of its log.
	AppVersion, LogDir string
}

// fullScreenActions shares one native transition between F11, the player
// and Escape. A rejected request need not get a window notification.
func fullScreenActions(app App) (toggle func(), leave func() bool) {
	screen, request := app.FullScreen, app.ToggleFullScreen
	if screen == nil || request == nil {
		return request, func() bool { return false }
	}
	c := ui.Current()
	var until time.Time
	playerEntry, cancelEntry := false, false
	toggle = func() {
		now := c.Now()
		if now.Before(until) {
			return
		}
		until = now.Add(2 * time.Second)
		playerEntry = !screen.Peek() && app.Navigation.NowPlaying().Peek()
		cancelEntry = false
		request()
	}
	ui.Watch(screen.Get, func(on, _ bool) {
		undo := on && cancelEntry && c.Now().Before(until)
		until = time.Time{}
		cancelEntry = false
		if undo {
			toggle()
		}
	})
	leave = func() bool {
		if !screen.Peek() {
			// The page may already be gone by the time the window enters.
			cancelEntry = playerEntry && c.Now().Before(until)
			return cancelEntry
		}
		if !until.IsZero() && !c.Now().Before(until) {
			// Exiting failed. Let the next Escape dismiss the page.
			until = time.Time{}
			return false
		}
		toggle()
		return true
	}
	return toggle, leave
}

// View makes what the window holds.
func View(source App) func() {
	return func() {
		app := source
		setUp(app)
		toggle, leave := fullScreenActions(app)
		app.ToggleFullScreen = toggle
		toast := newToaster()
		likeAtSource(app, toast.Show)
		views := pages.New(pages.App{
			Navigation: app.Navigation, Library: app.Library, Playback: app.Playback, Artwork: app.Artwork,
			Palettes: app.Palettes, Likes: app.Likes, Playlists: app.Playlists, Notify: toast.Show,
			Plugins: app.Plugins, Content: app.Content, System: app.System,
			Caches: app.Caches, Settings: app.Settings, Shortcuts: app.Shortcuts,
			Updater: app.Updater, Analytics: app.Analytics, MCP: app.MCP, AppVersion: app.AppVersion, LogDir: app.LogDir,
		})
		if app.Toasts != nil {
			app.Toasts(toast.Show)
		}
		toast.tellFailures(app.Playback)
		tellScans(app.Library, toast.Show)
		// A language chosen shows the whole window anew in it, as Flutter
		// builds its tree again.
		ui.DynamicOn(app.language, func(string) {
			ui.Box().Style(s.Size(s.Fill), s.Background(theme.Ground), s.Overflow(s.Clip)).Children(func() {
				space := keys(app)
				// Tab keeps to the prompt of a sign-in while it is over the rest.
				behind := views.SigningIn
				ui.Box().IgnoreInput(behind).AccessHidden(behind).Style(s.Size(s.Fill)).Children(func() {
					var under ui.Element
					ui.Box().Ref(&under).Style(s.Size(s.Fill)).Children(func() {
						page(app.Navigation, views.View)
						// Coverflow fills the window, and has its own place to move it by.
						ui.Show(func() bool { return !full(app.Navigation) }, func() {
							// The window moves by what is free of controls at its top.
							ui.Box().DragWindow().Style(
								s.Position(s.Absolute), s.Left(168), s.Right(96), s.Top(0), s.Height(72),
							)
							rail(app.Navigation, app.hasTab, views.SourceAvatar)
						})
						playerBar(app, views.SongMenu, space)
					})
					now := nowplaying.Page{
						Space:      space,
						Navigation: app.Navigation, Playback: app.Playback, Artwork: app.Artwork, Tone: app.Tone, Lyrics: app.Lyrics,
						Likes:    app.Likes,
						Settings: app.Settings,
						Notify:   toast.Show,
						Content:  app.Content, SongMenu: views.SongMenu, SongMenuItems: views.SongMenuItems,
						FullScreen: app.FullScreen, ToggleFullScreen: app.ToggleFullScreen, NaturalScrolling: app.NaturalScrolling,
						LeaveFullScreen: leave,
					}
					// What Now Playing covers costs nothing: it takes no frames.
					covered := now.View().Get
					under.Style(s.Invisible(covered))
					if app.Artwork != nil {
						app.Artwork.Cover = covered
					}
				})
				views.PluginRequests()
				toast.view(app.Navigation, func() bool { return hasBar(app) })
				if app.Caption != nil {
					app.Caption.view()
				}
			})
		})
	}
}

// tellScans tells of folders a scan couldn't read, and of one the user asked
// for that found no music.
func tellScans(lib *library.Library, toast func(string)) {
	ui.Watch(lib.Scans().Get, func(now, before int) {
		if now == before {
			return
		}
		end := lib.Ending()
		if end.Unreadable > 0 {
			toast(l10n.SourceFoldersUnreadable(end.Unreadable))
		}
		if end.Nothing {
			toast(l10n.SourceNoMusicFound())
		}
	})
}

// language is the language chosen, for the window to follow.
func (app App) language() string {
	if app.Settings == nil {
		return ""
	}
	return app.Settings.Language().Get()
}

// likeAtSource has the likes of online songs reach their source.
func likeAtSource(app App, toast func(string)) {
	if app.Content == nil || app.Likes == nil || app.Likes.Send != nil {
		return
	}
	app.Likes.AllowChange = func(key string) bool {
		source, _, _ := strings.Cut(key, ":")
		if source == "" || source == model.SourceLocal || app.Content.SourceCan(source, "like") {
			return true
		}
		toast(l10n.ToastLikesReadOnly())
		return false
	}
	app.Likes.Send = func(key string, on bool, done func(error)) {
		source, id, _ := strings.Cut(key, ":")
		if source == "" || source == model.SourceLocal {
			done(nil)
			return
		}
		app.Content.Like(&model.Track{Source: source, ID: id}, on, done)
	}
	app.Likes.Ask = app.Content.IsLiked
	ui.WatchFunc(func() []playback.Entry { app.Playback.Current().Get(); return app.Playback.UpNext().Get() },
		func(next, _ []playback.Entry) {
			songs := []*model.Track{app.Playback.Current().Peek()}
			for _, e := range next {
				songs = append(songs, e.Track)
			}
			app.Likes.Check(songs...)
		}, nil)
	app.Likes.Failed = func(on bool, err error) {
		fallback := l10n.ToastLikeFailed()
		if !on {
			fallback = l10n.ToastUnlikeFailed()
		}
		toast(l10n.Why(err, fallback))
	}
}

// setUp connects what goes with the current song, and styles the window.
func setUp(app App) {
	showMedia(app)
	showTray(app)
	showTaskbar(app)
	showMenuBar(app)
	notifyTracks(app)
	showDock(app)
	showIsland(app)
	countUse(app)
	if m := app.MCP; m != nil {
		// Sources loading or going change the tools clients may call.
		ui.Watch(func() [2]int { core, lazy := m.Counts(); return [2]int{core, lazy} }, func(v, prev [2]int) {
			if v != prev {
				m.ToolsChanged()
			}
		})
	}
	if app.Plugins != nil {
		app.Lyrics.Settled = func() { app.Plugins.LyricsChanged(lyricsAnswer(app.Playback, app.Lyrics)) }
	}
	ui.Watch(app.Playback.Current().Get, func(song, _ *model.Track) {
		if song == nil {
			song = &model.Track{}
		}
		app.Lyrics.Show(song)
		app.Tone.Follow(song.Cover)
		if song.ID == "" {
			app.Navigation.CloseNowPlaying()
		}
	})

	ui.Watch(app.Library.Scans().Get, func(int, int) { app.Lyrics.Reload() })
	if app.Plugins != nil {
		app.Playback.Report(playback.Reports{
			Started: app.Plugins.NowPlaying, Heard: app.Plugins.Scrobble, Ended: app.Plugins.PlayEnded,
			State:  app.Plugins.PlaybackChanged,
			Wanted: func() bool { return app.Plugins.Hears("playback") },
		})
		ui.Watch(func() string {
			if t := app.Playback.Current().Get(); t != nil && app.Playback.Playing().Get() {
				return t.Source
			}
			return ""
		}, func(source, _ string) { app.Plugins.SetPlaying(source) })
		startWithSource(app)
		if app.Settings != nil && app.Lyrics != nil {
			type provider struct {
				id     string
				source *plugin.Source
			}
			ui.Watch(func() provider {
				app.Plugins.Watch()
				id := app.Settings.LyricsProvider()
				return provider{id, app.Plugins.Plugin(id)}
			}, func(now, old provider) {
				if now != old {
					app.Lyrics.Reload()
				}
			})
		}
		// With a plugin as the source, the folders of the computer wait to be
		// looked through until its library shows.
		ui.Watch(func() bool {
			app.Plugins.Watch()
			c := app.Plugins.Chosen()
			return c == model.SourceLocal || !app.Plugins.Starting() && app.Plugins.Plugin(c) == nil
		}, func(local, _ bool) {
			if local {
				app.Library.Enter()
			}
		})
		// The playlists are the source's: another source has others.
		type from struct{ source, account string }
		ui.Watch(func() from {
			app.Plugins.Watch()
			f := from{source: sourceKey(app.Plugins.Chosen(), app.Plugins.Current() != nil)}
			if app.Content != nil {
				app.Content.Revision().Get()
				f.account = app.Content.Space(app.Plugins.Chosen())
			}
			return f
		}, func(now, old from) {
			if now.source == old.source {
				app.Playlists.Reset() // another account's
				return
			}
			app.Playlists.Switch()
		})
		if app.Content != nil {
			// A source in use that runs, another account, and what was kept
			// forgotten: each has other first pages to fetch.
			type first struct {
				source, account string
				revision        int
			}
			ui.Watch(func() first {
				app.Plugins.Watch()
				id := app.Plugins.Chosen()
				if app.Plugins.Current() == nil {
					id = ""
				}
				return first{id, app.Content.Space(id), app.Content.Revision().Get()}
			}, func(now, _ first) { app.Content.FetchIdle(now.source) })
		}
	}
	if app.Ahead != nil {
		ui.Effect(func() {
			current, playing := app.Playback.Current().Get(), app.Playback.Playing().Get()
			var upcoming []*model.Track
			for _, e := range app.Playback.UpNext().Get() {
				upcoming = append(upcoming, e.Track)
			}
			app.Ahead(current, upcoming, playing)
		})
	}

	c := ui.Current()
	if app.Settings == nil {
		c.SetTheme(theme.Window(pages.SwatchColors[0]))
	} else {
		ui.Effect(func() { c.SetTheme(theme.Window(pages.SwatchColors[app.Settings.Swatch()])) })
	}
	ui.Effect(func() {
		look := s.Of(
			s.Background(theme.Tip), s.Shadow(s.BoxShadow{Y: 6, Blur: 19.5, Color: s.RGBA(0, 0, 0, 0.4)}),
		)
		if app.Navigation.NowPlaying().Get() {
			look = s.Background(s.RGBA(0, 0, 0, 0.75)) // over the color of a cover
		}
		c.SetTooltipStyle(s.Of(
			s.Height(30), s.Padding(0, 14), s.Radius(15), s.Align(s.Center), s.Justify(s.Center), look,
			theme.Text(12, 700, theme.Body), s.TextColor(theme.Ink),
			ui.Animate(&ui.Transition{Opacity: true, Pose: true, Animation: theme.Curve(140*time.Millisecond, theme.EaseOut)}),
			s.Enter(s.Opacity(0), s.Y(4)), s.Exit(),
		))
	})
}

// page shows the place gone to. One fades out on its way left before the next
// fades in from the right, or the other way round on the way back. The tabs of
// the library are one page, which moves between them itself.
func page(nav *navigation.Navigation, view func(navigation.Route)) {
	const (
		half  = 160 * time.Millisecond
		slide = 24
	)
	come := ui.Animate(&ui.Transition{
		Opacity: true, Pose: true, AfterExits: true,
		Animation: theme.Curve(half, ui.Linear), ExitDuration: half, ExitEase: ui.Linear,
	})
	place := func() navigation.Route {
		r := nav.Route().Get()
		if r.Page == navigation.Library || r.Page == navigation.Coverflow {
			r.Tab = ""
		}
		return r
	}
	ui.DynamicOn(place, func(navigation.Route) {
		side := func() float32 {
			if nav.WentBack().Peek() {
				return -1
			}
			return 1
		}()
		left := float32(railWidth)
		if ui.Untrack(func() bool { return full(nav) }) {
			left = 0
		}
		ui.Column().Style(
			s.Position(s.Absolute), s.Left(left), s.Right(0), s.Top(0), s.Bottom(0),
			come, s.Enter(s.Opacity(0), s.X(slide*side)), s.Exit(s.Opacity(0), s.X(-slide*side)),
		).Children(func() { view(nav.Route().Peek()) })
	})
}

// full reports whether the page fills the window, without the rail.
func full(nav *navigation.Navigation) bool { return nav.Route().Get().Page == navigation.Coverflow }

func sourceKey(id string, running bool) string {
	if running {
		return id + "+"
	}
	return id
}

// hasTab reports whether the source in use has the page op gives, following
// changes. One still starting is taken to have it.
func (app App) hasTab(op string) bool {
	if app.Plugins == nil || app.Content == nil {
		return false
	}
	app.Plugins.Watch()
	return app.Plugins.Starting() || app.Content.SourceCan(app.Plugins.Chosen(), op)
}
