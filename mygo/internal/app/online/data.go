package online

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/cache"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// Policy is how long a kind of data is fresh, and how long it is shown at
// all while newer is fetched.
type Policy struct {
	Fresh, MaxAge time.Duration
	Memory        bool // kept in memory only, never on disk
}

// The policies of the Flutter app.
var (
	PolicyHome     = Policy{Fresh: 5 * time.Minute, MaxAge: 7 * 24 * time.Hour}
	PolicyBrowse   = Policy{Fresh: 10 * time.Minute, MaxAge: 3 * 24 * time.Hour}
	PolicyAlbum    = Policy{Fresh: 24 * time.Hour, MaxAge: 30 * 24 * time.Hour}
	PolicyArtist   = Policy{Fresh: time.Hour, MaxAge: 14 * 24 * time.Hour}
	PolicyPlaylist = Policy{Fresh: 10 * time.Minute, MaxAge: 7 * 24 * time.Hour}
	PolicyMine     = Policy{MaxAge: 30 * 24 * time.Hour}
	PolicyLyrics   = Policy{Fresh: 3650 * 24 * time.Hour, MaxAge: 90 * 24 * time.Hour}
	PolicySimilar  = Policy{Fresh: 24 * time.Hour, MaxAge: 7 * 24 * time.Hour}
	PolicyHot      = Policy{Fresh: time.Hour, MaxAge: 24 * time.Hour}
	PolicySearch   = Policy{Fresh: 5 * time.Minute, MaxAge: 30 * time.Minute, Memory: true}
)

// Data keeps what sources answered, in memory and on disk: what is fresh is
// shown as is, what is older is shown while it is fetched again, and what is
// past its age is fetched before anything shows. Its methods may be called
// from any goroutine.
type Data struct {
	Dir string // "" keeps nothing on disk
	Now func() time.Time
	// MaxBytes caps the files kept, the least recently used going first;
	// 0 is DefaultMaxBytes.
	MaxBytes int64
	// MaxEntries caps what is kept in memory; 0 is DefaultMaxEntries.
	MaxEntries int
	// MaxMemory caps the bytes of that; 0 is DefaultMaxMemory.
	MaxMemory int

	dirMu    sync.RWMutex
	mu       sync.Mutex
	mem      map[string]stored
	memBytes int // of the data in mem
	inflight map[string][]func(json.RawMessage, error)
	// gen counts the invalidations: what was asked before one is not kept.
	gen uint64
	// forgetting are the invalidations whose files are still being deleted.
	forgetting map[uint64]func(key string) bool
	// used is when each entry in memory was last read or kept.
	used     map[string]time.Time
	failed   map[string]failure
	trimming *time.Timer
}

// The caps of the Flutter app on disk, and those in memory, which it lacks.
const (
	DefaultMaxBytes   = 200 << 20
	DefaultMaxEntries = 1000
	DefaultMaxMemory  = 32 << 20
)

// remember puts s in memory as key, and forgets the least recently used
// past the caps. An oversized answer bypasses memory. d.mu is held.
func (d *Data) remember(key string, s stored) {
	limit, most := d.MaxEntries, d.MaxMemory
	if limit <= 0 {
		limit = DefaultMaxEntries
	}
	if most <= 0 {
		most = DefaultMaxMemory
	}
	d.forget(key)
	if len(s.Data) > most {
		return
	}
	if d.mem == nil {
		d.mem, d.used = map[string]stored{}, map[string]time.Time{}
	}
	d.mem[key] = s
	d.memBytes += len(s.Data)
	d.used[key] = time.Now()
	for len(d.mem) > 1 && (len(d.mem) > limit || d.memBytes > most) {
		oldest, at := "", time.Time{}
		for k, t := range d.used {
			if oldest == "" || t.Before(at) {
				oldest, at = k, t
			}
		}
		d.forget(oldest)
	}
}

// forget drops key from memory. d.mu is held.
func (d *Data) forget(key string) {
	d.memBytes -= len(d.mem[key].Data)
	delete(d.mem, key)
	delete(d.used, key)
}

// read is what the file of key keeps, put in memory too. What is read while
// it is invalidated is not given out.
func (d *Data) read(key string) (s stored, ok bool) {
	f := d.file(key)
	for {
		d.mu.Lock()
		gen := d.gen
		for _, match := range d.forgetting {
			if match(key) {
				d.mu.Unlock()
				return stored{}, false
			}
		}
		d.mu.Unlock()
		var s stored
		if b, err := readFile(f); err != nil || json.Unmarshal(b, &s) != nil {
			return stored{}, false
		}
		d.mu.Lock()
		if d.gen == gen {
			d.remember(key, s)
			d.mu.Unlock()
			// Reading is using: the trim keeps what was read lately.
			now := time.Now()
			_ = os.Chtimes(f, now, now)
			return s, true
		}
		d.mu.Unlock()
	}
}

// readFile is os.ReadFile, but in tests.
var readFile = os.ReadFile

type stored struct {
	// Key is what the file is kept for: its name is only a hash of it.
	Key  string          `json:"key,omitempty"`
	At   time.Time       `json:"at"`
	Data json.RawMessage `json:"data"`
}

func (d *Data) now() time.Time {
	if d.Now != nil {
		return d.Now()
	}
	return time.Now()
}

func (d *Data) file(key string) string {
	sum := sha256.Sum256([]byte(key))
	ns, _, _ := strings.Cut(key, "/")
	nsum := sha256.Sum256([]byte(ns))
	return filepath.Join(d.dir(), hex.EncodeToString(nsum[:4]), hex.EncodeToString(sum[:12])+".json")
}

// peek is what is kept of key, and how old it is.
func (d *Data) peek(key string, p Policy) (json.RawMessage, time.Duration, bool) {
	d.mu.Lock()
	s, ok := d.mem[key]
	if ok {
		d.used[key] = time.Now()
	}
	d.mu.Unlock()
	if !ok && !p.Memory && d.dir() != "" {
		s, ok = d.read(key)
	}
	if !ok {
		return nil, 0, false
	}
	age := d.now().Sub(s.At)
	if age > p.MaxAge {
		d.mu.Lock()
		d.forget(key)
		d.mu.Unlock()
		return nil, age, false
	}
	return s.Data, age, true
}

// store keeps raw as key if nothing was invalidated since gen.
func (d *Data) store(key string, p Policy, raw json.RawMessage, gen uint64) {
	s := stored{Key: key, At: d.now(), Data: raw}
	// The file is written under the lock too: an invalidation between the
	// check and the write would miss it.
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.gen != gen {
		return
	}
	d.remember(key, s)
	if p.Memory || d.dir() == "" {
		return
	}
	f := d.file(key)
	if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
		return
	}
	b, _ := json.Marshal(s)
	if os.WriteFile(f+".tmp", b, 0o644) != nil || os.Rename(f+".tmp", f) != nil {
		// An oversized replacement has no copy in memory to hide a stale file.
		if _, kept := d.mem[key]; !kept {
			if info, err := os.Lstat(f); err == nil && info.Mode().IsRegular() {
				_ = os.Remove(f)
			}
		}
	}
	if d.trimming == nil {
		d.trimming = time.AfterFunc(2*time.Second, func() {
			d.mu.Lock()
			d.trimming = nil
			d.mu.Unlock()
			d.Trim()
		})
	}
}

// Trim deletes the files read or kept longest ago until they are under 90%
// of the cap, once they are over it, and those past the longest age any
// kind of data is shown.
func (d *Data) Trim() {
	if d.dir() == "" {
		return
	}
	limit := d.MaxBytes
	if limit <= 0 {
		limit = DefaultMaxBytes
	}
	type file struct {
		path string
		at   time.Time
		size int64
	}
	var files []file
	var total int64
	oldest := time.Now().Add(-maxAge())
	_ = filepath.WalkDir(d.dir(), func(path string, e os.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return nil
		}
		info, err := e.Info()
		if err != nil {
			return nil
		}
		if info.ModTime().Before(oldest) {
			_ = os.Remove(path)
			return nil
		}
		files = append(files, file{path, info.ModTime(), info.Size()})
		total += info.Size()
		return nil
	})
	if total <= limit {
		return
	}
	slices.SortFunc(files, func(a, b file) int { return a.at.Compare(b.at) })
	for _, f := range files {
		if total <= limit*9/10 {
			break
		}
		if os.Remove(f.path) == nil {
			total -= f.size
		}
	}
}

// maxAge is the longest any kind of data is shown.
func maxAge() time.Duration {
	var m time.Duration
	for _, p := range []Policy{PolicyHome, PolicyBrowse, PolicyAlbum, PolicyArtist, PolicyPlaylist,
		PolicyMine, PolicyLyrics, PolicySimilar, PolicyHot} {
		m = max(m, p.MaxAge)
	}
	return m
}

// fetch runs fetch once for all who ask for key at the same time.
func (d *Data) fetch(key string, p Policy, fetch func() (any, error), done func(json.RawMessage, error)) {
	d.mu.Lock()
	if d.inflight == nil {
		d.inflight = map[string][]func(json.RawMessage, error){}
	}
	waiting, running := d.inflight[key]
	d.inflight[key] = append(waiting, done)
	gen := d.gen
	d.mu.Unlock()
	if running {
		return
	}
	go func() {
		v, err := fetch()
		var raw json.RawMessage
		if err == nil {
			raw, err = json.Marshal(v)
		}
		if err == nil {
			d.store(key, p, raw, gen)
		}
		d.mu.Lock()
		if gen == d.gen {
			d.went(key, err)
		}
		all := d.inflight[key]
		delete(d.inflight, key)
		d.mu.Unlock()
		for _, f := range all {
			f(raw, err)
		}
	}()
}

// failure is how often in a row a source gave no answer, and when it is asked
// again behind what is kept.
type failure struct {
	times int
	again time.Time
}

// maxWait is the longest a source that fails is left alone.
const maxWait = 5 * time.Minute

// went remembers how asking for key went: after a failure the source is left
// alone for five seconds, and twice as long after each further one. d.mu is
// held.
func (d *Data) went(key string, err error) {
	if err == nil {
		delete(d.failed, key)
		return
	}
	if d.failed == nil {
		d.failed = map[string]failure{}
	}
	n := d.failed[key].times
	d.failed[key] = failure{n + 1, d.now().Add(min(5*time.Second<<min(n, 6), maxWait))}
}

// waits reports whether a source that failed to give key is left alone yet.
func (d *Data) waits(key string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.now().Before(d.failed[key].again)
}

// busy reports whether anything is being fetched.
func (d *Data) busy() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.inflight) > 0
}

// Invalidate forgets what is kept under keys that start with prefix.
func (d *Data) Invalidate(prefix string) {
	d.InvalidateWhere(func(k string) bool { return strings.HasPrefix(k, prefix) })
}

// InvalidateWhere forgets what is kept under the keys match picks, on disk
// too: what was not read since the app started is there alone.
func (d *Data) InvalidateWhere(match func(key string) bool) {
	d.mu.Lock()
	d.gen++
	for k := range d.mem {
		if match(k) {
			d.forget(k)
		}
	}
	maps.DeleteFunc(d.failed, func(k string, _ failure) bool { return match(k) })
	done := d.forgettingWhere(match)
	d.mu.Unlock()
	defer done()
	if d.dir() == "" {
		return
	}
	_ = filepath.WalkDir(d.dir(), func(path string, e os.DirEntry, err error) error {
		if err != nil || e.IsDir() || !strings.HasSuffix(path, ".json") {
			return nil
		}
		var s struct {
			Key string `json:"key"`
		}
		b, err := os.ReadFile(path)
		// A file from before keys were kept can't be told apart; it is
		// fetched again.
		if err != nil || json.Unmarshal(b, &s) != nil || s.Key == "" || match(s.Key) {
			_ = os.Remove(path)
		}
		return nil
	})
}

// forgettingWhere keeps the files of the keys match picks from being read until
// done is called. d.mu is held.
func (d *Data) forgettingWhere(match func(key string) bool) (done func()) {
	id := d.gen
	if d.forgetting == nil {
		d.forgetting = map[uint64]func(string) bool{}
	}
	d.forgetting[id] = match
	return func() {
		d.mu.Lock()
		delete(d.forgetting, id)
		d.mu.Unlock()
	}
}

// Clear forgets everything.
func (d *Data) Clear() {
	d.mu.Lock()
	d.gen++
	d.mem, d.used, d.memBytes, d.failed = nil, nil, 0, nil
	done := d.forgettingWhere(func(string) bool { return true })
	d.mu.Unlock()
	defer done()
	if d.dir() != "" {
		_ = os.RemoveAll(d.dir())
	}
}

// Result is data a view shows as it comes: kept data at once, then what the
// source answers.
type Result[T any] struct {
	value   *ui.Signal[*T]
	err     *ui.Signal[error]
	loading *ui.Signal[bool]
	ask     func()
	renew   func() // shows what is kept now, if that is another
}

// Retry asks the source again after a failure.
func (r *Result[T]) Retry() {
	if !r.loading.Peek() {
		r.err.Set(nil)
		r.ask()
	}
}

// Value is the data, nil before any.
func (r *Result[T]) Value() ui.Reader[*T] { return r.value }

// Err is why fetching failed, nil when it did not.
func (r *Result[T]) Err() ui.Reader[error] { return r.err }

// Loading reports whether the source is asked.
func (r *Result[T]) Loading() ui.Reader[bool] { return r.loading }

// Load gets key on the main thread: what is kept shows at once, and the
// source is asked when it is not fresh. post runs on the main thread.
func Load[T any](d *Data, post func(func()), key string, p Policy, fetch func() (*T, error)) *Result[T] {
	refresh := true
	var kept *T
	var shown json.RawMessage
	if raw, age, ok := d.peek(key, p); ok {
		var v T
		if json.Unmarshal(raw, &v) == nil {
			kept = &v
			model.KnowImages(kept)
			shown = raw
			refresh = age >= p.Fresh
		}
	}
	if kept != nil && refresh && d.waits(key) {
		refresh = false // it failed just now, and what is kept will do
	}
	// A page loads in its body: the signals begin as they are, not written.
	r := &Result[T]{
		value:   ui.NewSignalFunc(kept, nil),
		err:     ui.NewSignalFunc[error](nil, nil),
		loading: ui.NewSignal(refresh),
	}
	ask := func() {
		d.fetch(key, p, func() (any, error) { return fetch() }, func(raw json.RawMessage, err error) {
			var v *T
			if err == nil {
				v = new(T)
				if e := json.Unmarshal(raw, v); e != nil {
					v, err = nil, e
				}
			}
			post(func() {
				r.loading.Set(false)
				if err != nil {
					r.err.Set(err)
					return
				}
				r.err.Set(nil)
				// The same answer again must not build the page anew, which would
				// close a menu open on it.
				if shown == nil || !bytes.Equal(raw, shown) {
					shown = raw
					r.value.Set(v)
				}
			})
		})
	}
	r.renew = func() {
		raw, _, ok := d.peek(key, p)
		if !ok || shown == nil || bytes.Equal(raw, shown) {
			return
		}
		v := new(T)
		if json.Unmarshal(raw, v) == nil {
			shown = raw
			r.value.Set(v)
		}
	}
	r.ask = func() {
		r.loading.Set(true)
		ask()
	}
	if refresh {
		ask()
	}
	return r
}

// Get is the data of key off the main thread: kept data when fresh enough,
// else what the source answers.
func Get[T any](d *Data, key string, p Policy, fetch func() (*T, error)) (*T, error) {
	if raw, age, ok := d.peek(key, p); ok && age < p.Fresh {
		var v T
		if json.Unmarshal(raw, &v) == nil {
			model.KnowImages(&v)
			return &v, nil
		}
	}
	done := make(chan struct{})
	var out *T
	var ferr error
	d.fetch(key, p, func() (any, error) { return fetch() }, func(raw json.RawMessage, err error) {
		if err == nil {
			out = new(T)
			err = json.Unmarshal(raw, out)
		}
		ferr = err
		close(done)
	})
	<-done
	return out, ferr
}

// Size is the bytes of the answers kept on disk.
func (d *Data) Size() int64 {
	if d.dir() == "" {
		return 0
	}
	return cache.Size(d.dir())
}

func (d *Data) dir() string { d.dirMu.RLock(); defer d.dirMu.RUnlock(); return d.Dir }

// SetDir moves the files kept to dir, leaving those kept behind.
func (d *Data) SetDir(dir string) {
	d.dirMu.Lock()
	d.Dir = dir
	d.dirMu.Unlock()
}
