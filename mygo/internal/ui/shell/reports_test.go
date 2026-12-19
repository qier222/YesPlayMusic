package shell_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/player"
)

// toItself lets a plugin reach servers on this computer.
const toItself = `,"permissions":{"network":["127.0.0.1"]}`

// history is a made-up service that plugins tell what plays.
type history struct {
	*httptest.Server
	mu   sync.Mutex
	told []string
	fail bool
}

func newHistory(t *testing.T) *history {
	h := &history{}
	h.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		h.mu.Lock()
		defer h.mu.Unlock()
		h.told = append(h.told, strings.TrimPrefix(r.URL.Path, "/")+" "+string(body))
		if h.fail {
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	t.Cleanup(h.Close)
	return h
}

// of is what was told under name, such as "a/scrobble".
func (h *history) of(name string) []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []string
	for _, x := range h.told {
		if rest, ok := strings.CutPrefix(x, name+" "); ok {
			out = append(out, rest)
		}
	}
	return out
}

// reporter passes on all it is told to the service, as name. who is the
// account it has, "null" for none.
func (h *history) reporter(name, who string) string {
	account := ""
	if who != "" {
		account = "export function account() { return " + who + "; }"
	}
	return fmt.Sprintf(`
async function tell(what, said) {
  const r = await fetch(%q + "/%s/" + what, { method: "POST", body: JSON.stringify(said) });
  if (!r.ok) throw new Error("the service is down");
}
export const nowPlaying = ({ track }) => tell("now", track.name);
export const scrobble = ({ track, startedAt, played }) => tell("scrobble", [track.name, track.source, track.duration, played, startedAt]);
export const playback = ({ track, playing, position }) => tell("state", [track?.name ?? null, playing, position]);
%s
`, h.URL, name, account)
}

// listen has the engine play from one second to another of the current song.
func (w *window) listen(from, to float64) {
	for at := from; at <= to; at += 0.5 {
		w.playback.Handle(player.Event{Kind: player.EventPosition, ID: w.engine.load, Time: time.Duration(at * float64(time.Second))})
	}
	w.step(10 * time.Millisecond)
}

// settle waits for what is told late, or more than once, to have come.
func (w *window) settle() {
	for end := time.Now().Add(500 * time.Millisecond); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		w.step(10 * time.Millisecond)
	}
}

func (w *window) wantTold(h *history, name string, want ...string) {
	w.t.Helper()
	if got := h.of(name); !slices.Equal(got, want) {
		w.t.Errorf("%s was told %q, want %q", name, got, want)
	}
}

// heard are the names and the times played of what was scrobbled.
func (h *history) heard(t *testing.T, name string) []string {
	t.Helper()
	var out []string
	for _, x := range h.of(name + "/scrobble") {
		var v []any
		if err := json.Unmarshal([]byte(x), &v); err != nil || len(v) != 5 {
			t.Fatalf("scrobbled %q", x)
		}
		started, err := time.Parse(time.RFC3339, v[4].(string))
		if err != nil || time.Since(started).Abs() > time.Minute {
			t.Errorf("started at %v", v[4])
		}
		out = append(out, fmt.Sprint(v[:4]))
	}
	return out
}

// The songs listened to on this computer reach the plugins that keep a
// history, once each, whatever is done with them.
func TestListensReachThePlugins(t *testing.T) {
	h := newHistory(t)
	w := openPlugins(t)
	w.addSource("report.in", h.reporter("in", `{ id: "u", name: "U" }`), toItself)
	w.addSource("report.out", h.reporter("out", "null"), toItself)
	w.addSource("report.free", h.reporter("free", ""), toItself)
	w.until(func() bool { return w.plugins.Account("report.in") != nil })

	tracks := w.app.Library.Tracks().Peek() // of 200 seconds each
	w.playback.PlayInOrder(playback.Songs{Tracks: tracks[:3]})
	one, two := tracks[0].Title, tracks[1].Title
	w.listen(0, 50)
	w.playback.Toggle() // paused, the song stays
	w.listen(50, 50)
	w.playback.Toggle()
	w.playback.Scrub(150 * time.Second)
	w.listen(50.5, 60) // what plays while the user drags is not counted
	w.playback.Seek(120 * time.Second)
	w.listen(120, 168)
	w.settle()
	w.wantTold(h, "in/now", fmt.Sprintf("%q", one))
	if got := h.heard(t, "in"); len(got) != 0 {
		t.Errorf("scrobbled after 98 of 200 seconds: %q", got)
	}
	w.listen(168.5, 199)
	w.playback.Seek(0)
	w.listen(0, 150) // the same play, heard again
	w.until(func() bool { return len(h.of("in/scrobble")) > 0 && len(h.of("free/scrobble")) > 0 })
	w.settle()
	want := fmt.Sprintf("[%s local 200000 100000]", one)
	for _, name := range []string{"in", "free"} {
		if got := h.heard(t, name); !slices.Equal(got, []string{want}) {
			t.Errorf("%s was told of %q, want %q once", name, got, want)
		}
	}

	// The next song is another listen; skipped, it is none.
	w.playback.Next()
	w.listen(0, 20)
	w.playback.Previous() // to its start: 20 seconds in
	w.listen(0, 20)
	w.playback.Next()
	w.settle()
	w.wantTold(h, "in/now", fmt.Sprintf("%q", one), fmt.Sprintf("%q", two))

	// A song on repeat is a listen each time it ends.
	for w.playback.Repeat().Peek() != playback.RepeatOne {
		w.playback.CycleRepeat()
	}
	for range 2 {
		w.listen(0, 199)
		w.playback.Handle(player.Event{Kind: player.EventEnded, ID: w.engine.load})
	}
	w.until(func() bool { return len(h.of("in/scrobble")) == 3 })
	w.settle()
	if got := h.heard(t, "in"); len(got) != 3 || got[1] != got[2] || got[1] == got[0] {
		t.Errorf("scrobbled %q", got)
	}

	// Who is signed out is told nothing, nor is a plugin turned off.
	if got := append(h.of("out/now"), append(h.of("out/scrobble"), h.of("out/state")...)...); len(got) != 0 {
		t.Errorf("the plugin signed out was told %q", got)
	}
	w.plugins.SetEnabled("report.in", false)
	before := len(h.of("in/now")) + len(h.of("in/scrobble"))
	w.listen(0, 199)
	w.until(func() bool { return len(h.of("free/scrobble")) == 4 })
	if after := len(h.of("in/now")) + len(h.of("in/scrobble")); after != before {
		t.Error("the plugin turned off was told")
	}
}

// A duration-based plugin can record each completed play without also
// submitting a second listen when the scrobble threshold is crossed.
func TestFinalListenReachesPlugin(t *testing.T) {
	h := newHistory(t)
	w := openPlugins(t)
	js := fmt.Sprintf(`
export const playEnded = ({ track, startedAt, played }) =>
  fetch(%q, {method: "POST", body: JSON.stringify([track.id, startedAt, played])});
`, h.URL+"/ended")
	w.addSource("report.final", js, toItself)
	track := w.app.Library.Tracks().Peek()[0]
	w.playback.PlayInOrder(playback.Songs{Tracks: []*model.Track{track}})
	for w.playback.Repeat().Peek() != playback.RepeatOne {
		w.playback.CycleRepeat()
	}
	w.listen(0, 200)
	w.playback.Handle(player.Event{Kind: player.EventEnded, ID: w.engine.load})
	w.until(func() bool { return len(h.of("ended")) == 1 })
	w.listen(0, 3)
	w.playback.Clear()
	w.until(func() bool { return len(h.of("ended")) == 2 })
	w.settle()
	got := h.of("ended")
	if len(got) != 2 {
		t.Fatalf("got %d playEnded calls, want 2", len(got))
	}
	for i, want := range []float64{200000, 3000} {
		var args []any
		if err := json.Unmarshal([]byte(got[i]), &args); err != nil || len(args) != 3 || args[0] != track.ID || args[2] != want {
			t.Fatalf("playEnded %d = %s", i, got[i])
		}
		if started, err := time.Parse(time.RFC3339, args[1].(string)); err != nil || time.Since(started).Abs() > time.Minute {
			t.Errorf("unexpected startedAt: %v", args[1])
		}
	}
}

// A service that is down is told once: its plugin tries again, not the app.
func TestAListenThatFailsIsNotToldAgain(t *testing.T) {
	h := newHistory(t)
	h.fail = true
	w := openPlugins(t)
	w.addSource("report.free", h.reporter("free", ""), toItself)
	w.playback.PlayInOrder(playback.Songs{Tracks: w.app.Library.Tracks().Peek()[:1]})
	w.listen(0, 199)
	w.settle()
	if now, heard := len(h.of("free/now")), len(h.of("free/scrobble")); now != 1 || heard != 1 {
		t.Errorf("told %d and %d times", now, heard)
	}
}

// A song from an online source is told to every plugin, and to its own source
// as played.
func TestListensToAnOnlineSong(t *testing.T) {
	h := newHistory(t)
	w := openPlugins(t)
	w.addSource("report.free", h.reporter("free", ""), toItself)
	for _, id := range []string{"source.a", "source.b"} {
		w.addSource(id, fmt.Sprintf(`export function search() { return { tracks: [] }; }
export const played = ({ id }) => fetch(%q + "/%s/played", { method: "POST", body: id });`, h.URL, id), toItself)
	}
	w.plugins.SetSource("source.b") // plays on from another source
	long := &model.Track{Source: "source.a", ID: "long", Title: "长歌", Duration: 20 * time.Minute}
	short := &model.Track{Source: "source.a", ID: "short", Title: "短歌", Duration: 29 * time.Second}
	w.playback.PlayInOrder(playback.Songs{Tracks: []*model.Track{long, short}})
	w.listen(0, 241)
	w.playback.Next()
	w.listen(0, 29)
	w.until(func() bool { return len(h.of("free/now")) == 2 && len(h.of("source.a/played")) > 0 })
	w.settle()
	if got := h.heard(t, "free"); !slices.Equal(got, []string{"[长歌 source.a 1.2e+06 240000]"}) {
		t.Errorf("scrobbled %q", got)
	}
	w.wantTold(h, "source.a/played", "long")
	w.wantTold(h, "source.b/played")
}

// Discord and its like are told of each change of what plays, only the last of
// several at once.
func TestThePluginsAreToldWhatPlays(t *testing.T) {
	h := newHistory(t)
	w := openPlugins(t)
	w.addSource("report.free", h.reporter("free", ""), toItself)
	told := func(want ...string) {
		t.Helper()
		w.until(func() bool { return len(h.of("free/state")) >= len(want) })
		w.settle()
		w.wantTold(h, "free/state", want...)
	}
	tracks := w.app.Library.Tracks().Peek()[:3]
	last := tracks[2].Title
	w.playback.PlayInOrder(playback.Songs{Tracks: tracks})
	w.playback.Next()
	w.playback.Next()
	want := []string{fmt.Sprintf(`["%s",true,0]`, last)}
	told(want...)
	w.listen(0, 5) // playing on changes nothing
	told(want...)
	w.playback.Toggle()
	want = append(want, fmt.Sprintf(`["%s",false,5000]`, last))
	told(want...)
	w.playback.Toggle()
	w.playback.Toggle() // as it was told
	told(want...)
	w.playback.Seek(90 * time.Second)
	want = append(want, fmt.Sprintf(`["%s",false,90000]`, last))
	told(want...)
	w.playback.Clear()
	told(append(want, `[null,false,0]`)...)
}
