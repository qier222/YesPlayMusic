package agent

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/mcp"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
)

func obj(props map[string]any, required ...string) map[string]any {
	m := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	if len(required) > 0 {
		m["required"] = required
	}
	return m
}

func typed(t string, desc ...string) map[string]any {
	m := map[string]any{"type": t}
	if len(desc) > 0 {
		m["description"] = desc[0]
	}
	return m
}

var trackProps = map[string]any{
	"source": typed("string", "Music source ID (defaults to active source)."), "id": typed("string"),
	"title": typed("string"), "artist": typed("string"), "album": typed("string"), "duration": typed("integer"),
}

func coreTools(a *App) []*mcp.Tool {
	return []*mcp.Tool{
		{
			Name: "get_now_playing", Category: "core", Core: true,
			Description: "Get the currently playing track, playback status, progress, volume, shuffle/repeat mode, and queue summary. Set includeArtwork to also request the cover image.",
			Schema: obj(map[string]any{"includeArtwork": map[string]any{"type": "boolean", "default": false,
				"description": "Include the cover image for the currently playing track, when available."}}),
			Run: func(args map[string]any, _ *mcp.Call) (any, error) {
				snap := main(a, a.nowPlaying)
				if args["includeArtwork"] != true || a.Art == nil {
					return snap, nil
				}
				cover := main(a, func() string {
					if c := a.Playback.Current().Peek(); c != nil {
						return c.Cover
					}
					return ""
				})
				if cover == "" {
					return snap, nil
				}
				v, _ := await(a, func(done func(any, error)) { a.Art(cover, func(b []byte) { done(b, nil) }) })
				b, _ := v.([]byte)
				if len(b) == 0 {
					return snap, nil
				}
				return mcp.Image{Data: snap, Bytes: b, Mime: imageMime(b)}, nil
			},
		},
		{
			Name: "control_playback", Category: "core", Core: true, Writes: true, NotIdempotent: true,
			Description: "Control YesPlayMusic playback: play, pause, toggle, next, prev, seek (seconds), seek_by (delta seconds), volume (0.0-1.0), mute, shuffle, or repeat.",
			Schema: obj(map[string]any{
				"action": map[string]any{"type": "string", "description": "Playback action to execute.",
					"enum": []string{"play", "pause", "toggle", "next", "prev", "seek", "seek_by", "volume", "mute", "shuffle", "repeat"}},
				"value": map[string]any{"description": `Optional parameter: seconds for seek/seek_by, 0..1 for volume, boolean for mute/shuffle, or "off" | "all" | "one" (or boolean) for repeat.`},
			}, "action"),
			Run: func(args map[string]any, _ *mcp.Call) (any, error) {
				var err error
				snap := main(a, func() any {
					err = a.control(str(args, "action", ""), args)
					return a.nowPlaying()
				})
				if err != nil {
					return nil, err
				}
				return snap, nil
			},
		},
		{
			Name: "search_music", Category: "core", Core: true, Op: "search",
			Description: `Search for tracks, albums, artists, or playlists. Defaults to the active source; pass source="all" to search across all loaded sources.`,
			Schema: obj(map[string]any{
				"query":  typed("string", "Search keywords."),
				"kind":   map[string]any{"type": "string", "enum": []string{"tracks", "albums", "artists", "playlists"}, "default": "tracks", "description": "Entity type to search."},
				"source": typed("string", `Optional music source ID, or "all" to aggregate across all searchable sources.`),
				"offset": map[string]any{"type": "integer", "minimum": 0, "default": 0, "description": "Pagination offset."},
				"limit":  map[string]any{"type": "integer", "minimum": 1, "maximum": 50, "default": 15, "description": "Maximum items to return per source."},
			}, "query"),
			Run: func(args map[string]any, _ *mcp.Call) (any, error) { return a.search(args) },
		},
		{
			Name: "play_tracks", Category: "core", Core: true, Writes: true, NotIdempotent: true,
			Description: `Play music immediately: pass "query" to search and play the best matching track, OR pass "source" + "id" with kind="track"|"album"|"playlist".`,
			Schema: obj(merge(trackProps, map[string]any{
				"query": typed("string", "Search keywords to find and play the top matching track."),
				"kind":  map[string]any{"type": "string", "enum": []string{"track", "album", "playlist"}, "default": "track", "description": "Type of entity when playing by ID."},
			})),
			Run: func(args map[string]any, _ *mcp.Call) (any, error) { return a.play(args) },
		},
		{
			Name: "manage_queue", Category: "core", Core: true, Writes: true, NotIdempotent: true,
			Description: "Inspect or modify the playback queue: list, play_at (index), add_next, add_end, remove (index), or clear.",
			Schema: obj(merge(trackProps, map[string]any{
				"action": map[string]any{"type": "string", "enum": []string{"list", "play_at", "add_next", "add_end", "remove", "clear"}, "default": "list"},
				"index":  map[string]any{"type": "integer", "minimum": 0},
				"offset": map[string]any{"type": "integer", "minimum": 0, "default": 0},
				"limit":  map[string]any{"type": "integer", "minimum": 1, "maximum": 100, "default": 30},
			}), "action"),
			Run: func(args map[string]any, _ *mcp.Call) (any, error) { return a.manageQueue(args) },
		},
		{
			Name: "ypm_discover_tools", Category: "meta", Core: true, Meta: true,
			Description: "Discover additional YesPlayMusic MCP tools on demand (lazy loading). Filter by category (lyrics, playlist, library, discovery, radio, comments, sources, navigation) or keyword query. Discovered tools are unlocked for this session and can be called directly or via ypm_call_tool.",
			Schema: obj(map[string]any{
				"category":      map[string]any{"type": "string", "enum": []string{"lyrics", "playlist", "library", "discovery", "radio", "comments", "sources", "navigation"}, "description": "Optional toolset category to inspect and unlock."},
				"query":         typed("string", "Optional keyword to search tool names and descriptions."),
				"includeSchema": map[string]any{"type": "boolean", "default": true, "description": "Include full JSON inputSchema for matched tools."},
				"enable":        map[string]any{"type": "boolean", "default": true, "description": "Unlock matched tools in this session and emit notifications/tools/list_changed."},
			}),
			Run: func(args map[string]any, c *mcp.Call) (any, error) {
				withSchema, ok := boolean(args, "includeSchema")
				if !ok {
					withSchema = true
				}
				enable, ok := boolean(args, "enable")
				if !ok {
					enable = true
				}
				return c.Registry.Discover(c.Env, c.Config, c.Session, str(args, "category", ""), str(args, "query", ""), withSchema, enable), nil
			},
		},
		{
			Name: "ypm_call_tool", Category: "meta", Core: true, Meta: true, Writes: true, NotIdempotent: true,
			Description: "Invoke any lazy-loaded YesPlayMusic tool by name after discovering it via ypm_discover_tools. Useful for clients that do not dynamically refresh tools/list.",
			Schema: obj(map[string]any{
				"name":      typed("string", "Exact name of the tool to invoke."),
				"arguments": map[string]any{"type": "object", "description": "Arguments matching the tool inputSchema.", "additionalProperties": true},
			}, "name"),
			Run: func(args map[string]any, c *mcp.Call) (any, error) {
				name := str(args, "name", "")
				if name == "" {
					return nil, mcp.UserError("name is required.")
				}
				if name == "ypm_call_tool" {
					return nil, mcp.UserError("Cannot recursively invoke ypm_call_tool.")
				}
				inner, _ := args["arguments"].(map[string]any)
				if inner == nil {
					inner = map[string]any{}
				}
				t := c.Registry.Tool(name)
				if t == nil {
					return nil, mcp.UserError(fmt.Sprintf("Unknown tool %q. Call ypm_discover_tools first.", name))
				}
				if !c.Registry.Available(t, c.Env, c.Config) {
					return nil, mcp.UserError(fmt.Sprintf("Tool %q is currently unavailable (disabled by read-only mode or unsupported by loaded sources).", name))
				}
				return t.Run(inner, c)
			},
		},
	}
}

func merge(a, b map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		out[k] = v
	}
	return out
}

func imageMime(b []byte) string {
	if len(b) >= 4 && b[0] == 0x89 && b[1] == 'P' && b[2] == 'N' && b[3] == 'G' {
		return "image/png"
	}
	return "image/jpeg"
}

// control does a playback action; on the main thread.
func (a *App) control(action string, args map[string]any) error {
	pb := a.Playback
	seconds := func(f float64) time.Duration { return time.Duration(f * float64(time.Second)) }
	switch action {
	case "play":
		if !pb.Playing().Peek() {
			pb.Toggle()
		}
	case "pause":
		if pb.Playing().Peek() {
			pb.Toggle()
		}
	case "toggle":
		pb.Toggle()
	case "next":
		pb.Next()
	case "prev":
		pb.Previous()
	case "seek":
		v, ok := number(args, "value")
		if !ok {
			return mcp.UserError(`seek requires numeric "value" in seconds.`)
		}
		pb.Seek(seconds(max(v, 0)))
	case "seek_by":
		v, ok := number(args, "value")
		if !ok {
			return mcp.UserError(`seek_by requires numeric "value" in seconds.`)
		}
		pb.Seek(max(pb.Position().Peek()+seconds(v), 0))
	case "volume":
		v, ok := number(args, "value")
		if !ok {
			return mcp.UserError(`volume requires numeric "value" in 0.0..1.0.`)
		}
		pb.SetVolume(v)
	case "mute":
		if b, ok := boolean(args, "value"); !ok || b != pb.Muted().Peek() {
			pb.ToggleMute()
		}
	case "shuffle":
		if b, ok := boolean(args, "value"); !ok || b != pb.Shuffle().Peek() {
			pb.ToggleShuffle()
		}
	case "repeat":
		raw, ok := args["value"]
		if !ok || raw == nil {
			pb.CycleRepeat()
			return nil
		}
		var want playback.Repeat
		switch v := raw.(type) {
		case bool:
			want = playback.RepeatOff
			if v {
				want = playback.RepeatAll
			}
		case string:
			switch v {
			case "off", "all", "one":
				want = playback.Repeat(v)
			default:
				return mcp.UserError(`repeat "value" must be "off", "all", "one", or a boolean.`)
			}
		default:
			return mcp.UserError(`repeat "value" must be "off", "all", "one", or a boolean.`)
		}
		for range 3 {
			if pb.Repeat().Peek() == want {
				break
			}
			pb.CycleRepeat()
		}
	default:
		return mcp.UserError(fmt.Sprintf("Unsupported playback action: %q", action))
	}
	return nil
}

// searchOne asks one source, the library among them.
func (a *App) searchOne(source, query string, kind model.SearchKind, offset int) (*model.SearchResult, error) {
	if source == model.SourceLocal {
		return main(a, func() *model.SearchResult { return a.searchLibrary(query, kind, offset) }), nil
	}
	v, err := await(a, func(done func(any, error)) {
		a.Content.Search(source, query, kind, offset, func(r *model.SearchResult, err error) { done(r, err) })
	})
	if err != nil {
		return nil, err
	}
	r, _ := v.(*model.SearchResult)
	if r == nil {
		r = &model.SearchResult{}
	}
	return r, nil
}

// searchLibrary finds the songs, albums and artists of the library whose
// names hold every word of query; on the main thread.
func (a *App) searchLibrary(query string, kind model.SearchKind, offset int) *model.SearchResult {
	words := strings.Fields(strings.ToLower(query))
	match := func(s string) bool {
		s = strings.ToLower(s)
		for _, w := range words {
			if !strings.Contains(s, w) {
				return false
			}
		}
		return true
	}
	r := &model.SearchResult{}
	if a.Library == nil {
		return r
	}
	switch kind {
	case model.SearchAlbums:
		for _, al := range a.Library.Albums() {
			if match(al.Name + " " + al.Artist) {
				r.Albums = append(r.Albums, al)
			}
		}
		r.Albums = page(r.Albums, offset)
	case model.SearchArtists:
		for _, ar := range a.Library.Artists() {
			if match(ar.Name) {
				r.Artists = append(r.Artists, ar)
			}
		}
		r.Artists = page(r.Artists, offset)
	case model.SearchTracks:
		for _, t := range a.Library.Tracks().Peek() {
			if match(t.Title + " " + t.ArtistNames() + " " + t.Album.Name) {
				r.Tracks = append(r.Tracks, t)
			}
		}
		r.Tracks = page(r.Tracks, offset)
	}
	return r
}

func page[T any](s []T, offset int) []T { return s[min(max(offset, 0), len(s)):] }

func (a *App) search(args map[string]any) (any, error) {
	query := str(args, "query", "")
	if query == "" {
		return nil, mcp.UserError("query must not be empty.")
	}
	kind := model.SearchKind(str(args, "kind", "tracks"))
	switch kind {
	case model.SearchTracks, model.SearchAlbums, model.SearchArtists, model.SearchPlaylists:
	default:
		kind = model.SearchTracks
	}
	offset := min(max(integer(args, "offset", 0), 0), 10000)
	limit := min(max(integer(args, "limit", 15), 1), 50)
	var targets []string
	if str(args, "source", "") == "all" {
		targets = main(a, func() []string {
			out := []string{model.SourceLocal}
			for _, s := range a.Plugins.State().Plugins {
				if s.Can("search") {
					out = append(out, s.ID())
				}
			}
			return out
		})
	} else {
		id, err := a.source(str(args, "source", ""), "search")
		if err != nil {
			return nil, err
		}
		targets = []string{id}
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	results := make([]*model.SearchResult, len(targets))
	errs := map[string]string{}
	for i, id := range targets {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := a.searchOne(id, query, kind, offset)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errs[id] = err.Error()
				return
			}
			results[i] = r
		}()
	}
	wg.Wait()
	trackList, albums, artists, playlists := []map[string]any{}, []map[string]any{}, []map[string]any{}, []map[string]any{}
	more := false
	for i, r := range results {
		if r == nil {
			continue
		}
		id := targets[i]
		more = more || r.More || len(r.Tracks) > limit || len(r.Albums) > limit || len(r.Artists) > limit || len(r.Playlists) > limit
		for _, t := range r.Tracks[:min(limit, len(r.Tracks))] {
			m := track(t)
			if m["source"] == "" || m["source"] == nil {
				m["source"] = id
			}
			trackList = append(trackList, m)
		}
		for _, al := range r.Albums[:min(limit, len(r.Albums))] {
			m := albumRow(al, true)
			m["source"] = id
			if n := len(al.Tracks); n > 0 {
				m["trackCount"] = n
			}
			albums = append(albums, m)
		}
		for _, ar := range r.Artists[:min(limit, len(r.Artists))] {
			artists = append(artists, map[string]any{"source": id, "id": ar.ID, "name": ar.Name})
		}
		for _, p := range r.Playlists[:min(limit, len(r.Playlists))] {
			m := map[string]any{"source": id, "id": p.ID, "name": p.Name}
			if p.Owner != "" {
				m["owner"] = p.Owner
			}
			if p.Count > 0 {
				m["trackCount"] = p.Count
			}
			playlists = append(playlists, m)
		}
	}
	out := map[string]any{"query": query, "kind": string(kind), "sources": targets, "more": more}
	if len(trackList) > 0 {
		out["tracks"] = trackList
	}
	if len(albums) > 0 {
		out["albums"] = albums
	}
	if len(artists) > 0 {
		out["artists"] = artists
	}
	if len(playlists) > 0 {
		out["playlists"] = playlists
	}
	if len(errs) > 0 {
		out["errors"] = errs
	}
	return out, nil
}

func albumArtist(al *model.Album) string {
	if len(al.Artists) > 0 {
		names := make([]string, len(al.Artists))
		for i, ar := range al.Artists {
			names[i] = ar.Name
		}
		return strings.Join(names, ", ")
	}
	return al.Artist
}

func playable(ts []*model.Track, source string) []*model.Track {
	var out []*model.Track
	for _, t := range ts {
		if t == nil || t.Unavailable {
			continue
		}
		if t.Source == "" {
			c := *t
			c.Source = source
			t = &c
		}
		out = append(out, t)
	}
	return out
}

// trackFrom is the song a tool names by source and ID.
func (a *App) trackFrom(args map[string]any, source, id string) *model.Track {
	if source == model.SourceLocal {
		if t := a.localTrack(id); t != nil {
			return t
		}
	}
	t := &model.Track{Source: source, ID: id, Title: str(args, "title", id), Album: model.AlbumRef{Name: str(args, "album", "")},
		Duration: time.Duration(integer(args, "duration", 0)) * time.Second}
	if artist := str(args, "artist", ""); artist != "" {
		t.Artists = []model.ArtistRef{{Name: artist}}
	}
	return t
}

// errLeft is why songs found do not play.
var errLeft = mcp.UserError("Another music source was chosen before the songs were found.")

// playFound plays songs found since stays was made, unless another music
// source was chosen meanwhile.
func (a *App) playFound(stays func() bool, s playback.Songs) error {
	if !main(a, func() bool {
		if stays() {
			a.Playback.Play(s, 0)
		}
		return stays()
	}) {
		return errLeft
	}
	return nil
}

func (a *App) play(args map[string]any) (any, error) {
	query, id, kind := str(args, "query", ""), str(args, "id", ""), str(args, "kind", "track")
	stays := main(a, a.Playback.Staying)
	if query != "" {
		src, err := a.source(str(args, "source", ""), "search")
		if err != nil {
			return nil, err
		}
		r, err := a.searchOne(src, query, model.SearchTracks, 0)
		if err != nil {
			return nil, err
		}
		list := playable(r.Tracks, src)
		if len(list) == 0 {
			return nil, sourceError{"unavailable", fmt.Sprintf("No playable tracks found for %q in %s.", query, src)}
		}
		if err := a.playFound(stays, playback.Songs{Tracks: list, Origin: model.Origin{Kind: model.FromSearch, Name: l10n.SearchMcpQueueName(query)}}); err != nil {
			return nil, err
		}
		return map[string]any{"played": track(list[0]), "queuedCount": len(list)}, nil
	}
	if id == "" {
		return nil, mcp.UserError(`Provide either "query" or "id".`)
	}
	src, err := a.source(str(args, "source", ""), "")
	if err != nil {
		return nil, err
	}
	switch kind {
	case "album":
		pageOf, err := a.album(src, id)
		if err != nil {
			return nil, err
		}
		list := playable(pageOf.Tracks, src)
		if len(list) == 0 {
			return nil, sourceError{"unavailable", fmt.Sprintf("Album %q has no playable tracks.", id)}
		}
		name := ""
		if pageOf.Album != nil {
			name = pageOf.Album.Name
		}
		if err := a.playFound(stays, playback.Songs{Tracks: list, Origin: model.Origin{Kind: model.FromAlbum, Name: name, Source: src, ID: id}}); err != nil {
			return nil, err
		}
		return map[string]any{"album": name, "played": track(list[0]), "queuedCount": len(list)}, nil
	case "playlist":
		pl, err := a.playlist(src, id)
		if err != nil {
			return nil, err
		}
		list := playable(rowTracks(pl), src)
		if len(list) == 0 {
			return nil, sourceError{"unavailable", fmt.Sprintf("Playlist %q has no playable tracks.", id)}
		}
		if err := a.playFound(stays, playback.Songs{Tracks: list, Origin: model.Origin{Kind: model.FromPlaylist, Name: pl.Name, Source: src, ID: id}}); err != nil {
			return nil, err
		}
		return map[string]any{"playlist": pl.Name, "played": track(list[0]), "queuedCount": len(list)}, nil
	}
	t := a.trackFrom(args, src, id)
	main(a, func() any { a.Playback.PlayTrack(t); return nil })
	return map[string]any{"played": track(t)}, nil
}

func rowTracks(pl *model.PlaylistDetail) []*model.Track {
	out := make([]*model.Track, 0, len(pl.Rows))
	for _, r := range pl.Rows {
		out = append(out, r.Track)
	}
	return out
}

func (a *App) manageQueue(args map[string]any) (any, error) {
	action := str(args, "action", "list")
	switch action {
	case "list":
		return main(a, func() any {
			return a.queueList(integer(args, "offset", 0), min(max(integer(args, "limit", 30), 1), 100))
		}), nil
	case "play_at", "remove":
		i := integer(args, "index", -1)
		var err error
		out := main(a, func() any {
			q := a.Playback.UpNext().Peek()
			n := a.queueLength()
			if i < 0 || i >= n {
				err = mcp.UserError(fmt.Sprintf("index %d out of range (0..%d).", i, n-1))
				return nil
			}
			if action == "play_at" {
				if i > 0 {
					a.Playback.PlayEntry(q[i-1].ID)
				}
				return a.nowPlaying()
			}
			if i == 0 {
				err = mcp.UserError("index 0 is the current track; skip it with control_playback next.")
				return nil
			}
			a.Playback.Remove(q[i-1].ID)
			return map[string]any{"ok": true, "queueLength": a.queueLength(), "index": 0}
		})
		return out, err
	case "add_next", "add_end":
		id := str(args, "id", "")
		if id == "" {
			return nil, mcp.UserError("id is required for " + action + ".")
		}
		src, err := a.source(str(args, "source", ""), "")
		if err != nil {
			return nil, err
		}
		t := a.trackFrom(args, src, id)
		return main(a, func() any {
			if action == "add_next" {
				a.Playback.PlayNext(t)
			} else {
				a.Playback.Enqueue(t)
			}
			return map[string]any{"ok": true, "queueLength": a.queueLength(), "added": track(t)}
		}), nil
	case "clear":
		return main(a, func() any {
			a.Playback.Clear()
			return map[string]any{"ok": true, "queueLength": a.queueLength()}
		}), nil
	}
	return nil, mcp.UserError(fmt.Sprintf("Unsupported queue action: %q", action))
}
