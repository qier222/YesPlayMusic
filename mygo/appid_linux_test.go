//go:build linux

package main

import (
	"testing"

	"github.com/ebitengine/purego"
)

func TestTheProgramIsNamedAsFlutter(t *testing.T) {
	lib, err := purego.Dlopen("libglib-2.0.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		t.Skip("no GLib:", err)
	}
	var get func() string
	purego.RegisterLibFunc(&get, lib, "g_get_prgname")
	if got := get(); got != appID {
		t.Fatalf("prgname %q, want %q", got, appID)
	}
}
