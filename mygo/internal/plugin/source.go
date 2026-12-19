package plugin

import (
	"encoding/json"
	"errors"
	"log"
	"maps"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// Op names a source capability; a plugin has one by exporting a function of
// that name.
type Op = string

const (
	OpSignIn             Op = "signIn"
	OpSignOut            Op = "signOut"
	OpAccount            Op = "account"
	OpTestConnection     Op = "testConnection"
	OpProfile            Op = "profile"
	OpHome               Op = "home"
	OpBrowse             Op = "browse"
	OpSearch             Op = "search"
	OpSuggest            Op = "suggest"
	OpHotSearches        Op = "hotSearches"
	OpLibrary            Op = "library"
	OpRecent             Op = "recent"
	OpPlayed             Op = "played"
	OpLiked              Op = "liked"
	OpIsLiked            Op = "isLiked"
	OpLike               Op = "like"
	OpAlbum              Op = "album"
	OpArtist             Op = "artist"
	OpSaveAlbum          Op = "saveAlbum"
	OpFollowedArtists    Op = "followedArtists"
	OpFollowArtist       Op = "followArtist"
	OpSavedAlbums        Op = "savedAlbums"
	OpPlaylists          Op = "playlists"
	OpPlaylist           Op = "playlist"
	OpSavePlaylist       Op = "savePlaylist"
	OpCreatePlaylist     Op = "createPlaylist"
	OpRenamePlaylist     Op = "renamePlaylist"
	OpDeletePlaylist     Op = "deletePlaylist"
	OpAddToPlaylist      Op = "addToPlaylist"
	OpRemoveFromPlaylist Op = "removeFromPlaylist"
	OpMovePlaylistTrack  Op = "movePlaylistTrack"
	OpLookupLyrics       Op = "lookupLyrics"
	OpLyrics             Op = "lyrics"
	OpStream             Op = "stream"
	OpSimilar            Op = "similar"
	OpStation            Op = "station"
	OpDislike            Op = "dislike"
	OpTrackMenu          Op = "trackMenu"
	OpMenuAction         Op = "menuAction"
	OpComments           Op = "comments"
	OpPostComment        Op = "postComment"
	OpLikeComment        Op = "likeComment"
	OpNowPlaying         Op = "nowPlaying"
	OpScrobble           Op = "scrobble"
	OpPlayEnded          Op = "playEnded"
	OpPlayback           Op = "playback"
	OpLyricsChanged      Op = "lyricsChanged"
)

// KnownOps are the ops the app uses; other exports are the plugin's own.
var KnownOps = []Op{OpSignIn, OpSignOut, OpAccount, OpTestConnection, OpProfile, OpHome, OpBrowse,
	OpSearch, OpHotSearches, OpSuggest, OpLibrary, OpRecent, OpPlayed, OpLiked, OpIsLiked, OpLike,
	OpAlbum, OpArtist, OpSaveAlbum, OpFollowedArtists, OpFollowArtist, OpSavedAlbums, OpPlaylists, OpPlaylist,
	OpSavePlaylist, OpCreatePlaylist, OpRenamePlaylist, OpDeletePlaylist, OpAddToPlaylist,
	OpRemoveFromPlaylist, OpMovePlaylistTrack, OpLyrics, OpLookupLyrics, OpStream, OpSimilar, OpStation, OpDislike,
	OpTrackMenu, OpMenuAction, OpComments, OpPostComment, OpLikeComment, OpNowPlaying, OpScrobble,
	OpPlayEnded, OpPlayback, OpLyricsChanged}

// CallTrace is one call for the diagnostics page: never its arguments or
// what it returned.
type CallTrace struct {
	Op       string
	Started  time.Time
	Duration time.Duration
	OK       bool
	Err      error  // why it failed
	Error    string // the same in words, for the log
	Detail   string
}

// SourceOptions set up a plugin source.
type SourceOptions struct {
	DataRoot      string // a plugin keeps its data in DataRoot/<id>
	AllowPrograms bool
	Language      string
	AppVersion    string // to check minAppVersion; empty skips the check
	Log           func(level, message string)
	Slice         time.Duration                                // how long JS may run at once; 0 is the default
	LogFor        func(dir string) func(level, message string) // StartAll's Log per plugin
	Ask           func(s *Source, op string, args map[string]any) (any, error)
	// Closing is told when a plugin closes or fails to load, so what it asked
	// of the app can be dropped.
	Closing func(s *Source)
}

// Source is a plugin as a music source.
type Source struct {
	man     *Manifest
	dir     string
	dataDir string
	rt      *Runtime
	ops     []Op

	mu       sync.Mutex
	saving   sync.Mutex // one settings.json write at a time
	settings map[string]string
	trace    func(CallTrace)
	stopped  *Error
	onStop   func(*Source)
	closing  func(*Source)
	closed   bool
	done     chan struct{}
}

// StartSource reads the plugin in dir and starts it.
func StartSource(dir string, o SourceOptions) (*Source, error) {
	text, err := os.ReadFile(filepath.Join(dir, "plugin.json"))
	if err != nil {
		return nil, &model.SourceError{Kind: model.SourceSetup, Source: filepath.Base(dir), Cause: &Fault{Kind: NoManifestFile, Value: filepath.Base(dir)}, Detail: err.Error()}
	}
	m, err := ParseManifest(text)
	if err != nil {
		return nil, &model.SourceError{Kind: model.SourceSetup, Source: filepath.Base(dir), Cause: err}
	}
	if m.MinAppVersion != "" && o.AppVersion != "" && CompareVersions(o.AppVersion, m.MinAppVersion) < 0 {
		return nil, &model.SourceError{Kind: model.SourceSetup, Source: m.Info.Name,
			Cause: &Fault{AppTooOld, m.Info.Name, m.MinAppVersion}, Detail: "minAppVersion " + m.MinAppVersion}
	}
	s := &Source{man: m, dir: dir, dataDir: filepath.Join(o.DataRoot, m.ID()), settings: map[string]string{}, closing: o.Closing, done: make(chan struct{})}
	for _, x := range m.Info.Settings {
		if x.Key != "" && x.Default != "" {
			s.settings[x.Key] = x.Default
		}
	}
	maps.Copy(s.settings, readSettings(s.dataDir))
	opts := Options{
		Manifest: m, Dir: dir, DataDir: s.dataDir, Settings: s.settings, Language: o.Language,
		Log: o.Log, Slice: o.Slice, AllowPrograms: o.AllowPrograms && len(m.Process) > 0,
		OnBroken: func(why *Error) { s.stop(why) },
	}
	if o.Ask != nil {
		opts.Ask = func(op string, a map[string]any) (any, error) { return o.Ask(s, op, a) }
	}
	rt, err := Start(opts)
	if err != nil {
		return nil, &model.SourceError{Kind: model.SourceSetup, Source: m.Info.Name, Cause: err}
	}
	exports, err := rt.Load()
	if err != nil {
		rt.CloseUI()
		if o.Closing != nil {
			o.Closing(s)
		}
		rt.Close()
		e := &model.SourceError{Kind: model.SourceSetup, Source: m.Info.Name, Cause: err}
		var pe *Error
		if errors.As(err, &pe) {
			e.Detail = pe.Stack
			if pe.Reason == Thrown {
				e.Reason, e.Cause = pe.Message, nil
			}
		}
		return nil, e
	}
	for _, x := range exports {
		if slices.Contains(KnownOps, x) {
			s.ops = append(s.ops, x)
		}
	}
	s.rt = rt
	return s, nil
}

func readSettings(dataDir string) map[string]string {
	file := filepath.Join(dataDir, "settings.json")
	b, err := os.ReadFile(file)
	if err != nil {
		return nil
	}
	var j map[string]any
	if json.Unmarshal(b, &j) != nil {
		setAside(file)
		return nil
	}
	out := map[string]string{}
	for k, v := range j {
		out[k] = str(v)
	}
	return out
}

// SavedSettings are the settings saved of a plugin that isn't running.
func SavedSettings(dataRoot, id string) map[string]string {
	return readSettings(filepath.Join(dataRoot, id))
}

// SaveSettings changes the settings saved of a plugin that isn't running. Others
// it has stay.
func SaveSettings(dataRoot, id string, values map[string]string) error {
	dir := filepath.Join(dataRoot, id)
	all := readSettings(dir)
	changed := false
	for k, v := range values {
		old, ok := all[k]
		changed = changed || !ok || old != v
	}
	if !changed {
		return nil
	}
	if all == nil {
		all = map[string]string{}
	}
	maps.Copy(all, values)
	b, err := json.Marshal(all)
	if err != nil {
		return err
	}
	return writePrivate(filepath.Join(dir, "settings.json"), b)
}

// Manifest is the plugin's plugin.json.
func (s *Source) Manifest() *Manifest { return s.man }

// Info describes the source.
func (s *Source) Info() model.SourceInfo { return s.man.Info }

// ID is the source's id, the plugin's.
func (s *Source) ID() string { return s.man.ID() }

// Dir is the plugin folder.
func (s *Source) Dir() string { return s.dir }

// Ops are the known ops the plugin exports.
func (s *Source) Ops() []Op { return s.ops }

// Can reports whether the source does op. An op tied to a boolean setting
// that is off counts as missing.
func (s *Source) Can(op Op) bool {
	if !slices.Contains(s.ops, op) {
		return false
	}
	for _, x := range s.man.Info.Settings {
		if x.Type == "boolean" && x.Op == op && s.Setting(x.Key) != "true" {
			return false
		}
	}
	return true
}

// SearchKinds are the result categories the source searches.
func (s *Source) SearchKinds() []model.SearchKind {
	if !s.Can(OpSearch) {
		return nil
	}
	if len(s.man.Info.SearchKinds) > 0 {
		return s.man.Info.SearchKinds
	}
	kinds := []model.SearchKind{model.SearchTracks}
	for op, k := range map[Op]model.SearchKind{OpAlbum: model.SearchAlbums, OpArtist: model.SearchArtists, OpPlaylist: model.SearchPlaylists} {
		if s.Can(op) {
			kinds = append(kinds, k)
		}
	}
	sort.SliceStable(kinds, func(i, j int) bool {
		return slices.Index(model.SearchKinds, kinds[i]) < slices.Index(model.SearchKinds, kinds[j])
	})
	return kinds
}

// Translate gives a text of the plugin's in the app's language.
func (s *Source) Translate(language, text string) string { return Translate(s.dir, language, text) }

// SetLanguage tells the plugin the app's language.
func (s *Source) SetLanguage(tag string) { s.rt.SetLanguage(tag) }

// OnTrace has each call reported.
func (s *Source) OnTrace(f func(CallTrace)) {
	s.mu.Lock()
	s.trace = f
	s.mu.Unlock()
}

// OnStopped is called when the plugin is disabled for running away or out of
// memory; not when it is closed.
func (s *Source) OnStopped(f func(*Source)) {
	s.mu.Lock()
	s.onStop = f
	s.mu.Unlock()
}

// Running reports whether this particular plugin instance still accepts work.
func (s *Source) Running() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.closed && s.stopped == nil
}

// Done is closed when this instance stops accepting work.
func (s *Source) Done() <-chan struct{} { return s.done }

// Stopped is why the plugin was disabled, or nil.
func (s *Source) Stopped() *Error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stopped
}

func (s *Source) stop(why *Error) {
	s.mu.Lock()
	if s.stopped != nil || s.closed {
		s.mu.Unlock()
		return
	}
	s.stopped = why
	close(s.done)
	f := s.onStop
	s.mu.Unlock()
	if f != nil {
		f(s)
	}
}

// Setting is a setting's value.
func (s *Source) Setting(key string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.settings[key]
}

// SetSetting saves a setting.
func (s *Source) SetSetting(key, value string) error {
	// One write at a time, so the last setting saved is the last written.
	s.saving.Lock()
	defer s.saving.Unlock()
	s.mu.Lock()
	s.settings[key] = value
	b, _ := json.Marshal(s.settings)
	s.mu.Unlock()
	s.rt.SetSetting(key, value)
	return writePrivate(filepath.Join(s.dataDir, "settings.json"), b)
}

// Close stops the plugin.
func (s *Source) Close() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	if s.stopped == nil {
		close(s.done)
	}
	s.mu.Unlock()
	s.rt.CloseUI()
	if s.closing != nil {
		s.closing(s)
	}
	s.rt.Close()
}

func (s *Source) fault(kind model.SourceErrorKind, op string, what FaultKind, detail string) *model.SourceError {
	return &model.SourceError{Kind: kind, Source: s.man.Info.Name, Op: op, Cause: &Fault{what, s.man.Info.Name, op}, Detail: detail}
}

func (s *Source) failure(kind model.SourceErrorKind, op, reason, detail string) *model.SourceError {
	return &model.SourceError{Kind: kind, Source: s.man.Info.Name, Op: op, Reason: reason, Detail: detail}
}

// Invoke calls one of the plugin's functions and gives its JSON value.
func (s *Source) Invoke(op string, params map[string]any) (any, error) {
	started := time.Now()
	s.mu.Lock()
	closed := s.closed
	s.mu.Unlock()
	var v any
	var err error
	if closed {
		err = s.fault(model.SourceStopped, op, Stopped, "")
	} else {
		var raw json.RawMessage
		raw, err = s.rt.Call(op, params)
		if err == nil {
			v = decode(raw)
		} else {
			err = s.sourceError(op, err)
		}
	}
	s.traceCall(op, started, err)
	return v, err
}

func (s *Source) sourceError(op string, err error) error {
	var pe *Error
	if !errors.As(err, &pe) {
		return s.failure(model.SourceFailed, op, err.Error(), "")
	}
	if pe.Reason != Thrown {
		kind := model.SourceFailed
		if pe.Reason == Closed || pe.Reason == Runaway || pe.Reason == OutOfMemory {
			kind = model.SourceStopped
		}
		return &model.SourceError{Kind: kind, Source: s.man.Info.Name, Op: op, Cause: pe, Detail: pe.Stack}
	}
	kind := map[string]model.SourceErrorKind{"signIn": model.SourceSignIn, "setup": model.SourceSetup,
		"unavailable": model.SourceUnavailable, "unsupported": model.SourceUnsupported}[pe.Code]
	return s.failure(kind, op, pe.Message, pe.Stack)
}

func (s *Source) traceCall(op string, started time.Time, err error) {
	s.mu.Lock()
	f := s.trace
	s.mu.Unlock()
	if f == nil {
		return
	}
	t := CallTrace{Op: op, Started: started, Duration: time.Since(started), OK: err == nil}
	var se *model.SourceError
	if errors.As(err, &se) {
		t.Detail = se.Detail
	}
	t.Err = err
	f(t)
}

func (s *Source) call(op string, params map[string]any) (any, error) {
	s.mu.Lock()
	closed := s.closed
	s.mu.Unlock()
	if !closed && !s.Can(op) {
		return nil, s.fault(model.SourceUnsupported, op, NoSuchOp, "")
	}
	return s.Invoke(op, params)
}

func (s *Source) object(op string, params map[string]any) (obj, error) {
	v, err := s.call(op, params)
	if err != nil {
		return nil, err
	}
	if m, ok := v.(map[string]any); ok {
		return m, nil
	}
	return nil, s.fault(model.SourceFailed, op, NoObject, "")
}

func (s *Source) list(op string, params map[string]any) ([]any, error) {
	v, err := s.call(op, params)
	if err != nil || v == nil {
		return nil, err
	}
	if l, ok := v.([]any); ok {
		return l, nil
	}
	return nil, s.fault(model.SourceFailed, op, NoArray, "")
}

// TestConnection checks unsaved settings and gives the plugin's message.
func (s *Source) TestConnection(settings map[string]string) (string, error) {
	m := map[string]any{}
	for k, v := range settings {
		m[k] = v
	}
	v, err := s.call(OpTestConnection, map[string]any{"settings": m})
	if err != nil {
		return "", err
	}
	if t, ok := v.(string); ok {
		return t, nil
	}
	return str(asObj(v)["message"]), nil
}

func (s *Source) account(op Op) (*model.Account, error) {
	v, err := s.call(op, nil)
	if j, ok := v.(map[string]any); ok && err == nil {
		img, images := imageOf(j)
		return &model.Account{ID: str(j["id"]), Name: str(j["name"]), Image: img, Images: images}, nil
	}
	return nil, err
}

// SignIn signs the user in, giving who it is.
func (s *Source) SignIn() (*model.Account, error) { return s.account(OpSignIn) }

// Account is who is signed in, or nil.
func (s *Source) Account() (*model.Account, error) { return s.account(OpAccount) }

// SignOut signs the user out.
func (s *Source) SignOut() error { _, err := s.call(OpSignOut, nil); return err }

// Profile is the page of who is signed in.
func (s *Source) Profile() (*model.Profile, error) {
	j, err := s.object(OpProfile, nil)
	if err != nil {
		return nil, err
	}
	return s.profile(j), nil
}

// Home is the source's home page.
func (s *Source) Home() (*model.Browse, error) {
	j, err := s.object(OpHome, nil)
	if err != nil {
		return nil, err
	}
	return s.browse(j), nil
}

// Browse is a page of the source's explore section; "" is its first.
func (s *Source) Browse(page string) (*model.Browse, error) {
	j, err := s.object(OpBrowse, map[string]any{"page": page})
	if err != nil {
		return nil, err
	}
	return s.browse(j), nil
}

// Search finds things of a kind.
func (s *Source) Search(query string, kind model.SearchKind, offset int) (*model.SearchResult, error) {
	j, err := s.object(OpSearch, map[string]any{"query": query, "kind": string(kind), "offset": offset})
	if err != nil {
		return nil, err
	}
	return s.searchResult(j), nil
}

// Library is a page of the user's saved things of a kind.
func (s *Source) Library(kind model.SearchKind, offset int) (*model.SearchResult, error) {
	j, err := s.object(OpLibrary, map[string]any{"kind": string(kind), "offset": offset})
	if err != nil {
		return nil, err
	}
	return s.searchResult(j), nil
}

// Suggest completes a search query.
func (s *Source) Suggest(query string) ([]string, error) {
	v, err := s.call(OpSuggest, map[string]any{"query": query})
	var out []string
	if l, ok := v.([]any); ok {
		for _, x := range l {
			if x != nil {
				out = append(out, str(x))
			}
		}
	}
	return out, err
}

// HotSearches are trending searches.
func (s *Source) HotSearches() ([]model.HotSearch, error) {
	v, err := s.call(OpHotSearches, map[string]any{})
	var out []model.HotSearch
	l, _ := v.([]any)
	for _, x := range l {
		switch x := x.(type) {
		case map[string]any:
			if w := str(x["word"]); w != "" {
				out = append(out, model.HotSearch{Word: w, Hint: str(x["hint"])})
			}
		case string:
			if x != "" {
				out = append(out, model.HotSearch{Word: x})
			}
		}
	}
	return out, err
}

func (s *Source) trackList(op Op, params map[string]any) ([]*model.Track, error) {
	l, err := s.list(op, params)
	if err != nil {
		return nil, err
	}
	return s.tracks(l), nil
}

// Recent are the songs played lately.
func (s *Source) Recent() ([]*model.Track, error) { return s.trackList(OpRecent, nil) }

// Similar are songs like a song.
func (s *Source) Similar(id string) ([]*model.Track, error) {
	return s.trackList(OpSimilar, map[string]any{"id": id})
}

// Liked is a page of the songs the user liked.
func (s *Source) Liked(offset int) (*model.TrackPage, error) {
	j, err := s.object(OpLiked, map[string]any{"offset": offset})
	if err != nil {
		return nil, err
	}
	return &model.TrackPage{Tracks: s.tracks(j["tracks"]), More: j["more"] == true}, nil
}

// IsLiked tells which songs the user liked.
func (s *Source) IsLiked(ids []string) (map[string]bool, error) {
	v, err := s.call(OpIsLiked, map[string]any{"ids": ids})
	out := map[string]bool{}
	switch v := v.(type) {
	case map[string]any:
		for k, x := range v {
			out[k] = x == true
		}
	case []any:
		for i := 0; i < len(ids) && i < len(v); i++ {
			out[ids[i]] = v[i] == true
		}
	}
	return out, err
}

// Like likes a song, or unlikes it.
func (s *Source) Like(id string, on bool) error {
	_, err := s.call(OpLike, map[string]any{"id": id, "on": on})
	return err
}

// Played tells the source a song was played; failures don't matter.
func (s *Source) Played(t *model.Track) {
	if s.Can(OpPlayed) {
		_, _ = s.Invoke(OpPlayed, map[string]any{"id": t.ID})
	}
}

// Album is an album with its songs.
func (s *Source) Album(id string) (*model.AlbumPage, error) {
	j, err := s.object(OpAlbum, map[string]any{"id": id})
	if err != nil {
		return nil, err
	}
	return &model.AlbumPage{Album: s.album(asObj(j["album"])), Tracks: s.tracks(j["tracks"])}, nil
}

// Artist is an artist's page.
func (s *Source) Artist(id string) (*model.ArtistPage, error) {
	j, err := s.object(OpArtist, map[string]any{"id": id})
	if err != nil {
		return nil, err
	}
	return &model.ArtistPage{Artist: s.artist(asObj(j["artist"])), Tracks: s.tracks(j["tracks"]),
		Albums: s.albums(j["albums"]), Related: s.artists(j["related"])}, nil
}

// SaveAlbum saves an album to the library, or removes it.
func (s *Source) SaveAlbum(id string, on bool) error {
	_, err := s.call(OpSaveAlbum, map[string]any{"id": id, "on": on})
	return err
}

// SavedAlbums is a page of the albums the user saved: an array, which goes on
// until one is empty, or an object that tells whether there are more.
func (s *Source) SavedAlbums(offset int) (albums []*model.Album, more bool, err error) {
	v, err := s.call(OpSavedAlbums, map[string]any{"offset": offset})
	if err != nil || v == nil {
		return nil, false, err
	}
	switch v := v.(type) {
	case []any:
		return s.albums(v), len(v) > 0, nil
	case map[string]any:
		return s.albums(v["albums"]), v["more"] == true, nil
	}
	return nil, false, s.fault(model.SourceFailed, OpSavedAlbums, NoArray, "")
}

// FollowedArtists reads the user's follows, never the source's catalog artists.
func (s *Source) FollowedArtists(offset int) ([]*model.Artist, bool, error) {
	v, err := s.call(OpFollowedArtists, map[string]any{"offset": offset, "limit": 50})
	if err != nil {
		return nil, false, err
	}
	var items []any
	var more bool
	switch v := v.(type) {
	case []any:
		items, more = v, len(v) > 0
	case map[string]any:
		var ok bool
		items, ok = v["artists"].([]any)
		if !ok {
			return nil, false, s.fault(model.SourceFailed, OpFollowedArtists, NoArray, "")
		}
		more = v["more"] == true
	default:
		return nil, false, s.fault(model.SourceFailed, OpFollowedArtists, NoArray, "")
	}
	artists := s.artists(items)
	for _, a := range artists {
		a.Following = true
	}
	return artists, more, nil
}

// FollowArtist follows an artist, or stops.
func (s *Source) FollowArtist(id string, on bool) error {
	_, err := s.call(OpFollowArtist, map[string]any{"id": id, "on": on})
	return err
}

// Playlists are the user's playlists.
func (s *Source) Playlists() ([]*model.Playlist, error) {
	l, err := s.list(OpPlaylists, nil)
	if err != nil {
		return nil, err
	}
	return s.playlists(l), nil
}

// Playlist is a playlist with its songs.
func (s *Source) Playlist(id string) (*model.PlaylistDetail, error) {
	j, err := s.object(OpPlaylist, map[string]any{"id": id})
	if err != nil {
		return nil, err
	}
	d := &model.PlaylistDetail{Playlist: *s.playlist(j)}
	for _, t := range objs(j["tracks"]) {
		d.Rows = append(d.Rows, model.PlaylistRow{Track: s.track(t), Added: timeOf(t["added"])})
	}
	return d, nil
}

// SavePlaylist saves someone's playlist to the library, or removes it.
func (s *Source) SavePlaylist(id string, on bool) error {
	_, err := s.call(OpSavePlaylist, map[string]any{"id": id, "on": on})
	return err
}

// CreatePlaylist makes a playlist.
func (s *Source) CreatePlaylist(name string) (*model.Playlist, error) {
	j, err := s.object(OpCreatePlaylist, map[string]any{"name": name})
	if err != nil {
		return nil, err
	}
	return s.playlist(j), nil
}

// RenamePlaylist renames a playlist.
func (s *Source) RenamePlaylist(id, name string) error {
	_, err := s.call(OpRenamePlaylist, map[string]any{"id": id, "name": name})
	return err
}

// DeletePlaylist deletes a playlist.
func (s *Source) DeletePlaylist(id string) error {
	_, err := s.call(OpDeletePlaylist, map[string]any{"id": id})
	return err
}

// AddToPlaylist adds songs to a playlist.
func (s *Source) AddToPlaylist(id string, trackIDs []string) error {
	_, err := s.call(OpAddToPlaylist, map[string]any{"id": id, "trackIds": trackIDs})
	return err
}

// RemoveFromPlaylist takes songs off a playlist.
func (s *Source) RemoveFromPlaylist(id string, trackIDs []string) error {
	_, err := s.call(OpRemoveFromPlaylist, map[string]any{"id": id, "trackIds": trackIDs})
	return err
}

// MovePlaylistTrack moves a playlist's song from one place to another.
func (s *Source) MovePlaylistTrack(id string, from, to int) error {
	_, err := s.call(OpMovePlaylistTrack, map[string]any{"id": id, "from": from, "to": to})
	return err
}

// Lyrics are a song's lyrics.
func (s *Source) Lyrics(id string) (*model.Lyrics, error) {
	j, err := s.object(OpLyrics, map[string]any{"id": id})
	if err != nil {
		return nil, err
	}
	return lyricsOf(j), nil
}

// Comments is a page of a song's comments, sorted "hot" or "new".
func (s *Source) Comments(id, sort string, offset int) (*model.CommentPage, error) {
	j, err := s.object(OpComments, map[string]any{"id": id, "sort": sort, "offset": offset})
	if err != nil {
		return nil, err
	}
	p := &model.CommentPage{Total: intOf(j["total"]), More: j["more"] == true}
	for _, c := range objs(j["comments"]) {
		p.Comments = append(p.Comments, s.comment(c))
	}
	return p, nil
}

// TrackMenu is what the plugin adds to the menu of t, shown in playlist.
func (s *Source) TrackMenu(t *model.Track, playlist string) (*model.TrackMenu, error) {
	v, err := s.call(OpTrackMenu, map[string]any{"track": trackJSON(t), "playlist": playlist})
	if err != nil {
		return nil, err
	}
	m := &model.TrackMenu{}
	items := v
	if j, ok := v.(map[string]any); ok {
		items = j["items"]
		if hide, ok := j["hide"].([]any); ok {
			for _, h := range hide {
				m.Hide = append(m.Hide, str(h))
			}
		}
	}
	for _, e := range objs(items) {
		m.Items = append(m.Items, model.MenuEntry{ID: str(e["id"]), Title: str(e["title"]), Icon: str(e["icon"]), Danger: e["danger"] == true})
	}
	return m, nil
}

// MenuAction runs the item id the plugin added to the menu of t.
func (s *Source) MenuAction(id string, t *model.Track, playlist string) (*model.MenuResult, error) {
	v, err := s.call(OpMenuAction, map[string]any{"id": id, "track": trackJSON(t), "playlist": playlist})
	if err != nil {
		return nil, err
	}
	r := &model.MenuResult{}
	if j, ok := v.(map[string]any); ok {
		r.Toast, r.Copy, r.Name = str(j["toast"]), str(j["copy"]), str(j["name"])
		if o, ok := j["open"].(map[string]any); ok {
			r.OpenKind, r.OpenID = str(o["kind"]), str(o["id"])
		}
		r.Tracks = s.tracks(j["tracks"])
		if st, ok := j["station"].(map[string]any); ok {
			r.Station, r.Seed = str(st["id"]), str(st["seed"])
		}
	}
	return r, nil
}

// Station are the next songs of a station, after the song seed, or its first
// with "".
func (s *Source) Station(id, seed string) (*model.TrackPage, error) {
	j, err := s.object(OpStation, map[string]any{"id": id, "seed": seed})
	if err != nil {
		return nil, err
	}
	return &model.TrackPage{Tracks: s.tracks(j["tracks"]), More: j["more"] == true}, nil
}

// Dislike tells the station that played song id to play it less.
func (s *Source) Dislike(id, station string) error {
	_, err := s.call(OpDislike, map[string]any{"id": id, "station": station})
	return err
}

// PostComment comments on a song, replying to a comment when replyTo is set.
func (s *Source) PostComment(id, text, replyTo string) (*model.Comment, error) {
	v, err := s.call(OpPostComment, map[string]any{"id": id, "text": text, "replyTo": replyTo})
	if j, ok := v.(map[string]any); ok && err == nil {
		return s.comment(j), nil
	}
	return nil, err
}

// LikeComment likes a comment, or unlikes it.
func (s *Source) LikeComment(id, commentID string, on bool) error {
	_, err := s.call(OpLikeComment, map[string]any{"id": id, "commentId": commentID, "on": on})
	return err
}

// NowPlaying tells the source what plays.
func (s *Source) NowPlaying(t *model.Track) error {
	_, err := s.call(OpNowPlaying, map[string]any{"track": trackJSON(t)})
	return err
}

// Scrobble tells the source a song was listened to.
func (s *Source) Scrobble(t *model.Track, started time.Time, played time.Duration) error {
	return s.listen(OpScrobble, t, started, played)
}

// PlayEnded tells the source how much of the completed play was heard.
func (s *Source) PlayEnded(t *model.Track, started time.Time, played time.Duration) error {
	return s.listen(OpPlayEnded, t, started, played)
}

func (s *Source) listen(op Op, t *model.Track, started time.Time, played time.Duration) error {
	_, err := s.call(op, map[string]any{"track": trackJSON(t),
		"startedAt": started.UTC().Format("2006-01-02T15:04:05.000Z"), "played": played.Milliseconds()})
	return err
}

// Playback tells the source the player's state.
func (s *Source) Playback(t *model.Track, playing bool, position time.Duration) error {
	var track any
	if t != nil {
		track = trackJSON(t)
	}
	_, err := s.call(OpPlayback, map[string]any{"track": track, "playing": playing, "position": position.Milliseconds()})
	return err
}

// LyricsChanged tells the plugin of the lyrics of the song playing, as
// PlayerLyrics writes them.
func (s *Source) LyricsChanged(answer map[string]any) error {
	_, err := s.call(OpLyricsChanged, answer)
	return err
}

// Stream is where to play a song from: a web address, or a file of the
// plugin's own.
func (s *Source) Stream(id, quality string) (*model.AudioStream, error) {
	j, err := s.object(OpStream, map[string]any{"id": id, "quality": quality})
	if err != nil {
		return nil, err
	}
	st := &model.AudioStream{URL: str(j["url"]), Type: str(j["type"]), Quality: str(j["quality"]),
		BitRate: intOf(j["bitRate"]), Size: intOf(j["size"]), Peak: floatOf(j["peak"]), Gain: floatOf(j["gain"]),
		AlbumPeak: floatOf(j["albumPeak"]), AlbumGain: floatOf(j["albumGain"])}
	if h, ok := j["headers"].(map[string]any); ok {
		st.Headers = map[string]string{}
		for k, v := range h {
			st.Headers[k] = str(v)
		}
	}
	u, err := url.Parse(st.URL)
	ok := err == nil && (u.Scheme == "http" || u.Scheme == "https" || u.Scheme == "file" && s.ownsFile(u))
	if !ok {
		return nil, s.fault(model.SourceFailed, OpStream, BadStream, st.URL)
	}
	if v, present := j["expiresAt"]; present && v != nil && u.Scheme != "file" {
		ms, ok := v.(float64)
		if !ok || ms <= 0 || ms > (1<<53)-1 || math.Trunc(ms) != ms {
			log.Printf("plugin: %s: invalid stream expiresAt", s.ID())
		} else {
			st.ExpiresAt = time.UnixMilli(int64(ms))
		}
	}
	return st, nil
}

// ownsFile reports whether a file is in the plugin's folder or data folder.
func (s *Source) ownsFile(u *url.URL) bool {
	real, err := filepath.EvalSymlinks(model.FilePath(u))
	if err != nil {
		return false
	}
	for _, d := range []string{s.dir, s.dataDir} {
		if r, err := filepath.EvalSymlinks(d); err == nil && within(r, real) {
			return true
		}
	}
	return false
}

// CompareVersions compares dotted versions number by number, ignoring
// anything after a - or +.
func CompareVersions(a, b string) int {
	parts := func(v string) []int {
		v = strings.TrimPrefix(strings.TrimSpace(v), "v")
		if i := strings.IndexAny(v, "-+"); i >= 0 {
			v = v[:i]
		}
		var out []int
		for _, p := range strings.Split(v, ".") {
			out = append(out, intOf(p))
		}
		return out
	}
	pa, pb := parts(a), parts(b)
	for i := range max(len(pa), len(pb)) {
		var x, y int
		if i < len(pa) {
			x = pa[i]
		}
		if i < len(pb) {
			y = pb[i]
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}

// StartAll starts the plugins in root's folders, in name order. A broken
// plugin or a second one with an id fails alone; failed has the reasons by
// folder. Disabled plugins aren't started: skipped has their manifests.
func StartAll(root string, o SourceOptions, disabled map[string]bool, allowPrograms map[string]bool) (started []*Source, failed map[string]*model.SourceError, skipped map[string]*Manifest) {
	failed, skipped = map[string]*model.SourceError{}, map[string]*Manifest{}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, failed, skipped
	}
	var dirs []string
	for _, e := range entries {
		if (e.IsDir() || e.Type()&os.ModeSymlink != 0) && !strings.HasPrefix(e.Name(), ".") {
			dirs = append(dirs, filepath.Join(root, e.Name()))
		}
	}
	sort.Strings(dirs)
	ids := map[string]bool{}
	for _, dir := range dirs {
		id := IDIn(dir)
		if disabled[id] {
			if text, err := os.ReadFile(filepath.Join(dir, "plugin.json")); err == nil {
				if m, err := ParseManifest(text); err == nil && !ids[m.ID()] {
					ids[m.ID()] = true
					skipped[dir] = m
					continue
				}
			}
		}
		so := o
		so.AllowPrograms = allowPrograms[id]
		if o.LogFor != nil {
			so.Log = o.LogFor(dir)
		}
		s, err := StartSource(dir, so)
		if err != nil {
			var se *model.SourceError
			if !errors.As(err, &se) {
				se = &model.SourceError{Kind: model.SourceSetup, Cause: err}
			}
			failed[dir] = se
			continue
		}
		if ids[s.ID()] {
			s.Close()
			failed[dir] = &model.SourceError{Kind: model.SourceSetup, Source: s.Info().Name, Cause: &Fault{DuplicateID, s.Info().Name, s.ID()}}
			continue
		}
		ids[s.ID()] = true
		started = append(started, s)
	}
	return started, failed, skipped
}

// IDIn is the id in a folder's plugin.json, or the folder's name.
func IDIn(dir string) string {
	if b, err := os.ReadFile(filepath.Join(dir, "plugin.json")); err == nil {
		var j map[string]any
		if json.Unmarshal(b, &j) == nil {
			if id, ok := j["id"].(string); ok {
				return id
			}
		}
	}
	return filepath.Base(dir)
}
