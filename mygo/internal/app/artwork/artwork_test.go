package artwork

import (
	"errors"
	"image"
	"sync"
	"testing"
)

// mainThread runs what is posted when the test says so.
type mainThread struct {
	mu     sync.Mutex
	posted []func()
}

func (m *mainThread) post(fn func()) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.posted = append(m.posted, fn)
}

func (m *mainThread) run() {
	m.mu.Lock()
	posted := m.posted
	m.posted = nil
	m.mu.Unlock()
	for _, fn := range posted {
		fn()
	}
}

func (a *Artwork) wait(t *testing.T) {
	t.Helper()
	for {
		a.mu.Lock()
		done := a.workers == 0
		a.mu.Unlock()
		if done {
			return
		}
	}
}

func blank(side int) image.Image {
	return image.NewRGBA(image.Rect(0, 0, side, side))
}

func TestUseSharesAPicture(t *testing.T) {
	var main mainThread
	loaded := 0
	a := New(func(string, int) (image.Image, error) { loaded++; return blank(8), nil }, main.post)

	first, releaseFirst := a.Use("a", 8)
	second, releaseSecond := a.Use("a", 8)
	if first.Peek() != nil {
		t.Fatal("shows before it is loaded")
	}
	a.wait(t)
	main.run()
	if first.Peek() == nil || first.Peek() != second.Peek() || loaded != 1 {
		t.Fatalf("loaded %d times", loaded)
	}
	releaseFirst()
	releaseSecond()

	again, release := a.Use("a", 8)
	defer release()
	if again.Peek() == nil || loaded != 1 || a.idleSize != 0 {
		t.Fatal("a picture shown lately was not kept")
	}
}

func TestIdlePicturesAreBounded(t *testing.T) {
	var main mainThread
	a := New(func(string, int) (image.Image, error) { return blank(2048), nil }, main.post) // 16 MB each
	for _, path := range []string{"1", "2", "3", "4", "5"} {
		_, release := a.Use(path, 2048)
		a.wait(t)
		main.run()
		release()
	}
	if a.idleSize > idleBytes || len(a.pictures) != 3 || a.pictures[key{"5", 2048}] == nil {
		t.Fatalf("%d pictures of %d bytes kept", len(a.pictures), a.idleSize)
	}
}

func TestReleasedBeforeItsTurn(t *testing.T) {
	var main mainThread
	a := New(nil, main.post)
	a.workers = 1 << 10 // none starts
	_, release := a.Use("a", 8)
	release()
	if len(a.pictures) != 0 || len(a.waiting) != 0 {
		t.Fatal("a picture nobody wants still waits")
	}
}

func TestLoadFails(t *testing.T) {
	var main mainThread
	a := New(func(string, int) (image.Image, error) { return nil, errors.New("broken") }, main.post)
	bitmap, release := a.Use("a", 8)
	a.wait(t)
	main.run()
	if bitmap.Peek() != nil {
		t.Fatal("shows a broken picture")
	}
	release()
}
