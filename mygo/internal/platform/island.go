package platform

import "time"

// IslandCommand is what a button of the island asks.
type IslandCommand int32

// The numbers are those of native/island/Bridge.swift.
const (
	IslandToggle IslandCommand = iota
	IslandNext
	IslandPrevious
	IslandSeek
	IslandOpen // the app's window, with the song in full
)

// IslandSong is what the island shows. Without a title it shows nothing.
type IslandSong struct {
	Title, Artist      string
	Duration, Position time.Duration
	Playing            bool
}

// IslandOptions connect an island to the app. Both functions are called on the
// main thread, from within AppKit.
type IslandOptions struct {
	// Command gets what a button asks, and where to for IslandSeek.
	Command func(IslandCommand, time.Duration)
	// Levels tells how high the bars reach, from 0 to 1, or false.
	Levels func() ([6]float64, bool)

	offscreen bool   // for tests: it is made, but shows on no screen
	library   string // for tests: the one to load
}
