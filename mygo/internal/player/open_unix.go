//go:build darwin || linux

package player

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"

	"github.com/ebitengine/purego"
)

// openLibrary opens the libmpv shipped with the app, else the system's.
// A broken bundled library must not silently fall back to a different player.
func openLibrary() (uintptr, error) {
	var shipped, system []string
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		if runtime.GOOS == "darwin" {
			shipped = append(shipped, filepath.Join(dir, "..", "Frameworks", "libmpv.2.dylib"),
				filepath.Join(dir, "..", "Frameworks", "Mpv.framework", "Mpv"))
		} else {
			shipped = append(shipped, filepath.Join(dir, "lib", "libmpv.so.2"))
		}
	}
	if runtime.GOOS == "darwin" {
		system = append(system, "/opt/homebrew/lib/libmpv.2.dylib", "/usr/local/lib/libmpv.2.dylib")
	} else {
		system = append(system, "libmpv.so.2")
	}
	names := system
	for _, name := range shipped {
		if _, err := os.Stat(name); err == nil {
			names = []string{name}
			break
		}
	}
	mode := purego.RTLD_NOW
	var errs []error
	for _, name := range names {
		if filepath.Base(name) == "Mpv" {
			// Legacy media_kit framework leaves unused libass symbols unresolved.
			mode = purego.RTLD_LAZY
		}
		lib, err := purego.Dlopen(name, mode|purego.RTLD_LOCAL)
		if err == nil {
			return lib, nil
		}
		errs = append(errs, err)
	}
	return 0, errors.Join(errs...)
}

func librarySymbol(lib uintptr, name string) (uintptr, error) { return purego.Dlsym(lib, name) }

// useCNumbers makes numbers have a dot before their fraction, as libmpv reads
// and writes them. It refuses to start otherwise. On Linux the toolkit of the
// window sets the user's locale, for the whole process.
func useCNumbers() {
	if runtime.GOOS != "linux" {
		return
	}
	const numeric = 1 // LC_NUMERIC
	libc, err := purego.Dlopen("libc.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return
	}
	var setlocale func(category int32, locale string) uintptr
	purego.RegisterLibFunc(&setlocale, libc, "setlocale")
	setlocale(numeric, "C")
}
