package player

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io/fs"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

func TestVolumeCurve(t *testing.T) {
	volume := func(slider float64) float64 { return loudness{slider: slider, fade: 1}.volume() }
	if volume(0) != 0 || volume(-1) != 0 {
		t.Error("the bottom of the slider is not silent")
	}
	if got := volume(1); math.Abs(got-100) > 1e-9 {
		t.Errorf("the top of the slider is %v, want 100", got)
	}
	last := -1.0
	for i := range 101 {
		v := volume(float64(i) / 100)
		if v <= last {
			t.Fatalf("volume falls at %d%%: %v after %v", i, v, last)
		}
		last = v
	}
}

func TestFadeAndPreampScaleTheAmplitude(t *testing.T) {
	amplitude := func(l loudness) float64 { return math.Pow(l.volume()/100, 3) }
	full := amplitude(loudness{slider: 0.6, fade: 1})
	if got := amplitude(loudness{slider: 0.6, fade: 0.25}); math.Abs(got/full-0.25) > 1e-9 {
		t.Errorf("a quarter of the fade plays at %v of the amplitude", got/full)
	}
	if got := amplitude(loudness{slider: 0.6, fade: 1, preamp: -6}); math.Abs(got/full-0.501) > 1e-3 {
		t.Errorf("-6 dB plays at %v of the amplitude", got/full)
	}
}

// wave writes a WAV file of 16-bit samples from at, which gets the time of
// each in seconds.
func wave(t *testing.T, length time.Duration, at func(s float64) float64) string {
	t.Helper()
	const rate = 44100
	samples := make([]int16, int(length.Seconds()*rate))
	for i := range samples {
		samples[i] = int16(at(float64(i)/rate) * math.MaxInt16)
	}
	return writeWAV(t, 1, rate, samples)
}

func writeWAV(t *testing.T, channels, rate int, samples []int16) string {
	t.Helper()
	size := uint32(2 * len(samples))
	var b bytes.Buffer
	b.WriteString("RIFF")
	binary.Write(&b, binary.LittleEndian, 36+size)
	b.WriteString("WAVEfmt ")
	binary.Write(&b, binary.LittleEndian, struct {
		Size               uint32
		Format, Channels   uint16
		Rate, BytesPerSec  uint32
		BlockAlign, SmpBit uint16
	}{16, 1, uint16(channels), uint32(rate), uint32(2 * channels * rate), uint16(2 * channels), 16})
	b.WriteString("data")
	binary.Write(&b, binary.LittleEndian, size)
	binary.Write(&b, binary.LittleEndian, samples)
	path := filepath.Join(t.TempDir(), "wave.wav")
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func silence(t *testing.T, length time.Duration) string {
	t.Helper()
	return wave(t, length, func(float64) float64 { return 0 })
}

// startMuted starts a player that cannot be heard, and skips the test where
// there is no libmpv or no audio device.
func startMuted(t *testing.T) (*Player, chan Event) { t.Helper(); return startMutedAt(t, time.Now) }
func startMutedAt(t *testing.T, now func() time.Time) (*Player, chan Event) {
	t.Helper()
	if _, err := openLibrary(); err != nil {
		if os.Getenv("YPM_TEST_BUNDLED_MPV") == "1" {
			t.Fatal(err)
		}
		t.Skip("no libmpv here")
	}
	t.Setenv(muteEnv, "1")
	events := make(chan Event, 1000)
	p := newPlayer(func(e Event) { events <- e }, now)
	p.Start()
	t.Cleanup(p.Close)
	return p, events
}

func waitFor(t *testing.T, events chan Event, what string, ok func(Event) bool) Event {
	t.Helper()
	timeout := time.After(5 * time.Second)
	for {
		select {
		case e := <-events:
			if e.Kind == EventFailed && !ok(e) {
				if errors.Is(e.Err, errAudible) || os.Getenv("YPM_TEST_BUNDLED_MPV") == "1" {
					t.Fatal(e.Err)
				}
				t.Skipf("cannot play here: %v", e.Err)
			}
			if ok(e) {
				return e
			}
		case <-timeout:
			t.Fatalf("no %s", what)
		}
	}
}

func TestPlaySeekAndEnd(t *testing.T) {
	p, events := startMuted(t)
	p.SetVolume(1) // must stay silent all the same
	p.Load(File{ID: 7, Path: silence(t, 20*time.Second)}, 0, false)
	waitFor(t, events, "duration", func(e Event) bool {
		return e.Kind == EventDuration && e.ID == 7 && e.Time == 20*time.Second
	})
	p.Seek(19 * time.Second)
	waitFor(t, events, "position after the seek", func(e Event) bool {
		return e.Kind == EventPosition && e.Time >= 19*time.Second
	})
	checked := make(chan error, 1)
	p.do(func(m *mpv) { checked <- verifySilence(m) })
	if err := <-checked; err != nil {
		t.Error(err)
	}
	waitFor(t, events, "end", func(e Event) bool { return e.Kind == EventEnded && e.ID == 7 })
}

// Nothing the interface sets makes a muted player heard.
func TestStaysSilent(t *testing.T) {
	p, events := startMuted(t)
	p.SetVolume(1)
	p.SetEqualizer(model.Gains{12, 12, 12, 12, 12, 12, 12, 12, 12, 12})
	p.Load(File{ID: 3, Path: silence(t, 5*time.Second)}, 0, false)
	waitFor(t, events, "duration", func(e Event) bool { return e.Kind == EventDuration && e.ID == 3 })
	p.SetVolume(0.8)
	p.SetEqualizer(model.Gains{})
	checked := make(chan error, 1)
	p.do(func(m *mpv) { checked <- verifySilence(m) })
	if err := <-checked; err != nil {
		t.Error(err)
	}
}

// A player that cannot be muted does not start, and leaves no libmpv behind.
func TestUnmutablePlayerEndsLibmpv(t *testing.T) {
	if _, err := openLibrary(); err != nil {
		t.Skip("no libmpv here")
	}
	ended := make(chan bool, 1)
	defer func(was func(*mpv) error) { mute = was }(mute)
	mute = func(m *mpv) error {
		terminate := m.terminate
		m.terminate = func(h unsafe.Pointer) { ended <- true; terminate(h) }
		return errors.New("cannot mute")
	}
	t.Setenv(muteEnv, "1")
	p := New(func(Event) {})
	p.Start()
	defer p.Close()
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Error("libmpv was left running")
	}
}

func TestLoadFailure(t *testing.T) {
	p, events := startMuted(t)
	p.Load(File{ID: 3, Path: filepath.Join(t.TempDir(), "gone.mp3")}, 0, false)
	waitFor(t, events, "failure", func(e Event) bool { return e.Kind == EventFailed && e.ID == 3 && errors.Is(e.Err, fs.ErrNotExist) })
}

func isPosition(id uint64, from time.Duration) func(Event) bool {
	return func(e Event) bool { return e.Kind == EventPosition && e.ID == id && e.Time >= from }
}

func TestSeekWhileLoading(t *testing.T) {
	p, events := startMuted(t)
	p.Load(File{ID: 1, Path: silence(t, time.Minute)}, 0, false)
	p.Seek(10 * time.Second)
	p.Seek(40 * time.Second)
	first := waitFor(t, events, "position", isPosition(1, 0))
	if (first.Time - 40*time.Second).Abs() > time.Second {
		t.Errorf("starts at %v, want 40s", first.Time)
	}
}

func TestLoadPausedPartWay(t *testing.T) {
	p, events := startMuted(t)
	p.Load(File{ID: 1, Path: silence(t, time.Minute)}, 30*time.Second, true)
	at := waitFor(t, events, "position", isPosition(1, 0)).Time
	if (at - 30*time.Second).Abs() > time.Second {
		t.Errorf("waits at %v, want 30s", at)
	}
	time.Sleep(300 * time.Millisecond)
	for len(events) > 0 {
		if e := <-events; e.Kind == EventPosition && e.Time > at+50*time.Millisecond {
			t.Fatalf("moves on to %v while paused", e.Time)
		}
	}
	p.SetPaused(false)
	waitFor(t, events, "position after the pause", isPosition(1, at+300*time.Millisecond))
}

func TestQueuedFileFollows(t *testing.T) {
	p, events := startMuted(t)
	file := silence(t, 2*time.Second)
	p.Load(File{ID: 1, Path: file}, time.Second, false)
	p.Queue(File{ID: 2, Path: file, Gain: GainTrack})
	var kinds []EventKind
	waitFor(t, events, "the queued file", func(e Event) bool {
		kinds = append(kinds, e.Kind)
		return e.Kind == EventAdvanced && e.ID == 2
	})
	for _, k := range kinds {
		if k == EventEnded {
			t.Error("the first file ended on its own")
		}
	}
	waitFor(t, events, "duration of the second", func(e Event) bool { return e.Kind == EventDuration && e.ID == 2 })
	waitFor(t, events, "position of the second", isPosition(2, 500*time.Millisecond))
}

func TestUnqueuedFileDoesNotFollow(t *testing.T) {
	p, events := startMuted(t)
	file := silence(t, 2*time.Second)
	p.Load(File{ID: 1, Path: file}, time.Second, false)
	p.Queue(File{ID: 2, Path: file})
	p.Unqueue()
	waitFor(t, events, "end", func(e Event) bool {
		if e.ID == 2 {
			t.Errorf("the file taken back plays: %+v", e)
		}
		return e.Kind == EventEnded && e.ID == 1
	})
}

func TestGainOfAFileEndsWithIt(t *testing.T) {
	p, events := startMuted(t)
	file := silence(t, 2*time.Second)
	gain := func() string {
		got := make(chan string)
		p.do(func(m *mpv) { got <- property(m, "replaygain") })
		return <-got
	}
	p.Load(File{ID: 1, Path: file, Gain: GainAlbum}, time.Second, false)
	p.Queue(File{ID: 2, Path: file, Gain: GainTrack})
	waitFor(t, events, "the first file", isPosition(1, 0))
	if g := gain(); g != "album" {
		t.Errorf("the first file plays with %q", g)
	}
	p.SetGain(GainOff)
	if g := gain(); g != "no" {
		t.Errorf("%q after it was turned off", g)
	}
	waitFor(t, events, "the second file", isPosition(2, 0))
	if g := gain(); g != "track" {
		t.Errorf("the second file plays with %q", g)
	}
}

// property reads a property as text, which the player has no need for.
func property(m *mpv, name string) string {
	text := new(*byte)
	if m.getProperty(m.handle, name, 1, unsafe.Pointer(text)) < 0 {
		return ""
	}
	return goString(*text)
}

func TestStreamHeadersStayWhole(t *testing.T) {
	f := File{Gain: GainOff, Headers: map[string]string{"User-Agent": "A, b=c", "Referer": "https://x.test/?a=1,2"}}
	got := f.options()
	want := []string{"replaygain=no", "http-header-fields-append=%30%Referer: https://x.test/?a=1,2", "user-agent=%6%A, b=c"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestStreamsSendTheirHeaders(t *testing.T) {
	p, events := startMuted(t)
	file := silence(t, 3*time.Second)
	got := make(chan http.Header, 4)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case got <- r.Header.Clone():
		default:
		}
		if r.Header.Get("X-Token") != "a,b=c" {
			http.Error(w, "no", http.StatusForbidden)
			return
		}
		http.ServeFile(w, r, file)
	}))
	defer srv.Close()
	p.Load(File{ID: 9, Path: srv.URL + "/song.wav", Headers: map[string]string{"X-Token": "a,b=c", "User-Agent": "YPM test"}}, 0, false)
	waitFor(t, events, "duration", func(e Event) bool { return e.Kind == EventDuration && e.ID == 9 })
	h := <-got
	if h.Get("User-Agent") != "YPM test" {
		t.Errorf("user agent %q", h.Get("User-Agent"))
	}
}

func TestStreamsGoThroughTheProxy(t *testing.T) {
	asked := make(chan string, 4)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case asked <- r.URL.String():
		default:
		}
		http.Error(w, "no", http.StatusNotFound)
	}))
	defer srv.Close()
	defer func(was func(*http.Request) (*url.URL, error)) { proxyOf = was }(proxyOf)
	proxyOf = func(r *http.Request) (*url.URL, error) {
		if r.URL.Hostname() == "near.invalid" {
			return nil, nil
		}
		return url.Parse(srv.URL)
	}
	if o := (File{Gain: GainOff, Path: "http://near.invalid/a"}).options(); len(o) != 1 {
		t.Errorf("a direct host has %q", o)
	}
	p, events := startMuted(t)
	p.Load(File{ID: 1, Path: "http://far.invalid/song.mp3"}, 0, false)
	waitFor(t, events, "failure", func(e Event) bool { return e.Kind == EventFailed && e.ID == 1 })
	select {
	case got := <-asked:
		// Some builds of ffmpeg write the default port out.
		if got = strings.Replace(got, "far.invalid:80/", "far.invalid/", 1); got != "http://far.invalid/song.mp3" {
			t.Errorf("the proxy was asked for %q", got)
		}
	default:
		t.Error("the proxy was not asked")
	}
}

// mpv must not fall back to OpenAL on Windows: when another app holds the
// audio device exclusively, OpenAL crashes the process.
func TestWindowsAudioStaysOnWASAPI(t *testing.T) {
	ao := func(goos string) string {
		for _, o := range mpvOptions(goos) {
			if o[0] == "ao" {
				return o[1]
			}
		}
		return ""
	}
	if got := ao("windows"); got != "wasapi" {
		t.Errorf("Windows plays through %q, want wasapi", got)
	}
	for _, goos := range []string{"darwin", "linux"} {
		if got := ao(goos); got != "" {
			t.Errorf("%s is limited to audio driver %q", goos, got)
		}
	}
}

func TestCloseBeforeStartDoesNotLaunchThePlayer(t *testing.T) {
	p := New(func(Event) { t.Error("unexpected playback event") })
	p.SetVolume(.5)
	p.Close()
	select {
	case <-p.stopped:
	default:
		t.Fatal("an unstarted player did not stop")
	}
	p.Start() // A late ready callback must not reopen the player.
}
