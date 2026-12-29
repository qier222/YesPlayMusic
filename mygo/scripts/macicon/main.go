// Command macicon gives the existing macOS artwork its transparent margins
// before iconutil packs it. Older systems show the image at its stored size.
package main

import (
	"fmt"
	"image"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"

	"golang.org/x/image/draw"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: macicon output.iconset")
	}
	if err := render("packaging/macos", os.Args[1]); err != nil {
		log.Fatal(err)
	}
}

func render(src, dir string) error {
	for _, pt := range []int{16, 32, 128, 256, 512} {
		for scale, suffix := range []string{"", "@2x"} {
			side := pt * (scale + 1)
			name := fmt.Sprintf("icon_%dx%d%s.png", pt, pt, suffix)
			path := filepath.Join(src, fmt.Sprintf("app_icon_%d.png", side))
			if err := frame(path, filepath.Join(dir, name), side); err != nil {
				return err
			}
		}
	}
	return nil
}

func frame(src, dst string, side int) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	img, err := png.Decode(f)
	f.Close()
	if err != nil {
		return err
	}
	// Match the 824/1024 body used by the fallback cover mask in dock.go.
	inset := int(math.Round(float64(side) * 100 / 1024))
	out := image.NewRGBA(image.Rect(0, 0, side, side))
	draw.CatmullRom.Scale(out, out.Bounds().Inset(inset), img, img.Bounds(), draw.Src, nil)
	file, err := os.Create(dst)
	if err != nil {
		return err
	}
	if err = png.Encode(file, out); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
