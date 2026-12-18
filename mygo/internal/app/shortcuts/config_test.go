package shortcuts

import (
	"encoding/json"
	"testing"
)

func TestDefaultsMatchEachSystem(t *testing.T) {
	mac := Defaults(true)
	if !mac.GlobalEnabled {
		t.Error("global off by default")
	}
	if got := mac.App[PlayPause]; got == nil || *got != (Binding{Key: "Space"}) {
		t.Errorf("mac play %v", got)
	}
	if got := mac.App[Next]; *got != (Binding{Key: "ArrowRight", Meta: true}) {
		t.Errorf("mac next %v", got)
	}
	if got := mac.Global[PlayPause]; *got != (Binding{Key: "P", Alt: true, Meta: true}) {
		t.Errorf("mac global play %v", got)
	}
	for _, a := range []Action{Mute, LikeCurrent, Search} {
		if mac.Global[a] != nil {
			t.Errorf("global %s bound", a)
		}
	}
	win := Defaults(false)
	if got := win.App[Next]; *got != (Binding{Key: "ArrowRight", Ctrl: true}) {
		t.Errorf("win next %v", got)
	}
	if got := win.Global[PlayPause]; *got != (Binding{Key: "P", Ctrl: true, Alt: true}) {
		t.Errorf("win global play %v", got)
	}
}

func TestBindingsRoundTrip(t *testing.T) {
	for _, b := range []Binding{
		{Key: "Space"}, {Key: "P", Alt: true, Meta: true}, {Key: "F8", Ctrl: true, Shift: true},
		{Key: "BracketLeft", Meta: true}, {Key: "Slash", Ctrl: true, Alt: true, Shift: true, Meta: true}, {Key: "ArrowUp", Alt: true},
	} {
		if got, ok := Parse(b.Spec()); !ok || got != b {
			t.Errorf("%s: %v", b.Spec(), got)
		}
	}
	for _, bad := range []string{"", "unknownMod+A", "ctrl+NonExistentKey"} {
		if _, ok := Parse(bad); ok {
			t.Errorf("%q parsed", bad)
		}
	}
}

func TestConfigRoundTripsAndUpgrades(t *testing.T) {
	m := Binding{Key: "M", Meta: true}
	initial := Defaults(true).WithGlobalEnabled(false).With(AppScope, Mute, &m, false).With(GlobalScope, PlayPause, nil, false)
	b, _ := json.Marshal(initial.JSON())
	restored := FromJSON(b, true)
	if !restored.Equal(initial) || restored.GlobalEnabled || restored.Global[PlayPause] != nil {
		t.Errorf("restored %s", b)
	}
	for _, raw := range []string{"", "null", `"corrupt"`} {
		if !FromJSON(json.RawMessage(raw), true).Equal(Defaults(true)) {
			t.Errorf("%q gave no defaults", raw)
		}
	}
	partial := FromJSON(json.RawMessage(`{"globalEnabled":true,"app":{"playPause":null},"global":{"playPause":"P"}}`), true)
	if partial.App[PlayPause] != nil {
		t.Error("explicit null not kept")
	}
	if *partial.App[Next] != *Defaults(true).App[Next] {
		t.Error("missing key lost its default")
	}
	if *partial.Global[PlayPause] != (Binding{Key: "P", Alt: true, Meta: true}) {
		t.Error("a global key without modifier was taken")
	}
}

func TestConflictsAreFoundAndReplacedWithinAScope(t *testing.T) {
	cfg := Defaults(true)
	next := Binding{Key: "ArrowRight", Alt: true, Meta: true}
	if a, ok := cfg.Conflict(GlobalScope, next, Prev); !ok || a != Next {
		t.Errorf("conflict %v %v", a, ok)
	}
	if _, ok := cfg.Conflict(GlobalScope, next, Next); ok {
		t.Error("conflicts with itself")
	}
	if _, ok := cfg.Conflict(AppScope, next, Prev); ok {
		t.Error("conflicts across scopes")
	}
	replaced := cfg.With(GlobalScope, Prev, &next, true)
	if *replaced.Global[Prev] != next || replaced.Global[Next] != nil {
		t.Errorf("replace: %v %v", replaced.Global[Prev], replaced.Global[Next])
	}
	if *replaced.App[Next] != *cfg.App[Next] {
		t.Error("the app scope changed")
	}
}
