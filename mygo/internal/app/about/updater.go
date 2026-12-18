// Package about is what the About settings tell: the version and its
// updates, and the anonymous stats.
package about

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// Status is what the last check found.
type Status int

const (
	Unchecked Status = iota
	Checking
	NewVersion
	UpToDate
	Failed
)

// ReleasesPage lists the releases, where an update downloads.
const ReleasesPage = "https://github.com/qier222/YesPlayMusic/releases"

// Updater checks for a newer release, by hand and once a day; on the main
// thread.
type Updater struct {
	// Current is the version running.
	Current string
	// Latest asks for the latest release off the main thread.
	Latest func() (version, page string, found bool, err error)
	// Post runs a function on the main thread.
	Post func(func())
	// Save keeps the automatic check's choice.
	Save func(bool)
	// Native is the system's updater, Sparkle or WinSparkle, which checks,
	// downloads and installs in its own windows; nil checks GitHub's latest
	// release and links to it.
	Native Native

	version   *ui.Signal[int]
	autoCheck bool
	checking  bool
	status    Status
	latest    string
	page      string
	timer     *time.Timer
	// FirstCheck and Every are when the automatic checks run.
	FirstCheck, Every time.Duration
}

// Native is an updater of the system's.
type Native interface {
	// Check checks now; by hand, it tells even that there is nothing new.
	Check(manual bool)
	// SetAutoCheck turns the daily checks on or off.
	SetAutoCheck(on bool)
}

// NewUpdater checks automatically unless autoCheck is false; Start starts it.
func NewUpdater(current string, autoCheck bool) *Updater {
	return &Updater{Current: current, autoCheck: autoCheck, version: ui.NewSignal(0), FirstCheck: 30 * time.Second, Every: 24 * time.Hour}
}

func (u *Updater) changed() { u.version.Set(u.version.Peek() + 1) }

// AutoCheck tells whether it checks once a day.
func (u *Updater) AutoCheck() bool { u.version.Get(); return u.autoCheck }

// Checking tells whether a check runs.
func (u *Updater) Checking() bool { u.version.Get(); return u.checking }

// Status is what the last check found, and the version it found.
func (u *Updater) Status() (Status, string) { u.version.Get(); return u.status, u.latest }

// LatestVersion is the newer version found, "" for none.
func (u *Updater) LatestVersion() string {
	u.version.Get()
	if u.status == NewVersion || u.latest != "" && Compare(u.latest, u.Current) > 0 {
		return u.latest
	}
	return ""
}

// DownloadPage is the page of the newer version, or of the releases.
func (u *Updater) DownloadPage() string {
	if u.page != "" {
		return u.page
	}
	return ReleasesPage
}

// Start starts the automatic checks.
func (u *Updater) Start() { u.schedule() }

// Stop stops them.
func (u *Updater) Stop() {
	if u.timer != nil {
		u.timer.Stop()
		u.timer = nil
	}
}

func (u *Updater) schedule() {
	u.Stop()
	if u.Native != nil {
		u.Native.SetAutoCheck(u.autoCheck)
		return
	}
	if !u.autoCheck {
		return
	}
	var tick func(time.Duration)
	tick = func(after time.Duration) {
		u.timer = time.AfterFunc(after, func() {
			u.Post(func() {
				u.Check(false)
				if u.autoCheck {
					tick(u.Every)
				}
			})
		})
	}
	tick(u.FirstCheck)
}

// SetAutoCheck turns the automatic checks on or off.
func (u *Updater) SetAutoCheck(on bool) {
	u.autoCheck = on
	if u.Save != nil {
		u.Save(on)
	}
	u.changed()
	u.schedule()
}

// Check asks for the latest release; by hand, it tells that it checks.
func (u *Updater) Check(manual bool) {
	if u.Native != nil {
		u.Native.Check(manual)
		return
	}
	if u.checking || u.Latest == nil {
		return
	}
	u.checking = true
	if manual {
		u.status = Checking
	}
	u.changed()
	go func() {
		v, page, found, err := u.Latest()
		u.Post(func() {
			u.checking = false
			switch {
			case err != nil:
				u.status = Failed
			case found && Compare(v, u.Current) > 0:
				u.status, u.latest, u.page = NewVersion, v, page
			default:
				u.status, u.latest, u.page = UpToDate, "", ""
			}
			u.changed()
		})
	}()
}

// Compare compares two versions by their numbers, as 3.1.10 after 3.1.9,
// leaving out a v before them and what follows a - or a +.
func Compare(a, b string) int {
	parts := func(v string) []int {
		v = strings.TrimPrefix(strings.TrimSpace(v), "v")
		if i := strings.IndexAny(v, "-+"); i >= 0 {
			v = v[:i]
		}
		var out []int
		for _, s := range strings.Split(v, ".") {
			n, _ := strconv.Atoi(s)
			out = append(out, n)
		}
		return out
	}
	x, y := parts(a), parts(b)
	at := func(p []int, i int) int {
		if i < len(p) {
			return p[i]
		}
		return 0
	}
	for i := range 3 {
		if d := at(x, i) - at(y, i); d != 0 {
			return d
		}
	}
	return 0
}

// Analytics is the choice of sending anonymous stats.
type Analytics struct {
	version *ui.Signal[int]
	enabled bool
	save    func(bool)
}

// NewAnalytics starts with the choice kept.
func NewAnalytics(enabled bool, save func(bool)) *Analytics {
	return &Analytics{version: ui.NewSignal(0), enabled: enabled, save: save}
}

// Enabled tells whether stats are sent.
func (a *Analytics) Enabled() bool { a.version.Get(); return a.enabled }

// SetEnabled turns them on or off.
func (a *Analytics) SetEnabled(on bool) {
	a.enabled = on
	if a.save != nil {
		a.save(on)
	}
	a.version.Set(a.version.Peek() + 1)
}
