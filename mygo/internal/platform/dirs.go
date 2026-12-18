// Package platform holds what the app keeps on disk besides music, and where.
package platform

import (
	"os"
	"path/filepath"
)

// dirName is the app's folder in the system's data and cache folders. Neither
// is the Flutter version's, whose data this version reads at most.
var dirName = "YesPlayMusic-go-dev"

// UseReleaseDirs makes UserDirs the released app's, apart from a build's.
func UseReleaseDirs() { dirName = "YesPlayMusic-go" }

// Dirs are the folders of the app.
type Dirs struct {
	Home  string
	Data  string // the user's settings and library index
	Cache string // what can be made again
}

// UserDirs returns the folders of the app for the user running it.
func UserDirs() (Dirs, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Dirs{}, err
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return Dirs{}, err
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return Dirs{}, err
	}
	return Dirs{Home: home, Data: filepath.Join(config, dirName), Cache: filepath.Join(cache, dirName)}, nil
}
