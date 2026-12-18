//go:build linux

package main

import (
	"log"

	"github.com/ebitengine/purego"
)

// appID is Flutter's application ID: GNOME names the windows and the
// notifications after it until the desktop entry (StartupWMClass) is found.
const appID = "com._0xtangerine.yesplaymusic"

// mygo names the program after the executable unless it was named before
// Run, so this has to happen before main starts the app.
func init() {
	if err := setProgramName(appID); err != nil {
		log.Printf("program name: %v", err)
	}
}

func setProgramName(name string) error {
	lib, err := purego.Dlopen("libglib-2.0.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return err
	}
	var set func(string)
	purego.RegisterLibFunc(&set, lib, "g_set_prgname")
	set(name)
	return nil
}
