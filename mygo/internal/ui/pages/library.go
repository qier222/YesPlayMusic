// Package pages holds the pages of the app.
package pages

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

const libraryHeader = 122

// Library is the page of the user's music.
type Library struct {
	*Pages
	folders      *ui.Memo[[]musicFolder]
	folderByPath *ui.Memo[map[string]musicFolder]
	songOrder    *ui.Signal[songOrder]
	shelfSort    *ui.Signal[int] // 0 by title, 1 by release
	playlistTab  *ui.Signal[int] // all, created, collected
	shelf        *shelfState
	avatars      *avatars
}

func newLibrary(p *Pages) *Library {
	l := &Library{
		Pages: p,
		folders: ui.NewMemoFunc(func() []musicFolder {
			return musicFolders(p.Library.Folders().Get(), p.Library.Tracks().Get())
		}, nil),
		songOrder:   ui.NewSignal(songOrder{}),
		shelfSort:   ui.NewSignal(1),
		playlistTab: ui.NewSignal(0),
		shelf:       newShelfState(),
		avatars:     &avatars{found: map[string]*ui.Signal[string]{}},
	}
	l.folderByPath = ui.NewMemoFunc(func() map[string]musicFolder {
		folders := l.folders.Get()
		byPath := make(map[string]musicFolder, len(folders))
		for _, f := range folders {
			byPath[f.path] = f
		}
		return byPath
	}, nil)
	return l
}

// tab is the tab that shows.
func (l *Library) tab() string {
	return l.visibleTab(l.Navigation.Route().Get().Tab)
}

// visibleTab resolves a preference for this source without changing it.
func (l *Library) visibleTab(t string) string {
	switch t {
	case navigation.Artists:
		if l.hasArtistTab() {
			return t
		}
	case navigation.Folders:
		if l.showFolders() {
			return t
		}
	case navigation.Songs, navigation.Playlists:
		return t
	}
	return navigation.Albums
}

// View makes the page.
func (l *Library) View() {
	l.keepMine()
	empty := func() bool { return l.mineOf() == model.SourceLocal && len(l.Library.Tracks().Get()) == 0 }
	ui.Show(empty, l.empty, func() {
		ui.Box().Style(s.Size(s.Fill)).Children(func() {
			l.body()
			l.header()
		})
	})
}

func (l *Library) body() {
	come := ui.Animate(&ui.Transition{
		Opacity: true, Pose: true, AfterExits: false,
		Animation: theme.Curve(280*time.Millisecond, theme.EaseOut), ExitDuration: 280 * time.Millisecond,
	})
	type place struct{ tab, source string }
	ui.DynamicOn(func() place { return place{l.tab(), l.mineOf()} }, func(at place) {
		ui.Column().Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(libraryHeader), s.Bottom(0),
			come, s.Enter(s.Opacity(0), s.Y(10)), s.Exit(s.Opacity(0)),
		).Children(func() {
			ui.Show(func() bool { return l.myCount(at.tab) == 0 }, func() { l.nothing(at.tab) }, func() {
				switch at.tab {
				case navigation.Songs:
					l.songs(at.source)
				case navigation.Playlists:
					l.playlistGrid(at.source)
				case navigation.Folders:
					l.folderGrid()
				case navigation.Artists:
					l.artists(at.source)
				default:
					l.albums()
				}
			})
		})
	})
}

// nothing shows a tab without music: that it is still read, why it could not
// be, or that there is none.
func (l *Library) nothing(tab string) {
	ui.Dynamic(func() {
		switch loading, err := l.myState(tab); {
		case err != nil:
			ui.Column().Style(s.Padding(0, 40), s.Align(s.Start)).Children(func() {
				failure(err, l.retryMine)
			})
		case loading && l.mineOf() != model.SourceLocal:
			ui.Column().Style(s.Padding(0, 40), s.Align(s.Start)).Children(func() { notice(l10n.StateLoading()) })
		default:
			l.emptyTab(noMusic(tab))
		}
	})
}

// noMusic says that a tab of the library has nothing.
func noMusic(tab string) string {
	switch tab {
	case navigation.Songs:
		return l10n.LibraryNoSongs()
	case navigation.Playlists:
		return l10n.LibraryNoPlaylists()
	case navigation.Folders:
		return l10n.LibraryNoFolders()
	case navigation.Artists:
		return l10n.LibraryNoArtists()
	}
	return l10n.LibraryNoAlbums()
}

func (l *Library) header() {
	ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Height(libraryHeader)).Children(func() {
		ui.Box().Style(s.Position(s.Absolute), s.Left(40), s.Top(72)).Children(l.tabs)
		ui.Box().Style(s.Position(s.Absolute), s.Right(104), s.Top(77)).Children(func() {
			ui.DynamicOn(l.tab, func(tab string) {
				switch tab {
				case navigation.Songs:
					widget.TextTabs(l.songSorts, func() int { return int(l.songOrder.Get().by) }, l.sortSongs)
				case navigation.Albums:
					widget.TextTabs(func() []widget.TextTab {
						return []widget.TextTab{{Label: l10n.SortTitleAZ()}, {Label: l10n.SortReleased()}}
					},
						l.shelfSort.Get, l.shelfSort.Set)
				case navigation.Playlists:
					widget.TextTabs(func() []widget.TextTab {
						return []widget.TextTab{{Label: l10n.ActionAll()}, {Label: l10n.LibraryCreatedByMe()}, {Label: l10n.LibraryCollected()}}
					}, l.playlistTab.Get, l.playlistTab.Set)
				}
			})
		})
		ui.Box().Style(s.Position(s.Absolute), s.Right(40), s.Top(66)).Children(func() {
			ui.Show(func() bool { return l.tab() != navigation.Folders }, func() {
				widget.IconButton("coverflow", l10n.Coverflow, 40, func() {
					l.open(navigation.Route{Page: navigation.Coverflow, Tab: ui.Untrack(l.tab)})
				})
			})
		})
	})
}

func (l *Library) songSorts() []widget.TextTab {
	o := l.songOrder.Get()
	alpha := func(by songSort, az, za string) widget.TextTab { return alphaTab(az, za, o.by == by && o.descending) }
	return []widget.TextTab{
		{Label: l10n.SortAdded()},
		alpha(byTitle, l10n.SortTitleAZ(), l10n.SortTitleZA()),
		alpha(byArtist, l10n.SortArtistAZ(), l10n.SortArtistZA()),
		alpha(byAlbum, l10n.SortAlbumAZ(), l10n.SortAlbumZA()),
	}
}

// alphaTab is the tab of an order by letter, which says whether it is turned
// round.
func alphaTab(az, za string, descending bool) widget.TextTab {
	if descending {
		return widget.TextTab{Label: za, Others: []string{az}}
	}
	return widget.TextTab{Label: az, Others: []string{za}}
}

// sortSongs orders the songs. Choosing the order by letter that is on turns it
// round.
func (l *Library) sortSongs(i int) {
	o, next := l.songOrder.Peek(), songSort(i)
	if next != byAdded && o.by == next {
		o.descending = !o.descending
	} else {
		o = songOrder{by: next}
	}
	l.songOrder.Set(o)
}

func (l *Library) tabs() {
	at := ui.NewSelector(ui.Reader[string](ui.NewMemo(l.tab)))
	tab := func(t, label string) {
		active := func() bool { return at.Is(t) }
		ui.ButtonBase().Role(ui.RoleTab).Label(label).AccessSelected(active).
			OnClick(func() { l.Navigation.Replace(navigation.Route{Page: navigation.Library, Tab: t}) }).Group().
			Style(s.Height(28), s.Gap(6), s.Align(s.Center)).
			Children(func() {
				ui.Text(label).Style(
					theme.Text(20, 700, theme.Semi), theme.FadeColors, s.TextColor(theme.Faint),
					s.GroupHover(s.TextColor(theme.Muted)),
					s.When(active, s.TextColor(theme.Ink), s.GroupHover(s.TextColor(theme.Ink))),
				)
				ui.Text(func() string { return l.tabCount(t) }).Style(
					theme.Text(13, 700, theme.Body), theme.Digits, s.MarginBottom(2),
					s.TextColor(theme.Faint), s.When(active, s.TextColor(theme.Muted)),
				)
			})
	}
	ui.Row().Role(ui.RoleTabList).Style(s.Gap(28), s.Align(s.Start)).Children(func() {
		tab(navigation.Songs, l10n.TabSongs())
		tab(navigation.Albums, l10n.TabAlbums())
		tab(navigation.Playlists, l10n.TabPlaylists())
		ui.Show(l.hasArtistTab, func() { tab(navigation.Artists, l10n.TabArtists()) })
		ui.Show(l.showFolders, func() { tab(navigation.Folders, l10n.TabFolders()) })
	})
}

func (l *Library) showFolders() bool {
	return l.Settings != nil && l.Settings.On(settings.ShowLibraryFolders) && l.mineOf() == model.SourceLocal
}

// empty shows how the scan goes, or, with nothing found, how to add music.
func (l *Library) empty() {
	title := s.Of(theme.Text(30, 900, theme.Wide), s.TextColor(theme.Ink))
	emptyAt(0, func() {
		ui.Show(l.Library.Scanning().Get, func() {
			ui.Row().Label(l10n.LibraryScanning()).Children(func() {
				ui.Text(strings.TrimRight(l10n.LibraryScanning(), "…")).Style(title)
				cycle := ui.Loop(1200*time.Millisecond, ui.Linear)
				for i := range 3 {
					ui.Text(".").Style(title, ui.LiveOpacity(func() float32 { return dotOpacity(cycle.Get(), i) }))
				}
			})
			ui.Text(func() string { return l10n.TrackCount(l.Library.Scanned().Get()) }).Style(
				theme.Text(14, 500, theme.Body), s.TextColor(theme.Muted), s.MarginTop(12),
				s.When(func() bool { return l.Library.Scanned().Get() == 0 }, s.Opacity(0)),
			)
		}, func() {
			ui.Text(l10n.LibraryEmptyTitle()).Style(title)
			ui.Row().Style(s.MarginTop(24), s.Gap(8)).Children(func() {
				widget.Btn(l10n.SourceAddMusicFolder(), "", widget.BtnM, widget.Primary, nil, false, l.addFolder)
				widget.Btn(l10n.LibraryAddSource(), "", widget.BtnM, widget.Secondary, nil, false, func() {
					l.settingsTab.Set(tabPlugins)
					l.Navigation.Go(navigation.Route{Page: navigation.Settings})
				})
			})
		})
	})
}

// emptyAt places what an empty page says a little above its middle, as if the
// page began 140 down. top is how far down the window the place begins.
func emptyAt(top float32, content func()) {
	ui.Column().Style(s.Size(s.Fill), s.PaddingTop(140-top), s.Align(s.Center)).Children(func() {
		ui.Box().Style(s.Grow(0.35))
		ui.Column().Style(s.Align(s.Center)).Children(content)
		ui.Box().Style(s.Grow(0.65))
	})
}

// emptyTab says a tab has nothing, with a way to find something.
func (l *Library) emptyTab(title string) {
	emptyAt(libraryHeader, func() {
		ui.Text(title).Style(theme.Text(30, 900, theme.Wide), s.TextColor(theme.Ink), s.TextAlign(s.Center))
		ui.Box().Style(s.MarginTop(24)).Children(func() {
			widget.Button(l10n.ActionGoSearch(), func() { l.open(navigation.Route{Page: navigation.Search}) })
		})
	})
}

// dotOpacity fades the dots in one by one, and all out at the end of a cycle.
func dotOpacity(cycle float32, dot int) float32 {
	start := 0.20 + float32(dot)*0.22
	return min(max((cycle-start)/0.12, 0), 1) * min((1-cycle)/0.10, 1)
}

// songs shows all songs, by the month they were added in or by letter.
func (l *Library) songs(source string) {
	timeline := ui.NewMemoFunc(func() *songTimeline {
		return newSongTimeline(l.myTracks(), l.songOrder.Get())
	}, nil)
	ui.Row().Style(s.Height(48), s.NoShrink(true), s.Padding(8, 40, 0), s.Align(s.Center), s.Justify(s.SpaceBetween)).
		Children(func() {
			ui.Row().Style(s.Gap(8)).Children(func() {
				widget.PlayPill(func() { l.Playback.PlayInOrder(l.listed(timeline)) })
				widget.SoftPill("shuffle", l10n.ActionShuffle(), func() { l.Playback.PlayShuffled(l.listed(timeline)) })
			})
			ui.Text(func() string { return l10n.LongDuration(timeline.Get().duration) }).
				Style(theme.Text(13, 600, theme.Body), s.TextColor(theme.Faint))
		})
	ui.DynamicOn(l.songOrder.Get, func(o songOrder) {
		songList{
			timeline: timeline,
			playback: l.Playback,
			artwork:  l.Artwork,
			links:    l.links,
			scroll:   l.scrolls.at("library/" + source + "/songs/" + o.scrollKey()),
			play:     func(index int) { l.Playback.Play(l.listed(timeline), index) },
			liked:    func(t *model.Track) bool { return l.Likes.Has(t.Key()) },
			like:     func(t *model.Track) { l.Likes.Toggle(t.Key()) },
			menu: func(row ui.Element, t *model.Track) func() bool {
				return l.contextMenu(row, func() menu { return l.trackMenu(t) })
			},
		}.view()
	})
}

// listed are the songs of the library in the order of the list, to play.
func (l *Library) listed(t *ui.Memo[*songTimeline]) playback.Songs {
	return playback.Songs{Tracks: ui.Untrack(t.Get).tracks, Origin: model.Origin{Kind: model.FromLibrary}}
}
