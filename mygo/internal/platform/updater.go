package platform

import "runtime"

// FeedURL is the appcast of the system's updater for this build: Sparkle's
// on macOS, WinSparkle's on Windows. Apple silicon and Windows x64 keep the
// feeds of the first releases, which the apps already installed read.
func FeedURL(goos, goarch string) string {
	name := "appcast-windows.xml"
	switch {
	case goos == "darwin" && goarch == "amd64":
		name = "appcast-macos-x64.xml"
	case goos == "darwin":
		name = "appcast-macos.xml"
	case goarch == "arm64":
		name = "appcast-windows-arm64.xml"
	}
	return "https://github.com/" + Repo + "/releases/latest/download/" + name
}

// SystemUpdaterOptions start the system's updater.
type SystemUpdaterOptions struct {
	// Feed is the appcast; FeedURL of this build when empty.
	Feed string
	// AutoCheck has it check once a day, the first time now.
	AutoCheck bool
	// DSAPublicKey is the PEM of WinSparkle's key; Sparkle reads its own
	// from Info.plist.
	DSAPublicKey string
	// Quit quits the app for the installer, on the main thread; on Windows.
	Quit func()
}

func (o SystemUpdaterOptions) feed() string {
	if o.Feed != "" {
		return o.Feed
	}
	return FeedURL(runtime.GOOS, runtime.GOARCH)
}
