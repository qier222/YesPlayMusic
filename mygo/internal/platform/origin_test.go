package platform

import (
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

func TestFlutterOrigin(t *testing.T) {
	for from, want := range map[string]model.Origin{
		"album:@src/9":      {Kind: model.FromAlbum, Name: "n", Source: "src", ID: "9"},
		"album:a/b":         {Kind: model.FromAlbum, Name: "n", ID: "a/b"},
		"playlist:src/a/b":  {Kind: model.FromPlaylist, Name: "n", Source: "src", ID: "a/b"},
		"station:src/radio": {Kind: model.FromStation, Name: "n", Source: "src", ID: "radio"},
		"search:x":          {Kind: model.FromSearch},
		"":                  {Kind: model.FromLibrary},
	} {
		if got := flutterOrigin(from, "n"); got != want {
			t.Errorf("%q is %+v, want %+v", from, got, want)
		}
	}
}
