package shortcuts

import (
	"encoding/json"
	"errors"
	"testing"
)

type fakeRegistrar struct {
	keys    map[string]func()
	syncs   int
	cleared int
	taken   string
}

func (f *fakeRegistrar) Register(accel string, fn func()) error {
	if accel == f.taken {
		return errors.New("taken")
	}
	f.keys[accel] = fn
	return nil
}

func (f *fakeRegistrar) UnregisterAll() { f.keys = map[string]func(){}; f.cleared++ }

func TestChangesSurviveARestart(t *testing.T) {
	var kept json.RawMessage
	save := func(b json.RawMessage) { kept = b }
	s := New(nil, true, save)
	s.SetGlobalEnabled(false)
	s.Set(GlobalScope, Mute, &Binding{Key: "M", Ctrl: true, Shift: true}, false)
	s.Set(AppScope, Mute, &Binding{Key: "K", Meta: true}, false)

	s = New(kept, true, save)
	c := s.Peek()
	if c.GlobalEnabled || *c.Global[Mute] != (Binding{Key: "M", Ctrl: true, Shift: true}) || *c.App[Mute] != (Binding{Key: "K", Meta: true}) {
		t.Fatalf("restored %s", kept)
	}
	s.Reset()
	if !New(kept, true, save).Peek().Equal(Defaults(true)) {
		t.Error("reset not kept")
	}
}

func TestGlobalShortcutsFollowTheConfig(t *testing.T) {
	reg := &fakeRegistrar{keys: map[string]func(){}}
	var ran []Action
	s := New(nil, true, nil)
	s.Attach(reg, func(a Action) { ran = append(ran, a) })
	if len(reg.keys) != 5 || reg.keys["Alt+Cmd+P"] == nil {
		t.Fatalf("registered %v", reg.keys)
	}
	cleared := reg.cleared
	s.Set(AppScope, Mute, &Binding{Key: "M", Meta: true}, false)
	if reg.cleared != cleared {
		t.Error("an in-app change registered again")
	}
	s.Set(GlobalScope, Mute, &Binding{Key: "M", Alt: true, Meta: true}, false)
	if len(reg.keys) != 6 {
		t.Fatalf("registered %v", reg.keys)
	}
	reg.keys["Alt+Cmd+M"]()
	s.SetEditing(true)
	reg.keys["Alt+Cmd+M"]()
	s.SetEditing(false)
	if len(ran) != 1 || ran[0] != Mute {
		t.Errorf("ran %v", ran)
	}
	s.SetGlobalEnabled(false)
	if len(reg.keys) != 0 {
		t.Errorf("still registered %v", reg.keys)
	}
	before := reg.cleared
	s.Detach()
	if reg.cleared != before+1 {
		t.Error("detach left them")
	}
}

func TestAShortcutTakenElsewhereIsTold(t *testing.T) {
	reg := &fakeRegistrar{keys: map[string]func(){}, taken: "Alt+Cmd+Right"}
	s := New(nil, true, nil)
	s.Attach(reg, func(Action) {})
	if got := s.Failed(); len(got) != 1 || got[0] != Next {
		t.Errorf("failed %v", got)
	}
}

func TestAcceleratorsAreMygos(t *testing.T) {
	for b, want := range map[Binding]string{
		{Key: "ArrowLeft", Ctrl: true, Alt: true}: "Ctrl+Alt+Left",
		{Key: "BracketLeft", Meta: true}:          "Cmd+[",
		{Key: "F8", Shift: true, Meta: true}:      "Shift+Cmd+F8",
		{Key: "Space"}:                            "Space",
	} {
		if got := b.Accelerator(); got != want {
			t.Errorf("%v: %q", b, got)
		}
	}
}

func TestMainWindowShortcutPreservesExistingBindings(t *testing.T) {
	for _, mac := range []bool{false, true} {
		old := json.RawMessage(`{"app":{"search":"ctrl+shift+F"},"global":{"mute":"alt+M","next":null}}`)
		var saved json.RawMessage
		s := New(old, mac, func(data json.RawMessage) { saved = data })
		before := s.Peek()
		if before.Global[ShowMainWindow] != nil {
			t.Fatal("legacy prefs picked a shortcut for the user")
		}
		b := Binding{Key: "F8", Shift: true}
		s.Set(GlobalScope, ShowMainWindow, &b, false)
		restored := New(saved, mac, nil).Peek()
		if got := restored.Global[ShowMainWindow]; got == nil || *got != b {
			t.Fatalf("lost chosen shortcut: %s", saved)
		}
		if !restored.With(GlobalScope, ShowMainWindow, nil, false).Equal(before) {
			t.Fatalf("changed an unrelated shortcut: %s", saved)
		}
	}
}
