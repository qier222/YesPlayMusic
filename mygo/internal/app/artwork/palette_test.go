package artwork

import (
	"image"
	"image/color"
	"testing"
	"time"
)

type memoryStore struct {
	saved chan map[string]uint32
	start map[string]uint32
}

func (m *memoryStore) Load() map[string]uint32 { return m.start }
func (m *memoryStore) Save(c map[string]uint32) error {
	m.saved <- c
	return nil
}

func TestPalettes(t *testing.T) {
	red := color.RGBA{200, 30, 60, 255}
	posts := make(chan func(), 8)
	store := &memoryStore{saved: make(chan map[string]uint32, 1), start: map[string]uint32{"/kept.jpg": 0xff00ff00}}
	p := NewPalettes(func(string, int) (image.Image, error) {
		return pixels(func(int) color.RGBA { return red }), nil
	}, func(f func()) { posts <- f }, store)

	if got := p.Of("/kept.jpg"); got != PaletteOf(color.RGBA{0, 255, 0, 255}) {
		t.Errorf("a kept color reads as %v", got)
	}
	if got := p.Of("/new.jpg"); got != PlainPalette {
		t.Errorf("before the colors are taken: %v", got)
	}
	select {
	case f := <-posts:
		f()
	case <-time.After(5 * time.Second):
		t.Fatal("the colors never came")
	}
	if got := p.Of("/new.jpg"); got != PaletteOf(red) {
		t.Errorf("after: %v, want %v", got, PaletteOf(red))
	}
	saved := <-store.saved
	if saved["/new.jpg"] != 0xffc81e3c || saved["/kept.jpg"] != 0xff00ff00 {
		t.Errorf("saved %x", saved)
	}
}

func TestPaletteOf(t *testing.T) {
	light := PaletteOf(color.RGBA{250, 230, 120, 255})
	if !light.DarkText() {
		t.Errorf("a light card %v has white text", light.Card)
	}
	gray := PaletteOf(color.RGBA{128, 128, 128, 255})
	if gray.Card.R != gray.Card.G || gray.Deep != (color.RGBA{51, 51, 51, 255}) {
		t.Errorf("a gray cover got a hue: %+v", gray)
	}
}
