package cache

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"image"
	"image/jpeg"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func writeJPEG(t *testing.T, path string, img image.Image) {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 80}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// heapPeak is the most memory in use while fn runs, beside what was before.
func heapPeak(fn func()) uint64 {
	runtime.GC()
	var before runtime.MemStats
	runtime.ReadMemStats(&before)
	var stop atomic.Bool
	var peak uint64
	var watch sync.WaitGroup
	watch.Go(func() {
		for !stop.Load() {
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			peak = max(peak, m.HeapInuse)
			time.Sleep(time.Millisecond)
		}
	})
	fn()
	stop.Store(true)
	watch.Wait()
	return peak - min(peak, before.HeapInuse)
}

func TestManyLargeCoversStayWithinTheirMemory(t *testing.T) {
	dir, th := t.TempDir(), NewThumbs(t.TempDir())
	writeJPEG(t, filepath.Join(dir, "0.jpg"), busy(3000, 3000))
	data, _ := os.ReadFile(filepath.Join(dir, "0.jpg"))
	paths := []string{filepath.Join(dir, "0.jpg")}
	for i := 1; i < 6; i++ {
		paths = append(paths, filepath.Join(dir, fmt.Sprintf("%d.jpg", i)))
		if err := os.WriteFile(paths[i], data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	peak := heapPeak(func() {
		var all sync.WaitGroup
		for _, path := range paths {
			all.Go(func() {
				if _, err := th.Load(path, 400); err != nil {
					t.Error(err)
				}
			})
			all.Go(func() { _, _ = th.Sample(path, 48) })
		}
		all.Wait()
	})
	if peak > 130<<20 {
		t.Errorf("six covers of 3000 pixels took %d MB", peak>>20)
	}
	if th.decodes.taken != 0 || len(th.decodes.running) != 0 || len(th.decodes.turns) != 0 {
		t.Errorf("left behind: %+v", &th.decodes)
	}
}

// One decode serves all who ask for a picture, whatever size they ask for,
// and the colors asked for later.
func TestAPictureIsDecodedOnceForAll(t *testing.T) {
	path, th := filepath.Join(t.TempDir(), "a.jpg"), NewThumbs(t.TempDir())
	writeJPEG(t, path, busy(1600, 1600))
	var b runtime.MemStats
	runtime.ReadMemStats(&b)
	// All wait for their turn, so none is served before the others ask.
	th.decodes.take(decodeBytes)
	sides := []int{600, 600, 600, 96, 800}
	got := make([]image.Image, len(sides))
	var all sync.WaitGroup
	for i, side := range sides {
		all.Go(func() { got[i], _ = th.Load(path, side) })
	}
	asked := func() int {
		th.decodes.mu.Lock()
		defer th.decodes.mu.Unlock()
		n := 0
		for _, one := range th.decodes.running {
			n += len(one.asks)
		}
		return n
	}
	for asked() < len(sides) {
		time.Sleep(time.Millisecond)
	}
	if n := len(th.decodes.running); n != 1 {
		t.Errorf("%d decodes", n)
	}
	th.decodes.done(decodeBytes)
	all.Wait()
	for i, side := range sides {
		if got[i] == nil || got[i].Bounds().Dx() != side {
			t.Fatalf("ask %d for %d got %v", i, side, got[i])
		}
	}
	if got[0] != got[1] || got[1] != got[2] {
		t.Error("the same size was made more than once")
	}
	if n := allocated(func() { _, _ = th.Sample(path, 48) }); n > 1<<20 {
		t.Errorf("the colors took %d MB, as the picture was decoded again", n>>20)
	}
}

func TestAPictureOfTooManyPixelsIsLeft(t *testing.T) {
	// A PNG that says it is 14000×14000: 2 MB of it would decode to 196 MB.
	head := binary.BigEndian.AppendUint32([]byte("IHDR"), 14000)
	head = append(binary.BigEndian.AppendUint32(head, 14000), 8, 0, 0, 0, 0)
	file := append([]byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x0d"), head...)
	file = binary.BigEndian.AppendUint32(file, crc32.ChecksumIEEE(head))
	path, th := filepath.Join(t.TempDir(), "a.png"), NewThumbs(t.TempDir())
	if err := os.WriteFile(path, file, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, load := range []func(string, int) (image.Image, error){th.Load, th.Sample} {
		if _, err := load(path, 48); err == nil || !strings.Contains(err.Error(), "too many") {
			t.Errorf("error %v", err)
		}
	}
}

func TestBrokenPicturesFailForAll(t *testing.T) {
	path, th := filepath.Join(t.TempDir(), "a.jpg"), NewThumbs(t.TempDir())
	writeJPEG(t, path, busy(400, 400))
	data, _ := os.ReadFile(path)
	_ = os.WriteFile(path, data[:len(data)/10], 0o644)
	var all sync.WaitGroup
	for range 8 {
		all.Go(func() {
			if _, err := th.Load(path, 100); err == nil {
				t.Error("no error")
			}
		})
	}
	all.Wait()
	if th.decodes.taken != 0 || len(th.decodes.running) != 0 {
		t.Errorf("left behind: %+v", &th.decodes)
	}
}

func TestDecodedSizeOfAJPEG(t *testing.T) {
	var b bytes.Buffer
	_ = jpeg.Encode(&b, busy(1000, 1000), nil)
	open := func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(b.Bytes())), nil }
	if n, err := decodedSize(open); err != nil || n != 1_500_000 {
		t.Errorf("baseline 4:2:0: %d, %v", n, err)
	}
	at := bytes.Index(b.Bytes(), []byte{0xff, 0xc0})
	b.Bytes()[at+1] = 0xc2
	if n, err := decodedSize(open); err != nil || n != 7_500_000 {
		t.Errorf("progressive 4:2:0: %d, %v", n, err)
	}
}
