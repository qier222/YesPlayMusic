package shell_test

import (
	"encoding/json"
	"maps"
	"path/filepath"
	"runtime"

	"context"
	"fmt"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/plugins"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/shortcuts"
	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
	"github.com/qier222/YesPlayMusic/mygo/internal/plugin"
	"image"
	"image/color"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/about"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/artwork"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/library"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/likes"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/lyrics"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/online"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playlists"
	files "github.com/qier222/YesPlayMusic/mygo/internal/library"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/player"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/assets"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/pages"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

func TestMain(m *testing.M) {
	if err := assets.RegisterFonts(); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

// engine notes what it is told, and plays nothing.
type engine struct {
	playback.Engine // what the tests have no need for

	loaded string
	load   uint64
	paused bool
	seeks  []time.Duration
	volume float64
}

func (e *engine) Load(f player.File, _ time.Duration, paused bool) {
	e.load, e.loaded, e.paused = f.ID, f.Path, paused
}
func (e *engine) SetPaused(paused bool)         { e.paused = paused }
func (e *engine) Seek(to time.Duration)         { e.seeks = append(e.seeks, to) }
func (e *engine) SetVolume(v float64)           { e.volume = v }
func (e *engine) SetEqualizer(model.Gains)      {}
func (e *engine) Levels() (player.Levels, bool) { return player.Levels{}, false }
func (e *engine) SetFade(float64)               {}
func (e *engine) Queue(player.File)             {}
func (e *engine) Unqueue()                      {}
func (e *engine) Stop()                         {}

// noSession starts with an empty queue, or the songs restored names.
type noSession struct{}

// restored are the songs a run left in the queue, and chosen the source it
// left in use, for a test to set.
var (
	restored []*model.Track
	chosen   string
)

func (noSession) Load() (platform.Queue, platform.Place, error) {
	return platform.Queue{Tracks: restored}, platform.Place{Position: 42 * time.Second, Repeat: "all"}, nil
}
func (noSession) SaveQueue(platform.Queue) error { return nil }
func (noSession) SavePlace(platform.Place) error { return nil }

// window is the app's interface in a test, over songs that do not exist.
type window struct {
	*ui.Tester
	t        *testing.T
	engine   *engine
	playback *playback.Playback

	plugins     *plugins.Manager
	pick        string // what a folder or file dialog answers
	copied      string
	content     *online.Content
	accounts    map[string]string // who is signed in, by source
	likes       *likes.Likes
	caches      map[model.CacheKind]int64
	cleared     []model.CacheKind
	playlists   *playlists.Playlists
	settings    *settings.Live
	prefs       platform.PrefsFile
	pluginPrefs platform.PrefsFile
	shortcuts   *shortcuts.Service
	updater     *about.Updater
	mcp         *fakeMCP
	media       *fakeMedia
	dock        []string
	tray        *fakeTray
	menuBar     *fakeMenuBar
	notices     []shell.TrackNotice
	stats       []string
	noArt       bool
	app         shell.App
	opened      []string
	queries     []string
	hits        []model.SearchHit

	mu     sync.Mutex
	posted []func()
}

const (
	width  = 1440
	height = 900
	songs  = 60
)

func open(t *testing.T) *window { t.Helper(); return openWith(t, nil) }

// openWith opens the window over a source of playlists, which may be nil, of
// the app as changed.
func openWith(t *testing.T, src playlists.Source, changes ...func(*shell.App)) *window {
	t.Helper()
	w := launch(t, src, changes...)
	w.until(func() bool { return w.HasText("Song 1") && !w.app.Library.Scanning().Peek() })
	return w
}

// launch opens the window without waiting for the songs of the computer.
func launch(t *testing.T, src playlists.Source, changes ...func(*shell.App)) *window {
	t.Helper()
	w := &window{t: t, engine: &engine{}, caches: map[model.CacheKind]int64{
		model.CacheAPI: 3 << 20, model.CacheAudio: 600 << 20, model.CacheImages: 20 << 20, model.CacheColors: 1 << 10,
	}}
	w.playback = playback.New(w.engine, playback.Options{
		Sound: playback.Sound{Volume: 0.5}, SaveSound: func(playback.Sound) {}, Session: noSession{}, Post: w.post,
		Streams: streams{},
		Station: func(st model.Origin, seed string, done func([]*model.Track, error)) {
			w.content.MoreOfStation(st, seed, done)
		},
	})
	t.Cleanup(w.playback.Close)
	lib := library.New(scanned{}, w.post)
	cover := func(string, int) (image.Image, error) {
		img := image.NewRGBA(image.Rect(0, 0, 96, 96))
		for i := range 96 * 96 {
			img.Set(i%96, i/96, color.RGBA{uint8(i % 96 * 2), 90, uint8(i / 96 * 2), 255})
		}
		return img, nil
	}
	// The tests start on the songs: the library opens on the albums.
	nav := navigation.New()
	nav.Replace(navigation.Route{Page: navigation.Library, Tab: navigation.Songs})
	w.pluginPrefs = platform.NewPrefsFile(t.TempDir())
	prefs := settings.New(w.pluginPrefs)
	t.Cleanup(prefs.Flush) // or it is written as its folder goes
	prefs.SetSource(chosen)
	// Made before the plugins, so it goes after they close: a source that
	// answers as the test ends must not write into a folder being removed.
	contentDir := t.TempDir()
	w.plugins = plugins.New(plugins.Options{
		Explain: l10n.Explain,
		Root:    filepath.Join(t.TempDir(), "plugins"), DataRoot: filepath.Join(t.TempDir(), "plugin-data"),
		AppVersion: "3.1.1", Prefs: prefs, Post: w.post,
		SourceChanged: w.playback.Leave,
		SetPlaying:    w.playback.SetCurrentPlaying,
		Ask: func(_ *plugin.Source, op string, _ map[string]any) (any, error) {
			answer := make(chan any, 1)
			w.post(func() { answer <- shell.PlayerAnswer(op, w.playback, w.app.Lyrics) })
			return <-answer, nil
		},
	})
	t.Cleanup(w.plugins.Close)
	w.content = &online.Content{Data: &online.Data{Dir: contentDir}, Plugin: w.plugins.Plugin, Chosen: w.plugins.Chosen, Post: w.post}
	w.content.Account = func(source string) string { return w.accounts[source] }
	w.likes = likes.New()
	w.playlists = playlistsOf(w, src)
	w.prefs = platform.NewPrefsFile(t.TempDir())
	w.settings = settings.NewLive(settings.New(w.prefs))
	t.Cleanup(w.settings.Flush) // or it is written as its folder goes
	w.settings.OnLang = append(w.settings.OnLang, l10n.Set)
	t.Cleanup(func() { l10n.Set("zh") })
	w.media = &fakeMedia{}
	w.tray = &fakeTray{}
	w.menuBar = &fakeMenuBar{}
	w.mcp = &fakeMCP{}
	w.updater = about.NewUpdater("3.1.1", false)
	w.updater.Post = w.post
	w.updater.Latest = func() (string, string, bool, error) { return "3.2.0", "https://example.invalid/3.2.0", true, nil }
	w.shortcuts = shortcuts.New(nil, runtime.GOOS == "darwin", func(b json.RawMessage) { w.settings.SetRaw("shortcuts", b) })
	w.app = shell.App{
		Navigation: nav, Library: lib, Playback: w.playback, Artwork: artwork.New(cover, w.post),
		Tone: artwork.NewTone(cover, w.post), Palettes: artwork.NewPalettes(cover, w.post, noColors{}), Lyrics: lyrics.New(words, w.post), Likes: w.likes,
		Playlists: w.playlists,
		Plugins:   w.plugins,
		Settings:  w.settings,
		Shortcuts: w.shortcuts,
		Media:     w.media, MediaArt: func(cover string, done func([]byte)) {
			if w.noArt {
				done(nil)
				return
			}
			done([]byte("art of " + cover))
		},
		Tray:     w.tray,
		MenuBar:  w.menuBar,
		Dock:     dockFunc{w},
		Stats:    statsFunc{w},
		Notifier: noticeFunc(func(n shell.TrackNotice) { w.notices = append(w.notices, n) }),
		Updater:  w.updater, Analytics: about.NewAnalytics(true, nil), MCP: w.mcp.service(), AppVersion: "3.1.1", LogDir: "/tmp/ypm-logs",
		Caches: pages.Caches{
			Sizes: func(done func(model.CacheSizes)) { done(maps.Clone(w.caches)) },
			Clear: func(kinds []model.CacheKind, done func()) {
				w.cleared = kinds
				for _, k := range kinds {
					delete(w.caches, k)
				}
				done()
			},
		},
		Content: w.content,
		System: pages.System{
			OpenURL: func(u string) { w.opened = append(w.opened, u) }, OpenPath: func(p string) { w.opened = append(w.opened, p) }, Copy: func(s string) { w.copied = s },
			PickFolder: func(done func(string)) { done(w.pick) }, PickZip: func(done func(string)) { done(w.pick) },
			SaveSearches: func(q []string, h []model.SearchHit) { w.queries, w.hits = q, h },
			Post:         w.post,
		},
	}
	for _, change := range changes {
		change(&w.app)
	}
	w.Tester = ui.NewTester(shell.View(w.app), width, height)
	t.Cleanup(w.Close)
	w.app.Library.Open(nil, w.plugins.Chosen() != model.SourceLocal)
	return w
}

// words are the lyrics of Song 1: sixty lines, one each two seconds from the
// second one on, with a rest of two seconds after the tenth. The first has a
// translation. The other songs have none.
func words(song *model.Track) *model.Lyrics {
	if song.ID != "/music/001.m4a" {
		return nil
	}
	lines := []model.LyricLine{{Start: 2 * time.Second, Text: "Line 1", Translation: "第一行"}}
	for i := 2; i <= 60; i++ {
		at := time.Duration(2*i) * time.Second
		if i == 11 {
			lines = append(lines, model.LyricLine{Start: at})
		}
		if i > 10 {
			at += 2 * time.Second
		}
		lines = append(lines, model.LyricLine{Start: at, Text: fmt.Sprintf("Line %d", i)})
	}
	return &model.Lyrics{Lines: lines}
}

// scanned is a library of made-up songs, twenty in each month.
type scanned struct{}

func (scanned) Load([]string) []*model.Track { return nil }

func (scanned) Scan(context.Context, []string, bool, func(int)) (files.Result, error) {
	var tracks []*model.Track
	for i := range songs {
		tracks = append(tracks, &model.Track{
			Source: model.SourceLocal, ID: fmt.Sprintf("/music/%03d.m4a", i+1), Title: fmt.Sprintf("Song %d", i+1),
			Artists: []model.ArtistRef{{Name: "Artist"}}, Album: model.AlbumRef{Name: "Album"}, Cover: fmt.Sprint(i % 8),
			Duration: 200 * time.Second, Added: time.Date(2024, time.Month(6-i/20), 28-i%20, 0, 0, 0, 0, time.UTC),
		})
		if i%2 == 1 { // enough artists to fill the window
			name := fmt.Sprintf("Guest %02d", i/2)
			tracks[i].Artists = []model.ArtistRef{{ID: "ar:" + name, Name: name}}
		}
	}
	return files.Result{Tracks: tracks, Changed: true}, nil
}

func (w *window) post(fn func()) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.posted = append(w.posted, fn)
}

// step shows what was posted, some time later.
func (w *window) step(d time.Duration) {
	w.mu.Lock()
	posted := w.posted
	w.posted = nil
	w.mu.Unlock()
	for _, fn := range posted {
		fn()
	}
	w.Advance(d)
}

func (w *window) until(done func() bool) {
	w.t.Helper()
	// Plugins answer on their own goroutines, slowly when the machine is busy.
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); {
		w.step(10 * time.Millisecond)
		if done() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	w.t.Fatalf("gave up waiting; the window shows %q", w.Texts())
}

// position has the engine tell how far the song is.
func (w *window) position(at time.Duration) {
	w.playback.Handle(player.Event{Kind: player.EventPosition, ID: w.engine.load, Time: at})
	w.Frame()
}

// shown finds what a user sees: not what is hidden under Now Playing.
func (w *window) shown(label string) (ui.Rect, bool) {
	for _, a := range w.AccessAll() {
		if a.Name == label && !a.Offscreen {
			return a.Bounds, true
		}
	}
	return ui.Rect{}, false
}

// clickScrolled clicks what is labeled so, scrolling the page down to it
// first as a user would: Settings grows past the window.
func (w *window) clickScrolled(label string) {
	w.t.Helper()
	for range 20 {
		if w.Click(label) == nil {
			w.step(300 * time.Millisecond)
			return
		}
		w.Scroll(ui.Point{X: width / 2, Y: height / 2}, 0, 120)
		w.step(300 * time.Millisecond)
	}
	w.t.Fatalf("no %q to click; the window shows %q", label, w.Texts())
}

// middle is the middle of what is labeled so.
func (w *window) middle(label string) ui.Point {
	w.t.Helper()
	r, ok := w.shown(label)
	if !ok {
		w.t.Fatalf("no %q in %q", label, w.Texts())
	}
	return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
}

// noColors keeps no colors of covers between runs.
type noColors struct{}

func (noColors) Load() map[string]uint32      { return nil }
func (noColors) Save(map[string]uint32) error { return nil }

// streams finds every online song at once.
type streams struct{}

func (streams) Resolve(t *model.Track) (string, map[string]string, error) {
	return "https://stream.test/" + t.ID, nil, nil
}

func (s streams) Reopen(t *model.Track) (string, map[string]string, error) {
	return s.Resolve(t)
}

func (s streams) Ready(t *model.Track) (string, map[string]string, bool) {
	path, headers, _ := s.Resolve(t)
	return path, headers, true
}

// oneSource answers for whatever source is in use.
type oneSource struct {
	w   *window
	src playlists.Source
}

func (o oneSource) Chosen() string             { return o.w.plugins.Chosen() }
func (o oneSource) At(string) playlists.Source { return o.src }

// playlistsOf are the playlists of src, or of the plugins without one.
func playlistsOf(w *window, src playlists.Source) *playlists.Playlists {
	if src != nil {
		return playlists.NewOf(oneSource{w, src}, w.post)
	}
	return playlists.NewOf(playlists.FromPlugins(w.plugins.Chosen, w.plugins.Plugin), w.post)
}
