// Package agent gives the MCP server its tools over the app: what plays,
// the queue, searching and the sources, as Flutter's in-app server.
package agent

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/library"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/likes"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/online"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playlists"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/plugins"
	"github.com/qier222/YesPlayMusic/mygo/internal/mcp"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
)

// Timeout is how long a tool waits for the app or a source.
var Timeout = 20 * time.Second

// App is what the tools act on. Post runs a function on the main thread.
type App struct {
	Playback   *playback.Playback
	Library    *library.Library
	Likes      *likes.Likes
	Playlists  *playlists.Playlists
	Content    *online.Content
	Plugins    *plugins.Manager
	Navigation *navigation.Navigation
	Post       func(func())
	// Art reads a cover as PNG or JPEG, done on the main thread with nil for
	// none.
	Art func(cover string, done func([]byte))
	// Lyrics are those of a song of any source, nil without any; called off
	// the main thread.
	Lyrics func(*model.Track) *model.Lyrics
	// Rescan scans the music folders again.
	Rescan func()
}

// Tools are the tools over app, and app as their Env.
func Tools(a *App) []*mcp.Tool { return slices.Concat(coreTools(a), lazyTools(a), listTools(a)) }

// main runs fn on the main thread and waits for it.
func main[T any](a *App, fn func() T) T {
	ch := make(chan T, 1)
	a.Post(func() { ch <- fn() })
	return <-ch
}

type answer struct {
	v   any
	err error
}

// await starts fn on the main thread, and waits for its answer.
func await(a *App, fn func(done func(any, error))) (any, error) {
	ch := make(chan answer, 1)
	a.Post(func() { fn(func(v any, err error) { ch <- answer{v, err} }) })
	select {
	case r := <-ch:
		return r.v, r.err
	case <-time.After(Timeout):
		return nil, errors.New("timed out")
	}
}

// result waits for what a source is asked to load.
func result[T any](a *App, load func() *online.Result[T]) (*T, error) {
	r := main(a, load)
	deadline := time.Now().Add(Timeout)
	for {
		st := main(a, func() loadState[T] { return loadState[T]{r.Value().Peek(), r.Err().Peek(), r.Loading().Peek()} })
		v, err, loading := st.v, st.err, st.loading
		if !loading && (v != nil || err != nil) {
			return v, err
		}
		if time.Now().After(deadline) {
			return nil, errors.New("timed out")
		}
		time.Sleep(30 * time.Millisecond)
	}
}

// Can tells whether the library or a loaded plugin does op.
func (a *App) Can(op string) bool {
	return main(a, func() bool { return a.can(op) })
}

func (a *App) can(op string) bool {
	if a.localCan(op) {
		return true
	}
	for _, s := range a.Plugins.State().Plugins {
		if s.Can(op) {
			return true
		}
	}
	return false
}

// Here is the app as an Env on the main thread, as for the settings.
func (a *App) Here() mcp.Env { return here{a} }

type here struct{ a *App }

func (h here) Can(op string) bool { return h.a.can(op) }

// Resource reads one of the server's resources.
func (a *App) Resource(uri string) (any, bool) {
	switch uri {
	case "ypm://now-playing":
		return main(a, a.nowPlaying), true
	case "ypm://queue":
		return main(a, func() any { return a.queueList(0, 1<<30) }), true
	case "ypm://sources":
		return main(a, a.sources), true
	}
	return nil, false
}

func str(args map[string]any, key, fallback string) string {
	if v, ok := args[key].(string); ok {
		return strings.TrimSpace(v)
	}
	return fallback
}

func integer(args map[string]any, key string, fallback int) int {
	switch v := args[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case string:
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func number(args map[string]any, key string) (float64, bool) {
	switch v := args[key].(type) {
	case float64:
		return v, true
	case int:
		return float64(v), true
	case string:
		f, err := strconv.ParseFloat(v, 64)
		return f, err == nil
	}
	return 0, false
}

func boolean(args map[string]any, key string) (bool, bool) {
	switch v := args[key].(type) {
	case bool:
		return v, true
	case string:
		switch strings.ToLower(v) {
		case "true":
			return true, true
		case "false":
			return false, true
		}
	}
	return false, false
}

func round(f float64, places int) float64 {
	p, _ := strconv.ParseFloat(strconv.FormatFloat(f, 'f', places, 64), 64)
	return p
}

// track is a song as the tools tell it, as Flutter's.
func track(t *model.Track) map[string]any {
	if t == nil {
		return map[string]any{"title": "", "artist": "", "duration": 0}
	}
	m := map[string]any{"title": t.Title, "artist": t.ArtistNames(), "duration": int(t.Duration.Round(time.Second) / time.Second)}
	if t.Album.Name != "" {
		m["album"] = t.Album.Name
	}
	if t.ID != "" {
		m["source"], m["id"] = t.Source, t.ID
	}
	if t.Album.ID != "" {
		m["albumId"] = t.Album.ID
	}
	if t.Unavailable {
		m["unavailable"] = true
	}
	return m
}

func tracks(ts []*model.Track) []map[string]any {
	out := []map[string]any{}
	for _, t := range ts {
		out = append(out, track(t))
	}
	return out
}

func (a *App) activeSource() string {
	if s := a.Content.Source(); s != "" {
		return s
	}
	return model.SourceLocal
}

// nowPlaying is what plays now; on the main thread.
func (a *App) nowPlaying() any {
	pb := a.Playback
	cur := pb.Current().Peek()
	pos, dur := pb.Position().Peek().Seconds(), pb.Duration().Peek().Seconds()
	progress := 0.0
	if dur > 0 {
		progress = pos / dur
	}
	liked := cur != nil && a.Likes != nil && a.Likes.Has(cur.Key())
	m := map[string]any{
		"playing": pb.Playing().Peek(), "hasQueue": cur != nil,
		"position": round(pos, 2), "duration": int(dur + 0.5), "progress": round(progress, 4),
		"volume": round(pb.Volume().Peek(), 3), "muted": pb.Muted().Peek(),
		"shuffle": pb.Shuffle().Peek(), "repeat": string(pb.Repeat().Peek()), "liked": liked,
		"queueIndex": 0, "queueLength": a.queueLength(), "queueName": pb.Origin().Peek().Name,
		"activeSource": a.activeSource(),
	}
	if cur == nil {
		m["queueIndex"] = -1
	}
	t := track(cur)
	t["duration"] = int(dur + 0.5)
	m["track"] = t
	return m
}

func (a *App) queueLength() int {
	n := len(a.Playback.UpNext().Peek())
	if a.Playback.Current().Peek() != nil {
		n++
	}
	return n
}

// queue is the current song then those after it, as Go keeps the queue.
func (a *App) queue() []*model.Track {
	var out []*model.Track
	if c := a.Playback.Current().Peek(); c != nil {
		out = append(out, c)
	}
	for _, e := range a.Playback.UpNext().Peek() {
		out = append(out, e.Track)
	}
	return out
}

func (a *App) queueList(offset, limit int) map[string]any {
	q := a.queue()
	offset = min(max(offset, 0), len(q))
	end := min(offset+limit, len(q))
	list := []map[string]any{}
	for i := offset; i < end; i++ {
		m := track(q[i])
		m["index"], m["current"] = i, i == 0
		list = append(list, m)
	}
	index := 0
	if len(q) == 0 {
		index = -1
	}
	return map[string]any{"index": index, "total": len(q), "queueName": a.Playback.Origin().Peek().Name, "tracks": list}
}

// sources are the library and the plugins loaded; on the main thread.
func (a *App) sources() any {
	active := a.activeSource()
	list := []map[string]any{{"id": model.SourceLocal, "name": l10n.SourceLocal(), "active": active == model.SourceLocal, "loggedIn": false, "ops": localOps}}
	for _, s := range a.Plugins.State().Plugins {
		ops := slices.Clone(s.Ops())
		sort.Strings(ops)
		m := map[string]any{"id": s.ID(), "name": s.Info().Name, "active": s.ID() == active, "ops": ops}
		acc := a.Plugins.Account(s.ID())
		m["loggedIn"] = acc != nil
		if acc != nil {
			m["account"] = map[string]any{"id": acc.ID, "name": acc.Name}
		}
		list = append(list, m)
	}
	return map[string]any{"activeSource": active, "sources": list}
}

// source picks the source a tool asks, or the active one, or the first
// that does op.
func (a *App) source(requested, op string) (string, error) {
	p := main(a, func() pair[string, error] {
		id, err := a.pick(requested, op)
		return pair[string, error]{id, err}
	})
	return p.unpack()
}

func (a *App) pick(requested, op string) (string, error) {
	can := func(id string) bool {
		if id == model.SourceLocal {
			return op == "" || slices.Contains(localOps, op)
		}
		s := a.Plugins.Plugin(id)
		return s != nil && (op == "" || s.Can(op))
	}
	exists := func(id string) bool { return id == model.SourceLocal || a.Plugins.Plugin(id) != nil }
	id := requested
	if id == "" {
		id = a.activeSource()
	}
	if exists(id) && can(id) {
		return id, nil
	}
	if requested != "" {
		if !exists(id) {
			return "", mcp.UserError(fmt.Sprintf("Music source %q not found.", id))
		}
		return "", sourceError{"unsupported", fmt.Sprintf("Source %q does not support %s.", id, op)}
	}
	if op != "" {
		for _, s := range a.Plugins.State().Plugins {
			if s.Can(op) {
				return s.ID(), nil
			}
		}
		if a.localCan(op) {
			return model.SourceLocal, nil
		}
		return "", sourceError{"unsupported", "No loaded music source supports " + op + "."}
	}
	return "", mcp.UserError("No music source available.")
}

// sourceError is a source's refusal, with its code, as Flutter's.
type sourceError struct{ code, msg string }

func (e sourceError) Error() string { return e.msg }
func (e sourceError) Code() string  { return e.code }

type loadState[T any] struct {
	v       *T
	err     error
	loading bool
}

// pair carries two values back from the main thread.
type pair[A, B any] struct {
	a A
	b B
}

func (p pair[A, B]) unpack() (A, B) { return p.a, p.b }
