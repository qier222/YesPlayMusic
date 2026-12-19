package shell_test

import (
	"strings"
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

type fakeTray struct {
	items  []shell.TrayItem
	tip    string
	shown  bool
	shows  int
	hidden int
}

func (f *fakeTray) Show(items []shell.TrayItem, tip string) {
	f.items, f.tip, f.shown = items, tip, true
	f.shows++
}
func (f *fakeTray) Hide() { f.items, f.shown = nil, false; f.hidden++ }

func (f *fakeTray) labels() []string {
	var out []string
	for _, it := range f.items {
		out = append(out, it.Label)
	}
	return out
}

func (f *fakeTray) item(a shell.TrayAction) shell.TrayItem {
	for _, it := range f.items {
		if it.ID == a {
			return it
		}
	}
	return shell.TrayItem{}
}

// With nothing loaded the tray only shows the window and quits.
func TestTheTrayHasOnlyTheWindowWhenNothingPlays(t *testing.T) {
	w := open(t)
	w.step(0)
	if !w.tray.shown {
		t.Fatal("no tray while the app keeps running")
	}
	got := strings.Join(w.tray.labels(), "|")
	if want := l10n.TrayShowWindow() + "||" + l10n.TrayQuit(); got != want {
		t.Fatalf("menu %q, want %q", got, want)
	}
	if !w.tray.item(shell.TrayShowWindow).Default {
		t.Error("showing the window is not what a click does")
	}
}

// While a song plays the tray names it and controls it, as Flutter's does.
func TestTheTrayMenuFollowsWhatPlays(t *testing.T) {
	w := playing(t)
	head := w.tray.item(shell.TrayNowPlaying)
	if !strings.HasPrefix(head.Label, "Song 1") || !head.Disabled {
		t.Fatalf("header %+v", head)
	}
	if w.tray.tip != head.Label {
		t.Errorf("tip %q", w.tray.tip)
	}
	if got := w.tray.item(shell.TrayPlayPause).Label; got != l10n.ActionPause() {
		t.Errorf("play item %q while playing", got)
	}
	shell.RunTray(w.app, shell.TrayPlayPause)
	w.step(0)
	if !w.engine.paused || w.tray.item(shell.TrayPlayPause).Label != l10n.ActionPlay() {
		t.Errorf("after a pause: paused %v, item %q", w.engine.paused, w.tray.item(shell.TrayPlayPause).Label)
	}
	shell.RunTray(w.app, shell.TrayLike)
	w.step(0)
	if w.tray.item(shell.TrayLike).Label != "" || w.likes.Has(w.playback.Current().Peek().Key()) {
		t.Errorf("like item %q after liking", w.tray.item(shell.TrayLike).Label)
	}
	shell.RunTray(w.app, shell.TrayShuffle)
	w.step(0)
	if !w.tray.item(shell.TrayShuffle).Checked {
		t.Error("shuffle not checked")
	}
	for w.playback.Repeat().Peek() != playback.RepeatOne {
		shell.RunTray(w.app, shell.TrayRepeat)
		w.step(0)
	}
	if r := w.tray.item(shell.TrayRepeat); !r.Checked || r.Label != l10n.MiniRepeatOne() {
		t.Errorf("repeat one shown %+v", r)
	}
}

// Turning keep-running off takes the tray away, and on brings it back; a
// language chosen relabels it.
func TestTheTrayFollowsKeepRunningAndTheLanguage(t *testing.T) {
	w := open(t)
	w.step(0)
	w.settings.Set(settings.KeepRunning, false)
	w.step(0)
	if w.tray.shown || w.tray.hidden != 1 {
		t.Fatalf("tray shown %v hidden %d after keep-running went off", w.tray.shown, w.tray.hidden)
	}
	w.settings.Set(settings.KeepRunning, true)
	w.step(0)
	if !w.tray.shown {
		t.Fatal("tray not back")
	}
	w.settings.SetLang("en")
	w.step(0)
	if got := w.tray.item(shell.TrayQuit).Label; got != "Quit" {
		t.Errorf("quit item %q in English", got)
	}
}

// A long name is cut as Flutter cuts it.
func TestTheTrayTipIsCut(t *testing.T) {
	long := &model.Track{Title: strings.Repeat("a", 70), Artists: []model.ArtistRef{{Name: "B"}}}
	if got := shell.TrayTip(long, 64); len(got) != 64 || !strings.HasSuffix(got, "...") {
		t.Errorf("tip %q", got)
	}
	if got := shell.TrayTip(&model.Track{Title: "T", Artists: []model.ArtistRef{{Name: "A"}}}, 64); got != "T - A" {
		t.Errorf("tip %q", got)
	}
	if got := shell.TrayTip(nil, 64); got != l10n.AppName {
		t.Errorf("tip %q with nothing", got)
	}
}
