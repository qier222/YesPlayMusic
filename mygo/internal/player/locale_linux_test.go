package player

import (
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/ebitengine/purego"
)

// GTK applies the locale to the whole process. Run the playback regression in
// a fresh process so the locale cannot affect other tests.
func TestPlaybackAfterToolkitLocale(t *testing.T) {
	const child = "YPM_TEST_TOOLKIT_LOCALE"
	if os.Getenv(child) != "1" {
		if _, err := openLibrary(); err != nil {
			t.Skipf("no libmpv: %v", err)
		}
		cmd := exec.Command(os.Args[0], "-test.run=^TestPlaybackAfterToolkitLocale$", "-test.v")
		cmd.Env = append(os.Environ(), child+"=1")
		out, err := cmd.CombinedOutput()
		t.Logf("%s", out)
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	libc, err := purego.Dlopen("libc.so.6", purego.RTLD_NOW)
	if err != nil {
		t.Fatal(err)
	}
	const numeric, messages, all = 1, 5, 6
	var set func(int32, string) uintptr
	var get func(int32, uintptr) string
	purego.RegisterLibFunc(&set, libc, "setlocale")
	purego.RegisterLibFunc(&get, libc, "setlocale")
	t.Setenv(muteEnv, "1")
	events := make(chan Event, 1000)
	p := New(func(e Event) { events <- e })
	defer p.Close()
	result := make(chan error, 1)
	p.add(call{run: func(m *mpv) { result <- m.set("ao", "null") }, fail: func(err error) { result <- err }})
	p.Load(File{ID: 7, Path: silence(t, 2*time.Second), Gain: GainTrack}, 0, false)

	// Model GTK's setlocale(LC_ALL, "") before the app's ready callback.
	// On minimal CI images, C.UTF-8 still exercises category preservation.
	for _, lang := range []string{"ru_RU.UTF-8", "fr_FR.UTF-8", "C.UTF-8"} {
		t.Setenv("LC_ALL", lang)
		if set(all, "") != 0 {
			break
		}
	}
	before := get(messages, 0)
	if before == "C" || get(numeric, 0) == "C" {
		t.Fatal("could not select an alternate libc locale, including C.UTF-8")
	}
	p.Start()
	select {
	case err := <-result:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("player did not start")
	}
	if v := get(numeric, 0); v != "C" {
		t.Fatalf("numeric locale = %q after startup", v)
	}
	if v := get(messages, 0); v != before {
		t.Fatalf("message locale changed from %q to %q", before, v)
	}
	var advanced bool
	until := time.After(8 * time.Second)
	for {
		select {
		case e := <-events:
			switch e.Kind {
			case EventFailed:
				t.Fatal(e.Err)
			case EventPosition:
				advanced = advanced || e.Time > 0
			case EventEnded:
				if !advanced {
					t.Fatal("local file ended without advancing")
				}
				return
			}
		case <-until:
			t.Fatal("local file never reached EOF")
		}
	}
}
