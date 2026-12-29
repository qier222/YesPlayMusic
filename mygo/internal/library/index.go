package library

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
)

const indexVersion = 2

// entry is a music file as the index keeps it: what its tags say, with the
// size and time that tell whether it changed since.
type entry struct {
	Path        string   `json:"path"`
	ModifiedMs  int64    `json:"mtimeMs"`
	Size        int64    `json:"size"`
	Title       string   `json:"title"`
	Artists     []string `json:"artists"`
	Album       string   `json:"album"`
	AlbumArtist string   `json:"albumArtist"` // as tagged, empty when it is not
	Year        int      `json:"year"`
	Disc        int      `json:"disc"`
	Number      int      `json:"number"`
	DurationMs  int64    `json:"durationMs"`
	Cover       string   `json:"cover"`
	// CoverFromTags tells whether Cover was read from the file's tags, rather
	// than found beside it in its folder.
	CoverFromTags bool `json:"coverFromTags,omitempty"`
	// When Cover is not from tags, remember the embedded art it replaced.
	// An empty string means none, nil means an older index did not record it.
	FallbackCover *string `json:"fallbackCover,omitempty"`
}

func (e entry) equal(o entry) bool {
	if (e.FallbackCover == nil) != (o.FallbackCover == nil) ||
		e.FallbackCover != nil && *e.FallbackCover != *o.FallbackCover {
		return false
	}
	return slices.Equal(e.Artists, o.Artists) &&
		e.Path == o.Path && e.ModifiedMs == o.ModifiedMs && e.Size == o.Size &&
		e.Title == o.Title && e.Album == o.Album && e.AlbumArtist == o.AlbumArtist &&
		e.Year == o.Year && e.Disc == o.Disc && e.Number == o.Number &&
		e.DurationMs == o.DurationMs && e.Cover == o.Cover && e.CoverFromTags == o.CoverFromTags
}

type indexFile struct {
	Version int     `json:"version"`
	Entries []entry `json:"entries"`
}

// readIndex returns nothing for an index that is missing, damaged or of
// another version: the next scan then reads every file again.
func readIndex(path string) []entry {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var f indexFile
	if json.Unmarshal(data, &f) != nil || f.Version != indexVersion {
		return nil
	}
	return f.Entries
}

func writeIndex(path string, entries []entry) error {
	data, err := json.Marshal(indexFile{Version: indexVersion, Entries: entries})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
