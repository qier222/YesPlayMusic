package platform

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
)

const islandLibrary = "libypmisland.dylib"

// Island is the player around the notch of the screen. It is drawn by the Swift
// library in native/island. Its methods are for the main thread.
type Island struct {
	lib        uintptr
	close      func()
	setPrimary func(int32)
	setEnabled func(int32)
	update     func(title, artist string, duration, position float64, playing int32)
	setArt     func(unsafe.Pointer, int)
}

// island is the options of the open one. The functions the library calls last
// as long as the process, and look here for where to go.
var island atomic.Pointer[IslandOptions]

var (
	islandCommand = purego.NewCallback(func(cmd int32, seconds float64) {
		if o := island.Load(); o != nil {
			o.Command(IslandCommand(cmd), time.Duration(seconds*float64(time.Second)))
		}
	})
	islandLevels = purego.NewCallback(func(out *[6]float64) int32 {
		o := island.Load()
		if o == nil || o.Levels == nil {
			return 0
		}
		levels, ok := o.Levels()
		if !ok {
			return 0
		}
		*out = levels
		return 1
	})
)

// OpenIsland loads the library and connects it. Nothing shows before
// SetEnabled. There is one island at a time.
func OpenIsland(o IslandOptions) (*Island, error) {
	lib, err := openIslandLibrary(o.library)
	if err != nil {
		return nil, err
	}
	i := &Island{lib: lib}
	var open func(command, levels uintptr, offscreen int32)
	for name, fn := range map[string]any{
		"ypm_island_open":        &open,
		"ypm_island_close":       &i.close,
		"ypm_island_set_primary": &i.setPrimary,
		"ypm_island_set_enabled": &i.setEnabled,
		"ypm_island_update":      &i.update,
		"ypm_island_set_art":     &i.setArt,
	} {
		sym, err := purego.Dlsym(lib, name)
		if err != nil {
			return nil, fmt.Errorf("platform: island: %w", err)
		}
		purego.RegisterFunc(fn, sym)
	}
	if !island.CompareAndSwap(nil, &o) {
		return nil, errors.New("platform: an island is open already")
	}
	open(islandCommand, islandLevels, cBool(o.offscreen))
	return i, nil
}

// openIslandLibrary opens the one shipped with the app, else the one
// scripts/island.sh built for go run.
func openIslandLibrary(path string) (uintptr, error) {
	paths := []string{path}
	if path == "" {
		paths = []string{filepath.Join("native", "island", "build", islandLibrary)}
		if exe, err := os.Executable(); err == nil {
			paths = append([]string{filepath.Join(filepath.Dir(exe), "..", "Frameworks", islandLibrary)}, paths...)
		}
	}
	var errs []error
	for _, path := range paths {
		abs, err := filepath.Abs(path)
		if err == nil {
			_, err = os.Stat(abs)
		}
		if err != nil {
			errs = append(errs, err)
			continue
		}
		lib, err := purego.Dlopen(abs, purego.RTLD_NOW|purego.RTLD_LOCAL)
		if err == nil {
			return lib, nil
		}
		errs = append(errs, err)
	}
	return 0, fmt.Errorf("platform: island: %w", errors.Join(errs...))
}

// SetPrimaryDisplay applies the display preference immediately.
func (i *Island) SetPrimaryDisplay(on bool) { i.setPrimary(cBool(on)) }

// SetEnabled shows the island, or takes it away.
func (i *Island) SetEnabled(on bool) { i.setEnabled(cBool(on)) }

// Update shows a song. The island counts the position on by itself.
func (i *Island) Update(s IslandSong) {
	i.update(s.Title, s.Artist, s.Duration.Seconds(), s.Position.Seconds(), cBool(s.Playing))
}

// SetArt shows a cover, PNG or JPEG, or none.
func (i *Island) SetArt(art []byte) {
	if len(art) == 0 {
		i.setArt(nil, 0)
		return
	}
	i.setArt(unsafe.Pointer(&art[0]), len(art))
}

// Close takes the island away for good. The library stays loaded: that of
// Swift cannot be unloaded.
func (i *Island) Close() {
	i.close()
	island.Store(nil)
}

func cBool(on bool) int32 {
	if on {
		return 1
	}
	return 0
}
