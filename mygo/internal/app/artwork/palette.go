package artwork

import (
	"image"
	"image/color"
	"log"
	"maps"
	"math"
	"slices"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
)

// Palette is the colors of a card in the color of a cover.
type Palette struct {
	Dominant color.RGBA
	Deep     color.RGBA // dark enough for white text
	Card     color.RGBA
	OnCard   color.RGBA // text on Card
}

// DarkText tells if the card is light, with dark text.
func (p Palette) DarkText() bool { return p.OnCard != white }

var (
	white = color.RGBA{0xff, 0xff, 0xff, 0xff}
	ink   = color.RGBA{0x0b, 0x0b, 0x0d, 0xff}

	// PlainPalette is for a cover without colors, or before they are known.
	PlainPalette = Palette{
		Dominant: color.RGBA{0x2a, 0x2a, 0x2f, 0xff},
		Deep:     plainTone,
		Card:     color.RGBA{0x24, 0x24, 0x28, 0xff},
		OnCard:   white,
	}
)

// PaletteOf is the palette of a cover of a dominant color.
func PaletteOf(c color.RGBA) Palette {
	hue, saturation, lightness := hsl(c)
	// A cover nearly without color, as a black and white photo, gets no hue.
	colorful := saturation > 0.12
	s := 0.0
	if colorful {
		s = min(saturation, 0.72)
	}
	deep := 0.2
	if colorful {
		deep = 0.3
	}
	card := fromHSL(hue, s, min(max(lightness, 0.3), 0.82))
	on := white
	if luminance(card) > 0.42 {
		on = ink
	}
	return Palette{Dominant: c, Deep: fromHSL(hue, s, deep), Card: card, OnCard: on}
}

// luminance is the relative luminance of a color, as WCAG has it.
func luminance(c color.RGBA) float64 {
	linear := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
}

// ColorStore keeps the dominant colors of covers between runs, by path, as
// 0xAARRGGBB.
type ColorStore interface {
	Load() map[string]uint32
	Save(map[string]uint32) error
}

const (
	maxColors     = 2000 // kept on disk, those used longest ago go first
	colorWorkers  = 6
	colorBatch    = 100 * time.Millisecond // colors that arrive within show at once
	colorSaveWait = 500 * time.Millisecond
)

// Palettes takes the colors of covers in the background, and keeps them on
// disk. Its methods are used on the main thread.
type Palettes struct {
	load  func(path string, side int) (image.Image, error)
	post  func(func())
	store ColorStore

	shown map[string]*ui.Signal[Palette]
	known map[string]color.RGBA // what was taken, or read from the store
	used  map[string]int        // when each was last used, by a count
	clock int
	asked map[string]bool // being taken
	save  *time.Timer
	saves sync.Mutex // one write at a time

	mu      sync.Mutex
	waiting []string // the first asked for first
	workers int
	arrived map[string]*color.RGBA // nil for a cover that has no colors
	flush   bool
}

// NewPalettes returns the palettes of the pictures that load reads, which it
// calls in the background. post runs a function on the main thread.
func NewPalettes(load func(path string, side int) (image.Image, error), post func(func()), store ColorStore) *Palettes {
	p := &Palettes{
		load: load, post: post, store: store,
		shown: map[string]*ui.Signal[Palette]{}, known: map[string]color.RGBA{},
		used: map[string]int{}, asked: map[string]bool{}, arrived: map[string]*color.RGBA{},
	}
	for path, argb := range store.Load() {
		p.known[path] = color.RGBA{uint8(argb >> 16), uint8(argb >> 8), uint8(argb), 0xff}
		p.used[path] = 0
	}
	p.trim()
	return p
}

// Of is the palette of the cover at path: plain until its colors are known.
func (p *Palettes) Of(path string) Palette {
	if path == "" {
		return PlainPalette
	}
	sig, ok := p.shown[path]
	if !ok {
		first := PlainPalette
		if c, ok := p.known[path]; ok {
			first = PaletteOf(c)
		} else {
			p.ask(path)
		}
		sig = ui.NewSignal(first)
		p.shown[path] = sig
	}
	if _, ok := p.used[path]; ok {
		p.clock++
		p.used[path] = p.clock
	}
	return sig.Get()
}

func (p *Palettes) ask(path string) {
	if p.asked[path] {
		return
	}
	p.asked[path] = true
	p.mu.Lock()
	defer p.mu.Unlock()
	p.waiting = append(p.waiting, path)
	if p.workers < colorWorkers {
		p.workers++
		go p.work()
	}
}

func (p *Palettes) work() {
	for {
		p.mu.Lock()
		if len(p.waiting) == 0 {
			p.workers--
			p.mu.Unlock()
			return
		}
		path := p.waiting[0]
		p.waiting = p.waiting[1:]
		p.mu.Unlock()

		var c *color.RGBA
		if img, err := p.load(path, toneSide); err != nil {
			log.Printf("artwork: %s: %v", path, err)
		} else {
			d := dominant(img)
			c = &d
		}

		p.mu.Lock()
		p.arrived[path] = c
		if !p.flush {
			p.flush = true
			time.AfterFunc(colorBatch, func() { p.post(p.show) })
		}
		p.mu.Unlock()
	}
}

// show shows the colors that arrived.
func (p *Palettes) show() {
	p.mu.Lock()
	arrived := p.arrived
	p.arrived, p.flush = map[string]*color.RGBA{}, false
	p.mu.Unlock()

	kept := false
	for path, c := range arrived {
		delete(p.asked, path)
		palette := PlainPalette
		if c != nil {
			palette = PaletteOf(*c)
			p.known[path] = *c
			p.clock++
			p.used[path] = p.clock
			kept = true
		}
		if sig, ok := p.shown[path]; ok {
			sig.Set(palette)
		} else if c == nil {
			p.shown[path] = ui.NewSignal(palette)
		}
	}
	if kept {
		p.trim()
		p.scheduleSave()
	}
}

// trim forgets the colors used longest ago beyond those kept.
func (p *Palettes) trim() {
	if len(p.used) <= maxColors {
		return
	}
	paths := slices.SortedFunc(maps.Keys(p.used), func(a, b string) int { return p.used[a] - p.used[b] })
	for _, path := range paths[:len(paths)-maxColors] {
		delete(p.used, path)
		delete(p.known, path)
	}
}

func (p *Palettes) scheduleSave() {
	if p.save != nil {
		p.save.Stop()
	}
	colors := make(map[string]uint32, len(p.known))
	for path := range p.used {
		c := p.known[path]
		colors[path] = 0xff<<24 | uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B)
	}
	p.save = time.AfterFunc(colorSaveWait, func() {
		p.saves.Lock()
		defer p.saves.Unlock()
		if err := p.store.Save(colors); err != nil {
			log.Printf("artwork: keep cover colors: %v", err)
		}
	})
}
