package plugin

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

// Plugins are installed from a local folder, a local .zip or a link: a
// GitHub repository (its latest release, preferring a .zip asset, or its
// default branch), release page, folder or file, a .zip link or a
// plugin.json link. Downloads go to a .staging-* folder under the plugins
// folder first, which loading skips, and move to plugins/<id> only once the
// user has seen what the plugin may do. No plugin code runs before: its ops
// are read from the exports in its source.

// InstallErrorKind says why a plugin can't be installed.
type InstallErrorKind int

const (
	InstallFailed           InstallErrorKind = iota // Detail says why
	InstallEmptyLink                                // no link
	InstallInvalidLink                              // not a web address
	InstallNotFound                                 // Detail is the address
	InstallTooLarge                                 // over the size limits
	InstallInvalidZip                               // not a zip
	InstallNoManifest                               // no plugin.json in what was given
	InstallNoManifestInPath                         // none in the folder Detail
	InstallMissingEntry                             // the main file Detail is missing
	InstallRepoNotFound                             // no repository Detail
	InstallRateLimited                              // GitHub's API limit
	InstallHTTP                                     // the server answered Status
	InstallNetwork                                  // Detail says why
	InstallBadManifest                              // plugin.json is wrong; Manifest says how
	InstallNotInstalled                             // no plugin Detail is installed
	InstallSyncLinked                               // the plugin is a link to its source
	InstallSyncOverlap                              // the source is, or is in, the plugin folder
	InstallSyncIDMismatch                           // the source's id is Detail
)

// InstallError is why a plugin can't be installed.
type InstallError struct {
	Kind     InstallErrorKind
	Detail   string
	Status   int
	Manifest *ManifestError
}

func (e *InstallError) Error() string {
	switch e.Kind {
	case InstallHTTP:
		return fmt.Sprintf("install: HTTP %d", e.Status)
	case InstallBadManifest:
		return "install: " + e.Manifest.Error()
	}
	names := [...]string{"failed", "empty link", "invalid link", "not found", "too large", "invalid zip",
		"no plugin.json", "no plugin.json in path", "missing entry", "repository not found",
		"GitHub rate limit", "http", "network", "bad manifest", "not installed", "linked plugin",
		"source overlaps the plugin", "id mismatch"}
	if e.Detail == "" {
		return "install: " + names[e.Kind]
	}
	return "install: " + names[e.Kind] + ": " + e.Detail
}

// Package is a downloaded plugin waiting for the user to install it.
type Package struct {
	Dir       string // the plugin's folder in the staging folder
	Stage     string
	Manifest  *Manifest
	Ops       []Op
	Origin    string // the link to update from, empty for local plugins
	Source    string // what to show as where it comes from
	Local     string // the folder it was copied from
	LocalZip  bool
	Release   string
	Published time.Time
}

// Blocked gives the app version the plugin needs, when this one is older.
func (p *Package) Blocked(appVersion string) string {
	if p.Manifest.MinAppVersion != "" && appVersion != "" && CompareVersions(appVersion, p.Manifest.MinAppVersion) < 0 {
		return p.Manifest.MinAppVersion
	}
	return ""
}

// Discard drops the download.
func (p *Package) Discard() { _ = os.RemoveAll(p.Stage) }

// GitHubRef is a GitHub repository, with a release tag or a ref and path.
type GitHubRef struct {
	Owner, Repo string
	Tag, Ref    string
	Path        string
}

// Slug is owner/repo.
func (g *GitHubRef) Slug() string { return g.Owner + "/" + g.Repo }

var (
	shorthand = regexp.MustCompile(`^[\w-]+/[\w.-]+$`)
	dotGit    = regexp.MustCompile(`\.git$`)
)

// ParseGitHub reads a GitHub link, or owner/repo; nil when it isn't one.
func ParseGitHub(input string) *GitHubRef {
	s := strings.TrimSpace(input)
	// GitHub user names have no dots, which tells owner/repo apart from
	// github.com/owner.
	if shorthand.MatchString(s) {
		s = "github.com/" + s
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil {
		return nil
	}
	if h := strings.ToLower(u.Hostname()); h != "github.com" && h != "www.github.com" {
		return nil
	}
	var seg []string
	for _, x := range strings.Split(u.Path, "/") {
		if x != "" {
			seg = append(seg, x)
		}
	}
	if len(seg) < 2 {
		return nil
	}
	g := &GitHubRef{Owner: seg[0], Repo: dotGit.ReplaceAllString(seg[1], "")}
	if len(seg) == 2 {
		return g
	}
	switch seg[2] {
	case "releases":
		if len(seg) >= 5 && seg[3] == "tag" {
			g.Tag = seg[4]
			return g
		}
		if len(seg) == 3 || len(seg) == 4 && seg[3] == "latest" {
			return g
		}
		return nil // releases/download/… is an asset's own link
	case "tree":
		if len(seg) >= 4 {
			g.Ref, g.Path = seg[3], strings.Join(seg[4:], "/")
			return g
		}
	case "blob":
		if len(seg) >= 5 {
			rest := seg[4:]
			if rest[len(rest)-1] == "plugin.json" {
				rest = rest[:len(rest)-1]
			}
			g.Ref, g.Path = seg[3], strings.Join(rest, "/")
			return g
		}
	}
	return nil
}

// SameOrigin reports whether two links are the same plugin's.
func SameOrigin(a, b string) bool {
	if a == b {
		return true
	}
	ga, gb := ParseGitHub(a), ParseGitHub(b)
	return ga != nil && gb != nil && strings.EqualFold(ga.Slug(), gb.Slug())
}

// OriginLabel is a short form of a link to show.
func OriginLabel(origin string) string {
	if origin == "" {
		return ""
	}
	if g := ParseGitHub(origin); g != nil {
		return "github.com/" + g.Slug()
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return origin
	}
	return u.Host + u.Path
}

// PermissionsGrow reports whether next may do anything current may not.
func PermissionsGrow(current, next *Manifest) bool {
	grows := func(have, want []string, wildcard bool) bool {
		if wildcard && slices.Contains(have, "*") {
			return false
		}
		for _, x := range want {
			if !slices.Contains(have, x) {
				return true
			}
		}
		return false
	}
	return grows(current.Network, next.Network, true) || grows(current.Process, next.Process, true) ||
		grows(current.IPC, next.IPC, false) || grows(current.Player, next.Player, false)
}

const (
	maxDownload    = 50 << 20
	maxUnzipped    = 200 << 20
	maxUnzipFiles  = 5000
	maxLooseFiles  = 200
	maxExportFiles = 50
)

// Installer fetches and installs plugins into a plugins folder.
type Installer struct {
	Root       string // the plugins folder
	AppVersion string
	Client     *http.Client
	// GitHubAPI is GitHub's API address; tests point it elsewhere.
	GitHubAPI string
}

func (in *Installer) api() string {
	if in.GitHubAPI != "" {
		return strings.TrimSuffix(in.GitHubAPI, "/")
	}
	return "https://api.github.com"
}

func (in *Installer) client() *http.Client {
	if in.Client != nil {
		return in.Client
	}
	return &http.Client{Timeout: 2 * time.Minute, Transport: newHTTPClient().Transport}
}

func (in *Installer) stage() (string, error) {
	d := filepath.Join(in.Root, fmt.Sprintf(".staging-%d", time.Now().UnixMicro()))
	return d, os.MkdirAll(d, 0o755)
}

func wrapInstall(err error) error {
	var ie *InstallError
	if errors.As(err, &ie) {
		return ie
	}
	var ne net.Error
	var oe *net.OpError
	if errors.As(err, &ne) || errors.As(err, &oe) {
		return &InstallError{Kind: InstallNetwork, Detail: err.Error()}
	}
	return &InstallError{Kind: InstallFailed, Detail: err.Error()}
}

// Fetch downloads a plugin from a link.
func (in *Installer) Fetch(input string) (*Package, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil, &InstallError{Kind: InstallEmptyLink}
	}
	stage, err := in.stage()
	if err != nil {
		return nil, wrapInstall(err)
	}
	p, err := in.fetch(input, stage)
	if err != nil {
		_ = os.RemoveAll(stage)
		return nil, wrapInstall(err)
	}
	return p, nil
}

func (in *Installer) fetch(input, stage string) (*Package, error) {
	if g := ParseGitHub(input); g != nil {
		return in.fromGitHub(g, stage)
	}
	raw := input
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.Scheme != "https" && u.Scheme != "http" {
		return nil, &InstallError{Kind: InstallInvalidLink}
	}
	source := u.Host + u.Path
	if strings.HasSuffix(strings.ToLower(u.Path), ".zip") {
		b, err := in.get(u.String())
		if err != nil {
			return nil, err
		}
		if err := unzip(b, stage); err != nil {
			return nil, err
		}
		return in.pack(stage, stage, u.String(), source)
	}
	dir := filepath.Join(stage, "plugin")
	if err := in.fetchLoose(u, dir); err != nil {
		return nil, err
	}
	return in.pack(stage, dir, u.String(), source)
}

// FromFolder copies a plugin from a local folder.
func (in *Installer) FromFolder(folder string) (*Package, error) {
	folder = filepath.Clean(folder)
	stage, err := in.stage()
	if err != nil {
		return nil, wrapInstall(err)
	}
	if err := copyDir(folder, filepath.Join(stage, "plugin")); err != nil {
		_ = os.RemoveAll(stage)
		return nil, wrapInstall(err)
	}
	p, err := in.pack(stage, stage, "", folder)
	if err != nil {
		_ = os.RemoveAll(stage)
		return nil, wrapInstall(err)
	}
	p.Local = folder
	return p, nil
}

// FromZip unpacks a plugin from a local .zip.
func (in *Installer) FromZip(file string) (*Package, error) {
	file = filepath.Clean(file)
	st, err := os.Stat(file)
	if err != nil {
		return nil, &InstallError{Kind: InstallNotFound, Detail: file}
	}
	if st.Size() > maxDownload {
		return nil, &InstallError{Kind: InstallTooLarge}
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, wrapInstall(err)
	}
	stage, err := in.stage()
	if err != nil {
		return nil, wrapInstall(err)
	}
	if err := unzip(b, stage); err != nil {
		_ = os.RemoveAll(stage)
		return nil, wrapInstall(err)
	}
	p, err := in.pack(stage, stage, "", filepath.Base(file))
	if err != nil {
		_ = os.RemoveAll(stage)
		return nil, wrapInstall(err)
	}
	p.LocalZip = true
	return p, nil
}

// CleanUp removes staging and backup folders a crash left.
func (in *Installer) CleanUp() {
	entries, _ := os.ReadDir(in.Root)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".staging-") || strings.HasPrefix(e.Name(), ".backup-") {
			_ = os.RemoveAll(filepath.Join(in.Root, e.Name()))
		}
	}
}

// PathsOverlap reports whether one folder is, or is in, the other.
func PathsOverlap(a, b string) bool {
	resolve := func(p string) string {
		p, _ = filepath.Abs(p)
		if r, err := filepath.EvalSymlinks(p); err == nil {
			return r
		}
		return p
	}
	ra, rb := resolve(a), resolve(b)
	return ra == rb || within(ra, rb) || within(rb, ra)
}

// IsLinkedPlugin reports whether a plugin folder is a link to a folder being
// developed.
func IsLinkedPlugin(dir string) bool {
	st, err := os.Lstat(dir)
	return err == nil && st.Mode()&os.ModeSymlink != 0
}

// Install moves a package to plugins/<id>, replacing the plugin there and the
// one in replace, when given, and putting them back when it fails.
func (in *Installer) Install(p *Package, replace string) (string, error) {
	id := p.Manifest.ID()
	ts := time.Now().UnixMicro()
	target := filepath.Join(in.Root, id)
	toBackup := []string{target}
	if replace != "" && filepath.Clean(replace) != filepath.Clean(target) {
		toBackup = append(toBackup, filepath.Clean(replace))
	}
	type backup struct{ orig, backup string }
	var backups []backup
	rollback := func() {
		_ = os.RemoveAll(target)
		for i := len(backups) - 1; i >= 0; i-- {
			_ = os.Rename(backups[i].backup, backups[i].orig)
		}
	}
	for _, orig := range toBackup {
		if _, err := os.Lstat(orig); err != nil {
			continue
		}
		suffix := ""
		if len(backups) > 0 {
			suffix = fmt.Sprintf("-%d", len(backups))
		}
		b := filepath.Join(in.Root, fmt.Sprintf(".backup-%s-%d%s", id, ts, suffix))
		if err := os.Rename(orig, b); err != nil {
			rollback()
			return "", wrapInstall(err)
		}
		backups = append(backups, backup{orig, b})
	}
	if err := os.Rename(p.Dir, target); err != nil {
		if err := copyDir(p.Dir, target); err != nil {
			rollback()
			return "", wrapInstall(err)
		}
	}
	for _, b := range backups {
		_ = os.RemoveAll(b.backup)
	}
	p.Discard()
	return target, nil
}

// LatestGitHubVersion is the tag of a repository's latest release without a
// leading v, or "" without one.
func (in *Installer) LatestGitHubVersion(g *GitHubRef) (string, error) {
	j, err := in.json(in.api()+"/repos/"+g.Slug()+"/releases/latest", true)
	if err != nil {
		return "", wrapInstall(err)
	}
	return strings.TrimPrefix(str(j["tag_name"]), "v"), nil
}

func (in *Installer) fromGitHub(g *GitHubRef, stage string) (*Package, error) {
	api := in.api() + "/repos/" + g.Slug()
	var zipURL, tag string
	var published time.Time
	if g.Ref != "" {
		zipURL = api + "/zipball/" + url.PathEscape(g.Ref)
	} else {
		rel := api + "/releases/latest"
		if g.Tag != "" {
			rel = api + "/releases/tags/" + url.PathEscape(g.Tag)
		}
		j, err := in.json(rel, g.Tag == "")
		if err != nil {
			return nil, err
		}
		if j == nil {
			// Never released: the default branch, once the repository is
			// known to be there.
			repo, err := in.json(api, true)
			if err != nil {
				return nil, err
			}
			if repo == nil {
				return nil, &InstallError{Kind: InstallRepoNotFound, Detail: g.Slug()}
			}
			zipURL = api + "/zipball"
		} else {
			tag = str(j["tag_name"])
			published, _ = time.Parse(time.RFC3339, str(j["published_at"]))
			zipURL = str(j["zipball_url"])
			for _, a := range objs(j["assets"]) {
				if strings.HasSuffix(strings.ToLower(str(a["name"])), ".zip") {
					zipURL = str(a["browser_download_url"])
					break
				}
			}
		}
	}
	b, err := in.get(zipURL)
	if err != nil {
		return nil, err
	}
	if err := unzip(b, stage); err != nil {
		return nil, err
	}
	// Source archives are wrapped in owner-repo-sha/.
	root := stage
	if g.Path != "" {
		entries, _ := os.ReadDir(stage)
		var top []string
		for _, e := range entries {
			if e.IsDir() {
				top = append(top, e.Name())
			}
		}
		base := stage
		if len(top) == 1 {
			base = filepath.Join(stage, top[0])
		}
		root = filepath.Join(base, filepath.FromSlash(g.Path))
		if _, err := os.Stat(filepath.Join(root, "plugin.json")); err != nil {
			return nil, &InstallError{Kind: InstallNoManifestInPath, Detail: g.Path}
		}
	}
	origin := "https://github.com/" + g.Slug()
	if g.Ref != "" {
		origin += "/tree/" + g.Ref
		if g.Path != "" {
			origin += "/" + g.Path
		}
	}
	p, err := in.pack(stage, root, origin, "github.com/"+g.Slug())
	if err != nil {
		return nil, err
	}
	p.Release, p.Published = tag, published
	return p, nil
}

var importPattern = regexp.MustCompile(`(?:import|export)\s*(?:[^'"]*?\sfrom\s*)?['"](\.{1,2}/[^'"]+)['"]`)

// fetchLoose downloads a plugin.json, its main file and the files that
// imports relatively, only inside the plugin's folder.
func (in *Installer) fetchLoose(manifest *url.URL, dir string) error {
	text, err := in.get(manifest.String())
	if err != nil {
		return err
	}
	m, err := ParseManifest(text)
	if err != nil {
		var me *ManifestError
		errors.As(err, &me)
		return &InstallError{Kind: InstallBadManifest, Manifest: me}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "plugin.json"), text, 0o644); err != nil {
		return err
	}
	todo, done := []string{m.Main}, map[string]bool{}
	for len(todo) > 0 && len(done) < maxLooseFiles {
		rel := path.Clean(strings.ReplaceAll(todo[len(todo)-1], `\`, "/"))
		todo = todo[:len(todo)-1]
		if done[rel] {
			continue
		}
		done[rel] = true
		p := inside(dir, rel)
		if p == "" {
			continue
		}
		ref, _ := url.Parse(rel)
		b, err := in.get(manifest.ResolveReference(ref).String())
		if err != nil {
			return err
		}
		if err := writeFile(p, b, 0); err != nil {
			return err
		}
		for _, mm := range importPattern.FindAllStringSubmatch(string(b), -1) {
			todo = append(todo, path.Join(path.Dir(rel), mm[1]))
		}
	}
	// The icon is optional: never mind when it fails.
	if m.Icon != "" {
		rel := path.Clean(m.Icon)
		if p := inside(dir, rel); p != "" {
			ref, _ := url.Parse(rel)
			if b, err := in.get(manifest.ResolveReference(ref).String()); err == nil {
				_ = writeFile(p, b, 0)
			}
		}
	}
	return nil
}

// writeFile writes a plugin's file, which runs when mode lets anyone run
// it: a program the plugin starts must stay one.
func writeFile(p string, b []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	perm := os.FileMode(0o644)
	if mode&0o111 != 0 {
		perm = 0o755
	}
	if err := os.WriteFile(p, b, perm); err != nil {
		return err
	}
	// WriteFile keeps the mode of a file already there.
	return os.Chmod(p, perm)
}

// inside is where rel is in dir, or "" when it would leave it.
func inside(dir, rel string) string {
	rel = strings.ReplaceAll(rel, `\`, "/")
	segs := strings.Split(rel, "/")
	if strings.HasPrefix(rel, "/") || slices.ContainsFunc(segs, func(x string) bool { return x == ".." || strings.Contains(x, ":") }) {
		return ""
	}
	parts := []string{dir}
	for _, x := range segs {
		if x != "" && x != "." {
			parts = append(parts, x)
		}
	}
	p := filepath.Join(parts...)
	if !within(dir, p) {
		return ""
	}
	return p
}

func (in *Installer) pack(stage, root, origin, source string) (*Package, error) {
	dir := findManifest(root)
	if dir == "" {
		return nil, &InstallError{Kind: InstallNoManifest}
	}
	text, err := os.ReadFile(filepath.Join(dir, "plugin.json"))
	if err != nil {
		return nil, err
	}
	m, err := ParseManifest(text)
	if err != nil {
		var me *ManifestError
		errors.As(err, &me)
		return nil, &InstallError{Kind: InstallBadManifest, Manifest: me}
	}
	if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(m.Main))); err != nil {
		return nil, &InstallError{Kind: InstallMissingEntry, Detail: m.Main}
	}
	return &Package{Dir: dir, Stage: stage, Manifest: m, Ops: ExportsOf(dir, m.Main), Origin: origin, Source: source}, nil
}

// findManifest is the shallowest folder with a plugin.json, at most four
// levels down.
func findManifest(root string) string {
	level := []string{root}
	for depth := 0; depth < 4 && len(level) > 0; depth++ {
		sort.Strings(level)
		for _, d := range level {
			if st, err := os.Stat(filepath.Join(d, "plugin.json")); err == nil && st.Mode().IsRegular() {
				return d
			}
		}
		var next []string
		for _, d := range level {
			entries, _ := os.ReadDir(d)
			for _, e := range entries {
				if e.IsDir() && !strings.HasPrefix(e.Name(), ".") && e.Name() != "node_modules" {
					next = append(next, filepath.Join(d, e.Name()))
				}
			}
		}
		level = next
	}
	return ""
}

var (
	blockComment = regexp.MustCompile(`/\*[\s\S]*?\*/`)
	lineComment  = regexp.MustCompile(`(?m)(^|[^:])//.*`)
	exportFunc   = regexp.MustCompile(`export\s+(?:async\s+)?function\s*\*?\s*([A-Za-z_$][\w$]*)`)
	exportVar    = regexp.MustCompile(`export\s+(?:const|let|var)\s+([A-Za-z_$][\w$]*)`)
	exportList   = regexp.MustCompile(`export\s*\{([^}]*)\}(?:\s*from\s*['"]([^'"]+)['"])?`)
	exportAll    = regexp.MustCompile(`export\s*\*\s*from\s*['"](\.{1,2}/[^'"]+)['"]`)
	asSeparator  = regexp.MustCompile(`\s+as\s+`)
)

// ExportsOf reads the known ops a plugin exports from its source, without
// running it.
func ExportsOf(dir, main string) []Op {
	names := map[string]bool{}
	seen := map[string]bool{}
	var scan func(rel string)
	scan = func(rel string) {
		file := filepath.Join(dir, filepath.FromSlash(rel))
		if !within(dir, file) || seen[file] || len(seen) >= maxExportFiles {
			return
		}
		seen[file] = true
		b, err := os.ReadFile(file)
		if err != nil {
			return
		}
		code := lineComment.ReplaceAllString(blockComment.ReplaceAllString(string(b), ""), "$1")
		for _, m := range exportFunc.FindAllStringSubmatch(code, -1) {
			names[m[1]] = true
		}
		for _, m := range exportVar.FindAllStringSubmatch(code, -1) {
			names[m[1]] = true
		}
		for _, m := range exportList.FindAllStringSubmatch(code, -1) {
			for _, part := range strings.Split(m[1], ",") {
				w := asSeparator.Split(strings.TrimSpace(part), -1)
				if last := strings.TrimSpace(w[len(w)-1]); last != "" {
					names[last] = true
				}
			}
		}
		for _, m := range exportAll.FindAllStringSubmatch(code, -1) {
			scan(path.Join(path.Dir(rel), m[1]))
		}
	}
	scan(main)
	var out []Op
	for _, op := range KnownOps {
		if names[op] {
			out = append(out, op)
		}
	}
	return out
}

func (in *Installer) get(u string) ([]byte, error) {
	b, err := in.tryGet(u)
	if err == nil && b == nil {
		return nil, &InstallError{Kind: InstallNotFound, Detail: u}
	}
	return b, err
}

// tryGet gives nil for a 404.
func (in *Installer) tryGet(raw string) ([]byte, error) {
	req, err := http.NewRequest("GET", raw, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "YesPlayMusic/"+in.AppVersion)
	api := strings.HasPrefix(raw, in.api())
	if api {
		req.Header.Set("Accept", "application/vnd.github+json")
	}
	res, err := in.client().Do(req)
	if err != nil {
		return nil, &InstallError{Kind: InstallNetwork, Detail: err.Error()}
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == 404:
		return nil, nil
	case res.StatusCode == 403 && api:
		return nil, &InstallError{Kind: InstallRateLimited}
	case res.StatusCode != 200:
		return nil, &InstallError{Kind: InstallHTTP, Status: res.StatusCode}
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, maxDownload+1))
	if err != nil {
		return nil, &InstallError{Kind: InstallNetwork, Detail: err.Error()}
	}
	if len(b) > maxDownload {
		return nil, &InstallError{Kind: InstallTooLarge}
	}
	return b, nil
}

func (in *Installer) json(u string, allow404 bool) (map[string]any, error) {
	b, err := in.tryGet(u)
	if err != nil {
		return nil, err
	}
	if b == nil {
		if allow404 {
			return nil, nil
		}
		return nil, &InstallError{Kind: InstallNotFound, Detail: u}
	}
	var j map[string]any
	_ = json.Unmarshal(b, &j)
	return j, nil
}

func unzip(b []byte, dest string) error {
	r, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return &InstallError{Kind: InstallInvalidZip}
	}
	if len(r.File) > maxUnzipFiles {
		return &InstallError{Kind: InstallTooLarge}
	}
	var total uint64
	for _, f := range r.File {
		if f.Mode()&os.ModeSymlink != 0 {
			continue
		}
		name := path.Clean(strings.ReplaceAll(f.Name, `\`, "/"))
		if strings.HasPrefix(name, "/") || slices.Contains(strings.Split(name, "/"), "..") {
			continue
		}
		p := inside(dest, name)
		if p == "" {
			continue
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(p, 0o755); err != nil {
				return err
			}
			continue
		}
		total += f.UncompressedSize64
		if total > maxUnzipped {
			return &InstallError{Kind: InstallTooLarge}
		}
		rc, err := f.Open()
		if err != nil {
			return &InstallError{Kind: InstallInvalidZip}
		}
		data, err := io.ReadAll(io.LimitReader(rc, maxUnzipped+1))
		rc.Close()
		if err != nil {
			return &InstallError{Kind: InstallInvalidZip}
		}
		if len(data) > maxUnzipped {
			return &InstallError{Kind: InstallTooLarge}
		}
		if err := writeFile(p, data, f.Mode()); err != nil {
			return err
		}
	}
	return nil
}

// copyDir copies a folder's files and folders, not its links.
func copyDir(from, to string) error {
	if r, err := filepath.EvalSymlinks(from); err == nil {
		from = r
	}
	return filepath.WalkDir(from, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, p)
		target := filepath.Join(to, rel)
		switch {
		case d.IsDir():
			return os.MkdirAll(target, 0o755)
		case d.Type().IsRegular():
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			return writeFile(target, b, info.Mode())
		}
		return nil
	})
}
