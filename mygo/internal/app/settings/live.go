package settings

import "github.com/egoist/mygo/ui"

// Live is the choices the interface shows and changes, on the main thread:
// reading them through it follows their changes.
type Live struct {
	*Settings
	lang      *ui.Signal[string]
	lyricFont *ui.Signal[LyricFont]
	changes   *ui.Signal[int]
	// OnLang is called with the language chosen before the interface is
	// shown in it.
	OnLang []func(code string)
	// OnChange is called with the toggle changed.
	OnChange []func(Toggle, bool)
}

// NewLive follows s; on the main thread.
func NewLive(s *Settings) *Live {
	return &Live{Settings: s, lang: ui.NewSignal(s.Lang()), lyricFont: ui.NewSignal(s.LyricFont()), changes: ui.NewSignal(0)}
}

// LyricFont follows the main lyrics' font while settings change.
func (l *Live) LyricFont() LyricFont { return l.lyricFont.Get() }

func (l *Live) SetLyricFont(font LyricFont) {
	l.Settings.SetLyricFont(font)
	l.lyricFont.Set(l.Settings.LyricFont())
}

// Language is the language code chosen, "system" to follow the system's.
func (l *Live) Language() ui.Reader[string] { return l.lang }

func (l *Live) bump() { l.changes.Set(l.changes.Peek() + 1) }

// SetLang chooses the language and shows the interface in it.
func (l *Live) SetLang(code string) {
	l.Settings.SetLang(code)
	for _, fn := range l.OnLang {
		fn(code)
	}
	l.lang.Set(code)
}

// Lang is the language code chosen, as Language follows it.
func (l *Live) Lang() string { return l.lang.Get() }

// Swatch is the accent color chosen.
func (l *Live) Swatch() int { l.changes.Get(); return l.Settings.Swatch() }

// SetSwatch chooses the accent color.
func (l *Live) SetSwatch(i int) { l.Settings.SetSwatch(i); l.bump() }

// LibraryDefaultTab is the tab the library opens on.
func (l *Live) LibraryDefaultTab() string { l.changes.Get(); return l.Settings.LibraryDefaultTab() }

// SetLibraryDefaultTab chooses the tab the library opens on.
func (l *Live) SetLibraryDefaultTab(tab string) { l.Settings.SetLibraryDefaultTab(tab); l.bump() }

func (l *Live) LyricsProvider() string      { l.changes.Get(); return l.Settings.LyricsProvider() }
func (l *Live) SetLyricsProvider(id string) { l.Settings.SetLyricsProvider(id); l.bump() }

// On tells whether a choice is on.
func (l *Live) On(t Toggle) bool { l.changes.Get(); return l.Settings.On(t) }

// Set turns a choice on or off.
func (l *Live) Set(t Toggle, on bool) {
	l.Settings.Set(t, on)
	for _, fn := range l.OnChange {
		fn(t, on)
	}
	l.bump()
}

// IslandPrimaryDisplay follows changes to the island's target display.
func (l *Live) IslandPrimaryDisplay() bool { l.changes.Get(); return l.Settings.IslandPrimaryDisplay() }

// SetIslandPrimaryDisplay both saves the choice and moves an open island.
func (l *Live) SetIslandPrimaryDisplay(on bool) { l.Settings.SetIslandPrimaryDisplay(on); l.bump() }
