//go:build !windows

package plugin

import (
	"os"
	"path/filepath"
	"testing"
)

func mode(t *testing.T, p string) os.FileMode {
	t.Helper()
	st, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	return st.Mode().Perm()
}

func TestCredentialsAreReadableByTheUserAlone(t *testing.T) {
	r := startJS(t, `export async function keep() { host.storage.set("cookie", "sid=1"); return null; }`,
		map[string]any{"main": "index.js"}, nil)
	// A folder an older version made readable by all.
	if err := os.MkdirAll(r.opts.DataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	call(t, r, "keep", nil)
	if m := mode(t, r.storeFile()); m != 0o600 {
		t.Errorf("storage.json is %o", m)
	}
	if m := mode(t, r.opts.DataDir); m != 0o700 {
		t.Errorf("its folder is %o", m)
	}
}

func TestSettingsAreWrittenWholeAndPrivately(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "plugin-data", "x")
	p := filepath.Join(dir, "settings.json")
	if err := writePrivate(p, []byte(`{"token":"a"}`)); err != nil {
		t.Fatal(err)
	}
	if m := mode(t, p); m != 0o600 {
		t.Errorf("settings.json is %o", m)
	}
	if m := mode(t, dir); m != 0o700 {
		t.Errorf("its folder is %o", m)
	}
	left, _ := filepath.Glob(filepath.Join(dir, "*.tmp"))
	if len(left) > 0 {
		t.Errorf("left %v", left)
	}
}
