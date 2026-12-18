// Package mcpserver is the MCP server as the settings show and change it.
package mcpserver

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/mcp"
)

// Runner runs the server.
type Runner interface {
	Apply(mcp.Config)
	Running() bool
	Err() error
	Sessions() int
}

// Service keeps the setup, saves it and has the runner follow it.
type Service struct {
	run     Runner
	save    func(mcp.Config)
	counts  func(mcp.Config) (core, lazy int)
	cfg     mcp.Config
	version *ui.Signal[int]
	// OnTools is told when the tools the sources offer change.
	OnTools func()
	// Bridge is the command a stdio client runs: the app's own executable.
	Bridge string
}

// New starts from the setup kept; Start runs it.
func New(cfg mcp.Config, run Runner, save func(mcp.Config), counts func(mcp.Config) (core, lazy int)) *Service {
	return &Service{run: run, save: save, counts: counts, cfg: cfg.Normalized(), version: ui.NewSignal(0)}
}

// Start runs the server when it is turned on.
func (s *Service) Start() {
	if s.cfg.Enabled {
		s.run.Apply(s.cfg)
	}
}

// Config is the setup.
func (s *Service) Config() mcp.Config { s.version.Get(); return s.cfg }

// SetConfig changes the setup, saves it and applies it.
func (s *Service) SetConfig(c mcp.Config) {
	c = c.Normalized()
	s.cfg = c
	if s.save != nil {
		s.save(c)
	}
	s.run.Apply(c)
	s.Changed()
}

// ResetToken makes a new token, which clients then must be given.
func (s *Service) ResetToken() {
	c := s.cfg
	c.Token = mcp.NewToken()
	s.SetConfig(c)
}

// SetPort moves the server to the port typed, telling whether it is one
// it can take and whether it changed.
func (s *Service) SetPort(text string) (valid, changed bool) {
	p, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || p < 1024 || p > 65535 {
		return false, false
	}
	if p == s.cfg.Port {
		return true, false
	}
	c := s.cfg
	c.Port = p
	s.SetConfig(c)
	return true, true
}

// Running tells whether it listens; Err why it couldn't.
func (s *Service) Running() bool { s.version.Get(); return s.run.Running() }

// Err is why the server couldn't start, or nil.
func (s *Service) Err() error { s.version.Get(); return s.run.Err() }

// Sessions is the number of clients connected.
func (s *Service) Sessions() int { s.version.Get(); return s.run.Sessions() }

// Counts are the tools offered at first and those found later.
func (s *Service) Counts() (core, lazy int) {
	s.version.Get()
	if s.counts == nil {
		return 0, 0
	}
	return s.counts(s.cfg)
}

// Changed shows what changed in how it runs; on the main thread.
func (s *Service) Changed() { s.version.Set(s.version.Peek() + 1) }

// ToolsChanged tells clients to list their tools again.
func (s *Service) ToolsChanged() {
	if s.OnTools != nil {
		s.OnTools()
	}
}
