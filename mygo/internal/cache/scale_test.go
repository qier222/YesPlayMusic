package cache

import (
	"image"
	"image/color"
	"math/rand/v2"
	"runtime"
	"testing"

	"golang.org/x/image/draw"
)

// busy is a picture of edges, grain and slopes, as JPEGs decode to.
func busy(w, h int) *image.YCbCr {
	img := image.NewYCbCr(image.Rect(0, 0, w, h), image.YCbCrSubsampleRatio420)
	r := rand.New(rand.NewPCG(1, 2))
	for y := range h {
		for x := range w {
			v := x*200/w + r.IntN(30)
			if (x/7+y/11)%5 == 0 {
				v = 250
			}
			img.Y[img.YOffset(x, y)] = uint8(v)
			img.Cb[img.COffset(x, y)] = uint8(y * 255 / h)
			img.Cr[img.COffset(x, y)] = uint8(x * 255 / w)
		}
	}
	return img
}

// The picture is the one golang.org/x/image makes, which the covers had.
func TestResizeIsCatmullRom(t *testing.T) {
	glass := image.NewNRGBA(image.Rect(5, 9, 305, 209))
	for y := 9; y < 209; y++ {
		for x := 5; x < 305; x++ {
			glass.Set(x, y, color.NRGBA{uint8(x), uint8(y), 90, uint8(x + y)})
		}
	}
	for _, c := range []struct {
		img  image.Image
		w, h int
	}{{busy(700, 700), 400, 400}, {busy(900, 600), 120, 80}, {busy(333, 777), 332, 775}, {glass, 150, 100}} {
		want := image.NewRGBA(image.Rect(0, 0, c.w, c.h))
		draw.CatmullRom.Scale(want, want.Bounds(), c.img, c.img.Bounds(), draw.Src, nil)
		got := resize(c.img, c.w, c.h)
		for i := range want.Pix {
			if d := int(want.Pix[i]) - int(got.Pix[i]); d < -1 || d > 1 {
				t.Fatalf("%v to %d×%d: byte %d is %d, want %d", c.img.Bounds(), c.w, c.h, i, got.Pix[i], want.Pix[i])
			}
		}
	}
}

func allocated(fn func()) uint64 {
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	fn()
	runtime.ReadMemStats(&b)
	return b.TotalAlloc - a.TotalAlloc
}

func TestScalingHoldsLittleBesideThePicture(t *testing.T) {
	big, small := busy(3000, 3000), busy(1500, 1500)
	const result = 4 * 1536 * 1536
	if n := allocated(func() { scaleDown(big, 1536) }); n > result+2<<20 {
		t.Errorf("3000 to 1536 takes %d MB beside the picture", (n-result)>>20)
	}
	if n := allocated(func() { scaleDown(small, 1536) }); n > 4*1500*1500+1<<20 {
		t.Errorf("a picture that is small enough takes %d MB", n>>20)
	}
}

func BenchmarkScale(b *testing.B) {
	big := busy(3000, 3000)
	b.Run("ours", func(b *testing.B) {
		for b.Loop() {
			scaleDown(big, 1536)
		}
	})
	b.Run("x/image", func(b *testing.B) {
		for b.Loop() {
			to := image.NewRGBA(image.Rect(0, 0, 1536, 1536))
			draw.CatmullRom.Scale(to, to.Bounds(), big, big.Bounds(), draw.Src, nil)
		}
	})
}
