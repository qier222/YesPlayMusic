package plugin

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// What a plugin kept is not lost as its damaged file is written again.
func TestDamagedPluginDataIsPutAside(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"storage.json", "settings.json"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(`{"cookie":"c"`), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	r := &Runtime{opts: Options{DataDir: dir}}
	if err := r.storeSet("a", json.RawMessage(`1`)); err != nil {
		t.Fatal(err)
	}
	if got := readSettings(dir); len(got) != 0 {
		t.Errorf("settings %v", got)
	}
	for _, name := range []string{"storage.json.bad", "settings.json.bad"} {
		if b, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(b) != `{"cookie":"c"` {
			t.Errorf("%s: %q, %v", name, b, err)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "storage.json")); string(b) != `{"a":1}` {
		t.Errorf("storage %s", b)
	}
}
