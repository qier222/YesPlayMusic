package plugin

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

func startSource(t *testing.T, dir, data string, mod func(*SourceOptions)) *Source {
	t.Helper()
	o := SourceOptions{DataRoot: data}
	if mod != nil {
		mod(&o)
	}
	s, err := StartSource(dir, o)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

func wantKind(t *testing.T, err error, kind model.SourceErrorKind) {
	t.Helper()
	var se *model.SourceError
	if !errors.As(err, &se) || se.Kind != kind {
		t.Errorf("error %v, want kind %d", err, kind)
	}
}

func TestPluginAsASource(t *testing.T) {
	tmp := t.TempDir()
	server := fixtureServer(t).URL
	plugins, data := filepath.Join(tmp, "plugins"), filepath.Join(tmp, "data")
	s := startSource(t, writeFixture(t, plugins, "fixture", nil), data, nil)
	if !s.Can(OpSearch) || s.Can(OpAlbum) || strings.Contains(strings.Join(s.Ops(), ","), "misc") {
		t.Errorf("ops = %v", s.Ops())
	}
	_, err := s.Album("x")
	wantKind(t, err, model.SourceUnsupported)
	if err := s.SetSetting("server", server); err != nil {
		t.Fatal(err)
	}
	r, err := s.Search("Hammer", model.SearchTracks, 0)
	if err != nil || len(r.Tracks) != 1 || r.Tracks[0].Title != "Hammer|1" || r.Tracks[0].Key() != "fixture:1" {
		t.Fatalf("search = %+v, %v", r, err)
	}
	st, err := s.Stream(r.Tracks[0].ID, "lossless")
	if err != nil || !strings.HasSuffix(st.URL, "/bin?q=lossless") {
		t.Errorf("stream = %+v, %v", st, err)
	}
	if st, err := s.Stream("ticket", "high"); err != nil || st.ExpiresAt.UnixMilli() != 1893456000000 {
		t.Fatalf("ticket deadline: %+v %v", st, err)
	}
	if st, err := s.Stream("invalid-ticket", "high"); err != nil || !st.ExpiresAt.IsZero() {
		t.Fatalf("legacy stream with nonnumeric expiry: %+v, %v", st, err)
	}
	_, err = s.Stream("bad", "high")
	wantKind(t, err, model.SourceFailed)
	if st, err := s.Stream("own", "high"); err != nil || !strings.HasSuffix(st.URL, "/fixture/index.js") {
		t.Errorf("own = %+v, %v", st, err)
	}
	_, err = s.Lyrics("1")
	wantKind(t, err, model.SourceSignIn)
	s.Close()
	again := startSource(t, filepath.Join(plugins, "fixture"), data, nil)
	if again.Setting("server") != server {
		t.Errorf("setting = %q", again.Setting("server"))
	}
	again.Close()
	_, err = again.Home()
	wantKind(t, err, model.SourceStopped)
}

func TestPluginLyricsKeepWordsOut(t *testing.T) {
	tmp := t.TempDir()
	s := startSource(t, writeFixture(t, filepath.Join(tmp, "plugins"), "fixture", nil), filepath.Join(tmp, "data"), nil)
	l, err := s.Lyrics("enhanced")
	if err != nil || l == nil || len(l.Lines) != 1 || l.Lines[0].Text != "Open the door" || l.Lines[0].Translation != "把门打开" || l.Lines[0].Start != 2*time.Second {
		t.Errorf("lyrics = %+v, %v", l, err)
	}
}

func TestPluginNowPlayingAndScrobble(t *testing.T) {
	tmp := t.TempDir()
	s := startSource(t, writeFixture(t, filepath.Join(tmp, "plugins"), "fixture", nil), filepath.Join(tmp, "data"), nil)
	tr := &model.Track{ID: "7", Title: "晚风", Source: "local", Duration: 200 * time.Second}
	if err := s.NowPlaying(tr); err != nil {
		t.Fatal(err)
	}
	v, _ := s.Invoke("store", map[string]any{"v": nil})
	want := []any{"now", map[string]any{"id": "7", "source": "local", "name": "晚风", "album": map[string]any{}, "duration": 200000.0}}
	if !reflect.DeepEqual(v, want) {
		t.Errorf("now = %v", v)
	}
	if err := s.Scrobble(tr, time.Date(2026, 11, 24, 8, 30, 0, 0, time.UTC), 100*time.Second); err != nil {
		t.Fatal(err)
	}
	v, _ = s.Invoke("store", map[string]any{"v": nil})
	got := v.([]any)[1].(map[string]any)
	if v.([]any)[0] != "scrobble" || got["startedAt"] != "2026-11-24T08:30:00.000Z" || got["played"] != 100000.0 ||
		got["track"].(map[string]any)["source"] != "local" {
		t.Errorf("scrobble = %v", v)
	}
}

func TestPluginComments(t *testing.T) {
	tmp := t.TempDir()
	s := startSource(t, writeFixture(t, filepath.Join(tmp, "plugins"), "fixture", nil), filepath.Join(tmp, "data"), nil)
	p, err := s.Comments("t1", "new", 0)
	if err != nil || p.Total != 3 || !p.More || len(p.Comments) != 1 {
		t.Fatalf("comments = %+v, %v", p, err)
	}
	c := p.Comments[0]
	if c.ID != "new-0" || c.UserName != "晚风" || c.Likes != 2 || c.ReplyTo.UserName != "Sea" || c.ReplyTo.Text != "隔着一层水" ||
		c.Time.UnixMilli() != 1700000000000 {
		t.Errorf("comment = %+v", c)
	}
	posted, err := s.PostComment("t1", "你好", "c9")
	if err != nil || posted.Text != "t1:你好:c9" {
		t.Errorf("posted = %+v, %v", posted, err)
	}
	if err := s.LikeComment("t1", "bad", true); err == nil {
		t.Error("liking a bad comment worked")
	}
}

func TestStartAllSkipsBrokenPlugins(t *testing.T) {
	tmp := t.TempDir()
	plugins := filepath.Join(tmp, "plugins")
	writeFixture(t, plugins, "good", nil)
	_ = os.MkdirAll(filepath.Join(plugins, "broken"), 0o755)
	_ = os.WriteFile(filepath.Join(plugins, "broken", "plugin.json"), []byte("{"), 0o644)
	writeFixture(t, plugins, "bad-main", nil)
	_ = os.WriteFile(filepath.Join(plugins, "bad-main", "index.js"), []byte("export function search( {"), 0o644)
	_ = os.MkdirAll(filepath.Join(plugins, "a-odd"), 0o755)
	_ = os.WriteFile(filepath.Join(plugins, "a-odd", "plugin.json"), []byte(`{"id": 123, "name": ["x"]}`), 0o644)
	started, failed, _ := StartAll(plugins, SourceOptions{DataRoot: filepath.Join(tmp, "data")}, nil, nil)
	for _, s := range started {
		t.Cleanup(s.Close)
	}
	if len(started) != 1 || started[0].ID() != "good" {
		t.Errorf("started %v", started)
	}
	if len(failed) != 3 || !strings.Contains(failed[filepath.Join(plugins, "broken")].Error(), "invalid JSON") ||
		!strings.Contains(failed[filepath.Join(plugins, "bad-main")].Error(), "SyntaxError") {
		for k, v := range failed {
			t.Logf("%s: %v", k, v)
		}
		t.Error("failures")
	}
}

func TestStartAllSkipsDisabledPlugins(t *testing.T) {
	tmp := t.TempDir()
	plugins := filepath.Join(tmp, "plugins")
	writeFixture(t, plugins, "on", nil)
	writeFixture(t, plugins, "off", nil)
	started, _, skipped := StartAll(plugins, SourceOptions{DataRoot: filepath.Join(tmp, "data")}, map[string]bool{"off": true}, nil)
	for _, s := range started {
		t.Cleanup(s.Close)
	}
	if len(started) != 1 || started[0].ID() != "on" || skipped[filepath.Join(plugins, "off")] == nil {
		t.Errorf("started %v, skipped %v", started, skipped)
	}
}

func TestCallTracesKeepStacksWithoutValues(t *testing.T) {
	tmp := t.TempDir()
	s := startSource(t, writeFixture(t, filepath.Join(tmp, "plugins"), "fixture", nil), filepath.Join(tmp, "data"), nil)
	var traces []CallTrace
	s.OnTrace(func(c CallTrace) { traces = append(traces, c) })
	_, _ = s.Invoke("diagOk", map[string]any{"secret": "param-secret"})
	if len(traces) != 1 || traces[0].Op != "diagOk" || !traces[0].OK || strings.Contains(traces[0].Detail, "return-secret") {
		t.Errorf("ok trace = %+v", traces)
	}
	traces = nil
	_, err := s.Invoke("diagFail", map[string]any{"secret": "param-secret"})
	if err == nil {
		t.Fatal("no error")
	}
	f := traces[0]
	if f.OK || !strings.Contains(f.Err.Error(), "diagnostic boom") || !strings.Contains(f.Detail, "diagFail") ||
		strings.Contains(f.Error+f.Detail, "param-secret") {
		t.Errorf("failed trace = %+v", f)
	}
}

func TestRunawayPluginReportsWhyItStopped(t *testing.T) {
	tmp := t.TempDir()
	dir := writeFixture(t, filepath.Join(tmp, "plugins"), "fixture", nil)
	s := startSource(t, dir, filepath.Join(tmp, "data"), nil)
	s.rt.opts.Slice = 300 * time.Millisecond
	_ = s.rt.vm.SetEvalTimeout(300 * time.Millisecond)
	var mu sync.Mutex
	var stopped []*Error
	s.OnStopped(func(x *Source) { mu.Lock(); stopped = append(stopped, x.Stopped()); mu.Unlock() })
	if _, err := s.Invoke("spin", nil); err == nil {
		t.Fatal("spin returned")
	}
	time.Sleep(20 * time.Millisecond)
	if _, err := s.Invoke("wait", map[string]any{"ms": 1}); err == nil {
		t.Error("a stopped plugin answered")
	}
	s.Close()
	mu.Lock()
	defer mu.Unlock()
	if len(stopped) != 1 || stopped[0].Reason != Runaway {
		t.Errorf("stopped = %v", stopped)
	}
}

func TestCompareVersions(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{{"1.2.0", "1.10", -1}, {"2.0", "2.0.0", 0}, {"v3.1-beta", "3.0.9", 1}} {
		if got := CompareVersions(c.a, c.b); got != c.want {
			t.Errorf("%s vs %s = %d", c.a, c.b, got)
		}
	}
}

func TestSourceContentRatings(t *testing.T) {
	tmp := t.TempDir()
	s := startSource(t, writeFixture(t, filepath.Join(tmp, "plugins"), "fixture", nil), filepath.Join(tmp, "data"), nil)
	clean := s.track(obj{"contentRating": "clean", "album": obj{"contentRating": "explicit"}})
	if clean.ContentRating != model.ContentClean || clean.Album.ContentRating != model.ContentExplicit || clean.Unavailable {
		t.Fatalf("converted rating: %+v", clean)
	}
	j := trackJSON(clean)
	if j["contentRating"] != "clean" || asObj(j["album"])["contentRating"] != "explicit" {
		t.Fatalf("serialized rating: %v", j)
	}
	for _, value := range []any{nil, "unknown", false} {
		tr := s.track(obj{"contentRating": value, "name": "Title [Explicit]"})
		if tr.ContentRating != "" || trackJSON(tr)["contentRating"] != nil {
			t.Errorf("unexpected rating for %v: %q", value, tr.ContentRating)
		}
	}
	if a := s.album(obj{"contentRating": "explicit"}); a.ContentRating != model.ContentExplicit {
		t.Errorf("album rating: %q", a.ContentRating)
	}
}
