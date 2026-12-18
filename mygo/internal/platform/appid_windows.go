package platform

import (
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// WindowsAppID is Flutter's AppUserModelID: toasts and the media overlay
// name the app after what is registered under it.
const WindowsAppID = "0xTangerine.YesPlayMusic"

var setAppID = windows.NewLazySystemDLL("shell32.dll").NewProc("SetCurrentProcessExplicitAppUserModelID")

// UseWindowsAppID gives the process the ID before it opens a window, and
// registers the name and icon shown for it, as Flutter's runner does.
func UseWindowsAppID(name, icon string) error {
	id, err := windows.UTF16PtrFromString(WindowsAppID)
	if err != nil {
		return err
	}
	if hr, _, _ := setAppID.Call(uintptr(unsafe.Pointer(id))); hr != 0 {
		return windows.Errno(hr)
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Classes\AppUserModelId\`+WindowsAppID, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if err := k.SetStringValue("DisplayName", name); err != nil {
		return err
	}
	if icon != "" {
		return k.SetStringValue("IconUri", icon)
	}
	return nil
}
