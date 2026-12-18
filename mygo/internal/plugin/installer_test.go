package plugin

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"testing"
)

func serveFiles(t *testing.T, files map[string][]byte) string {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(b)
	}))
	t.Cleanup(s.Close)
	return s.URL
}

func makeZip(t *testing.T, entries map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	names := make([]string, 0, len(entries))
	for k := range entries {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, n := range names {
		w, err := z.CreateHeader(&zip.FileHeader{Name: n, Method: zip.Store})
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(entries[n]))
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

type installEnv struct {
	tmp, root string
	in        *Installer
}

func newInstallEnv(t *testing.T) *installEnv {
	tmp := t.TempDir()
	root := filepath.Join(tmp, "a", "b", "plugins")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	return &installEnv{tmp, root, &Installer{Root: root, AppVersion: "9.9.9"}}
}

// escaped lists files written outside the plugins folder.
func (e *installEnv) escaped(t *testing.T) []string {
	var out []string
	_ = filepath.WalkDir(e.tmp, func(p string, d os.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() && !within(e.root, p) {
			out = append(out, p)
		}
		return nil
	})
	return out
}

func (e *installEnv) staging() []string {
	var out []string
	entries, _ := os.ReadDir(e.root)
	for _, x := range entries {
		if strings.HasPrefix(x.Name(), ".staging-") || strings.HasPrefix(x.Name(), ".backup-") {
			out = append(out, x.Name())
		}
	}
	return out
}

func exists(p string) bool { _, err := os.Lstat(p); return err == nil }

func write(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func opSet(ops []Op) []string {
	out := make([]string, len(ops))
	for i, o := range ops {
		out[i] = string(o)
	}
	sort.Strings(out)
	return out
}

func wantInstallError(t *testing.T, err error) {
	t.Helper()
	var ie *InstallError
	if !errors.As(err, &ie) {
		t.Fatalf("want InstallError, got %v", err)
	}
}

func TestParseGitHub(t *testing.T) {
	if g := ParseGitHub("owner/repo"); g == nil || g.Slug() != "owner/repo" {
		t.Fatal(g)
	}
	if g := ParseGitHub("https://github.com/o/r.git"); g == nil || g.Repo != "r" {
		t.Fatal(g)
	}
	if g := ParseGitHub("github.com/o/r/releases/tag/v1.2.0"); g == nil || g.Tag != "v1.2.0" {
		t.Fatal(g)
	}
	if g := ParseGitHub("github.com/o/r/releases/latest"); g == nil || g.Tag != "" {
		t.Fatal(g)
	}
	if g := ParseGitHub("github.com/o/r/tree/main/plugins/x"); g == nil || g.Ref != "main" || g.Path != "plugins/x" {
		t.Fatal(g)
	}
	if g := ParseGitHub("https://github.com/o/r/blob/dev/plugins/x/plugin.json"); g == nil || g.Ref != "dev" || g.Path != "plugins/x" {
		t.Fatal(g)
	}
	for _, s := range []string{"https://example.com/o/r", "github.com/o", "github.com/o/r/releases/download/v1/x.zip"} {
		if g := ParseGitHub(s); g != nil {
			t.Errorf("%s: %+v", s, g)
		}
	}
}

func TestInstallFromPluginJSONLink(t *testing.T) {
	e := newInstallEnv(t)
	base := serveFiles(t, map[string][]byte{
		"/p/plugin.json": []byte(`{"id":"demo","name":"Demo","main":"index.js","icon":"icon.png"}`),
		"/p/index.js":    []byte("export * from './lib/a.js';\nexport function search() {}"),
		"/p/lib/a.js":    []byte("export * from '../b.js'; export const a=1;"),
		"/p/b.js":        []byte("export function lyrics() {}"),
		"/p/icon.png":    {1, 2, 3},
	})
	pkg, err := e.in.Fetch(base + "/p/plugin.json")
	if err != nil {
		t.Fatal(err)
	}
	if pkg.Manifest.ID() != "demo" {
		t.Fatal(pkg.Manifest.ID())
	}
	for _, f := range []string{"lib/a.js", "b.js", "icon.png"} {
		if !exists(filepath.Join(pkg.Dir, f)) {
			t.Errorf("%s not fetched", f)
		}
	}
	ops := opSet(pkg.Ops)
	if !slices.Contains(ops, "search") || !slices.Contains(ops, "lyrics") {
		t.Fatal(ops)
	}
	if !strings.HasPrefix(filepath.Base(pkg.Stage), ".staging-") {
		t.Fatal(pkg.Stage)
	}
	dir, err := e.in.Install(pkg, "")
	if err != nil {
		t.Fatal(err)
	}
	if dir != filepath.Join(e.root, "demo") || !exists(filepath.Join(dir, "index.js")) || exists(pkg.Stage) {
		t.Fatal(dir)
	}
}

func TestLinkImportsStayInThePluginFolder(t *testing.T) {
	e := newInstallEnv(t)
	base := serveFiles(t, map[string][]byte{
		"/p/plugin.json": []byte(`{"id":"x","name":"X"}`),
		"/p/index.js":    []byte("import './a\\\\..\\\\..\\\\..\\\\..\\\\evil.js';\nimport '../../../../evil2.js';"),
		"/evil.js":       []byte("pwned"),
		"/evil2.js":      []byte("pwned"),
	})
	pkg, err := e.in.Fetch(base + "/p/plugin.json")
	if err != nil {
		t.Fatal(err)
	}
	if got := e.escaped(t); len(got) != 0 {
		t.Fatal(got)
	}
	pkg.Discard()
}

func TestManifestRejectsBackslashEscapes(t *testing.T) {
	for _, m := range []string{
		`{"id":"x","name":"X","icon":"..\\..\\..\\evil.png"}`,
		`{"id":"x","name":"X","main":"..\\..\\evil.js"}`,
		`{"id":"x","name":"X","main":"C:\\evil.js"}`,
	} {
		if _, err := ParseManifest([]byte(m)); err == nil {
			t.Errorf("accepted %s", m)
		}
	}
}

func TestBadLinksCleanUp(t *testing.T) {
	e := newInstallEnv(t)
	base := serveFiles(t, nil)
	for _, link := range []string{base + "/nope/plugin.json", "   ", "ftp://x.example/p.json"} {
		_, err := e.in.Fetch(link)
		wantInstallError(t, err)
	}
	if s := e.staging(); len(s) != 0 {
		t.Fatal(s)
	}
}

func TestInstallFromZipLink(t *testing.T) {
	e := newInstallEnv(t)
	base := serveFiles(t, map[string][]byte{
		"/x.zip": makeZip(t, map[string]string{
			"top/plugin.json":             `{"id":"z","name":"Z"}`,
			"top/index.js":                "export function search(){}",
			"../../../../escape.txt":      "pwned",
			`top/..\..\..\..\escape2.txt`: "pwned",
			"/abs.txt":                    "pwned",
		}),
		"/empty.zip": makeZip(t, map[string]string{"readme.md": "hi"}),
		"/bad.zip":   []byte("not a zip"),
	})
	pkg, err := e.in.Fetch(base + "/x.zip")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(pkg.Dir) != "top" || !slices.Equal(opSet(pkg.Ops), []string{"search"}) {
		t.Fatal(pkg.Dir, pkg.Ops)
	}
	if got := e.escaped(t); len(got) != 0 {
		t.Fatal(got)
	}
	pkg.Discard()
	for _, u := range []string{"/empty.zip", "/bad.zip"} {
		_, err := e.in.Fetch(base + u)
		wantInstallError(t, err)
	}
}

func TestInstallFromFolderReplacesOld(t *testing.T) {
	e := newInstallEnv(t)
	src := filepath.Join(e.tmp, "src")
	write(t, filepath.Join(src, "plugin.json"), `{"id":"loc","name":"Loc","version":"2.0.0"}`)
	write(t, filepath.Join(src, "index.js"), "export async function playlists(){}")
	old := filepath.Join(e.root, "old-loc")
	write(t, filepath.Join(old, "stale.js"), "")
	pkg, err := e.in.FromFolder(src)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(opSet(pkg.Ops), []string{"playlists"}) {
		t.Fatal(pkg.Ops)
	}
	dir, err := e.in.Install(pkg, old)
	if err != nil {
		t.Fatal(err)
	}
	if exists(old) || !exists(filepath.Join(dir, "index.js")) {
		t.Fatal("not replaced")
	}
}

func TestFolderInstallDoesNotFollowSymlinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("creating symlinks needs privileges")
	}
	e := newInstallEnv(t)
	secret := filepath.Join(e.tmp, "secret")
	write(t, filepath.Join(secret, "id_rsa"), "KEY")
	src := filepath.Join(e.tmp, "src3")
	write(t, filepath.Join(src, "plugin.json"), `{"id":"lnk","name":"Lnk","version":"1.0.0"}`)
	write(t, filepath.Join(src, "index.js"), "export async function playlists(){}")
	_ = os.Symlink(secret, filepath.Join(src, "data"))
	_ = os.Symlink(filepath.Join(secret, "id_rsa"), filepath.Join(src, "key.txt"))
	pkg, err := e.in.FromFolder(src)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := e.in.Install(pkg, "")
	if err != nil {
		t.Fatal(err)
	}
	if !exists(filepath.Join(dir, "index.js")) || exists(filepath.Join(dir, "data", "id_rsa")) || exists(filepath.Join(dir, "key.txt")) {
		t.Fatal("followed a symlink")
	}
}

func TestFolderWithoutEntry(t *testing.T) {
	e := newInstallEnv(t)
	src := filepath.Join(e.tmp, "src2")
	write(t, filepath.Join(src, "plugin.json"), `{"id":"loc","name":"Loc","main":"main.js"}`)
	_, err := e.in.FromFolder(src)
	wantInstallError(t, err)
}

func TestExportsOf(t *testing.T) {
	tmp := t.TempDir()
	d := filepath.Join(tmp, "ex")
	write(t, filepath.Join(d, "index.js"), `
// export function album() {}
/* export function artist() {} */
export async function search() {}
export function* lyrics() {}
export const playlists = 1;
function a() {} function b() {}
export { a as album, b as notAnOp };
export * from './more.js';
export * from '../outside.js';
`)
	write(t, filepath.Join(d, "more.js"), "export function playlist() {}")
	write(t, filepath.Join(tmp, "outside.js"), "export function artist() {}")
	got := opSet(ExportsOf(d, "index.js"))
	want := []string{"album", "lyrics", "playlist", "playlists", "search"}
	if !slices.Equal(got, want) {
		t.Fatal(got)
	}
}

func TestSameOriginAndLabel(t *testing.T) {
	if !SameOrigin("https://github.com/alice/ypm-foo", "https://github.com/Alice/ypm-foo/tree/dev") {
		t.Error("same repo")
	}
	if SameOrigin("https://github.com/alice/ypm-foo", "https://github.com/bob/ypm-foo") ||
		SameOrigin("https://a.com/foo.zip", "https://b.com/foo.zip") ||
		SameOrigin("", "https://github.com/alice/ypm-foo") {
		t.Error("different origins")
	}
	if !SameOrigin("", "") {
		t.Error("two local installs")
	}
	if OriginLabel("https://github.com/alice/ypm-foo/tree/dev") != "github.com/alice/ypm-foo" ||
		OriginLabel("https://a.com/p/foo.zip") != "a.com/p/foo.zip" || OriginLabel("") != "" {
		t.Error("labels")
	}
}

func TestPermissionsGrow(t *testing.T) {
	mf := func(net []string, proc any, ipc, player []string) *Manifest {
		b, _ := json.Marshal(map[string]any{"id": "a.b", "name": "B", "main": "index.js",
			"permissions": map[string]any{"network": orEmpty(net), "process": proc, "ipc": orEmpty(ipc), "player": orEmpty(player)}})
		m, err := ParseManifest(b)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	none := []string{}
	cases := []struct {
		a, b *Manifest
		want bool
	}{
		{mf([]string{"a.com", "b.com"}, none, nil, nil), mf([]string{"a.com"}, none, nil, nil), false},
		{mf(nil, []string{"ffmpeg"}, nil, nil), mf(nil, []string{"ffmpeg"}, nil, nil), false},
		{mf(nil, none, []string{"discord-ipc-*"}, nil), mf(nil, none, []string{"discord-ipc-*"}, nil), false},
		{mf([]string{"a.com"}, none, nil, nil), mf([]string{"a.com", "c.com"}, none, nil, nil), true},
		{mf(nil, none, nil, nil), mf(nil, []string{"ffmpeg"}, nil, nil), true},
		{mf([]string{"a.com"}, none, nil, nil), mf([]string{"*"}, none, nil, nil), true},
		{mf(nil, none, nil, nil), mf(nil, none, []string{"discord-ipc-*"}, nil), true},
		{mf(nil, none, nil, nil), mf(nil, none, nil, []string{"state"}), true},
		{mf(nil, none, nil, []string{"state"}), mf(nil, none, nil, []string{"state", "lyrics"}), true},
		{mf([]string{"*"}, none, nil, nil), mf([]string{"c.com"}, none, nil, nil), false},
		{mf(nil, true, nil, nil), mf(nil, []string{"ffmpeg"}, nil, nil), false},
		{mf(nil, none, nil, []string{"state", "lyrics"}), mf(nil, none, nil, []string{"state"}), false},
	}
	for i, c := range cases {
		if got := PermissionsGrow(c.a, c.b); got != c.want {
			t.Errorf("case %d: %v", i, got)
		}
	}
}

func orEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func TestManifestRepository(t *testing.T) {
	for raw, want := range map[string]string{
		`{"id":"a.b","name":"B","repository":" https://github.com/alice/ypm-b "}`:                    "https://github.com/alice/ypm-b",
		`{"id":"a.b","name":"B","repository":{"type":"git","url":"https://github.com/alice/ypm-b"}}`: "https://github.com/alice/ypm-b",
		`{"id":"a.b","name":"B"}`: "",
	} {
		m, err := ParseManifest([]byte(raw))
		if err != nil || m.Repository != want {
			t.Errorf("%s: %v %q", raw, err, m.Repository)
		}
	}
}

func TestInstallRollsBack(t *testing.T) {
	e := newInstallEnv(t)
	target := filepath.Join(e.root, "atom")
	write(t, filepath.Join(target, "marker.txt"), "v1")
	old := filepath.Join(e.root, "atom-old")
	write(t, filepath.Join(old, "old.txt"), "legacy")
	src := filepath.Join(e.tmp, "atom-src")
	write(t, filepath.Join(src, "plugin.json"), `{"id":"atom","name":"Atom","version":"2.0.0"}`)
	write(t, filepath.Join(src, "index.js"), "export function search(){}")
	pkg, err := e.in.FromFolder(src)
	if err != nil {
		t.Fatal(err)
	}
	_ = os.RemoveAll(pkg.Dir)
	if _, err := e.in.Install(pkg, old); err == nil {
		t.Fatal("installed a missing folder")
	}
	if b, _ := os.ReadFile(filepath.Join(target, "marker.txt")); string(b) != "v1" {
		t.Fatal("target lost")
	}
	if b, _ := os.ReadFile(filepath.Join(old, "old.txt")); string(b) != "legacy" {
		t.Fatal("replaced folder lost")
	}
	pkg.Discard()
	if s := e.staging(); len(s) != 0 {
		t.Fatal(s)
	}
}

func TestCleanUpLeftovers(t *testing.T) {
	e := newInstallEnv(t)
	for _, d := range []string{".staging-12345", ".backup-demo-12345", "demo"} {
		_ = os.Mkdir(filepath.Join(e.root, d), 0o755)
	}
	e.in.CleanUp()
	if exists(filepath.Join(e.root, ".staging-12345")) || exists(filepath.Join(e.root, ".backup-demo-12345")) || !exists(filepath.Join(e.root, "demo")) {
		t.Fatal("cleanup")
	}
}

func TestInstallFromLocalZip(t *testing.T) {
	e := newInstallEnv(t)
	zipFile := filepath.Join(e.tmp, "my-plugin.zip")
	if err := os.WriteFile(zipFile, makeZip(t, map[string]string{
		"outer/inner/plugin.json":    `{"id":"localzip","name":"LocalZip","version":"1.2.0"}`,
		"outer/inner/index.js":       "export async function search(){}\nexport function lyrics(){}",
		"../../../../escape.txt":     "pwned",
		`outer/..\..\..\escape2.txt`: "pwned",
		"/abs.txt":                   "pwned",
	}), 0o644); err != nil {
		t.Fatal(err)
	}
	pkg, err := e.in.FromZip(zipFile)
	if err != nil {
		t.Fatal(err)
	}
	if pkg.Manifest.ID() != "localzip" || pkg.Manifest.Info.Version != "1.2.0" || pkg.Origin != "" ||
		pkg.Local != "" || !pkg.LocalZip || pkg.Source != "my-plugin.zip" {
		t.Fatalf("%+v", pkg)
	}
	if !slices.Equal(opSet(pkg.Ops), []string{"lyrics", "search"}) {
		t.Fatal(pkg.Ops)
	}
	if got := e.escaped(t); !slices.Equal(got, []string{zipFile}) {
		t.Fatal(got)
	}
	dir, err := e.in.Install(pkg, "")
	if err != nil || dir != filepath.Join(e.root, "localzip") || !exists(filepath.Join(dir, "index.js")) || exists(pkg.Stage) {
		t.Fatal(dir, err)
	}

	_, err = e.in.FromZip(filepath.Join(e.tmp, "missing.zip"))
	wantInstallError(t, err)
	bad := filepath.Join(e.tmp, "bad.zip")
	write(t, bad, "not a zip")
	_, err = e.in.FromZip(bad)
	wantInstallError(t, err)
	empty := filepath.Join(e.tmp, "empty.zip")
	_ = os.WriteFile(empty, makeZip(t, map[string]string{"readme.md": "hello"}), 0o644)
	_, err = e.in.FromZip(empty)
	wantInstallError(t, err)
	if s := e.staging(); len(s) != 0 {
		t.Fatal(s)
	}
}

func TestOverlapAndLinkedPlugins(t *testing.T) {
	e := newInstallEnv(t)
	parent := filepath.Join(e.tmp, "parent")
	child := filepath.Join(parent, "child")
	sibling := filepath.Join(e.tmp, "sibling")
	_ = os.MkdirAll(child, 0o755)
	_ = os.MkdirAll(sibling, 0o755)
	if !PathsOverlap(parent, parent) || !PathsOverlap(parent, child) || !PathsOverlap(child, parent) || PathsOverlap(parent, sibling) {
		t.Fatal("overlap")
	}
	if IsLinkedPlugin(parent) {
		t.Fatal("not a link")
	}
	if runtime.GOOS != "windows" {
		link := filepath.Join(e.root, "linked")
		_ = os.Symlink(parent, link)
		if !IsLinkedPlugin(link) || !PathsOverlap(link, parent) {
			t.Fatal("link")
		}
	}
}
