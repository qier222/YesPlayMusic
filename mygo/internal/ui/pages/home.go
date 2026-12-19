package pages

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/online"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/assets"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// The look of the sections of home and Discover pages.
const (
	shelfGap   = 24
	shelfCard  = 180 // about: cards widen to fill the row
	songRowH   = 56
	songsPage  = 12
	songsCols  = 3
	modeHeroH  = 200
	modeRowH   = 80
	chartCards = 4
	// Between the two buttons of a section's pages.
	shelfPagerGap = 8
)

var (
	homeCard      = s.RGBA(255, 255, 255, 0.05)
	homeCardHover = s.RGBA(255, 255, 255, 0.08)
)

// homePage is the source's home: a greeting over its sections.
func (p *Pages) homePage() {
	ui.DynamicOn(func() string { p.Plugins.Watch(); return sourceKey(p) }, func(string) {
		source := p.Plugins.Chosen()
		head := func() {
			now := time.Now()
			ui.Text(l10n.HomeDate(now)).Style(theme.Text(15, 700, theme.Body), s.TextColor(theme.Faint))
			ui.Text(func() string {
				p.Plugins.Watch()
				name := ""
				if a := p.Plugins.Account(source); a != nil {
					name = a.Name
				}
				return l10n.GreetingTo(now, name)
			}).Style(s.MarginTop(4), theme.Text(44, 900, theme.Wide), s.TextColor(theme.Ink))
		}
		bones := func() { sectionBones(p.layout(source)) }
		if p.Plugins.Starting() {
			browseFrame(p, "home/"+source, head, func() { hung(bones) })
			return
		}
		if !p.Content.SourceCan(source, "home") {
			browseFrame(p, "home/"+source, head, func() { notice(l10n.RemoteNoHome()) })
			return
		}
		r := p.Content.Home()
		online.Renew(p.Content, r)
		browseFrame(p, "home/"+source, head, func() {
			faded(func() phase { return phaseOf(r, "") }, func() { hung(bones) }, func(now phase) {
				if now.failed {
					failure(r.Err().Peek(), r.Retry)
					return
				}
				b := r.Value().Peek()
				p.browseSections(source, b)
				p.keepLayout(layoutOf(b.Sections), source)
			})
		})
	})
}

// discoverPage is the source's Discover: its tabs and filters over the
// sections of the page chosen.
func (p *Pages) discoverPage() {
	ui.DynamicOn(func() string { p.Plugins.Watch(); return sourceKey(p) }, func(string) {
		source := p.Plugins.Chosen()
		head := func() {
			ui.Text(l10n.NavDiscover()).Style(theme.Text(44, 900, theme.Wide), s.TextColor(theme.Ink))
		}
		if p.Plugins.Starting() {
			browseFrame(p, "discover/"+source, head, func() {
				at := discoverKeys(source, "", "")
				categoryBones(true, chipRows(p.layout(at.bars()...)))
				sectionBones(p.layout(at...))
			})
			return
		}
		if !p.Content.SourceCan(source, "browse") {
			browseFrame(p, "discover/"+source, head, func() { notice(l10n.RemoteNoDiscover()) })
			return
		}
		chosen := p.discover[source]
		// The page open, with what its source gave.
		type opened struct {
			page string
			r    *online.Result[model.Browse]
		}
		page := ui.NewSignal(opened{chosen.page, p.Content.Browse(chosen.page)})
		tabs := ui.NewScrollState()
		expanded, more := ui.NewSignal(false), ui.NewSignal(false)
		var last *model.Browse // what the bars show while another page loads
		filtered := false      // a filter was chosen, so the filters stay as they are
		open := func(next string, filter bool) {
			if next == page.Peek().page {
				return
			}
			filtered = filter
			if !filter {
				chosen.tab = next
				expanded.Set(false)
				more.Set(false)
			}
			chosen.page = next
			p.discover[source] = chosen
			page.Set(opened{next, p.Content.Browse(next)})
		}
		now := func() phase { at := page.Get(); return phaseOf(at.r, at.page) }
		browseFrame(p, "discover/"+source, head, func() {
			ui.DynamicOn(page.Get, func(at opened) { online.Renew(p.Content, at.r) })
			ui.DynamicOn(now, func(at phase) {
				if at.ready {
					last = page.Peek().r.Value().Peek()
					for _, t := range last.Tabs {
						if t.Selected {
							chosen.tab = t.Page
						}
					}
					p.discover[source] = chosen
					p.keepLayout([]string{"chips:" + strconv.Itoa(filterRows(last))}, discoverKeys(source, at.page, chosen.tab).bars()...)
				}
				waits := !at.ready && !at.failed
				chips := 0
				if waits && (last == nil || !filtered) {
					chips = chipRows(p.layout(discoverKeys(source, at.page, chosen.tab).bars()...))
				}
				if last == nil {
					categoryBones(true, chips)
					return
				}
				shown := last
				if waits {
					shown = tapped(last, at.page, chosen.tab, filtered)
				}
				discoverBars(&p.touchpad, shown, tabs, open, expanded, more)
				categoryBones(false, chips)
			})
			bones := func() { sectionBones(p.layout(discoverKeys(source, page.Peek().page, chosen.tab)...)) }
			faded(now, bones, func(at phase) {
				r := page.Peek().r
				if at.failed {
					failure(r.Err().Peek(), r.Retry)
					return
				}
				b := r.Value().Peek()
				p.browseSections(source, b)
				p.keepLayout(layoutOf(b.Sections), discoverKeys(source, at.page, chosen.tab)...)
			})
		})
	})
}

// discovering is where the user is in a source's Discover: the page, and the
// tab it is of.
type discovering struct{ page, tab string }

// layoutKeys are what the look of a page is remembered by, the closest first.
type layoutKeys []string

// discoverKeys are those of a page of Discover. Its first page opens before
// its tab is known. Tabs of a kind, as style:rock and style:jazz, look alike:
// one not opened before is drawn as the last of its kind was.
func discoverKeys(source, page, tab string) layoutKeys {
	at := source + "/discover"
	if page == "" || tab == "" {
		return layoutKeys{at}
	}
	keys := layoutKeys{at + ":" + tab}
	if kind, _, ok := strings.Cut(tab, ":"); ok {
		keys = append(keys, at+":"+kind)
	}
	return keys
}

// bars are the keys of the filters above the page.
func (k layoutKeys) bars() layoutKeys {
	var out layoutKeys
	for _, key := range k {
		out = append(out, key+"#bars")
	}
	return out
}

func filterRows(b *model.Browse) int {
	n := 0
	for _, row := range b.Filters {
		if len(row) > 0 {
			n++
		}
	}
	return n
}

// chipRows is how many rows of filters a page had last.
func chipRows(layout []string) int {
	for _, x := range layout {
		if n, ok := strings.CutPrefix(x, "chips:"); ok {
			rows, _ := strconv.Atoi(n)
			return rows
		}
	}
	return 0
}

// tapped is the tabs and filters of b with the page being opened chosen. The
// filters are those of b's tab, and go where another tab was chosen.
func tapped(b *model.Browse, page, tab string, filter bool) *model.Browse {
	out := &model.Browse{Tabs: slices.Clone(b.Tabs)}
	on := slices.IndexFunc(out.Tabs, func(c model.Choice) bool { return c.Page == page })
	if on < 0 {
		on = slices.IndexFunc(out.Tabs, func(c model.Choice) bool { return c.Page == tab })
	}
	for i := range out.Tabs {
		out.Tabs[i].Selected = i == on
	}
	if !filter {
		return out
	}
	for _, row := range b.Filters {
		row = slices.Clone(row)
		for i := range row {
			row[i].Selected = row[i].Page == page
			row[i].Groups = slices.Clone(row[i].Groups)
			for g := range row[i].Groups {
				options := slices.Clone(row[i].Groups[g].Options)
				for o := range options {
					options[o].Selected = options[o].Page == page
				}
				row[i].Groups[g].Options = options
			}
		}
		out.Filters = append(out.Filters, row)
	}
	return out
}

func sourceKey(p *Pages) string {
	key := p.Plugins.Chosen()
	if p.Plugins.Current() != nil {
		key += "+"
	} else if p.Plugins.Starting() {
		key += "…"
	}
	return key + "#" + strconv.Itoa(p.Content.Revision().Get())
}

func browseFrame(p *Pages, key string, head, body func()) {
	scroll := p.scrolls.at(key)
	ui.Box().Style(s.Size(s.Fill), s.MinHeight(0)).Children(func() {
		view := ui.ScrollView().TrackScroll(scroll).Scrollbars(false)
		p.touchpad.overPage(view, scroll)
		view.Style(s.Size(s.Fill)).Children(func() {
			ui.Column().Style(s.Padding(20, 40, 140), s.Width(s.Fill)).Children(func() {
				ui.Box().Style(s.Height(20))
				head()
				body()
			})
		})
		edgeFade(scroll)
	})
}

func notice(text string) {
	ui.Text(text).Style(
		s.MarginTop(48), s.MaxWidth(560), theme.Text(15, 600, theme.Body), s.SingleLine(false), s.MaxLines(4), s.LineHeight(1.5), s.TextColor(theme.Faint),
	)
}

// failure tells why a page could not be read, and reads it again if asked.
// A plugin that isn't there has to be loaded first.
func failure(err error, retry func()) {
	var gone *model.SourceMissing
	if errors.As(err, &gone) {
		notice(l10n.ErrorText(err))
		return
	}
	ui.Column().Style(s.Align(s.Start)).Children(func() {
		noticeWith(l10n.ErrorText(err), l10n.ActionRetry(), retry)
	})
}

// discoverBars are the tabs and filters of a Discover page: the tabs as
// cards in a row that scrolls, or wraps when expanded, the filters as chips,
// and the panel of a filter that has groups of its own.
func discoverBars(pad *touchpad, b *model.Browse, place *ui.ScrollState, open func(page string, filter bool), expanded, more *ui.Signal[bool]) {
	if len(b.Tabs) > 0 {
		ui.Box().Style(s.Height(32))
		categoryCards(pad, b.Tabs, place, func(page string) { open(page, false) }, expanded)
	}
	var grouped *model.Choice
	for _, row := range b.Filters {
		for i := range row {
			if len(row[i].Groups) > 0 {
				grouped = &row[i]
			}
		}
	}
	// Only the user opens the panel. A choice in it has a chip of its own in the
	// row as a rule; one that has none lights the chip that opens the panel.
	panel := func() bool { return grouped != nil && more.Get() }
	hidden := grouped != nil && onlyInGroups(b.Filters, grouped)
	for i, row := range b.Filters {
		if len(row) == 0 {
			continue
		}
		gap := float32(8)
		if i == 0 {
			gap = 16
		}
		ui.Row().Style(s.MarginTop(gap), s.Gap(8), s.Wrap(true)).Children(func() {
			for _, c := range row {
				if len(c.Groups) == 0 {
					categoryChip(c.Title, c.Selected, func() bool { return false }, func() { open(c.Page, true) })
				} else {
					categoryChip(c.Title, hidden, panel, func() { more.Set(!panel()) })
				}
			}
		})
	}
	ui.Show(panel, func() { categoryPanel(grouped.Groups, func(page string) { open(page, true) }) })
}

// onlyInGroups tells whether what is chosen shows nowhere but in the groups.
func onlyInGroups(rows [][]model.Choice, grouped *model.Choice) bool {
	chosen := func(c model.Choice) bool { return c.Selected }
	for _, row := range rows {
		if slices.ContainsFunc(row, func(c model.Choice) bool { return len(c.Groups) == 0 && c.Selected }) {
			return false
		}
	}
	return slices.ContainsFunc(grouped.Groups, func(g model.ChoiceGroup) bool { return slices.ContainsFunc(g.Options, chosen) })
}

const categoryGap, categoryHeight = 12, 48

func categoryCards(pad *touchpad, tabs []model.Choice, place *ui.ScrollState, open func(string), expanded *ui.Signal[bool]) {
	ui.DynamicOn(expanded.Get, func(wide bool) {
		icon, tip := "chevron-down", l10n.ActionExpandAllCategories()
		if wide {
			icon, tip = "chevron-up", l10n.ActionCollapse()
		}
		button := func() {
			widget.IconButton(icon, tip, 40, func() { expanded.Set(!wide) }).Style(s.NoShrink(true), s.MarginLeft(categoryGap))
		}
		if wide {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Start)).Children(func() {
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Wrap(true), s.Gap(categoryGap)).Children(func() {
					for _, t := range tabs {
						categoryCard(t, open)
					}
				})
				ui.Row().Style(s.Height(categoryHeight), s.Align(s.Center)).Children(button)
			})
			return
		}
		ui.Row().Style(s.Width(s.Fill), s.Height(categoryHeight), s.Align(s.Center)).Children(func() {
			ui.Row().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				strip := ui.Row().TrackScroll(place).Scrollbars(false).Style(s.Grow(1), s.MinWidth(0), s.Overflow(s.ScrollX), s.Gap(categoryGap), s.Align(s.Center))
				pad.overRow(strip, place)
				strip.Children(func() {
					for _, t := range tabs {
						categoryCard(t, open)
					}
				})
				fadeSides(place, func() float32 { return 48 })
			})
			button()
		})
	})
}

// fadeSides fades a row that scrolls, which covers what it is called in, out
// into the page over size at the ends more of it lies beyond. It paints the
// page's color over the row: masking the row instead has mygo work the mask of
// every cover in it out anew on the CPU for each frame that moves it.
func fadeSides(place *ui.ScrollState, size func() float32) {
	fadeSidesBy(place, size, func(beyond float32) float32 {
		if beyond > 1 {
			return 1
		}
		return 0
	})
}

// fadeSidesBy is fadeSides, with how much of a fade shows when so much of the
// row lies beyond its end.
func fadeSidesBy(place *ui.ScrollState, size func() float32, shown func(beyond float32) float32) {
	side := func(angle float32, at s.Attr, beyond func() float32) {
		ui.Box().IgnoreInput(true).Style(
			s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(size), at,
			ui.GradientFill(ui.LinearGradient{From: theme.Ground, To: theme.Clear(theme.Ground), Angle: angle}),
			ui.LiveOpacity(func() float32 { return shown(beyond()) }),
		)
	}
	side(90, s.Left(0), place.X)
	side(270, s.Right(0), func() float32 { return place.MaxX() - place.X() })
}

// categoryCard is a tab of Discover: a dot of its own color and its name.
func categoryCard(c model.Choice, open func(string)) {
	look := s.Of(s.Background(s.RGBA(255, 255, 255, 0.05)), s.Hover(s.Background(s.RGBA(255, 255, 255, 0.08))))
	text := theme.Ink
	if c.Selected {
		look, text = s.Background(theme.Ink), theme.Ground
	}
	ui.ButtonBase().Label(c.Title).AccessSelected(func() bool { return c.Selected }).OnClick(func() { open(c.Page) }).Style(
		s.Height(categoryHeight), s.PaddingLeft(16), s.PaddingRight(18), s.Radius(14), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Start),
		theme.FadeColors, look,
	).Children(func() {
		ui.Box().Style(s.Size(8), s.Radius(4), s.Background(categoryDot(c.Title, c.Selected)))
		ui.Text(c.Title).Style(s.MarginLeft(10), theme.Text(16, 700, theme.Semi), s.TextColor(text))
	})
}

// categoryChip is a filter of Discover. One that opens a panel stays lit while
// it is open.
func categoryChip(label string, chosen bool, open func() bool, click func()) {
	lit := s.Background(s.RGBA(255, 255, 255, 0.12))
	look, text := s.Of(s.Background(s.RGBA(255, 255, 255, 0.08)), s.Hover(lit), s.When(open, lit)), theme.Ink
	if chosen {
		look, text = s.Background(theme.Ink), theme.Ground
	}
	ui.ButtonBase().Label(label).AccessSelected(func() bool { return chosen || open() }).OnClick(click).Style(
		s.Height(36), s.PaddingX(16), s.Radius(18), s.Align(s.Center), theme.FadeColors, look,
	).Children(func() {
		ui.Text(label).Style(theme.Text(14, 700, theme.Semi), s.TextColor(text))
	})
}

// categoryPanel holds the groups of a filter, a row each.
func categoryPanel(groups []model.ChoiceGroup, open func(string)) {
	ui.Column().Style(s.MarginTop(16), s.Width(s.Fill), s.Padding(24, 24, 4), s.Radius(20), s.Background(s.RGBA(255, 255, 255, 0.05))).Children(func() {
		for _, g := range groups {
			ui.Row().Style(s.PaddingBottom(20), s.Align(s.Start), s.Width(s.Fill)).Children(func() {
				ui.Row().Style(s.Width(72), s.Height(28), s.NoShrink(true), s.Align(s.Center)).Children(func() {
					ui.Text(g.Title).Style(theme.Text(14, 700, theme.Semi), s.TextColor(theme.Faint))
				})
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Wrap(true), s.Gap(8)).Children(func() {
					for _, o := range g.Options {
						look := s.Of(s.Background(s.RGBA(255, 255, 255, 0.08)), s.Hover(s.Background(s.RGBA(255, 255, 255, 0.2))))
						text := theme.Ink
						if o.Selected {
							look, text = s.Background(theme.Ink), theme.Ground
						}
						ui.ButtonBase().Label(o.Title).AccessSelected(func() bool { return o.Selected }).OnClick(func() { open(o.Page) }).Style(
							s.Height(28), s.PaddingX(12), s.Radius(14), s.Align(s.Center), theme.FadeColors, look,
						).Children(func() { ui.Text(o.Title).Style(theme.Text(13, 700, theme.Semi), s.TextColor(text)) })
					}
				})
			})
		}
	})
}

// Dots of the categories: on the dark ground, and on a selected card's light
// one.
var (
	dotsDark = []s.Color{
		s.Hex("#D6B0FA"), s.Hex("#8EC5FF"), s.Hex("#8FE3C0"), s.Hex("#F6C453"), s.Hex("#FF9EB5"), s.Hex("#FF9A5C"),
		s.Hex("#7DD3E8"), s.Hex("#B9E26F"), s.Hex("#A5ADFF"), s.Hex("#FF8378"), s.Hex("#EFA3E6"), s.Hex("#D9B48C"),
	}
	dotsLight = []s.Color{
		s.Hex("#7C4FD6"), s.Hex("#2F7DE1"), s.Hex("#1F9E6E"), s.Hex("#C88A0A"), s.Hex("#D6406A"), s.Hex("#D9601E"),
		s.Hex("#1E9BB5"), s.Hex("#6E9A1F"), s.Hex("#5560E0"), s.Hex("#D9483D"), s.Hex("#B24FA6"), s.Hex("#A6743F"),
	}
)

// categoryDot is the color of a category's dot, the same for a name each
// time: FNV-1a of its UTF-16, as the Flutter app picks it.
func categoryDot(name string, onInk bool) s.Color {
	h := uint32(0x811c9dc5)
	for _, c := range utf16.Encode([]rune(name)) {
		h = (h ^ uint32(c)) * 0x01000193
	}
	dots := dotsDark
	if onInk {
		dots = dotsLight
	}
	return dots[h%uint32(len(dots))]
}

// browseSections are the sections of a home or Discover page, each in the
// layout its style asks for.
func (p *Pages) browseSections(source string, b *model.Browse) {
	var shown []*model.Section
	for _, x := range b.Sections {
		if style, _ := drawn(x); style != "" {
			shown = append(shown, x)
		}
	}
	if len(shown) == 0 {
		notice(l10n.RemoteNoContent())
		return
	}
	for i, x := range shown {
		top := float32(48)
		if i == 0 {
			top = 32
		}
		ui.Column().Style(s.MarginTop(top), s.Width(s.Fill)).Children(func() {
			switch style, _ := drawn(x); style {
			case "modes":
				p.modes(source, x.Modes)
			case "songs":
				p.songGrid(x)
			case "charts":
				p.charts(x)
			case "grid":
				p.cardGrid(source, x)
			default:
				p.shelf(source, x)
			}
		})
	}
}

func sectionHead(title, sub string, right func()) {
	ui.Row().Style(s.Height(32), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(12)).Children(func() {
			ui.Text(title).Style(theme.Text(20, 700, theme.Semi), s.TextColor(theme.Ink), s.MinWidth(0))
			if sub != "" {
				ui.Text(sub).Style(theme.Text(13, 500, theme.Body), s.TextColor(theme.Faint), s.MinWidth(0))
			}
		})
		if right != nil {
			right()
		}
	})
}

// browseItem is a card of a shelf or grid.
type browseItem struct {
	title, sub, cover string
	round             bool
	plays             int // shown on the cover, 0 for none
	open              func()
	menu              func() menu
	rating            model.ContentRating
}

func (p *Pages) items(source string, x *model.Section) []browseItem {
	var out []browseItem
	for _, pl := range x.Playlists {
		out = append(out, browseItem{pl.Name, onlineMeta(pl, false), pl.Cover, false, pl.Plays, func() {
			p.open(navigation.Route{Page: navigation.Playlist, ID: pl.ID, Source: source})
		}, func() menu { return p.remotePlaylistMenu(*pl, onlineMeta(pl, true)) }, ""})
	}
	for _, a := range x.Albums {
		out = append(out, browseItem{a.Name, a.Artist, a.Cover, false, 0, func() {
			p.open(navigation.Route{Page: navigation.Album, ID: a.ID, Source: source})
		}, func() menu { return p.albumMenu(a) }, a.ContentRating})
	}
	for _, t := range x.Tracks {
		out = append(out, browseItem{t.Title, t.ArtistNames(), t.Cover, false, 0, func() { p.Playback.PlayTrack(t) }, func() menu { return p.trackMenu(t) }, t.ContentRating})
	}
	for _, a := range x.Artists {
		out = append(out, browseItem{a.Name, "", a.Cover, true, 0, func() {
			p.open(navigation.Route{Page: navigation.Artist, ID: a.ID, Source: source})
		}, func() menu { return p.remoteArtistMenu(a, false) }, ""})
	}
	return out
}

func (p *Pages) shelfCard(it browseItem, side func() float32) {
	card := ui.ButtonBase().Label(widget.RatingLabel(it.title, it.rating)).OnClick(it.open)
	held := p.contextMenu(card, it.menu)
	card.Group().Style(s.Width(side), s.NoShrink(true)).Children(func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			radius := func() float32 { return 14 }
			if it.round {
				radius = func() float32 { return side() / 2 }
			}
			ui.Box().Style(
				s.Width(s.Fill), s.AspectRatio(1), ui.Animate(&ui.Transition{Pose: true, Animation: theme.Curve(theme.Fast, ui.Linear)}),
				s.GroupHover(s.Scale(1.03)), s.When(held, s.Scale(1.03)),
			).Children(func() {
				if it.cover == "" {
					noArt(side, it.round)
				} else {
					widget.Card(p.Artwork, it.cover, side, radius)
				}
				if it.plays > 0 {
					playsPill(it.plays)
				}
			})
			align := s.Of()
			if it.round {
				align = s.Of(s.Width(s.Fill), s.TextAlign(s.Center))
			}
			ui.Box().Style(s.MarginTop(12)).Children(func() {
				widget.RatedTitle(it.title, it.rating,
					align, theme.Text(15, 700, theme.Body), s.SingleLine(false), s.MaxLines(2),
					s.TextColor(theme.Ink), s.GroupHover(s.TextColor(theme.Accent)), s.When(held, s.TextColor(theme.Accent)), theme.FadeColors,
				)
			})
			if it.sub != "" {
				ui.Text(it.sub).Style(s.MarginTop(4), theme.Text(13, 500, theme.Body), s.TextColor(theme.Faint))
			}
		})
	})
}

// playsPill is how often a playlist was played, on the corner of its cover.
func playsPill(plays int) {
	ui.Row().Style(
		s.Position(s.Absolute), s.Top(8), s.Right(8), s.Height(22), s.PaddingLeft(7), s.PaddingRight(8), s.Gap(4), s.Radius(11),
		s.Align(s.Center), s.Background(s.RGBA(0, 0, 0, 0.5)),
	).Children(func() {
		widget.Icon("headphones", 16, theme.White)
		ui.Text(l10n.ShortCount(plays)).Style(theme.Text(11, 700, theme.Body), theme.Digits, s.TextColor(theme.White))
	})
}

// noArt stands in for a card's missing cover: a note, or a person when the
// card is round.
func noArt(side func() float32, round bool) {
	icon := "music"
	radius := func() float32 { return side()*0.06 + 4 }
	if round {
		icon = "user"
		radius = func() float32 { return side() / 2 }
	}
	ui.Row().Style(
		s.Size(side), s.Radius(radius), s.Background(theme.Raised), s.Align(s.Center), s.Justify(s.Center),
	).Children(func() {
		ui.Icon(assets.Icon(icon, 24)).Style(s.Size(func() float32 { return side() / 4 }), s.TextColor(theme.Faint))
	})
}

// laidWidth is the width of what holds cards, a guess until it is laid out:
// at no width a name is measured as a lone ellipsis, and mygo keeps that
// height, which is less than that of Chinese, once the name has room.
func laidWidth(size ui.Reader[ui.Size]) float32 {
	if w := size.Get().Width; w > 0 {
		return w
	}
	return 1000
}

// shelf is a row of cards that scrolls sideways, two rows when there are
// enough to fill both.
func (p *Pages) shelf(source string, x *model.Section) {
	items := p.items(source, x)
	scroll := ui.NewScrollState()
	var width ui.Reader[ui.Size]
	n := func() int { return perRow(laidWidth(width)) }
	side := func() float32 { return shelfSide(laidWidth(width)) }
	sectionHead(x.Title, x.Subtitle, func() {
		ui.Show(func() bool { return scroll.MaxX() > 0 }, func() {
			discPager(scroll, 32, shelfPagerGap, 0.4, func() float32 { return width.Peek().Width - side()/2 - shelfGap })
		})
	})
	strip := ui.Box()
	width = strip.Size()
	strip.Style(s.MarginTop(10), s.Width(s.Fill)).Children(func() {
		// Room above and below for the covers to grow on hover unclipped.
		row := ui.Row().TrackScroll(scroll).Scrollbars(false).Style(s.Width(s.Fill), s.Overflow(s.ScrollX), s.Align(s.Start), s.PaddingY(6))
		p.touchpad.overRow(row, scroll)
		row.Children(func() {
			ui.DynamicOn(n, func(per int) {
				rows := shelfRows(len(items), per)
				cols := (len(items) + rows - 1) / rows
				ui.Column().Style(s.Gap(28)).Children(func() {
					for r := range rows {
						ui.Row().Style(s.Gap(shelfGap), s.Align(s.Start)).Children(func() {
							for c := range cols {
								if i := c*rows + r; i < len(items) {
									p.shelfCard(items[i], side)
								}
							}
						})
					}
				})
			})
		})
		fadeSides(scroll, func() float32 { return side()/2 + shelfGap })
	})
}

// cardGrid is cards in rows that wrap.
func (p *Pages) cardGrid(source string, x *model.Section) {
	items := p.items(source, x)
	if x.Title != "" {
		sectionHead(x.Title, x.Subtitle, nil)
	}
	var width ui.Reader[ui.Size]
	side := func() float32 { return gridSide(laidWidth(width)) }
	grid := ui.Row()
	width = grid.Size()
	grid.Style(s.MarginTop(10), s.PaddingY(6), s.Width(s.Fill), s.Wrap(true), s.GapX(shelfGap), s.GapY(32), s.Align(s.Start)).Children(func() {
		for _, it := range items {
			p.shelfCard(it, side)
		}
	})
}

// songGrid is songs in three columns, twelve a page.
func (p *Pages) songGrid(x *model.Section) {
	page := ui.NewSignal(0)
	pages := (len(x.Tracks) + songsPage - 1) / songsPage
	songs := playback.Songs{Tracks: x.Tracks, Origin: model.Origin{Kind: model.FromPlaylist, Name: x.Title}}
	sectionHead(x.Title, x.Subtitle, func() {
		widget.Btn(l10n.ActionPlayAll(), "play", widget.BtnS, widget.Secondary, func() bool { return len(x.Tracks) > 0 }, false, func() {
			p.Playback.PlayInOrder(songs)
		})
		if pages > 1 {
			ui.Row().Style(s.MarginLeft(16), s.Gap(shelfPagerGap)).Children(func() {
				widget.IconButtonUnless(func() bool { return page.Get() == 0 }, 0.4, "chevron-left", l10n.ActionPrevPage(), 32, func() { page.Set(max(page.Peek()-1, 0)) })
				widget.IconButtonUnless(func() bool { return page.Get() >= pages-1 }, 0.4, "chevron-right", l10n.ActionNextPage(), 32, func() { page.Set(min(page.Peek()+1, pages-1)) })
			})
		}
	})
	ui.DynamicOn(page.Get, func(at int) {
		shown := x.Tracks[at*songsPage : min(len(x.Tracks), (at+1)*songsPage)]
		per := (len(shown) + songsCols - 1) / songsCols
		ui.Row().Style(s.MarginTop(12), s.Gap(32), s.Align(s.Start), s.Width(s.Fill)).Children(func() {
			for c := range songsCols {
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
					for i := c * per; i < min(len(shown), (c+1)*per); i++ {
						p.songCell(songs, at*songsPage+i)
					}
				})
			}
		})
	})
}

func (p *Pages) songCell(songs playback.Songs, i int) {
	t := songs.Tracks[i]
	current := func() bool {
		c := p.Playback.Current().Get()
		return c != nil && c.Key() == t.Key()
	}
	play := func() {
		switch {
		case t.Unavailable:
		case current():
			p.Playback.Toggle()
		default:
			p.Playback.Play(songs, i)
		}
	}
	over := ui.NewSignal(false)
	row := ui.Row().Group().Label(widget.RatingLabel(t.Title, t.ContentRating)).OnHover(over.Set).OnPointer(func(e ui.PointerEvent) {
		if e.Kind == ui.PointerPress && e.Button == 0 && e.Clicks == 2 {
			play()
		}
	})
	held := p.contextMenu(row, func() menu { return p.trackMenu(t) })
	row.Style(
		s.Height(songRowH), s.PaddingLeft(8), s.PaddingRight(8), s.Radius(12), s.Align(s.Center), theme.FadeColors,
		s.Background(theme.Clear(homeCard)), dimUnavailable(t), s.When(!t.Unavailable, s.Hover(s.Background(homeCard)), s.When(held, s.Background(homeCard))),
	).Children(func() {
		p.songCover(t, 6, 0.4, 20, current, held, play, func() { widget.WhiteBars(p.Playback.Playing(), p.Playback.Levels) })
		ui.Column().Style(s.MarginLeft(12), s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			widget.RatedTitle(t.Title, t.ContentRating, theme.Text(14, 700, theme.Body), s.TextColor(theme.Ink), s.When(current, s.TextColor(theme.Accent)))
			widget.Links(p.links.Artists(t), theme.Muted, theme.Ink, theme.Text(12, 500, theme.Body))
		})
		p.rowHeart(t, func() bool { return over.Get() || held() }, 16, theme.Muted)
		ui.Text(songLength(t)).Style(s.MarginLeft(8), s.Width(40), s.TextAlign(s.End), theme.Text(13, 600, theme.Body), theme.Digits, s.TextColor(theme.Faint))
	})
}

// rowHeart likes the song of a row. It takes room only while the song is liked
// or the pointer is over the row.
func (p *Pages) rowHeart(t *model.Track, over func() bool, box float32, off s.Color) {
	if !t.FromPlugin() {
		return
	}
	liked := func() bool { return p.Likes.Has(t.Key()) }
	ui.Show(func() bool { return over() || liked() }, func() {
		ui.Box().Style(s.MarginLeft(8), s.NoShrink(true)).Children(func() {
			widget.HeartButton(liked, func() { p.Likes.Toggle(t.Key()) }, 16, box, off, theme.Ink)
		})
	})
}

// charts are up to four playlists with their first songs.
func (p *Pages) charts(x *model.Section) {
	sectionHead(x.Title, x.Subtitle, nil)
	lists := x.Playlists[:min(chartCards, len(x.Playlists))]
	ui.Row().Style(s.MarginTop(16), s.Height(268), s.Gap(16), s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
		for _, pl := range lists {
			card := ui.ButtonBase().Label(pl.Name).OnClick(func() {
				p.open(navigation.Route{Page: navigation.Playlist, ID: pl.ID, Source: pl.Source})
			})
			held := p.contextMenu(card, func() menu { return p.remotePlaylistMenu(*pl, onlineMeta(pl, true)) })
			card.Group().Style(
				s.Grow(1), s.Basis(0), s.MinWidth(0), s.Radius(20), s.Padding(16), theme.FadeColors,
				s.Background(homeCard), s.Hover(s.Background(homeCardHover)), s.When(held, s.Background(homeCardHover)),
			).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Row().Style(s.Align(s.Center)).Children(func() {
						widget.Cover(p.Artwork, pl.Cover, 64, 12)
						ui.Column().Style(s.MarginLeft(16), s.Grow(1), s.MinWidth(0), s.Gap(6)).Children(func() {
							ui.Text(pl.Name).Style(theme.Text(15, 700, theme.Semi), s.TextColor(theme.Ink), s.GroupHover(s.TextColor(theme.Accent)), s.When(held, s.TextColor(theme.Accent)))
							ui.Text(onlineMeta(pl, true)).Style(theme.Text(12, 500, theme.Body), s.TextColor(theme.Faint))
						})
					})
					ui.Column().Style(s.MarginTop(20)).Children(func() {
						for j, t := range pl.Tracks[:min(3, len(pl.Tracks))] {
							h := float32(44)
							if j < 2 {
								h = 52
							}
							color := theme.Faint
							if j == 0 {
								color = theme.Ink
							}
							ui.Row().Style(s.Height(h), s.Align(s.Start)).Children(func() {
								ui.Text(strconv.Itoa(j+1)).Style(s.Width(32), theme.Text(17, 900, theme.Wide), s.TextColor(color))
								ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
									widget.RatedTitle(t.Title, t.ContentRating, theme.Text(14, 700, theme.Body), s.TextColor(theme.Ink))
									widget.Links(p.links.Artists(t), theme.Muted, theme.Ink, theme.Text(12, 500, theme.Body))
								})
							})
						}
					})
				})
			})
		}
		for range chartCards - len(lists) { // a card is as wide whatever their number
			ui.Box().Style(s.Grow(1), s.Basis(0), s.Padding(16))
		}
	})
}
