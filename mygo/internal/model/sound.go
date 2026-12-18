package model

import "slices"

// GainMode says which of its ReplayGain tags evens out how loud a song is.
type GainMode string

const (
	GainOff   GainMode = "off"
	GainTrack GainMode = "track"
	GainAlbum GainMode = "album"
	// GainSmart keeps the differences within an album that plays in order, and
	// evens out any other songs.
	GainSmart GainMode = "smart"
)

// GainModes are the modes there are to choose from.
var GainModes = []GainMode{GainOff, GainTrack, GainAlbum, GainSmart}

// EqualizerBands are the middles of the equalizer's bands, in hertz. Each is
// an octave wide.
var EqualizerBands = [10]int{31, 62, 125, 250, 500, 1000, 2000, 4000, 8000, 16000}

// Gains is how much louder the equalizer makes each of its bands, in decibels.
type Gains [len(EqualizerBands)]float64

// MaxGain is how far a band goes up or down.
const MaxGain = 12

// Presets of the equalizer. The gains of PresetCustom are the user's own.
const (
	PresetFlat   = "flat"
	PresetCustom = "custom"
)

// EqualizerPresets are the gains that come with the app, by name.
var EqualizerPresets = map[string]Gains{
	PresetFlat:    {},
	"pop":         {-1, 0, 2, 3, 4, 3, 1, 0, 1, 1},
	"rock":        {4, 3, 2, 0, -1, -1, 1, 3, 4, 4},
	"vocal":       {-2, -2, -1, 1, 3, 4, 3, 1, 0, -1},
	"bassBoost":   {6, 5, 4, 2, 0, 0, 0, 0, 0, 0},
	"trebleBoost": {0, 0, 0, 0, 0, 1, 2, 4, 5, 6},
	"classical":   {3, 2, 1, 0, 0, 0, -1, 0, 2, 3},
	"jazz":        {3, 2, 1, 2, -1, -1, 0, 1, 2, 3},
	"electronic":  {5, 4, 1, 0, -2, 1, 0, 1, 4, 5},
}

// Equalizer is what the user set the equalizer to.
type Equalizer struct {
	Enabled bool   `json:"enabled"`
	Preset  string `json:"preset"`
	// Custom is kept while another preset is chosen.
	Custom Gains `json:"custom"`
}

// Gains are the gains in effect. They are all zero while it is off.
func (e Equalizer) Gains() Gains {
	switch {
	case !e.Enabled:
		return Gains{}
	case e.Preset == PresetCustom:
		return e.Custom
	}
	return EqualizerPresets[e.Preset]
}

// Valid returns e without what no equalizer can be set to, as a damaged file
// may hold.
func (e Equalizer) Valid() Equalizer {
	if _, ok := EqualizerPresets[e.Preset]; !ok && e.Preset != PresetCustom {
		e.Preset = PresetFlat
	}
	for i, g := range e.Custom {
		e.Custom[i] = min(max(g, -MaxGain), MaxGain)
	}
	return e
}

// Valid returns m, or the mode to start with when there is no such.
func (m GainMode) Valid() GainMode {
	if slices.Contains(GainModes, m) {
		return m
	}
	return GainSmart
}
