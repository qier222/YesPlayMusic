//go:build !darwin && !windows

package platform

import "errors"

// SystemUpdater is none on Linux: the app checks GitHub's latest release and
// links to it, as the Flutter app did.
type SystemUpdater struct{}

// StartSystemUpdater fails: there is no system updater.
func StartSystemUpdater(SystemUpdaterOptions) (*SystemUpdater, error) {
	return nil, errors.New("platform: no system updater here")
}

// Check does nothing.
func (*SystemUpdater) Check(bool) {}

// SetAutoCheck does nothing.
func (*SystemUpdater) SetAutoCheck(bool) {}
