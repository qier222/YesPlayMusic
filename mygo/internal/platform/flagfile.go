package platform

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// FlagFile is a choice kept in a JSON file of its own, as Flutter keeps
// updater.json and analytics.json: other keys in the file stay.
type FlagFile struct{ path, key string }

// NewFlagFile is the key of name in dataDir.
func NewFlagFile(dataDir, name, key string) FlagFile {
	return FlagFile{filepath.Join(dataDir, name), key}
}

func (f FlagFile) read() map[string]any {
	m := map[string]any{}
	if b, err := os.ReadFile(f.path); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

// Get is the choice, def where none is kept.
func (f FlagFile) Get(def bool) bool {
	if v, ok := f.read()[f.key].(bool); ok {
		return v
	}
	return def
}

// Set keeps the choice.
func (f FlagFile) Set(on bool) error {
	m := f.read()
	m[f.key] = on
	return writeJSON(f.path, m)
}
