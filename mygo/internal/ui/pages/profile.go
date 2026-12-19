package pages

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

var (
	profilePurple = s.Hex("#6A3FB5")
	// The grounds of the numbers of a profile, and whether they are light.
	statColors = []struct {
		ground s.Color
		light  bool
	}{{s.Hex("#7B1D2E"), false}, {s.Hex("#F6B73C"), true}, {profilePurple, false}}
)

// profilePage is who is signed in to the source in use: their numbers, what
// they play most and their playlists.
func (p *Pages) profilePage() {
	ui.DynamicOn(func() string { p.Plugins.Watch(); return sourceKey(p) }, func(string) {
		source := p.Plugins.Chosen()
		scroll := p.scrolls.at("profile/" + source)
		ui.Box().Style(s.Size(s.Fill), s.MinHeight(0)).Children(func() {
			ui.ScrollView().TrackScroll(scroll).Scrollbars(false).Style(s.Size(s.Fill)).Children(func() {
				ui.Column().Style(s.Padding(20, 40, 140), s.Width(s.Fill), s.Align(s.Start)).Children(func() {
					widget.BackButton(p.Navigation.Back)
					p.profileBody(source)
				})
			})
			edgeFade(scroll)
		})
	})
}

func (p *Pages) profileBody(source string) {
	if !p.Content.SourceCan(source, "profile") {
		text := l10n.ProfileLocalUnsupported()
		if src := p.Plugins.Plugin(source); src != nil {
			text = l10n.ProfileSourceUnsupported(src.Info().Name)
		}
		noticeWith(text, l10n.ActionManageSources(), func() {
			p.settingsTab.Set(tabPlugins)
			p.open(navigation.Route{Page: navigation.Settings})
		})
		return
	}
	ui.Dynamic(func() {
		p.Plugins.Watch()
		if p.Plugins.Account(source) == nil && p.Content.SourceCan(source, "signIn") {
			action := l10n.ActionSignIn()
			if p.Plugins.SigningIn(source) {
				action = l10n.StateSigningIn()
			}
			name := source
			if src := p.Plugins.Plugin(source); src != nil {
				name = src.Info().Name
			}
			noticeWith(l10n.ProfileSignInHint(name), action, func() { p.signIn(source) })
			return
		}
		r := p.Content.Profile(source)
		ui.Dynamic(func() {
			if v := r.Value().Get(); v != nil {
				p.profile(source, v)
			} else if err := r.Err().Get(); err != nil {
				failure(err, r.Retry)
			} else {
				notice(l10n.StateLoading())
			}
		})
	})
}

func noticeWith(text, action string, act func()) {
	notice(text)
	ui.Box().Style(s.Height(16))
	widget.Btn(action, "", widget.BtnM, widget.Secondary, nil, false, act)
}

func (p *Pages) profile(source string, v *model.Profile) {
	var tracks []*model.Track
	for _, t := range v.TopTracks {
		tracks = append(tracks, t.Track)
	}
	p.Likes.Check(tracks...)
	head := ui.Row()
	head.Style(s.MarginTop(24), s.Width(s.Fill), s.Align(s.Center)).Children(func() { p.profileHead(source, v) })
	widget.ComeIn(head, 0)
	stats := ui.Row()
	stats.Style(s.MarginTop(32), s.Width(s.Fill)).Children(func() { p.profileStats(source, v) })
	widget.ComeIn(stats, 60*time.Millisecond)
	ui.Row().Style(s.MarginTop(40), s.Width(s.Fill), s.Align(s.Start), s.Gap(52)).Children(func() {
		if len(v.TopTracks) > 0 {
			ui.Column().Style(s.Width(616), s.NoShrink(true)).Children(func() { p.topSongs(v) })
		}
		if len(v.Playlists) > 0 {
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() { p.profilePlaylists(source, v.Playlists) })
		}
	})
}

func (p *Pages) profileHead(source string, v *model.Profile) {
	ui.Row().Style(
		s.Size(120), s.Radius(60), s.Overflow(s.Clip), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Background(profilePurple),
	).Children(func() {
		if v.Image != "" {
			widget.Cover(p.Artwork, v.Image, 120, 60)
			return
		}
		initial := "?"
		for _, r := range v.Name {
			initial = string(r)
			break
		}
		ui.Text(initial).Style(theme.Text(56, 900, theme.Body), s.TextColor(theme.White))
	})
	ui.Column().Style(s.MarginLeft(28), s.Grow(1), s.MinWidth(0), s.Align(s.Start)).Children(func() {
		ui.Text(v.Name).Style(theme.Text(44, 800, theme.Wide), s.TextColor(theme.Ink), s.MaxWidth(s.Fill))
		ui.Row().Style(s.MarginTop(6), s.Align(s.Center)).Children(func() {
			for i, b := range v.Badges {
				widget.Badge(b, i == 0)
				ui.Box().Style(s.Width(8))
			}
			if len(v.Badges) > 0 {
				ui.Box().Style(s.Width(6))
			}
			for i, f := range v.Facts {
				if i > 0 {
					ui.Box().Style(s.Width(16))
				}
				ui.Text(f.Label).Style(s.MarginRight(3.5), theme.Text(13, 600, theme.Body), s.TextColor(theme.Muted))
				ui.Text(f.Value).Style(theme.Text(13, 700, theme.Body), theme.Digits, s.TextColor(theme.Ink))
			}
		})
		if v.Signature != "" {
			ui.Text(v.Signature).Style(s.MarginTop(10), theme.Text(13, 500, theme.Body), s.TextColor(theme.Faint), s.MaxWidth(s.Fill))
		}
	})
	ui.Box().Style(s.PaddingBottom(44), s.NoShrink(true)).Children(func() {
		more := widget.IconButton("more", l10n.ActionMore(), 40, nil).Style(widget.Press(0.9))
		p.buttonMenu(more, func() menu {
			items := []menuEntry{{icon: "settings", label: l10n.NavSettings(), do: func() { p.open(navigation.Route{Page: navigation.Settings}) }}}
			if p.Content.SourceCan(source, "signOut") {
				items = append(items, menuEntry{icon: "arrow-left", label: l10n.ActionSignOut(), danger: true, do: func() {
					name := source
					if src := p.Plugins.Plugin(source); src != nil {
						name = src.Info().Name
					}
					p.confirmSignOut(source, name, p.Navigation.Back)
				}})
			}
			return menu{groups: [][]menuEntry{items}}
		})
	})
}

// statCard is a card of the row of numbers. Without open it does not answer
// the pointer.
func statCard(label string, ground s.Color, open func(), body func()) ui.Element {
	card := ui.ButtonBase().Label(label)
	look := s.Of(
		s.Height(150), s.Padding(20), s.Radius(24), s.Background(ground), s.Align(s.Stretch),
		s.Shadow(s.BoxShadow{Y: 16, Blur: 32, Spread: -12, Color: s.RGBA(0, 0, 0, 0)}),
		ui.Animate(&ui.Transition{Pose: true, Shadow: true, Animation: theme.Curve(200*time.Millisecond, theme.EaseOutCubic)}),
	)
	if open == nil {
		card.TabStop(false)
	} else {
		card.OnClick(open)
		look = s.Of(look, s.Hover(s.Y(-4), s.Shadow(s.BoxShadow{Y: 16, Blur: 32, Spread: -12, Color: s.RGBA(0, 0, 0, 0.6)})))
	}
	return card.Style(look).Children(func() {
		ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(body)
	})
}

func (p *Pages) profileStats(source string, v *model.Profile) {
	stats := v.Stats[:min(len(v.Stats), 3)]
	stat := func(i int) {
		x := stats[i]
		fg := theme.White
		if statColors[i].light {
			fg = theme.Ground
		}
		var open func()
		if x.Link != "" {
			open = func() { p.open(navigation.Route{Page: navigation.Library, Tab: x.Link}) }
		}
		statCard(x.Label, statColors[i].ground, open, func() {
			ui.Text(x.Label).Style(theme.Text(13, 700, theme.Semi), s.TextColor(fg.Alpha(0.7)))
			ui.Row().Style(s.Position(s.Absolute), s.Left(-2), s.Bottom(2), s.Align(s.Baseline), s.Gap(8)).Children(func() {
				number := l10n.Count(x.Value)
				ui.Text(number).Style(theme.Text(statSize(number, x.Unit), 900, theme.Wide), s.TextColor(fg))
				ui.Text(x.Unit).Style(theme.Text(13, 700, theme.Body), s.TextColor(fg.Alpha(0.7)))
			})
		}).Style(s.Width(240), s.NoShrink(true))
	}
	for i := range min(len(stats), 2) {
		stat(i)
		ui.Box().Style(s.Width(16), s.NoShrink(true))
	}
	if len(v.TopArtists) > 0 {
		p.topArtist(source, v.TopArtists[0])
	} else {
		ui.Box().Style(s.Grow(1))
	}
	if len(stats) > 2 {
		ui.Box().Style(s.Width(16), s.NoShrink(true))
		stat(2)
	}
}

// statSize is the size at which a number and its unit fit a card: 48, or less
// for a long one.
func statSize(number, unit string) float32 {
	ems := float32(0)
	for _, r := range number {
		if r >= '0' && r <= '9' {
			ems += 0.83
		} else {
			ems += 0.4
		}
	}
	room := float32(200)
	if unit != "" {
		room -= 8 + 13*float32(len([]rune(unit)))
	}
	return min(48, max(room/ems, 20))
}

func (p *Pages) topArtist(source string, top model.TopArtist) {
	a := top.Artist
	var open func()
	if a.ID != "" && p.Content.SourceCan(source, "artist") {
		open = func() { p.open(navigation.Route{Page: navigation.Artist, ID: a.ID, Source: source}) }
	}
	card := statCard(a.Name, s.Hex("#B8CEDD"), open, func() {
		ui.Text(l10n.ProfileTopArtists()).Style(theme.Text(13, 700, theme.Semi), s.TextColor(theme.Ground.Alpha(0.7)))
		ui.Text(a.Name).Style(
			s.Position(s.Absolute), s.Left(0), s.Top(50), s.Right(130), theme.Text(26, 900, theme.Wide), s.TextColor(theme.Ground),
		)
		if top.Plays > 0 {
			ui.Text(l10n.CountPlays(l10n.Count(top.Plays))).Style(
				s.Position(s.Absolute), s.Left(0), s.Top(92), theme.Text(13, 600, theme.Body), s.TextColor(theme.Ground.Alpha(0.7)),
			)
		}
		ui.Box().Style(s.Position(s.Absolute), s.Right(0), s.Top(0)).Children(func() { widget.Cover(p.Artwork, a.Cover, 110, 55) })
	}).Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
	p.contextMenu(card, func() menu { return p.remoteArtistMenu(a, false) })
}

func (p *Pages) topSongs(v *model.Profile) {
	title := v.TopTitle
	if title == "" {
		title = l10n.ProfileMostPlayed()
	}
	sectionTitle(title, "", nil)
	songs := playback.Songs{Origin: model.Origin{Kind: model.FromPlaylist, Name: v.TopTitle}}
	place := make([]int, len(v.TopTracks)) // of each song among those that play
	for i, t := range v.TopTracks {
		place[i] = len(songs.Tracks)
		if !t.Track.Unavailable {
			songs.Tracks = append(songs.Tracks, t.Track)
		}
	}
	ui.Column().Style(s.MarginTop(14), s.MarginLeft(-10), s.Width(636)).Children(func() {
		for i, t := range v.TopTracks {
			p.topSong(songs, place[i], i, t)
		}
	})
}

func (p *Pages) topSong(songs playback.Songs, place, i int, top model.TopTrack) {
	t := top.Track
	current := func() bool {
		c := p.Playback.Current().Get()
		return c != nil && c.Key() == t.Key()
	}
	play := func() {
		switch {
		case t.Unavailable:
		case ui.Untrack(current):
			p.Playback.Toggle()
		default:
			p.Playback.Play(songs, place)
		}
	}
	row := ui.Row().Group().Label(widget.RatingLabel(t.Title, t.ContentRating)).OnPointer(func(e ui.PointerEvent) {
		if e.Kind == ui.PointerPress && e.Button == 0 && e.Clicks == 2 {
			play()
		}
	})
	held := p.contextMenu(row, func() menu { return p.trackMenu(t) })
	row.Style(
		s.Width(s.Fill), s.Height(46), s.PaddingX(10), s.Radius(12), s.Align(s.Center), theme.FadeColors,
		s.Background(theme.Clear(theme.Surface)), s.Hover(s.Background(theme.Surface)), s.When(held, s.Background(theme.Surface)), s.When(current, s.Background(theme.Surface)),
	).Children(func() {
		title := theme.Ink
		if t.Unavailable {
			title = theme.Faint
			ui.Text(l10n.Count(i+1)).Style(s.Width(18), s.TextAlign(s.Center), theme.Text(13, 700, theme.Body), theme.Digits, s.TextColor(theme.Faint))
		} else {
			rowIndex(p.Playback, i+1, 18, s.Center, theme.Faint, current, held, play)
		}
		ui.Box().Style(s.MarginX(14), s.NoShrink(true)).Children(func() { widget.Cover(p.Artwork, t.Cover, 38, 6) })
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			widget.RatedTitle(t.Title, t.ContentRating, theme.Text(14, 700, theme.Body), s.TextColor(title), s.When(current, s.TextColor(theme.Accent)))
			ui.Text(t.ArtistNames()).Style(theme.Text(12, 500, theme.Body), s.TextColor(theme.Muted))
		})
		if top.Plays > 0 {
			ui.Text(l10n.CountPlays(l10n.Count(top.Plays))).Style(s.NoShrink(true), theme.Text(13, 600, theme.Body), s.TextColor(theme.Faint))
		}
	})
}

func (p *Pages) profilePlaylists(source string, list []*model.Playlist) {
	sectionTitle(l10n.ProfileMyPlaylists(), "", func() {
		p.open(navigation.Route{Page: navigation.Library, Tab: navigation.Playlists})
	})
	ui.Row().Style(s.MarginTop(10), s.Wrap(true), s.Gap(16), s.Align(s.Start)).Children(func() {
		for _, pl := range list[:min(len(list), 8)] {
			card := ui.ButtonBase().Label(pl.Name).OnClick(func() {
				p.open(navigation.Route{Page: navigation.Playlist, ID: pl.ID, Source: source})
			})
			held := p.contextMenu(card, func() menu {
				meta := ""
				if pl.Count > 0 {
					meta = l10n.TrackCountShort(pl.Count)
				}
				return p.remotePlaylistMenu(*pl, meta)
			})
			card.Group().Style(s.Width(140)).Children(func() {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					ui.Box().Style(s.Size(140), s.Radius(12), s.Overflow(s.Clip)).Children(func() {
						ui.Box().Style(s.Size(140), s.GroupHover(s.Scale(1.06)), s.When(held, s.Scale(1.06)), coverGrow).Children(func() {
							widget.Cover(p.Artwork, pl.Cover, 140, 0)
						})
					})
					ui.Text(pl.Name).Style(s.MarginTop(8), theme.Text(13, 700, theme.Semi), s.TextColor(theme.Ink))
				})
			})
		}
	})
}
