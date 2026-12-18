package plugin

import "fmt"

// FaultKind says what the app found wrong with a plugin.
type FaultKind int

const (
	NoManifestFile FaultKind = iota // no plugin.json in the folder Value
	AppTooOld                       // it needs the app's version Value
	DuplicateID                     // another plugin has the id Value
	Stopped                         // it no longer runs
	NoSuchOp                        // it has no function Value
	NoObject                        // its function Value gave no object
	NoArray                         // its function Value gave no array
	BadStream                       // it gave a song a URL that can't be played
)

// Fault is what the app found wrong with a plugin, as opposed to what the
// plugin said itself. The UI words it by Kind.
type Fault struct {
	Kind   FaultKind
	Plugin string // the plugin's name
	Value  string
}

func (e *Fault) Error() string {
	switch e.Kind {
	case NoManifestFile:
		return "no plugin.json in " + e.Value
	case AppTooOld:
		return "needs app version " + e.Value
	case DuplicateID:
		return fmt.Sprintf("a plugin with the id %s already exists", e.Value)
	case Stopped:
		return "stopped"
	case NoSuchOp:
		return "can't do " + e.Value
	case NoObject:
		return e.Value + " did not return an object"
	case NoArray:
		return e.Value + " did not return an array"
	case BadStream:
		return "the plugin gave an invalid stream URL"
	}
	return "failed"
}
