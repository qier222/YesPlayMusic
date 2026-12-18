package shell_test

import (
	"context"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/library"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/shortcuts"
	files "github.com/qier222/YesPlayMusic/mygo/internal/library"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// slowDisk is a library whose index has its first song, and which counts how
// often the folders are looked through.
type slowDisk struct {
	scanned
	scans *atomic.Int32
}

func (d slowDisk) Load(folders []string) []*model.Track {
	res, _ := d.scanned.Scan(context.Background(), folders, false, nil)
	return slices.Clone(res.Tracks[:1])
}

func (d slowDisk) Scan(ctx context.Context, folders []string, full bool, at func(int)) (files.Result, error) {
	d.scans.Add(1)
	return d.scanned.Scan(ctx, folders, full, at)
}

// With a plugin as the source the app opens without looking through the
// folders of the computer, only at what it knows of them, until its library
// is what shows: chosen, or as the plugin does not start.
func TestTheDiskWaitsWhileAPluginPlays(t *testing.T) {
	for _, c := range []struct {
		name, source, body string
		atOpen, loaded     int32
	}{
		{"the computer", model.SourceLocal, "", 1, 1},
		{"a plugin", "source.a", streamingPlugin("甲", 0), 0, 0},
		{"a broken plugin", "source.a", `nonsense(`, 0, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			var scans atomic.Int32
			w := launch(t, nil, func(app *shell.App) {
				app.Library = library.New(slowDisk{scans: &scans}, app.System.Post)
				if c.body != "" {
					writeSource(t, app.Plugins.PluginsDir(), "source.a", c.body)
					app.Plugins.SetSource(c.source)
				}
			})
			told := func(when string, want int32) {
				t.Helper()
				w.settle()
				if got := scans.Load(); got != want {
					t.Errorf("%s the folders were looked through %d times, want %d", when, got, want)
				}
				songs := 1
				if want > 0 {
					songs = 60
				}
				if got := len(w.app.Library.Tracks().Peek()); got != songs || w.app.Library.Scanning().Peek() {
					t.Errorf("%s knows %d songs, want %d, scanning %v", when, got, songs, w.app.Library.Scanning().Peek())
				}
			}
			told("as it opens", c.atOpen)
			w.plugins.Load()
			told("with the plugins", c.loaded)
			w.plugins.SetSource(model.SourceLocal)
			told("at the computer's library", 1)
			if c.body != "" {
				w.plugins.SetSource("source.a")
				w.step(time.Second)
				w.plugins.SetSource(model.SourceLocal)
				told("back again", 1)
			}
		})
	}
}

// While a field takes text only searching works, and the rest once it lost
// the focus.
func TestShortcutsWhileTyping(t *testing.T) {
	w := playing(t)
	w.Key(ui.Cmd, ui.KeyF)
	field := "搜索歌曲、专辑、歌手和歌单"
	w.until(func() bool { return w.Focused(field) })
	w.shortcuts.Set(shortcuts.AppScope, shortcuts.Mute, &shortcuts.Binding{Key: "M"}, false)
	w.step(0)
	song, muted := w.playback.Current().Peek(), w.playback.Muted().Peek()
	press := func() {
		w.Key(ui.Cmd, ui.KeyL)
		w.Key(ui.Cmd, ui.KeyP)
		w.Key(ui.Cmd, ui.KeyS)
		w.Key(ui.Cmd, ui.KeyUp)
		w.Key(0, ui.KeyM)
		w.step(time.Second)
	}
	volume, shuffle := w.playback.Volume().Peek(), w.playback.Shuffle().Peek()
	press()
	if w.likes.Has(song.Key()) || w.app.Navigation.NowPlaying().Peek() || w.playback.Shuffle().Peek() != shuffle ||
		w.playback.Volume().Peek() != volume || w.playback.Muted().Peek() != muted {
		t.Errorf("typing liked %v, opened now playing %v, shuffled %v, volume %v, muted %v", w.likes.Has(song.Key()),
			w.app.Navigation.NowPlaying().Peek(), w.playback.Shuffle().Peek(), w.playback.Volume().Peek(), w.playback.Muted().Peek())
	}
	w.Key(ui.Cmd, ui.KeyF)
	w.step(time.Second)
	if !w.Focused(field) || w.app.Navigation.Route().Peek().Page != navigation.Search {
		t.Error("searching again left the field")
	}
	w.app.Navigation.Go(navigation.Route{Page: navigation.Library})
	w.step(time.Second)
	press()
	if !w.likes.Has(song.Key()) || w.playback.Shuffle().Peek() == shuffle || w.playback.Volume().Peek() == volume {
		t.Errorf("out of the field liked %v, shuffled %v, volume %v", w.likes.Has(song.Key()), w.playback.Shuffle().Peek(), w.playback.Volume().Peek())
	}
}
