// Package shortcuts holds the keys that control the app, in its window and
// across the system, as Flutter's ShortcutConfig keeps them.
package shortcuts

import (
	"encoding/json"
	"strings"
)

// Scope tells where a shortcut works.
type Scope int

const (
	AppScope Scope = iota
	GlobalScope
)

// Action is what a shortcut does; its value is the id kept in prefs.json.
type Action string

const (
	PlayPause      Action = "playPause"
	Next           Action = "next"
	Prev           Action = "prev"
	VolumeUp       Action = "volumeUp"
	VolumeDown     Action = "volumeDown"
	Mute           Action = "mute"
	LikeCurrent    Action = "likeCurrent"
	Search         Action = "search"
	ShowMainWindow Action = "showMainWindow"
)

// Actions are those that can be bound, in the order the settings list them.
var Actions = []Action{PlayPause, Next, Prev, VolumeUp, VolumeDown, Mute, LikeCurrent, Search, ShowMainWindow}

// Supports tells whether the action can be bound in this scope.
func (a Action) Supports(s Scope) bool { return a != ShowMainWindow || s == GlobalScope }

// Repeatable tells whether holding the key repeats the action.
func (a Action) Repeatable() bool { return a == VolumeUp || a == VolumeDown }

// WhileTyping tells whether the action works while a text field has focus.
func (a Action) WhileTyping() bool { return a == Search }

// Key is a main key a shortcut can have.
type Key struct {
	ID, Label string
	// More keys are under "more" in the key picker.
	More bool
}

// Keys are the main keys that can be bound, in the picker's order.
var Keys = func() []Key {
	var keys []Key
	for _, id := range strings.Fields("1 2 3 4 5 6 7 8 9 0 Q W E R T Y U I O P A S D F G H J K L Z X C V B N M") {
		keys = append(keys, Key{ID: id, Label: id})
	}
	keys = append(keys, Key{"ArrowUp", "↑", false}, Key{"ArrowLeft", "←", false}, Key{"ArrowDown", "↓", false},
		Key{"ArrowRight", "→", false}, Key{"Space", "SPACE", false})
	for _, id := range strings.Fields("F1 F2 F3 F4 F5 F6 F7 F8 F9 F10 F11 F12") {
		keys = append(keys, Key{ID: id, Label: id, More: true})
	}
	for _, k := range [][2]string{{"Minus", "-"}, {"Equal", "="}, {"BracketLeft", "["}, {"BracketRight", "]"},
		{"Semicolon", ";"}, {"Quote", "'"}, {"Comma", ","}, {"Period", "."}, {"Slash", "/"}} {
		keys = append(keys, Key{ID: k[0], Label: k[1], More: true})
	}
	return keys
}()

// KeyByID finds a main key.
func KeyByID(id string) (Key, bool) {
	for _, k := range Keys {
		if k.ID == id {
			return k, true
		}
	}
	return Key{}, false
}

// Binding is a main key with modifiers.
type Binding struct {
	Key                    string
	Ctrl, Alt, Shift, Meta bool
}

// HasModifier tells whether any modifier is held.
func (b Binding) HasModifier() bool { return b.Ctrl || b.Alt || b.Shift || b.Meta }

// Spec writes the binding as prefs.json keeps it, as alt+meta+ArrowLeft.
func (b Binding) Spec() string {
	var parts []string
	for _, m := range []struct {
		on   bool
		name string
	}{{b.Ctrl, "ctrl"}, {b.Alt, "alt"}, {b.Shift, "shift"}, {b.Meta, "meta"}} {
		if m.on {
			parts = append(parts, m.name)
		}
	}
	return strings.Join(append(parts, b.Key), "+")
}

// Caps are the labels of the keys on keycaps, macOS's symbols on a Mac;
// space is what the space bar says in the language shown.
func (b Binding) Caps(mac bool, space string) []string {
	var out []string
	names := [4]string{"Ctrl", "Alt", "Shift", "Win"}
	if mac {
		names = [4]string{"⌃", "⌥", "⇧", "⌘"}
	}
	for i, on := range []bool{b.Ctrl, b.Alt, b.Shift, b.Meta} {
		if on {
			out = append(out, names[i])
		}
	}
	if k, ok := KeyByID(b.Key); ok {
		if k.Label == "SPACE" {
			return append(out, space)
		}
		return append(out, k.Label)
	}
	return append(out, b.Key)
}

// Parse reads a binding written as Spec writes it, with Flutter's aliases of
// the modifiers.
func Parse(spec string) (Binding, bool) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return Binding{}, false
	}
	parts := strings.Split(spec, "+")
	var b Binding
	for i, p := range parts {
		p = strings.TrimSpace(p)
		if i == len(parts)-1 {
			if _, ok := KeyByID(p); !ok {
				return Binding{}, false
			}
			b.Key = p
			continue
		}
		switch strings.ToLower(p) {
		case "ctrl", "control":
			b.Ctrl = true
		case "alt", "option":
			b.Alt = true
		case "shift":
			b.Shift = true
		case "meta", "cmd", "command", "win", "super":
			b.Meta = true
		default:
			return Binding{}, false
		}
	}
	return b, true
}

// Config is the user's shortcuts. A nil binding is none.
type Config struct {
	GlobalEnabled bool
	App, Global   map[Action]*Binding
}

func bind(b Binding) *Binding { return &b }

// Defaults are the shortcuts until the user changes them: ⌘ on a Mac where
// Ctrl is elsewhere.
func Defaults(mac bool) Config {
	primary := func(key string, alt bool) *Binding { return bind(Binding{Key: key, Meta: mac, Ctrl: !mac, Alt: alt}) }
	global := func(key string) *Binding { return bind(Binding{Key: key, Alt: true, Meta: mac, Ctrl: !mac}) }
	return Config{
		GlobalEnabled: true,
		App: map[Action]*Binding{
			PlayPause: bind(Binding{Key: "Space"}), Next: primary("ArrowRight", false), Prev: primary("ArrowLeft", false),
			VolumeUp: primary("ArrowUp", false), VolumeDown: primary("ArrowDown", false), Mute: primary("ArrowDown", true),
			LikeCurrent: primary("L", false), Search: primary("F", false),
		},
		Global: map[Action]*Binding{
			PlayPause: global("P"), Next: global("ArrowRight"), Prev: global("ArrowLeft"),
			VolumeUp: global("ArrowUp"), VolumeDown: global("ArrowDown"), Mute: nil, LikeCurrent: nil, Search: nil, ShowMainWindow: nil,
		},
	}
}

// FromJSON reads the shortcuts kept in prefs.json. What is missing or
// damaged is the default; an explicit null is no binding; a global binding
// without a modifier is not taken.
func FromJSON(raw json.RawMessage, mac bool) Config {
	c := Defaults(mac)
	var data struct {
		GlobalEnabled *bool                      `json:"globalEnabled"`
		App           map[string]json.RawMessage `json:"app"`
		Global        map[string]json.RawMessage `json:"global"`
	}
	if len(raw) == 0 || json.Unmarshal(raw, &data) != nil {
		return c
	}
	if data.GlobalEnabled != nil {
		c.GlobalEnabled = *data.GlobalEnabled
	}
	scope := func(in map[string]json.RawMessage, out map[Action]*Binding, s Scope) {
		for _, a := range Actions {
			v, ok := in[string(a)]
			if !ok || !a.Supports(s) {
				continue
			}
			if string(v) == "null" {
				out[a] = nil
				continue
			}
			var spec string
			var obj struct {
				Key                    string
				Ctrl, Alt, Shift, Meta bool
			}
			var b Binding
			var good bool
			if json.Unmarshal(v, &spec) == nil {
				b, good = Parse(spec)
			} else if json.Unmarshal(v, &obj) == nil {
				_, known := KeyByID(obj.Key)
				b, good = Binding{obj.Key, obj.Ctrl, obj.Alt, obj.Shift, obj.Meta}, known
			}
			if good && (s != GlobalScope || b.HasModifier()) {
				out[a] = bind(b)
			}
		}
	}
	scope(data.App, c.App, AppScope)
	scope(data.Global, c.Global, GlobalScope)
	return c
}

// JSON is what prefs.json keeps, as Flutter writes it.
func (c Config) JSON() map[string]any {
	specs := func(s Scope) map[string]any {
		out := map[string]any{}
		for _, a := range Actions {
			if !a.Supports(s) {
				continue
			}
			if b := c.Binding(s, a); b != nil {
				out[string(a)] = b.Spec()
			} else {
				out[string(a)] = nil
			}
		}
		return out
	}
	return map[string]any{"version": 1, "globalEnabled": c.GlobalEnabled, "app": specs(AppScope), "global": specs(GlobalScope)}
}

func (c Config) scope(s Scope) map[Action]*Binding {
	if s == AppScope {
		return c.App
	}
	return c.Global
}

// Binding is what an action is bound to in a scope, nil for nothing.
func (c Config) Binding(s Scope, a Action) *Binding { return c.scope(s)[a] }

// Conflict finds another action of the scope bound to b.
func (c Config) Conflict(s Scope, b Binding, excluding Action) (Action, bool) {
	for _, a := range Actions {
		if a != excluding && c.scope(s)[a] != nil && *c.scope(s)[a] == b {
			return a, true
		}
	}
	return "", false
}

func clone(m map[Action]*Binding) map[Action]*Binding {
	out := make(map[Action]*Binding, len(m))
	for a, b := range m {
		if b != nil {
			out[a] = bind(*b)
		} else {
			out[a] = nil
		}
	}
	return out
}

// WithGlobalEnabled turns the global shortcuts on or off.
func (c Config) WithGlobalEnabled(on bool) Config {
	return Config{GlobalEnabled: on, App: clone(c.App), Global: clone(c.Global)}
}

// With binds an action in a scope, nil for nothing; replace unbinds another
// action bound to the same keys.
func (c Config) With(s Scope, a Action, b *Binding, replace bool) Config {
	if !a.Supports(s) {
		return c
	}
	next := Config{GlobalEnabled: c.GlobalEnabled, App: clone(c.App), Global: clone(c.Global)}
	target := next.scope(s)
	if replace && b != nil {
		for _, other := range Actions {
			if other != a && target[other] != nil && *target[other] == *b {
				target[other] = nil
			}
		}
	}
	if b != nil {
		target[a] = bind(*b)
	} else {
		target[a] = nil
	}
	return next
}

func sameScope(x, y map[Action]*Binding) bool {
	for _, a := range Actions {
		bx, by := x[a], y[a]
		if (bx == nil) != (by == nil) || (bx != nil && *bx != *by) {
			return false
		}
	}
	return true
}

// Equal tells whether two configs bind the same.
func (c Config) Equal(o Config) bool {
	return c.GlobalEnabled == o.GlobalEnabled && sameScope(c.App, o.App) && sameScope(c.Global, o.Global)
}

// GlobalEqual tells whether two configs register the same global shortcuts.
func (c Config) GlobalEqual(o Config) bool {
	return c.GlobalEnabled == o.GlobalEnabled && sameScope(c.Global, o.Global)
}
