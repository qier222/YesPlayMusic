//go:build e2e

package main

import (
	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
	"log"
	"os"
	"strings"
	"time"

	"github.com/egoist/mygo"
	// It lets a test drive the app through the socket in $MYGO_AUTOMATION.
	_ "github.com/egoist/mygo/plugins/automation"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// A test must not get in the way of who uses the computer: the app stays out
// of the Dock, and its window takes no focus and is see-through to the eye and
// the mouse. Moving it beyond the screens does not do: macOS moves it back.
func init() {
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	newWindow = func(o mygo.WindowOptions) *mygo.Window {
		o.DisableFocus = true
		w := mygo.NewWindow(o)
		w.SetOpacity(0)
		w.SetIgnoreMouseEvents(true)
		return w
	}
}

// The e2e build picks what $YPM_E2E_PICK names, and opens no browser.
func init() {
	pick = func(_ bool, post func(func()), done func(string)) {
		path := os.Getenv("YPM_E2E_PICK")
		go post(func() { done(path) })
	}
	openURL = func(url string) { log.Printf("e2e: open %s", url) }
	setLocale = func(tag string) { log.Printf("e2e: locale %q", tag) }
	// The stats go to a fake on this computer only, never further.
	if u := os.Getenv("YPM_E2E_STATS"); strings.HasPrefix(u, "http://127.0.0.1:") {
		measurementID, statsEndpoint = "G-E2E", u
	}
	// A made-up Flutter folder under /tmp only, never the user's.
	if d := os.Getenv("YPM_E2E_IMPORT"); strings.HasPrefix(d, "/tmp/") {
		flutterData = func(platform.Dirs) string { return d }
	}
}

// tellShortcuts tells the global shortcuts the app would register.
type tellShortcuts struct{}

func (tellShortcuts) Register(accel string, _ func()) error {
	log.Printf("e2e: global shortcut %s", accel)
	return nil
}

func (tellShortcuts) UnregisterAll() { log.Printf("e2e: global shortcuts cleared") }

func init() { globalShortcuts = tellShortcuts{} }

// The e2e build finds 9.9.9 out, without asking GitHub.
func init() {
	latestRelease = func() (string, string, bool, error) {
		return "9.9.9", "https://example.invalid/e2e-release", true, nil
	}
}

// tellMedia tells what the media controls would show.
type tellMedia struct{}

func (tellMedia) Show(i shell.MediaInfo) {
	log.Printf("e2e: now playing %q by %v, playing %v at %v of %v, art %d bytes", i.Title, i.Artists, i.Playing, i.Position.Round(time.Second), i.Duration, len(i.Art))
}

func (tellMedia) Clear() { log.Printf("e2e: now playing cleared") }

func init() {
	nowPlaying = tellMedia{}
	listenToMedia = func(func(shell.MediaCommand, time.Duration)) {}
}

// tellTray tells the tray menu the app would show, on every system, and
// shows no icon.
type tellTray struct{ on bool }

func (t *tellTray) Show(items []shell.TrayItem, tip string) {
	t.on = true
	var b strings.Builder
	for _, it := range items {
		switch {
		case it.ID == shell.TraySeparator:
			b.WriteString(" | ---")
		case it.Checked:
			b.WriteString(" | [x] " + it.Label)
		default:
			b.WriteString(" | " + it.Label)
		}
	}
	log.Printf("e2e: tray %q%s", tip, b.String())
}

func (t *tellTray) Hide()       { t.on = false; log.Printf("e2e: tray removed") }
func (t *tellTray) shown() bool { return t.on }

func init() {
	newTray = func(*systemTray) trayed { return &tellTray{} }
	showWindow = func(w *mygo.Window) {
		log.Printf("e2e: show window")
		if w != nil {
			w.ShowInactive()
		}
	}
}

// tellNotice tells the notification the app would show.
type tellNotice struct{}

func (tellNotice) Notify(n shell.TrackNotice) {
	log.Printf("e2e: notify %s %q %q, art %d bytes", n.ID, n.Title, n.Body, len(n.Art))
}

func init() {
	notifier = tellNotice{}
	newDock = func() shell.Dock { return tellDock{} }
	singleInstance = os.Getenv("YPM_E2E_SINGLE") != ""
}

// tellIsland tells what the island would show, with none on the screen.
type tellIsland struct{}

func (tellIsland) SetEnabled(on, primaryDisplay bool) { log.Printf("e2e: island on %v", on) }
func (tellIsland) Update(i shell.IslandSong) {
	log.Printf("e2e: island %q by %q, playing %v", i.Title, i.Artist, i.Playing)
}
func (tellIsland) SetArt(art []byte) { log.Printf("e2e: island art %d bytes", len(art)) }

func init() { newIsland = func(platform.IslandOptions) shell.Island { return tellIsland{} } }

// tellDock tells what the Dock would show, leaving the icon be.
type tellDock struct{}

func (tellDock) ShowArt(art []byte) { log.Printf("e2e: dock art %d bytes", len(art)) }
func (tellDock) Restore()           { log.Printf("e2e: dock icon restored") }
