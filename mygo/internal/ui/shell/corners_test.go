package shell_test

import (
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/artwork"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// The card of a station is dark on its left, over its cover: at its corners
// too, where none of the cover shows through.
func TestCornersOfAStationShowNoCover(t *testing.T) {
	white := func(string, int) (image.Image, error) {
		img := image.NewRGBA(image.Rect(0, 0, 96, 96))
		for i := range img.Pix {
			img.Pix[i] = 255
		}
		return img, nil
	}
	w := withSource(t, strings.ReplaceAll(radio, `album: { id: "al", name: "x" }`, `album: { id: "al", name: "x", imageUrl: "https://x.invalid/white.jpg" }`), func(a *shell.App) {
		a.Artwork = artwork.New(white, a.System.Post)
	})
	w.app.Navigation.Go(navigation.Route{Page: navigation.Home})
	w.until(func() bool { return strings.Count(strings.Join(w.Texts(), " "), "批 0") == 2 })
	for _, scale := range []float32{1, 1.5, 2} {
		w.SetScale(scale)
		w.wait(2 * time.Second)
		img := w.Image()
		if dir := os.Getenv("YPM_SHOTS"); dir != "" {
			f, err := os.Create(filepath.Join(dir, fmt.Sprintf("fm-%vx.png", scale)))
			if err != nil {
				t.Fatal(err)
			}
			if err := errors.Join(png.Encode(f, img), f.Close()); err != nil {
				t.Fatal(err)
			}
		}
		at := func(x, y float32) uint8 { return img.RGBAAt(int(x*scale), int(y*scale)).G }
		// The name of a station is 24 down from the top of its card, and 50 in
		// from its left, after the bars.
		title := w.place("电台甲")
		left, top := title.X-50, title.Y-24.2
		inside := at(left+12, top+100)
		if lit := at(left+600, top+60); lit < 200 {
			t.Fatalf("at %vx the cover does not show on the right: %d", scale, lit)
		}
		for y := top - 4; y < top+204; y += 1 / scale {
			for x := left - 4; x < left+20; x += 1 / scale {
				if got := at(x, y); got > inside+1 {
					t.Fatalf("at %vx the cover shows at the card's edge, %.1f,%.1f in from its corner: %d, the card %d", scale, x-left, y-top, got, inside)
				}
			}
		}
	}
}
