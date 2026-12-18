package main

import (
	"bytes"
	"image"
	"image/jpeg"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/online"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/cache"
	models "github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/pages"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// appVersion is the version of the app, the one place it is written:
// plugins are checked against it and scripts/package.sh reads it from here.
const appVersion = "3.2.0"

// pick asks for a folder, or a .zip file. The e2e build answers without a
// dialog.
var pick = func(folder bool, post func(func()), done func(string)) {
	opts := mygo.OpenDialogOptions{Directory: folder}
	if !folder {
		opts.Filters = []mygo.FileFilter{{Name: "Zip", Extensions: []string{"zip"}}}
	}
	go func() {
		paths, err := mygo.Dialog.Open(opts)
		path := ""
		if err == nil && len(paths) > 0 {
			path = paths[0]
		}
		post(func() { done(path) })
	}()
}

// openURL opens a web page in the browser; the e2e build only logs it.
var openURL = func(url string) { go func() { _ = mygo.Shell.OpenExternal(url) }() }

func system(post func(func()), window func() *mygo.Window, dataDir string) pages.System {
	history := platform.NewSearches(dataDir)
	return pages.System{
		OpenURL:      func(url string) { openURL(url) },
		OpenPath:     func(path string) { go func() { _ = mygo.Shell.OpenPath(path) }() },
		PickFolder:   func(done func(string)) { pick(true, post, done) },
		PickZip:      func(done func(string)) { pick(false, post, done) },
		Copy:         func(text string) { mygo.Clipboard.WriteText(text) },
		Post:         post,
		NewWebView:   func(o mygo.WebViewOptions) (*mygo.WebView, error) { return window().NewWebView(o) },
		LoadSearches: history.Load,
		SaveSearches: history.Save,
	}
}

// caches measure and clear what the app keeps, off the main thread.
// cacheRoot is where the caches are: the folder the user chose, else the
// default one.
func cacheRoot(chosen, def string) string {
	if strings.TrimSpace(chosen) == "" {
		return def
	}
	return filepath.Clean(chosen)
}

// sameDir tells whether a and b are one folder; Windows ignores case.
func sameDir(a, b string, caseInsensitive bool) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if caseInsensitive {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func caches(post func(func()), space *cache.Space, colors *cache.Colors, data *online.Data, prefs *settings.Settings, def string) pages.Caches {
	audio, thumbs := space.Audio, space.Thumbs
	space.Others = data.Size
	space.TrimSoon()
	c := pages.Caches{
		Limit: prefs.CacheLimit,
		SetLimit: func(n int64) {
			prefs.SetCacheLimit(n)
			space.SetLimit(n)
		},
		Sizes: func(done func(models.CacheSizes)) {
			go func() {
				c := models.CacheSizes{
					models.CacheImages: thumbs.Size(), models.CacheAudio: audio.Size(),
					models.CacheAPI: data.Size(), models.CacheColors: colors.Size(),
				}
				post(func() { done(c) })
			}()
		},
		Clear: func(kinds []models.CacheKind, done func()) {
			go func() {
				for _, k := range kinds {
					switch k {
					case models.CacheImages:
						_ = thumbs.Clear()
					case models.CacheAudio:
						_ = audio.Clear()
					case models.CacheAPI:
						data.Clear()
					case models.CacheColors:
						_ = colors.Clear()
					}
				}
				post(done)
			}()
		},
	}
	if runtime.GOOS == "windows" {
		root := cacheRoot(prefs.CacheDir(), def)
		c.Root = func() string { return root }
		c.Custom = func() bool { return !sameDir(root, def, true) }
		c.Move = func(dir string, done func(bool)) {
			if dir == "" {
				dir = def
			}
			dir, from := filepath.Clean(dir), root
			go func() {
				if sameDir(from, dir, true) || os.MkdirAll(dir, 0o755) != nil {
					post(func() { done(false) })
					return
				}
				// The old folder's caches go, as Flutter clears them.
				_ = thumbs.Clear()
				_ = audio.Clear()
				data.Clear()
				_ = colors.Clear()
				audio.SetDir(dir)
				thumbs.SetDir(dir)
				colors.SetDir(dir)
				data.SetDir(filepath.Join(dir, "requests"))
				post(func() {
					root = dir
					kept := dir
					if sameDir(dir, def, true) {
						kept = ""
					}
					prefs.SetCacheDir(kept)
					done(true)
				})
			}()
		}
	}
	return c
}

// nowPlaying shows what plays in the system's media controls; the e2e
// build only tells it, to keep the controls and the media keys of who
// uses the computer.
var nowPlaying shell.Media = systemMedia{}

type systemMedia struct{}

func (systemMedia) Show(i shell.MediaInfo) {
	state := mygo.PlaybackPaused
	if i.Playing {
		state = mygo.PlaybackPlaying
	}
	mygo.NowPlaying.Set(mygo.NowPlayingInfo{
		Title: i.Title, Artists: i.Artists, Album: i.Album, Artwork: i.Art,
		Duration: i.Duration, Position: i.Position, State: state,
		Commands: mygo.MediaPlay | mygo.MediaPause | mygo.MediaStop | mygo.MediaNext | mygo.MediaPrevious | mygo.MediaSeek,
	})
}

func (systemMedia) Clear() { mygo.NowPlaying.Clear() }

// listenToMedia runs the commands of the media keys and the controls.
var listenToMedia = func(run func(shell.MediaCommand, time.Duration)) {
	mygo.NowPlaying.OnCommand(func(cmd mygo.MediaCommand, pos time.Duration) {
		switch cmd {
		case mygo.MediaPlay:
			run(shell.MediaPlay, pos)
		case mygo.MediaPause:
			run(shell.MediaPause, pos)
		case mygo.MediaStop:
			run(shell.MediaStop, pos)
		case mygo.MediaNext:
			run(shell.MediaNext, pos)
		case mygo.MediaPrevious:
			run(shell.MediaPrevious, pos)
		case mygo.MediaSeek:
			run(shell.MediaSeek, pos)
		}
	})
}

// startMedia starts what serves the media controls apart from mygo, with
// what they may ask beyond the media keys: Linux's MPRIS.
var startMedia func(app shell.App, post func(func()), raise, quit func())

// mediaArt reads a cover for the controls, as a JPEG.
func mediaArt(load func(string, int) (image.Image, error), post func(func())) func(string, func([]byte)) {
	return func(cover string, done func([]byte)) {
		if cover == "" {
			done(nil)
			return
		}
		go func() {
			var out []byte
			if img, err := load(cover, 600); err == nil {
				var b bytes.Buffer
				if jpeg.Encode(&b, img, &jpeg.Options{Quality: 88}) == nil {
					out = b.Bytes()
				}
			}
			post(func() { done(out) })
		}()
	}
}

// notifier shows the system's notifications; the e2e build only tells
// them, to keep out of the way of who uses the computer.
var notifier shell.Notifier = systemNotifier{}

type systemNotifier struct{}

// Notify shows a silent banner, which replaces the one before it, as
// Flutter's do.
func (systemNotifier) Notify(n shell.TrackNotice) {
	note := mygo.NewNotification(mygo.NotificationOptions{ID: n.ID, Title: n.Title, Body: n.Body, Image: n.Art, Silent: true})
	go func() {
		if err := note.Show(); err != nil {
			log.Printf("notification: %v", err)
		}
	}()
}

// registerAppID names the app to the system before a window opens.
var registerAppID func(dataDir string)
