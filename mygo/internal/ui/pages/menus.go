package pages

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playlists"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// menu is a menu of what can be done with a song, an album, an artist or a
// playlist: what it is about, then its items in groups.
type menu struct {
	title, subtitle, cover string
	round                  bool
	groups                 [][]menuEntry
	// more brings groups to add at moreAt once the menu shows, and the ids
	// of the items to hide.
	more   func(done func(groups [][]menuEntry, hide []string))
	moreAt int
}

type menuEntry struct {
	id          string // of a built-in item, which a plugin may hide
	icon, label string
	danger      bool
	checked     bool // the one chosen of several
	disabled    bool
	do          func()
	sub         []menuEntry
	split       bool // a line after the first of the items loaded
	// load brings the items of a submenu that are read as it opens.
	load func(done func([]menuEntry, error))
}

// contextMenu opens a menu where target is clicked with the secondary button.
// held is whether it is open, while which target looks as under the pointer.
func (p *Pages) contextMenu(target ui.Element, build func() menu) (held func() bool) {
	open := ui.NewSignal(false)
	m := ui.ContextMenuBase(target, open)
	m.Popup(func(panel ui.Element) {
		p.fillMenu(m, panel, widget.AtPointerShift(panel), build())
	}, widget.AtPointer)
	return open.Get
}

// SongMenu opens the menu of the song that song gives where target is clicked
// with the secondary button, for what is outside the pages.
func (p *Pages) SongMenu(target ui.Element, song func() *model.Track) (held func() bool) {
	return p.contextMenu(target, func() menu {
		if t := ui.Untrack(song); t != nil {
			return p.trackMenu(t)
		}
		return menu{}
	})
}

// SongMenuItems adds the same song actions to an already open menu.
func (p *Pages) SongMenuItems(m *ui.MenuParts, t *model.Track) {
	p.menuItems(m, p.trackMenu(t))
}

// buttonMenu opens a menu below button as it is pressed.
func (p *Pages) buttonMenu(button ui.Element, build func() menu) {
	m := button.MenuBase(ui.NewSignal(false))
	m.Popup(func(panel ui.Element) {
		spec := build()
		p.fillMenu(m, panel, widget.BelowButtonShift(panel, button, spec.height()), spec)
	}, widget.BelowButton)
}

// height is how high the menu is before more comes.
func (spec menu) height() float32 {
	rows, groups := 0, 0
	for _, g := range spec.groups {
		if len(g) > 0 {
			rows += len(g)
			groups++
		}
	}
	if spec.title == "" {
		groups--
	}
	return widget.MenuHeight(rows, max(groups, 0), spec.title != "")
}

func (p *Pages) fillMenu(m *ui.MenuParts, panel ui.Element, shift s.Attr, spec menu) {
	widget.MenuPanel(panel, shift, func() { p.menuItems(m, spec) })
}

func (p *Pages) menuItems(m *ui.MenuParts, spec menu) {
	if spec.title != "" {
		radius := float32(6)
		if spec.round {
			radius = 18
		}
		widget.MenuHeader(func(side, _ float32) { widget.Cover(p.Artwork, spec.cover, side, radius) }, spec.title, spec.subtitle)
	}
	if spec.more == nil {
		p.menuGroups(m, spec.groups, spec.title != "")
		return
	}
	type extra struct {
		groups [][]menuEntry
		hide   []string
	}
	more := ui.NewSignalFunc[*extra](nil, nil)
	spec.more(func(groups [][]menuEntry, hide []string) { more.Set(&extra{groups, hide}) })
	ui.Dynamic(func() {
		x := more.Get()
		if x == nil {
			p.menuGroups(m, spec.groups, spec.title != "")
			return
		}
		var base [][]menuEntry
		for _, g := range spec.groups {
			base = append(base, slices.DeleteFunc(slices.Clone(g), func(e menuEntry) bool { return e.id != "" && slices.Contains(x.hide, e.id) }))
		}
		at := min(max(spec.moreAt, 0), len(base))
		groups := append(append(slices.Clone(base[:at]), x.groups...), base[at:]...)
		p.menuGroups(m, groups, spec.title != "")
	})
}

func (p *Pages) menuGroups(m *ui.MenuParts, groups [][]menuEntry, header bool) {
	first := true
	for _, group := range groups {
		if len(group) == 0 {
			continue
		}
		if !first || header {
			widget.MenuLine(m.Separator())
		}
		first = false
		for _, e := range group {
			p.menuEntry(m, e)
		}
	}
}

func (p *Pages) menuEntry(m *ui.MenuParts, e menuEntry) {
	row := widget.MenuRow{Icon: e.icon, Label: e.label, Danger: e.danger, Checked: e.checked, Disabled: e.disabled}
	if len(e.sub) == 0 && e.load == nil {
		widget.MenuItem(m.Item(), row).OnClick(e.do)
		return
	}
	if e.load == nil {
		widget.Submenu(m, row, widget.MenuHeight(len(e.sub), 0, false), func(sub *ui.MenuParts, _ func(float32)) {
			p.menuGroups(sub, [][]menuEntry{e.sub}, false)
		})
		return
	}
	widget.Submenu(m, row, 0, func(sub *ui.MenuParts, height func(float32)) {
		type answer struct {
			items []menuEntry
			err   error
		}
		got := ui.NewSignalFunc[*answer](nil, nil)
		e.load(func(items []menuEntry, err error) { got.Set(&answer{items, err}) })
		ui.Dynamic(func() {
			a := got.Get()
			groups := [][]menuEntry{{{label: l10n.StateLoading(), do: func() {}}}}
			switch {
			case a == nil:
			case a.err != nil:
				groups[0][0].label = l10n.StateCouldNotLoad()
			case e.split && len(a.items) > 1:
				groups = [][]menuEntry{a.items[:1], a.items[1:]}
			default:
				groups[0] = a.items
			}
			height(menu{groups: groups}.height())
			p.menuGroups(sub, groups, false)
		})
	})
}

// trackMenu is the menu of a song. The songs of the computer cannot be liked
// or put in a playlist: only a source can.
func (p *Pages) trackMenu(t *model.Track) menu { return p.trackMenuIn(t, "") }

// trackMenuIn is the menu of a song shown in the playlist id, which it is
// not offered to be added to again.
func (p *Pages) trackMenuIn(t *model.Track, in string) menu {
	go_ := func(r navigation.Route) func() { return func() { p.open(r) } }
	var places []menuEntry
	if t.Album.ID != "" && p.links.Can(t.Source, "album") {
		places = append(places, menuEntry{id: "album", icon: "music", label: l10n.ViewAlbum(), do: go_(navigation.Route{Page: navigation.Album, ID: t.Album.ID, Source: t.Source})})
	}
	var artists []menuEntry
	for _, a := range t.Artists {
		if a.ID != "" && p.links.Can(t.Source, "artist") {
			artists = append(artists, menuEntry{icon: "user", label: a.Name, do: go_(navigation.Route{Page: navigation.Artist, ID: a.ID, Source: t.Source})})
		}
	}
	switch len(artists) {
	case 0:
	case 1:
		places = append(places, menuEntry{id: "artist", icon: "user", label: l10n.ViewArtist(), do: artists[0].do})
	default:
		places = append(places, menuEntry{id: "artist", icon: "user", label: l10n.ViewArtist(), sub: artists})
	}
	if remoteSource(t.Source) && p.Content != nil {
		if p.Content.SourceCan(t.Source, "similar") {
			places = append(places, p.similarEntry(t))
		}
		if p.canDislike(t) {
			places = append(places, p.dislikeEntry(t))
		}
	}
	return menu{
		title: t.Title, subtitle: t.ArtistNames(), cover: t.Cover,
		more: p.pluginEntries(t, in), moreAt: 3,
		groups: [][]menuEntry{
			{
				{id: "play", icon: "play", label: l10n.ActionPlay(), do: func() { p.Playback.PlayTrack(t) }},
				{id: "next", icon: "next", label: l10n.MenuPlayNext(), do: func() {
					p.Playback.PlayNext(t)
					p.Notify(l10n.MenuAddedNext())
				}},
				{id: "queue", icon: "queue", label: l10n.MenuAddToQueue(), do: func() {
					p.Playback.Enqueue(t)
					p.Notify(l10n.MenuAddedToQueue())
				}},
			},
			p.sourceEntries(t, in),
			places,
		},
	}
}

// sourceEntries are what a song's source can do with it: like it, put it in
// a playlist.
func (p *Pages) sourceEntries(t *model.Track, in string) []menuEntry {
	if !remoteSource(t.Source) || p.Content == nil {
		return nil
	}
	can := func(op string) bool { return p.Content.SourceCan(t.Source, op) }
	var out []menuEntry
	if can("like") {
		liked := p.Likes.Has(t.Key())
		icon, label := "heart", l10n.ActionLike()
		if liked {
			icon, label = "heart-filled", l10n.ActionUnlike()
		}
		out = append(out, menuEntry{id: "like", icon: icon, label: label, do: func() { p.Likes.Toggle(t.Key()) }})
	}
	if can("addToPlaylist") && (can("createPlaylist") || !p.noPlaylistFor(t, in)) {
		out = append(out, menuEntry{id: "addToPlaylist", icon: "plus", label: l10n.MenuAddToPlaylist(), split: can("createPlaylist"), load: func(done func([]menuEntry, error)) {
			p.Playlists.Of(t.Source, func(list []model.Playlist, err error) {
				if err != nil {
					done(nil, err)
					return
				}
				var items []menuEntry
				if can("createPlaylist") {
					items = append(items, menuEntry{icon: "plus", label: l10n.MenuCreatePlaylist(), do: func() { p.newList.ask(t) }})
				}
				for _, pl := range list {
					if p.ownPlaylist(pl) && pl.ID != in {
						items = append(items, menuEntry{icon: "music", label: pl.Name, do: func() { p.addTo(pl, t) }})
					}
				}
				done(items, nil)
			})
		}})
	}
	return out
}

// noPlaylistFor reports whether it is known already that no playlist can take
// t.
func (p *Pages) noPlaylistFor(t *model.Track, in string) bool {
	return t.Source == p.Content.Source() && !p.Playlists.Loading().Peek() && p.Playlists.Err().Peek() == nil &&
		!slices.ContainsFunc(p.Playlists.List().Peek(), func(pl model.Playlist) bool { return p.ownPlaylist(pl) && pl.ID != in })
}

// addTo puts t in a playlist of its source.
func (p *Pages) addTo(pl model.Playlist, t *model.Track) {
	p.Content.AddToPlaylist(t, pl.ID, func(err error) {
		if err != nil {
			p.Notify(l10n.Why(err, l10n.ToastAddToPlaylistFailed(pl.Name)))
			return
		}
		p.Playlists.Changed(t.Source, pl.ID)
		p.Notify(l10n.ToastAddedToPlaylist(pl.Name))
	})
}

// similarEntry plays songs like t.
func (p *Pages) similarEntry(t *model.Track) menuEntry {
	return menuEntry{id: "similar", icon: "broadcast", label: l10n.MenuPlaySimilar(), do: func() {
		stays := p.Playback.Staying()
		p.Content.SimilarNow(t, func(list []*model.Track, err error) {
			switch {
			case !stays():
			case err != nil:
				p.Notify(l10n.Why(err, l10n.ToastSimilarFailed()))
			case len(list) == 0:
				p.Notify(l10n.ToastNoSimilar())
			default:
				p.Playback.PlayInOrder(playback.Songs{Tracks: append([]*model.Track{t}, list...),
					Origin: model.Origin{Kind: model.FromPlaylist, Name: l10n.SimilarQueueName(t.Title)}})
			}
		})
	}}
}

// dislikeEntry tells a station to play t less: only a song from one can be
// disliked.
func (p *Pages) dislikeEntry(t *model.Track) menuEntry {
	return menuEntry{id: "dislike", icon: "thumbs-down", label: l10n.MenuDislike(), do: func() { p.dislike(t) }}
}

func (p *Pages) canDislike(t *model.Track) bool {
	st, ok := p.Playback.Station()
	return ok && st.Source == t.Source && p.Content.SourceCan(t.Source, "dislike") && p.Playback.Queued(t)
}

func (p *Pages) dislike(t *model.Track) {
	station := ""
	if st, ok := p.Playback.Station(); ok && st.Source == t.Source {
		station = st.ID
	}
	p.Playback.Skip(t)
	p.Content.Dislike(t, station, func(err error) {
		if err != nil {
			p.Notify(l10n.Why(err, l10n.ToastDislikeFailed(p.Plugins.Plugin(t.Source).Info().Name)))
			return
		}
		p.Notify(l10n.ToastDisliked())
	})
}

// playStation plays a station of a source from the song seed, or from first,
// the songs found before.
func (p *Pages) playStation(source, id, name, seed string, first []*model.Track) {
	play := func(tracks []*model.Track) {
		p.Playback.PlayStation(model.Origin{Source: source, ID: id, Name: name}, tracks)
	}
	if len(first) > 0 {
		play(first)
		return
	}
	if t := p.Playback.Current().Peek(); seed == "" && t != nil && t.Source == source {
		seed = t.ID
	}
	stays := p.Playback.Staying()
	p.Content.Station(source, id, seed, func(tracks []*model.Track, err error) {
		switch {
		case !stays():
		case err != nil:
			p.Notify(l10n.Why(err, l10n.ToastStationOpenFailed(name)))
		case len(tracks) == 0:
			p.Notify(l10n.ToastStationEmpty(name))
		default:
			play(tracks)
		}
	})
}

// albumMenu is the menu of an album. The albums of the computer cannot be
// saved: only a source's can.
func (p *Pages) albumMenu(a *model.Album) menu {
	var more []menuEntry
	if p.canSaveAlbum(a) {
		icon, label := "heart", l10n.ActionSaveAlbum()
		if p.marks.at(albumKey(a), a.Saved).Peek() {
			icon, label = "heart-filled", l10n.ActionUnsave()
		}
		more = append(more, menuEntry{icon: icon, label: label, do: func() { p.toggleSaveAlbum(a) }})
	}
	if a.ArtistID != "" {
		more = append(more, menuEntry{icon: "user", label: l10n.ViewArtist(), do: func() {
			p.open(navigation.Route{Page: navigation.Artist, ID: a.ArtistID, Source: a.Source})
		}})
	}
	return menu{
		title: a.Name, subtitle: a.Artist, cover: a.Cover,
		groups: [][]menuEntry{
			{
				{id: "play", icon: "play", label: l10n.ActionPlay(), do: func() { p.playAlbum(a, false) }},
				{icon: "shuffle", label: l10n.ActionShuffle(), do: func() { p.playAlbum(a, true) }},
			},
			more,
		},
	}
}

// artistMenu is the menu of an artist of the library.
func (p *Pages) artistMenu(a *model.Artist, subtitle string) menu {
	songs := func() playback.Songs {
		work, _ := p.Library.Work(a.ID)
		return playback.Songs{Tracks: work.Songs, Origin: model.Origin{Kind: model.FromLibrary}}
	}
	return menu{
		title: a.Name, subtitle: subtitle, cover: a.Cover, round: true,
		groups: [][]menuEntry{
			{
				{id: "play", icon: "play", label: l10n.ActionPlay(), do: func() { p.Playback.PlayInOrder(songs()) }},
				{icon: "shuffle", label: l10n.ActionShuffle(), do: func() { p.Playback.PlayShuffled(songs()) }},
			},
			{{icon: "user", label: l10n.ViewArtist(), do: func() { p.open(navigation.Route{Page: navigation.Artist, ID: a.ID, Source: a.Source}) }}},
		},
	}
}

// playlistMenu is the menu of a playlist, with meta under its name: save only
// for one of someone else, rename and delete only for one of the user's own,
// as far as the source lets them.
func (p *Pages) playlistMenu(pl model.Playlist, meta string, play, shuffle func()) menu {
	m := menu{
		title: pl.Name, subtitle: meta, cover: pl.Cover,
		groups: [][]menuEntry{{
			{id: "play", icon: "play", label: l10n.ActionPlay(), do: play},
			{icon: "shuffle", label: l10n.ActionShuffle(), do: shuffle},
		}},
	}
	if p.canSavePlaylist(pl) {
		icon, label := "heart", l10n.ActionSavePlaylist()
		if p.Playlists.Saved(pl.Source, pl.ID) {
			icon, label = "heart-filled", l10n.ActionUnsave()
		}
		m.groups = append(m.groups, []menuEntry{{icon: icon, label: label, do: func() { p.toggleSavePlaylist(pl) }}})
	}
	var own []menuEntry
	if p.ownPlaylist(pl) && p.Playlists.Can(pl.Source, playlists.OpRename) {
		own = append(own, menuEntry{icon: "edit", label: l10n.MenuRenamePlaylist(), do: func() { p.asks.rename(pl) }})
	}
	if p.ownPlaylist(pl) && p.Playlists.Can(pl.Source, playlists.OpDelete) {
		own = append(own, menuEntry{icon: "trash", label: l10n.MenuDeletePlaylist(), danger: true, do: func() { p.asks.remove(pl) }})
	}
	if len(own) > 0 {
		m.groups = append(m.groups, own)
	}
	return m
}

// ownPlaylist reports whether a playlist is one the user may change.
func (p *Pages) ownPlaylist(pl model.Playlist) bool { return pl.Mine && !pl.Fixed }

// playlistTrackMenu is the menu of a song of a playlist, which takes it out
// of one of the user's own.
func (p *Pages) playlistTrackMenu(pl model.Playlist, t *model.Track) menu {
	m := p.trackMenuIn(t, pl.ID)
	if p.ownPlaylist(pl) && p.Playlists.Can(pl.Source, playlists.OpRemove) {
		m.groups = append(m.groups, []menuEntry{{id: "remove", icon: "close", label: l10n.MenuRemoveFromList(), danger: true, do: func() {
			p.Playlists.Remove(pl.Source, pl.ID, t, func(err error) {
				if err != nil {
					p.Notify(l10n.Why(err, l10n.RemoveFromListFail()))
					return
				}
				p.Notify(l10n.RemovedFromList())
			})
		}}})
	}
	return m
}

// newList asks for the name of a playlist to make with a song in it.
type newList struct {
	open *ui.Signal[bool]
	with *ui.Signal[*model.Track]
}

func (n *newList) ask(t *model.Track) { n.with.Set(t); n.open.Set(true) }

// newListDialog is the dialog of newList.
func (p *Pages) newListDialog() {
	n := p.newList
	widget.Dialog(n.open, "music", l10n.MenuCreatePlaylist(), func() widget.DialogAction {
		t := ui.Untrack(n.with.Get)
		name := ui.NewSignal("")
		done := func() {
			v := strings.TrimSpace(ui.Untrack(name.Get))
			if v == "" || t == nil {
				return
			}
			n.open.Set(false)
			p.Content.CreatePlaylistWith(t, v, func(err error) {
				if err != nil {
					p.Notify(l10n.Why(err, l10n.ToastCreatePlaylistFailed()))
					return
				}
				p.Playlists.Changed(t.Source, "")
				p.Notify(l10n.ToastPlaylistCreated(v))
			})
		}
		widget.DialogField(name, l10n.MenuPlaylistNamePlaceholder(), widget.NameLimit, done)
		return widget.DialogAction{Label: l10n.MenuCreateAndAdd(), Do: done, Ready: func() bool { return strings.TrimSpace(name.Get()) != "" }}
	})
}

func makeNewList() *newList {
	return &newList{open: ui.NewSignal(false), with: ui.NewSignalFunc[*model.Track](nil, nil)}
}

// menuIcons are the built-in icons a plugin's menu items may show.
var menuIcons = []string{"arrow-left", "arrow-right", "broadcast", "check-circle", "check", "clock", "close", "compass", "edit",
	"grid", "heart-filled", "heart", "home", "info", "library", "mcp", "more", "music", "mute", "next", "pause", "play", "plugin",
	"plus-circle", "plus", "previous", "queue", "repeat", "repeat-one", "search", "settings", "shuffle", "thumbs-down", "trending",
	"user", "volume"}

// pluginEntries brings what t's source adds to its menu, shown in playlist.
func (p *Pages) pluginEntries(t *model.Track, playlist string) func(func([][]menuEntry, []string)) {
	if !remoteSource(t.Source) || p.Content == nil || !p.Content.SourceCan(t.Source, "trackMenu") {
		return nil
	}
	return func(done func([][]menuEntry, []string)) {
		p.Content.TrackMenu(t, playlist, func(m *model.TrackMenu) {
			var items []menuEntry
			for _, e := range m.Items {
				if e.ID == "" || e.Title == "" {
					continue
				}
				icon := e.Icon
				if !slices.Contains(menuIcons, icon) {
					icon = "plugin"
				}
				items = append(items, menuEntry{icon: icon, label: e.Title, danger: e.Danger, do: func() { p.runMenuAction(t, e, playlist) }})
			}
			done([][]menuEntry{items}, m.Hide)
		})
	}
}

// runMenuAction runs an item a plugin added to the menu of t, and does what
// it says.
func (p *Pages) runMenuAction(t *model.Track, e model.MenuEntry, playlist string) {
	stays := p.Playback.Staying()
	p.Content.MenuAction(t, e.ID, playlist, func(r *model.MenuResult, err error) {
		if err != nil {
			p.Notify(l10n.Why(err, l10n.ToastActionFailed(e.Title)))
			return
		}
		if r.Copy != "" && p.Copy != nil {
			p.Copy(r.Copy)
		}
		switch {
		case r.Toast != "":
			p.Notify(r.Toast)
		case r.Copy != "":
			p.Notify(l10n.StateCopied())
		}
		if r.OpenKind != "" && r.OpenID != "" {
			pages := map[string]navigation.Page{"album": navigation.Album, "artist": navigation.Artist, "playlist": navigation.Playlist}
			if page, ok := pages[r.OpenKind]; ok {
				p.open(navigation.Route{Page: page, ID: r.OpenID, Source: t.Source})
			}
		}
		if !stays() {
			return
		}
		var playable []*model.Track
		for _, x := range r.Tracks {
			if !x.Unavailable {
				playable = append(playable, x)
			}
		}
		name := r.Name
		if name == "" {
			name = e.Title
		}
		if r.Station != "" {
			p.playStation(t.Source, r.Station, name, r.Seed, nil)
			return
		}
		if len(playable) > 0 {
			p.Playback.PlayInOrder(playback.Songs{Tracks: playable, Origin: model.Origin{Kind: model.FromPlaylist, Name: name}})
		}
	})
}
