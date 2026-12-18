package about

import (
	"errors"
	"slices"
	"testing"
	"time"
)

func TestVersionsCompareByTheirNumbers(t *testing.T) {
	for _, c := range []struct {
		a, b string
		sign int
	}{{"3.1.10", "3.1.9", 1}, {"v3.2.0", "3.1.1", 1}, {"3.1.1", "3.1.1-beta.2", 0}, {"3.1", "3.1.0", 0}, {"2.9.9", "3.0.0", -1}} {
		got := Compare(c.a, c.b)
		if (got > 0) != (c.sign > 0) || (got < 0) != (c.sign < 0) {
			t.Errorf("%s %s: %d", c.a, c.b, got)
		}
	}
}

func checked(t *testing.T, u *Updater, posted chan func()) {
	t.Helper()
	select {
	case fn := <-posted:
		fn()
	case <-time.After(2 * time.Second):
		t.Fatal("no answer")
	}
}

func TestAManualCheckTellsWhatItFound(t *testing.T) {
	posted := make(chan func(), 4)
	u := NewUpdater("3.1.1", true)
	u.Post = func(fn func()) { posted <- fn }
	answer := func() (string, string, bool, error) { return "3.2.0", "https://example.invalid/r", true, nil }
	u.Latest = func() (string, string, bool, error) { return answer() }
	u.Check(true)
	if st, _ := u.Status(); st != Checking || !u.Checking() {
		t.Fatalf("status %v", st)
	}
	checked(t, u, posted)
	if st, v := u.Status(); st != NewVersion || v != "3.2.0" || u.DownloadPage() != "https://example.invalid/r" {
		t.Errorf("status %v %s", st, v)
	}
	answer = func() (string, string, bool, error) { return "3.1.1", "", true, nil }
	u.Check(true)
	checked(t, u, posted)
	if st, _ := u.Status(); st != UpToDate || u.LatestVersion() != "" || u.DownloadPage() != ReleasesPage {
		t.Errorf("status %v", st)
	}
	answer = func() (string, string, bool, error) { return "", "", false, errors.New("offline") }
	u.Check(true)
	checked(t, u, posted)
	if st, _ := u.Status(); st != Failed {
		t.Errorf("status %v", st)
	}
}

func TestTheAutomaticCheckFollowsTheChoice(t *testing.T) {
	posted := make(chan func(), 4)
	var kept []bool
	u := NewUpdater("3.1.1", true)
	u.Post = func(fn func()) { posted <- fn }
	u.Save = func(on bool) { kept = append(kept, on) }
	u.FirstCheck, u.Every = 10*time.Millisecond, time.Hour
	asked := 0
	u.Latest = func() (string, string, bool, error) { asked++; return "3.1.1", "", true, nil }
	u.Start()
	checked(t, u, posted) // the timer
	checked(t, u, posted) // the answer
	if asked != 1 {
		t.Fatalf("asked %d", asked)
	}
	u.SetAutoCheck(false)
	if u.timer != nil || len(kept) != 1 || kept[0] {
		t.Errorf("still scheduled, kept %v", kept)
	}
	select {
	case <-posted:
		t.Error("checked while off")
	case <-time.After(50 * time.Millisecond):
	}
}

type fakeNative struct {
	checks []bool
	auto   []bool
}

func (f *fakeNative) Check(manual bool)    { f.checks = append(f.checks, manual) }
func (f *fakeNative) SetAutoCheck(on bool) { f.auto = append(f.auto, on) }

// With Sparkle or WinSparkle, they check and keep the daily checks, and
// GitHub is not asked, as with Flutter's auto_updater.
func TestTheSystemsUpdaterChecksInstead(t *testing.T) {
	n := &fakeNative{}
	u := NewUpdater("3.2.0", true)
	u.Native = n
	u.Latest = func() (string, string, bool, error) {
		t.Error("GitHub was asked")
		return "", "", false, nil
	}
	u.Post = func(f func()) { f() }
	u.FirstCheck = time.Millisecond
	u.Start()
	u.Check(true)
	u.SetAutoCheck(false)
	time.Sleep(20 * time.Millisecond)
	if !slices.Equal(n.checks, []bool{true}) || !slices.Equal(n.auto, []bool{true, false}) {
		t.Errorf("checks %v, daily checks %v", n.checks, n.auto)
	}
	if st, _ := u.Status(); st != Unchecked || u.Checking() {
		t.Errorf("status %v, checking %v", st, u.Checking())
	}
}
