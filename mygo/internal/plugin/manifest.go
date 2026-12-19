// Package plugin runs online music sources written in JavaScript, each in its
// own QuickJS virtual machine, with the host API of docs/plugins.md.
package plugin

import (
	"encoding/json"
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// Manifest is a plugin's plugin.json.
type Manifest struct {
	Info          model.SourceInfo
	Main          string // the entry module, relative to the plugin folder
	MinAppVersion string
	// Network lists the hosts fetch may reach: exact names, *.example.com
	// (subdomains only), {setting:key} (the host of an address in a setting)
	// or * (any).
	Network                               []string
	Process                               []string // programs host.spawn may start; "*" is any
	IPC                                   []string // local channels host.ipc may connect to
	Player                                []string // player APIs: "state", "lyrics" and/or "control"
	Description, Author, Icon, Repository string
	Raw                                   map[string]any
}

// ID is the plugin's id.
func (m *Manifest) ID() string { return m.Info.ID }

// ManifestErrorKind says what is wrong with a plugin.json.
type ManifestErrorKind int

const (
	BadJSON   ManifestErrorKind = iota // not JSON
	NotObject                          // JSON, but not an object
	BadID                              // the id has characters it can't have
	LocalID                            // the id is "local", which is the app's own
	NoName                             // no name
	BadMain                            // main is not a .js file in the folder
	BadIcon                            // icon is not an image in the folder
	BadPlayer                          // permissions.player has something unknown
)

// ManifestError is why a plugin.json can't be used.
type ManifestError struct {
	Kind  ManifestErrorKind
	Value string // what was wrong, for the message
}

func (e *ManifestError) Error() string {
	what := [...]string{"invalid JSON", "not an object", "invalid id", `the id "local" is reserved`,
		"no name", "invalid main", "invalid icon", "invalid player permission"}[e.Kind]
	if e.Value == "" {
		return "plugin.json: " + what
	}
	return fmt.Sprintf("plugin.json: %s: %s", what, e.Value)
}

var (
	idPattern   = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)
	mainPattern = regexp.MustCompile(`\.(m?js)$`)
	iconPattern = regexp.MustCompile(`(?i)\.(png|jpe?g|webp)$`)
	settingRef  = regexp.MustCompile(`^\{setting:([^{}]+)\}$`)
)

func safeRelative(p string) bool {
	unified := strings.ReplaceAll(p, `\`, "/")
	if strings.HasPrefix(unified, "/") || filepath.IsAbs(p) {
		return false
	}
	for _, s := range strings.Split(unified, "/") {
		if s == ".." || strings.Contains(s, ":") {
			return false
		}
	}
	return true
}

// str turns a JSON value into text as Dart's string interpolation does.
func str(v any) string {
	switch v := v.(type) {
	case nil:
		return ""
	case string:
		return v
	case float64:
		if v == float64(int64(v)) {
			return fmt.Sprint(int64(v))
		}
		return fmt.Sprint(v)
	case json.Number:
		return v.String()
	default:
		b, _ := json.Marshal(v)
		return string(b)
	}
}

func stringList(v any) []string {
	l, _ := v.([]any)
	var out []string
	for _, x := range l {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// SourceInfoOf reads a source's description from plugin.json's fields.
func SourceInfoOf(j map[string]any) model.SourceInfo {
	info := model.SourceInfo{ID: str(j["id"]), Name: str(j["name"]), Version: str(j["version"]), Playback: model.PlayStream}
	if j["playback"] == "remote" {
		info.Playback = model.PlayRemote
	}
	settings, _ := j["settings"].([]any)
	for _, x := range settings {
		s, ok := x.(map[string]any)
		if !ok {
			continue
		}
		set := model.Setting{Key: str(s["key"]), Label: str(s["label"]), Help: str(s["help"]),
			Link: str(s["link"]), Type: "text", Default: str(s["default"]), Op: str(s["op"])}
		if s["type"] != nil {
			set.Type = str(s["type"])
		}
		if s["default"] == true {
			set.Default = "true"
		}
		opts, _ := s["options"].([]any)
		for _, o := range opts {
			if o, ok := o.(map[string]any); ok {
				set.Options = append(set.Options, model.SettingOption{Value: str(o["value"]), Label: str(o["label"])})
			}
		}
		info.Settings = append(info.Settings, set)
	}
	for _, k := range stringList(j["searchKinds"]) {
		kind := model.SearchKind(k)
		if slices.Contains(model.SearchKinds, kind) && !slices.Contains(info.SearchKinds, kind) {
			info.SearchKinds = append(info.SearchKinds, kind)
		}
	}
	return info
}

// ParseManifest reads plugin.json.
func ParseManifest(text []byte) (*Manifest, error) {
	var raw any
	if err := json.Unmarshal(text, &raw); err != nil {
		return nil, &ManifestError{BadJSON, err.Error()}
	}
	j, ok := raw.(map[string]any)
	if !ok {
		return nil, &ManifestError{Kind: NotObject}
	}
	info := SourceInfoOf(j)
	switch {
	case !idPattern.MatchString(info.ID):
		return nil, &ManifestError{BadID, info.ID}
	case info.ID == "local":
		return nil, &ManifestError{Kind: LocalID}
	case info.Name == "":
		return nil, &ManifestError{Kind: NoName}
	}
	main := "index.js"
	if s, ok := j["main"].(string); ok {
		main = s
	}
	if !safeRelative(main) || !mainPattern.MatchString(main) {
		return nil, &ManifestError{BadMain, main}
	}
	icon, _ := j["icon"].(string)
	icon = strings.TrimSpace(icon)
	if icon != "" && (!safeRelative(icon) || !iconPattern.MatchString(icon)) {
		return nil, &ManifestError{BadIcon, icon}
	}
	perms, _ := j["permissions"].(map[string]any)
	m := &Manifest{
		Info:          info,
		Main:          path.Clean(strings.ReplaceAll(main, `\`, "/")),
		MinAppVersion: stringField(j["minAppVersion"]),
		Network:       stringList(perms["network"]),
		Process:       stringList(perms["process"]),
		IPC:           stringList(perms["ipc"]),
		Description:   strings.TrimSpace(stringField(j["description"])),
		Author:        strings.TrimSpace(stringOrField(j["author"], "name")),
		Repository:    strings.TrimSpace(stringOrField(j["repository"], "url")),
		Raw:           j,
	}
	if perms["process"] == true {
		m.Process = []string{"*"}
	}
	if icon != "" {
		m.Icon = path.Clean(strings.ReplaceAll(icon, `\`, "/"))
	}
	if v, ok := perms["player"]; ok && v != nil {
		l, ok := v.([]any)
		if !ok {
			return nil, &ManifestError{BadPlayer, str(v)}
		}
		m.Player = []string{}
		for _, x := range l {
			s, _ := x.(string)
			if s != "state" && s != "lyrics" && s != "control" {
				return nil, &ManifestError{BadPlayer, str(x)}
			}
			if !slices.Contains(m.Player, s) {
				m.Player = append(m.Player, s)
			}
		}
	}
	return m, nil
}

func stringField(v any) string {
	s, _ := v.(string)
	return s
}

func stringOrField(v any, key string) string {
	if o, ok := v.(map[string]any); ok {
		return stringField(o[key])
	}
	return stringField(v)
}

// HostAllowed reports whether a network permission list lets a plugin reach
// host. settingHost gives the host of a setting's address, or "" without one.
func HostAllowed(host string, allowed []string, settingHost func(key string) string) bool {
	host = strings.ToLower(host)
	if host == "" {
		return false
	}
	for _, a := range allowed {
		a = strings.ToLower(strings.TrimSpace(a))
		if a == "*" {
			return true
		}
		if m := settingRef.FindStringSubmatch(a); m != nil {
			if settingHost != nil {
				if h := settingHost(m[1]); h != "" && strings.ToLower(h) == host {
					return true
				}
			}
			continue
		}
		if strings.HasPrefix(a, "*.") {
			if strings.HasSuffix(host, a[1:]) {
				return true
			}
			continue
		}
		if a == host {
			return true
		}
	}
	return false
}
