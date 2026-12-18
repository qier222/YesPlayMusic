package main

import (
	"bytes"
	"image"
	_ "image/jpeg"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/egoist/mygo"
	"golang.org/x/image/draw"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/assets"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// dockSide is that of the icon drawn, the Dock scaling it down.
const dockSide = 1024

// systemDock shows covers in the macOS Dock, cut to the app icon's shape.
type systemDock struct {
	gen  atomic.Int64 // the latest ask: an older one finishing late is dropped
	once sync.Once
	mask *image.Alpha
}

// bodySide is how much of its square a macOS icon's body takes; its shadow is
// in the rest.
const bodySide = 824.0 / 1024

// newDock is the Dock where there is one; the e2e build only tells.
var newDock = func() shell.Dock {
	if runtime.GOOS != "darwin" {
		return nil
	}
	return &systemDock{}
}

func (d *systemDock) ShowArt(art []byte) {
	gen := d.gen.Add(1)
	go func() {
		d.once.Do(func() { d.mask = dockMask(dockSide) })
		icon := dockArt(art, d.mask)
		if icon == nil || d.gen.Load() != gen {
			return
		}
		if err := mygo.App.Dock.SetIcon(icon); err != nil {
			log.Printf("dock: %v", err)
		}
	}()
}

func (d *systemDock) Restore() {
	d.gen.Add(1)
	go func() { _ = mygo.App.Dock.SetIcon(nil) }()
}

// dockMask is the alpha of the app's icon as the Dock shows it. macOS draws
// the picture in the bundle its own way, smaller and over a shadow since 26,
// so it is asked for what it draws; a cover as large as the picture would
// stand out from the icons beside it.
func dockMask(side int) *image.Alpha {
	if app := bundlePath(); app != "" {
		if icon, err := mygo.Shell.FileIcon(app, side); err == nil {
			if mask := alphaOf(icon, side); mask != nil {
				return mask
			}
		}
	}
	return iconMask(side)
}

// bundlePath is the .app this runs from, if it does.
func bundlePath() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	app := filepath.Dir(filepath.Dir(filepath.Dir(exe)))
	if filepath.Ext(app) != ".app" {
		return ""
	}
	return app
}

// alphaOf is the alpha of an icon drawn at side pixels; nil for one that is
// not solid, as the clear icons of macOS are.
func alphaOf(icon []byte, side int) *image.Alpha {
	img, _, err := image.Decode(bytes.NewReader(icon))
	if err != nil || img.Bounds().Dx() != side || img.Bounds().Dy() != side {
		return nil
	}
	mask := image.NewAlpha(image.Rect(0, 0, side, side))
	draw.Draw(mask, mask.Bounds(), img, img.Bounds().Min, draw.Src)
	if mask.AlphaAt(side/2, side/2).A != 0xff {
		return nil
	}
	return mask
}

// iconMask is the app icon's squircle in a square of side pixels, as large as
// macOS has the body of an icon.
func iconMask(side int) *image.Alpha {
	icon, _, err := image.Decode(bytes.NewReader(assets.AppIconPNG()))
	if err != nil {
		return nil
	}
	mask := image.NewAlpha(image.Rect(0, 0, side, side))
	inset := int(math.Round(float64(side) * (1 - bodySide) / 2))
	draw.CatmullRom.Scale(mask, mask.Bounds().Inset(inset), icon, icon.Bounds(), draw.Src, nil)
	return mask
}

// shadowAlpha is more than the shadow under an icon has.
const shadowAlpha = 64

// dockArt fills the square with the cover, cut in its middle, and keeps what
// the mask covers, as PNG; nil when the cover can't be read. The shadow of the
// mask stays black.
func dockArt(art []byte, mask *image.Alpha) []byte {
	if mask == nil {
		return nil
	}
	src, _, err := image.Decode(bytes.NewReader(art))
	if err != nil {
		return nil
	}
	side := mask.Bounds().Dx()
	b := src.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 {
		return nil
	}
	// The middle square of the cover.
	crop := b
	if b.Dx() > b.Dy() {
		off := (b.Dx() - b.Dy()) / 2
		crop = image.Rect(b.Min.X+off, b.Min.Y, b.Min.X+off+b.Dy(), b.Max.Y)
	} else if b.Dy() > b.Dx() {
		off := (b.Dy() - b.Dx()) / 2
		crop = image.Rect(b.Min.X, b.Min.Y+off, b.Max.X, b.Min.Y+off+b.Dx())
	}
	filled := image.NewRGBA(image.Rect(0, 0, side, side))
	draw.CatmullRom.Scale(filled, filled.Bounds(), src, crop, draw.Src, nil)
	out := image.NewRGBA(filled.Bounds())
	for i, a := range mask.Pix {
		body := int(a)
		if body < 2*shadowAlpha {
			body = max(body-shadowAlpha, 0) * 2
		}
		px, from := out.Pix[i*4:i*4+4], filled.Pix[i*4:i*4+4]
		for c := range 3 {
			px[c] = uint8(int(from[c]) * body / 255)
		}
		px[3] = a
	}
	var buf bytes.Buffer
	if png.Encode(&buf, out) != nil {
		return nil
	}
	return buf.Bytes()
}
