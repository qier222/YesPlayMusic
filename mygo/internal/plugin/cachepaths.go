package plugin

import (
	"errors"
	"slices"
	"strings"
	"sync"
	"time"
)

// CacheRoots are the logical cache paths a plugin may invalidate.
var CacheRoots = []string{"home", "browse", "profile", "hotSearches", "library",
	"album", "artist", "playlist", "lyrics", "similar", "stream"}

// cacheKeyPath is the logical path of a request cache key
// "<source>@<account>/<language>/<path>" or "<source>@<account>/library/…".
func cacheKeyPath(key string) (string, bool) {
	first := strings.IndexByte(key, '/')
	if first < 0 || first == len(key)-1 {
		return "", false
	}
	rest := key[first+1:]
	if strings.HasPrefix(rest, "library/") {
		return rest, true
	}
	second := strings.IndexByte(rest, '/')
	if second < 0 || second == len(rest)-1 {
		return "", false
	}
	return rest[second+1:], true
}

// CacheAPIMatches reports whether a request cache key belongs to source's
// logical path; all its paths when all is set. Audio is never one of them.
func CacheAPIMatches(source, path string, all bool, key string) bool {
	if !strings.HasPrefix(key, source+"@") {
		return false
	}
	if all {
		return true
	}
	if path == "stream" || strings.HasPrefix(path, "stream/") {
		return false
	}
	logical, ok := cacheKeyPath(key)
	if ok && path == "library/artists" && logical == "library/followedArtists" {
		return true // the library's artists are those the plugin follows
	}
	return ok && (logical == path || strings.HasPrefix(logical, path+"/"))
}

// CacheAudioMatches reports whether an audio cache key
// "<source>@<account>/<track>" is covered by path: "stream" is all of the
// source's audio and "stream/<id>" one track.
func CacheAudioMatches(source, path string, all bool, key string) bool {
	if !strings.HasPrefix(key, source+"@") {
		return false
	}
	if all || path == "stream" {
		return true
	}
	id, ok := strings.CutPrefix(path, "stream/")
	if !ok {
		return false
	}
	first := strings.IndexByte(key, '/')
	return first >= 0 && key[first+1:] == id
}

func cachePathError(msg string) error { return errors.New("cache.invalidate: " + msg) }

func validCachePath(p string) error {
	if p == "" || len(p) > 512 || strings.HasPrefix(p, "/") || strings.HasSuffix(p, "/") ||
		strings.Contains(p, "//") || strings.Contains(p, `\`) ||
		slices.ContainsFunc(strings.Split(p, "/"), func(s string) bool { return s == "." || s == ".." }) {
		return cachePathError(`invalid cache path "` + p + `"`)
	}
	root, tail, _ := strings.Cut(p, "/")
	if !slices.Contains(CacheRoots, root) {
		return cachePathError(`unsupported cache root "` + root + `"`)
	}
	switch {
	case (root == "home" || root == "profile" || root == "hotSearches") && tail != "":
		return cachePathError(`"` + root + `" does not have subpaths`)
	case root == "library" && tail != "" && !slices.Contains([]string{"tracks", "albums", "artists", "playlists"}, tail):
		return cachePathError(`unsupported library cache path "` + p + `"`)
	}
	return nil
}

// NormalizeCachePaths checks host.cache.invalidate's payload: nil is all of
// the plugin's caches (all is set), a list those logical paths.
func NormalizeCachePaths(raw any) (paths []string, all bool, err error) {
	if raw == nil {
		return nil, true, nil
	}
	l, ok := raw.([]any)
	if !ok {
		return nil, false, cachePathError("expected no argument, a string, or an array of strings")
	}
	if len(l) > 32 {
		return nil, false, cachePathError("at most 32 paths per call")
	}
	paths = []string{}
	for _, x := range l {
		s, ok := x.(string)
		if !ok {
			return nil, false, cachePathError("paths must be strings")
		}
		if err := validCachePath(s); err != nil {
			return nil, false, err
		}
		paths = append(paths, s)
	}
	return paths, false, nil
}

// InvalidationQueue gathers a plugin's invalidations: a burst within
// Coalesce becomes one, and one source is invalidated at most once per
// MinInterval. Apply gets nil paths for all of the source's caches.
type InvalidationQueue struct {
	Apply              func(source string, paths []string)
	Coalesce, Interval time.Duration

	mu     sync.Mutex
	states map[string]*invalidation
	closed bool
}

type invalidation struct {
	all     bool
	paths   []string
	lastRun time.Time
	timer   *time.Timer
}

const maxPendingPaths = 64

// NewInvalidationQueue makes a queue with the app's timings.
func NewInvalidationQueue(apply func(source string, paths []string)) *InvalidationQueue {
	return &InvalidationQueue{Apply: apply, Coalesce: 100 * time.Millisecond, Interval: time.Second}
}

// Request asks to invalidate paths of source, or all of them when all is set.
func (q *InvalidationQueue) Request(source string, paths []string, all bool) {
	if !all && len(paths) == 0 {
		return
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return
	}
	if q.states == nil {
		q.states = map[string]*invalidation{}
	}
	st := q.states[source]
	if st == nil {
		st = &invalidation{}
		q.states[source] = st
	}
	if !st.all {
		if all {
			st.all, st.paths = true, nil
		} else {
			for _, p := range paths {
				if !slices.Contains(st.paths, p) {
					st.paths = append(st.paths, p)
				}
			}
			if len(st.paths) > maxPendingPaths {
				st.all, st.paths = true, nil
			}
		}
	}
	if st.timer == nil {
		st.timer = time.AfterFunc(q.Coalesce, func() { q.flush(source) })
	}
}

func (q *InvalidationQueue) flush(source string) {
	q.mu.Lock()
	st := q.states[source]
	if q.closed || st == nil {
		q.mu.Unlock()
		return
	}
	st.timer = nil
	if wait := time.Until(st.lastRun.Add(q.Interval)); wait > 0 {
		st.timer = time.AfterFunc(wait, func() { q.flush(source) })
		q.mu.Unlock()
		return
	}
	all, paths := st.all, st.paths
	st.all, st.paths = false, nil
	if !all && len(paths) == 0 {
		q.mu.Unlock()
		return
	}
	st.lastRun = time.Now()
	q.mu.Unlock()
	if all {
		paths = nil
	}
	q.Apply(source, paths)
}

// Close drops what is pending.
func (q *InvalidationQueue) Close() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.closed = true
	for _, st := range q.states {
		if st.timer != nil {
			st.timer.Stop()
		}
	}
	q.states = nil
}
