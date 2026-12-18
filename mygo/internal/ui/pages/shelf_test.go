package pages

import (
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// Records are as thick as in Flutter: those of a plugin by their IDs, also
// when it says how many songs they have.
func TestHowThickARecordIs(t *testing.T) {
	for _, c := range []struct {
		a    model.Album
		want float32
	}{
		{model.Album{Source: "x", ID: "album-1", Count: 10}, 42 + 1},
		{model.Album{Source: "x", ID: "晚风"}, 42 + 18},
		{model.Album{Source: model.SourceLocal, ID: "album-1", Count: 10}, 42 + 10},
		{model.Album{Source: model.SourceLocal, Count: 40}, 42 + 22},
	} {
		if got := spineOf(&c.a); got != c.want {
			t.Errorf("%+v is %v thick, want %v", c.a, got, c.want)
		}
	}
}
