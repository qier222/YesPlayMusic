package platform

import (
	"encoding/json"
	"path/filepath"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// Prefs is what the app remembers of the user's choices.
type Prefs struct {
	Volume float64 `json:"volume"`
	Muted  bool    `json:"muted"`
	// MusicFolders are scanned for music. Null means the default ones.
	MusicFolders []string        `json:"musicFolders"`
	Gain         model.GainMode  `json:"gain"`
	Equalizer    model.Equalizer `json:"equalizer"`
	// Source is the music source chosen: "local" or a plugin's id.
	Source string `json:"source"`
	// CacheLimitBytes caps the caches on disk, 0 for no cap; nil is the
	// default.
	CacheLimitBytes *int64 `json:"cacheLimitBytes,omitempty"`
	// AccountIDs are who was last known signed in to each source, whose
	// cached content is found by it before the source says.
	AccountIDs map[string]string `json:"accountIds,omitempty"`
	// Lang is the language code of the interface, "system" or empty to
	// follow the system's.
	Lang string `json:"lang,omitempty"`
	// Swatch names the accent color: lilac, sky, mint, sun, rose or flame.
	Swatch string `json:"swatch,omitempty"`
	// LibraryDefaultTab is the tab the library opens on: songs, albums or
	// playlists.
	LibraryDefaultTab string `json:"libraryDefaultTab,omitempty"`
	// Start is the page the app began at last, as Flutter names it: that of
	// the source in use, before the source is there to say.
	Start string `json:"start,omitempty"`
	// HomeLayout is the sections of home and Discover pages as last shown, by
	// page, each "style:count": their outlines show as they load next time.
	HomeLayout         map[string][]string `json:"homeLayout,omitempty"`
	LyricsProvider     string              `json:"lyricsProvider,omitempty"`
	MiniLyric          bool                `json:"miniLyric,omitempty"`
	ShowLibraryFolders bool                `json:"showLibraryFolders,omitempty"`
	DynamicBackdrop    bool                `json:"dynamicBackdrop,omitempty"`
	LyricFont          string              `json:"lyricFont,omitempty"`
	LyricDisplay       model.LyricDisplay  `json:"lyricDisplay,omitempty"`
	// These are on unless turned off, so nil is on.
	KeepRunning             *bool `json:"keepRunning,omitempty"`
	TrackChangeNotification *bool `json:"trackChangeNotification,omitempty"`
	IslandPrimaryDisplay    bool  `json:"islandPrimaryDisplay,omitempty"`
	DynamicIsland           *bool `json:"dynamicIsland,omitempty"`
	DockArt                 *bool `json:"dockArt,omitempty"`
	// Shortcuts are the user's own key combinations, as Flutter keeps them.
	Shortcuts json.RawMessage `json:"shortcuts,omitempty"`
	// MCP is how the MCP server is set up, as Flutter keeps it.
	MCP json.RawMessage `json:"mcp,omitempty"`
	// CacheDir is where the caches are kept, if the user moved them.
	CacheDir string `json:"cacheDir,omitempty"`
	PluginPrefs
}

// PluginPrefs are the user's choices about plugins, by plugin id.
type PluginPrefs struct {
	DisabledPlugins   []string `json:"disabledPlugins"`
	AllowPlayback     []string `json:"allowPlayback,omitempty"` // may play/pause the current track
	AllowPrograms     []string `json:"allowPrograms"`           // may run local programs
	AutoUpdatePlugins []string `json:"autoUpdatePlugins"`
	// PluginOrigins are the links plugins were installed from, to update from.
	PluginOrigins map[string]string `json:"pluginOrigins"`
	// PluginLocalSources are the folders plugins were copied from.
	PluginLocalSources map[string]string `json:"pluginLocalSources"`
}

// PrefsFile keeps Prefs on disk.
type PrefsFile struct{ path string }

// NewPrefsFile returns the prefs kept in dataDir.
func NewPrefsFile(dataDir string) PrefsFile {
	return PrefsFile{path: filepath.Join(dataDir, "prefs.json")}
}

// Load returns the prefs, with defaults for what was never chosen. A damaged
// file gives the defaults with an error, and is put aside.
func (f PrefsFile) Load() (Prefs, error) {
	defaults := Prefs{Volume: 0.72, Gain: model.GainSmart, Equalizer: model.Equalizer{Preset: model.PresetFlat}}
	p := defaults
	if err := readKept(f.path, &p); err != nil {
		return defaults, err
	}
	p.Volume = min(max(p.Volume, 0), 1)
	p.Gain, p.Equalizer = p.Gain.Valid(), p.Equalizer.Valid()
	return p, nil
}

// Path is where the prefs are kept.
func (f PrefsFile) Path() string { return f.path }

// Save replaces the prefs on disk.
func (f PrefsFile) Save(p Prefs) error { return writeJSON(f.path, p) }
