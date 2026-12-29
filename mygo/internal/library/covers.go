package library

import (
	"crypto/sha256"
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

var (
	coverNames = []string{"cover", "folder", "front", "album", "albumart"}
	coverExts  = []string{".jpg", ".jpeg", ".png", ".webp"}
)

// covers finds the cover of each album once in a scan.
type covers struct {
	dir string // where covers extracted from tags go

	mu      sync.Mutex
	folders map[string]string // folder → its cover file, empty without one
	albums  map[string]string // album key → the cover from its tags
}

func newCovers(dir string) *covers {
	return &covers{dir: dir, folders: map[string]string{}, albums: map[string]string{}}
}

// inFolder returns the cover file beside the music in dir, or beside the disc
// folders it is one of.
func (c *covers) inFolder(dir string) string {
	if cover := c.folder(dir); cover != "" {
		return cover
	}
	if album, _ := albumLocation(dir); album != dir {
		return c.folder(album)
	}
	return ""
}

func (c *covers) folder(dir string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	cover, ok := c.folders[dir]
	if !ok {
		cover = findFolderCover(dir)
		c.folders[dir] = cover
	}
	return cover
}

// fromTags returns the cover of the album under key, saving the picture read
// returns when the album has none yet.
func (c *covers) fromTags(key string, read func() (data []byte, mime string)) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if cover := c.albums[key]; cover != "" {
		return cover
	}
	cover := c.save(key, read)
	c.albums[key] = cover
	return cover
}

func (c *covers) save(key string, read func() ([]byte, string)) string {
	data, mime := read()
	if len(data) == 0 {
		return ""
	}
	ext := ".jpg"
	switch strings.ToLower(mime) {
	case "image/png":
		ext = ".png"
	case "image/webp":
		ext = ".webp"
	}
	path := filepath.Join(c.dir, fmt.Sprintf("%s%x%s", coverPrefix(key), sha256.Sum256(data), ext))
	if st, err := os.Stat(path); err == nil && st.Size() == int64(len(data)) {
		return path
	}
	if os.MkdirAll(c.dir, 0o755) != nil || os.WriteFile(path, data, 0o644) != nil {
		return ""
	}
	return path
}

func coverPrefix(key string) string {
	h := fnv.New64a()
	h.Write([]byte(key))
	return fmt.Sprintf("%016x-", h.Sum64())
}

// usable checks both the file and its album key. Older indexes shared
// covers between different album artists with the same album title.
func (c *covers) usable(cover, key string) bool {
	if cover == "" {
		return true
	}
	if !isWithin(c.dir, cover) || !strings.HasPrefix(filepath.Base(cover), coverPrefix(key)) {
		return false
	}
	_, err := os.Stat(cover)
	return err == nil
}

func findFolderCover(dir string) string {
	files, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	for _, f := range files {
		name := strings.ToLower(f.Name())
		ext := filepath.Ext(name)
		if !f.IsDir() && slices.Contains(coverExts, ext) && slices.Contains(coverNames, strings.TrimSuffix(name, ext)) {
			return filepath.Join(dir, f.Name())
		}
	}
	return ""
}
