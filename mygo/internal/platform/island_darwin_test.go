package platform

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ebitengine/purego"
)

// AppKit wants the main thread, which the tests hand functions to run.
var onMain = make(chan func())

func init() { runtime.LockOSThread() }

func TestMain(m *testing.M) {
	code := make(chan int)
	go func() { code <- m.Run() }()
	for {
		select {
		case fn := <-onMain:
			fn()
		case c := <-code:
			if islandDir != "" {
				_ = os.RemoveAll(islandDir)
			}
			os.Exit(c)
		}
	}
}

func mainThread(fn func()) {
	done := make(chan struct{})
	onMain <- func() { defer close(done); fn() }
	<-done
}

// testIsland is an island that shows on no screen and watches no mouse.
type testIsland struct {
	*Island
	snapshot func(notch float64, expanded int32, path string) int32
	press    func(button string, seconds float64)
	panel    func() int32 // 0 for none, 1 for a hidden one
	released func() int32
}

var islandDir string // where it is built

var buildIsland = sync.OnceValues(func() (string, error) {
	dir, err := os.MkdirTemp("", "island")
	if err != nil {
		return "", err
	}
	islandDir = dir
	out := filepath.Join(dir, "island.dylib")
	cmd := exec.Command("../../scripts/island.sh", "--testing", out)
	arch := runtime.GOARCH
	if arch == "amd64" {
		arch = "x86_64"
	}
	cmd.Env = append(os.Environ(), "ARCHS="+arch)
	if text, err := cmd.CombinedOutput(); err != nil {
		return "", &os.PathError{Op: "build", Path: string(text), Err: err}
	}
	return out, nil
})

func openTestIsland(t *testing.T, o IslandOptions) *testIsland {
	t.Helper()
	if testing.Short() {
		t.Skip("builds Swift")
	}
	if err := exec.Command("xcrun", "--find", "swiftc").Run(); err != nil {
		t.Skip("no Swift compiler here")
	}
	lib, err := buildIsland()
	if err != nil {
		t.Fatal(err)
	}
	o.offscreen, o.library = true, lib
	if o.Command == nil {
		o.Command = func(IslandCommand, time.Duration) {}
	}
	i := &testIsland{}
	mainThread(func() { i.Island, err = OpenIsland(o) })
	if err != nil {
		t.Fatal(err)
	}
	purego.RegisterLibFunc(&i.snapshot, i.lib, "ypm_island_test_snapshot")
	purego.RegisterLibFunc(&i.press, i.lib, "ypm_island_test_press")
	purego.RegisterLibFunc(&i.panel, i.lib, "ypm_island_test_panel")
	purego.RegisterLibFunc(&i.released, i.lib, "ypm_island_test_released")
	t.Cleanup(func() { mainThread(i.Close) })
	return i
}

func (i *testIsland) draw(t *testing.T, name string, notch float64, expanded bool) image.Image {
	t.Helper()
	path := filepath.Join(t.ArtifactDir(), name+".png")
	ok := int32(0)
	mainThread(func() { ok = i.snapshot(notch, cBool(expanded), path) })
	if ok == 0 {
		t.Fatalf("%s was not drawn", name)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// solid is a cover of one color.
func solid(c color.Color) []byte {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for i := range 64 * 64 {
		img.Set(i%64, i/64, c)
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

// covered counts the pixels that match.
func covered(img image.Image, match func(r, g, b, a uint32) bool) int {
	n := 0
	for y := range img.Bounds().Dy() {
		for x := range img.Bounds().Dx() {
			if match(img.At(x, y).RGBA()) {
				n++
			}
		}
	}
	return n
}

func opaque(_, _, _, a uint32) bool { return a > 0xf000 }
func reddish(r, g, b, a uint32) bool {
	return a > 0xf000 && r > 0xa000 && g < 0x6000 && b < 0x6000
}

func TestIslandShowsTheSong(t *testing.T) {
	i := openTestIsland(t, IslandOptions{Levels: func() ([6]float64, bool) {
		return [6]float64{0.9, 0.6, 0.3, 0.5, 0.8, 0.4}, true
	}})
	song := IslandSong{Title: "晴天", Artist: "周杰伦", Duration: 4 * time.Minute, Position: time.Minute, Playing: true}
	mainThread(func() { i.SetEnabled(true); i.SetArt(solid(color.RGBA{0xe0, 0x20, 0x20, 0xff})); i.Update(song) })

	closed := i.draw(t, "collapsed", 200, false)
	open := i.draw(t, "expanded", 200, true)
	if a, b := covered(closed, opaque), covered(open, opaque); a == 0 || b < 4*a {
		t.Errorf("it covers %d pixels collapsed and %d expanded", a, b)
	}
	if a, b := covered(closed, reddish), covered(open, reddish); a < 500 || b < 4*a {
		t.Errorf("the cover has %d pixels collapsed and %d expanded", a, b)
	}

	mainThread(func() { i.SetArt(nil) })
	if n := covered(i.draw(t, "no cover", 200, true), reddish); n != 0 {
		t.Errorf("%d pixels of a cover taken away are left", n)
	}

	long := song
	long.Title, long.Artist = strings.Repeat("一首名字很长的歌 ", 12), strings.Repeat("Some Artist, ", 12)
	mainThread(func() { i.Update(long) })
	if a, b := covered(open, opaque), covered(i.draw(t, "long title", 200, true), opaque); math.Abs(float64(a-b)) > 0.01*float64(a) {
		t.Errorf("a long title changes its size from %d to %d pixels", a, b)
	}

	mainThread(func() { i.Update(IslandSong{}) })
	if n := covered(i.draw(t, "nothing playing", 200, false), opaque); n != 0 {
		t.Errorf("it covers %d pixels with nothing to show", n)
	}
}

func TestIslandPausedOpensWithPlay(t *testing.T) {
	i := openTestIsland(t, IslandOptions{})
	song := IslandSong{Title: "A", Duration: time.Minute, Playing: true}
	mainThread(func() { i.SetEnabled(true); i.Update(song) })
	playing := i.draw(t, "playing", 0, true)
	song.Playing = false
	mainThread(func() { i.Update(song) })
	paused := i.draw(t, "paused", 0, true)
	if bytes.Equal(playing.(*image.NRGBA).Pix, paused.(*image.NRGBA).Pix) {
		t.Error("playing and paused look the same")
	}
}

func TestIslandCommands(t *testing.T) {
	type sent struct {
		cmd IslandCommand
		to  time.Duration
	}
	var got []sent
	i := openTestIsland(t, IslandOptions{Command: func(c IslandCommand, to time.Duration) { got = append(got, sent{c, to}) }})
	mainThread(func() {
		i.SetEnabled(true)
		i.Update(IslandSong{Title: "A", Artist: "B", Duration: 100 * time.Second})
	})
	mainThread(func() {
		for _, b := range []string{"toggle", "next", "previous", "progress", "title", "no such"} {
			i.press(b, 50)
		}
	})
	want := []IslandCommand{IslandToggle, IslandNext, IslandPrevious, IslandSeek, IslandOpen}
	var cmds []IslandCommand
	for _, s := range got {
		cmds = append(cmds, s.cmd)
		if want := 50 * time.Second; s.cmd == IslandSeek && s.to != want {
			t.Errorf("seeks to %v, want %v", s.to, want)
		}
	}
	if !slices.Equal(cmds, want) {
		t.Errorf("asked %v, want %v", got, want)
	}
	mainThread(func() { i.Close(); i.press("next", 0) })
	if len(got) != len(want) {
		t.Error("it asks on after it was closed")
	}
}

func TestIslandComesAndGoes(t *testing.T) {
	i := openTestIsland(t, IslandOptions{})
	check := func(what string, want int32) {
		t.Helper()
		mainThread(func() {
			if got := i.panel(); got != want {
				t.Errorf("%s: the panel is %d, want %d", what, got, want)
			}
		})
	}
	check("at first", 0)
	mainThread(func() { i.released() })
	for range 20 {
		mainThread(func() { i.SetEnabled(true); i.SetEnabled(true) })
		check("turned on", 1)
		mainThread(func() { i.released(); i.SetEnabled(false) })
		check("turned off", 0)
	}
	mainThread(func() { i.SetEnabled(true); i.Close() })
	check("closed", 0)
	if _, err := OpenIsland(IslandOptions{library: "/nowhere.dylib"}); err == nil {
		t.Error("opened a library that is not there")
	}
	// One can be opened again, and only one.
	mainThread(func() {
		o := IslandOptions{offscreen: true, library: must(buildIsland()), Command: func(IslandCommand, time.Duration) {}}
		if again, err := OpenIsland(o); err != nil {
			t.Error(err)
		} else if _, err := OpenIsland(o); err == nil {
			t.Error("opened a second island")
		} else {
			again.Close()
		}
	})
}

func must(s string, _ error) string { return s }

func TestIslandWithoutItsLibrary(t *testing.T) {
	t.Chdir(t.TempDir())
	if i, err := OpenIsland(IslandOptions{}); i != nil || err == nil || !strings.Contains(err.Error(), islandLibrary) {
		t.Errorf("OpenIsland gave %v, %v", i, err)
	}
}

func TestIslandDisplayPolicy(t *testing.T) {
	i := openTestIsland(t, IslandOptions{})
	var selected func(int32, int32) int32
	purego.RegisterLibFunc(&selected, i.lib, "ypm_island_test_screen")
	mainThread(func() {
		for _, c := range []struct {
			primary            bool
			count, notch, want int32
		}{
			{false, 2, 1, 1}, {true, 2, 1, 0}, {true, 2, 0, 0}, {false, 1, -1, 0}, {false, 0, -1, -1}, {false, 2, 1, 1},
		} {
			i.SetPrimaryDisplay(c.primary)
			if got := selected(c.count, c.notch); got != c.want {
				t.Errorf("select %+v: got %d", c, got)
			}
		}
	})
}
