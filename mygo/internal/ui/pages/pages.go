package pages

import (
	"github.com/egoist/mygo"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/plugins"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/about"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/artwork"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/library"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/likes"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/mcpserver"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/online"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playlists"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/shortcuts"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/links"
)

// App is what the pages show and control.
type App struct {
	Navigation *navigation.Navigation
	Library    *library.Library
	Playback   *playback.Playback
	Artwork    *artwork.Artwork
	Palettes   *artwork.Palettes
	Likes      *likes.Likes
	Playlists  *playlists.Playlists
	Plugins    *plugins.Manager
	Content    *online.Content
	Caches     Caches
	// Settings are the user's choices; nil in tests that need none.
	Settings *settings.Live
	// Shortcuts are the user's keys; nil in tests that need none.
	Shortcuts *shortcuts.Service
	// Updater checks for updates, and Analytics is the choice of sending
	// anonymous stats; nil in tests that need none.
	Updater   *about.Updater
	Analytics *about.Analytics
	// MCP is the MCP server's setup; nil in tests that need none.
	MCP *mcpserver.Service
	// AppVersion is the version running; LogDir the folder of its log.
	AppVersion, LogDir string
	Notify             func(string) // shows a short message
	System
}

// System is what the pages ask of the computer.
type System struct {
	OpenURL    func(url string)
	OpenPath   func(path string)           // in the file manager
	PickFolder func(done func(dir string)) // done gets "" when cancelled
	PickZip    func(done func(file string))
	Copy       func(text string)
	Post       func(func()) // runs on the main thread
	// NewWebView makes a web view for the window, as for a sign-in page.
	NewWebView func(mygo.WebViewOptions) (*mygo.WebView, error)
	// LoadSearches and SaveSearches keep the recent searches and the results
	// opened from them, newest first.
	LoadSearches func() ([]string, []model.SearchHit)
	SaveSearches func([]string, []model.SearchHit)
}

// Pages are the pages of the window. They last as long as it, and keep where
// the user was on each while another shows.
type Pages struct {
	App
	scrolls  *scrolls
	touchpad touchpad
	library  *Library
	saved    *likes.Likes   // albums saved, by ID
	tabs     map[string]int // the tab chosen on a page, by a key of what it shows

	settingsTab *ui.Signal[settingsTab]
	officialTab *ui.Signal[bool] // the official plugins rather than those installed
	pd          *pluginDialogs
	search      *search
	discover    map[string]discovering // by source
	layouts     map[string][]string    // see layout
	newList     *newList
	asks        *playlistAsks
	marks       *marks
	links       links.Links
	stations    map[string]*ui.Signal[[]*model.Track] // see stationSongs
}

// New returns the pages, each at its top.
func New(app App) *Pages {
	var recent []string
	var hits []model.SearchHit
	if app.LoadSearches != nil {
		recent, hits = app.LoadSearches()
	}
	p := &Pages{App: app, scrolls: newScrolls(256), saved: likes.New(), tabs: map[string]int{},
		settingsTab: ui.NewSignal(tabGeneral), officialTab: ui.NewSignal(false), pd: newPluginDialogs(), search: newSearch(recent, hits), discover: map[string]discovering{}, layouts: map[string][]string{},
		newList: makeNewList(), asks: newPlaylistAsks(), marks: newMarks(), stations: map[string]*ui.Signal[[]*model.Track]{},
		links: links.Links{Navigation: app.Navigation, Content: app.Content}}
	p.library = newLibrary(p)
	p.Playlists.Load()
	p.followSearch()
	return p
}

// View makes the page of a place.
func (p *Pages) View(r navigation.Route) {
	switch r.Page {
	case navigation.Library:
		p.library.View()
	case navigation.Album:
		if remoteSource(r.Source) {
			ui.DynamicOn(p.Content.Revision().Get, func(int) { p.remoteAlbum(r.Source, r.ID) })
			return
		}
		p.album(r.ID)
	case navigation.Artist:
		if remoteSource(r.Source) {
			ui.DynamicOn(p.Content.Revision().Get, func(int) { p.remoteArtist(r.Source, r.ID) })
			return
		}
		p.artist(r.ID)
	case navigation.Coverflow:
		p.coverflow(r.Tab)
	case navigation.Folder:
		p.library.folder(r.ID)
	case navigation.Playlist:
		p.playlist(r.Source, r.ID)
	case navigation.Settings:
		p.settings()
	case navigation.Search:
		p.searchPage()
	case navigation.Home:
		p.homePage()
	case navigation.Discover:
		p.discoverPage()
	case navigation.Profile:
		p.profilePage()
	}
}

// open shows a place, closing Now Playing over it.
func (p *Pages) open(r navigation.Route) {
	p.Navigation.CloseNowPlaying()
	p.Navigation.Go(r)
}

// scrolls keep how far each list was scrolled, by a key of what it shows.
// Those used longest ago are forgotten first.
type scrolls struct {
	limit  int
	states map[string]*ui.ScrollState
	order  []string // the last used last
}

func newScrolls(limit int) *scrolls {
	return &scrolls{limit: limit, states: map[string]*ui.ScrollState{}}
}

// at is the place of the list of a key.
func (m *scrolls) at(key string) *ui.ScrollState {
	if i := slices.Index(m.order, key); i >= 0 {
		m.order = append(slices.Delete(m.order, i, i+1), key)
		return m.states[key]
	}
	state := ui.NewScrollState()
	m.states[key] = state
	m.order = append(m.order, key)
	for len(m.order) > m.limit {
		delete(m.states, m.order[0])
		m.order = m.order[1:]
	}
	return state
}
