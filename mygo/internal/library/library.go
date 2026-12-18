// Package library finds the music files in the user's folders and reads their
// tags and covers. It keeps an index on disk, so that a later scan reads only
// the files that changed.
package library

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// ErrStalled is the error of a folder that stopped answering, as a network
// drive that went away.
var ErrStalled = errors.New("library: folder stopped responding")

// defaultStall is how long a folder may go without progress before its scan
// is given up.
const defaultStall = 30 * time.Second

// Library scans folders for music. Its methods may be called from any
// goroutine, but only one Scan may run at a time.
type Library struct {
	indexPath string
	coverDir  string
	stall     time.Duration
	// entries is what the last scan or the index on disk holds.
	entries []entry
}

// New returns a library that keeps its index in dataDir and the covers it
// extracts from tags in cacheDir.
func New(dataDir, cacheDir string) *Library {
	return &Library{
		indexPath: filepath.Join(dataDir, "local_index.json"),
		coverDir:  filepath.Join(cacheDir, "covers"),
		stall:     defaultStall,
	}
}

// Result is the outcome of a Scan.
type Result struct {
	Tracks []*model.Track
	// Changed is false when the scan found what the library already had.
	Changed bool
	// Unreadable lists the folders that could not be scanned. Tracks still
	// holds the songs known from an earlier scan of them.
	Unreadable []string
	// Parsed counts the files whose tags were read.
	Parsed int
}

// Load returns the tracks of the index on disk that are in folders, without
// looking at the files. It returns none when there is no usable index.
func (l *Library) Load(folders []string) []*model.Track {
	l.entries = slices.DeleteFunc(readIndex(l.indexPath), func(e entry) bool {
		return !slices.ContainsFunc(folders, func(f string) bool { return isWithin(f, e.Path) })
	})
	return tracksOf(l.entries)
}

// Scan looks through folders and reads the files that are new or changed
// since the last scan, or all of them when full. It calls progress with the
// number of files done, from several goroutines at once.
func (l *Library) Scan(ctx context.Context, folders []string, full bool, progress func(done int)) (Result, error) {
	cached := make(map[string]entry, len(l.entries))
	for _, e := range l.entries {
		if !full {
			cached[e.Path] = e
		}
	}
	var (
		res     Result
		entries []entry
		counter = newCounter(progress)
	)
	for _, folder := range folders {
		found, err := l.scanFolder(ctx, folder, cached, counter.add)
		if ctx.Err() != nil {
			return Result{}, ctx.Err()
		}
		if err != nil {
			res.Unreadable = append(res.Unreadable, folder)
			for _, e := range l.entries {
				if isWithin(folder, e.Path) {
					entries = append(entries, e)
				}
			}
			continue
		}
		res.Parsed += found.parsed
		entries = append(entries, found.entries...)
	}
	entries = sortedUnique(entries)
	res.Changed = !slices.EqualFunc(entries, l.entries, entry.equal)
	l.entries = entries
	res.Tracks = tracksOf(entries)
	if res.Changed {
		return res, writeIndex(l.indexPath, entries)
	}
	return res, nil
}

// DefaultFolders returns the music folders that exist in the user's home.
func DefaultFolders(home string) []string {
	var out []string
	for _, dir := range []string{filepath.Join(home, "Music"), filepath.Join(home, "Documents", "Music")} {
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			out = append(out, dir)
		}
	}
	return out
}

func sortedUnique(entries []entry) []entry {
	slices.SortStableFunc(entries, func(a, b entry) int { return strings.Compare(a.Path, b.Path) })
	return slices.CompactFunc(entries, func(a, b entry) bool { return a.Path == b.Path })
}

// tracksOf turns entries into tracks. Albums take the artist of their tracks
// when the tags name none, so it needs all the entries at once.
func tracksOf(entries []entry) []*model.Track {
	albumArtists := albumArtistsOf(entries)
	tracks := make([]*model.Track, len(entries))
	for i, e := range entries {
		t := &model.Track{
			Source:   model.SourceLocal,
			ID:       e.Path,
			Title:    e.Title,
			Duration: time.Duration(e.DurationMs) * time.Millisecond,
			Cover:    e.Cover,
			Added:    time.UnixMilli(e.ModifiedMs),
			Year:     e.Year, Disc: e.Disc, Number: e.Number,
		}
		for _, a := range e.Artists {
			t.Artists = append(t.Artists, model.ArtistRef{ID: "ar:" + fold(a), Name: a})
		}
		if e.Album != "" {
			t.Album = model.AlbumRef{ID: "al:" + fold(albumArtists[i]) + "\x01" + fold(e.Album), Name: e.Album}
			t.AlbumArtist = albumArtists[i]
		}
		tracks[i] = t
	}
	return tracks
}

// albumArtistsOf returns the album artist of each entry. An untagged entry
// takes the one its folder and album agree on, else the most frequent first
// artist there, so that a compilation stays one album.
func albumArtistsOf(entries []entry) []string {
	type album struct{ dir, name string }
	groups := map[album][]int{}
	for i, e := range entries {
		if e.Album != "" {
			dir, _ := albumLocation(filepath.Dir(e.Path))
			key := album{dir, fold(e.Album)}
			groups[key] = append(groups[key], i)
		}
	}
	out := make([]string, len(entries))
	for _, group := range groups {
		tagged := map[string]string{}
		var agreed string
		counts := map[string]int{}
		var frequent string
		for _, i := range group {
			e := entries[i]
			if e.AlbumArtist != "" {
				out[i] = e.AlbumArtist
				if _, ok := tagged[fold(e.AlbumArtist)]; !ok {
					tagged[fold(e.AlbumArtist)] = e.AlbumArtist
					agreed = e.AlbumArtist
				}
			} else if len(e.Artists) > 0 {
				counts[e.Artists[0]]++
			}
		}
		// In the order of the entries, for a tie to go the same way each time.
		for _, i := range group {
			if e := entries[i]; e.AlbumArtist == "" && len(e.Artists) > 0 {
				if a := e.Artists[0]; frequent == "" || counts[a] > counts[frequent] {
					frequent = a
				}
			}
		}
		if len(tagged) != 1 {
			agreed = frequent
		}
		for _, i := range group {
			if out[i] == "" {
				out[i] = agreed
			}
		}
	}
	return out
}

func isWithin(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
