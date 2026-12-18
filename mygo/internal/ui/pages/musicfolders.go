package pages

import (
	"cmp"
	"math"
	"path/filepath"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

type musicFolder struct {
	path, name, cover string
	tracks            []*model.Track
}

// musicFolders groups indexed files by their first directory below a music
// root. Files directly in a root have their own entry. When roots overlap, a
// track belongs to the most specific root, so it does not appear twice.
func musicFolders(roots []string, tracks []*model.Track) []musicFolder {
	roots = slices.Clone(roots)
	for i, root := range roots {
		roots[i] = filepath.Clean(root)
	}
	slices.SortFunc(roots, func(a, b string) int { return cmp.Compare(len(b), len(a)) })
	byPath := map[string]*musicFolder{}
	for _, t := range tracks {
		if t == nil || remoteSource(t.Source) {
			continue
		}
		for _, root := range roots {
			rel, err := filepath.Rel(root, t.ID)
			if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				continue
			}
			path := root
			if first, _, nested := strings.Cut(rel, string(filepath.Separator)); nested {
				path = filepath.Join(root, first)
			}
			f := byPath[path]
			if f == nil {
				f = &musicFolder{path: path, name: filepath.Base(path)}
				byPath[path] = f
			}
			f.tracks = append(f.tracks, t)
			break
		}
	}
	folders := make([]musicFolder, 0, len(byPath))
	for _, f := range byPath {
		slices.SortFunc(f.tracks, func(a, b *model.Track) int { return cmp.Compare(a.ID, b.ID) })
		for _, t := range f.tracks {
			if t.Cover != "" {
				f.cover = t.Cover
				break
			}
		}
		folders = append(folders, *f)
	}
	slices.SortFunc(folders, func(a, b musicFolder) int {
		return cmp.Or(model.CompareText(a.name, b.name), cmp.Compare(a.path, b.path))
	})
	return folders
}

func (f musicFolder) songs() playback.Songs {
	return playback.Songs{Tracks: f.tracks, Origin: model.Origin{Kind: model.FromFolder, Name: f.name, ID: f.path, Source: model.SourceLocal}}
}

func (l *Library) folderGrid() {
	scroll := l.scrolls.at("library/folders")
	grid := ui.ScrollView().TrackScroll(scroll).Scrollbars(false)
	width := grid.Size()
	card := func() float32 { return float32(math.Floor(float64((laidWidth(width) - 80 - 3*16) / 4))) }
	grid.Style(s.Size(s.Fill)).Children(func() {
		ui.Row().Style(s.Wrap(true), s.Gap(16), s.Padding(8, 40, 120)).Children(func() {
			ui.For(l.folders.Get, func(f musicFolder) string { return f.path + "\x00" + f.cover }, func(f musicFolder) {
				current := func() musicFolder {
					for _, now := range l.folders.Peek() {
						if now.path == f.path {
							return now
						}
					}
					return musicFolder{}
				}
				open := func() { l.open(navigation.Route{Page: navigation.Folder, ID: f.path, Source: model.SourceLocal}) }
				play := func() { l.Playback.PlayInOrder(current().songs()) }
				shuffle := func() { l.Playback.PlayShuffled(current().songs()) }
				subtitle := func() string {
					now := current()
					return l10n.TrackCountShort(len(now.tracks)) + " · " + filepath.Dir(now.path)
				}
				l.collectionCard(f.name, f.cover, subtitle, card, open, play, func() menu {
					return menu{title: f.name, subtitle: subtitle(), cover: f.cover, groups: [][]menuEntry{{
						{icon: "play", label: l10n.ActionPlay(), do: play},
						{icon: "shuffle", label: l10n.ActionShuffle(), do: shuffle},
					}}}
				})
			})
		})
		edgeFade(scroll)
	})
}

func (l *Library) folder(id string) {
	detail := ui.NewMemoFunc(func() *model.PlaylistDetail {
		if !l.showFolders() {
			return nil
		}
		for _, f := range l.folders.Get() {
			if f.path != id {
				continue
			}
			d := &model.PlaylistDetail{Playlist: model.Playlist{Name: f.name, Cover: f.cover, Count: len(f.tracks)}}
			for _, t := range f.tracks {
				d.Rows = append(d.Rows, model.PlaylistRow{Track: t})
			}
			return d
		}
		return nil
	}, nil)
	ui.DynamicOn(func() phase {
		d := detail.Get()
		if d == nil {
			return phase{}
		}
		return phase{ready: true}
	}, func(at phase) {
		if !at.ready {
			ui.Column().Style(s.Padding(20, 40), s.Align(s.Start), s.Gap(20)).Children(func() {
				widget.BackButton(l.Navigation.Back)
				notice(l10n.LibraryNoFolders())
			})
			return
		}
		pp := &playlistPage{Pages: l.Pages, source: model.SourceLocal, id: id, folder: true, detail: detail, query: ui.NewSignal(""), order: ui.NewSignal(0), descending: ui.NewSignal(false)}
		pp.view()
	})
}
