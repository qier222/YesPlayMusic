package model

import (
	"errors"
	"net/url"
	"time"
)

// ImageSet is the small, medium and large URLs of an online image; any may be
// empty.
type ImageSet struct {
	Small, Medium, Large string
}

// The largest pixel width each size serves; large serves all wider ones.
const (
	SmallImagePixels  = 256
	MediumImagePixels = 512
)

// Largest is the largest URL there is, or "".
func (s ImageSet) Largest() string {
	switch {
	case s.Large != "":
		return s.Large
	case s.Medium != "":
		return s.Medium
	}
	return s.Small
}

// Pick is the URL to load for an image drawn px pixels wide: the size meant
// for it, then larger ones, then original (of an unknown size), then the
// largest smaller one. With px zero it is original or the largest.
func (s ImageSet) Pick(px int, original string) string {
	if px > 0 {
		tiers := []string{s.Small, s.Medium, s.Large}
		from := 2
		if px <= SmallImagePixels {
			from = 0
		} else if px <= MediumImagePixels {
			from = 1
		}
		for _, t := range tiers[from:] {
			if t != "" {
				return t
			}
		}
	}
	if original != "" {
		return original
	}
	return s.Largest()
}

// SourceErrorKind says what went wrong with a source.
type SourceErrorKind int

const (
	SourceFailed      SourceErrorKind = iota // anything else
	SourceSignIn                             // the user must sign in
	SourceSetup                              // the source must be set up first
	SourceUnavailable                        // the thing asked for is not there
	SourceUnsupported                        // the source can't do it
	SourceStopped                            // the source has stopped
)

// SourceError is a failure of a source. Reason is the source's own words,
// empty when the kind says it all. Cause is what the app found wrong instead,
// which the UI words in the user's language. Detail is for developers.
type SourceError struct {
	Kind   SourceErrorKind
	Reason string
	Cause  error
	Detail string
	Source string // the source's name
	Op     string
}

func (e *SourceError) Error() string {
	kind := [...]string{"failed", "signIn", "setup", "unavailable", "unsupported", "stopped"}[e.Kind]
	switch {
	case e.Reason != "":
		return "source " + e.Source + ": " + kind + ": " + e.Reason
	case e.Cause != nil:
		return "source " + e.Source + ": " + kind + ": " + e.Cause.Error()
	}
	return "source " + e.Source + ": " + kind
}

func (e *SourceError) Unwrap() error { return e.Cause }

// SourceMissing is why a source that isn't running gives nothing: its plugin
// was taken away, turned off, or failed to load.
type SourceMissing struct{ ID string }

func (e *SourceMissing) Error() string { return "source " + e.ID + " is not running" }

// SearchResult is a page of search or library results.
type SearchResult struct {
	Tracks    []*Track
	Albums    []*Album
	Artists   []*Artist
	Playlists []*Playlist
	More      bool
	Total     int
}

// TrackPage is a page of songs.
type TrackPage struct {
	Tracks []*Track
	More   bool
}

// Comment is a listener's comment on a song.
type Comment struct {
	ID, Text                   string
	UserID, UserName, UserIcon string
	Time                       time.Time // zero when unknown
	Likes                      int
	Liked                      bool
	ReplyTo                    *CommentQuote
}

// CommentQuote is the comment a comment replies to.
type CommentQuote struct {
	ID, UserName, Text string
}

// CommentPage is a page of comments.
type CommentPage struct {
	Comments []*Comment
	Total    int
	More     bool
}

// Browse is a home or explore page of a source.
type Browse struct {
	Sections []*Section
	Tabs     []Choice
	Filters  [][]Choice
}

// Choice is a tab or filter of a browse page.
type Choice struct {
	Title, Page string
	Selected    bool
	Groups      []ChoiceGroup
	Images      []string
}

// ChoiceGroup is a titled group of choices.
type ChoiceGroup struct {
	Title   string
	Options []Choice
}

// Section is a row of a browse page.
type Section struct {
	Title, Subtitle string
	Style           string // how the source asks to show it, e.g. "large"
	Modes           []Mode
	Tracks          []*Track
	Albums          []*Album
	Artists         []*Artist
	Playlists       []*Playlist
}

// Mode is a card that starts something: songs, a playlist or a station.
type Mode struct {
	Title, Subtitle, Note string
	Image                 string
	Images                ImageSet
	Tracks                []*Track
	Playlist, Station     string
}

// AudioStream is where to play a song from.
type AudioStream struct {
	ExpiresAt          time.Time // deadline for opening the HTTP URL, if the plugin provided one
	URL, Type, Quality string
	BitRate, Size      int
	Peak, Gain         float64
	AlbumPeak          float64
	AlbumGain          float64
	Headers            map[string]string
}

// ErrStreamExpired reports an explicitly expired source URL.
var ErrStreamExpired = errors.New("stream: source-declared playback URL has expired")

// Expired reports whether the source's deadline has passed.
func (s *AudioStream) Expired(now time.Time) bool {
	return !s.ExpiresAt.IsZero() && !now.Before(s.ExpiresAt)
}

// Path is the stream for the player, turning a file URL into its native path.
func (s *AudioStream) Path() string {
	if u, err := url.Parse(s.URL); err == nil && u.Scheme == "file" {
		return FilePath(u)
	}
	return s.URL
}

// HotSearch is a trending search and an optional note.
type HotSearch struct {
	Word, Hint string
}

// Account is who is signed in to a source.
type Account struct {
	ID, Name string
	Image    string
	Images   ImageSet
}

// AlbumPage is an album with its songs.
type AlbumPage struct {
	Album  *Album
	Tracks []*Track
}

// ArtistPage is an artist with their songs, albums and similar artists.
type ArtistPage struct {
	Artist  *Artist
	Tracks  []*Track
	Albums  []*Album
	Related []*Artist
}

// MenuEntry is an item a source adds to a song's menu.
type MenuEntry struct {
	ID, Title string
	Icon      string // a built-in icon's name, or ""
	Danger    bool
}

// TrackMenu is what a plugin adds to a song's menu, and the names of the
// built-in items it hides.
type TrackMenu struct {
	Items []MenuEntry
	Hide  []string
}

// MenuResult is what an item a plugin added to a menu did.
type MenuResult struct {
	Toast, Copy      string
	OpenKind, OpenID string // a page to open: album, artist or playlist
	Tracks           []*Track
	Name             string // of Tracks or Station, to play
	Station, Seed    string // a station to play, and the song to start from
}

// CacheKind is a kind of what the app keeps to fetch or work out less often.
type CacheKind string

const (
	CacheImages CacheKind = "images"
	CacheAudio  CacheKind = "audio"
	CacheAPI    CacheKind = "api"
	CacheColors CacheKind = "coverColors"
)

// CacheSizes are the bytes each kind of cache takes.
type CacheSizes map[CacheKind]int64

// Total is the bytes of all the caches.
func (c CacheSizes) Total() int64 {
	var n int64
	for _, v := range c {
		n += v
	}
	return n
}

// Profile is the page of who is signed in to a source.
type Profile struct {
	Name, Image, Signature string
	Images                 ImageSet
	Badges                 []string
	Facts                  []Fact
	Stats                  []Stat
	TopArtists             []TopArtist
	TopTitle               string // of TopTracks, "" for the app's own words
	TopTracks              []TopTrack
	Playlists              []*Playlist
}

// Fact is a few words on a profile, as how many it follows.
type Fact struct{ Label, Value string }

// Stat is a number on a profile. Link is the tab of the library it opens, or
// "".
type Stat struct {
	Label, Unit, Link string
	Value             int
}

// TopArtist is an artist played often.
type TopArtist struct {
	Artist *Artist
	Plays  int
}

// TopTrack is a song played often.
type TopTrack struct {
	Track *Track
	Plays int
}

// SearchHit is something opened from the results of a search. Kind is track,
// album, artist or playlist.
type SearchHit struct {
	Kind, Source, ID  string
	Title, Sub, Cover string
	Track             *Track // of a song, which plays
	ContentRating     ContentRating
}

// Key tells hits apart.
func (h SearchHit) Key() string { return h.Source + ":" + h.Kind + ":" + h.ID }
