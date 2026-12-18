package platform

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// Queue is the songs that were to play when the app quit.
type Queue struct {
	Tracks []*model.Track `json:"tracks"`
	Origin model.Origin   `json:"origin"`
	// Unshuffled holds the places of Tracks in the order from before they were
	// shuffled, null when they were not.
	Unshuffled []int `json:"unshuffled"`
}

// Place is where in the queue the app was.
type Place struct {
	Index    int           `json:"index"`
	Position time.Duration `json:"position"`
	Shuffle  bool          `json:"shuffle"`
	Repeat   string        `json:"repeat"`
}

// SessionFile keeps on disk what was playing. The queue is large and changes
// seldom, so it has a file apart from the place.
type SessionFile struct{ queue, place string }

// NewSessionFile returns the session kept in dataDir.
func NewSessionFile(dataDir string) SessionFile {
	return SessionFile{queue: filepath.Join(dataDir, "queue.json"), place: filepath.Join(dataDir, "place.json")}
}

// Load returns what was saved last. The queue or the place is empty when
// nothing was saved of it, or when its file is damaged.
func (f SessionFile) Load() (Queue, Place, error) {
	var q Queue
	var p Place
	qErr, pErr := readKept(f.queue, &q), readKept(f.place, &p)
	if qErr != nil {
		q = Queue{}
	}
	if pErr != nil {
		p = Place{}
	}
	model.KnowImages(q.Tracks)
	return q, p, errors.Join(qErr, pErr)
}

// SaveQueue replaces the queue on disk.
func (f SessionFile) SaveQueue(q Queue) error { return writeJSON(f.queue, q) }

// SavePlace replaces the place on disk.
func (f SessionFile) SavePlace(p Place) error { return writeJSON(f.place, p) }

// readJSON fills v from a file. It leaves it as it is when there is no file.
func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

// readKept is readJSON for a file that is written again later: a damaged one is
// put aside, as NAME.bad, instead of being lost then.
func readKept(path string, v any) error {
	err := readJSON(path, v)
	if err != nil {
		if aside := os.Rename(path, path+".bad"); aside == nil {
			err = fmt.Errorf("%w; kept as %s.bad", err, filepath.Base(path))
		}
	}
	return err
}

// writeJSON replaces a file in one step, so that a crash leaves the old one
// or the new one. Only the user may read it: the prefs hold a token, and what
// is played is nobody else's matter.
func writeJSON(path string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	_ = os.Remove(tmp) // one left behind may be open to others
	file, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	// Without the sync, some file systems keep the rename but not the data
	// through a crash, and leave an empty file.
	_, err = file.Write(data)
	if err = errors.Join(err, file.Sync(), file.Close()); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
