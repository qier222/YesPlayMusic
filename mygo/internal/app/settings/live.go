package settings

import (
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
)

// Live is the choices the interface shows and changes, on the main thread:
// reading them through it follows their changes.
type Live struct {
	*Settings
	lang         *ui.Signal[string]
	changes      *ui.Signal[int]
	lyricDisplay *ui.Signal[model.LyricDisplay]
	// OnLang is called with the language chosen before the interface is
	// shown in it.
	OnLang []func(code string)
	// OnChange is called with the toggle changed.
	OnChange []func(Toggle, bool)
}

// NewLive follows s; on the main thread.
func NewLive(s *Settings) *Live {
	return &Live{
		Settings: s, lang: ui.NewSignal(s.Lang()), changes: ui.NewSignal(0),
		lyricDisplay: ui.NewSignal(s.Prefs().LyricDisplay.Valid()),
	}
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

// LyricDisplay is which text to show. Standalone views without settings use both.
func (l *Live) LyricDisplay() model.LyricDisplay {
	if l == nil {
		return model.LyricBoth
	}
	return l.lyricDisplay.Get()
}

// SetLyricDisplay changes the text without changing the song or its lyrics.
func (l *Live) SetLyricDisplay(d model.LyricDisplay) {
	d = d.Valid()
	if d == l.lyricDisplay.Peek() {
		return
	}
	l.Settings.change(func(p *platform.Prefs) { p.LyricDisplay = d })
	l.lyricDisplay.Set(d)
}
