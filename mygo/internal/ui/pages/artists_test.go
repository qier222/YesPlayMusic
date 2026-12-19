package pages

import (
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

func TestArtistRowsCutTheArtistsIntoRows(t *testing.T) {
	var artists []*model.Artist
	for _, n := range []string{"a", "b", "c", "d", "e", "f", "g"} {
		artists = append(artists, &model.Artist{ID: n, Name: n})
	}
	rows := artistRows(artists, 3)
	if len(rows) != 4 || len(rows[0].artists) != 3 || len(rows[2].artists) != 1 || rows[3].artists != nil {
		t.Fatalf("rows: %+v", rows)
	}
	keys := map[string]bool{}
	for _, r := range rows {
		keys[r.key] = true
	}
	if len(keys) != len(rows) {
		t.Errorf("keys repeat: %v", keys)
	}
	// Another width makes rows of other keys, for them to be made again.
	if again := artistRows(artists, 4); again[0].key == rows[0].key {
		t.Errorf("the first rows of 3 and 4 have one key %q", rows[0].key)
	}
	if got := artistRows(nil, 0); len(got) != 1 || got[0].artists != nil {
		t.Errorf("no artists: %+v", got)
	}
}
