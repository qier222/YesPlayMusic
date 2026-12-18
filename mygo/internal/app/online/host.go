package online

import (
	"errors"
	"strings"
	"sync"

	"github.com/qier222/YesPlayMusic/mygo/internal/cache"
	"github.com/qier222/YesPlayMusic/mygo/internal/plugin"
)

// PluginHost answers what plugins ask of the app about what it keeps of
// them and what it plays, and forgets what a plugin's content was when it
// is no longer good.
type PluginHost struct {
	Content *Content
	Audio   *cache.Audio
	Streams *Streams
	// Player answers player.current and player.lyrics; the plugin's
	// permission was checked before.
	Player func(op string) any
	// Changed is told, on any goroutine, after content was forgotten, for
	// what shows to be fetched again.
	Changed func()

	once  sync.Once
	queue *plugin.InvalidationQueue
}

// Ask answers a plugin.
func (h *PluginHost) Ask(s *plugin.Source, op string, args map[string]any) (any, error) {
	return h.ask(s.ID(), op, args)
}

func (h *PluginHost) ask(source, op string, args map[string]any) (any, error) {
	switch op {
	case "cache.invalidate":
		paths, _ := args["paths"].([]string)
		h.once.Do(func() { h.queue = plugin.NewInvalidationQueue(h.apply) })
		h.queue.Request(source, paths, paths == nil)
		return nil, nil
	case "player.current", "player.lyrics":
		if h.Player == nil {
			return nil, errors.New("host.player is not available here")
		}
		return h.Player(op), nil
	}
	return nil, errors.New(op + " is not available")
}

// Close stops invalidations still to come.
func (h *PluginHost) Close() {
	h.once.Do(func() {})
	if h.queue != nil {
		h.queue.Close()
	}
}

// apply forgets the logical paths of source, all of them for nil.
func (h *PluginHost) apply(source string, paths []string) {
	all := paths == nil
	var api, streams []string
	for _, p := range paths {
		if p == "stream" || strings.HasPrefix(p, "stream/") {
			streams = append(streams, p)
		} else {
			api = append(api, p)
		}
	}
	if all || len(api) > 0 {
		h.Content.Data.InvalidateWhere(func(k string) bool {
			if all {
				return plugin.CacheAPIMatches(source, "", true, k)
			}
			for _, p := range api {
				if plugin.CacheAPIMatches(source, p, false, k) {
					return true
				}
			}
			return false
		})
	}
	if all || len(streams) > 0 {
		hit := func(k string) bool {
			if all {
				return plugin.CacheAudioMatches(source, "", true, k)
			}
			for _, p := range streams {
				if plugin.CacheAudioMatches(source, p, false, k) {
					return true
				}
			}
			return false
		}
		if h.Audio != nil {
			h.Audio.InvalidateWhere(hit)
		}
		if h.Streams != nil {
			h.Streams.forgetWhere(hit)
		}
	}
	if h.Changed != nil {
		h.Changed()
	}
}

// Dropped forgets all a plugin's content, of every account: its settings
// changed, or it is gone or replaced.
func (h *PluginHost) Dropped(id string) {
	prefix := id + "@"
	h.Content.Data.Invalidate(prefix)
	if h.Audio != nil {
		h.Audio.Invalidate(prefix)
	}
	if h.Streams != nil {
		h.Streams.forgetWhere(func(k string) bool { return strings.HasPrefix(k, prefix) })
	}
	if h.Changed != nil {
		h.Changed()
	}
}
