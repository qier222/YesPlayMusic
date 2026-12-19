// Package library keeps the songs the interface shows in step with the music
// folders.
package library

import (
	"context"
	"log"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"

	files "github.com/qier222/YesPlayMusic/mygo/internal/library"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// progressInterval limits how often a scan redraws its progress.
const progressInterval = 200 * time.Millisecond

// Files finds the songs in folders, as files.Library does.
type Files interface {
	// Load returns the songs known from the last scan.
	Load(folders []string) []*model.Track
	// Scan looks for changes, or reads every file again when full. It tells
	// progress how many files it went through.
	Scan(ctx context.Context, folders []string, full bool, progress func(done int)) (files.Result, error)
}

// Library is the user's music.
type Library struct {
	files Files
	post  func(func())
	ctx   context.Context
	stop  context.CancelFunc

	tracks   *ui.Signal[[]*model.Track]
	groups   *ui.Signal[groups]
	scanning *ui.Signal[bool]
	scanned  *ui.Signal[int]
	scans    *ui.Signal[int]
	last     Ending

	folders    *ui.Signal[[]string]
	unreadable *ui.Signal[[]string]
	// Save keeps the folders the user chose.
	Save func([]string)
	// The scan on its way: its number, how to end it, and when it ended.
	gen int
	// waiting is whether the folders are not looked through yet.
	waiting bool
	cancel  context.CancelFunc
	done    chan struct{}
}

// New returns an empty library, which Open fills. post runs a function on the
// main thread.
func New(f Files, post func(func())) *Library {
	ctx, stop := context.WithCancel(context.Background())
	return &Library{
		files:    f,
		post:     post,
		ctx:      ctx,
		stop:     stop,
		tracks:   ui.NewSignalFunc([]*model.Track(nil), slices.Equal),
		groups:   ui.NewSignalFunc(groupsOf(nil), func(a, b groups) bool { return false }),
		scanning: ui.NewSignal(false),
		scanned:  ui.NewSignal(0),
		scans:    ui.NewSignal(0),

		folders:    ui.NewSignalFunc([]string(nil), slices.Equal),
		unreadable: ui.NewSignalFunc([]string(nil), slices.Equal),
	}
}

// Tracks are the songs, the newest first.
func (l *Library) Tracks() ui.Reader[[]*model.Track] { return l.tracks }

func (l *Library) set(tracks []*model.Track, g groups) {
	l.tracks.Set(tracks)
	l.groups.Set(g)
}

// Albums are the albums of the songs, by artist.
func (l *Library) Albums() []*model.Album { return l.groups.Get().albums }

// Artists are those who sing the songs, who sing the most first.
func (l *Library) Artists() []*model.Artist { return l.groups.Get().artists }

// LikedArtists lists only the artists credited on hearted local files.
func (l *Library) LikedArtists(liked func(string) bool) []*model.Artist {
	g := groups{artist: map[string]*model.Artist{}}
	for _, t := range l.tracks.Get() {
		if liked(t.Key()) {
			g.addArtists(t)
		}
	}
	g.sortArtists()
	return g.artists
}

// Album is the album of an ID, nil when there is none.
func (l *Library) Album(id string) *model.Album { return l.groups.Get().album[id] }

// Work is what the artist of an ID has in the library. It reports false when
// there is nothing.
func (l *Library) Work(id string) (ArtistWork, bool) {
	return l.groups.Get().workOf(id, l.tracks.Get())
}

// Scans counts the scans that ended. Files beside the songs, as lyrics, may
// have changed with each.
func (l *Library) Scans() ui.Reader[int] { return l.scans }

// Ending is how a scan ended.
type Ending struct {
	Unreadable int  // the folders that couldn't be read
	Nothing    bool // the user asked for it, and there is no music
}

// Ending is how the last scan that ended did. One taken the place of by
// another, or cancelled, tells nothing.
func (l *Library) Ending() Ending { return l.last }

// Scanning tells whether the folders are being looked through.
func (l *Library) Scanning() ui.Reader[bool] { return l.scanning }

// Scanned counts the files the scan has gone through.
func (l *Library) Scanned() ui.Reader[int] { return l.scanned }

// Open shows the songs known from the last run, then looks for changes in
// folders in the background. With wait it leaves the folders, which may be
// many or on a slow network, until Enter.
func (l *Library) Open(folders []string, wait bool) {
	l.folders.Set(slices.Clone(folders))
	if !wait {
		l.scan(true, false, false)
		return
	}
	l.waiting = true
	gen, done := l.gen, make(chan struct{})
	l.done = done
	go func() {
		defer close(done)
		known := newestFirst(l.files.Load(folders))
		groups := groupsOf(known)
		l.post(func() {
			if gen == l.gen {
				l.set(known, groups)
			}
		})
	}()
}

// Enter looks through the folders that Open left, as the library is what the
// app now plays from.
func (l *Library) Enter() {
	if l.waiting {
		l.scan(true, false, false)
	}
}

// scan looks through the folders, after any scan on its way, which it
// ends. A scan that another took the place of tells nothing. One is asked for
// when the user wants music found.
func (l *Library) scan(load, full, asked bool) {
	l.gen++
	l.waiting = false
	gen := l.gen
	if l.cancel != nil {
		l.cancel()
	}
	ctx, cancel := context.WithCancel(l.ctx)
	before, done := l.done, make(chan struct{})
	l.cancel, l.done = cancel, done
	folders := l.folders.Peek()
	l.scanning.Set(true)
	l.scanned.Set(0)
	current := func(fn func()) {
		l.post(func() {
			if gen == l.gen {
				fn()
			}
		})
	}
	go func() {
		defer close(done)
		// The files' index is one scan's at a time.
		if before != nil {
			<-before
		}
		if load {
			known := newestFirst(l.files.Load(folders))
			knownGroups := groupsOf(known)
			current(func() { l.set(known, knownGroups) })
		}
		res, err := l.files.Scan(ctx, folders, full, l.progress())
		if ctx.Err() != nil {
			if l.ctx.Err() == nil {
				current(func() { l.scanning.Set(false) })
			}
			return
		}
		if err != nil {
			log.Printf("library: %v", err)
		}
		for _, folder := range res.Unreadable {
			log.Printf("library: cannot read %s", folder)
		}
		tracks := newestFirst(res.Tracks)
		var found groups
		if res.Changed {
			found = groupsOf(tracks)
		}
		current(func() {
			if res.Changed {
				l.set(tracks, found)
			}
			l.unreadable.Set(res.Unreadable)
			l.scanning.Set(false)
			l.last = Ending{Unreadable: len(res.Unreadable), Nothing: asked && len(l.tracks.Peek()) == 0}
			l.scans.Set(l.scans.Peek() + 1)
		})
	}()
}

// Folders are those scanned for music.
func (l *Library) Folders() ui.Reader[[]string] { return l.folders }

// Unreadable are the folders the last scan couldn't read.
func (l *Library) Unreadable() ui.Reader[[]string] { return l.unreadable }

// Rescan reads every song in the folders again, tags and covers, as
// Flutter's does: a file edited without a new modification time shows too.
func (l *Library) Rescan() { l.scan(false, true, true) }

// Cancel ends the scan on its way; the library keeps what it had.
func (l *Library) Cancel() {
	if l.cancel != nil {
		l.cancel()
	}
}

// AddFolder scans dir too, in place of the folders inside it. It reports
// false, adding nothing, when dir is one already scanned or inside one.
func (l *Library) AddFolder(dir string) bool {
	dir = filepath.Clean(dir)
	folders := l.folders.Peek()
	if slices.ContainsFunc(folders, func(f string) bool { return f == dir || within(f, dir) }) {
		return false
	}
	next := slices.DeleteFunc(slices.Clone(folders), func(f string) bool { return within(dir, f) })
	l.setFolders(append(next, dir), true)
	return true
}

// RemoveFolder stops scanning dir, its songs leaving the library.
func (l *Library) RemoveFolder(dir string) {
	l.setFolders(slices.DeleteFunc(slices.Clone(l.folders.Peek()), func(f string) bool { return f == dir }), false)
}

func (l *Library) setFolders(folders []string, asked bool) {
	l.folders.Set(folders)
	if l.Save != nil {
		l.Save(folders)
	}
	l.scan(true, false, asked)
}

// within tells whether path is inside dir.
func within(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// Close ends a scan on its way.
func (l *Library) Close() { l.stop() }

func (l *Library) progress() func(done int) {
	var last atomic.Int64
	start := time.Now()
	return func(done int) {
		now, before := int64(time.Since(start)), last.Load()
		if now-before < int64(progressInterval) || !last.CompareAndSwap(before, now) {
			return
		}
		l.post(func() { l.scanned.Set(done) })
	}
}

// newestFirst sorts tracks by when they were added. Those added at the same
// time keep their order.
func newestFirst(tracks []*model.Track) []*model.Track {
	slices.SortStableFunc(tracks, func(a, b *model.Track) int { return b.Added.Compare(a.Added) })
	return tracks
}
