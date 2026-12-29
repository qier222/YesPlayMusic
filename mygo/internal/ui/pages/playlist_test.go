package pages

import (
	"slices"
	"strconv"
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

func song(id, title, artist, album string) model.PlaylistRow {
	return model.PlaylistRow{Track: &model.Track{ID: id, Title: title,
		Artists: []model.ArtistRef{{Name: artist}}, Album: model.AlbumRef{Name: album}}}
}

func titles(es []playlistEntry) []string {
	var out []string
	for _, e := range es {
		out = append(out, e.row.Track.Title)
	}
	return out
}

var chinese = playlistEntries([]model.PlaylistRow{
	song("1", "晴天", "周杰伦", "叶惠美"),
	song("2", "夜曲", "周杰伦", "十一月的萧邦"),
	song("3", "安静", "周杰伦", "范特西"),
	song("4", "Banana", "B", "Bravo"),
	song("5", "爱在西元前", "周杰伦", "范特西"),
	song("6", "Apple", "A", "八度空间"),
})

func TestPlaylistSortsChineseByPinyin(t *testing.T) {
	for _, c := range []struct {
		order int
		desc  bool
		want  []string
	}{
		{playlistOwnOrder, false, []string{"晴天", "夜曲", "安静", "Banana", "爱在西元前", "Apple"}},
		{playlistByTitle, false, []string{"爱在西元前", "安静", "Apple", "Banana", "晴天", "夜曲"}},
		{playlistByTitle, true, []string{"夜曲", "晴天", "Banana", "Apple", "安静", "爱在西元前"}},
		// equal albums keep the playlist's order both ways
		{playlistByAlbum, false, []string{"Apple", "Banana", "安静", "爱在西元前", "夜曲", "晴天"}},
		{playlistByAlbum, true, []string{"晴天", "夜曲", "安静", "爱在西元前", "Banana", "Apple"}},
	} {
		if got := titles(orderPlaylist(chinese, "", c.order, c.desc)); !slices.Equal(got, c.want) {
			t.Errorf("order %d desc %v: %v, want %v", c.order, c.desc, got, c.want)
		}
	}
}

func TestPlaylistSearchIgnoresCaseAndSpaces(t *testing.T) {
	if got := titles(orderPlaylist(chinese, "  bravo ", playlistOwnOrder, false)); !slices.Equal(got, []string{"Banana"}) {
		t.Errorf("by album: %v", got)
	}
	if got := titles(orderPlaylist(chinese, "a", playlistByTitle, false)); !slices.Equal(got, []string{"Apple", "Banana"}) {
		t.Errorf("by title, sorted: %v", got)
	}
	if got := orderPlaylist(chinese, "周杰伦", playlistOwnOrder, false); len(got) != 4 {
		t.Errorf("by artist: %d songs", len(got))
	}
}

func TestSameSongTwiceHasTwoKeys(t *testing.T) {
	es := playlistEntries([]model.PlaylistRow{song("1", "同名", "a", ""), song("1", "同名", "a", "")})
	if es[0].key == es[1].key {
		t.Fatalf("both rows have key %q", es[0].key)
	}
}

func BenchmarkOrderPlaylist(b *testing.B) {
	rows := make([]model.PlaylistRow, 5000)
	for i := range rows {
		id := strconv.Itoa(i * 3389 % 5000)
		rows[i] = song(id, "音乐中国"+id, "测试", "专辑")
	}
	es := playlistEntries(rows)
	b.ReportAllocs()
	for b.Loop() {
		orderPlaylist(es, "", playlistByTitle, false)
	}
}

func TestPlaylistKeepsSourcePlacesAndStableTies(t *testing.T) {
	var rows []model.PlaylistRow
	for _, name := range []string{"", "音乐", "10", "Apple", "重庆", "2", " apple ", "Apple", "APPLE", "Ångström", ""} {
		rows = append(rows, song(name, name, "", name))
	}
	es := playlistEntries(rows)
	original := slices.Clone(es)
	for _, desc := range []bool{false, true} {
		want := slices.Clone(original)
		slices.SortStableFunc(want, func(a, b playlistEntry) int {
			c := model.CompareText(a.row.Track.Title, b.row.Track.Title)
			if desc {
				return -c
			}
			return c
		})
		for _, order := range []int{playlistByTitle, playlistByAlbum} {
			got := orderPlaylist(es, "", order, desc)
			for i, e := range want {
				if got[i].key != e.key || got[i].place != e.place || got[i].row.Track != e.row.Track || es[i].key != original[i].key {
					t.Fatalf("order=%d descending=%v row=%d: got %q at %d, want %q at %d", order, desc, i, got[i].key, got[i].place, e.key, e.place)
				}
			}
		}
	}
}
