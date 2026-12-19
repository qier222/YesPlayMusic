package plugins

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/plugin"
)

func TestQueuedControlDiesOnRevokeRegrantOrReload(t *testing.T) {
	e := newEnv(t, nil)
	dir := filepath.Join(e.tmp, "support", "plugins", "remote")
	writePlugin(t, dir, pluginSpec{id: "remote"})
	if err := os.WriteFile(filepath.Join(dir, "plugin.json"), []byte(`{"id":"remote","name":"Remote","permissions":{"player":["control"]}}`), 0644); err != nil {
		t.Fatal(err)
	}
	m := e.m
	m.Load()
	s := m.Plugin("remote")
	if s == nil {
		t.Fatal("not loaded")
	}
	// Hold the actual main-thread command between its two permission checks.
	var calls int
	m.o.SetPlaying = func(bool) { calls++ }
	if err := m.SetAllowPlayback(s.Manifest(), true); err != nil {
		t.Fatal(err)
	}
	for _, reset := range []string{"revoke-grant", "reload"} {
		q := make(chan func(), 1)
		m.o.Post = func(f func()) { q <- f }
		done := make(chan error, 1)
		go func(s *plugin.Source) { done <- m.controlPlaying(s, true) }(s)
		var dispatch func()
		select {
		case dispatch = <-q:
		case <-time.After(2 * time.Second):
			t.Fatal("no request")
		}
		if reset == "revoke-grant" {
			if err := m.SetAllowPlayback(s.Manifest(), false); err != nil {
				t.Fatal(err)
			}
			if err := m.SetAllowPlayback(s.Manifest(), true); err != nil {
				t.Fatal(err)
			}
		} else {
			// Reload posts lifecycle notifications. The command itself stays suspended.
			m.o.Post = nil
			m.Load()
		}
		dispatch()
		if err := <-done; !errors.Is(err, errControlDenied) || calls != 0 {
			t.Fatalf("%s: err=%v calls=%d", reset, err, calls)
		}
	}
	if err := m.SetAllowPlayback(s.Manifest(), true); !errors.Is(err, errControlDenied) {
		t.Fatal("accepted a stale settings sheet", err)
	}
}

func TestPlaybackGrantDoesNotTransferToAnotherPluginFolder(t *testing.T) {
	e := newEnv(t, nil)
	e.m.Load()
	makePlugin := func(folder string) string {
		dir := filepath.Join(e.tmp, folder)
		writePlugin(t, dir, pluginSpec{id: "bridge"})
		err := os.WriteFile(filepath.Join(dir, "plugin.json"), []byte(`{"id":"bridge","name":"Bridge","permissions":{"player":["control"]}}`), 0644)
		if err != nil {
			t.Fatal(err)
		}
		return dir
	}
	first, second := makePlugin("one"), makePlugin("two")
	e.installFolder(t, first)
	if err := e.m.SetAllowPlayback(e.m.ManifestOf("bridge"), true); err != nil {
		t.Fatal(err)
	}
	e.installFolder(t, first)
	if !e.m.PlaybackAllowed("bridge") {
		t.Fatal("same install origin lost grant")
	}
	e.installFolder(t, second)
	if e.m.PlaybackAllowed("bridge") {
		t.Fatal("replacement acquired old grant")
	}
}
