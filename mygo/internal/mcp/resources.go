package mcp

import "encoding/json"

// Resources are those the server offers, as Flutter's.
var Resources = []map[string]any{
	{"uri": "ypm://now-playing", "name": "Now Playing", "description": "Current track, playback state, progress, volume, and mode.", "mimeType": "application/json"},
	{"uri": "ypm://queue", "name": "Playback Queue", "description": "Current playback queue and active index.", "mimeType": "application/json"},
	{"uri": "ypm://sources", "name": "Music Sources", "description": "Loaded music sources (local & plugins), login status, and supported operations.", "mimeType": "application/json"},
}

// ResourceReader is an Env that reads resources.
type ResourceReader interface {
	Resource(uri string) (any, bool)
}

func jsonText(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
