//go:build !darwin

package platform

// NaturalScrolling is false: elsewhere the app can't tell whether the system
// turns scrolls around, and takes them as the wheel turned.
func NaturalScrolling() bool { return false }
