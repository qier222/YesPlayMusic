package platform

import (
	"strings"

	"golang.org/x/sys/unix"
)

// OSVersion is the system's major version, as "macos 15".
func OSVersion() string {
	v, err := unix.Sysctl("kern.osproductversion")
	if err != nil || v == "" {
		return "macos"
	}
	return "macos " + strings.SplitN(v, ".", 2)[0]
}
