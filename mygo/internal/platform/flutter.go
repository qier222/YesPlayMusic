package platform

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// FlutterDataDir is where the released Flutter version keeps its data, as
// AppState.supportDir has it.
func FlutterDataDir(home string, getenv func(string) string) string {
	const name = "YesPlayMusic"
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", name)
	case "windows":
		if d := getenv("APPDATA"); d != "" {
			return filepath.Join(d, name)
		}
		return filepath.Join(home, name)
	}
	if d := getenv("XDG_DATA_HOME"); d != "" {
		return filepath.Join(d, name)
	}
	return filepath.Join(home, ".local", "share", name)
}

// importedFile marks a data folder the Flutter data was brought into. It is
// written last, and alone tells that the import is done.
const importedFile = "imported-from-flutter.json"

// FlutterImport brings the Flutter version's data into a new data folder. It
// only fills in what is not there, so it can go on where an earlier one was
// interrupted, and never replaces what this version has written since.
type FlutterImport struct {
	From string // the Flutter data folder, read and never written
	To   string // this version's data folder

	did func(step string) // after each step, for tests
}

// ImportReport is what an import brought.
type ImportReport struct {
	Done   bool     // false when there was nothing to do, or it has to go on next time
	Items  []string // of what was brought
	Failed []string // files that could not be read, which stay behind
}

// importMark is what importedFile holds.
type importMark struct {
	From   string   `json:"from"`
	At     string   `json:"at"`
	Items  []string `json:"items"`
	Failed []string `json:"failed,omitempty"`
	// AudioPending tells that the songs Flutter cached are still to come.
	AudioPending bool `json:"audioPending,omitempty"`
}

// Run imports once: not into a folder that was imported into, nor from a folder
// that isn't there. What can't be read is left behind; when this folder can't
// be written, the import goes on next time. It never stops the app.
func (f FlutterImport) Run() (ImportReport, error) {
	var r ImportReport
	if exists(filepath.Join(f.To, importedFile)) {
		return r, nil
	}
	if st, err := os.Stat(f.From); err != nil || !st.IsDir() {
		return r, nil
	}
	var errs []error
	unwritten := false
	for _, step := range []struct {
		name string
		run  func(*filling) bool
	}{
		{"prefs", f.prefs},
		{"queue", f.queue},
		{"search history", func(c *filling) bool { return c.file("search_history.json", 0o600) }},
		{"usage stats choice", func(c *filling) bool { return c.file("analytics.json", 0o600) }},
		{"plugins", f.plugins},
		// It holds the sign-ins.
		{"plugin data", func(c *filling) bool { return c.tree("plugin-data", 0o700, 0o600) }},
	} {
		c := filling{from: f.From, to: f.To}
		if step.run(&c) {
			r.Items = append(r.Items, step.name)
		}
		r.Failed = append(r.Failed, c.unread...)
		for _, err := range c.errs {
			errs = append(errs, fmt.Errorf("%s: %w", step.name, err))
		}
		unwritten = unwritten || c.unwritten
		if f.did != nil {
			f.did(step.name)
		}
	}
	if unwritten {
		return r, errors.Join(errs...)
	}
	mark := importMark{From: f.From, At: time.Now().UTC().Format(time.RFC3339), Items: r.Items, Failed: r.Failed, AudioPending: true}
	if err := writeJSON(filepath.Join(f.To, importedFile), mark); err != nil {
		return r, errors.Join(append(errs, err)...)
	}
	r.Done = true
	return r, errors.Join(errs...)
}

// filling fills a data folder with what is in another and not in it.
type filling struct {
	from, to  string
	unread    []string // what could not be read
	unwritten bool     // something could not be written
	errs      []error
}

func (c *filling) lost(name string, err error) {
	c.unread = append(c.unread, name)
	c.errs = append(c.errs, err)
}

func (c *filling) failed(err error) {
	c.unwritten = true
	c.errs = append(c.errs, err)
}

// object reads a JSON file, nil without one or when it is damaged.
func (c *filling) object(name string) map[string]any {
	m, err := readMap(filepath.Join(c.from, name))
	if err != nil {
		c.lost(name, err)
		return nil
	}
	return m
}

// file copies a file unless there is one, and tells if it did.
func (c *filling) file(name string, mode fs.FileMode) bool {
	src, dest := filepath.Join(c.from, name), filepath.Join(c.to, name)
	if st, err := os.Lstat(src); err != nil || !st.Mode().IsRegular() || exists(dest) {
		return false
	}
	in, err := os.Open(src)
	if err != nil {
		c.lost(name, err)
		return false
	}
	defer in.Close()
	if mode == 0 {
		mode = 0o644
		if st, err := in.Stat(); err == nil {
			mode = st.Mode().Perm() | 0o600
		}
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		c.failed(err)
		return false
	}
	tmp := dest + ".import"
	_ = os.Remove(tmp) // left by an import interrupted
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		c.failed(err)
		return false
	}
	defer os.Remove(tmp)
	from := &reader{r: in}
	_, err = io.Copy(out, from)
	if cerr := errors.Join(out.Sync(), out.Close()); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp, dest)
	}
	switch {
	case from.err != nil:
		c.lost(name, from.err)
	case err != nil:
		c.failed(err)
	default:
		return true
	}
	return false
}

// reader tells an error in reading from one in writing.
type reader struct {
	r   io.Reader
	err error
}

func (r *reader) Read(p []byte) (int, error) {
	n, err := r.r.Read(p)
	if err != nil && err != io.EOF {
		r.err = err
	}
	return n, err
}

// tree copies the files of a folder that are not there yet, and tells if there
// were any. Links stay behind, so that nothing outside it is read. A file mode
// of 0 is that of the file copied.
func (c *filling) tree(name string, dir, file fs.FileMode) bool {
	root := filepath.Join(c.from, name)
	if st, err := os.Lstat(root); err != nil || !st.IsDir() {
		return false
	}
	copied := false
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		rel, _ := filepath.Rel(c.from, path)
		if err != nil {
			c.lost(rel, err)
			return nil // the rest of it is skipped
		}
		switch {
		case d.IsDir():
			if err := os.MkdirAll(filepath.Join(c.to, rel), dir); err != nil {
				c.failed(err)
				return fs.SkipDir
			}
		case d.Type().IsRegular():
			copied = c.file(rel, file) || copied
		}
		return nil
	})
	return copied
}

// plugins copies the plugins that are not there, and what is missing of those
// whose copying was interrupted. One of another version is newer, and stays as
// it is: its files don't mix with these.
func (f FlutterImport) plugins(c *filling) bool {
	entries, err := os.ReadDir(filepath.Join(f.From, "plugins"))
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			c.lost("plugins", err)
		}
		return false
	}
	copied := false
	for _, e := range entries {
		name := filepath.Join("plugins", e.Name())
		if !e.IsDir() {
			if e.Type().IsRegular() {
				copied = c.file(name, 0) || copied
			}
			continue
		}
		const manifest = "plugin.json"
		there, err := readMap(filepath.Join(f.To, name, manifest))
		ours, _ := readMap(filepath.Join(f.From, name, manifest))
		if err != nil || there != nil && (ours == nil || there["version"] != ours["version"]) {
			continue
		}
		copied = c.tree(name, 0o755, 0) || copied
	}
	return copied
}

// FlutterSong is a song in Flutter's cache, with its record of it.
type FlutterSong struct {
	Key, File string
	Meta      map[string]any
	Size      int64
	Played    time.Time
}

// PendingAudio are the songs Flutter cached that are still to be taken over,
// the last played first; ok is false when that is done. They are many and
// large, so this is apart from Run, for the background.
func (f FlutterImport) PendingAudio() (songs []FlutterSong, ok bool) {
	var mark importMark
	if err := readJSON(filepath.Join(f.To, importedFile), &mark); err != nil || !mark.AudioPending || mark.From != f.From {
		return nil, false
	}
	root := filepath.Join(f.From, "cache")
	if prefs, _ := readMap(filepath.Join(f.From, "prefs.json")); prefs != nil {
		if d, _ := prefs["cacheDir"].(string); d != "" {
			root = d
		}
	}
	return flutterSongs(filepath.Join(root, "audio")), true
}

// AudioDone notes that the songs were taken over.
func (f FlutterImport) AudioDone() error {
	file := filepath.Join(f.To, importedFile)
	var mark importMark
	if err := readJSON(file, &mark); err != nil {
		return err
	}
	mark.AudioPending = false
	return writeJSON(file, mark)
}

func exists(path string) bool { _, err := os.Lstat(path); return err == nil }

func readMap(path string) (map[string]any, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return m, nil
}

// prefs turns Flutter's prefs into these, whose names differ in places.
// The cache folder stays Flutter's own.
// Prefs there are newer as a whole: what they lack may have been turned off.
func (f FlutterImport) prefs(c *filling) bool {
	dest := filepath.Join(f.To, "prefs.json")
	if exists(dest) {
		return false
	}
	m := c.object("prefs.json")
	if m == nil {
		return false
	}
	out := map[string]any{}
	for _, k := range []string{
		"volume", "muted", "musicFolders", "source", "cacheLimitBytes", "accountIds", "lang", "swatch",
		"libraryDefaultTab", "start", "homeLayout", "miniLyric", "keepRunning", "trackChangeNotification", "dynamicIsland",
		"dockArt", "shortcuts", "mcp", "disabledPlugins", "allowPrograms", "autoUpdatePlugins", "pluginOrigins",
	} {
		if v, ok := m[k]; ok {
			out[k] = v
		}
	}
	if v, ok := m["gainMode"]; ok {
		out["gain"] = v
	}
	if v, ok := m["eq"]; ok {
		out["equalizer"] = v
	}
	if _, ok := out["libraryDefaultTab"]; !ok {
		if s, _ := m["start"].(string); strings.HasPrefix(s, "/library/") {
			out["libraryDefaultTab"] = strings.TrimPrefix(s, "/library/")
		}
	}
	if err := writeJSON(dest, out); err != nil {
		c.failed(err)
		return false
	}
	return true
}

// queue turns Flutter's player.json into a queue and a place, unless there is a
// queue.
func (f FlutterImport) queue(c *filling) bool {
	s := NewSessionFile(f.To)
	if exists(s.queue) {
		return false
	}
	m := c.object("player.json")
	if m == nil {
		return false
	}
	var q Queue
	list, _ := m["tracks"].([]any)
	for _, x := range list {
		if j, ok := x.(map[string]any); ok {
			q.Tracks = append(q.Tracks, flutterTrack(j))
		}
	}
	if len(q.Tracks) == 0 {
		return false
	}
	if l, ok := m["unshuffled"].([]any); ok && m["shuffle"] == true {
		for _, x := range l {
			if n, ok := x.(float64); ok {
				q.Unshuffled = append(q.Unshuffled, int(n))
			}
		}
	}
	from, _ := m["from"].(string)
	name, _ := m["name"].(string)
	q.Origin = flutterOrigin(from, name)
	index, _ := m["index"].(float64)
	pos, _ := m["position"].(float64)
	p := Place{
		Index:    min(max(int(index), 0), len(q.Tracks)-1),
		Position: time.Duration(max(pos, 0) * float64(time.Second)),
		Shuffle:  m["shuffle"] == true,
		Repeat:   "all",
	}
	switch m["repeat"] {
	case false, "off":
		p.Repeat = "off"
	case "one":
		p.Repeat = "one"
	}
	// A place without a queue is from an import interrupted between the two,
	// or of a version that played nothing: only its repeat mode says something.
	var there Place
	if readJSON(s.place, &there) == nil && there.Repeat != "" {
		p.Repeat = there.Repeat
	}
	// The queue goes last: with it there, this does not run again.
	if err := s.SavePlace(p); err != nil {
		c.failed(err)
		return false
	}
	if err := s.SaveQueue(q); err != nil {
		c.failed(err)
		return false
	}
	return true
}

func flutterOrigin(from, name string) model.Origin {
	kind, place, _ := strings.Cut(from, ":")
	source, id, _ := strings.Cut(place, "/")
	if at, online := strings.CutPrefix(source, "@"); kind == "album" && online {
		source = at
	} else if kind == "album" { // one of the computer
		source, id = "", place
	}
	switch kind {
	case "album":
		return model.Origin{Kind: model.FromAlbum, Name: name, Source: source, ID: id}
	case "playlist":
		return model.Origin{Kind: model.FromPlaylist, Name: name, Source: source, ID: id}
	case "station":
		return model.Origin{Kind: model.FromStation, Name: name, Source: source, ID: id}
	case "search":
		return model.Origin{Kind: model.FromSearch}
	}
	return model.Origin{Kind: model.FromLibrary}
}

func flutterTrack(j map[string]any) *model.Track {
	s := func(m map[string]any, k string) string { v, _ := m[k].(string); return v }
	album, _ := j["album"].(map[string]any)
	if album == nil {
		album = map[string]any{}
	}
	t := &model.Track{
		Source: s(j, "source"), ID: s(j, "id"), Title: s(j, "name"), URL: s(j, "url"),
		Album:         model.AlbumRef{ID: s(album, "id"), Name: s(album, "name"), ContentRating: model.ParseContentRating(s(album, "contentRating"))},
		ContentRating: model.ParseContentRating(s(j, "contentRating")),
		Unavailable:   j["unavailable"] == true,
	}
	if d, ok := j["duration"].(float64); ok {
		t.Duration = time.Duration(d) * time.Millisecond
	}
	if a, ok := j["added"].(string); ok {
		t.Added, _ = time.Parse(time.RFC3339Nano, a)
	}
	list, _ := j["artists"].([]any)
	for _, x := range list {
		if a, ok := x.(map[string]any); ok {
			t.Artists = append(t.Artists, model.ArtistRef{ID: s(a, "id"), Name: s(a, "name")})
		}
	}
	// A local song's cover is a file in Flutter's cache, which the library
	// finds again; an online one keeps its link.
	if t.Source != model.SourceLocal {
		for _, m := range []map[string]any{album, j} {
			im, _ := m["images"].(map[string]any)
			set := model.ImageSet{Small: s(im, "small"), Medium: s(im, "medium"), Large: s(im, "large")}
			url := s(m, "imageUrl")
			if url == "" {
				url = set.Largest()
			}
			if url != "" {
				t.Cover, t.Images = url, set
				model.KnowImage(url, set)
				break
			}
		}
	}
	return t
}

// flutterSongs are the songs in a cache of Flutter's, by the record beside
// each, the last played first.
func flutterSongs(dir string) []FlutterSong {
	var songs []FlutterSong
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() || filepath.Ext(path) != ".json" {
			return nil
		}
		m, err := readMap(path)
		if err != nil || m == nil {
			return nil
		}
		key, _ := m["key"].(string)
		file, _ := m["file"].(string)
		if key == "" || file == "" || file != filepath.Base(file) {
			return nil
		}
		audio := filepath.Join(filepath.Dir(path), file)
		st, err := os.Lstat(audio)
		if err != nil || !st.Mode().IsRegular() {
			return nil
		}
		songs = append(songs, FlutterSong{Key: key, File: audio, Meta: m, Size: st.Size(), Played: st.ModTime()})
		return nil
	})
	slices.SortStableFunc(songs, func(a, b FlutterSong) int { return b.Played.Compare(a.Played) })
	return songs
}

// KeepPrivate lets only the user read the sign-ins and tokens in a data folder
// that an earlier version left open to others.
func KeepPrivate(dataDir string) {
	for name, mode := range map[string]fs.FileMode{"plugin-data": 0o700, "prefs.json": 0o600} {
		path := filepath.Join(dataDir, name)
		if st, err := os.Lstat(path); err == nil && st.Mode()&fs.ModeSymlink == 0 && st.Mode().Perm()&0o077 != 0 {
			_ = os.Chmod(path, mode)
		}
	}
}
