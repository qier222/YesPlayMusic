package online

import (
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// The sizes of covers are known again from what is kept on disk, which is
// shown after a restart without the source being asked.
func TestSizesOfCoversKept(t *testing.T) {
	dir := t.TempDir()
	set := model.ImageSet{Small: "https://e.test/kept/s", Large: "https://e.test/kept/l"}
	page := func() (*model.Browse, error) {
		return &model.Browse{Sections: []*model.Section{{Title: "t", Tracks: []*model.Track{{ID: "1", Cover: "https://e.test/kept", Images: set}}}}}, nil
	}
	if _, err := Get(&Data{Dir: dir}, "src@guest/zh-CN/home", PolicyHome, page); err != nil {
		t.Fatal(err)
	}
	if got := model.ImageAt("https://e.test/kept", 100); got != "https://e.test/kept" {
		t.Fatalf("known already: %s", got)
	}
	if _, err := Get(&Data{Dir: dir}, "src@guest/zh-CN/home", PolicyHome, page); err != nil {
		t.Fatal(err)
	}
	for px, want := range map[int]string{100: set.Small, 300: set.Large, 2000: set.Large} {
		if got := model.ImageAt("https://e.test/kept", px); got != want {
			t.Errorf("for %d pixels: %s, want %s", px, got, want)
		}
	}
}
