package player

import "syscall"

// openLibrary opens the libmpv beside the app.
func openLibrary() (uintptr, error) {
	lib, err := syscall.LoadLibrary("libmpv-2.dll")
	return uintptr(lib), err
}

func librarySymbol(lib uintptr, name string) (uintptr, error) {
	return syscall.GetProcAddress(syscall.Handle(lib), name)
}

// useCNumbers has nothing to do: the C runtime of libmpv starts with them.
func useCNumbers() {}
