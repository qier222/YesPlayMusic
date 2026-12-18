package platform

import "golang.org/x/sys/windows"

// OSVersion is "windows 11" or "windows 10", by the build.
func OSVersion() string {
	v := windows.RtlGetVersion()
	switch {
	case v.BuildNumber >= 22000:
		return "windows 11"
	case v.BuildNumber >= 10240:
		return "windows 10"
	default:
		return "windows"
	}
}
