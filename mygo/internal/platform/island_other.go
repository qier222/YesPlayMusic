//go:build !darwin

package platform

import "errors"

// Island exists on macOS only.
type Island struct{}

// OpenIsland always fails.
func OpenIsland(IslandOptions) (*Island, error) {
	return nil, errors.New("platform: the island is for macOS")
}

func (*Island) SetPrimaryDisplay(bool) {}
func (*Island) SetEnabled(bool)        {}
func (*Island) Update(IslandSong)      {}
func (*Island) SetArt([]byte)          {}
func (*Island) Close()                 {}
