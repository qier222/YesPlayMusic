package cache

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// Size is the bytes of the files under path.
func Size(path string) int64 {
	var n int64
	_ = filepath.WalkDir(path, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if info, err := d.Info(); err == nil {
				n += info.Size()
			}
		}
		return nil
	})
	return n
}

// Clear stops the downloads and deletes every song.
func (a *Audio) Clear() error {
	a.mu.Lock()
	a.gen++
	a.drop(func(string) bool { return true })
	waits := make([]chan struct{}, 0, len(a.inflight))
	for _, d := range a.inflight {
		d.cancel()
		waits = append(waits, d.done)
	}
	a.mu.Unlock()
	for _, w := range waits {
		<-w
	}
	return os.RemoveAll(a.dir())
}

// Size is the bytes of the pictures kept: from the web, and made small.
func (t *Thumbs) Size() int64 { return Size(t.thumbDir()) + Size(t.imageDir()) }

// Clear deletes the pictures kept.
func (t *Thumbs) Clear() error {
	return errors.Join(os.RemoveAll(t.thumbDir()), os.RemoveAll(t.imageDir()))
}

// Size is the bytes of the file of colors.
func (c *Colors) Size() int64 { return Size(c.file) }

// Clear deletes the colors kept.
func (c *Colors) Clear() error {
	if err := os.Remove(c.file); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
