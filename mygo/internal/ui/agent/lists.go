package agent

import (
	"strings"

	"github.com/qier222/YesPlayMusic/mygo/internal/mcp"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/plugin"
)

// listTools are the tools over the user's playlists and what else they keep at
// a source, and over its home page.
func listTools(a *App) []*mcp.Tool {
	source := map[string]any{"source": typed("string")}
	with := func(more map[string]any) map[string]any {
		out := map[string]any{"source": typed("string")}
		for k, v := range more {
			out[k] = v
		}
		return out
	}
	offset := map[string]any{"type": "integer", "minimum": 0, "default": 0}
	limit := map[string]any{"type": "integer", "minimum": 1, "maximum": 100, "default": 30}
	songs := map[string]any{"type": "array", "items": map[string]any{"type": "string"}}
	offsetOf := func(args map[string]any) int { return min(max(integer(args, "offset", 0), 0), 10000) }
	limitOf := func(args map[string]any) int { return min(max(integer(args, "limit", 30), 1), 100) }
	// ask is the plugin a tool is for.
	ask := func(args map[string]any, op string) (*plugin.Source, error) {
		id, err := a.source(str(args, "source", ""), op)
		if err != nil {
			return nil, err
		}
		return a.plugin(id)
	}
	// changed has the app show what changed at the source.
	changed := func(source, id string) {
		main(a, func() any {
			a.Content.PlaylistChanged(source, id)
			if a.Playlists != nil {
				a.Playlists.Changed(source, id)
			}
			return nil
		})
	}
	// edit adds songs to a playlist or takes them off.
	edit := func(op, said string, call func(s *plugin.Source, id string, songs []string) error) func(map[string]any, *mcp.Call) (any, error) {
		return func(args map[string]any, _ *mcp.Call) (any, error) {
			id, ids := str(args, "playlistId", ""), texts(args, "trackIds")
			if id == "" || len(ids) == 0 {
				return nil, mcp.UserError("playlistId and non-empty trackIds are required.")
			}
			s, err := ask(args, op)
			if err != nil {
				return nil, err
			}
			if err := call(s, id, ids); err != nil {
				return nil, err
			}
			changed(s.ID(), id)
			return map[string]any{"ok": true, "source": s.ID(), "playlistId": id, said: len(ids)}, nil
		}
	}
	return []*mcp.Tool{
		{
			Name: "list_playlists", Category: "playlist", Op: "playlists",
			Description: "List user playlists from a music source.",
			Schema:      obj(source),
			Run: func(args map[string]any, _ *mcp.Call) (any, error) {
				s, err := ask(args, "playlists")
				if err != nil {
					return nil, err
				}
				list, err := s.Playlists()
				if err != nil {
					return nil, err
				}
				return map[string]any{"source": s.ID(), "playlists": rows(list, len(list), func(p *model.Playlist) map[string]any {
					m := map[string]any{"id": p.ID, "name": p.Name, "mine": p.Mine, "fixed": p.Fixed}
					if p.Owner != "" {
						m["owner"] = p.Owner
					}
					if p.Count > 0 {
						m["trackCount"] = p.Count
					}
					return m
				})}, nil
			},
		},
		{
			Name: "create_playlist", Category: "playlist", Op: "createPlaylist", Writes: true, NotIdempotent: true, Mutates: true,
			Description: "Create a new playlist in a music source.",
			Schema:      obj(with(map[string]any{"name": typed("string", "Playlist name.")}), "name"),
			Run: func(args map[string]any, _ *mcp.Call) (any, error) {
				name := str(args, "name", "")
				if name == "" {
					return nil, mcp.UserError("name is required.")
				}
				s, err := ask(args, "createPlaylist")
				if err != nil {
					return nil, err
				}
				pl, err := s.CreatePlaylist(name)
				if err != nil {
					return nil, err
				}
				changed(s.ID(), "")
				return map[string]any{"source": s.ID(), "id": pl.ID, "name": pl.Name}, nil
			},
		},
		{
			Name: "add_to_playlist", Category: "playlist", Op: "addToPlaylist", Writes: true, NotIdempotent: true, Mutates: true,
			Description: "Add one or more track IDs to a playlist.",
			Schema:      obj(with(map[string]any{"playlistId": typed("string"), "trackIds": songs}), "playlistId", "trackIds"),
			Run:         edit("addToPlaylist", "added", (*plugin.Source).AddToPlaylist),
		},
		{
			Name: "remove_from_playlist", Category: "playlist", Op: "removeFromPlaylist", Writes: true, Destructive: true, NotIdempotent: true, Mutates: true,
			Description: "Remove one or more track IDs from a playlist.",
			Schema:      obj(with(map[string]any{"playlistId": typed("string"), "trackIds": songs}), "playlistId", "trackIds"),
			Run:         edit("removeFromPlaylist", "removed", (*plugin.Source).RemoveFromPlaylist),
		},
		{
			Name: "delete_playlist", Category: "playlist", Op: "deletePlaylist", Writes: true, Destructive: true, NotIdempotent: true, Mutates: true,
			Description: "Permanently delete a user playlist.",
			Schema:      obj(with(map[string]any{"playlistId": typed("string")}), "playlistId"),
			Run: func(args map[string]any, _ *mcp.Call) (any, error) {
				id := str(args, "playlistId", "")
				if id == "" {
					return nil, mcp.UserError("playlistId is required.")
				}
				s, err := ask(args, "deletePlaylist")
				if err != nil {
					return nil, err
				}
				if err := s.DeletePlaylist(id); err != nil {
					return nil, err
				}
				changed(s.ID(), id)
				return map[string]any{"ok": true, "source": s.ID(), "deleted": id}, nil
			},
		},
		{
			Name: "get_liked_tracks", Category: "library", Op: "liked",
			Description: "Get user liked/favorited tracks from a music source.",
			Schema:      obj(with(map[string]any{"offset": offset, "limit": limit})),
			Run: func(args map[string]any, _ *mcp.Call) (any, error) {
				s, err := ask(args, "liked")
				if err != nil {
					return nil, err
				}
				p, err := s.Liked(offsetOf(args))
				if err != nil {
					return nil, err
				}
				return map[string]any{"source": s.ID(), "more": p.More, "tracks": rows(p.Tracks, limitOf(args), track)}, nil
			},
		},
		{
			Name: "get_saved_albums", Category: "library", Op: "savedAlbums",
			Description: "Get saved/collected albums from a music source.",
			Schema:      obj(with(map[string]any{"offset": offset, "limit": limit})),
			Run: func(args map[string]any, _ *mcp.Call) (any, error) {
				s, err := ask(args, "savedAlbums")
				if err != nil {
					return nil, err
				}
				albums, _, err := s.SavedAlbums(offsetOf(args))
				if err != nil {
					return nil, err
				}
				return map[string]any{"source": s.ID(), "albums": rows(albums, limitOf(args), func(al *model.Album) map[string]any { return albumRow(al, true) })}, nil
			},
		},
		{
			Name: "get_recent_played", Category: "library", Op: "recent",
			Description: "Get recently played tracks from a music source.",
			Schema:      obj(with(map[string]any{"limit": limit})),
			Run: func(args map[string]any, _ *mcp.Call) (any, error) {
				s, err := ask(args, "recent")
				if err != nil {
					return nil, err
				}
				list, err := s.Recent()
				if err != nil {
					return nil, err
				}
				return map[string]any{"source": s.ID(), "tracks": rows(list, limitOf(args), track)}, nil
			},
		},
		{
			Name: "get_source_library", Category: "library", Op: "library",
			Description: "Browse full library (tracks, albums, or artists) on local or self-hosted music sources.",
			Schema: obj(with(map[string]any{
				"kind":   map[string]any{"type": "string", "enum": []string{"tracks", "albums", "artists"}, "default": "tracks"},
				"offset": offset, "limit": limit})),
			Run: func(args map[string]any, _ *mcp.Call) (any, error) {
				src, err := a.source(str(args, "source", ""), "library")
				if err != nil {
					return nil, err
				}
				kind := model.SearchKind(str(args, "kind", "tracks"))
				switch kind {
				case model.SearchTracks, model.SearchAlbums, model.SearchArtists:
				default:
					kind = model.SearchTracks
				}
				most := limitOf(args)
				var r *model.SearchResult
				if src == model.SourceLocal {
					r = a.localLibrary(kind, offsetOf(args), most)
				} else {
					s, err := a.plugin(src)
					if err != nil {
						return nil, err
					}
					if r, err = s.Library(kind, offsetOf(args)); err != nil {
						return nil, err
					}
				}
				out := map[string]any{"source": src, "kind": string(kind), "more": r.More}
				if len(r.Tracks) > 0 {
					out["tracks"] = rows(r.Tracks, most, track)
				}
				if len(r.Albums) > 0 {
					out["albums"] = rows(r.Albums, most, func(al *model.Album) map[string]any { return albumRow(al, true) })
				}
				if len(r.Artists) > 0 {
					out["artists"] = rows(r.Artists, most, artistRow)
				}
				return out, nil
			},
		},
		{
			Name: "get_home", Category: "discovery", Op: "home",
			Description: "Get home feed recommendations and sections from a source.",
			Schema:      obj(source),
			Run: func(args map[string]any, _ *mcp.Call) (any, error) {
				src, err := a.source(str(args, "source", ""), "home")
				if err != nil {
					return nil, err
				}
				var b *model.Browse
				if src == model.SourceLocal {
					b = a.localHome()
				} else {
					s, err := a.plugin(src)
					if err != nil {
						return nil, err
					}
					if b, err = s.Home(); err != nil {
						return nil, err
					}
				}
				return map[string]any{"source": src, "sections": rows(b.Sections, len(b.Sections), sectionRow)}, nil
			},
		},
	}
}

func artistRow(ar *model.Artist) map[string]any { return map[string]any{"id": ar.ID, "name": ar.Name} }

// sectionRow is a section of a home page, with the first of what it holds.
func sectionRow(x *model.Section) map[string]any {
	const most = 12
	m := map[string]any{}
	if x.Title != "" {
		m["title"] = x.Title
	}
	if len(x.Tracks) > 0 {
		m["tracks"] = rows(x.Tracks, most, track)
	}
	if len(x.Albums) > 0 {
		m["albums"] = rows(x.Albums, most, func(al *model.Album) map[string]any { return map[string]any{"id": al.ID, "name": al.Name} })
	}
	if len(x.Playlists) > 0 {
		m["playlists"] = rows(x.Playlists, most, func(p *model.Playlist) map[string]any { return map[string]any{"id": p.ID, "name": p.Name} })
	}
	if len(x.Modes) > 0 {
		m["modes"] = rows(x.Modes, len(x.Modes), func(o model.Mode) map[string]any {
			m := map[string]any{"title": o.Title}
			if o.Station != "" {
				m["station"] = o.Station
			}
			if o.Playlist != "" {
				m["playlist"] = o.Playlist
			}
			return m
		})
	}
	return m
}

// texts are the texts of a list a tool was given, but the empty ones.
func texts(args map[string]any, key string) []string {
	list, _ := args[key].([]any)
	var out []string
	for _, x := range list {
		if s, ok := x.(string); ok && strings.TrimSpace(s) != "" {
			out = append(out, strings.TrimSpace(s))
		}
	}
	return out
}
