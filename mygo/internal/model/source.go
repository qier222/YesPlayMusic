package model

// Playback says how a source's songs are played.
type Playback string

const (
	PlayStream Playback = "stream" // the app plays a URL the source gives
	PlayRemote Playback = "remote" // the source plays them itself
)

// SearchKind is a category of search results.
type SearchKind string

const (
	SearchTracks    SearchKind = "tracks"
	SearchAlbums    SearchKind = "albums"
	SearchArtists   SearchKind = "artists"
	SearchPlaylists SearchKind = "playlists"
	SearchShows     SearchKind = "shows"
)

// SearchKinds are all the categories, in the order the search page shows them.
var SearchKinds = []SearchKind{SearchTracks, SearchAlbums, SearchArtists, SearchPlaylists, SearchShows}

// SettingOption is one choice of a select setting.
type SettingOption struct {
	Value, Label string
}

// Setting is a field the user fills in for a source.
type Setting struct {
	Key, Label, Help, Link string
	// Type is text, password, boolean or select; unknown ones are treated as
	// text. The value is always a string.
	Type    string
	Default string // the value when never saved
	// Op is a capability tied to a boolean switch; when off, the capability
	// counts as unsupported.
	Op      string
	Options []SettingOption
}

// SourceInfo describes a music source.
type SourceInfo struct {
	ID, Name, Version string
	Playback          Playback
	Settings          []Setting
	// SearchKinds the source supports; when empty they follow from its ops.
	SearchKinds []SearchKind
}
