package shell_test

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/playlists"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

var errOffline = errors.New("offline")

// manage is a source of playlists that notes what it is asked.
type manage struct {
	mu                               sync.Mutex
	ops                              map[playlists.Op]bool
	fixed                            bool
	failRename, failDelete, failMove bool
	gate                             chan struct{}
	titles                           []string
	renamed, deleted                 []string
	removed                          []string
	moves                            [][2]int
}

func newManage(titles ...string) *manage {
	return &manage{titles: titles, ops: map[playlists.Op]bool{
		playlists.OpRename: true, playlists.OpDelete: true, playlists.OpRemove: true, playlists.OpMove: true,
	}}
}

func (m *manage) Can(op playlists.Op) bool { m.mu.Lock(); defer m.mu.Unlock(); return m.ops[op] }

func (m *manage) Playlists(context.Context) ([]model.Playlist, error) {
	return []model.Playlist{{ID: "p1", Name: "Mine", Owner: "Tester", Mine: true, Fixed: m.fixed}}, nil
}

func (m *manage) Playlist(_ context.Context, id string) (model.PlaylistDetail, error) {
	d := model.PlaylistDetail{Playlist: model.Playlist{ID: id, Name: "Mine", Owner: "Tester", Mine: true, Fixed: m.fixed}}
	for _, title := range m.titles {
		d.Rows = append(d.Rows, model.PlaylistRow{Track: &model.Track{
			Source: "manage", ID: title, Title: title, Album: model.AlbumRef{Name: "Album"}, Duration: 3 * time.Minute,
		}})
	}
	return d, nil
}

func (m *manage) Rename(_ context.Context, id, name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failRename {
		return errOffline
	}
	m.renamed = append(m.renamed, id+"="+name)
	return nil
}

func (m *manage) Save(context.Context, string, bool) error { return nil }

func (m *manage) Delete(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failDelete {
		return errOffline
	}
	m.deleted = append(m.deleted, id)
	return nil
}

func (m *manage) Remove(_ context.Context, id string, ids []string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.removed = append(m.removed, id+"/"+ids[0])
	return nil
}

func (m *manage) Move(_ context.Context, id string, from, to int) error {
	m.mu.Lock()
	m.moves = append(m.moves, [2]int{from, to})
	gate, fail := m.gate, m.failMove
	m.mu.Unlock()
	if gate != nil {
		<-gate
	}
	if fail {
		return errOffline
	}
	return nil
}

func (m *manage) noted(list *[]string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(*list)
}

// playlistTab opens the library's playlists.
func playlistTab(t *testing.T, src *manage) *window {
	t.Helper()
	w := openWith(t, src)
	if err := w.Click("歌单"); err != nil {
		t.Fatal(err)
	}
	w.until(func() bool { return w.HasExactText("Mine") })
	return w
}

// playlistPage opens the playlist of src.
func playlistPage(t *testing.T, src *manage) *window {
	t.Helper()
	w := playlistTab(t, src)
	if err := w.Click("Mine"); err != nil {
		t.Fatal(err)
	}
	w.until(func() bool { return len(src.titles) == 0 || w.HasExactText(src.titles[0]) })
	w.step(time.Second)
	return w
}

func (w *window) rowTop(title string) float32 {
	w.t.Helper()
	r, ok := w.shown(title)
	if !ok {
		w.t.Fatalf("no %q in %q", title, w.Texts())
	}
	return r.Y
}

func (w *window) order(titles ...string) {
	w.t.Helper()
	for i := 1; i < len(titles); i++ {
		if w.rowTop(titles[i-1]) >= w.rowTop(titles[i]) {
			w.t.Errorf("%q is not above %q", titles[i-1], titles[i])
		}
	}
}

// menu is the items of the menu that shows.
func (w *window) menu() []string {
	var out []string
	for _, a := range w.AccessAll() {
		if a.Role == ui.RoleMenuItem {
			out = append(out, a.Name)
		}
	}
	return out
}

// choose clicks an item of the menu that shows.
func (w *window) choose(label string) {
	w.t.Helper()
	if !slices.Contains(w.menu(), label) {
		w.t.Fatalf("no %q in the menu %q", label, w.menu())
	}
	if err := w.Click(label); err != nil {
		w.t.Fatal(err)
	}
	w.step(300 * time.Millisecond)
}

func TestWithoutASourceThereAreNoPlaylists(t *testing.T) {
	w := open(t)
	if err := w.Click("歌单"); err != nil {
		t.Fatal(err)
	}
	w.step(time.Second)
	if !w.HasText("还没有歌单") {
		t.Errorf("the playlists tab shows %q", w.Texts())
	}
	// As on Flutter's empty pages, the message is a little above the middle of
	// the window below 140, the header included.
	title, _ := w.shown("还没有歌单")
	button, _ := w.shown("去搜索")
	free := height - 140 - (button.Y + button.H - title.Y)
	if want := 140 + 0.35*free; math.Abs(float64(title.Y-want)) > 2 {
		t.Errorf("the message is %v down, want %v", title.Y, want)
	}
}

func TestPlaylistMenuRenamesAndDeletesOnlyWhatItMay(t *testing.T) {
	src := newManage("Alpha")
	w := playlistTab(t, src)
	open := func() []string {
		if err := w.RightClick("Mine"); err != nil {
			t.Fatal(err)
		}
		w.step(300 * time.Millisecond)
		defer func() { w.Key(0, ui.KeyEscape); w.step(300 * time.Millisecond) }()
		return w.menu()
	}
	if m := open(); !slices.Contains(m, "重命名歌单") || !slices.Contains(m, "删除歌单") {
		t.Errorf("the menu is %q", m)
	}
	src.mu.Lock()
	delete(src.ops, playlists.OpRename)
	delete(src.ops, playlists.OpDelete)
	src.mu.Unlock()
	if m := open(); slices.Contains(m, "重命名歌单") || slices.Contains(m, "删除歌单") {
		t.Errorf("the source cannot, and the menu is %q", m)
	}

	fixed := newManage("Alpha")
	fixed.fixed = true
	w = playlistTab(t, fixed)
	if m := open(); slices.Contains(m, "重命名歌单") {
		t.Errorf("a fixed playlist's menu is %q", m)
	}
}

func TestRenameDialogRenamesThePlaylist(t *testing.T) {
	src := newManage("Alpha")
	w := playlistPage(t, src)
	if err := w.Click("更多"); err != nil {
		t.Fatal(err)
	}
	w.step(300 * time.Millisecond)
	w.choose("重命名歌单")
	for range len("Mine") {
		w.Key(0, ui.KeyBackspace)
	}
	w.Type("Renamed")
	if err := w.Click("确定"); err != nil {
		t.Fatal(err)
	}
	w.until(func() bool { return len(src.noted(&src.renamed)) > 0 && w.HasExactText("Renamed") })
	if got := src.noted(&src.renamed); got[0] != "p1=Renamed" {
		t.Errorf("renamed %q", got)
	}
}

func TestDeleteAsksFirstAndHeedsTheSource(t *testing.T) {
	src := newManage("Alpha")
	w := playlistPage(t, src)
	ask := func() {
		t.Helper()
		if err := w.Click("更多"); err != nil {
			t.Fatal(err)
		}
		w.step(300 * time.Millisecond)
		w.choose("删除歌单")
		if !w.HasText("删除「Mine」？") {
			t.Fatalf("no question in %q", w.Texts())
		}
	}
	confirm := func() {
		t.Helper()
		// The dialog's button, not the menu's item, which has closed.
		if err := w.Click("删除歌单"); err != nil {
			t.Fatal(err)
		}
		w.step(300 * time.Millisecond)
	}

	ask()
	if err := w.Click("取消"); err != nil {
		t.Fatal(err)
	}
	w.step(300 * time.Millisecond)
	if len(src.noted(&src.deleted)) != 0 {
		t.Fatal("deleted after a cancel")
	}

	src.mu.Lock()
	src.failDelete = true
	src.mu.Unlock()
	ask()
	confirm()
	w.until(func() bool { return w.HasText("没能删除歌单") })
	if !w.HasExactText("Alpha") {
		t.Errorf("left the playlist that was not deleted: %q", w.Texts())
	}

	src.mu.Lock()
	src.failDelete = false
	src.mu.Unlock()
	ask()
	confirm()
	w.until(func() bool { return len(src.noted(&src.deleted)) == 1 && !w.HasExactText("Alpha") })
	if !w.HasText("还没有歌单") {
		t.Errorf("after the delete the window shows %q", w.Texts())
	}
}

// drag drags a row by dy, from the grip at its end.
func (w *window) drag(title string, dy float32) {
	from := w.middle(title)
	for _, a := range w.AccessAll() {
		if b := a.Bounds; a.Name == title && b.W > 400 {
			from = ui.Point{X: b.X + b.W - 26, Y: b.Y + b.H/2}
		}
	}
	w.Drag(from, ui.Point{X: from.X, Y: from.Y + dy})
	w.step(600 * time.Millisecond)
}

func TestDragMovesASongToWhereItIsLet(t *testing.T) {
	src := newManage("Alpha", "Beta", "Gamma", "Delta")
	w := playlistPage(t, src)
	w.order("Alpha", "Beta", "Gamma", "Delta")
	w.drag("Alpha", 140)
	w.until(func() bool { src.mu.Lock(); defer src.mu.Unlock(); return len(src.moves) == 1 })
	w.step(time.Second)
	if src.moves[0] != [2]int{0, 2} {
		t.Errorf("moved %v", src.moves)
	}
	w.order("Beta", "Gamma", "Alpha", "Delta")
}

func TestNoDragWhileSortedOrSearched(t *testing.T) {
	src := newManage("Alpha", "Beta", "Gamma")
	w := playlistPage(t, src)
	if err := w.Click("标题 A-Z"); err != nil {
		t.Fatal(err)
	}
	w.step(300 * time.Millisecond)
	w.drag("Alpha", 140)
	if err := w.Click("默认"); err != nil {
		t.Fatal(err)
	}
	w.step(300 * time.Millisecond)
	if err := w.Focus("在歌单内搜索"); err != nil {
		t.Fatal(err)
	}
	w.Type("a")
	w.step(300 * time.Millisecond)
	w.drag("Alpha", 140)
	src.mu.Lock()
	defer src.mu.Unlock()
	if len(src.moves) != 0 {
		t.Errorf("moved %v", src.moves)
	}
}

func TestFailedMoveGoesBack(t *testing.T) {
	src := newManage("Alpha", "Beta", "Gamma")
	src.gate, src.failMove = make(chan struct{}), true
	w := playlistPage(t, src)
	w.drag("Alpha", 84)
	w.step(400 * time.Millisecond)
	w.order("Beta", "Alpha", "Gamma")
	close(src.gate)
	w.until(func() bool { return w.HasText("没能调整歌曲顺序") })
	w.step(400 * time.Millisecond)
	w.order("Alpha", "Beta", "Gamma")
}

func TestPlaylistHasNoChoosingOfMany(t *testing.T) {
	src := newManage("Alpha", "Beta")
	w := playlistPage(t, src)
	for _, label := range []string{"选择", "完成", "加入播放队列"} {
		if _, ok := w.AccessNamed(label); ok {
			t.Errorf("shows %q", label)
		}
	}
	w.ClickAt(w.middle("Alpha"))
	w.step(300 * time.Millisecond)
	if w.engine.loaded != "" || len(src.noted(&src.removed)) != 0 || w.HasText("已选") {
		t.Error("a click did something")
	}
}

func TestRowMenuRemovesOneSong(t *testing.T) {
	src := newManage("Alpha", "Beta")
	w := playlistPage(t, src)
	if err := w.RightClick("Beta"); err != nil {
		t.Fatal(err)
	}
	w.step(300 * time.Millisecond)
	w.choose("从歌单中删除")
	w.until(func() bool { return !w.HasExactText("Beta") })
	if got := src.noted(&src.removed); len(got) != 1 || got[0] != "p1/Beta" || !w.HasExactText("Alpha") {
		t.Errorf("removed %q, shows %q", got, w.Texts())
	}
}

func TestPlaylistPlaysFromItsPage(t *testing.T) {
	src := newManage("Alpha", "Beta")
	w := playlistPage(t, src)
	at := w.middle("Beta")
	w.ClickCount(at, 1)
	w.ClickCount(at, 2)
	w.step(time.Second)
	if c := w.playback.Current().Peek(); c == nil || c.Title != "Beta" {
		t.Fatalf("a double click plays %v", c)
	}
	if o := w.playback.Origin().Peek(); o.Kind != model.FromPlaylist || o.Name != "Mine" {
		t.Errorf("plays from %+v", o)
	}
}

// The songs show down to the bottom of the window: Flutter's list pads its
// end with room the rows scroll in, and makes rows down to its edge.
func TestPlaylistRowsReachTheBottom(t *testing.T) {
	titles := make([]string, 30)
	for i := range titles {
		titles[i] = fmt.Sprintf("Track %02d", i+1)
	}
	w := playlistPage(t, newManage(titles...))
	img := w.Image()
	scale := float32(img.Bounds().Dy()) / height
	bright := 0
	for y := int((height - 45) * scale); y < int((height-25)*scale); y++ { // above the fade
		for x := int(width * 0.38 * scale); x < int(width/2*scale); x++ { // the titles
			if r, g, b, _ := img.At(x, y).RGBA(); r>>8 > 150 && g>>8 > 150 && b>>8 > 150 {
				bright++
			}
		}
	}
	if bright == 0 {
		t.Error("no song shows just above the bottom of the window")
	}
}

// The cards of the artists show down to the bottom of the window, as the
// songs do.
func TestArtistRowsReachTheBottom(t *testing.T) {
	w := open(t)
	for _, t := range w.app.Library.Tracks().Peek() {
		w.likes.Toggle(t.Key())
	}
	if err := w.Click("艺人"); err != nil {
		t.Fatal(err)
	}
	w.step(time.Second)
	img := w.Image()
	scale := float32(img.Bounds().Dy()) / height
	bright := 0
	// Taller than the room between two rows of cards, as wide as the first
	// card: brighter than the ground there is a card.
	for y := int((height - 40) * scale); y < int(height*scale); y++ {
		for x := int(112 * scale); x < int(300*scale); x++ {
			if r, g, b, _ := img.At(x, y).RGBA(); max(r, g, b)>>8 > 14 {
				bright++
			}
		}
	}
	if bright == 0 {
		t.Errorf("no artist shows just above the bottom of the window: %q", w.Texts())
	}
}

// The playlist's buttons are as tall as the album's, as in Flutter.
func TestPlaylistButtonsAreTall(t *testing.T) {
	w := playlistPage(t, newManage("One"))
	for _, label := range []string{"播放", "随机播放", "更多"} {
		if r, ok := w.shown(label); !ok || r.H != 48 {
			t.Errorf("%s is %v", label, r)
		}
	}
}

// Deleted with no page before it, as when the app began on it, a playlist
// leaves for the library and not for a page that is empty.
func TestDeletingThePlaylistTheAppBeganAt(t *testing.T) {
	src := newManage("Alpha")
	w := playlistPage(t, src)
	nav := w.app.Navigation
	nav.Restart(nav.Route().Peek())
	w.step(300 * time.Millisecond)
	w.click("更多")
	w.choose("删除歌单")
	w.click("删除歌单")
	w.until(func() bool { return len(src.noted(&src.deleted)) == 1 && !w.HasExactText("Alpha") })
	if at := nav.Route().Peek(); at != nav.Library() || nav.CanBack() {
		t.Errorf("is at %+v", at)
	}
}
