package shell_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
)

// artistPlugin writes a source with an artist page that has albums, a
// single, similar artists, and lets the user follow.
func artistPlugin(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "artist")
	_ = os.MkdirAll(dir, 0o755)
	manifest := `{"id":"test.artist","name":"Artist Source","version":"1.0.0","main":"index.js"}`
	body := `
let following = false;
export function artist({ id }) {
  return {
    artist: { id, name: "主角", following },
    albums: [
      { id: "al1", name: "长专辑", kind: "album", released: "2020-05-01" },
      { id: "s1", name: "单曲一", kind: "single", released: "2021-01-01" },
    ],
    related: [{ id: "r1", name: "相似的人" }],
  };
}
export function search() { return { tracks: [] }; }
export function followedArtists() { return []; }
export function followArtist({ id, on }) { following = on; return null; }
`
	for name, text := range map[string]string{"plugin.json": manifest, "index.js": body} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func count(texts []string, text string) int {
	n := 0
	for _, x := range texts {
		if x == text {
			n++
		}
	}
	return n
}

func TestAnArtistOfASourceHasTabsSimilarAndFollow(t *testing.T) {
	w := openPlugins(t)
	w.pick = artistPlugin(t)
	w.click("安装插件")
	w.click("从本地文件夹安装…")
	w.until(func() bool { return w.HasText("需要这些权限") })
	w.click("安装")
	w.until(func() bool { return w.plugins.Plugin("test.artist") != nil })
	w.app.Navigation.Go(navigation.Route{Page: navigation.Artist, ID: "a1", Source: "test.artist"})
	w.until(func() bool { return w.HasText("主角") && w.HasText("相似的人") })
	// The newest release, the single, has a card of its own above.
	if count(w.Texts(), "长专辑") != 2 || count(w.Texts(), "单曲一") != 2 {
		t.Errorf("the albums tab doesn't show the album alone: %q", w.Texts())
	}
	w.click("单曲与 EP")
	w.until(func() bool { return count(w.Texts(), "单曲一") == 4 && !w.HasText("长专辑") })
	w.click("关注")
	w.until(func() bool { return w.HasText("已关注 主角") })
	w.step(time.Second) // the page is read again after the change
	if !w.HasText("已关注") {
		t.Errorf("the button doesn't say following: %q", w.Texts())
	}
}
