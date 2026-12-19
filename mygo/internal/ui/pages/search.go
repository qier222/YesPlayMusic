package pages

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/library"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/online"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/assets"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// Searching waits for typing to stop, and suggestions for less: they are
// shown as the user types.
const (
	searchDelay   = 450 * time.Millisecond
	suggestDelay  = 250 * time.Millisecond
	suggestLimit  = 8
	searchHistory = 12
	fieldHeight   = 56
)

// search is the state of the search page, kept while other pages show.
type search struct {
	text        *ui.Signal[string]
	shown       *ui.Signal[string] // the query whose results show
	focused     *ui.Signal[bool]
	suggestions *ui.Signal[[]string]
	active      *ui.Signal[int] // the suggestion chosen with the keys, -1 for none
	queries     *ui.Signal[[]string]
	hits        *ui.Signal[[]model.SearchHit]
	tab         *ui.Signal[model.SearchKind] // "" for all
	run         *ui.Signal[*searchRun]

	typed      string
	suppressed string // a query just chosen, whose suggestions must not come back
	edits      int    // of the text, so a late timer knows it is stale
	suggests   int
}

func newSearch(recent []string, hits []model.SearchHit) *search {
	return &search{
		text: ui.NewSignal(""), shown: ui.NewSignal(""), focused: ui.NewSignal(false),
		suggestions: ui.NewSignalFunc[[]string](nil, slices.Equal), active: ui.NewSignal(-1),
		queries: ui.NewSignalFunc(recent, slices.Equal), hits: ui.NewSignalFunc(hits, sameHits), tab: ui.NewSignal(model.SearchKind("")),
		run: ui.NewSignal[*searchRun](nil),
	}
}

// searchRun is the results of one query in one source.
type searchRun struct {
	source, query string
	kinds         []model.SearchKind // that show, without those the source turned out not to have
	asked         []model.SearchKind
	results       map[model.SearchKind]*ui.Signal[*model.SearchResult]
	errs          map[model.SearchKind]error
	busy          map[model.SearchKind]*ui.Signal[bool]
	pending       *ui.Signal[int]
}

func (r *searchRun) count(k model.SearchKind) int {
	v := r.results[k].Get()
	if v == nil {
		return 0
	}
	if v.Total > 0 {
		return v.Total
	}
	return resultLen(v, k)
}

func resultLen(v *model.SearchResult, k model.SearchKind) int {
	switch k {
	case model.SearchTracks:
		return len(v.Tracks)
	case model.SearchAlbums:
		return len(v.Albums)
	case model.SearchArtists:
		return len(v.Artists)
	case model.SearchPlaylists:
		return len(v.Playlists)
	}
	return 0
}

func (p *Pages) searchPage() {
	ui.DynamicOn(p.searched, func(searchedIn) { p.searchIn() })
}

// searchedIn is the source searches ask, and whether it runs.
type searchedIn struct {
	source string
	runs   bool
}

func (p *Pages) searched() searchedIn {
	p.Plugins.Watch()
	return searchedIn{p.inUse(), p.Plugins.Current() != nil}
}

// followSearch searches what was searched again in a source that comes in use.
func (p *Pages) followSearch() {
	if p.Plugins == nil || p.Content == nil {
		return
	}
	ui.Watch(p.searched, func(now, _ searchedIn) {
		sp := p.search
		sp.suggests++
		sp.suggestions.Set(nil)
		sp.active.Set(-1)
		if q := sp.shown.Peek(); q != "" {
			p.startSearch(now.source, q)
		}
	})
}

// searchIn is the search page over the source in use.
func (p *Pages) searchIn() {
	sp := p.search
	c := ui.Current()
	source := ui.Untrack(p.inUse)
	local := source == model.SourceLocal
	canSearch := local || p.Content.SourceCan(source, "search")
	canSuggest := !local && canSearch && p.Content.SourceCan(source, "suggest")

	hide := func() {
		sp.suggests++
		sp.suggestions.Set(nil)
		sp.active.Set(-1)
	}
	doSearch := func() {
		q := strings.TrimSpace(sp.text.Peek())
		if q == sp.shown.Peek() {
			return
		}
		sp.shown.Set(q)
		p.startSearch(source, q)
	}
	remember := func(q string) {
		q = strings.TrimSpace(q)
		if q == "" {
			return
		}
		list := slices.DeleteFunc(slices.Clone(sp.queries.Peek()), func(x string) bool { return x == q })
		list = append([]string{q}, list...)
		p.setQueries(list[:min(len(list), searchHistory)])
	}
	suggest := func() {
		hide()
		q := strings.TrimSpace(sp.text.Peek())
		if !canSuggest || !sp.focused.Peek() || q == "" || q == sp.suppressed {
			return
		}
		ticket := sp.suggests
		c.After(suggestDelay, func() {
			if ticket != sp.suggests {
				return
			}
			p.Content.Suggest(source, q, func(got []string) {
				if ticket != sp.suggests || strings.TrimSpace(sp.text.Peek()) != q || !sp.focused.Peek() {
					return
				}
				var out []string
				for _, w := range got {
					w = strings.TrimSpace(w)
					if w != "" && !slices.Contains(out, w) && len(out) < suggestLimit {
						out = append(out, w)
					}
				}
				sp.suggestions.Set(out)
				sp.active.Set(-1)
			})
		})
	}
	changed := func() {
		v := sp.text.Peek()
		if v == sp.typed {
			return
		}
		sp.typed = v
		if strings.TrimSpace(v) != sp.suppressed {
			sp.suppressed = ""
		}
		sp.edits++
		if strings.TrimSpace(v) == "" {
			doSearch()
			suggest()
			return
		}
		edit := sp.edits
		c.After(searchDelay, func() {
			if edit == sp.edits {
				doSearch()
			}
		})
		suggest()
	}
	var field *ui.TextInputElement
	word := func(w string) {
		sp.suppressed = strings.TrimSpace(w)
		hide()
		sp.typed = w
		sp.text.Set(w)
		remember(w)
		doSearch()
		field.Focus()
	}
	keys := func(k ui.TextKey) bool {
		list := sp.suggestions.Peek()
		if len(list) == 0 || k.Mods != 0 {
			return false
		}
		switch k.Key {
		case ui.KeyDown, ui.KeyUp:
			step := 1
			if k.Key == ui.KeyUp {
				step = -1
			}
			i := sp.active.Peek()
			if i < 0 {
				i = map[bool]int{true: 0, false: len(list) - 1}[step > 0]
			} else {
				i = (i + step + len(list)) % len(list)
			}
			sp.active.Set(i)
			return true
		case ui.KeyEnter:
			if i := sp.active.Peek(); i >= 0 {
				word(list[i])
				return true
			}
		case ui.KeyEscape:
			hide()
			return true
		}
		return false
	}

	ui.Box().Style(s.Grow(1), s.MinHeight(0), s.PaddingTop(20)).Children(func() {
		ui.Column().Style(s.Size(s.Percent(100))).Children(func() {
			ui.Box().Style(s.Height(64), s.NoShrink(true))
			ui.Row().Style(
				s.Height(fieldHeight), s.Margin(0, 40), s.PaddingLeft(24), s.PaddingRight(24), s.Radius(28),
				s.Align(s.Center), s.NoShrink(true), theme.FadeColors,
				s.Background(s.RGBA(255, 255, 255, 0.08)),
				s.When(sp.focused.Get, s.Background(s.RGBA(255, 255, 255, 0.11))),
			).Children(func() {
				widget.Icon("search", 24, theme.Muted)
				in := ui.TextInputBase(sp.text).Placeholder(l10n.SearchPlaceholder()).
					OnChange(changed).OnTextKey(keys).OnSubmit(func() {
					sp.suppressed = strings.TrimSpace(sp.text.Peek())
					hide()
					remember(sp.text.Peek())
					doSearch()
				})
				in.OnFocus(func(on bool) {
					sp.focused.Set(on)
					if !on {
						hide()
					}
				}).AutoFocus().Label(l10n.SearchPlaceholder()).Style(
					s.Grow(1), s.MinWidth(0), s.MarginLeft(14), theme.Text(20, 700, theme.Body), theme.Field, s.TextColor(theme.Ink),
				)
				field = in
				ui.Watch(p.Navigation.SearchFocused().Get, func(int, int) { in.Focus() })
				ui.Show(func() bool { return sp.text.Get() != "" }, func() {
					ui.ButtonBase().Label(l10n.ActionClear()).OnClick(func() {
						sp.suppressed = ""
						sp.typed = ""
						sp.text.Set("")
						hide()
						doSearch()
						field.Focus()
					}).Group().Style(s.MarginLeft(12)).Children(func() {
						ui.Icon(assets.Icon("close", 24)).Style(
							s.Size(24), s.TextColor(theme.Muted), s.GroupHover(s.TextColor(theme.Ink)), theme.FadeColors,
						)
					})
				})
			})
			ui.Column().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
				switch {
				case !canSearch:
					ui.Text(l10n.SearchUnsupported()).Style(
						s.Margin(40, 40, 0), theme.Text(15, 600, theme.Body), s.TextColor(theme.Faint),
					)
				default:
					ui.Dynamic(func() {
						if sp.shown.Get() == "" {
							p.searchIdle(source, word)
							return
						}
						if r := sp.run.Get(); r != nil {
							p.searchResults(r, func(h model.SearchHit) { remember(r.query); p.rememberHit(h) })
						}
					})
				}
			})
		})
		ui.Show(func() bool { return len(sp.suggestions.Get()) > 0 }, func() {
			p.suggestionPanel(word)
		})
	})
}

// startSearch searches each kind the source has, at once.
func (p *Pages) startSearch(source, q string) {
	sp := p.search
	if q == "" {
		sp.run.Set(nil)
		return
	}
	r := &searchRun{
		source: source, query: q,
		results: map[model.SearchKind]*ui.Signal[*model.SearchResult]{},
		errs:    map[model.SearchKind]error{},
		busy:    map[model.SearchKind]*ui.Signal[bool]{},
		pending: ui.NewSignal(0),
	}
	kinds := library.SearchKinds
	if source != model.SourceLocal {
		kinds = p.Content.SearchKinds(source)
	}
	for _, k := range model.SearchKinds {
		if k != model.SearchShows && slices.Contains(kinds, k) {
			r.kinds = append(r.kinds, k)
		}
	}
	for _, k := range r.kinds {
		r.results[k] = ui.NewSignal[*model.SearchResult](nil)
		r.busy[k] = ui.NewSignal(false)
	}
	r.pending.Set(len(r.kinds))
	r.asked = r.kinds
	if !slices.Contains(r.kinds, sp.tab.Peek()) {
		sp.tab.Set("")
	}
	sp.run.Set(r)
	for _, k := range r.asked {
		p.search1(source, q, k, 0, func(v *model.SearchResult, err error) {
			r.errs[k] = err
			var se *model.SourceError
			if errors.As(err, &se) && se.Kind == model.SourceUnsupported {
				r.kinds = slices.DeleteFunc(slices.Clone(r.kinds), func(x model.SearchKind) bool { return x == k })
			}
			if v != nil {
				p.Likes.Check(v.Tracks...)
			}
			r.results[k].Set(v)
			r.pending.Set(r.pending.Peek() - 1)
		})
	}
}

// search1 asks the chosen source for a page of a kind; the library answers at
// once.
func (p *Pages) search1(source, q string, k model.SearchKind, offset int, done func(*model.SearchResult, error)) {
	if source == model.SourceLocal {
		done(p.Library.Search(q, k, offset), nil)
		return
	}
	p.Content.Search(source, q, k, offset, done)
}

// more loads the next page of a kind.
func (p *Pages) more(r *searchRun, k model.SearchKind) {
	prev := r.results[k].Peek()
	if prev == nil || r.busy[k].Peek() {
		return
	}
	r.busy[k].Set(true)
	p.search1(r.source, r.query, k, resultLen(prev, k), func(v *model.SearchResult, err error) {
		r.busy[k].Set(false)
		if err != nil || v == nil {
			p.notify(err)
			return
		}
		next := *prev
		next.Tracks = append(slices.Clone(prev.Tracks), v.Tracks...)
		next.Albums = append(slices.Clone(prev.Albums), v.Albums...)
		next.Artists = append(slices.Clone(prev.Artists), v.Artists...)
		next.Playlists = append(slices.Clone(prev.Playlists), v.Playlists...)
		next.More = v.More
		r.results[k].Set(&next)
	})
}

func (p *Pages) notify(err error) {
	if err != nil && p.Notify != nil {
		p.Notify(l10n.ErrorText(err))
	}
}

func (p *Pages) suggestionPanel(word func(string)) {
	sp := p.search
	ui.Column().Label(l10n.SearchSuggestions()).KeepFocus().Style(
		s.Position(s.Absolute), s.Top(20+64+fieldHeight+8), s.Left(40), s.Right(40),
		s.PaddingTop(6), s.PaddingBottom(6), s.Radius(18), s.Background(s.Hex("#17171A")),
		s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.08)),
		s.Shadow(s.BoxShadow{Y: 12, Blur: 38, Color: s.RGBA(0, 0, 0, 0.5)}),
		ui.Animate(&ui.Transition{Opacity: true, Pose: true, Animation: theme.Curve(120*time.Millisecond, theme.EaseOutCubic)}),
		s.Enter(s.Opacity(0), s.Y(-4)), s.Exit(),
	).Children(func() {
		ui.For(sp.suggestions.Get, func(w string) string { return w }, func(w string) {
			on := func() bool { return sp.active.Get() == slices.Index(sp.suggestions.Get(), w) }
			ui.ButtonBase().Label(w).OnClick(func() { word(w) }).Group().Style(
				s.Height(38), s.Margin(0, 6), s.PaddingLeft(12), s.PaddingRight(12), s.Radius(10),
				s.Align(s.Center), s.Background(theme.Clear(theme.Surface)),
				s.Hover(s.Background(s.Hex("#232327"))), s.When(on, s.Background(s.Hex("#232327"))),
			).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Grow(1)).Children(func() {
					ui.Icon(assets.Icon("search", 20)).Style(
						s.Size(18), s.TextColor(theme.Faint), s.GroupHover(s.TextColor(theme.Muted)),
						s.When(on, s.TextColor(theme.Muted)),
					)
					ui.Text(w).Style(s.MarginLeft(10), theme.Text(15, 600, theme.Body), s.TextColor(theme.Ink))
				})
			})
		})
	})
}

// searchIdle is what shows before a search: recent searches and what many
// search now.
func (p *Pages) searchIdle(source string, word func(string)) {
	sp := p.search
	var hot *online.Result[[]model.HotSearch]
	if source != model.SourceLocal {
		hot = p.Content.HotSearches()
	}
	place := ui.NewScrollState()
	defer edgeFade(place)
	ui.ScrollView().TrackScroll(place).Scrollbars(false).Style(s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Padding(40, 32, 200)).Children(func() {
			ui.Show(func() bool { return len(sp.queries.Get()) > 0 }, func() {
				idleTitle(l10n.SearchRecent(), l10n.ActionClearShort(), func() { p.setQueries(nil) })
				ui.Box().Style(s.Height(14))
				tags(sp.queries.Get, word)
				ui.Box().Style(s.Height(36))
			})
			ui.Dynamic(func() {
				if hits := sp.hits.Get(); len(hits) > 0 {
					idleTitle(l10n.SearchRecentResults(), "", nil)
					ui.Box().Style(s.Height(10))
					p.searchHits(hits)
					ui.Box().Style(s.Height(32))
				}
			})
			ui.Dynamic(func() {
				if hot == nil {
					return
				}
				list := hot.Value().Get()
				if list == nil || len(*list) == 0 {
					return
				}
				h := (*list)[:min(len(*list), 10)]
				idleTitle(l10n.SearchHot(), "", nil)
				ui.Box().Style(s.Height(14))
				if len(sp.queries.Get())+len(sp.hits.Get()) > 0 {
					tags(func() []string {
						var w []string
						for _, x := range h {
							w = append(w, x.Word)
						}
						return w
					}, word)
					return
				}
				hotList(h, word)
			})
		})
	})
}

func idleTitle(title, action string, act func()) {
	ui.Row().Style(s.Height(28), s.Margin(0, 8), s.Align(s.Center)).Children(func() {
		ui.Text(title).Style(s.Grow(1), theme.Text(18, 700, theme.Semi), s.TextColor(theme.Ink))
		if act != nil {
			ui.ButtonBase().Label(action).OnClick(act).Group().Style(s.MarginLeft(12)).Children(func() {
				ui.Text(action).Style(
					theme.Text(13, 700, theme.Semi), s.TextColor(theme.Muted), s.GroupHover(s.TextColor(theme.Ink)), theme.FadeColors,
				)
			})
		}
	})
}

func tags(words func() []string, word func(string)) {
	ui.Row().Style(s.Margin(0, 8), s.Wrap(true), s.Gap(8)).Children(func() {
		ui.For(words, func(w string) string { return w }, func(w string) {
			ui.ButtonBase().Label(w).OnClick(func() { word(w) }).Group().Style(
				s.Height(28), s.PaddingX(12), s.Radius(14), s.Align(s.Center),
				s.Background(s.RGBA(255, 255, 255, 0.08)), s.Hover(s.Background(s.RGBA(255, 255, 255, 0.2))), theme.FadeColors, widget.Press(0.95),
			).Children(func() {
				ui.Text(w).Style(theme.Text(13, 700, theme.Semi), s.TextColor(theme.Ink))
			})
		})
	})
}

// columns lays out items in two columns, the left filled first.
func columns(n int, item func(i int)) {
	per := (n + 1) / 2
	ui.Row().Style(s.Align(s.Start), s.Gap(20)).Children(func() {
		for col := range 2 {
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
				for i := col * per; i < min(n, (col+1)*per); i++ {
					item(i)
				}
			})
		}
	})
}

func hotList(hot []model.HotSearch, word func(string)) {
	columns(len(hot), func(i int) {
		h := hot[i]
		ui.ButtonBase().Label(h.Word).OnClick(func() { word(h.Word) }).Style(
			s.Height(56), s.MarginBottom(4), s.PaddingLeft(8), s.PaddingRight(8), s.Radius(12), s.Align(s.Center),
			s.Background(theme.Clear(theme.Surface)), s.Hover(s.Background(theme.Surface)), theme.FadeColors,
		).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Grow(1)).Children(func() {
				color := theme.Faint
				if i < 3 {
					color = theme.Ink
				}
				ui.Text(strconv.Itoa(i+1)).Style(
					s.Width(36), s.TextAlign(s.Center), theme.Text(13, 700, theme.Body), theme.Digits, s.TextColor(color),
				)
				ui.Column().Style(s.MarginLeft(4), s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
					ui.Text(h.Word).Style(theme.Text(15, 700, theme.Semi), s.TextColor(theme.Ink))
					if h.Hint != "" {
						ui.Text(h.Hint).Style(theme.Text(13, 500, theme.Body), s.TextColor(theme.Muted))
					}
				})
			})
		})
	})
}

func kindLabel(k model.SearchKind) string {
	switch k {
	case model.SearchTracks:
		return l10n.TabSongs()
	case model.SearchAlbums:
		return l10n.TabAlbums()
	case model.SearchArtists:
		return l10n.TabArtistSearch()
	case model.SearchPlaylists:
		return l10n.TabPlaylists()
	}
	return string(k)
}

// atQuarter puts what body makes in the middle of the room left, with part
// of what is over above it.
func atQuarter(part float32, body func()) {
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center)).Children(func() {
		ui.Box().Style(s.Grow(part), s.Basis(0))
		body()
		ui.Box().Style(s.Grow(1-part), s.Basis(0))
	})
}

func (p *Pages) searchResults(r *searchRun, opened func(model.SearchHit)) {
	sp := p.search
	ui.Dynamic(func() {
		if r.pending.Get() > 0 {
			atQuarter(0.375, func() { widget.Spinner(28) })
			return
		}
		total, read := 0, len(r.asked) == 0
		var firstErr error
		for _, k := range r.asked {
			total += r.count(k)
			if r.results[k].Get() != nil {
				read = true
			}
			if r.errs[k] != nil && firstErr == nil {
				firstErr = r.errs[k]
			}
		}
		switch {
		// Only an error when all kinds failed.
		case !read && firstErr != nil:
			ui.Text(l10n.ErrorText(firstErr)).Style(s.Margin(40, 40, 0), theme.Text(15, 600, theme.Body), s.TextColor(theme.Faint))
			return
		case total == 0:
			atQuarter(0.375, func() {
				ui.Text(l10n.SearchNoResults(r.query)).Style(s.MarginX(40), theme.Text(24, 700, theme.Semi), s.TextColor(theme.Ink), s.TextAlign(s.Center), s.SingleLine(false), s.MaxLines(2))
			})
			return
		}
		tabs := []model.SearchKind{""}
		if len(r.kinds) <= 1 {
			tabs = nil
		}
		tabs = append(tabs, r.kinds...)
		active := func() model.SearchKind {
			if t := sp.tab.Get(); slices.Contains(tabs, t) {
				return t
			}
			return tabs[0]
		}
		ui.Box().Style(s.Height(22), s.NoShrink(true))
		lineTabs(len(tabs), func(i int) (string, string) {
			if tabs[i] == "" {
				return l10n.ActionAll(), ""
			}
			return kindLabel(tabs[i]), strconv.Itoa(r.count(tabs[i]))
		}, func() int { return slices.Index(tabs, active()) }, func(i int) { sp.tab.Set(tabs[i]) })
		ui.Dynamic(func() {
			k := active()
			if v := r.results[k]; k != "" && v.Get() != nil && resultLen(v.Get(), k) == 0 && !v.Get().More {
				ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.PaddingX(64), widget.FadeIn(220*time.Millisecond)).Children(func() {
					atQuarter(0.35, func() { widget.EmptyMessage(noneOf(k), "", nil) })
				})
				return
			}
			scroll := p.scrolls.at("search/" + r.source + "/" + r.query + "/" + string(k))
			ui.Box().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), widget.FadeIn(220*time.Millisecond)).Children(func() {
				ui.ScrollView().TrackScroll(scroll).Scrollbars(false).Style(s.Size(s.Fill)).Children(func() {
					if k == "" {
						p.searchAll(r, opened)
					} else {
						p.searchKind(r, k, opened)
					}
				})
				trackFade(scroll)
			})
		})
	})
}

// lineTabs are tabs of text over a line, the chosen one underlined.
func lineTabs(n int, item func(i int) (label, count string), chosen func() int, choose func(int)) {
	ui.Box().Style(s.Margin(0, 40), s.NoShrink(true)).Children(func() {
		ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0), s.Height(1), s.Background(s.RGBA(255, 255, 255, 0.08)))
		ui.Row().Style(s.Gap(28)).Children(func() {
			for i := range n {
				label, count := item(i)
				on := func() bool { return chosen() == i }
				ui.ButtonBase().Label(label).OnClick(func() { choose(i) }).Group().Children(func() {
					ui.Column().Children(func() {
						ui.Row().Style(s.Height(28), s.Align(s.Center), s.Gap(6)).Children(func() {
							ui.Text(label).Style(
								theme.Text(20, 700, theme.Semi), s.TextColor(theme.Faint), theme.FadeColors,
								s.GroupHover(s.TextColor(theme.Muted)), s.When(on, s.TextColor(theme.Ink)),
							)
							if count != "" {
								ui.Text(count).Style(
									s.PaddingBottom(2), theme.Text(13, 700, theme.Body), theme.Digits,
									s.TextColor(theme.Faint), s.When(on, s.TextColor(theme.Muted)),
								)
							}
						})
						ui.Box().Style(s.MarginTop(6), s.Height(2), s.Background(theme.Ink), s.Opacity(0), s.When(on, s.Opacity(1)))
					})
				})
			}
		})
	})
}

func resultHeader(title string, right func()) {
	ui.Row().Style(s.Height(32), s.Margin(0, 8), s.Align(s.Center)).Children(func() {
		ui.Text(title).Style(theme.Text(18, 700, theme.Semi), s.TextColor(theme.Ink))
		ui.Box().Style(s.Grow(1))
		if right != nil {
			right()
		}
	})
}

func seeAll(label string, chevron bool, act func()) {
	ui.ButtonBase().Label(label).OnClick(act).Group().Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
			look := s.Of(s.TextColor(theme.Muted), s.GroupHover(s.TextColor(theme.Ink)), theme.FadeColors)
			ui.Text(label).Style(theme.Text(13, 700, theme.Semi), look)
			if chevron {
				ui.Icon(assets.Icon("chevron-right", 16)).Style(s.Size(12), look)
			}
		})
	})
}

func (p *Pages) searchAll(r *searchRun, opened func(model.SearchHit)) {
	sp := p.search
	get := func(k model.SearchKind) *model.SearchResult {
		if sig, ok := r.results[k]; ok {
			if v := sig.Get(); v != nil {
				return v
			}
		}
		return &model.SearchResult{}
	}
	songs, albums, artists, lists := get(model.SearchTracks).Tracks, get(model.SearchAlbums).Albums,
		get(model.SearchArtists).Artists, get(model.SearchPlaylists).Playlists
	ui.Row().Style(s.Padding(24, 32, 200), s.Align(s.Start)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
			if len(songs) > 0 {
				resultHeader(l10n.TabSongs(), nil)
				ui.Box().Style(s.Height(8))
				for i, t := range songs[:min(5, len(songs))] {
					p.resultSong(r, songs, t, i, opened)
				}
				if n := r.count(model.SearchTracks); n > 5 {
					ui.Row().Style(s.Margin(12, 8, 0)).Children(func() {
						seeAll(l10n.SearchViewAllSongs(n), false, func() { sp.tab.Set(model.SearchTracks) })
					})
				}
				ui.Box().Style(s.Height(28))
			}
			if len(albums) > 0 {
				resultHeader(l10n.TabAlbums(), nil)
				ui.Row().Style(s.Margin(10, 8, 0), s.Gap(16), s.Wrap(true), s.Align(s.Start)).Children(func() {
					for _, a := range albums[:min(8, len(albums))] {
						p.resultAlbum(r, a, opened)
					}
				})
				if n := r.count(model.SearchAlbums); n > 8 || get(model.SearchAlbums).More {
					ui.Row().Style(s.Margin(12, 8, 0)).Children(func() {
						seeAll(l10n.SearchViewAllAlbums(n), false, func() { sp.tab.Set(model.SearchAlbums) })
					})
				}
			}
		})
		if len(artists) == 0 && len(lists) == 0 {
			return
		}
		ui.Column().Style(s.Width(444), s.MarginLeft(16), s.NoShrink(true)).Children(func() {
			if len(artists) > 0 {
				resultHeader(l10n.TabArtistSearch(), func() {
					seeAll(l10n.SearchAllCount(r.count(model.SearchArtists)), true, func() { sp.tab.Set(model.SearchArtists) })
				})
				ui.Column().Style(s.Margin(10, 8, 14)).Children(func() {
					for _, a := range artists[:min(2, len(artists))] {
						p.resultArtist(r, a, opened)
					}
				})
			}
			if len(lists) > 0 {
				resultHeader(l10n.TabPlaylists(), func() {
					seeAll(l10n.SearchAllCount(r.count(model.SearchPlaylists)), true, func() { sp.tab.Set(model.SearchPlaylists) })
				})
				ui.Box().Style(s.Height(10))
				for _, pl := range lists[:min(4, len(lists))] {
					p.resultPlaylist(r, pl, opened)
				}
			}
		})
	})
}

// noneOf tells that nothing of a kind was found.
func noneOf(k model.SearchKind) string {
	switch k {
	case model.SearchTracks:
		return l10n.SearchNoSongs()
	case model.SearchAlbums:
		return l10n.SearchNoAlbums()
	case model.SearchArtists:
		return l10n.SearchNoArtists()
	}
	return l10n.SearchNoPlaylists()
}

func (p *Pages) searchKind(r *searchRun, k model.SearchKind, opened func(model.SearchHit)) {
	v := r.results[k].Get()
	if v == nil {
		return // it failed, while others did not
	}
	more := func() {
		ui.Show(func() bool { return v.More }, func() {
			ui.Box().Style(s.MarginTop(20), s.Margin(0, 8)).Children(func() {
				ui.Dynamic(func() {
					label := l10n.ActionLoadMore()
					if r.busy[k].Get() {
						label = l10n.StateLoadingShort()
					}
					widget.Btn(label, "", widget.BtnM, widget.Secondary, func() bool { return !r.busy[k].Get() }, false,
						func() { p.more(r, k) })
				})
			})
		})
	}
	switch k {
	case model.SearchTracks:
		ui.Column().Style(s.Padding(24, 32, 200)).Children(func() {
			for i, t := range v.Tracks {
				p.resultSong(r, v.Tracks, t, i, opened)
			}
			more()
		})
	case model.SearchAlbums:
		ui.Column().Style(s.Padding(24, 40, 200)).Children(func() {
			ui.Row().Style(s.GapX(16), s.GapY(20), s.Wrap(true), s.Align(s.Start)).Children(func() {
				for _, a := range v.Albums {
					p.resultAlbum(r, a, opened)
				}
			})
			more()
		})
	case model.SearchArtists:
		ui.Column().Style(s.Padding(24, 40, 200), s.Width(680)).Children(func() {
			for _, a := range v.Artists {
				p.resultArtist(r, a, opened)
			}
			more()
		})
	case model.SearchPlaylists:
		ui.Column().Style(s.Padding(24, 32, 200), s.Width(680)).Children(func() {
			for _, pl := range v.Playlists {
				p.resultPlaylist(r, pl, opened)
			}
			more()
		})
	}
}

// resultSong is a song found: a double click plays the songs found from it.
func (p *Pages) resultSong(r *searchRun, list []*model.Track, t *model.Track, i int, opened func(model.SearchHit)) {
	current := func() bool {
		c := p.Playback.Current().Get()
		return c != nil && c.Key() == t.Key()
	}
	play := func() {
		if t.Unavailable {
			return
		}
		if current() {
			p.Playback.Toggle()
			return
		}
		p.Playback.Play(playback.Songs{Tracks: list, Origin: model.Origin{Kind: model.FromSearch, Name: l10n.SearchQueueName(r.query)}}, i)
		opened(trackHit(t))
	}
	over := ui.NewSignal(false)
	row := ui.Row().Group().Label(widget.RatingLabel(t.Title, t.ContentRating)).OnHover(over.Set).OnPointer(func(e ui.PointerEvent) {
		if e.Kind == ui.PointerPress && e.Button == 0 && e.Clicks == 2 {
			play()
		}
	})
	held := p.contextMenu(row, func() menu { return p.trackMenu(t) })
	detail := theme.Text(13, 500, theme.Body)
	row.Style(
		s.Height(56), s.PaddingLeft(8), s.PaddingRight(8), s.Radius(14), s.Align(s.Center), theme.FadeColors,
		s.Background(theme.Clear(theme.Surface)), s.Hover(s.Background(theme.Surface)), s.When(held, s.Background(theme.Surface)), s.When(current, s.Background(theme.Surface)),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), dimUnavailable(t)).Children(func() {
			p.songCover(t, 8, 0.5, 16, current, held, play, nil)
			ui.Column().Style(s.Grow(5), s.Basis(0), s.MinWidth(0), s.MarginLeft(12), s.Gap(4)).Children(func() {
				widget.RatedTitle(t.Title, t.ContentRating, theme.Text(15, 700, theme.Semi), s.TextColor(theme.Ink), s.When(current, s.TextColor(theme.Accent)))
				widget.Links(p.links.Artists(t), theme.Muted, theme.Ink, detail)
			})
			ui.Box().Style(s.Grow(3), s.Basis(0), s.MinWidth(0), s.MarginLeft(12)).Children(func() {
				widget.Links(p.links.Album(t), theme.Muted, theme.Ink, detail)
			})
			year := ""
			if t.Year > 0 {
				year = strconv.Itoa(t.Year)
			}
			faint := s.Of(theme.Text(13, 500, theme.Body), s.TextColor(theme.Faint), theme.Digits, s.NoShrink(true))
			ui.Text(year).Style(faint, s.Width(80))
			liked := func() bool { return p.Likes.Has(t.Key()) }
			ui.Show(func() bool { return t.FromPlugin() && (liked() || (over.Get() || held()) && !t.Unavailable) }, func() {
				ui.Box().Style(s.MarginRight(8), s.NoShrink(true)).Children(func() {
					widget.HeartButton(liked, func() { p.Likes.Toggle(t.Key()) }, 16, 28, theme.Muted, theme.Ink)
				})
			})
			ui.Text(songLength(t)).Style(faint, s.Width(40), s.MarginRight(2), s.TextAlign(s.End))
		})
	})
}

func (p *Pages) resultAlbum(r *searchRun, a *model.Album, opened func(model.SearchHit)) {
	b := ui.ButtonBase().Label(widget.RatingLabel(a.Name, a.ContentRating)).OnClick(func() {
		opened(model.SearchHit{Kind: hitAlbum, Source: r.source, ID: a.ID, Title: a.Name, Sub: a.Artist, Cover: a.Cover, ContentRating: a.ContentRating})
		p.open(navigation.Route{Page: navigation.Album, ID: a.ID, Source: r.routeSource()})
	})
	held := p.contextMenu(b, func() menu { return p.albumMenu(a) })
	b.Group().Style(s.Width(124)).Children(func() {
		ui.Column().Children(func() {
			ui.Box().Style(s.Size(124), s.Radius(12), s.Overflow(s.Clip)).Children(func() {
				ui.Box().Style(s.Size(124), s.GroupHover(s.Scale(1.06)), s.When(held, s.Scale(1.06)), coverGrow).Children(func() {
					widget.Cover(p.Artwork, a.Cover, 124, 0)
				})
			})
			ui.Box().Style(s.Width(s.Fill), s.MarginTop(8)).Children(func() {
				widget.RatedTitle(a.Name, a.ContentRating, theme.Text(13, 700, theme.Semi), s.TextColor(theme.Ink))
			})
			if a.Year > 0 {
				ui.Text(strconv.Itoa(a.Year)).Style(s.MarginTop(2), theme.Text(12, 600, theme.Body), theme.Digits, s.TextColor(theme.Faint))
			}
		})
	})
}

func (p *Pages) resultArtist(r *searchRun, a *model.Artist, opened func(model.SearchHit)) {
	b := ui.ButtonBase().Label(a.Name).OnClick(func() {
		opened(model.SearchHit{Kind: hitArtist, Source: r.source, ID: a.ID, Title: a.Name, Cover: a.Cover})
		p.open(navigation.Route{Page: navigation.Artist, ID: a.ID, Source: r.routeSource()})
	})
	held := p.contextMenu(b, func() menu {
		if !remoteSource(a.Source) {
			return p.artistMenu(a, "")
		}
		return p.remoteArtistMenu(a, true)
	})
	b.Group().Style(s.MarginBottom(16)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Grow(1)).Children(func() {
			ui.Box().Style(s.Size(48), s.Radius(24), s.Overflow(s.Clip), s.GroupHover(s.Scale(1.06)), s.When(held, s.Scale(1.06)), coverGrow).Children(func() {
				widget.Cover(p.Artwork, a.Cover, 48, 24)
			})
			ui.Text(a.Name).Style(s.MarginLeft(14), s.Grow(1), s.MinWidth(0), theme.Text(15, 700, theme.Semi), s.TextColor(theme.Ink))
			if p.canFollow(a) {
				ui.DynamicOn(p.marks.at(artistKey(a), a.Following).Get, func(on bool) {
					icon, label := "", l10n.ActionFollow()
					if on {
						icon, label = "check", l10n.ActionFollowing()
					}
					widget.Btn(label, icon, widget.BtnS, widget.Secondary, nil, false, func() { p.toggleFollow(a, p.followFailed) })
				})
			}
		})
	})
}

func (p *Pages) resultPlaylist(r *searchRun, pl *model.Playlist, opened func(model.SearchHit)) {
	sub := onlineMeta(&model.Playlist{Owner: pl.Owner, Count: pl.Count}, true)
	b := ui.ButtonBase().Label(pl.Name).OnClick(func() {
		opened(model.SearchHit{Kind: hitPlaylist, Source: r.source, ID: pl.ID, Title: pl.Name, Sub: pl.Owner, Cover: pl.Cover})
		p.open(navigation.Route{Page: navigation.Playlist, ID: pl.ID, Source: r.source})
	})
	held := p.contextMenu(b, func() menu { return p.remotePlaylistMenu(*pl, sub) })
	b.Style(
		s.Height(56), s.MarginBottom(4), s.PaddingLeft(8), s.PaddingRight(8), s.Radius(12), s.Align(s.Center),
		s.Background(theme.Clear(theme.Surface)), s.Hover(s.Background(theme.Surface)), s.When(held, s.Background(theme.Surface)), theme.FadeColors,
	).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Grow(1)).Children(func() {
			widget.Cover(p.Artwork, pl.Cover, 44, 8)
			ui.Column().Style(s.MarginLeft(14), s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
				ui.Text(pl.Name).Style(theme.Text(15, 700, theme.Semi), s.TextColor(theme.Ink))
				if sub != "" {
					ui.Text(sub).Style(theme.Text(13, 500, theme.Body), s.TextColor(theme.Muted))
				}
			})
		})
	})
}

var coverGrow = ui.Animate(&ui.Transition{Pose: true, Animation: theme.Curve(400*time.Millisecond, theme.EaseOut)})

// setQueries sets the recent searches and keeps them.
func (p *Pages) setQueries(list []string) {
	p.search.queries.Set(list)
	p.keepSearches()
}

func (p *Pages) keepSearches() {
	if p.SaveSearches != nil {
		p.SaveSearches(p.search.queries.Peek(), p.search.hits.Peek())
	}
}

// routeSource is the source of the pages results open: the library's own have
// none.
func (r *searchRun) routeSource() string {
	if r.source == model.SourceLocal {
		return ""
	}
	return r.source
}
