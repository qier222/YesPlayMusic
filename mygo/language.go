package main

import (
	"github.com/egoist/mygo"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
)

// setLocale tells mygo the language, which its menus and controls say their
// items in. mygo keeps it for the next launches, so test builds swap it.
var setLocale = mygo.App.SetLocale

// speak shows the interface in the language of code, a choice of the
// settings, mygo's own menus too; "system" follows the system's languages.
func speak(code string) {
	l10n.Set(code)
	if code == "" || code == "system" {
		setLocale("")
		return
	}
	setLocale(l10n.BCP47())
}
