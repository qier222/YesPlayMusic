package cache

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// colorsVersion is that of the layout of the file of cover colors. A file of
// another is not read.
const colorsVersion = 2 // 2: sampled as Flutter samples a cover

// Colors is the file of the colors taken from covers, by the path of each
// cover, as 0xAARRGGBB.
type Colors struct {
	mu   sync.RWMutex
	file string
}

// NewColors returns the colors kept in cacheDir.
func NewColors(cacheDir string) *Colors {
	return &Colors{file: filepath.Join(cacheDir, "cover_colors.json")}
}

func (c *Colors) path() string { c.mu.RLock(); defer c.mu.RUnlock(); return c.file }

// SetDir moves the file to cacheDir, leaving the one kept behind.
func (c *Colors) SetDir(cacheDir string) {
	c.mu.Lock()
	c.file = filepath.Join(cacheDir, "cover_colors.json")
	c.mu.Unlock()
}

type colorsFile struct {
	V       int               `json:"v"`
	Entries map[string]uint32 `json:"entries"`
}

// Load returns the colors kept. A missing or damaged file has none.
func (c *Colors) Load() map[string]uint32 {
	data, err := os.ReadFile(c.path())
	if err != nil {
		return nil
	}
	var f colorsFile
	if json.Unmarshal(data, &f) != nil || f.V != colorsVersion {
		return nil
	}
	delete(f.Entries, "")
	return f.Entries
}

// Save keeps colors in place of those kept, in one step.
func (c *Colors) Save(colors map[string]uint32) error {
	data, err := json.Marshal(colorsFile{colorsVersion, colors})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(c.path()), 0o755); err != nil {
		return err
	}
	tmp := c.path() + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, c.path())
}
