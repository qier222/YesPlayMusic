package shortcuts

import (
	"encoding/json"
	"strings"

	"github.com/egoist/mygo/ui"
)

// Registrar registers the global shortcuts with the system, as
// mygo.GlobalShortcut does.
type Registrar interface {
	Register(accelerator string, fn func()) error
	UnregisterAll()
}

// Service is the user's shortcuts, kept as they change, and the global ones
// registered with the system; on the main thread.
type Service struct {
	mac     bool
	config  Config
	version *ui.Signal[int]
	save    func(json.RawMessage)
	editing bool

	reg    Registrar
	run    func(Action)
	synced *Config
	// Failed are the global shortcuts the system refused, as another app
	// holds them.
	failed []Action
}

// New reads the shortcuts kept; save keeps them as they change.
func New(raw json.RawMessage, mac bool, save func(json.RawMessage)) *Service {
	return &Service{mac: mac, config: FromJSON(raw, mac), version: ui.NewSignal(0), save: save}
}

// Mac tells whether the shortcuts are a Mac's.
func (s *Service) Mac() bool { return s.mac }

// Config is the shortcuts, following their changes.
func (s *Service) Config() Config { s.version.Get(); return s.config }

// Version changes as the shortcuts do.
func (s *Service) Version() int { return s.version.Get() }

// Peek is the shortcuts, without following them.
func (s *Service) Peek() Config { return s.config }

// Failed are the global shortcuts the system refused.
func (s *Service) Failed() []Action { s.version.Get(); return s.failed }

func (s *Service) set(c Config) {
	s.config = c
	if s.save != nil {
		b, _ := json.Marshal(c.JSON())
		s.save(b)
	}
	s.sync(false)
	s.version.Set(s.version.Peek() + 1)
}

// Set binds an action in a scope, nil for nothing; replace unbinds another
// action bound to the same keys.
func (s *Service) Set(scope Scope, a Action, b *Binding, replace bool) {
	s.set(s.Peek().With(scope, a, b, replace))
}

// SetGlobalEnabled turns the global shortcuts on or off.
func (s *Service) SetGlobalEnabled(on bool) { s.set(s.Peek().WithGlobalEnabled(on)) }

// Reset brings back the defaults.
func (s *Service) Reset() { s.set(Defaults(s.mac)) }

// SetEditing tells that a shortcut is being changed, while no shortcut runs.
func (s *Service) SetEditing(on bool) { s.editing = on }

// Editing tells whether a shortcut is being changed.
func (s *Service) Editing() bool { return s.editing }

// Attach registers the global shortcuts with reg, to run their actions
// with run, and again as they change.
func (s *Service) Attach(reg Registrar, run func(Action)) {
	s.reg, s.run = reg, run
	s.sync(true)
	s.version.Set(s.version.Peek() + 1)
}

// Detach unregisters the global shortcuts.
func (s *Service) Detach() {
	if s.reg == nil {
		return
	}
	s.reg.UnregisterAll()
	s.reg, s.synced = nil, nil
}

func (s *Service) sync(force bool) {
	if s.reg == nil {
		return
	}
	c := s.Peek()
	if !force && s.synced != nil && s.synced.GlobalEqual(c) {
		return
	}
	s.synced = &c
	s.reg.UnregisterAll()
	var failed []Action
	if c.GlobalEnabled {
		for _, a := range Actions {
			b := c.Global[a]
			if b == nil || !b.HasModifier() {
				continue
			}
			if s.reg.Register(b.Accelerator(), func() { s.trigger(a) }) != nil {
				failed = append(failed, a)
			}
		}
	}
	s.failed = failed
}

func (s *Service) trigger(a Action) {
	if !s.Peek().GlobalEnabled || s.editing || s.run == nil {
		return
	}
	s.run(a)
}

var acceleratorKeys = map[string]string{
	"ArrowUp": "Up", "ArrowDown": "Down", "ArrowLeft": "Left", "ArrowRight": "Right",
	"Minus": "-", "Equal": "=", "BracketLeft": "[", "BracketRight": "]", "Semicolon": ";",
	"Quote": "'", "Comma": ",", "Period": ".", "Slash": "/",
}

// Accelerator writes the binding as mygo's accelerators: Cmd is Command on
// a Mac and the Windows key elsewhere, as meta is.
func (b Binding) Accelerator() string {
	var parts []string
	if b.Ctrl {
		parts = append(parts, "Ctrl")
	}
	if b.Alt {
		parts = append(parts, "Alt")
	}
	if b.Shift {
		parts = append(parts, "Shift")
	}
	if b.Meta {
		parts = append(parts, "Cmd")
	}
	key := b.Key
	if k, ok := acceleratorKeys[key]; ok {
		key = k
	}
	return strings.Join(append(parts, key), "+")
}
