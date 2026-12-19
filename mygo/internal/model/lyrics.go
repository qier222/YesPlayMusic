package model

import "time"

// LyricLine is a line of lyrics. One without a text is a pause: nothing is
// sung from its start on.
type LyricLine struct {
	Start       time.Duration
	End         time.Duration `json:",omitzero"` // zero when unknown
	Text        string
	Translation string      // empty without one
	Words       []LyricWord `json:",omitempty"` // with their times, where the lyrics tell
}

// LyricWord is a word, or a part of one, of a line.
type LyricWord struct {
	Start time.Duration
	End   time.Duration `json:",omitzero"` // zero when unknown
	Text  string
}

// Lyrics are a song's lyrics: its lines, and the text in the LRC format they
// were read from, empty where the source gives lines.
type Lyrics struct {
	Untimed          bool `json:",omitempty"`
	LRC, Translation string
	Lines            []LyricLine
}
