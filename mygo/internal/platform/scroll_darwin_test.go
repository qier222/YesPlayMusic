package platform

import (
	"os/exec"
	"strings"
	"testing"
)

// The setting is read as `defaults` tells it, and taken as on while it is
// missing, as it is until the user changes it.
func TestNaturalScrollingIsTheSystemSetting(t *testing.T) {
	out, err := exec.Command("defaults", "read", "-g", "com.apple.swipescrolldirection").Output()
	want := true
	if err == nil {
		want = strings.TrimSpace(string(out)) != "0"
	}
	if got := NaturalScrolling(); got != want {
		t.Fatalf("natural scrolling %v, want %v (defaults says %q, %v)", got, want, out, err)
	}
}
