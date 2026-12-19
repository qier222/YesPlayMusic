package pages

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

func TestMusicFoldersGroupWithinEachRoot(t *testing.T) {
	a, b := filepath.Join(t.TempDir(), "first"), filepath.Join(t.TempDir(), "second")
	rock1, rock2 := filepath.Join(a, "Rock"), filepath.Join(b, "Rock")
	song := func(dir, id, cover string) *model.Track {
		return &model.Track{ID: filepath.Join(dir, id), Cover: cover}
	}
	direct := song(a, "root.flac", "red")
	first := song(rock1, "a.flac", "blue")
	nested := song(filepath.Join(rock1, "live"), "c.flac", "green")
	other := song(rock2, "b.flac", "white")
	outside := song(a+"-out", "x.flac", "orange")
	tracks := []*model.Track{nested, outside, other, direct, first}
	f := musicFolders([]string{b, a}, tracks)
	if len(f) != 3 {
		t.Fatalf("got %v", f)
	}
	for _, want := range []struct {
		path, cover string
		tracks      []*model.Track
	}{{a, "red", []*model.Track{direct}}, {rock1, "blue", []*model.Track{first, nested}}, {rock2, "white", []*model.Track{other}}} {
		i := slices.IndexFunc(f, func(x musicFolder) bool { return x.path == want.path })
		if i < 0 || f[i].cover != want.cover || !slices.Equal(f[i].tracks, want.tracks) {
			t.Fatalf("want %s: got %v", want.path, f)
		}
	}
	slices.Reverse(tracks)
	again := musicFolders([]string{a, b}, tracks)
	for i := range f {
		if f[i].path != again[i].path || f[i].cover != again[i].cover || !slices.Equal(f[i].tracks, again[i].tracks) {
			t.Fatal("input order changed folders")
		}
	}
}
