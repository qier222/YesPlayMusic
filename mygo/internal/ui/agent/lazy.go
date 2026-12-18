package agent

import (
	"cmp"
	"fmt"
	"strings"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/online"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/mcp"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

func (a *App) album(source, id string) (*model.AlbumPage, error) {
	if source == model.SourceLocal {
		return a.localAlbum(id)
	}
	return result(a, func() *online.Result[model.AlbumPage] { return a.Content.Album(source, id) })
}

func (a *App) artist(source, id string) (*model.ArtistPage, error) {
	if source == model.SourceLocal {
		return a.localArtist(id)
	}
	return result(a, func() *online.Result[model.ArtistPage] { return a.Content.Artist(source, id) })
}

func (a *App) playlist(source, id string) (*model.PlaylistDetail, error) {
	return result(a, func() *online.Result[model.PlaylistDetail] { return a.Content.Playlist(source, id) })
}

// target is the song a tool names, or the one playing.
func (a *App) target(args map[string]any, op string) (*model.Track, error) {
	src, id := str(args, "source", ""), str(args, "id", "")
	if id == "" {
		cur := main(a, func() *model.Track { return a.Playback.Current().Peek() })
		if cur == nil {
			return nil, mcp.UserError("Nothing is playing; pass a track id.")
		}
		if src == "" {
			src = cur.Source
		}
		if src == cur.Source {
			_, err := a.source(src, op)
			return cur, err
		}
		id = cur.ID
	}
	src, err := a.source(src, op)
	if err != nil {
		return nil, err
	}
	return &model.Track{Source: src, ID: id}, nil
}

func lazyTools(a *App) []*mcp.Tool {
	idOnly := obj(map[string]any{"source": typed("string"), "id": typed("string")})
	return []*mcp.Tool{
		{
			Name: "get_lyrics", Category: "lyrics", Op: "lyrics",
			Description: "Get lyrics for a track (defaults to the currently playing track). Supports plain text, raw LRC, or timestamped lines.",
			Schema: obj(map[string]any{
				"source": typed("string", "Optional music source ID."),
				"id":     typed("string", "Optional track ID (defaults to current track)."),
				"format": map[string]any{"type": "string", "enum": []string{"plain", "lrc", "lines"}, "default": "plain"},
			}),
			Run: func(args map[string]any, _ *mcp.Call) (any, error) {
				t, err := a.target(args, "lyrics")
				if err != nil {
					return nil, err
				}
				var words *model.Lyrics
				if a.Lyrics != nil {
					words = a.Lyrics(t)
				}
				if words == nil {
					words = &model.Lyrics{}
				}
				out := map[string]any{"source": t.Source, "id": t.ID}
				switch str(args, "format", "plain") {
				case "lrc":
					out["lrc"] = words.LRC
					if words.Translation != "" {
						out["translation"] = words.Translation
					}
				case "lines":
					out["lines"] = rows(words.Lines, len(words.Lines), func(l model.LyricLine) map[string]any {
						m := map[string]any{"startMs": l.Start.Milliseconds(), "text": l.Text}
						if l.Translation != "" {
							m["translation"] = l.Translation
						}
						return m
					})
				default:
					var b []string
					for _, l := range words.Lines {
						b = append(b, l.Text)
						if l.Translation != "" {
							b = append(b, l.Translation)
						}
					}
					out["text"] = cmp.Or(strings.Join(b, "\n"), words.LRC)
				}
				return out, nil
			},
		},
		{
			Name: "get_playlist", Category: "playlist", Op: "playlist",
			Description: "Get details and tracks of a playlist by ID.",
			Schema: obj(map[string]any{"source": typed("string"), "id": typed("string", "Playlist ID."),
				"limit": map[string]any{"type": "integer", "minimum": 1, "maximum": 200, "default": 50}}, "id"),
			Run: func(args map[string]any, _ *mcp.Call) (any, error) {
				id := str(args, "id", "")
				if id == "" {
					return nil, mcp.UserError("id is required.")
				}
				src, err := a.source(str(args, "source", ""), "playlist")
				if err != nil {
					return nil, err
				}
				pl, err := a.playlist(src, id)
				if err != nil {
					return nil, err
				}
				ts := rowTracks(pl)
				count := pl.Count
				if len(ts) > 0 {
					count = len(ts)
				}
				out := map[string]any{"source": src, "id": pl.ID, "name": pl.Name, "trackCount": count,
					"tracks": tracks(ts[:min(len(ts), min(max(integer(args, "limit", 50), 1), 200))])}
				if pl.Description != "" {
					out["description"] = pl.Description
				}
				if pl.Owner != "" {
					out["owner"] = pl.Owner
				}
				return out, nil
			},
		},
		{
			Name: "like_track", Category: "library", Op: "like", Writes: true, Mutates: true,
			Description: "Like or unlike a track (defaults to the currently playing track).",
			Schema:      obj(map[string]any{"source": typed("string"), "id": typed("string"), "liked": map[string]any{"type": "boolean", "default": true}}),
			Run: func(args map[string]any, _ *mcp.Call) (any, error) {
				t, err := a.target(args, "like")
				if err != nil {
					return nil, err
				}
				on, ok := boolean(args, "liked")
				if !ok {
					on = true
				}
				main(a, func() any {
					if a.Likes != nil && a.Likes.Has(t.Key()) != on {
						a.Likes.Toggle(t.Key())
					}
					return nil
				})
				return map[string]any{"ok": true, "source": t.Source, "id": t.ID, "liked": on}, nil
			},
		},
		{
			Name: "get_album", Category: "discovery", Op: "album",
			Description: "Get album metadata and tracklist by ID.",
			Schema:      obj(map[string]any{"source": typed("string"), "id": typed("string")}, "id"),
			Run: func(args map[string]any, _ *mcp.Call) (any, error) {
				id := str(args, "id", "")
				if id == "" {
					return nil, mcp.UserError("id is required.")
				}
				src, err := a.source(str(args, "source", ""), "album")
				if err != nil {
					return nil, err
				}
				p, err := a.album(src, id)
				if err != nil {
					return nil, err
				}
				al := map[string]any{"id": id}
				if p.Album != nil {
					al = albumRow(p.Album, true)
				}
				return map[string]any{"source": src, "album": al, "tracks": tracks(p.Tracks)}, nil
			},
		},
		{
			Name: "get_artist", Category: "discovery", Op: "artist",
			Description: "Get artist top tracks, albums, and related artists by ID.",
			Schema:      obj(map[string]any{"source": typed("string"), "id": typed("string")}, "id"),
			Run: func(args map[string]any, _ *mcp.Call) (any, error) {
				id := str(args, "id", "")
				if id == "" {
					return nil, mcp.UserError("id is required.")
				}
				src, err := a.source(str(args, "source", ""), "artist")
				if err != nil {
					return nil, err
				}
				p, err := a.artist(src, id)
				if err != nil {
					return nil, err
				}
				artist := map[string]any{"id": id}
				if p.Artist != nil {
					artist = map[string]any{"id": p.Artist.ID, "name": p.Artist.Name}
				}
				return map[string]any{"source": src, "artist": artist, "tracks": rows(p.Tracks, 30, track),
					"albums": rows(p.Albums, 30, func(al *model.Album) map[string]any { return albumRow(al, false) }), "related": rows(p.Related, 20, artistRow)}, nil
			},
		},
		{
			Name: "get_similar_tracks", Category: "discovery", Op: "similar",
			Description: "Get tracks similar to a given track (defaults to currently playing track).",
			Schema:      idOnly,
			Run: func(args map[string]any, _ *mcp.Call) (any, error) {
				t, err := a.target(args, "similar")
				if err != nil {
					return nil, err
				}
				ts, err := result(a, func() *online.Result[[]*model.Track] { return a.Content.Similar(t) })
				if err != nil {
					return nil, err
				}
				return map[string]any{"source": t.Source, "seedId": t.ID, "tracks": tracks(*ts)}, nil
			},
		},
		{
			Name: "start_station", Category: "radio", Op: "station", Writes: true,
			Description: "Start playing a radio station / endless mix by station ID.",
			Schema: obj(map[string]any{"source": typed("string"), "id": typed("string", "Station ID."),
				"name": typed("string", "Optional display name."), "seed": typed("string", "Optional seed track ID.")}, "id"),
			Run: func(args map[string]any, _ *mcp.Call) (any, error) {
				id := str(args, "id", "")
				if id == "" {
					return nil, mcp.UserError("id is required.")
				}
				src, err := a.source(str(args, "source", ""), "station")
				if err != nil {
					return nil, err
				}
				seed := str(args, "seed", "")
				if cur := main(a, func() *model.Track { return a.Playback.Current().Peek() }); seed == "" && cur != nil && cur.Source == src {
					seed = cur.ID
				}
				stays := main(a, a.Playback.Staying)
				got, err := await(a, func(done func(any, error)) {
					a.Content.Station(src, id, seed, func(ts []*model.Track, err error) { done(ts, err) })
				})
				if err != nil {
					return nil, err
				}
				songs := got.([]*model.Track)
				if len(songs) == 0 {
					return nil, mcp.UserError("The station has no songs to play.")
				}
				if err := a.playFound(stays, playback.Songs{Tracks: songs,
					Origin: model.Origin{Kind: model.FromStation, Source: src, ID: id, Name: str(args, "name", id)}}); err != nil {
					return nil, err
				}
				return main(a, func() map[string]any {
					return map[string]any{"ok": true, "source": src, "station": id, "queueLength": len(songs),
						"nowPlaying": track(a.Playback.Current().Peek())}
				}), nil
			},
		},
		{
			Name: "dislike_track", Category: "radio", Op: "dislike", Writes: true, Mutates: true,
			Description: "Mark a track as disliked (defaults to current track) and skip it if playing.",
			Schema:      obj(map[string]any{"source": typed("string"), "id": typed("string"), "station": typed("string")}),
			Run: func(args map[string]any, _ *mcp.Call) (any, error) {
				t, err := a.target(args, "dislike")
				if err != nil {
					return nil, err
				}
				if _, err := await(a, func(done func(any, error)) {
					station := str(args, "station", "")
					if st, ok := a.Playback.Station(); ok && station == "" && st.Source == t.Source {
						station = st.ID
					}
					if cur := a.Playback.Current().Peek(); cur != nil && cur.Key() == t.Key() {
						a.Playback.Skip(cur)
					}
					a.Content.Dislike(t, station, func(err error) { done(nil, err) })
				}); err != nil {
					return nil, err
				}
				return map[string]any{"ok": true, "source": t.Source, "id": t.ID}, nil
			},
		},
		{
			Name: "get_hot_searches", Category: "discovery", Op: "hotSearches",
			Description: "Get trending / hot search keywords from a music source.",
			Schema:      obj(map[string]any{"source": typed("string")}),
			Run: func(args map[string]any, _ *mcp.Call) (any, error) {
				src := main(a, a.activeSource)
				if want := str(args, "source", ""); want != "" && want != src {
					return nil, mcp.UserError("Hot searches come from the active source; switch_source first.")
				}
				hs, err := result(a, func() *online.Result[[]model.HotSearch] { return a.Content.HotSearches() })
				if err != nil {
					return nil, err
				}
				items := []map[string]any{}
				for _, h := range *hs {
					m := map[string]any{"word": h.Word}
					if h.Hint != "" {
						m["hint"] = h.Hint
					}
					items = append(items, m)
				}
				return map[string]any{"source": src, "items": items}, nil
			},
		},
		{
			Name: "get_comments", Category: "comments", Op: "comments",
			Description: "Get comments for a track (defaults to currently playing track).",
			Schema: obj(map[string]any{"source": typed("string"), "id": typed("string"),
				"sort":   map[string]any{"type": "string", "enum": []string{"hot", "new"}, "default": "hot"},
				"offset": map[string]any{"type": "integer", "minimum": 0, "default": 0}}),
			Run: func(args map[string]any, _ *mcp.Call) (any, error) {
				t, err := a.target(args, "comments")
				if err != nil {
					return nil, err
				}
				v, err := await(a, func(done func(any, error)) {
					a.Content.Comments(t, str(args, "sort", "hot"), max(integer(args, "offset", 0), 0), func(p *model.CommentPage, err error) { done(p, err) })
				})
				if err != nil {
					return nil, err
				}
				p, _ := v.(*model.CommentPage)
				if p == nil {
					p = &model.CommentPage{}
				}
				list := []map[string]any{}
				for _, c := range p.Comments {
					m := map[string]any{"id": c.ID, "user": c.UserName, "text": c.Text, "likes": c.Likes, "liked": c.Liked}
					if !c.Time.IsZero() {
						m["time"] = c.Time.UTC().Format(time.RFC3339)
					}
					if c.ReplyTo != nil {
						m["replyTo"] = map[string]any{"id": c.ReplyTo.ID, "user": c.ReplyTo.UserName, "text": c.ReplyTo.Text}
					}
					list = append(list, m)
				}
				return map[string]any{"source": t.Source, "id": t.ID, "total": p.Total, "more": p.More, "comments": list}, nil
			},
		},
		{
			Name: "post_comment", Category: "comments", Op: "postComment", Writes: true, Destructive: true, NotIdempotent: true, Mutates: true,
			Description: "Post a comment on a track (or reply to an existing comment).",
			Schema:      obj(map[string]any{"source": typed("string"), "id": typed("string"), "text": typed("string"), "replyTo": typed("string")}, "text"),
			Run: func(args map[string]any, _ *mcp.Call) (any, error) {
				text := str(args, "text", "")
				if text == "" {
					return nil, mcp.UserError("text is required.")
				}
				t, err := a.target(args, "postComment")
				if err != nil {
					return nil, err
				}
				v, err := await(a, func(done func(any, error)) {
					a.Content.PostComment(t, text, str(args, "replyTo", ""), func(c *model.Comment, err error) { done(c, err) })
				})
				if err != nil {
					return nil, err
				}
				out := map[string]any{"ok": true, "source": t.Source, "id": t.ID}
				if c, _ := v.(*model.Comment); c != nil {
					out["commentId"] = c.ID
				}
				return out, nil
			},
		},
		{
			Name: "like_comment", Category: "comments", Op: "likeComment", Writes: true, Mutates: true,
			Description: "Like or unlike a track comment.",
			Schema: obj(map[string]any{"source": typed("string"), "id": typed("string"), "commentId": typed("string"),
				"liked": map[string]any{"type": "boolean", "default": true}}, "commentId"),
			Run: func(args map[string]any, _ *mcp.Call) (any, error) {
				cid := str(args, "commentId", "")
				if cid == "" {
					return nil, mcp.UserError("commentId is required.")
				}
				t, err := a.target(args, "likeComment")
				if err != nil {
					return nil, err
				}
				on, ok := boolean(args, "liked")
				if !ok {
					on = true
				}
				if _, err := await(a, func(done func(any, error)) {
					a.Content.LikeComment(t, cid, on, func(err error) { done(nil, err) })
				}); err != nil {
					return nil, err
				}
				return map[string]any{"ok": true, "commentId": cid, "liked": on}, nil
			},
		},
		{
			Name: "list_sources", Category: "sources",
			Description: "List all loaded music sources (local library and plugins), login status, and supported operations.",
			Schema:      obj(map[string]any{}),
			Run:         func(map[string]any, *mcp.Call) (any, error) { return main(a, a.sources), nil },
		},
		{
			Name: "switch_source", Category: "sources", Writes: true,
			Description: "Switch the active music source in YesPlayMusic.",
			Schema:      obj(map[string]any{"source": typed("string", "Target music source ID.")}, "source"),
			Run: func(args map[string]any, c *mcp.Call) (any, error) {
				id := str(args, "source", "")
				if id == "" {
					return nil, mcp.UserError("source is required.")
				}
				if id != model.SourceLocal && main(a, func() bool { return a.Plugins.Plugin(id) == nil }) {
					return nil, mcp.UserError(fmt.Sprintf("Music source %q not found.", id))
				}
				main(a, func() any { a.Plugins.SetSource(id); return nil })
				return map[string]any{"ok": true, "activeSource": main(a, a.activeSource)}, nil
			},
		},
		{
			Name: "rescan_local_library", Category: "sources", Writes: true,
			Description: "Rescan local music folders to refresh the local library.",
			Schema:      obj(map[string]any{}),
			Run: func(map[string]any, *mcp.Call) (any, error) {
				if a.Rescan == nil {
					return nil, mcp.UserError("No music folders to scan.")
				}
				main(a, func() any { a.Rescan(); return nil })
				return map[string]any{"ok": true, "albumsCount": main(a, func() int { return len(a.Library.Albums()) })}, nil
			},
		},
		{
			Name: "navigate_to", Category: "navigation", Writes: true,
			Description: "Navigate the YesPlayMusic UI to a tab/route or open/close the Now Playing overlay.",
			Schema: obj(map[string]any{
				"tab":        map[string]any{"type": "string", "enum": []string{"home", "discover", "library", "search", "settings"}},
				"route":      typed("string", "Explicit in-app route (e.g. /settings, /search)."),
				"nowPlaying": typed("boolean", "Open or close the Now Playing view."),
				"npTab":      map[string]any{"type": "string", "enum": []string{"lyrics", "queue", "similar", "comments"}},
			}),
			Run: func(args map[string]any, _ *mcp.Call) (any, error) {
				tab := str(args, "tab", "")
				if r := strings.TrimPrefix(str(args, "route", ""), "/"); tab == "" && r != "" {
					tab = r
				}
				pages := map[string]navigation.Page{"home": navigation.Home, "discover": navigation.Discover, "library": navigation.Library, "search": navigation.Search, "settings": navigation.Settings, "profile": navigation.Profile}
				page, known := pages[tab]
				if tab != "" && !known {
					return nil, mcp.UserError(fmt.Sprintf("Unknown tab or route %q.", tab))
				}
				np, hasNP := boolean(args, "nowPlaying")
				npTabs := map[string]navigation.Tab{"lyrics": navigation.Lyrics, "queue": navigation.Queue, "similar": navigation.Similar, "comments": navigation.Comments}
				npTab, hasTab := npTabs[str(args, "npTab", "")]
				main(a, func() any {
					nav := a.Navigation
					if known {
						nav.CloseNowPlaying()
						if page == navigation.Library {
							nav.Go(nav.Library())
						} else {
							nav.Go(navigation.Route{Page: page})
						}
					}
					switch {
					case hasNP && !np:
						nav.CloseNowPlaying()
					case hasTab || (hasNP && np):
						nav.OpenNowPlaying(npTab)
					}
					return nil
				})
				return map[string]any{"ok": true}, nil
			},
		},
	}
}
