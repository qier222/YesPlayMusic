package plugin

import (
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStandaloneLyricsProviderGetsOnlyMetadata(t *testing.T) {
	tmp := t.TempDir()
	dir := writeFixture(t, tmp, "lyrics.test", []string{})
	js := `export function lookupLyrics(q){ if (Object.keys(q).sort().join(",")!=="album,artists,duration,title"||q.artists.join("/")!=="A/B"||q.title!=="Sample"||q.album!=="Collection"||q.duration!==2000)throw Error("metadata");return {format:"text",text:"example"};}`
	if err := os.WriteFile(filepath.Join(dir, "index.js"), []byte(js), 0600); err != nil {
		t.Fatal(err)
	}
	s := startSource(t, dir, filepath.Join(tmp, "data"), nil)
	if !s.Can(OpLookupLyrics) || s.Can(OpSearch) || s.Can(OpLyrics) {
		t.Fatal(s.Ops())
	}
	song := &model.Track{ID: "/home/sensitive/music.mp3", Source: "local", Title: "Sample", Cover: "/secret/art", URL: "https://example.invalid/private", Artists: []model.ArtistRef{{ID: "private", Name: "A"}, {Name: "B"}}, Album: model.AlbumRef{ID: "private", Name: "Collection"}, Duration: 2 * time.Second}
	l, e := s.LookupLyrics(song)
	if e != nil || l == nil || !l.Untimed || l.Lines[0].Text != "example" {
		t.Fatal(l, e)
	}
	s.Close()
	if _, e = s.LookupLyrics(song); e == nil {
		t.Fatal("closed provider answered")
	}
}
