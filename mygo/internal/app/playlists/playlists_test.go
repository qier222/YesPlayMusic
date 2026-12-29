package playlists

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

var errOffline = errors.New("offline")

type fake struct {
	ops                          map[Op]bool
	failRename, failDelete, fail bool
	gate                         chan struct{}
	renamed, deleted, removed    []string
	saved                        []string
	moves                        [][2]int
}

func (f *fake) Can(op Op) bool { return f.ops[op] }
func (f *fake) Playlists(context.Context) ([]model.Playlist, error) {
	return []model.Playlist{{ID: "p1", Name: "Mine", Mine: true}, {ID: "p2", Name: "Other"}}, nil
}
func (f *fake) Playlist(_ context.Context, id string) (model.PlaylistDetail, error) {
	d := model.PlaylistDetail{Playlist: model.Playlist{ID: id, Name: "Mine"}}
	for _, title := range []string{"Alpha", "Beta", "Gamma"} {
		d.Rows = append(d.Rows, model.PlaylistRow{Track: &model.Track{Source: "fake", ID: title, Title: title}})
	}
	return d, nil
}
func (f *fake) Rename(_ context.Context, id, name string) error {
	if f.failRename {
		return errOffline
	}
	f.renamed = append(f.renamed, id+"="+name)
	return nil
}
func (f *fake) Delete(_ context.Context, id string) error {
	if f.failDelete {
		return errOffline
	}
	f.deleted = append(f.deleted, id)
	return nil
}
func (f *fake) Remove(_ context.Context, id string, ids []string) error {
	f.removed = append(f.removed, ids...)
	return nil
}
func (f *fake) Move(_ context.Context, id string, from, to int) error {
	f.moves = append(f.moves, [2]int{from, to})
	if f.gate != nil {
		<-f.gate
	}
	if f.fail {
		return errOffline
	}
	return nil
}

func (f *fake) Save(_ context.Context, id string, on bool) error {
	if f.fail {
		return errOffline
	}
	f.saved = append(f.saved, fmt.Sprint(id, on))
	return nil
}

// kept runs what the playlists post, as the main thread would.
type kept struct {
	*Playlists
	posted chan func()
}

func newKept(src Source) *kept {
	k := &kept{posted: make(chan func(), 16)}
	k.Playlists = New(src, func(fn func()) { k.posted <- fn })
	return k
}

func (k *kept) settle(t *testing.T) {
	t.Helper()
	select {
	case fn := <-k.posted:
		fn()
	case <-time.After(time.Second):
		t.Fatal("nothing came back")
	}
}

func allOps() map[Op]bool {
	return map[Op]bool{OpRename: true, OpDelete: true, OpRemove: true, OpMove: true, OpSave: true}
}

func titles(d *model.PlaylistDetail) (out []string) {
	for _, r := range d.Rows {
		out = append(out, r.Track.Title)
	}
	return out
}

func TestNoSourceHasNoPlaylists(t *testing.T) {
	p := New(nil, func(func()) { t.Fatal("posted") })
	p.Load()
	if p.Detail("", "p1").Value().Peek() != nil || len(p.List().Peek()) != 0 || p.Can("", OpRename) {
		t.Error("made up playlists")
	}
}

func TestRenameAndDeleteSayHowTheyWent(t *testing.T) {
	f := &fake{ops: allOps()}
	k := newKept(f)
	k.Load()
	k.settle(t)
	var got []error
	done := func(err error) { got = append(got, err) }

	k.Rename("", "p1", " New ", done)
	k.settle(t)
	f.failRename = true
	k.Rename("", "p1", "Newer", done)
	k.settle(t)
	if len(f.renamed) != 1 || f.renamed[0] != "p1=New" || got[0] != nil || got[1] == nil {
		t.Errorf("renamed %v, told %v", f.renamed, got)
	}
	if name := k.List().Peek()[0].Name; name != "New" {
		t.Errorf("the list says %q", name)
	}

	k.Delete("", "p1", done)
	k.settle(t)
	f.failDelete = true
	k.Delete("", "p2", done)
	k.settle(t)
	if len(f.deleted) != 1 || got[2] != nil || got[3] == nil || len(k.List().Peek()) != 1 {
		t.Errorf("deleted %v, told %v, left %v", f.deleted, got, k.List().Peek())
	}
}

func TestWhatTheSourceCannotDoIsNotDone(t *testing.T) {
	f := &fake{ops: map[Op]bool{}}
	k := newKept(f)
	k.Rename("", "p1", "New", func(error) { t.Error("renamed") })
	k.Delete("", "p1", func(error) { t.Error("deleted") })
	if len(k.posted) != 0 || len(f.renamed)+len(f.deleted) != 0 {
		t.Error("asked the source")
	}
}

func TestFailedMoveGoesBack(t *testing.T) {
	f := &fake{ops: allOps(), gate: make(chan struct{}), fail: true}
	k := newKept(f)
	d := k.Detail("", "p1").Value()
	k.settle(t)
	var told error
	k.Move("", "p1", 0, 1, func(err error) { told = err })
	if got := titles(d.Peek()); got[0] != "Beta" || got[1] != "Alpha" {
		t.Errorf("did not move at once: %v", got)
	}
	if k.CanMove("", "p1") {
		t.Error("can move again before the source answered")
	}
	for i := range 10 {
		k.Detail("", fmt.Sprint(i))
		k.settle(t)
	}
	if k.Detail("", "p1").Value() != d {
		t.Error("pending move evicted")
	}
	close(f.gate)
	k.settle(t)
	if got := titles(d.Peek()); got[0] != "Alpha" || got[1] != "Beta" || told == nil {
		t.Errorf("after the failure: %v, told %v", got, told)
	}
}

func TestMoveAndRemove(t *testing.T) {
	f := &fake{ops: allOps()}
	k := newKept(f)
	d := k.Detail("", "p1").Value()
	k.settle(t)
	k.Move("", "p1", 0, 2, func(error) {})
	k.settle(t)
	if got := titles(d.Peek()); got[0] != "Beta" || got[2] != "Alpha" || f.moves[0] != [2]int{0, 2} {
		t.Errorf("moved to %v by %v", got, f.moves)
	}
	k.Remove("", "p1", d.Peek().Rows[0].Track, func(error) {})
	k.settle(t)
	if got := titles(d.Peek()); len(got) != 2 || got[0] != "Gamma" || f.removed[0] != "Beta" {
		t.Errorf("removed %v, left %v", f.removed, got)
	}
}

// The heart of a playlist turns at once, the library follows once the source
// agrees, and all goes back when it does not.
func TestSavePlaylist(t *testing.T) {
	f := &fake{ops: allOps()}
	k := newKept(f)
	k.Load()
	k.settle(t)
	changed := ""
	k.SavedChanged = func(source, id string) { changed = id }
	pl := model.Playlist{ID: "p9", Name: "Found"}
	d := k.Detail("", "p9").Value()
	k.settle(t)

	var on bool
	var err error
	done := func(v bool, e error) { on, err = v, e }
	k.ToggleSave(pl, done)
	if !k.Saved("", "p9") {
		t.Error("the heart waits for the source")
	}
	k.ToggleSave(pl, done) // while it is on its way
	k.settle(t)
	if !on || err != nil || len(f.saved) != 1 || f.saved[0] != "p9true" || changed != "p9" {
		t.Errorf("told %v %v, asked %v, changed %q", on, err, f.saved, changed)
	}
	if l := k.List().Peek(); len(l) != 3 || l[0].ID != "p9" || !l[0].Saved || !d.Peek().Saved {
		t.Errorf("the library has %+v", l)
	}

	f.fail = true
	k.ToggleSave(pl, done)
	k.settle(t)
	if on || err == nil || !k.Saved("", "p9") || len(k.List().Peek()) != 3 {
		t.Errorf("after the failure: told %v %v, saved %v", on, err, k.Saved("", "p9"))
	}
	f.fail = false
	k.ToggleSave(pl, done)
	k.settle(t)
	if k.Saved("", "p9") || len(k.List().Peek()) != 2 || d.Peek().Saved {
		t.Error("still in the library")
	}
}

type failing struct{ fake }

func (*failing) Playlist(context.Context, string) (model.PlaylistDetail, error) {
	return model.PlaylistDetail{}, errOffline
}

func TestUnreadPlaylistSaysWhy(t *testing.T) {
	k := newKept(&failing{})
	d := k.Detail("", "p1")
	k.settle(t)
	if d.Value().Peek() != nil || !errors.Is(d.Err().Peek(), errOffline) {
		t.Errorf("read %v, err %v", d.Value().Peek(), d.Err().Peek())
	}
	var told error
	k.Fetch("", "p1", func(_ *model.PlaylistDetail, err error) { told = err })
	k.settle(t)
	if told == nil {
		t.Error("a play of it fails in silence")
	}
}

// accounts answers each reading in turn, with what its test gives.
type accounts struct {
	fake
	asked chan chan string
}

func (a *accounts) Playlists(context.Context) ([]model.Playlist, error) {
	answer := make(chan string)
	a.asked <- answer
	who := <-answer
	return []model.Playlist{{ID: who, Name: who}}, nil
}

// What is answered for an account left is not put in the list of the next.
func TestALateAnswerOfAnotherAccountIsDropped(t *testing.T) {
	posted := make(chan func(), 4)
	src := &accounts{asked: make(chan chan string)}
	p := New(src, func(fn func()) { posted <- fn })
	p.Load()
	first := <-src.asked
	p.Reset()
	second := <-src.asked
	second <- "second"
	(<-posted)()
	first <- "first"
	(<-posted)()
	if list := p.List().Peek(); len(list) != 1 || list[0].ID != "second" {
		t.Errorf("the playlists are %v, want those of the second", list)
	}
	if p.Loading().Peek() {
		t.Error("it still loads")
	}
}

func TestDetailCacheKeepsOpenPlaylist(t *testing.T) {
	k := newKept(&fake{ops: allOps()})
	for i := range 16 {
		k.Detail("", fmt.Sprint(i))
		k.settle(t)
	}
	active := k.Detail("", "open")
	k.settle(t)
	answers := 0
	for i := range 16 {
		id := fmt.Sprintf("other%d", i)
		k.Fetch("", id, func(d *model.PlaylistDetail, err error) {
			if err != nil || d == nil || d.ID != id {
				t.Errorf("fetch %s: %v, %v", id, d, err)
			}
			answers++
		})
	}
	for range 16 {
		k.settle(t)
	}
	if answers != 16 {
		t.Errorf("got %d answers", answers)
	}
	if len(k.details) > 8 {
		t.Errorf("kept %d details, want at most 8", len(k.details))
	}
	if k.Detail("", "open") != active {
		t.Fatal("background fetch evicted open playlist")
	}
	if _, ok := k.details[key{"", "0"}]; ok {
		t.Fatal("old detail retained")
	}
	if _, ok := k.details[key{"", "other15"}]; !ok {
		t.Fatal("last fetch missing")
	}
}

type detailSources struct {
	chosen string
	src    Source
}

func (s *detailSources) Chosen() string   { return s.chosen }
func (s *detailSources) At(string) Source { return s.src }

func TestDetailCacheReturnsAndSwitches(t *testing.T) {
	k := &kept{posted: make(chan func(), 16)}
	s := &detailSources{"a", &fake{}}
	k.Playlists = NewOf(s, func(f func()) { k.posted <- f })
	open := func() *Detail {
		d := k.Detail("", "same")
		if d.Value().Peek() != nil {
			t.Fatal("reused stale detail")
		}
		k.settle(t)
		if d.Value().Peek() == nil || d.Value().Peek().ID != "same" {
			t.Fatal("did not reload detail")
		}
		return d
	}
	first := open()
	for i := range 8 {
		k.Detail("", fmt.Sprint(i))
		k.settle(t)
	}
	if open() == first {
		t.Fatal("evicted playlist retained")
	}
	s.chosen = "b"
	k.Switch()
	k.settle(t)
	open()
	k.Reset()
	k.settle(t)
	open()
}

func TestOlderFetchCannotUndoSavedAfterEviction(t *testing.T) {
	k := newKept(&fake{ops: allOps()})
	answered := false
	k.Fetch("", "old", func(v *model.PlaylistDetail, err error) { answered = v != nil && err == nil })
	late := <-k.posted
	for i := range 8 {
		k.Detail("", fmt.Sprint(i))
		k.settle(t)
	}
	k.Detail("", "old")
	k.settle(t)
	k.ToggleSave(model.Playlist{ID: "old"}, func(bool, error) {})
	k.settle(t)
	late()
	if !answered || !k.Saved("", "old") {
		t.Fatal("late fetch lost its callback or overwrote the newer saved state")
	}
}
