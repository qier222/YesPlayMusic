package library

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	files "github.com/qier222/YesPlayMusic/mygo/internal/library"
)

func song(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), nil, 0o644); err != nil {
		t.Fatal(err)
	}
}

type rig struct {
	t    *testing.T
	l    *Library
	main chan func()
}

func openRig(t *testing.T, folders ...string) *rig {
	r := &rig{t: t, main: make(chan func(), 64)}
	data := t.TempDir()
	r.l = New(files.New(data, data), func(fn func()) { r.main <- fn })
	t.Cleanup(r.l.Close)
	r.l.Open(folders, false)
	r.settle()
	return r
}

// settle runs what comes to the main thread until no scan runs.
func (r *rig) settle() {
	r.t.Helper()
	for r.l.Scanning().Peek() {
		select {
		case fn := <-r.main:
			fn()
		case <-time.After(5 * time.Second):
			r.t.Fatal("the scan never ended")
		}
	}
}

func (r *rig) titles() []string {
	var out []string
	for _, t := range r.l.Tracks().Peek() {
		out = append(out, t.Title)
	}
	slices.Sort(out)
	return out
}

func TestAFolderAddedIsScannedAndKept(t *testing.T) {
	root := t.TempDir()
	a, b := filepath.Join(root, "a"), filepath.Join(root, "b")
	song(t, a, "one.mp3")
	song(t, b, "two.mp3")
	r := openRig(t, a)
	var saved [][]string
	r.l.Save = func(f []string) { saved = append(saved, f) }
	if !r.l.AddFolder(b + string(filepath.Separator)) {
		t.Fatal("not added")
	}
	r.settle()
	if got := r.titles(); !slices.Equal(got, []string{"one", "two"}) {
		t.Fatalf("tracks %q", got)
	}
	if !slices.Equal(r.l.Folders().Peek(), []string{a, b}) || len(saved) != 1 {
		t.Fatalf("folders %q saved %q", r.l.Folders().Peek(), saved)
	}
	r.l.RemoveFolder(a)
	r.settle()
	if got := r.titles(); !slices.Equal(got, []string{"two"}) || !slices.Equal(saved[1], []string{b}) {
		t.Fatalf("tracks %q saved %q", got, saved)
	}
}

func TestAFolderAlreadyScannedIsNotAdded(t *testing.T) {
	root := t.TempDir()
	r := openRig(t, root)
	if r.l.AddFolder(root) || r.l.AddFolder(filepath.Join(root, "inner")) {
		t.Fatal("added again")
	}
}

func TestAFolderAroundOthersTakesTheirPlace(t *testing.T) {
	root := t.TempDir()
	a, b := filepath.Join(root, "a"), filepath.Join(root, "b")
	r := openRig(t, a, b)
	r.l.AddFolder(root)
	r.settle()
	if got := r.l.Folders().Peek(); !slices.Equal(got, []string{root}) {
		t.Fatalf("folders %q", got)
	}
}

func TestUnreadableFoldersAreTold(t *testing.T) {
	locked := filepath.Join(t.TempDir(), "locked")
	song(t, locked, "one.mp3")
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	r := openRig(t, locked)
	if got := r.l.Unreadable().Peek(); !slices.Equal(got, []string{locked}) {
		t.Fatalf("unreadable %q", got)
	}
}

func TestACancelledScanKeepsWhatWasThere(t *testing.T) {
	root := t.TempDir()
	song(t, root, "one.mp3")
	r := openRig(t, root)
	scans := r.l.Scans().Peek()
	song(t, root, "two.mp3")
	r.l.Rescan()
	r.l.Cancel()
	r.settle()
	if got := r.titles(); len(got) == 0 {
		t.Fatal("the songs went")
	}
	// A later rescan still finds the new song.
	r.l.Rescan()
	r.settle()
	if got := r.titles(); !slices.Equal(got, []string{"one", "two"}) || r.l.Scans().Peek() <= scans {
		t.Fatalf("tracks %q", got)
	}
}

// fullFiles tells which scans were full.
type fullFiles struct {
	Files
	full []bool
}

func (f *fullFiles) Scan(ctx context.Context, folders []string, full bool, progress func(int)) (files.Result, error) {
	f.full = append(f.full, full)
	return f.Files.Scan(ctx, folders, full, progress)
}

func TestARescanReadsEverySongAgain(t *testing.T) {
	root := t.TempDir()
	song(t, root, "one.mp3")
	data := t.TempDir()
	f := &fullFiles{Files: files.New(data, data)}
	r := &rig{t: t, main: make(chan func(), 64)}
	r.l = New(f, func(fn func()) { r.main <- fn })
	t.Cleanup(r.l.Close)
	r.l.Open([]string{root}, false)
	r.settle()
	r.l.Rescan()
	r.settle()
	if !slices.Equal(f.full, []bool{false, true}) {
		t.Fatalf("full scans %v", f.full)
	}
}
