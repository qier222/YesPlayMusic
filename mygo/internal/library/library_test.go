package library

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"go.senan.xyz/taglib"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// writeWAV makes a second of silence with the tags given.
func writeWAV(t *testing.T, path string, tags map[string][]string) {
	t.Helper()
	const rate = 8000
	var b bytes.Buffer
	b.WriteString("RIFF")
	binary.Write(&b, binary.LittleEndian, uint32(36+rate))
	b.WriteString("WAVEfmt ")
	binary.Write(&b, binary.LittleEndian, struct {
		Size               uint32
		Format, Channels   uint16
		Rate, BytesPerSec  uint32
		BlockAlign, SmpBit uint16
	}{16, 1, 1, rate, rate, 1, 8})
	b.WriteString("data")
	binary.Write(&b, binary.LittleEndian, uint32(rate))
	b.Write(bytes.Repeat([]byte{128}, rate))
	write(t, path, b.Bytes())
	if tags != nil {
		if err := taglib.WriteTags(path, tags, 0); err != nil {
			t.Fatal(err)
		}
	}
}

func write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func pngData(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func scan(t *testing.T, l *Library, folders ...string) Result {
	t.Helper()
	res, err := l.Scan(context.Background(), folders, false, func(int) {})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func track(t *testing.T, tracks []*model.Track, title string) *model.Track {
	t.Helper()
	i := slices.IndexFunc(tracks, func(tr *model.Track) bool { return tr.Title == title })
	if i < 0 {
		t.Fatalf("no track %q", title)
	}
	return tracks[i]
}

func TestScanReadsTags(t *testing.T) {
	music, data := t.TempDir(), t.TempDir()
	writeWAV(t, filepath.Join(music, "a.wav"), map[string][]string{
		taglib.Title: {"夜曲"}, taglib.Artist: {"周杰伦; 方文山"}, taglib.Album: {"十一月的萧邦"},
	})
	writeWAV(t, filepath.Join(music, "02. Someone - Something.wav"), nil)
	write(t, filepath.Join(music, "broken.mp3"), []byte("not music"))
	write(t, filepath.Join(music, "notes.txt"), []byte("not music"))
	write(t, filepath.Join(music, "._a.wav"), []byte("resource fork"))
	writeWAV(t, filepath.Join(music, ".hidden", "b.wav"), nil)

	tracks := scan(t, New(data, data), music).Tracks
	if len(tracks) != 3 {
		t.Fatalf("got %d tracks, want 3", len(tracks))
	}
	tagged := track(t, tracks, "夜曲")
	if got := tagged.ArtistNames(); got != "周杰伦, 方文山" {
		t.Errorf("artists %q", got)
	}
	if tagged.Album.Name != "十一月的萧邦" || tagged.Duration != time.Second {
		t.Errorf("album %q, duration %v", tagged.Album.Name, tagged.Duration)
	}
	if got := track(t, tracks, "Something").ArtistNames(); got != "Someone" {
		t.Errorf("artist from the file name %q", got)
	}
	track(t, tracks, "broken")
}

func TestScanReadsOnlyChangedFiles(t *testing.T) {
	music, data := t.TempDir(), t.TempDir()
	a, b := filepath.Join(music, "a.wav"), filepath.Join(music, "b.wav")
	writeWAV(t, a, nil)
	writeWAV(t, b, nil)
	if res := scan(t, New(data, data), music); res.Parsed != 2 || !res.Changed {
		t.Fatalf("first scan: parsed %d, changed %v", res.Parsed, res.Changed)
	}

	l := New(data, data)
	if got := len(l.Load([]string{music})); got != 2 {
		t.Fatalf("index holds %d tracks, want 2", got)
	}
	if res := scan(t, l, music); res.Parsed != 0 || res.Changed {
		t.Errorf("unchanged: parsed %d, changed %v", res.Parsed, res.Changed)
	}

	writeWAV(t, a, map[string][]string{taglib.Title: {"New title"}})
	if err := os.Remove(b); err != nil {
		t.Fatal(err)
	}
	res := scan(t, l, music)
	if res.Parsed != 1 || !res.Changed || len(res.Tracks) != 1 || res.Tracks[0].Title != "New title" {
		t.Errorf("after changes: %+v", res)
	}
}

func TestScanFindsCovers(t *testing.T) {
	music, data := t.TempDir(), t.TempDir()
	album := map[string][]string{taglib.Album: {"Album"}}
	embedded := filepath.Join(music, "embedded", "a.wav")
	writeWAV(t, embedded, album)
	if err := taglib.WriteImage(embedded, pngData(t)); err != nil {
		t.Fatal(err)
	}
	writeWAV(t, filepath.Join(music, "folder", "CD1", "b.wav"), album)
	folderCover := filepath.Join(music, "folder", "Cover.PNG")
	write(t, folderCover, pngData(t))

	l := New(data, data)
	tracks := scan(t, l, music).Tracks
	cover := track(t, tracks, "a").Cover
	if filepath.Dir(cover) != filepath.Join(data, "covers") || filepath.Ext(cover) != ".png" {
		t.Errorf("embedded cover at %q", cover)
	}
	if got := track(t, tracks, "b").Cover; got != folderCover {
		t.Errorf("folder cover %q, want %q", got, folderCover)
	}

	if err := os.Remove(cover); err != nil {
		t.Fatal(err)
	}
	if res := scan(t, l, music); res.Parsed != 1 || track(t, res.Tracks, "a").Cover != cover {
		t.Errorf("a cover gone from the cache was not extracted again: %+v", res)
	}
}

func TestScanUsesEmbeddedCoversInAMixedFolder(t *testing.T) {
	music, data := t.TempDir(), t.TempDir()
	folderCover := filepath.Join(music, "Cover.PNG")
	write(t, folderCover, pngData(t))
	embedded := filepath.Join(music, "a.wav")
	writeWAV(t, embedded, map[string][]string{taglib.Album: {"A"}})
	if err := taglib.WriteImage(embedded, pngData(t)); err != nil {
		t.Fatal(err)
	}
	writeWAV(t, filepath.Join(music, "b.wav"), map[string][]string{taglib.Album: {"B"}})

	l := New(data, data)
	tracks := scan(t, l, music).Tracks
	cover := track(t, tracks, "a").Cover
	if filepath.Dir(cover) != filepath.Join(data, "covers") {
		t.Errorf("embedded cover at %q", cover)
	}
	if got := track(t, tracks, "b").Cover; got != "" {
		t.Errorf("track without a cover got %q", got)
	}
	if res := scan(t, l, music); res.Parsed != 0 || track(t, res.Tracks, "a").Cover != cover || track(t, res.Tracks, "b").Cover != "" {
		t.Errorf("unchanged: parsed %d, covers %q and %q", res.Parsed, track(t, res.Tracks, "a").Cover, track(t, res.Tracks, "b").Cover)
	}
}

func TestScanUsesFolderCoverForASingleAlbum(t *testing.T) {
	music, data := t.TempDir(), t.TempDir()
	album := filepath.Join(music, "album")
	folderCover := filepath.Join(album, "Cover.PNG")
	write(t, folderCover, pngData(t))
	embedded := filepath.Join(album, "a.wav")
	writeWAV(t, embedded, map[string][]string{taglib.Album: {"A"}, taglib.AlbumArtist: {"Various"}, taglib.Artist: {"First"}})
	if err := taglib.WriteImage(embedded, pngData(t)); err != nil {
		t.Fatal(err)
	}
	writeWAV(t, filepath.Join(album, "b.wav"), map[string][]string{taglib.Album: {"A"}, taglib.Artist: {"Second"}})

	tracks := scan(t, New(data, data), music).Tracks
	if got := track(t, tracks, "a").Cover; got != folderCover {
		t.Errorf("folder cover %q, want %q", got, folderCover)
	}
	if got := track(t, tracks, "b").Cover; got != folderCover {
		t.Errorf("folder cover %q, want %q", got, folderCover)
	}
}

func TestScanKeepsTracksOfUnreadableFolder(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads every folder")
	}
	music, data := t.TempDir(), t.TempDir()
	writeWAV(t, filepath.Join(music, "a.wav"), nil)
	l := New(data, data)
	scan(t, l, music)
	if err := os.Chmod(music, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(music, 0o755) })
	if _, err := os.ReadDir(music); err == nil {
		t.Skip("this system does not enforce folder permissions")
	}
	res := scan(t, l, music)
	if len(res.Tracks) != 1 || !slices.Equal(res.Unreadable, []string{music}) {
		t.Errorf("got %d tracks, unreadable %v", len(res.Tracks), res.Unreadable)
	}
	if res := scan(t, l, filepath.Join(music, "..", "gone")); len(res.Tracks) != 0 || len(res.Unreadable) != 0 {
		t.Errorf("a missing folder is empty, got %+v", res)
	}
}

func TestDamagedIndexIsIgnored(t *testing.T) {
	data := t.TempDir()
	l := New(data, data)
	write(t, l.indexPath, []byte(`{"version":1,"entries":[{`))
	if got := l.Load([]string{"/"}); len(got) != 0 {
		t.Errorf("got %d tracks", len(got))
	}
}

func TestAlbumArtists(t *testing.T) {
	in := func(path, album, tagged string, artists ...string) entry {
		return entry{Path: filepath.FromSlash(path), Album: album, AlbumArtist: tagged, Artists: artists}
	}
	got := albumArtistsOf([]entry{
		in("/m/x/1.mp3", "X", "", "A"),
		in("/m/x/2.mp3", "X", "", "B"),
		in("/m/x/3.mp3", "x", "", "B"),
		in("/m/y/CD1/1.mp3", "Y", "Various", "A"),
		in("/m/y/CD2/1.mp3", "Y", "", "C"),
		in("/m/z.mp3", "", "", "A"),
	})
	if want := []string{"B", "B", "B", "Various", "Various", ""}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSplitArtists(t *testing.T) {
	for in, want := range map[string][]string{
		"AC/DC":          {"AC/DC"},
		"A / B / C":      {"A", "B", "C"},
		"林俊杰、蔡卓妍;A\x00B": {"林俊杰", "蔡卓妍", "A", "B"},
		" ; ":            nil,
	} {
		if got := splitArtists(in); !slices.Equal(got, want) {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestAFullScanReadsWhatLooksUnchanged(t *testing.T) {
	music, data := t.TempDir(), t.TempDir()
	a := filepath.Join(music, "a.wav")
	writeWAV(t, a, map[string][]string{taglib.Title: {"Aaaa"}})
	st, err := os.Stat(a)
	if err != nil {
		t.Fatal(err)
	}
	l := New(data, data)
	scan(t, l, music)
	// Retagged by a tool that keeps the size and the modification time.
	writeWAV(t, a, map[string][]string{taglib.Title: {"Bbbb"}})
	if err := os.Chtimes(a, st.ModTime(), st.ModTime()); err != nil {
		t.Fatal(err)
	}
	if st2, _ := os.Stat(a); st2.Size() != st.Size() {
		t.Fatalf("size %d, want %d", st2.Size(), st.Size())
	}
	if res := scan(t, l, music); res.Parsed != 0 || res.Tracks[0].Title != "Aaaa" {
		t.Fatalf("a quick scan: %+v", res)
	}
	res, err := l.Scan(context.Background(), []string{music}, true, func(int) {})
	if err != nil || res.Parsed != 1 || !res.Changed || res.Tracks[0].Title != "Bbbb" {
		t.Fatalf("a full scan: %+v, %v", res, err)
	}
}

func TestScanFolderCoverTransitions(t *testing.T) {
	music, data := t.TempDir(), t.TempDir()
	a, b := filepath.Join(music, "a.wav"), filepath.Join(music, "b.wav")
	folder := filepath.Join(music, "cover.png")
	writeWAV(t, a, map[string][]string{taglib.Album: {"A"}})
	if err := taglib.WriteImage(a, pngData(t)); err != nil {
		t.Fatal(err)
	}
	l := New(data, data)
	embedded := track(t, scan(t, l, music).Tracks, "a").Cover
	if filepath.Dir(embedded) != filepath.Join(data, "covers") {
		t.Fatalf("embedded cover %q", embedded)
	}
	check := func(want string, parsed int) {
		t.Helper()
		l := New(data, data)
		l.Load([]string{music})
		res := scan(t, l, music)
		if got := track(t, res.Tracks, "a").Cover; got != want || res.Parsed != parsed {
			t.Errorf("cover %q, parsed %d; want %q, %d", got, res.Parsed, want, parsed)
		}
		if again := scan(t, l, music); again.Changed || again.Parsed != 0 {
			t.Errorf("unchanged: changed %v, parsed %d", again.Changed, again.Parsed)
		}
	}
	write(t, folder, pngData(t))
	check(folder, 0)
	writeWAV(t, b, map[string][]string{taglib.Album: {"B"}})
	check(embedded, 1)
	if err := os.Remove(b); err != nil {
		t.Fatal(err)
	}
	check(folder, 0)
	if err := os.Remove(folder); err != nil {
		t.Fatal(err)
	}
	check(embedded, 0)
}

func TestScanSameAlbumNameDifferentArtists(t *testing.T) {
	music, data := t.TempDir(), t.TempDir()
	art := map[string][]byte{"a": pngData(t)}
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, 3, 3))); err != nil {
		t.Fatal(err)
	}
	art["b"] = b.Bytes()
	// The untagged album artist must not reuse the old shared picture either.
	art["c"] = b.Bytes()
	for artist, picture := range art {
		path := filepath.Join(music, artist+".wav")
		tags := map[string][]string{taglib.Album: {"Hits"}, taglib.Artist: {artist}}
		if artist != "c" {
			tags[taglib.AlbumArtist] = []string{artist}
		}
		writeWAV(t, path, tags)
		if err := taglib.WriteImage(path, picture); err != nil {
			t.Fatal(err)
		}
	}
	l := New(data, data)
	check := func(res Result) {
		t.Helper()
		for artist, picture := range art {
			path := track(t, res.Tracks, artist).Cover
			if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, picture) {
				t.Errorf("wrong art for %s at %q: %v", artist, path, err)
			}
		}
	}
	check(scan(t, l, music))
	// Simulate the v2 cache shared by both artists before the fix.
	shared := newCovers(l.coverDir).fromTags(music+"\x01hits", func() ([]byte, string) { return art["a"], "image/png" })
	for i := range l.entries {
		l.entries[i].Cover = shared
	}
	write(t, filepath.Join(music, "cover.png"), pngData(t))
	check(scan(t, l, music))
	if again := scan(t, l, music); again.Parsed != 0 || again.Changed {
		t.Errorf("unchanged: changed %v, parsed %d", again.Changed, again.Parsed)
	}
}

func TestScanLegacyFolderCover(t *testing.T) {
	music, data := t.TempDir(), t.TempDir()
	path := filepath.Join(music, "a.wav")
	writeWAV(t, path, map[string][]string{taglib.Album: {"A"}})
	if err := taglib.WriteImage(path, pngData(t)); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	// The old v2 index kept only the winning folder cover.
	l := New(data, data)
	old := entry{Path: path, Title: "a", Album: "A", Size: st.Size(), ModifiedMs: st.ModTime().UnixMilli(), Cover: filepath.Join(music, "cover.png")}
	if err := writeIndex(l.indexPath, []entry{old}); err != nil {
		t.Fatal(err)
	}
	l.Load([]string{music})
	if got := track(t, scan(t, l, music).Tracks, "a").Cover; filepath.Dir(got) != filepath.Join(data, "covers") {
		t.Errorf("recovered cover %q", got)
	}
	if again := scan(t, l, music); again.Parsed != 0 || again.Changed {
		t.Errorf("unchanged: changed %v, parsed %d", again.Changed, again.Parsed)
	}
}
