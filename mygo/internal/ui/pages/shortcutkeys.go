package pages

import (
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/shortcuts"
)

// ShortcutKeys are the window's keys of the shortcuts' main keys.
var ShortcutKeys = func() map[string]ui.Key {
	m := map[string]ui.Key{
		"ArrowUp": ui.KeyUp, "ArrowDown": ui.KeyDown, "ArrowLeft": ui.KeyLeft, "ArrowRight": ui.KeyRight,
		"Space": ui.KeySpace, "Minus": ui.KeyMinus, "Equal": ui.KeyEqual, "BracketLeft": ui.KeyBracketLeft,
		"BracketRight": ui.KeyBracketRight, "Semicolon": ui.KeySemicolon, "Quote": ui.KeyQuote,
		"Comma": ui.KeyComma, "Period": ui.KeyPeriod, "Slash": ui.KeySlash,
	}
	for i, k := range []ui.Key{ui.Key0, ui.Key1, ui.Key2, ui.Key3, ui.Key4, ui.Key5, ui.Key6, ui.Key7, ui.Key8, ui.Key9} {
		m[string(rune('0'+i))] = k
	}
	for i, k := range []ui.Key{ui.KeyA, ui.KeyB, ui.KeyC, ui.KeyD, ui.KeyE, ui.KeyF, ui.KeyG, ui.KeyH, ui.KeyI, ui.KeyJ, ui.KeyK, ui.KeyL, ui.KeyM, ui.KeyN, ui.KeyO, ui.KeyP, ui.KeyQ, ui.KeyR, ui.KeyS, ui.KeyT, ui.KeyU, ui.KeyV, ui.KeyW, ui.KeyX, ui.KeyY, ui.KeyZ} {
		m[string(rune('A'+i))] = k
	}
	for i, k := range []ui.Key{ui.KeyF1, ui.KeyF2, ui.KeyF3, ui.KeyF4, ui.KeyF5, ui.KeyF6, ui.KeyF7, ui.KeyF8, ui.KeyF9, ui.KeyF10, ui.KeyF11, ui.KeyF12} {
		m["F"+strconv.Itoa(i+1)] = k
	}
	return m
}()

// ShortcutMods are the window's modifiers of a binding.
func ShortcutMods(b shortcuts.Binding) ui.Modifiers {
	var m ui.Modifiers
	if b.Ctrl {
		m |= ui.Ctrl
	}
	if b.Alt {
		m |= ui.Alt
	}
	if b.Shift {
		m |= ui.Shift
	}
	if b.Meta {
		m |= ui.Super
	}
	return m
}
