package pages

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// modes are cards that start something: the first two large, the rest in
// rows of three.
func (p *Pages) modes(source string, modes []model.Mode) {
	heroes := modes[:min(2, len(modes))]
	ui.Row().Style(s.Height(modeHeroH), s.NoShrink(true), s.Width(s.Fill)).Children(func() {
		for i, m := range heroes {
			if i > 0 {
				ui.Box().Style(s.Width(24), s.NoShrink(true))
			}
			p.modeHero(source, m)
		}
		// A hero alone takes half the row, with no gap beside it.
		if len(heroes) == 1 {
			ui.Box().Style(s.Grow(1), s.Basis(0))
		}
	})
	rest := modes[len(heroes):]
	for r := 0; r < len(rest); r += 3 {
		ui.Row().Style(s.MarginTop(24), s.Height(modeRowH), s.NoShrink(true), s.Gap(16), s.Width(s.Fill)).Children(func() {
			for i := r; i < r+3; i++ {
				if i < len(rest) {
					// The padding of a card would widen it beside the others.
					ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill)).Children(func() { p.modeRow(source, rest[i]) })
				} else {
					ui.Box().Style(s.Grow(1), s.Basis(0))
				}
			}
		})
	}
}

// playMode plays what a card starts, or pauses the station it started.
func (p *Pages) playMode(source string, m model.Mode) {
	songs := playableOf(m)
	switch {
	case p.stationOn(source, m):
		p.Playback.Toggle()
	case m.Station != "":
		p.playStation(source, m.Station, m.Title, "", nil)
	case m.Playlist != "":
		p.playPlaylist(source, m.Playlist, false)
	case len(songs) > 0:
		p.Playback.PlayInOrder(playback.Songs{Tracks: songs, Origin: model.Origin{Kind: model.FromPlaylist, Name: m.Title}})
	}
}

func playableOf(m model.Mode) []*model.Track {
	return slices.DeleteFunc(slices.Clone(m.Tracks), func(t *model.Track) bool { return t.Unavailable })
}

// stationOn is whether the queue is that of a card's station.
func (p *Pages) stationOn(source string, m model.Mode) bool {
	st, ok := p.Playback.Station()
	return ok && m.Station != "" && st.Source == source && st.ID == m.Station
}

// modeMenu is the menu of a card of a playlist.
func (p *Pages) modeMenu(source string, card ui.Element, m model.Mode, cover string) {
	if m.Playlist == "" {
		return
	}
	p.contextMenu(card, func() menu {
		return p.playlistMenu(model.Playlist{Name: m.Title, Cover: cover}, m.Subtitle,
			func() { p.playPlaylist(source, m.Playlist, false) }, func() { p.playPlaylist(source, m.Playlist, true) })
	})
}

func modeCovers(m model.Mode) []string {
	var out []string
	// A song without a cover still takes its place, as a blank sheet.
	for _, t := range m.Tracks[:min(len(m.Tracks), 3)] {
		out = append(out, t.Cover)
	}
	if len(out) == 0 && m.Image != "" {
		out = append(out, m.Image)
	}
	return out
}

// modeStack drops the back covers first so the title and Play button
// have room. The offsets account for the 24-point padding on the right
// of the text column and the rotated edges of the covers.
func modeStack(width float32) (covers int, reserve float32) {
	const column = 228 // 180 for text plus both insets
	switch {
	case width >= column+300:
		return 3, 300
	case width >= column+212:
		return 2, 212
	case width >= column+156:
		return 1, 156
	default:
		return 0, 0
	}
}

func (p *Pages) modeHero(source string, m model.Mode) {
	if m.Station != "" {
		p.stationHero(source, m)
		return
	}
	covers := modeCovers(m)
	spots := [][3]float32{{-224, 4, -9}, {-160, -6, 6}, {-104, 2, -3}}
	size := ui.NewSignal(ui.Size{})
	look := s.Of(
		s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill), s.Align(s.Stretch), s.Justify(s.Start), s.Radius(20),
		s.Overflow(s.Clip), theme.FadeColors, s.Background(homeCard),
	)
	var b ui.Element
	if m.Playlist != "" {
		b = ui.ButtonBase().Label(m.Title).OnClick(func() {
			p.open(navigation.Route{Page: navigation.Playlist, ID: m.Playlist, Source: source})
		}).Style(look, s.Hover(s.Background(homeCardHover)))
	} else {
		b = ui.Row().Style(look)
	}
	ui.Watch(b.Size().Get, func(now, _ ui.Size) { size.Set(now) })
	b.Children(func() {
		for i := range covers {
			index := len(covers) - 1 - i
			spot := spots[2-index]
			ui.Box().Style(
				s.Invisible(func() bool { count, _ := modeStack(size.Get().Width); return index >= count }),
				s.Position(s.Absolute), s.Right(-spot[0]-64), s.Top(modeHeroH/2-4+spot[1]-64), s.Size(128), s.Rotate(spot[2]),
				s.Radius(4), s.Shadow(s.BoxShadow{Y: 6, Blur: 18, Spread: -4, Color: s.RGBA(0, 0, 0, 0.6)}),
			).Children(func() { widget.Cover(p.Artwork, covers[index], 128, 4) })
		}
		ui.Column().Style(s.Padding(24), s.Height(s.Fill), s.Width(func() float32 { width := size.Get().Width; _, reserve := modeStack(width); return width - reserve })).Children(func() {
			ui.Text(m.Note).Style(s.Height(18), theme.Text(12, 600, theme.Body), s.TextColor(theme.Faint))
			ui.Text(m.Title).Style(s.MarginTop(4), theme.Text(30, 900, theme.Wide), theme.Heading(m.Title, 30, 1.2, 0), s.TextColor(theme.Ink))
			ui.Text(m.Subtitle).Style(s.MarginTop(8), theme.Text(14, 500, theme.Body), s.TextColor(theme.Muted))
			ui.Box().Style(s.Grow(1))
			ui.Row().Children(func() {
				can := func() bool { return m.Playlist != "" || len(playableOf(m)) > 0 }
				widget.Btn(l10n.ActionPlay(), "play", widget.BtnM, widget.Primary, can, false, func() { p.playMode(source, m) })
			})
		})
	})
	cover := m.Image
	if len(covers) > 0 {
		cover = covers[0]
	}
	p.modeMenu(source, b, m, cover)
}

func (p *Pages) modeRow(source string, m model.Mode) {
	on := func() bool { return p.stationOn(source, m) }
	playing := func() bool { return on() && p.Playback.Playing().Get() }
	image := func() string {
		if m.Image != "" {
			return m.Image
		}
		// A station begins with songs like the one playing.
		if t := p.Playback.Current().Get(); m.Station != "" && t != nil && t.Source == source && t.Cover != "" {
			return t.Cover
		}
		if len(m.Tracks) > 0 {
			return m.Tracks[0].Cover
		}
		return ""
	}
	b := ui.ButtonBase().Label(m.Title).OnClick(func() {
		if m.Playlist != "" {
			p.open(navigation.Route{Page: navigation.Playlist, ID: m.Playlist, Source: source})
			return
		}
		p.playMode(source, m)
	})
	b.Style(
		s.Size(s.Fill), s.Radius(16), s.PaddingLeft(8), s.PaddingRight(16), s.Align(s.Center),
		theme.FadeColors, s.Background(homeCard), s.Hover(s.Background(homeCardHover)),
	).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.DynamicOn(image, func(image string) {
				if image != "" {
					widget.Cover(p.Artwork, image, 64, 10)
					return
				}
				icon := "music"
				if m.Station != "" {
					icon = "broadcast"
				}
				ui.Row().Style(s.Size(64), s.Radius(10), s.Background(theme.Raised), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).
					Children(func() { widget.Icon(icon, 20, theme.Faint) })
			})
			ui.Column().Style(s.MarginLeft(14), s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
				ui.Text(m.Title).Style(theme.Text(15, 700, theme.Semi), s.TextColor(theme.Ink), s.When(on, s.TextColor(theme.Accent)))
				ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
					if m.Station != "" {
						widget.Icon("broadcast", 16, theme.Faint)
					}
					ui.Text(m.Subtitle).Style(theme.Text(12, 500, theme.Body), s.TextColor(theme.Faint), s.MinWidth(0))
				})
			})
			ui.Box().Style(s.Width(12), s.NoShrink(true))
			ui.DynamicOn(playing, func(playing bool) {
				icon, tip := "play", l10n.ActionPlay()
				if playing {
					icon, tip = "pause", l10n.ActionPause()
				}
				widget.IconButton(icon, tip, 32, func() { p.playMode(source, m) })
			})
		})
	})
	p.modeMenu(source, b, m, ui.Untrack(image))
}

// stationSongs are the songs a station's card shows and starts with: those
// found before it plays, then those left in its queue when it last did.
func (p *Pages) stationSongs(source, id string) *ui.Signal[[]*model.Track] {
	key := source + "/" + id
	if p.stations[key] == nil {
		p.stations[key] = ui.NewSignalFunc([]*model.Track(nil), slices.Equal[[]*model.Track])
	}
	return p.stations[key]
}

// stationHero is the card of a station: the cover of its song fills it, under
// the song's name.
func (p *Pages) stationHero(source string, m model.Mode) {
	songs := p.stationSongs(source, m.Station)
	if len(songs.Peek()) == 0 {
		p.Content.Station(source, m.Station, "", func(found []*model.Track, _ error) {
			if len(songs.Peek()) == 0 {
				songs.Set(found)
			}
		})
	}
	on := func() bool { return p.stationOn(source, m) }
	// The songs left in its queue, the current one first.
	left := func() []*model.Track {
		t := p.Playback.Current().Get()
		if !on() || t == nil {
			return nil
		}
		out := []*model.Track{t}
		for _, e := range p.Playback.UpNext().Get() {
			out = append(out, e.Track)
		}
		return out
	}
	keys := func() string {
		var all strings.Builder
		for _, t := range left() {
			all.WriteString(t.Key() + "\n")
		}
		return all.String()
	}
	ui.Watch(keys, func(now, _ string) {
		if now != "" {
			songs.Set(ui.Untrack(left))
		}
	})
	song := ui.NewMemo(func() *model.Track {
		if on() {
			return p.Playback.Current().Get()
		}
		if list := songs.Get(); len(list) > 0 {
			return list[0]
		}
		return nil
	})
	playing := ui.NewMemo(func() bool { return on() && p.Playback.Playing().Get() })
	start := func() { p.playStation(source, m.Station, m.Title, "", slices.Clone(songs.Peek())) }
	toggle := func() {
		if ui.Untrack(on) {
			p.Playback.Toggle()
		} else {
			start()
		}
	}
	// Next before it plays goes on from the song after the one shown.
	next := func() {
		if ui.Untrack(on) {
			p.Playback.Next()
			return
		}
		if list := songs.Peek(); len(list) > 1 {
			songs.Set(slices.Clone(list[1:]))
		}
		start()
	}
	card := ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill), s.Radius(20), s.Overflow(s.Clip))
	card.Children(func() {
		// The clip rounds each thing drawn on its own: the cover would show
		// through the edge of what is over it. Cached, all of them draw as one
		// picture, which the clip rounds once.
		under := ui.Box().IgnoreInput(true).Cache().
			Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0), s.Background(homeCard))
		under.Children(func() {
			ui.DynamicOn(song.Get, func(t *model.Track) {
				if t == nil {
					return
				}
				over := func(look s.Attr) ui.Element {
					return ui.Box().IgnoreInput(true).Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0), look)
				}
				over(s.Of()).Children(func() { widget.Card(p.Artwork, t.Cover, nil, func() float32 { return 0 }) })
				shade := func(a float32) s.Color { return s.RGBA(0x16, 0x16, 0x18, a) }
				over(ui.GradientFill(ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
					{Color: shade(1)}, {Color: shade(1), At: 0.36}, {Color: shade(0.6), At: 0.62}, {Color: shade(0), At: 1},
				}}))
				over(ui.GradientFill(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
					{Color: shade(0), At: 0.5}, {Color: shade(0.4), At: 1},
				}}))
			})
		})
		ui.Column().Style(s.Padding(24), s.Size(s.Fill), s.Align(s.Start)).Children(func() {
			ui.Row().Style(s.Height(18), s.Gap(8), s.Align(s.Center)).Children(func() {
				widget.RestingBars(playing, p.Playback.Levels, 0.7)
				ui.Text(m.Title).Style(theme.Text(12, 700, theme.Body), s.TextColor(theme.Accent))
			})
			ui.DynamicOn(song.Get, func(t *model.Track) {
				name := m.Title
				title, sub := []widget.LinkPart{{Text: m.Title}}, []widget.LinkPart{{Text: m.Subtitle}}
				if t != nil {
					name, title, sub = t.Title, p.links.Title(t), p.links.Artists(t)
				}
				widget.Links(title, theme.Ink, theme.Ink, s.MarginTop(4), theme.Text(30, 900, theme.Wide), theme.Heading(name, 30, 1.2, 0))
				widget.Links(sub, theme.Muted, theme.Ink, s.MarginTop(8), theme.Text(14, 500, theme.Body))
			})
			ui.Box().Style(s.Grow(1))
			ui.Row().Style(s.Gap(8)).Children(func() {
				widget.TogglePill(playing.Get, toggle)
				none := func() bool { return song.Get() == nil }
				widget.IconButtonUnless(none, 0.4, "next", l10n.ActionNext(), 40, next)
			})
		})
	})
	p.contextMenu(card, func() menu {
		if t := song.Peek(); t != nil {
			return p.trackMenu(t)
		}
		return menu{}
	})
}
