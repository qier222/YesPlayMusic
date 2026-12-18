package platform

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ebitengine/purego"
)

const updaterLibrary = "libypmupdater.dylib"

// SystemUpdater is Sparkle, through the Swift library of native/updater,
// shipped beside Sparkle.framework in the app. Its methods are for the main
// thread.
type SystemUpdater struct {
	check   func(int32)
	setAuto func(int32)
}

// StartSystemUpdater loads Sparkle and starts it.
func StartSystemUpdater(o SystemUpdaterOptions) (*SystemUpdater, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(filepath.Dir(exe), "..", "Frameworks", updaterLibrary)
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("platform: updater: %w", err)
	}
	lib, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return nil, fmt.Errorf("platform: updater: %w", err)
	}
	u := &SystemUpdater{}
	var start func(string, int32) int32
	for name, fn := range map[string]any{
		"ypm_updater_start":    &start,
		"ypm_updater_check":    &u.check,
		"ypm_updater_set_auto": &u.setAuto,
	} {
		sym, err := purego.Dlsym(lib, name)
		if err != nil {
			return nil, fmt.Errorf("platform: updater: %w", err)
		}
		purego.RegisterFunc(fn, sym)
	}
	if start(o.feed(), cBool(o.AutoCheck)) == 0 {
		return nil, errors.New("platform: updater: Sparkle did not start")
	}
	return u, nil
}

// Check checks now; by hand, Sparkle tells even that there is nothing new.
func (u *SystemUpdater) Check(manual bool) { u.check(cBool(manual)) }

// SetAutoCheck turns the daily checks on or off.
func (u *SystemUpdater) SetAutoCheck(on bool) { u.setAuto(cBool(on)) }
