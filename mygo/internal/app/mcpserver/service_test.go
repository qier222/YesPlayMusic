package mcpserver

import (
	"errors"
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/mcp"
)

type fakeRunner struct {
	applied []mcp.Config
	err     error
}

func (f *fakeRunner) Apply(c mcp.Config) { f.applied = append(f.applied, c) }
func (f *fakeRunner) Running() bool {
	return len(f.applied) > 0 && f.applied[len(f.applied)-1].Enabled && f.err == nil
}
func (f *fakeRunner) Err() error    { return f.err }
func (f *fakeRunner) Sessions() int { return 2 }

func TestOnlyATurnedOnServerStarts(t *testing.T) {
	r := &fakeRunner{}
	New(mcp.Defaults(), r, nil, nil).Start()
	if len(r.applied) != 0 {
		t.Fatalf("applied %v", r.applied)
	}
	c := mcp.Defaults()
	c.Enabled = true
	New(c, r, nil, nil).Start()
	if len(r.applied) != 1 {
		t.Fatalf("applied %v", r.applied)
	}
}

func TestAChangeIsSavedAndApplied(t *testing.T) {
	r := &fakeRunner{}
	var saved []mcp.Config
	s := New(mcp.Defaults(), r, func(c mcp.Config) { saved = append(saved, c) }, nil)
	c := s.Config()
	c.Enabled, c.RequireAuth = true, true
	s.SetConfig(c)
	if len(saved) != 1 || len(r.applied) != 1 || !s.Running() {
		t.Fatalf("saved %v applied %v", saved, r.applied)
	}
	if saved[0].Token == "" || s.Config().Token != saved[0].Token {
		t.Fatalf("a token is made when one is required: %+v", saved[0])
	}
	old := s.Config().Token
	s.ResetToken()
	if s.Config().Token == old || len(s.Config().Token) != 32 {
		t.Fatalf("token %q after %q", s.Config().Token, old)
	}
}

func TestThePortTypedIsChecked(t *testing.T) {
	r := &fakeRunner{}
	s := New(mcp.Defaults(), r, nil, nil)
	for _, bad := range []string{"", "abc", "1023", "65536", "-1"} {
		if valid, _ := s.SetPort(bad); valid {
			t.Fatalf("%q taken", bad)
		}
	}
	if valid, changed := s.SetPort(" 18888 "); !valid || changed {
		t.Fatalf("the same port: %v %v", valid, changed)
	}
	if valid, changed := s.SetPort("18931"); !valid || !changed || s.Config().Port != 18931 {
		t.Fatalf("a new port: %v %v %d", valid, changed, s.Config().Port)
	}
	if len(r.applied) != 1 {
		t.Fatalf("applied %v", r.applied)
	}
}

func TestWhyItCouldntStartIsTold(t *testing.T) {
	r := &fakeRunner{err: errors.New("port taken")}
	s := New(mcp.Defaults(), r, nil, func(mcp.Config) (int, int) { return 7, 14 })
	if s.Err() != r.err || s.Running() {
		t.Fatalf("err %v", s.Err())
	}
	if core, lazy := s.Counts(); core != 7 || lazy != 14 || s.Sessions() != 2 {
		t.Fatalf("counts %d %d", core, lazy)
	}
}
