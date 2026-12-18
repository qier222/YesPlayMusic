// Package artwork loads cover pictures in the background and keeps those shown
// lately.
package artwork

import (
	"image"
	"log"
	"runtime"
	"slices"
	"sync"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// idleBytes is how much memory the pictures that no view shows may hold.
const idleBytes = 48 << 20

// maxWorkers is how many pictures load at once. What reads them bounds the
// memory they take (cache.Thumbs).
const maxWorkers = 4

// Artwork hands out pictures by the path of their file. Its methods are used
// on the main thread.
type Artwork struct {
	load func(path string, side int) (image.Image, error)
	post func(func())
	// Hold, if set, keeps the file of a picture from being trimmed while a
	// view shows it, until release is called.
	Hold func(path string) (release func())
	// Cover, if set, tells whether something covers the pages. Their pictures
	// stay then, to be there as it goes.
	Cover func() bool

	pictures map[key]*picture
	idle     []*picture // used by no view, the longest unused first
	idleSize int

	mu      sync.Mutex
	waiting []*picture // the last asked for is loaded first
	workers int
}

type key struct {
	path string
	side int
}

type picture struct {
	key
	bitmap *ui.Signal[*ui.Bitmap]
	users  int
	unhold func()
}

// New returns an Artwork of the pictures that load reads, which it calls in the
// background. post runs a function on the main thread.
func New(load func(path string, side int) (image.Image, error), post func(func())) *Artwork {
	return &Artwork{load: load, post: post, pictures: map[key]*picture{}}
}

// Covered reports whether something covers the pages.
func (a *Artwork) Covered() bool { return a.Cover != nil && ui.Untrack(a.Cover) }

// Use returns the picture in the file at path, its shorter side at most side
// pixels, from the smallest size its source has that is enough. It is nil until it is loaded, or for good if that fails. The caller
// calls release once it no longer shows it.
func (a *Artwork) Use(path string, side int) (bitmap ui.Reader[*ui.Bitmap], release func()) {
	path = model.ImageAt(path, side)
	k := key{path, side}
	p := a.pictures[k]
	if p == nil {
		p = &picture{key: k, bitmap: ui.NewSignal[*ui.Bitmap](nil)}
		a.pictures[k] = p
		a.enqueue(p)
	}
	if p.users == 0 {
		a.removeIdle(p)
		if a.Hold != nil {
			p.unhold = a.Hold(path)
		}
	}
	p.users++
	return p.bitmap, func() { a.release(p) }
}

func (a *Artwork) release(p *picture) {
	p.users--
	if p.users == 0 && p.unhold != nil {
		p.unhold()
	}
	switch {
	case p.users > 0:
	case p.bitmap.Peek() == nil:
		// Scrolled past before its turn. If it is being loaded just now, the
		// result is dropped.
		a.forget(p)
	default:
		a.idle = append(a.idle, p)
		a.idleSize += size(p)
		for a.idleSize > idleBytes {
			oldest := a.idle[0]
			a.removeIdle(oldest)
			delete(a.pictures, oldest.key)
		}
	}
}

func (a *Artwork) removeIdle(p *picture) {
	if i := slices.Index(a.idle, p); i >= 0 {
		a.idle = slices.Delete(a.idle, i, i+1)
		a.idleSize -= size(p)
	}
}

func (a *Artwork) forget(p *picture) {
	delete(a.pictures, p.key)
	a.mu.Lock()
	defer a.mu.Unlock()
	if i := slices.Index(a.waiting, p); i >= 0 {
		a.waiting = slices.Delete(a.waiting, i, i+1)
	}
}

func (a *Artwork) enqueue(p *picture) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.waiting = append(a.waiting, p)
	if a.workers < min(runtime.NumCPU(), maxWorkers) {
		a.workers++
		go a.work()
	}
}

// work loads pictures until none waits.
func (a *Artwork) work() {
	for {
		a.mu.Lock()
		if len(a.waiting) == 0 {
			a.workers--
			a.mu.Unlock()
			return
		}
		p := a.waiting[len(a.waiting)-1]
		a.waiting = a.waiting[:len(a.waiting)-1]
		a.mu.Unlock()

		img, err := a.load(p.path, p.side)
		if err != nil {
			log.Printf("artwork: %s: %v", p.path, err)
			continue
		}
		bitmap := ui.NewBitmap(img)
		a.post(func() { p.bitmap.Set(bitmap) })
	}
}

func size(p *picture) int {
	w, h := p.bitmap.Peek().Size()
	return w * h * 4
}
