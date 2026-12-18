package platform

import (
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// SystemUpdater is WinSparkle, from WinSparkle.dll beside the exe. It checks
// the feed, asks before it downloads, checks the installer's DSA signature
// and runs it, as the Flutter app's auto_updater did. Its methods are for the
// main thread.
type SystemUpdater struct {
	dll *windows.DLL
}

// updaterQuit is what quits the app for the installer; WinSparkle calls it
// from a thread of its own.
var updaterQuit atomic.Pointer[func()]

var (
	canShutdown     = syscall.NewCallback(func() uintptr { return 1 })
	shutdownRequest = syscall.NewCallback(func() uintptr {
		if quit := updaterQuit.Load(); quit != nil {
			(*quit)()
		}
		return 0
	})
)

// StartSystemUpdater loads WinSparkle and starts it.
func StartSystemUpdater(o SystemUpdaterOptions) (*SystemUpdater, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	dll, err := windows.LoadDLL(filepath.Join(filepath.Dir(exe), "WinSparkle.dll"))
	if err != nil {
		return nil, fmt.Errorf("platform: updater: %w", err)
	}
	u := &SystemUpdater{dll: dll}
	if o.Quit != nil {
		updaterQuit.Store(&o.Quit)
	}
	feed, _ := windows.BytePtrFromString(o.feed())
	if err := u.call("win_sparkle_set_appcast_url", uintptr(unsafe.Pointer(feed))); err != nil {
		return nil, err
	}
	if o.DSAPublicKey != "" {
		pem, _ := windows.BytePtrFromString(o.DSAPublicKey)
		r, err := u.callResult("win_sparkle_set_dsa_pub_pem", uintptr(unsafe.Pointer(pem)))
		if err != nil {
			return nil, err
		}
		if r == 0 {
			return nil, fmt.Errorf("platform: updater: WinSparkle refused the DSA key")
		}
	}
	for name, fn := range map[string]uintptr{
		"win_sparkle_set_can_shutdown_callback":     canShutdown,
		"win_sparkle_set_shutdown_request_callback": shutdownRequest,
	} {
		if err := u.call(name, fn); err != nil {
			return nil, err
		}
	}
	if err := u.call("win_sparkle_set_update_check_interval", 86400); err != nil {
		return nil, err
	}
	if err := u.call("win_sparkle_set_automatic_check_for_updates", uintptr(cBool(o.AutoCheck))); err != nil {
		return nil, err
	}
	// Init checks at once when the automatic checks are on and the last was a
	// day ago or more, then once a day.
	if err := u.call("win_sparkle_init"); err != nil {
		return nil, err
	}
	return u, nil
}

func (u *SystemUpdater) call(name string, args ...uintptr) error {
	_, err := u.callResult(name, args...)
	return err
}

func (u *SystemUpdater) callResult(name string, args ...uintptr) (uintptr, error) {
	p, err := u.dll.FindProc(name)
	if err != nil {
		return 0, fmt.Errorf("platform: updater: %w", err)
	}
	r, _, _ := p.Call(args...)
	return r, nil
}

// Check checks now; by hand, WinSparkle tells even that there is nothing new.
func (u *SystemUpdater) Check(manual bool) {
	if manual {
		_ = u.call("win_sparkle_check_update_with_ui")
	} else {
		_ = u.call("win_sparkle_check_update_without_ui")
	}
}

// SetAutoCheck turns the daily checks on or off.
func (u *SystemUpdater) SetAutoCheck(on bool) {
	_ = u.call("win_sparkle_set_automatic_check_for_updates", uintptr(cBool(on)))
}

func cBool(on bool) int32 {
	if on {
		return 1
	}
	return 0
}
