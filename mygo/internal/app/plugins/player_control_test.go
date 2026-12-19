package plugins

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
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
		if reset == "revoke-grant" {
			dispatch()
		}
		select {
		case err := <-done:
			if !errors.Is(err, errControlDenied) || calls != 0 {
				t.Fatalf("%s: err=%v calls=%d", reset, err, calls)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("stale request is still waiting for the dispatcher")
		}
		if reset == "reload" {
			dispatch()
			if calls != 0 {
				t.Fatal("stale dispatch reached playback")
			}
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

func TestPlaybackGrantWriteFailureAndRetry(t *testing.T) {
	file := platform.NewPrefsFile(t.TempDir())
	prefs := settings.New(file)
	e := newEnv(t, func(o *Options) { o.Prefs = prefs })
	dir := filepath.Join(e.tmp, "support", "plugins", "remote")
	writePlugin(t, dir, pluginSpec{id: "remote"})
	if err := os.WriteFile(filepath.Join(dir, "plugin.json"), []byte(`{"id":"remote","name":"Remote","permissions":{"player":["control"]}}`), 0644); err != nil {
		t.Fatal(err)
	}
	m := e.m
	m.Load()
	source := m.Plugin("remote")
	if source == nil {
		t.Fatal("plugin did not load")
	}
	man := source.Manifest()
	blockWrites := func() {
		t.Helper()
		if err := os.Mkdir(file.Path()+".tmp", 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(file.Path()+".tmp", "keep"), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	unblockWrites := func() {
		t.Helper()
		if err := os.RemoveAll(file.Path() + ".tmp"); err != nil {
			t.Fatal(err)
		}
	}
	onDisk := func() bool {
		return len(settings.New(file).Plugins().AllowPlayback) != 0
	}
	blockWrites()
	if err := m.SetAllowPlayback(man, true); err == nil || m.PlaybackAllowed("remote") || onDisk() {
		t.Fatalf("failed grant became effective: %v", err)
	}
	unblockWrites()
	if err := m.SetAllowPlayback(man, true); err != nil || !m.PlaybackAllowed("remote") || !onDisk() {
		t.Fatalf("grant retry did not persist: %v", err)
	}

	blockWrites()
	calls := 0
	m.o.SetPlaying = func(bool) { calls++ }
	queued := make(chan func(), 1)
	m.o.Post = func(f func()) { queued <- f }
	done := make(chan error, 1)
	go func() { done <- m.controlPlaying(source, true) }()
	var dispatch func()
	select {
	case dispatch = <-queued:
	case <-time.After(2 * time.Second):
		t.Fatal("request was not queued")
	}
	if err := m.SetAllowPlayback(man, false); err == nil || m.PlaybackAllowed("remote") || !onDisk() {
		t.Fatalf("failed revoke did not keep the in-memory and on-disk grants distinct: %v", err)
	}
	dispatch()
	if err := <-done; !errors.Is(err, errControlDenied) || calls != 0 {
		t.Fatalf("queued command survived revocation: %v, calls=%d", err, calls)
	}
	if err := m.controlPlaying(source, false); !errors.Is(err, errControlDenied) {
		t.Fatalf("new command survived revocation: %v", err)
	}
	if err := m.SetAllowPlayback(man, false); err == nil {
		t.Fatal("reported a successful retry while writes were still blocked")
	}
	unblockWrites()
	if err := m.SetAllowPlayback(man, false); err != nil || m.PlaybackAllowed("remote") || onDisk() {
		t.Fatalf("retry did not revoke the grant for future sessions: %v", err)
	}
	m.o.Post = nil
}
