package settings

import (
	"os"
	"strings"
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
)

func TestVolumeSurvivesRestart(t *testing.T) {
	file := platform.NewPrefsFile(t.TempDir())
	s := New(file)
	if got := s.Prefs().Volume; got != 0.72 {
		t.Errorf("default volume %v", got)
	}
	s.SetVolume(0.3, true)
	s.SetVolume(0.4, true)
	s.Flush()
	if got := New(file).Prefs(); got.Volume != 0.4 || !got.Muted {
		t.Errorf("read back %+v", got)
	}
}

func TestChoicesSurviveRestartWithFlutterDefaults(t *testing.T) {
	file := platform.NewPrefsFile(t.TempDir())
	s := New(file)
	if s.Lang() != "system" || s.Swatch() != 0 || s.LibraryDefaultTab() != "albums" || s.On(MiniLyric) || s.On(DynamicBackdrop) {
		t.Fatalf("defaults: %q %d %q %v %v", s.Lang(), s.Swatch(), s.LibraryDefaultTab(), s.On(MiniLyric), s.On(DynamicBackdrop))
	}
	for _, tg := range []Toggle{KeepRunning, TrackChangeNotification, DynamicIsland, DockArt} {
		if !s.On(tg) {
			t.Errorf("toggle %d is off by default", tg)
		}
	}
	s.SetLang("ja")
	s.SetSwatch(4)
	s.SetLibraryDefaultTab("playlists")
	s.Set(MiniLyric, true)
	s.Set(DynamicBackdrop, true)
	s.Set(KeepRunning, false)
	s.Set(DockArt, false)
	s.SetRaw("shortcuts", map[string]any{"globalEnabled": true})
	s.Flush()
	b, _ := os.ReadFile(file.Path())
	for _, want := range []string{`"lang":"ja"`, `"swatch":"rose"`, `"libraryDefaultTab":"playlists"`, `"keepRunning":false`, `"miniLyric":true`, `"dynamicBackdrop":true`, `"shortcuts":{"globalEnabled":true}`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("prefs.json lacks %s: %s", want, b)
		}
	}
	r := New(file)
	if r.Lang() != "ja" || r.Swatch() != 4 || r.LibraryDefaultTab() != "playlists" || !r.On(MiniLyric) || !r.On(DynamicBackdrop) || r.On(KeepRunning) || r.On(DockArt) || !r.On(DynamicIsland) {
		t.Errorf("read back %+v", r.Prefs())
	}
}

func TestPlaybackGrantsAreSavedPerPlugin(t *testing.T) {
	f := platform.NewPrefsFile(t.TempDir())
	s := New(f)
	if len(s.Plugins().AllowPlayback) != 0 {
		t.Fatal("unexpected default grant")
	}
	s.EditPlugins(func(p *platform.PluginPrefs) { p.AllowPlayback = []string{"bridge"} })
	p := s.Plugins()
	p.AllowPlayback[0] = "other"
	if s.Plugins().AllowPlayback[0] != "bridge" || New(f).Plugins().AllowPlayback[0] != "bridge" {
		t.Fatal("alias or lost grant")
	}
	s.EditPlugins(func(p *platform.PluginPrefs) { p.AllowPlayback = nil })
	if len(New(f).Plugins().AllowPlayback) != 0 {
		t.Fatal("revoke did not persist")
	}
}

func TestIslandDisplaySurvivesRestart(t *testing.T) {
	file := platform.NewPrefsFile(t.TempDir())
	if err := os.WriteFile(file.Path(), []byte(`{"dynamicIsland":false}`), 0600); err != nil {
		t.Fatal(err)
	}
	s := New(file)
	if s.IslandPrimaryDisplay() || s.On(DynamicIsland) {
		t.Fatal("old preferences changed")
	}
	for _, primary := range []bool{true, false} {
		s.SetIslandPrimaryDisplay(primary)
		s.Flush()
		s = New(file)
		if s.IslandPrimaryDisplay() != primary || s.On(DynamicIsland) {
			t.Fatalf("after choosing primary=%t: %+v", primary, s.Prefs())
		}
	}
}

func TestBackdropReadsExistingPreferences(t *testing.T) {
	for _, tc := range []struct {
		name, json string
		want       bool
	}{
		{"before the toggle", `{"lang":"ja"}`, false},
		{"explicit solid", `{"lang":"ja","dynamicBackdrop":false}`, false},
		{"explicit blur", `{"lang":"ja","dynamicBackdrop":true}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file := platform.NewPrefsFile(t.TempDir())
			if err := os.WriteFile(file.Path(), []byte(tc.json), 0600); err != nil {
				t.Fatal(err)
			}
			s := New(file)
			if s.Lang() != "ja" || s.On(DynamicBackdrop) != tc.want {
				t.Fatalf("loaded %+v", s.Prefs())
			}
			// An unrelated save must keep the existing choice.
			s.Set(MiniLyric, true)
			s.Flush()
			if got := New(file).On(DynamicBackdrop); got != tc.want {
				t.Fatalf("after restart: blur=%v, want %v", got, tc.want)
			}
		})
	}
}

func TestLibraryDefaultTabSurvivesRestart(t *testing.T) {
	file := platform.NewPrefsFile(t.TempDir())
	for _, tab := range []string{"songs", "albums", "playlists", "artists", "folders"} {
		s := New(file)
		s.SetLibraryDefaultTab(tab)
		s.SetLibraryDefaultTab("unknown")
		s.Flush()
		if got := New(file).LibraryDefaultTab(); got != tab {
			t.Errorf("saved %q, got %q", tab, got)
		}
	}
}
