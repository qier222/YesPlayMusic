package cache

import (
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

// Space keeps the songs and the pictures under one size together, as Flutter
// does: those used longest ago go first, of either kind.
type Space struct {
	Audio  *Audio
	Thumbs *Thumbs
	Others func() int64 // what else counts, and is trimmed apart

	limit atomic.Int64
	soon  atomic.Bool
}

// NewSpace returns the space of audio and thumbs, trimmed as they grow.
func NewSpace(audio *Audio, thumbs *Thumbs, limit int64) *Space {
	s := &Space{Audio: audio, Thumbs: thumbs}
	s.limit.Store(limit)
	audio.setLimit(limit)
	audio.Grew, thumbs.Grew = s.TrimSoon, s.TrimSoon
	return s
}

// SetLimit changes the size, 0 for none, and trims to it.
func (s *Space) SetLimit(n int64) {
	s.limit.Store(n)
	s.Audio.setLimit(n)
	s.TrimSoon()
}

// trimWait gathers what is written in a row into one trim.
var trimWait = 5 * time.Second

// TrimSoon trims in the background a little later.
func (s *Space) TrimSoon() {
	if s.soon.CompareAndSwap(false, true) {
		time.AfterFunc(trimWait, func() {
			s.soon.Store(false)
			s.Trim()
		})
	}
}

// kept is something a cache can go without.
type kept struct {
	used   time.Time
	bytes  int64
	remove func() bool // false if it has to stay
}

// Trim deletes what is out of date, and over the size what was used longest
// ago, down to 90% of it.
func (s *Space) Trim() {
	s.Audio.Trim()
	limit := s.limit.Load()
	if limit <= 0 {
		return
	}
	total := s.Audio.Size() + s.Thumbs.Size()
	if s.Others != nil {
		total += s.Others()
	}
	if total <= limit {
		return
	}
	all := append(s.Audio.evictable(), s.Thumbs.evictable()...)
	slices.SortFunc(all, func(a, b kept) int { return a.used.Compare(b.used) })
	for _, k := range all {
		if total <= limit/10*9 {
			return
		}
		if k.remove() {
			total -= k.bytes
		}
	}
	if total > limit {
		log.Printf("cache: %d bytes over the limit are in use", total-limit)
	}
}

// evictable are the songs kept, but for those just written or played.
func (a *Audio) evictable() []kept {
	songs, _ := a.entries()
	var out []kept
	for audio, files := range songs {
		k := kept{}
		for _, f := range files {
			k.bytes += f.size
			if f.path == audio {
				k.used = f.modified
			}
		}
		if time.Since(k.used) < fresh {
			continue
		}
		k.remove = func() bool {
			// Played since it was looked at.
			if st, err := os.Stat(audio); err == nil && time.Since(st.ModTime()) < fresh {
				return false
			}
			if err := os.Remove(audio); err != nil && !os.IsNotExist(err) {
				return false // playing, on Windows
			}
			for _, f := range files {
				_ = os.Remove(f.path)
			}
			return true
		}
		out = append(out, k)
	}
	return out
}

// Hold keeps the files of the picture at path while it shows or is read,
// until release is called.
func (t *Thumbs) Hold(path string) (release func()) {
	t.heldMu.Lock()
	defer t.heldMu.Unlock()
	if t.held == nil {
		t.held = map[string]int{}
	}
	if t.held[path]++; t.held[path] == 1 {
		t.holds++
	}
	return func() {
		t.heldMu.Lock()
		defer t.heldMu.Unlock()
		if t.held[path]--; t.held[path] == 0 {
			delete(t.held, path)
		}
	}
}

// ours are the names of the files that Thumbs writes. Its folders may be in
// one the user chose, where others are not its to delete.
var ours = regexp.MustCompile(`^([0-9a-f]{32})(-s?\d+\.(jpg|png))?$`)

// stale is how old a file being written is when it was left behind.
const stale = time.Hour

// evictable are the files of pictures, but for those just written.
func (t *Thumbs) evictable() []kept {
	names := map[string]string{} // of the paths held
	var inUse map[string]bool
	var seen uint64
	var out []kept
	for _, dir := range []string{t.thumbDir(), t.imageDir()} {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			info, err := e.Info()
			if err != nil || !info.Mode().IsRegular() {
				continue
			}
			age := time.Since(info.ModTime())
			file := filepath.Join(dir, e.Name())
			if strings.HasSuffix(e.Name(), ".tmp") {
				if id := strings.TrimSuffix(e.Name(), ".tmp"); age > stale && strings.Trim(id, "0123456789") == "" {
					_ = os.Remove(file)
				}
				continue
			}
			m := ours.FindStringSubmatch(e.Name())
			if m == nil || age < fresh {
				continue
			}
			out = append(out, kept{used: info.ModTime(), bytes: info.Size(), remove: func() bool {
				// Who reads a picture holds it first, so it either finds
				// the file gone or keeps it.
				t.heldMu.Lock()
				defer t.heldMu.Unlock()
				if inUse == nil || seen != t.holds {
					inUse, seen = map[string]bool{}, t.holds
					for path := range t.held {
						if _, ok := names[path]; !ok {
							names[path], _ = thumbName(path)
						}
						inUse[names[path]] = true
					}
				}
				return !inUse[m[1]] && os.Remove(file) == nil
			}})
		}
	}
	return out
}
