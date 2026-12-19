// Package navigation knows which page the window shows.
package navigation

import (
	"github.com/egoist/mygo/ui"
)

// Page is a kind of page.
type Page int

const (
	Library Page = iota
	Search
	Settings
	Album
	Artist
	Playlist
	Coverflow
	Home
	Discover
	Profile
	Folder
)

// The tabs of the library, which Coverflow shows too.
const (
	Songs     = "songs"
	Albums    = "albums"
	Playlists = "playlists"
	Artists   = "artists"
	Folders   = "folders"
)

// Route is a place in the app: a page, and what it shows.
type Route struct {
	Page Page
	Tab  string // of the library and Coverflow
	ID   string // of the album, artist or playlist
	// Source is the online source of the album, artist or playlist; empty
	// of the library.
	Source string
}

// Tab is a part of the Now Playing page.
type Tab int

const (
	Lyrics Tab = iota
	Queue
	Comments
	Similar
)

// Navigation is the way through the app's pages, with the pages gone back
// from to go forward to again. Now Playing opens over the page that shows,
// which stays as it is.
type Navigation struct {
	route      *ui.Signal[Route]
	back       *ui.Signal[bool]
	stack      []Route
	forward    []Route
	nowPlaying *ui.Signal[bool]
	tab        *ui.Signal[Tab]
	libraryTab string
	search     *ui.Signal[int]
}

// DefaultLibrary is where the library opens.
var DefaultLibrary = Route{Page: Library, Tab: Albums}

// New starts at the library.
func New() *Navigation {
	return &Navigation{
		route: ui.NewSignal(DefaultLibrary), back: ui.NewSignal(false), stack: []Route{DefaultLibrary},
		nowPlaying: ui.NewSignal(false), tab: ui.NewSignal(Lyrics), libraryTab: Albums, search: ui.NewSignal(0),
	}
}

// Library is where the library opens: on the tab the user chose.
func (n *Navigation) Library() Route { return Route{Page: Library, Tab: n.libraryTab} }

// SetLibraryTab opens the library on another tab from now on, and shows it
// there if the app is still where it started.
func (n *Navigation) SetLibraryTab(tab string) {
	before := n.Library()
	n.libraryTab = tab
	if len(n.stack) == 1 && n.stack[0] == before {
		n.Replace(n.Library())
	}
}

// Route is the place that shows.
func (n *Navigation) Route() ui.Reader[Route] { return n.route }

// WentBack tells whether the last move went back.
func (n *Navigation) WentBack() ui.Reader[bool] { return n.back }

// Go shows a place, after which Back returns to the one that shows now.
func (n *Navigation) Go(r Route) {
	if r == n.stack[len(n.stack)-1] {
		return
	}
	n.forward = nil
	n.stack = append(n.stack, r)
	n.show(false)
}

// Replace shows a place instead of the one that shows.
func (n *Navigation) Replace(r Route) {
	n.stack[len(n.stack)-1] = r
	n.show(false)
}

// Back returns to the place before.
func (n *Navigation) Back() {
	if len(n.stack) < 2 {
		return
	}
	n.forward = append(n.forward, n.stack[len(n.stack)-1])
	n.stack = n.stack[:len(n.stack)-1]
	n.show(true)
}

// Leave returns to the place before, or goes to the library from the only
// one, as when what it shows is gone.
func (n *Navigation) Leave() {
	if !n.CanBack() {
		n.Replace(n.Library())
		return
	}
	n.Back()
}

// Restart begins at another page, with nowhere to go back or forward to. The
// settings stay open over it.
func (n *Navigation) Restart(at Route) {
	now := n.stack[len(n.stack)-1]
	n.stack, n.forward = []Route{at}, nil
	if now.Page == Settings {
		n.stack = append(n.stack, now)
	}
	n.show(false)
}

// StartAt changes where the app begins, which shows it unless the user went
// on from there already.
func (n *Navigation) StartAt(r Route) {
	if len(n.stack) == 1 && n.stack[0] != r {
		n.Replace(r)
	}
}

// Forward goes again to the place that Back left.
func (n *Navigation) Forward() {
	if len(n.forward) == 0 {
		return
	}
	n.stack = append(n.stack, n.forward[len(n.forward)-1])
	n.forward = n.forward[:len(n.forward)-1]
	n.show(false)
}

// CanBack tells whether there is a place to go back to.
func (n *Navigation) CanBack() bool { return len(n.stack) > 1 }

func (n *Navigation) show(back bool) {
	n.back.Set(back)
	n.route.Set(n.stack[len(n.stack)-1])
}

// NowPlaying is whether Now Playing is open.
func (n *Navigation) NowPlaying() ui.Reader[bool] { return n.nowPlaying }

// Tab is the part of Now Playing that shows.
func (n *Navigation) Tab() ui.Reader[Tab] { return n.tab }

// OpenNowPlaying opens Now Playing at a tab, or goes to the tab when it is
// open.
func (n *Navigation) OpenNowPlaying(t Tab) {
	n.tab.Set(t)
	n.nowPlaying.Set(true)
}

// CloseNowPlaying goes back to the page.
func (n *Navigation) CloseNowPlaying() { n.nowPlaying.Set(false) }

// FocusSearch goes to the search page with its field taking the keys.
func (n *Navigation) FocusSearch() {
	n.CloseNowPlaying()
	if n.route.Peek().Page != Search {
		n.Go(Route{Page: Search})
	}
	n.search.Set(n.search.Peek() + 1)
}

// SearchFocused changes as the search field is asked to take the keys.
func (n *Navigation) SearchFocused() ui.Reader[int] { return n.search }

// Start is the place whose Kind was kept, of those the app begins at; false
// for the library.
func Start(kind string) (Route, bool) {
	switch kind {
	case "/home":
		return Route{Page: Home}, true
	case "/discover":
		return Route{Page: Discover}, true
	}
	return Route{}, false
}

// Kind is the page as the anonymous stats name it, as Flutter's paths: the
// library's tab, never an ID.
func (r Route) Kind() string {
	switch r.Page {
	case Library:
		if r.Tab == "" {
			return "/library"
		}
		return "/library/" + r.Tab
	case Search:
		return "/search"
	case Settings:
		return "/settings"
	case Album:
		return "/album"
	case Artist:
		return "/artist"
	case Playlist:
		return "/playlist"
	case Coverflow:
		return "/coverflow"
	case Home:
		return "/home"
	case Discover:
		return "/discover"
	case Profile:
		return "/profile"
	}
	return "/"
}

// Name is the tab as the stats name it.
func (t Tab) Name() string {
	switch t {
	case Queue:
		return "queue"
	case Comments:
		return "comments"
	case Similar:
		return "similar"
	}
	return "lyrics"
}
