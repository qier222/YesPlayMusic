// Package cache keeps on disk what takes long to make or to fetch again.
package cache

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "image/gif" // covers come in these formats too

	_ "golang.org/x/image/bmp"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// Thumbs makes small versions of pictures. Decoding a cover of 3000 pixels
// takes a tenth of a second and more, so each is kept once made.
// Pictures on the web are downloaded once, and kept as they came. Its methods
// may be called from any goroutine.
type Thumbs struct {
	mu          sync.RWMutex
	dir, images string
	Client      *http.Client
	// Grew is called after a picture is written, for what trims the cache.
	Grew func()

	decodes decodes
	heldMu  sync.Mutex
	held    map[string]int // pictures shown or being read, by path
	holds   uint64         // counts those that were not held before
}

// NewThumbs returns the thumbnails kept in cacheDir.
func NewThumbs(cacheDir string) *Thumbs {
	return &Thumbs{dir: filepath.Join(cacheDir, "thumbs"), images: filepath.Join(cacheDir, "images")}
}

func (t *Thumbs) thumbDir() string { t.mu.RLock(); defer t.mu.RUnlock(); return t.dir }
func (t *Thumbs) imageDir() string { t.mu.RLock(); defer t.mu.RUnlock(); return t.images }

// SetDir moves the thumbnails and pictures to cacheDir, leaving what they
// kept behind.
func (t *Thumbs) SetDir(cacheDir string) {
	t.mu.Lock()
	t.dir, t.images = filepath.Join(cacheDir, "thumbs"), filepath.Join(cacheDir, "images")
	t.mu.Unlock()
}

func web(path string) bool {
	return strings.HasPrefix(path, "https://") || strings.HasPrefix(path, "http://")
}

// maxImage is the most bytes a picture on the web may have.
const maxImage = 20 << 20

// imageFile is where the picture at a web address is kept, "" if it is not.
func (t *Thumbs) imageFile(url string) string {
	dir := t.imageDir()
	if dir == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(url))
	return filepath.Join(dir, hex.EncodeToString(sum[:16]))
}

// find is the picture at path, a file or a web address: the file that holds
// it, else its bytes.
func (t *Thumbs) find(path string) (file string, data []byte, err error) {
	if !web(path) {
		return path, nil, nil
	}
	file = t.imageFile(path)
	if file != "" {
		if info, err := os.Stat(file); err == nil {
			touch(file, info.ModTime())
			return file, nil, nil
		}
	}
	data, err = t.fetch(path, file)
	return "", data, err
}

// touch marks a file as used, which keeps it from being trimmed for longer.
func touch(file string, used time.Time) {
	if now := time.Now(); now.Sub(used) > time.Hour {
		_ = os.Chtimes(file, now, now)
	}
}

// fetch is the bytes of the picture at a web address, also kept in file.
func (t *Thumbs) fetch(path, file string) ([]byte, error) {
	client := t.Client
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	req, err := http.NewRequest(http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("image: HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxImage+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxImage {
		return nil, errors.New("image: too large")
	}
	if file != "" {
		// Without the file the picture still shows.
		_ = t.write(file, func(w io.Writer) error { _, err := w.Write(data); return err })
	}
	return data, nil
}

// thumbName starts the names of the files made of the picture at path, which
// for a file follow its changes.
func thumbName(path string) (string, error) {
	var sum [32]byte
	if web(path) {
		sum = sha256.Sum256([]byte(path))
	} else {
		info, err := os.Stat(path)
		if err != nil {
			return "", err
		}
		sum = sha256.Sum256(fmt.Appendf(nil, "%s\n%d\n%d", path, info.ModTime().UnixNano(), info.Size()))
	}
	return hex.EncodeToString(sum[:16]), nil
}

// Load returns the picture in the file at path scaled down so that its
// shorter side is side pixels. A smaller one keeps its size.
func (t *Thumbs) Load(path string, side int) (image.Image, error) {
	return t.get(model.ImageAt(path, side), size{side: side})
}

// sampleSide is the side of the sample that is made of every picture decoded,
// so that its colors, asked for apart, don't take decoding it again.
const sampleSide = 48

// Sample keeps Flutter's sampling for colors. Larger samples are displayed
// as backgrounds, so filter them before display.
func (t *Thumbs) Sample(path string, side int) (image.Image, error) {
	if side > sampleSide {
		return t.get(model.ImageAt(path, side), size{side: side, sample: true})
	}
	return t.get(t.sampled(path, side), size{side: side, sample: true})
}

// sampled is the size of the picture at path to sample: one that is here
// already, else the smallest that is enough.
func (t *Thumbs) sampled(path string, side int) string {
	set, known := model.SizesOf(path)
	if !known {
		return path
	}
	for _, url := range []string{set.Small, set.Medium, set.Large, path} {
		if file := t.imageFile(url); url != "" && file != "" {
			if _, err := os.Stat(file); err == nil {
				return url
			}
		}
	}
	return model.ImageAt(path, side)
}

// size is a version of a picture.
type size struct {
	side   int
	sample bool
}

// file is where a version is kept. A sample is kept as it is, for its colors.
func (t *Thumbs) file(name string, z size) string {
	if z.sample && z.side > sampleSide {
		// Do not reuse point-sampled backdrop PNGs from earlier versions.
		return filepath.Join(t.thumbDir(), fmt.Sprintf("%s-filtered-v2-%d.png", name, z.side))
	}
	if z.sample {
		return filepath.Join(t.thumbDir(), fmt.Sprintf("%s-s%d.png", name, z.side))
	}
	return filepath.Join(t.thumbDir(), fmt.Sprintf("%s-%d.jpg", name, z.side))
}

func (t *Thumbs) get(path string, z size) (image.Image, error) {
	defer t.Hold(path)()
	name, err := thumbName(path)
	if err != nil {
		return nil, err
	}
	if img := t.kept(t.file(name, z)); img != nil {
		return img, nil
	}
	return t.decodes.get(path, name, z, t)
}

// kept is the picture in a file of this cache, nil without one.
func (t *Thumbs) kept(file string) image.Image {
	f, err := os.Open(file)
	if err != nil {
		return nil
	}
	defer f.Close()
	img, _, err := image.Decode(bufio.NewReader(f))
	if err != nil {
		return nil
	}
	if info, err := f.Stat(); err == nil {
		touch(file, info.ModTime())
	}
	return img
}

// make makes a version of a decoded picture and keeps it.
func (t *Thumbs) make(full image.Image, name string, z size) (img image.Image, err error) {
	defer caught(&err)
	if z.sample {
		var to *image.RGBA
		if z.side > sampleSide {
			// Bound the cost of Catmull-Rom on large originals. Keep four samples
			// per axis per output pixel before the final anti-aliased reduction.
			if n := 4 * z.side; min(full.Bounds().Dx(), full.Bounds().Dy()) > n {
				stage := image.NewRGBA(image.Rect(0, 0, n, n))
				draw.ApproxBiLinear.Scale(stage, stage.Bounds(), full, full.Bounds(), draw.Src, nil)
				full = stage
			}
			to = resize(full, z.side, z.side)
		} else {
			to = image.NewRGBA(image.Rect(0, 0, z.side, z.side))
			draw.ApproxBiLinear.Scale(to, to.Bounds(), full, full.Bounds(), draw.Src, nil)
		}
		_ = t.write(t.file(name, z), func(w io.Writer) error { return png.Encode(w, to) })
		return to, nil
	}
	img = scaleDown(full, z.side)
	// Without the file the picture still shows, and is made again next time.
	_ = t.write(t.file(name, z), func(w io.Writer) error { return jpeg.Encode(w, img, &jpeg.Options{Quality: 92}) })
	return img, nil
}

// write writes a file in one step, so that a reader never finds half of it.
func (t *Thumbs) write(file string, fill func(io.Writer) error) error {
	dir := filepath.Dir(file)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	err = fill(tmp)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), file)
	}
	if err == nil && t.Grew != nil {
		t.Grew()
	}
	return err
}

// Keep fetches a picture on the web ahead of its showing.
func (t *Thumbs) Keep(url string) error {
	if !web(url) {
		return nil
	}
	defer t.Hold(url)()
	_, _, err := t.find(url)
	return err
}
