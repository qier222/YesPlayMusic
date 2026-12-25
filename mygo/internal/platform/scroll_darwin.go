package platform

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

const kCFStringEncodingUTF8 = 0x08000100

// naturalScrolling reads the setting, or is nil if CoreFoundation won't load.
var naturalScrolling = sync.OnceValue(func() func() bool {
	cf, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return nil
	}
	anyApp, err := purego.Dlsym(cf, "kCFPreferencesAnyApplication")
	if err != nil {
		return nil
	}
	var newString func(alloc uintptr, s string, encoding uint32) uintptr
	var appBool func(key, app uintptr, valid *uint8) uint8
	purego.RegisterLibFunc(&newString, cf, "CFStringCreateWithCString")
	purego.RegisterLibFunc(&appBool, cf, "CFPreferencesGetAppBooleanValue")
	// Both strings last as long as the process.
	key := newString(0, "com.apple.swipescrolldirection", kCFStringEncodingUTF8)
	app := **(**uintptr)(unsafe.Pointer(&anyApp))
	return func() bool {
		var valid uint8
		on := appBool(key, app, &valid)
		// The key is missing until the user changes the setting.
		return valid == 0 || on != 0
	}
})

// NaturalScrolling reports whether macOS's natural scrolling is on: the
// system then turns scrolls around so that the content follows the fingers,
// and a wheel turned up scrolls down. It is on unless the user turned it off,
// for the mouse and the trackpad at once. It reads the setting each time, so
// a change applies at once.
func NaturalScrolling() bool {
	read := naturalScrolling()
	return read != nil && read()
}
