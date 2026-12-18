package online

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/cache"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

func keep(t *testing.T, d *Data, keys ...string) {
	t.Helper()
	for _, k := range keys {
		if _, err := Get(d, k, PolicyPlaylist, func() (*page, error) { return &page{"old"}, nil }); err != nil {
			t.Fatal(err)
		}
	}
}

func kept(d *Data, key string) bool {
	_, _, ok := (&Data{Dir: d.Dir}).peek(key, PolicyPlaylist)
	return ok
}

func audioOf(t *testing.T, keys ...string) *cache.Audio {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/mpeg")
		_, _ = w.Write([]byte(strings.Repeat("a", 4096)))
	}))
	t.Cleanup(srv.Close)
	a := &cache.Audio{Dir: t.TempDir(), TTL: time.Hour, IdleTimeout: 2 * time.Second}
	for _, k := range keys {
		if err := a.Cache(k, &model.AudioStream{URL: srv.URL + "/" + k}); err != nil {
			t.Fatal(err)
		}
	}
	return a
}

func hostFor(t *testing.T, d *Data, a *cache.Audio) (*PluginHost, *atomic.Int32) {
	var changed atomic.Int32
	h := &PluginHost{Content: &Content{Data: d}, Audio: a, Streams: &Streams{Audio: a},
		Changed: func() { changed.Add(1) }}
	t.Cleanup(h.Close)
	return h, &changed
}

func TestPluginInvalidatesItsPaths(t *testing.T) {
	d := &Data{Dir: t.TempDir()}
	keep(t, d, "s@guest/zh-CN/playlist/1", "s@guest/zh-CN/playlist/2", "s@u1/zh-CN/playlist/1", "t@guest/zh-CN/playlist/1")
	a := audioOf(t, "s@guest/9", "s@guest/8")
	h, changed := hostFor(t, d, a)
	h.Streams.preload("s@guest/9", &model.AudioStream{URL: "https://x/9"})

	if _, err := h.ask("s", "cache.invalidate", map[string]any{"paths": []string{"playlist/1", "stream/9"}}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, func() bool { return changed.Load() == 1 })
	for k, want := range map[string]bool{
		"s@guest/zh-CN/playlist/1": false, "s@u1/zh-CN/playlist/1": false,
		"s@guest/zh-CN/playlist/2": true, "t@guest/zh-CN/playlist/1": true,
	} {
		if kept(d, k) != want {
			t.Errorf("%s kept = %v, want %v", k, !want, want)
		}
	}
	if _, ok := a.Get("s@guest/9"); ok {
		t.Error("the song invalidated is still cached")
	}
	if _, ok := a.Get("s@guest/8"); !ok {
		t.Error("another song was dropped")
	}
	if _, _, ok := h.Streams.Ready(&model.Track{Source: "s", ID: "9"}); ok {
		t.Error("the stream found ahead is still used")
	}
}

func TestPluginInvalidatesAll(t *testing.T) {
	d := &Data{Dir: t.TempDir()}
	keep(t, d, "s@guest/zh-CN/home", "t@guest/zh-CN/home")
	h, changed := hostFor(t, d, audioOf(t))
	if _, err := h.ask("s", "cache.invalidate", map[string]any{"paths": nil}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, func() bool { return changed.Load() == 1 })
	if kept(d, "s@guest/zh-CN/home") || !kept(d, "t@guest/zh-CN/home") {
		t.Error("all of one source was not invalidated alone")
	}
}

func TestDroppedForgetsEveryAccount(t *testing.T) {
	d := &Data{Dir: filepath.Join(t.TempDir(), "requests")}
	keep(t, d, "s@guest/zh-CN/home", "s@u1/zh-CN/album/1", "so@guest/zh-CN/home")
	a := audioOf(t, "s@u1/1", "so@guest/1")
	h, changed := hostFor(t, d, a)
	h.Dropped("s")
	if kept(d, "s@guest/zh-CN/home") || kept(d, "s@u1/zh-CN/album/1") || !kept(d, "so@guest/zh-CN/home") {
		t.Error("dropped the wrong content")
	}
	if _, ok := a.Get("s@u1/1"); ok {
		t.Error("audio kept")
	}
	if _, ok := a.Get("so@guest/1"); !ok {
		t.Error("another source's audio was dropped")
	}
	if changed.Load() != 1 {
		t.Error("not told")
	}
}

func TestPlayerAsksAreAnswered(t *testing.T) {
	h, _ := hostFor(t, &Data{}, nil)
	h.Player = func(op string) any { return op }
	for _, op := range []string{"player.current", "player.lyrics"} {
		if v, err := h.ask("s", op, nil); err != nil || v != op {
			t.Errorf("%s: %v %v", op, v, err)
		}
	}
	if _, err := h.ask("s", "nope", nil); err == nil {
		t.Error("an unknown ask was answered")
	}
}

func waitUntil(t *testing.T, cond func() bool) {
	t.Helper()
	for range 300 {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("timed out")
}

func TestEachAccountHasItsOwnContent(t *testing.T) {
	d := &Data{Dir: t.TempDir()}
	who := ""
	c := &Content{Data: d, Account: func(string) string { return who }}
	if k := c.key("s", "library/tracks"); k != "s@guest/zh-CN/library/tracks" {
		t.Errorf("signed out: %s", k)
	}
	keep(t, d, c.key("s", "playlist/1"))
	who = "u1"
	if k := c.key("s", "playlist/1"); k != "s@u1/zh-CN/playlist/1" {
		t.Errorf("signed in: %s", k)
	}
	if kept(d, c.key("s", "playlist/1")) {
		t.Error("an account sees what was kept signed out")
	}
	st := &Streams{Space: c.Space}
	if k := st.Key(&model.Track{Source: "s", ID: "9"}); k != "s@u1/9" {
		t.Errorf("audio key %s", k)
	}
}
