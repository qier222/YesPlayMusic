package library

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// audioExts are the files the app plays.
var audioExts = []string{
	".mp3", ".flac", ".m4a", ".mp4", ".aac", ".ogg", ".opus", ".wav", ".aif", ".aiff", ".aifc", ".ape",
}

type folderResult struct {
	entries []entry
	parsed  int
}

// scanFolder scans one folder, and gives up on it when it makes no progress
// for l.stall: a call to a drive that went away may never return, and nothing
// can interrupt it, so its goroutine is left behind.
func (l *Library) scanFolder(ctx context.Context, root string, cached map[string]entry, onFile func()) (folderResult, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	type outcome struct {
		res folderResult
		err error
	}
	alive := make(chan struct{}, 1)
	done := make(chan outcome, 1)
	scan := folderScan{
		covers: newCovers(l.coverDir),
		cached: cached,
		alive: func() {
			select {
			case alive <- struct{}{}:
			default:
			}
		},
		onFile: onFile,
	}
	go func() {
		res, err := scan.run(ctx, root)
		done <- outcome{res, err}
	}()
	stalled := time.NewTimer(l.stall)
	defer stalled.Stop()
	for {
		select {
		case o := <-done:
			return o.res, o.err
		case <-alive:
			stalled.Reset(l.stall)
		case <-stalled.C:
			return folderResult{}, ErrStalled
		case <-ctx.Done():
			return folderResult{}, ctx.Err()
		}
	}
}

// folderScan is the work of scanning one folder.
type folderScan struct {
	covers *covers
	cached map[string]entry
	alive  func() // tells that the folder still answers
	onFile func()
}

func (s folderScan) run(ctx context.Context, root string) (folderResult, error) {
	paths, err := s.walk(ctx, root)
	if err != nil {
		return folderResult{}, err
	}
	slices.Sort(paths)

	entries := make([]entry, len(paths))
	found := make([]bool, len(paths))
	var parsed atomic.Int64
	var next atomic.Int64
	var wg sync.WaitGroup
	// Reading tags is mostly waiting for the disk: a few files at once are
	// much faster, and leave cores for the interface.
	for range min(4, runtime.NumCPU()) {
		wg.Go(func() {
			for ctx.Err() == nil {
				i := int(next.Add(1)) - 1
				if i >= len(paths) {
					return
				}
				e, read, ok := s.entry(paths[i])
				entries[i], found[i] = e, ok
				if read {
					parsed.Add(1)
				}
				s.alive()
				if ctx.Err() == nil {
					s.onFile()
				}
			}
		})
	}
	wg.Wait()

	s.applyFolderCovers(entries, found)

	res := folderResult{parsed: int(parsed.Load())}
	for i, e := range entries {
		if found[i] {
			res.entries = append(res.entries, e)
		}
	}
	return res, ctx.Err()
}

// applyFolderCovers gives the tracks of a folder that holds one album the
// cover file beside them, over any cover embedded in them. A folder holding
// several albums, as a flat folder of loose songs, has no single cover to
// stand for them all, so its tracks keep the covers embedded in them and a
// cover file there is ignored.
func (s folderScan) applyFolderCovers(entries []entry, found []bool) {
	type folder struct {
		albums map[string]bool
		cover  string
	}
	albumArtists := albumArtistsOf(entries)
	folders := map[string]*folder{}
	for i, e := range entries {
		if !found[i] {
			continue
		}
		dir := filepath.Dir(e.Path)
		f := folders[dir]
		if f == nil {
			f = &folder{albums: map[string]bool{}, cover: s.covers.inFolder(dir)}
			folders[dir] = f
		}
		if e.Album != "" {
			f.albums[fold(albumArtists[i])+"\x01"+fold(e.Album)] = true
		}
	}
	for i := range entries {
		if !found[i] {
			continue
		}
		e := &entries[i]
		f := folders[filepath.Dir(e.Path)]
		embedded := e.Cover
		if f.cover != "" && len(f.albums) <= 1 {
			e.Cover = f.cover
		}
		e.CoverFromTags = embedded != "" && e.Cover == embedded
		if !e.CoverFromTags {
			e.FallbackCover = &embedded
		}
	}
}

// walk returns the audio files under root. It fails only when root itself
// cannot be read; a root that does not exist, as an unplugged drive, is empty.
func (s folderScan) walk(ctx context.Context, root string) ([]string, error) {
	var out []string
	var visit func(dir string) error
	visit = func(dir string) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		items, err := os.ReadDir(dir)
		s.alive()
		if err != nil {
			return err
		}
		for _, it := range items {
			name, path := it.Name(), filepath.Join(dir, it.Name())
			switch {
			case it.IsDir():
				if !strings.HasPrefix(name, ".") {
					_ = visit(path) // the rest of the folder is still worth showing
				}
			case it.Type().IsRegular() && isAudio(name):
				out = append(out, path)
			}
		}
		return nil
	}
	err := visit(root)
	if errors.Is(err, fs.ErrNotExist) {
		err = nil
	}
	return out, err
}

func isAudio(name string) bool {
	// "._" files are where macOS keeps resource forks on foreign disks.
	return !strings.HasPrefix(name, "._") && slices.Contains(audioExts, strings.ToLower(filepath.Ext(name)))
}

// entry returns what is known of the file at path, reading its tags when it
// changed since it was cached. It reports false for a file that went away.
func (s folderScan) entry(path string) (e entry, read, ok bool) {
	st, err := os.Stat(path)
	if err != nil {
		return entry{}, false, false
	}
	dir := filepath.Dir(path)
	albumDir, folderDisc := albumLocation(dir)
	if c, ok := s.cached[path]; ok && c.ModifiedMs == st.ModTime().UnixMilli() && c.Size == st.Size() {
		// Start from the embedded cover even if a folder cover won last
		// time. Re-read old entries that didn't keep the fallback.
		known := c.CoverFromTags || c.FallbackCover != nil
		if c.FallbackCover != nil {
			c.Cover = *c.FallbackCover
			c.FallbackCover = nil
		}
		if known && s.covers.usable(c.Cover, c.coverKey(albumDir)) {
			return c, false, true
		}
	}

	tags := readTags(path)
	fileArtist, fileTitle := fromFilename(path)
	e = entry{
		Path:       path,
		ModifiedMs: st.ModTime().UnixMilli(),
		Size:       st.Size(),
		Title:      tags.title,
		Artists:    tags.artists,
		Album:      tags.album,
		Year:       tags.year,
		Disc:       tags.disc,
		Number:     tags.number,
		DurationMs: tags.durationMs,
	}
	if e.Title == "" {
		e.Title = fileTitle
	}
	if len(e.Artists) == 0 && fileArtist != "" {
		e.Artists = []string{fileArtist}
	}
	if e.Disc == 0 {
		e.Disc = folderDisc
	}
	if e.Album != "" {
		e.AlbumArtist = tags.albumArtist
	}
	if len(tags.images) > 0 {
		e.Cover = s.covers.fromTags(e.coverKey(albumDir), func() ([]byte, string) { return tags.readCover(path) })
	}
	return e, true, true
}

func (e entry) coverKey(albumDir string) string {
	if e.Album == "" {
		return e.Path
	}
	// Include the separator even without an artist so legacy title-only
	// cache entries cannot leak another artist's cover.
	return albumDir + "\x01" + fold(e.AlbumArtist) + "\x01" + fold(e.Album)
}

// counter counts files across folders and goroutines.
type counter struct {
	n        atomic.Int64
	progress func(done int)
}

func newCounter(progress func(int)) *counter { return &counter{progress: progress} }

func (c *counter) add() { c.progress(int(c.n.Add(1))) }
