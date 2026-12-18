package cache

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"
	"io/fs"
	"os"
	"runtime"
	"sync"
)

const (
	// maxPixels is the most pixels a picture may have. A file of 1 MB can
	// decode to hundreds.
	maxPixels = 50_000_000
	// decodeBytes is how much the pictures being decoded take at once, a
	// larger one alone: four covers of 3000 pixels.
	decodeBytes = 56 << 20
	// garbageBytes is how much decoded pictures leave before they are
	// collected. The collector alone waits until the memory in use doubled.
	garbageBytes = 48 << 20
)

// decodes decodes pictures for all who ask, within the memory they may take
// together. A picture asked for again while it is waited for or decoded is
// decoded once.
type decodes struct {
	mu      sync.Mutex
	running map[string]*decode // by the name of what is made of them
	taken   int64
	turns   []turn // the first come first
	garbage int64
}

type turn struct {
	bytes int64
	ready chan struct{}
}

// decode is one picture being decoded, for those who asked.
type decode struct {
	asks []*ask
}

type ask struct {
	size
	img  image.Image
	err  error
	done chan struct{}
}

// get is a version of the picture at path, made by what t keeps it in.
func (d *decodes) get(path, name string, z size, t *Thumbs) (image.Image, error) {
	a := &ask{size: z, done: make(chan struct{})}
	d.mu.Lock()
	if d.running == nil {
		d.running = map[string]*decode{}
	}
	one := d.running[name]
	first := one == nil
	if first {
		one = &decode{}
		d.running[name] = one
	}
	one.asks = append(one.asks, a)
	d.mu.Unlock()
	if first {
		d.run(one, path, name, t)
	}
	<-a.done
	return a.img, a.err
}

// next takes the asks for the picture so far, none and no more after the
// last.
func (d *decodes) next(one *decode, name string) map[size][]*ask {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(one.asks) == 0 {
		delete(d.running, name)
		return nil
	}
	asks := map[size][]*ask{}
	for _, a := range one.asks {
		asks[a.size] = append(asks[a.size], a)
	}
	one.asks = nil
	return asks
}

func (d *decodes) run(one *decode, path, name string, t *Thumbs) {
	answer := func(asks []*ask, img image.Image, err error) {
		for _, a := range asks {
			a.img, a.err = img, err
			close(a.done)
		}
	}
	fill := func(full image.Image) {
		colors := size{side: sampleSide, sample: true}
		sampled := exists(t.file(name, colors))
		for asks := d.next(one, name); asks != nil; asks = d.next(one, name) {
			if _, asked := asks[colors]; !sampled && !asked {
				asks[colors] = nil
			}
			sampled = true
			var all sync.WaitGroup
			for z, asks := range asks {
				all.Go(func() {
					img, err := t.make(full, name, z)
					answer(asks, img, err)
				})
			}
			all.Wait()
		}
	}
	err := d.decoded(path, t, fill)
	if errors.Is(err, fs.ErrNotExist) && web(path) {
		// The cache was cleared since it was found there.
		err = d.decoded(path, t, fill)
	}
	if err != nil {
		for asks := d.next(one, name); asks != nil; asks = d.next(one, name) {
			for _, asks := range asks {
				answer(asks, nil, err)
			}
		}
	}
}

func exists(file string) bool { _, err := os.Stat(file); return err == nil }

// decoded calls use with the picture at path, once there is memory for it.
func (d *decodes) decoded(path string, t *Thumbs, use func(image.Image)) (err error) {
	var taken int64
	defer func() {
		if taken > 0 {
			d.done(taken)
		}
	}()
	defer caught(&err)
	file, data, err := t.find(path)
	if err != nil {
		return err
	}
	open := func() (io.ReadCloser, error) {
		if file == "" {
			return io.NopCloser(bytes.NewReader(data)), nil
		}
		return os.Open(file)
	}
	n, err := decodedSize(open)
	if err != nil {
		return err
	}
	d.take(n)
	taken = n
	r, err := open()
	if err != nil {
		return err
	}
	full, _, err := image.Decode(bufio.NewReaderSize(r, 64<<10))
	r.Close()
	if err != nil {
		return err
	}
	use(full)
	return nil
}

// caught turns a panic into an error: what a broken picture does to a decoder
// must not end the app, or leave those who ask waiting.
func caught(err *error) {
	if r := recover(); r != nil {
		*err = fmt.Errorf("image: %v", r)
	}
}

// take waits until n more bytes may be used.
func (d *decodes) take(n int64) {
	d.mu.Lock()
	if len(d.turns) == 0 && (d.taken == 0 || d.taken+n <= decodeBytes) {
		d.taken += n
		d.mu.Unlock()
		return
	}
	w := turn{n, make(chan struct{})}
	d.turns = append(d.turns, w)
	d.mu.Unlock()
	<-w.ready
}

// done gives n bytes back, and lets go on those they suffice for.
func (d *decodes) done(n int64) {
	d.mu.Lock()
	d.garbage += n
	collect := d.garbage >= garbageBytes
	if collect {
		d.garbage = 0
	}
	d.mu.Unlock()
	if collect {
		runtime.GC()
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.taken -= n
	for len(d.turns) > 0 && (d.taken == 0 || d.taken+d.turns[0].bytes <= decodeBytes) {
		d.taken += d.turns[0].bytes
		close(d.turns[0].ready)
		d.turns = d.turns[1:]
	}
}

// decodedSize is how many bytes decoding a picture takes, or an error for one
// that takes too many.
func decodedSize(open func() (io.ReadCloser, error)) (int64, error) {
	r, err := open()
	if err != nil {
		return 0, err
	}
	c, format, err := image.DecodeConfig(bufio.NewReader(r))
	r.Close()
	if err != nil {
		return 0, err
	}
	pixels := int64(c.Width) * int64(c.Height)
	if pixels <= 0 || pixels > maxPixels {
		return 0, fmt.Errorf("image: %d×%d pixels are too many", c.Width, c.Height)
	}
	if format == "jpeg" {
		if r, err := open(); err == nil {
			defer r.Close()
			if n := jpegBytes(bufio.NewReader(r), pixels); n > 0 {
				return n, nil
			}
		}
	}
	switch c.ColorModel {
	case color.GrayModel, color.AlphaModel:
		return pixels, nil
	case color.YCbCrModel, color.Gray16Model:
		return 2 * pixels, nil
	case color.RGBA64Model, color.NRGBA64Model:
		return 8 * pixels, nil
	}
	if _, ok := c.ColorModel.(color.Palette); ok {
		return pixels, nil
	}
	return 4 * pixels, nil
}

// jpegBytes is how many bytes a JPEG of so many pixels decodes to, 0 if its
// frame isn't found. A progressive one takes 4 more for each of its samples,
// as it comes in passes.
func jpegBytes(r *bufio.Reader, pixels int64) int64 {
	if _, err := r.Discard(2); err != nil {
		return 0
	}
	for {
		b, err := r.ReadByte()
		if err != nil {
			return 0
		}
		if b != 0xff {
			continue
		}
		for b == 0xff {
			if b, err = r.ReadByte(); err != nil {
				return 0
			}
		}
		if b == 0 || b == 1 || b >= 0xd0 && b <= 0xd8 {
			continue
		}
		var size [2]byte
		if _, err := io.ReadFull(r, size[:]); err != nil {
			return 0
		}
		n := int(size[0])<<8 + int(size[1]) - 2
		// The frame: its precision, height, width, and the sampling of its parts.
		if b >= 0xc0 && b <= 0xcf && b != 0xc4 && b != 0xc8 && b != 0xcc {
			frame := make([]byte, max(n, 0))
			if _, err := io.ReadFull(r, frame); err != nil || n < 6 || n < 6+3*int(frame[5]) {
				return 0
			}
			var most, sum int64
			for i := range int(frame[5]) {
				hv := frame[7+3*i]
				area := int64(hv>>4) * int64(hv&15)
				most, sum = max(most, area), sum+area
			}
			if most == 0 {
				return 0
			}
			samples := pixels * sum / most
			if b == 0xc2 {
				return 5 * samples
			}
			return samples
		}
		if _, err := r.Discard(max(n, 0)); err != nil {
			return 0
		}
	}
}
