package platform

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

func put(t *testing.T, path, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

// fakeFlutter makes a data folder as the Flutter version leaves it.
func fakeFlutter(t *testing.T) string {
	from := t.TempDir()
	put(t, filepath.Join(from, "prefs.json"), `{"volume":0.4,"gainMode":"album","eq":{"enabled":true,"preset":"rock","custom":[1,2,3,4,5,6,7,8,9,0]},
		"start":"/library/playlists","lang":"ja","swatch":"mint","keepRunning":false,"musicFolders":["/m"],"source":"ypm-fake",
		"disabledPlugins":["x"],"mcp":{"enabled":true,"port":18931},"cacheDir":"`+filepath.Join(from, "elsewhere")+`","homeLayout":{"a":["b"]}}`)
	put(t, filepath.Join(from, "player.json"), `{"tracks":[
		{"id":"/m/a.mp3","source":"local","name":"A","artists":[{"id":"ar","name":"Singer"}],"album":{"id":"al","name":"Al","imageUrl":"file:///x.jpg"},"duration":61000},
		{"id":"42","source":"ypm-fake","name":"B","url":"https://e.test/42","artists":[],"album":{"id":"9","name":"Online","imageUrl":"https://e.test/c.jpg","images":{"large":"https://e.test/c.jpg"}},"duration":1000}],
		"unshuffled":[1,0],"index":1,"position":12.5,"from":"album:@ypm-fake/9","name":"Online","shuffle":true,"repeat":"one"}`)
	put(t, filepath.Join(from, "search_history.json"), `{"queries":["q"],"hits":[]}`)
	put(t, filepath.Join(from, "analytics.json"), `{"enabled":false,"clientId":"c","sessionCount":3}`)
	put(t, filepath.Join(from, "plugins", "ypm-fake", "plugin.json"), `{"id":"ypm-fake"}`)
	put(t, filepath.Join(from, "plugin-data", "ypm-fake", "storage.json"), `{"cookie":"fake"}`)
	put(t, filepath.Join(from, "plugin-data", "ypm-fake", "settings.json"), `{"quality":"high"}`)
	put(t, filepath.Join(from, "elsewhere", "audio", "ns", "abc.json"), `{"v":1,"key":"ypm-fake@guest/42","at":1,"file":"abc.mp3"}`)
	put(t, filepath.Join(from, "elsewhere", "audio", "ns", "abc.mp3"), "sound")
	put(t, filepath.Join(from, "elsewhere", "audio", "ns", "bad.json"), `{"v":1,"key":"k","file":"../../prefs.json"}`)
	if err := os.Symlink("/etc", filepath.Join(from, "plugins", "ypm-fake", "link")); err != nil {
		t.Fatal(err)
	}
	return from
}

func TestFlutterImportPreservesMuteAndVolume(t *testing.T) {
	for _, tt := range []struct {
		name   string
		prefs  string
		volume float64
		muted  bool
	}{
		{"muted", `{"volume":0.42,"muted":true}`, 0.42, true},
		{"unmuted", `{"volume":0.42,"muted":false}`, 0.42, false},
		{"missing mute", `{"volume":0.42}`, 0.42, false},
		{"zero volume", `{"volume":0,"muted":false}`, 0, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			from, to := t.TempDir(), t.TempDir()
			put(t, filepath.Join(from, "prefs.json"), tt.prefs)
			imp := FlutterImport{From: from, To: to}
			if r, err := imp.Run(); err != nil || !r.Done {
				t.Fatalf("first import: %+v, %v", r, err)
			}
			prefs := NewPrefsFile(to)
			p, err := prefs.Load()
			if err != nil || p.Volume != tt.volume || p.Muted != tt.muted {
				t.Fatalf("first load: volume=%v muted=%t, err=%v; want volume=%v muted=%t", p.Volume, p.Muted, err, tt.volume, tt.muted)
			}

			p.Volume, p.Muted = 0.65, !tt.muted
			if err := prefs.Save(p); err != nil {
				t.Fatal(err)
			}
			if r, err := imp.Run(); err != nil || r.Done {
				t.Fatalf("import on restart: %+v, %v", r, err)
			}
			restarted, err := NewPrefsFile(to).Load()
			if err != nil || restarted.Volume != p.Volume || restarted.Muted != p.Muted {
				t.Fatalf("load on restart: volume=%v muted=%t, err=%v; want volume=%v muted=%t", restarted.Volume, restarted.Muted, err, p.Volume, p.Muted)
			}
		})
	}
}

func snapshot(t *testing.T, dir string) map[string]string {
	out := map[string]string{}
	filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			b, _ := os.ReadFile(path)
			st, _ := os.Lstat(path)
			out[path] = string(b) + st.ModTime().String()
		}
		return nil
	})
	return out
}

func TestTheFlutterDataIsBroughtIn(t *testing.T) {
	from, to := fakeFlutter(t), t.TempDir()
	before := snapshot(t, from)
	imp := FlutterImport{From: from, To: to}
	if _, pending := imp.PendingAudio(); pending {
		t.Fatal("songs are taken over before the rest is there")
	}
	r, err := imp.Run()
	if err != nil || !r.Done {
		t.Fatalf("report %+v, %v", r, err)
	}
	songs, pending := imp.PendingAudio()
	if !pending || len(songs) != 1 || songs[0].Key != "ypm-fake@guest/42" || filepath.Base(songs[0].File) != "abc.mp3" || songs[0].Size != 5 {
		t.Fatalf("songs %+v, %v", songs, pending)
	}
	if err := imp.AudioDone(); err != nil {
		t.Fatal(err)
	}
	if _, pending := imp.PendingAudio(); pending {
		t.Fatal("the songs are taken over again")
	}
	if after := snapshot(t, from); len(after) != len(before) {
		t.Fatal("the Flutter folder changed")
	} else {
		for k, v := range before {
			if after[k] != v {
				t.Fatalf("%s changed", k)
			}
		}
	}

	p, err := NewPrefsFile(to).Load()
	if err != nil {
		t.Fatal(err)
	}
	if p.Volume != 0.4 || p.Gain != model.GainAlbum || !p.Equalizer.Enabled || p.Equalizer.Preset != "rock" ||
		p.LibraryDefaultTab != "playlists" || p.Lang != "ja" || p.Swatch != "mint" || p.KeepRunning == nil || *p.KeepRunning ||
		!slices.Equal(p.MusicFolders, []string{"/m"}) || p.Source != "ypm-fake" || !slices.Equal(p.DisabledPlugins, []string{"x"}) ||
		!strings.Contains(string(p.MCP), "18931") || p.CacheDir != "" {
		t.Fatalf("prefs %+v", p)
	}

	q, place, err := NewSessionFile(to).Load()
	if err != nil || len(q.Tracks) != 2 {
		t.Fatalf("queue %+v, %v", q, err)
	}
	a, b := q.Tracks[0], q.Tracks[1]
	if a.Key() != "local:/m/a.mp3" || a.Cover != "" || a.Duration != 61*time.Second || a.Artists[0].Name != "Singer" ||
		b.URL != "https://e.test/42" || b.Cover != "https://e.test/c.jpg" || b.Album.Name != "Online" {
		t.Fatalf("tracks %+v %+v", a, b)
	}
	if q.Origin != (model.Origin{Kind: model.FromAlbum, Name: "Online", Source: "ypm-fake", ID: "9"}) || !slices.Equal(q.Unshuffled, []int{1, 0}) {
		t.Fatalf("origin %+v, unshuffled %v", q.Origin, q.Unshuffled)
	}
	if place != (Place{Index: 1, Position: 12500 * time.Millisecond, Shuffle: true, Repeat: "one"}) {
		t.Fatalf("place %+v", place)
	}
	for _, f := range []string{"search_history.json", "analytics.json", "plugins/ypm-fake/plugin.json",
		"plugin-data/ypm-fake/storage.json", "plugin-data/ypm-fake/settings.json"} {
		want, _ := os.ReadFile(filepath.Join(from, f))
		got, err := os.ReadFile(filepath.Join(to, f))
		if err != nil || string(got) != string(want) {
			t.Fatalf("%s: %q, %v", f, got, err)
		}
	}
	if exists(filepath.Join(to, "plugins", "ypm-fake", "link")) {
		t.Fatal("a link was followed")
	}

	// Once only: a second start, or one after the user changed things, keeps them.
	put(t, filepath.Join(to, "search_history.json"), `{"queries":["mine"]}`)
	if r, err := imp.Run(); r.Done || err != nil {
		t.Fatalf("again: %+v, %v", r, err)
	}
	if b, _ := os.ReadFile(filepath.Join(to, "search_history.json")); !strings.Contains(string(b), "mine") {
		t.Fatal("a second import overwrote")
	}
	var mark map[string]any
	b2, _ := os.ReadFile(filepath.Join(to, importedFile))
	if json.Unmarshal(b2, &mark) != nil || mark["from"] != from {
		t.Fatalf("mark %s", b2)
	}
}

func TestNothingToImportStartsClean(t *testing.T) {
	to := t.TempDir()
	r, err := FlutterImport{From: filepath.Join(to, "none"), To: to}.Run()
	if r.Done || err != nil || exists(filepath.Join(to, importedFile)) {
		t.Fatalf("%+v, %v", r, err)
	}
	// A damaged file is left behind, and the rest still comes.
	from := t.TempDir()
	put(t, filepath.Join(from, "prefs.json"), "{")
	put(t, filepath.Join(from, "search_history.json"), `{"queries":["q"]}`)
	r, err = FlutterImport{From: from, To: to}.Run()
	if !r.Done || err == nil || !slices.Contains(r.Items, "search history") || exists(filepath.Join(to, "prefs.json")) {
		t.Fatalf("%+v, %v", r, err)
	}
	if !exists(filepath.Join(to, importedFile)) {
		t.Fatal("no mark")
	}
}

func TestTheFlutterFolderIsTheReleasedOne(t *testing.T) {
	got := FlutterDataDir("/home/u", func(k string) string { return map[string]string{"APPDATA": `C:\A`, "XDG_DATA_HOME": "/x"}[k] })
	if filepath.Base(got) != "YesPlayMusic" {
		t.Fatal(got)
	}
}

const dataFiles = 8 // that fakeFlutter's data becomes, beside the mark

func dataIn(t *testing.T, dir string) map[string]string {
	out := map[string]string{}
	for path := range snapshot(t, dir) {
		rel, _ := filepath.Rel(dir, path)
		if b, _ := os.ReadFile(path); rel != importedFile {
			out[rel] = string(b)
		}
	}
	return out
}

func sameFiles(t *testing.T, got, want map[string]string) {
	t.Helper()
	for name, data := range want {
		if got[name] != data {
			t.Errorf("%s is %q, want %q", name, got[name], data)
		}
	}
	for name := range got {
		if _, ok := want[name]; !ok {
			t.Errorf("%s should not be there", name)
		}
	}
}

// However far an import came, the next start brings the rest.
func TestAnInterruptedImportGoesOn(t *testing.T) {
	from := fakeFlutter(t)
	whole := t.TempDir()
	if r, err := (FlutterImport{From: from, To: whole}).Run(); !r.Done || err != nil {
		t.Fatal(r, err)
	}
	want, before := dataIn(t, whole), snapshot(t, from)
	if len(want) != dataFiles {
		t.Fatalf("%d files: %v", len(want), want)
	}
	for _, step := range []string{"prefs", "queue", "search history", "usage stats choice", "plugins", "plugin data"} {
		to := t.TempDir()
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("%s was not reached", step)
				}
			}()
			FlutterImport{From: from, To: to, did: func(s string) {
				if s == step {
					panic("the app ends")
				}
			}}.Run()
		}()
		if exists(filepath.Join(to, importedFile)) {
			t.Fatalf("marked as done after %s", step)
		}
		if r, err := (FlutterImport{From: from, To: to}).Run(); !r.Done || err != nil {
			t.Fatalf("after %s: %+v, %v", step, r, err)
		}
		sameFiles(t, dataIn(t, to), want)
	}

	// In the middle of a step: a place without its queue, a plugin without its
	// manifest, a file half written.
	to := t.TempDir()
	data, _ := os.ReadFile(filepath.Join(whole, "place.json"))
	put(t, filepath.Join(to, "place.json"), string(data))
	put(t, filepath.Join(from, "plugins", "ypm-fake", "main.js"), "code")
	put(t, filepath.Join(to, "plugins", "ypm-fake", "main.js"), "code")
	put(t, filepath.Join(to, "plugins", "ypm-fake", "plugin.json.import"), `{"id"`)
	if r, err := (FlutterImport{From: from, To: to}).Run(); !r.Done || err != nil {
		t.Fatal(r, err)
	}
	want[filepath.Join("plugins", "ypm-fake", "main.js")] = "code"
	sameFiles(t, dataIn(t, to), want)
	_ = os.Remove(filepath.Join(from, "plugins", "ypm-fake", "main.js"))
	after := snapshot(t, from)
	if !maps.Equal(after, before) {
		t.Error("the Flutter folder changed")
	}
}

// What this version wrote since an import was interrupted stays.
func TestAnImportThatGoesOnReplacesNothing(t *testing.T) {
	from, to := fakeFlutter(t), t.TempDir()
	put(t, filepath.Join(from, "plugins", "ypm-fake", "old.js"), "old")
	put(t, filepath.Join(from, "plugins", "ypm-other", "plugin.json"), `{"id":"ypm-other"}`)
	mine := map[string]string{
		"prefs.json": `{"volume":0.9}`,
		"queue.json": `{"tracks":[]}`,
		"place.json": `{"index":3,"repeat":"off"}`,
		filepath.Join("plugins", "ypm-fake", "plugin.json"):      `{"id":"ypm-fake","version":"2.0.0"}`,
		filepath.Join("plugin-data", "ypm-fake", "storage.json"): `{"cookie":"new"}`,
		"search_history.json": `{"queries":["mine"]}`,
	}
	for name, data := range mine {
		put(t, filepath.Join(to, name), data)
	}
	if r, err := (FlutterImport{From: from, To: to}).Run(); !r.Done || err != nil {
		t.Fatal(r, err)
	}
	want := maps.Clone(mine)
	want["analytics.json"] = `{"enabled":false,"clientId":"c","sessionCount":3}`
	want[filepath.Join("plugins", "ypm-other", "plugin.json")] = `{"id":"ypm-other"}`
	want[filepath.Join("plugin-data", "ypm-fake", "settings.json")] = `{"quality":"high"}`
	sameFiles(t, dataIn(t, to), want)

	// Once done, not even what is missing comes again: it was deleted.
	_ = os.RemoveAll(filepath.Join(to, "plugins", "ypm-other"))
	if r, err := (FlutterImport{From: from, To: to}).Run(); r.Done || err != nil {
		t.Fatal(r, err)
	}
	if exists(filepath.Join(to, "plugins", "ypm-other")) {
		t.Error("a plugin removed since came back")
	}
}

func TestOneBadFileStaysBehindAlone(t *testing.T) {
	if os.Getuid() <= 0 {
		t.Skip("the files can't be made unreadable")
	}
	from, to := fakeFlutter(t), t.TempDir()
	bad := filepath.Join(from, "plugins", "a", "bad.js")
	put(t, bad, "x")
	put(t, filepath.Join(from, "plugins", "a", "good.js"), "y")
	locked := filepath.Join(from, "plugin-data", "a")
	put(t, filepath.Join(locked, "storage.json"), "{}")
	if os.Chmod(bad, 0) != nil || os.Chmod(locked, 0) != nil {
		t.Fatal("chmod")
	}
	defer os.Chmod(locked, 0o700)
	r, err := FlutterImport{From: from, To: to}.Run()
	if !r.Done || err == nil || !slices.Equal(r.Failed, []string{filepath.Join("plugins", "a", "bad.js"), filepath.Join("plugin-data", "a")}) {
		t.Fatalf("%+v, %v", r, err)
	}
	for _, f := range []string{"plugins/a/good.js", "plugins/ypm-fake/plugin.json", "plugin-data/ypm-fake/storage.json"} {
		if !exists(filepath.Join(to, f)) {
			t.Errorf("%s stayed behind too", f)
		}
	}
	if r, _ := (FlutterImport{From: from, To: to}).Run(); r.Done {
		t.Error("imported twice")
	}
}

// A folder that can't be written, as on a full disk, is tried again.
func TestAnImportThatCannotWriteIsNotDone(t *testing.T) {
	if os.Getuid() <= 0 {
		t.Skip("the folder can't be made read-only")
	}
	from, to := fakeFlutter(t), t.TempDir()
	plugins := filepath.Join(to, "plugins")
	if err := os.Mkdir(plugins, 0o500); err != nil {
		t.Fatal(err)
	}
	if r, err := (FlutterImport{From: from, To: to}).Run(); r.Done || err == nil || exists(filepath.Join(to, importedFile)) {
		t.Fatalf("%+v, %v", r, err)
	}
	_ = os.Chmod(plugins, 0o700)
	if r, err := (FlutterImport{From: from, To: to}).Run(); !r.Done || err != nil || !exists(filepath.Join(plugins, "ypm-fake", "plugin.json")) {
		t.Fatalf("%+v, %v", r, err)
	}
}

func TestSignInsAndTokensArePrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no such modes")
	}
	modes := func(dir string, want map[string]os.FileMode) {
		t.Helper()
		for name, mode := range want {
			st, err := os.Stat(filepath.Join(dir, name))
			if err != nil || st.Mode().Perm() != mode {
				t.Errorf("%s: %v, %v", name, st.Mode().Perm(), err)
			}
		}
	}
	from, to := fakeFlutter(t), t.TempDir()
	if _, err := (FlutterImport{From: from, To: to}).Run(); err != nil {
		t.Fatal(err)
	}
	modes(to, map[string]os.FileMode{"plugin-data": 0o700, "plugin-data/ypm-fake": 0o700, "plugin-data/ypm-fake/storage.json": 0o600, "prefs.json": 0o600})

	// Saved by this version, over one left open to others.
	dir := t.TempDir()
	put(t, filepath.Join(dir, "prefs.json.tmp"), "")
	put(t, filepath.Join(dir, "prefs.json"), "{}")
	if err := NewPrefsFile(dir).Save(Prefs{}); err != nil {
		t.Fatal(err)
	}
	modes(dir, map[string]os.FileMode{"prefs.json": 0o600})

	// Left by an earlier version.
	old := t.TempDir()
	put(t, filepath.Join(old, "prefs.json"), "{}")
	put(t, filepath.Join(old, "plugin-data", "a", "storage.json"), "{}")
	KeepPrivate(old)
	modes(old, map[string]os.FileMode{"prefs.json": 0o600, "plugin-data": 0o700})
}
