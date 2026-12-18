package platform

import (
	"testing"

	"golang.org/x/sys/windows/registry"
)

// Windows names toasts and the media overlay after this key.
func TestUseWindowsAppID(t *testing.T) {
	if err := UseWindowsAppID("YesPlayMusic", `C:\icon.png`); err != nil {
		t.Fatal(err)
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Classes\AppUserModelId\0xTangerine.YesPlayMusic`, registry.QUERY_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	for name, want := range map[string]string{"DisplayName": "YesPlayMusic", "IconUri": `C:\icon.png`} {
		if got, _, err := k.GetStringValue(name); err != nil || got != want {
			t.Errorf("%s = %q, %v, want %q", name, got, err, want)
		}
	}
}
