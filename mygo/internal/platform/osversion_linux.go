package platform

import (
	"strings"

	"golang.org/x/sys/unix"
)

// OSVersion is the kernel's major and minor version, as "linux 6.8".
func OSVersion() string {
	var u unix.Utsname
	if unix.Uname(&u) != nil {
		return "linux"
	}
	parts := strings.SplitN(unix.ByteSliceToString(u.Release[:]), ".", 3)
	if len(parts) < 2 {
		return "linux"
	}
	return "linux " + parts[0] + "." + parts[1]
}
