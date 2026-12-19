package shell_test

import (
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

type fakeTaskbar struct {
	state shell.TaskbarState
	shows int
}

func (f *fakeTaskbar) Show(st shell.TaskbarState) { f.state = st; f.shows++ }

// The buttons on the taskbar follow what plays and do what they say, for a
// song of a source as for one of the computer.
func TestTheTaskbarControlsWhatPlays(t *testing.T) {
	bar := &fakeTaskbar{}
	v := newService(t)
	w := openWith(t, nil, withPlaylists, func(app *shell.App) { app.Taskbar = bar })
	w.step(0)
	if bar.state.Active || bar.shows != 1 {
		t.Fatalf("with nothing to play %+v after %d", bar.state, bar.shows)
	}
	w.click("设置")
	w.click("插件")
	w.addSource("src.one", v.plugin("search", "like"), toItself)
	tracks := append([]*model.Track{{Source: "src.one", ID: "t1", Title: "在线歌", Duration: time.Minute}}, w.app.Library.Tracks().Peek()[:2]...)
	w.playback.PlayInOrder(playback.Songs{Tracks: tracks})
	want := func(st shell.TaskbarState) {
		t.Helper()
		w.step(10 * time.Millisecond)
		if bar.state != st {
			t.Errorf("shows %+v, want %+v", bar.state, st)
		}
	}
	plays := shell.TaskbarState{Active: true, Playing: true, Previous: l10n.ActionPrev(), PlayPause: l10n.ActionPause(), Next: l10n.ActionNext(), Like: l10n.ActionLike()}
	want(plays)
	shell.RunTray(w.app, shell.TrayLike)
	liked := plays
	liked.Liked, liked.Like = true, l10n.ActionUnlike()
	want(liked)
	shell.RunTray(w.app, shell.TrayNext)
	local := plays
	local.Like = ""
	want(local)
	shell.RunTray(w.app, shell.TrayLike)
	want(local)
	w.until(func() bool { return v.times("like") == 1 })
	shell.RunTray(w.app, shell.TrayPrevious)
	shell.RunTray(w.app, shell.TrayPlayPause)
	paused := liked
	paused.Playing, paused.PlayPause, paused.Liked, paused.Like = false, l10n.ActionPlay(), true, l10n.ActionUnlike()
	want(paused)
	before := bar.shows
	w.playback.Seek(20 * time.Second)
	w.step(time.Second)
	if bar.shows != before {
		t.Error("told again with nothing new")
	}
	w.settings.SetLang("en")
	w.step(10 * time.Millisecond)
	if bar.state.PlayPause != "Play" {
		t.Errorf("in English says %q", bar.state.PlayPause)
	}
	w.playback.Clear()
	w.step(10 * time.Millisecond)
	if bar.state.Active {
		t.Error("stays with nothing to play")
	}
}
