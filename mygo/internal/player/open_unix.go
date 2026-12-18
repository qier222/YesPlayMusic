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
func openLibrary() (uintptr, error) {
	var names []string
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		if runtime.GOOS == "darwin" {
			names = append(names, filepath.Join(dir, "..", "Frameworks", "libmpv.2.dylib"))
		} else {
			names = append(names, filepath.Join(dir, "lib", "libmpv.so.2"))
		}
	}
	if runtime.GOOS == "darwin" {
		names = append(names, "/opt/homebrew/lib/libmpv.2.dylib", "/usr/local/lib/libmpv.2.dylib")
	} else {
		names = append(names, "libmpv.so.2")
	}
	var errs []error
	for _, name := range names {
		lib, err := purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_LOCAL)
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
