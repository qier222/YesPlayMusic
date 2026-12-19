package main

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

type fakeIsland struct{ did []string }

func (f *fakeIsland) SetPrimaryDisplay(on bool) {
	if on {
		f.did = append(f.did, "primary")
	}
}
func (f *fakeIsland) SetEnabled(on bool) {
	f.did = append(f.did, map[bool]string{true: "on", false: "off"}[on])
}
func (f *fakeIsland) Update(s platform.IslandSong) { f.did = append(f.did, s.Title) }
func (f *fakeIsland) SetArt(art []byte)            { f.did = append(f.did, string(art)) }
func (f *fakeIsland) Close()                       { f.did = append(f.did, "closed") }

func TestTheIslandLoadsAsItIsTurnedOn(t *testing.T) {
	f := &fakeIsland{}
	opened := 0
	s := &systemIsland{open: func() (nativeIsland, error) { opened++; return f, nil }}
	s.SetEnabled(false, false)
	s.Update(shell.IslandSong{Title: "early"})
	if opened != 0 {
		t.Error("it loads while turned off")
	}
	s.SetEnabled(true, true)
	s.Update(shell.IslandSong{Title: "song"})
	s.SetArt([]byte("art"))
	s.SetEnabled(false, false)
	s.SetEnabled(true, false)
	_ = s.Close()
	s.Update(shell.IslandSong{Title: "late"})
	_ = s.Close()
	if want := []string{"primary", "on", "song", "art", "off", "on", "closed"}; opened != 1 || !slices.Equal(f.did, want) {
		t.Errorf("opened %d times, did %q, want %q", opened, f.did, want)
	}
}

func TestTheAppDoesWithoutTheIsland(t *testing.T) {
	tries := 0
	s := &systemIsland{open: func() (nativeIsland, error) { tries++; return nil, errors.New("no library") }}
	for range 3 {
		s.SetEnabled(true, false)
		s.Update(shell.IslandSong{Title: "song", Duration: time.Minute})
		s.SetArt(nil)
		s.SetEnabled(false, false)
	}
	_ = s.Close()
	if tries != 1 {
		t.Errorf("tried to load it %d times", tries)
	}
}

func TestNoIslandInAMutedInstance(t *testing.T) {
	t.Setenv("YPM_MUTE", "1")
	if newIsland(platform.IslandOptions{}) != nil {
		t.Error("a test shows the island")
	}
}
