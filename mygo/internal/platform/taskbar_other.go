//go:build !windows

package platform

// TaskbarIsLight tells whether the Windows taskbar is light; false elsewhere.
func TaskbarIsLight() bool { return false }
