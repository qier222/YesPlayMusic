package pages

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/assets"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// Coverflow is drawn as an iPod's: all covers seen from one point at the
// middle of the stage, those at the sides not smaller but turned 75 degrees
// and pushed back, their inner edges far. The lengths are those of a stage
// 900 high, and grow and shrink with it.
const (
	flowDesignHeight = 900
	flowDesignSize   = 487.2
	flowDesignTop    = 172 // of the cover at the front
	flowAngle        = 75
	flowCamera       = 2000 // how far the viewer is from the stage
	flowGap          = 420  // from the middle to the first cover at a side
	flowDepth        = 745  // how far back the covers at the sides are
	flowStep         = 165  // between covers at a side
	flowPace         = 120  // DIPs dragged per cover
	flowReflection   = 0.42 // of a cover's height
)

var black = s.Hex("#000000")

// flowMetrics are the stage and its lengths for a page of a size.
type flowMetrics struct {
	scale, size, coverTop, stripPadTop, stripHeight float32
	camera, gap, depth, step, pace                  float32
}

func newFlowMetrics(w, h float32) flowMetrics {
	k := min(max(min(h/flowDesignHeight, w/780), 0.45), 2.5)
	size := flowDesignSize * k
	top := max(84, h*((flowDesignTop+flowDesignSize/2)/flowDesignHeight)-size/2)
	return flowMetrics{
		scale: k, size: size, coverTop: top, stripPadTop: 32 * k, stripHeight: 560 * k,
		camera: flowCamera * k, gap: flowGap * k, depth: flowDepth * k, step: flowStep * k, pace: flowPace * k,
	}
}

func (m flowMetrics) stripTop() float32   { return m.coverTop - m.stripPadTop }
func (m flowMetrics) fadeTop() float32    { return m.coverTop + 412.8*m.scale }
func (m flowMetrics) fadeHeight() float32 { return 111.36 * m.scale }
func (m flowMetrics) titleTop() float32   { return m.coverTop + m.size + 9.8*m.scale }

// flowPose is where a cover d places from the front is: moved along x and
// back, turned by angle degrees, the inner edge far. shade darkens it, and
// reflection is how clear its reflection is.
type flowPose struct {
	x, z, angle, shade, reflection float32
}

func (m flowMetrics) pose(d float32) flowPose {
	ad := float32(math.Abs(float64(d)))
	k := min(ad, 1)
	sign := float32(1)
	if d < 0 {
		sign = -1
	}
	off := k * m.gap
	if ad > 1 {
		off += (ad - 1) * m.step
	}
	return flowPose{
		x: sign * off, z: k * m.depth, angle: sign * flowAngle * k,
		shade: min(0.08*ad, 0.48), reflection: max(0.24-0.02*ad, 0.12),
	}
}

// edges are where the cover's edges are seen on the stage, from its middle.
func (m flowMetrics) edges(p flowPose) (left, right float32) {
	a := float64(p.angle) * math.Pi / 180
	project := func(side float32) float32 {
		x := p.x + side*m.size/2*float32(math.Cos(a))
		z := p.z - side*m.size/2*float32(math.Sin(a)) // the edge toward the middle goes back
		return x * m.camera / (m.camera + z)
	}
	return project(-1), project(1)
}

// shown reports whether a cover is seen on a stage w wide.
func (m flowMetrics) shown(p flowPose, w float32) bool {
	left, right := m.edges(p)
	return min(left, right) < w/2 && max(left, right) > -w/2
}

// flowItem is a cover of Coverflow.
type flowItem struct {
	key, title, sub, cover string
	round                  bool
	open                   navigation.Route // the page it opens, none when Page is 0
	play                   func()
	playing                func() bool // that it is what plays
	menu                   func() menu
}

type coverflow struct {
	p        *Pages
	ctx      *ui.Context // its clock, which a test moves
	tab      *ui.Signal[string]
	pos      *ui.Animated
	target   int
	dir      int // of the last move: 1 brings a cover in from the right
	dragging bool
	dragged  bool    // the last press ended a drag
	start    float32 // where the drag began, in covers
	startX   float32
	samples  []dragSample
	touched  flowTouch
	items    *ui.Memo[[]flowItem]
	metrics  *ui.Memo[flowMetrics]
	width    *ui.Memo[float32]
	front    *ui.Signal[bool] // the pointer is over the front cover
	held     *ui.Signal[int]  // the cover whose button is pressed, or -1
	moved    *ui.Signal[int]  // counts the moves, for the title
	page     ui.Element       // takes the keys
}

// coverflow is the library's covers in 3D, filling the window.
func (p *Pages) coverflow(tab string) {
	if tab == "" || tab == navigation.Artists && !ui.Untrack(p.hasArtistTab) {
		tab = navigation.Albums
	}
	cf := &coverflow{p: p, ctx: ui.Current(), tab: ui.NewSignal(tab), front: ui.NewSignal(false), held: ui.NewSignal(-1), moved: ui.NewSignal(0)}
	ui.Watch(p.hasArtistTab, func(has, _ bool) {
		if !has && cf.tab.Peek() == navigation.Artists {
			cf.tab.Set(navigation.Albums)
		}
	})
	cf.items = ui.NewMemoFunc(func() []flowItem { return cf.itemsOf(cf.tab.Get()) }, nil)
	cf.target = ui.Untrack(func() int { return cf.startAt(cf.items.Get()) })
	cf.pos = ui.NewAnimated(float32(cf.target), shelfSpring)
	restart := func() {
		cf.target = cf.startAt(cf.items.Peek())
		cf.dir = 0
		cf.pos.Jump(float32(cf.target))
		cf.moved.Set(cf.moved.Peek() + 1)
	}
	// Another tab or source starts at what plays, at once.
	type place struct{ tab, source string }
	ui.Watch(func() place { return place{cf.tab.Get(), p.mineOf()} }, func(place, place) { restart() })
	p.keepMine()
	ui.Watch(func() int { return len(cf.items.Get()) }, func(n, before int) {
		if before == 0 && n > 0 {
			restart()
		} else if n > 0 && cf.target >= n {
			cf.target = n - 1
			cf.pos.Jump(float32(cf.target))
		}
	})
	// On the songs, the song that starts comes to the front.
	ui.Watch(func() string {
		if t := p.Playback.Current().Get(); t != nil {
			return t.Key()
		}
		return ""
	}, func(key, _ string) {
		if cf.tab.Peek() != navigation.Songs || key == "" || cf.dragging || cf.touched.on {
			return
		}
		if i := slices.IndexFunc(cf.items.Peek(), func(it flowItem) bool { return it.key == key }); i >= 0 {
			cf.goTo(i)
		}
	})

	page := ui.Box().Label(l10n.Coverflow).Focusable().AutoFocus().OnKey(cf.key)
	cf.page = page
	size := page.Size()
	cf.width = ui.NewMemo(func() float32 { return size.Get().Width })
	cf.metrics = ui.NewMemo(func() flowMetrics { return newFlowMetrics(size.Get().Width, size.Get().Height) })
	page.Style(s.Size(s.Fill), s.Background(black), s.Overflow(s.Clip)).Children(func() {
		cf.wash()
		cf.strip()
		ui.Box().IgnoreInput(true).Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0),
			s.Top(func() float32 { return cf.metrics.Get().fadeTop() }),
			s.Height(func() float32 { return cf.metrics.Get().fadeHeight() }),
			ui.GradientFill(ui.LinearGradient{From: theme.Clear(black), To: black, Angle: 180}),
		)
		ui.Box().IgnoreInput(true).Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0), s.Background(black),
			s.Top(func() float32 { m := cf.metrics.Get(); return m.fadeTop() + m.fadeHeight() - 1 }),
		)
		ui.Show(func() bool { return len(cf.items.Get()) == 0 }, func() {
			ui.Column().Style(s.Position(s.Absolute), s.Insets(0), s.Align(s.Center), s.Justify(s.Center), s.PaddingBottom(36)).
				Children(func() {
					ui.Dynamic(cf.nothing)
				})
		})
		ui.Box().DragWindow().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Height(80))
		cf.pills()
		cf.title()
	})
}

// nothing says why there are no covers, and reads them again after a failure
// if asked.
func (cf *coverflow) nothing() {
	title := func(text string) {
		ui.Text(text).Style(theme.Text(30, 900, theme.Wide), s.TextColor(theme.White), s.TextAlign(s.Center))
	}
	faint := s.RGBA(255, 255, 255, 0.6)
	tab := cf.tab.Get()
	switch loading, err := cf.p.myState(tab); {
	case err != nil:
		title(l10n.StateLoadFailed())
		ui.Text(l10n.ErrorText(err)).Style(s.MarginTop(10), theme.Text(15, 600, theme.Body), s.TextColor(faint),
			s.TextAlign(s.Center), s.SingleLine(false), s.MaxLines(2))
		ui.Box().Style(s.Height(24))
		widget.Btn(l10n.ActionRetry(), "", widget.BtnM, widget.Secondary, nil, false, cf.p.retryMine)
	case loading && cf.p.mineOf() == model.SourceLocal: // a scan shows its songs as they come
	case loading:
		ui.Text(l10n.StateLoading()).Style(theme.Text(15, 600, theme.Body), s.TextColor(faint))
	default:
		title(noMusic(tab))
	}
}

// byFile are tracks in the order of their files, as Flutter's Coverflow lists
// a local library's songs, where the library lists the newest first.
func byFile(tracks []*model.Track) []*model.Track {
	out := slices.Clone(tracks)
	slices.SortStableFunc(out, func(x, y *model.Track) int { return cmp.Compare(x.ID, y.ID) })
	return out
}

// itemsOf are the covers of a tab of the library.
func (cf *coverflow) itemsOf(tab string) []flowItem {
	p := cf.p
	current := func(key string) func() bool {
		return func() bool {
			t := p.Playback.Current().Get()
			return t != nil && t.Key() == key
		}
	}
	origin := func() model.Origin { return p.Playback.Origin().Get() }
	var out []flowItem
	switch tab {
	case navigation.Songs:
		tracks := byFile(p.myTracks())
		songs := playback.Songs{Tracks: tracks, Origin: model.Origin{Kind: model.FromLibrary}}
		for i, t := range tracks {
			out = append(out, flowItem{
				key: t.Key(), title: t.Title, sub: t.ArtistNames(), cover: t.Cover,
				play: func() { p.Playback.Play(songs, i) }, playing: current(t.Key()),
				menu: func() menu { return p.trackMenu(t) },
			})
		}
	case navigation.Albums:
		for _, a := range p.myAlbums() {
			out = append(out, flowItem{
				key: a.ID, title: a.Name, sub: a.Artist, cover: a.Cover,
				open: navigation.Route{Page: navigation.Album, ID: a.ID, Source: a.Source},
				play: func() { p.playAlbum(a, false) },
				playing: func() bool {
					o := origin()
					return o.Kind == model.FromAlbum && o.Name == a.Name && o.Source == a.Source
				},
				menu: func() menu { return p.albumMenu(a) },
			})
		}
	case navigation.Playlists:
		for _, pl := range p.Playlists.List().Get() {
			out = append(out, flowItem{
				key: pl.ID, title: pl.Name, sub: onlineMeta(&pl, true), cover: pl.Cover,
				open: navigation.Route{Page: navigation.Playlist, ID: pl.ID, Source: pl.Source},
				play: func() { p.playPlaylist(pl.Source, pl.ID, false) },
				playing: func() bool {
					o := origin()
					return o.Kind == model.FromPlaylist && o.ID == pl.ID && o.Source == pl.Source
				},
				menu: func() menu {
					play := func(shuffled bool) func() { return func() { p.playPlaylist(pl.Source, pl.ID, shuffled) } }
					return p.playlistMenu(pl, playlistMeta(pl), play(false), play(true))
				},
			})
		}
	case navigation.Artists:
		for _, a := range p.myArtists() {
			sub := p.artistCount(a)
			if remoteSource(a.Source) {
				it := flowItem{
					key: cmp.Or(a.ID, a.Name), title: a.Name, sub: sub, cover: a.Cover, round: true,
					play:    func() {},
					playing: func() bool { o := origin(); return o.Kind == model.FromLibrary && o.Name == a.Name },
					menu:    func() menu { return p.mineArtistMenu(a, sub) },
				}
				if a.ID != "" && p.Content.SourceCan(a.Source, "artist") {
					it.open = navigation.Route{Page: navigation.Artist, ID: a.ID, Source: a.Source}
					it.play = func() { p.playArtist(a, true) }
				}
				out = append(out, it)
				continue
			}
			name := l10n.HotTracksOf(a.Name)
			out = append(out, flowItem{
				key: a.ID, title: a.Name, sub: sub, cover: a.Cover, round: true,
				open: navigation.Route{Page: navigation.Artist, ID: a.ID},
				play: func() {
					if work, ok := p.Library.Work(a.ID); ok {
						p.Playback.PlayShuffled(playback.Songs{Tracks: work.Songs, Origin: model.Origin{Kind: model.FromLibrary, Name: name}})
					}
				},
				playing: func() bool { o := origin(); return o.Kind == model.FromLibrary && o.Name == name },
				menu:    func() menu { return p.artistMenu(a, sub) },
			})
		}
	}
	return out
}

// startAt is where a tab starts: at what plays, or the album of the song
// that plays.
func (cf *coverflow) startAt(items []flowItem) int {
	return ui.Untrack(func() int {
		if i := slices.IndexFunc(items, func(it flowItem) bool { return it.playing() }); i >= 0 {
			return i
		}
		if t := cf.p.Playback.Current().Get(); t != nil && cf.tab.Peek() == navigation.Albums {
			if i := slices.IndexFunc(items, func(it flowItem) bool { return it.key == t.Album.ID }); i >= 0 {
				return i
			}
		}
		return 0
	})
}

func (cf *coverflow) goTo(i int) {
	n := len(cf.items.Peek())
	if n == 0 {
		return
	}
	i = min(max(i, 0), n-1)
	if i != cf.target {
		cf.dir = 1
		if i < cf.target {
			cf.dir = -1
		}
		cf.target = i
		cf.moved.Set(cf.moved.Peek() + 1)
	}
	cf.dragging = false
	cf.pos.Animate(float32(i), shelfSpring)
}

func (cf *coverflow) current() (flowItem, bool) {
	items := cf.items.Peek()
	if cf.target < 0 || cf.target >= len(items) {
		return flowItem{}, false
	}
	return items[cf.target], true
}

func (cf *coverflow) open(it flowItem) {
	if it.open.Page != 0 {
		cf.p.open(it.open)
	}
}

func (cf *coverflow) key(e ui.KeyEvent) bool {
	switch e.Key {
	case ui.KeyLeft:
		cf.goTo(cf.target - 1)
	case ui.KeyRight:
		cf.goTo(cf.target + 1)
	case ui.KeyEscape:
		cf.p.Navigation.Back()
	case ui.KeySpace:
		cf.p.Playback.Toggle()
	case ui.KeyEnter:
		if it, ok := cf.current(); ok {
			cf.open(it)
		}
	default:
		return false
	}
	return true
}

// wash is the color of the front cover at the top, down to black.
func (cf *coverflow) wash() {
	cover := func() string {
		cf.moved.Get()
		if it, ok := cf.current(); ok {
			return it.cover
		}
		return "\x00" // none
	}
	ui.Box().IgnoreInput(true).Style(s.Position(s.Absolute), s.Insets(0)).Children(func() {
		ui.DynamicOn(func() s.Color {
			c := cover()
			if c == "\x00" {
				return s.Color{}
			}
			return colorsOf(cf.p.Palettes.Of(c)).deep
		}, func(deep s.Color) {
			fill := ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{{Color: s.Hex("#1C1C20")}, {Color: black, At: 0.7}, {Color: black, At: 1}}}
			if deep != (s.Color{}) {
				fill = ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
					{Color: deep}, {Color: mix(deep, black, 0.45), At: 0.38}, {Color: black, At: 0.62}, {Color: black, At: 1},
				}}
			}
			ui.Box().Style(
				s.Position(s.Absolute), s.Insets(0), ui.GradientFill(fill),
				ui.Animate(&ui.Transition{Opacity: true, Animation: theme.Curve(300*time.Millisecond, theme.EaseOut)}),
				s.Enter(s.Opacity(0)),
			)
		})
	})
}

// mix is the color t of the way from a to b.
func mix(a, b s.Color, t float32) s.Color {
	l := func(x, y uint8) uint8 { return uint8(float32(x) + (float32(y)-float32(x))*t + 0.5) }
	return s.RGBA(l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), float32(l(a.A, b.A))/255)
}

// flowSlot is a cover in view. It points at its item, which has funcs: For
// compares an item as it is, and makes its row anew when they differ.
type flowSlot struct {
	item *flowItem
	i    int
}

// strip is the covers, dragged, wheeled or clicked.
func (cf *coverflow) strip() {
	slots := ui.NewMemoFunc(func() []flowSlot {
		items := cf.items.Get()
		m, w, idx := cf.metrics.Get(), cf.width.Get(), cf.pos.Get()
		if len(items) == 0 || m.pace <= 0 {
			return nil
		}
		// The library may have thousands of songs: only those in view are made.
		reach := int(math.Ceil(float64(w/2/m.pace))) + 2
		lo := max(0, int(math.Floor(float64(idx)))-reach)
		hi := min(len(items)-1, int(math.Ceil(float64(idx)))+reach)
		var out []flowSlot
		for i := lo; i <= hi; i++ {
			if m.shown(m.pose(float32(i)-idx), w) {
				out = append(out, flowSlot{&items[i], i})
			}
		}
		return out
	}, func(a, b []flowSlot) bool {
		return slices.EqualFunc(a, b, func(x, y flowSlot) bool { return x.i == y.i && x.item.key == y.item.key })
	})
	area := ui.Box().Style(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Cursor(s.CursorPointer),
		s.Top(func() float32 { return cf.metrics.Get().stripTop() }),
		s.Height(func() float32 { return cf.metrics.Get().stripHeight }),
	)
	area.OnPointer(cf.pointer).OnScroll(cf.scroll)
	area.Children(func() {
		ui.For(slots.Get, func(sl flowSlot) string { return strconv.Itoa(sl.i) + "/" + sl.item.key }, cf.cover)
	})
}

func (cf *coverflow) pointer(e ui.PointerEvent) {
	if e.Button != 0 || len(cf.items.Peek()) == 0 {
		return
	}
	m := cf.metrics.Peek()
	now := cf.ctx.Now()
	switch e.Kind {
	case ui.PointerPress:
		cf.pos.Stop()
		cf.start, cf.startX = cf.pos.Peek(), e.X
		cf.samples = []dragSample{{now, e.X}}
		cf.touched.on = false
		if e.Clicks == 2 {
			if i := cf.at(e.X); i == cf.target {
				if it, ok := cf.current(); ok {
					cf.act(it)
				}
			}
		}
	case ui.PointerMove:
		if cf.samples == nil {
			return
		}
		if !cf.dragging && math.Abs(float64(e.X-cf.startX)) < 1 {
			return
		}
		cf.dragging = true
		n := float32(len(cf.items.Peek()))
		cf.pos.Jump(min(max(cf.start-(e.X-cf.startX)/m.pace, -flowOver), n-1+flowOver))
		cf.samples = append(cf.samples, dragSample{now, e.X})
	case ui.PointerRelease, ui.PointerCancel:
		if cf.samples == nil {
			return
		}
		if cf.dragging {
			// A drag begun on the front cover's button takes the focus away
			// with that button as it leaves the front: the arrows would go
			// dead. Refocused first, as goTo's rebuild cancels this press.
			cf.page.Focus(ui.FocusOptions{PreventScroll: true})
			v := velocityOf(append(cf.samples, dragSample{now, e.X}), now)
			cf.goTo(int(math.Round(float64(cf.pos.Peek() - v/m.pace*flowFling))))
		} else if e.Kind == ui.PointerRelease {
			if i := cf.at(e.X); i >= 0 && i != cf.target {
				cf.goTo(i)
			} else {
				cf.pos.Animate(float32(cf.target), shelfSpring)
			}
		}
		cf.samples = nil
		cf.dragged, cf.dragging = cf.dragging, false
	}
}

// velocityOf is how fast a drag went over its last 100 milliseconds, in DIPs
// a second.
func velocityOf(samples []dragSample, now time.Time) float32 {
	first := len(samples) - 1
	for first > 0 && now.Sub(samples[first-1].at) <= 100*time.Millisecond {
		first--
	}
	a, b := samples[first], samples[len(samples)-1]
	dt := b.at.Sub(a.at).Seconds()
	if dt <= 0 {
		return 0
	}
	return float32(float64(b.x-a.x) / dt)
}

// at is the cover at x on the strip, the nearest of those there, or -1.
func (cf *coverflow) at(x float32) int {
	m, w, idx := cf.metrics.Peek(), cf.width.Peek(), cf.pos.Peek()
	best, bestD := -1, float32(math.Inf(1))
	for i := range cf.items.Peek() {
		d := float32(i) - idx
		if abs32(d) > 30 {
			continue
		}
		left, right := m.edges(m.pose(d))
		if x-w/2 >= min(left, right) && x-w/2 <= max(left, right) && abs32(d) < bestD {
			best, bestD = i, abs32(d)
		}
	}
	return best
}

func abs32(x float32) float32 { return float32(math.Abs(float64(x))) }

// act is what the button on the front cover does: pause or go on with what
// plays, else play it, else open it.
func (cf *coverflow) act(it flowItem) {
	switch {
	case it.playing():
		cf.p.Playback.Toggle()
	case it.play != nil:
		it.play()
	default:
		cf.open(it)
	}
}

// cover is a cover on the strip with its reflection.
func (cf *coverflow) cover(sl flowSlot) {
	it, i := *sl.item, sl.i
	pose := func() flowPose { return cf.metrics.Get().pose(float32(i) - cf.pos.Get()) }
	isFront := ui.NewMemo(func() bool { return abs32(float32(i)-cf.pos.Get()) < 0.5 })
	size := func() float32 { return cf.metrics.Get().size }
	radius := float32(0)
	if it.round {
		radius = 10000
	}
	el := ui.Column().Label(it.title)
	el.Style(
		s.Position(s.Absolute), s.Width(size), s.Height(func() float32 { return size() * (1 + flowReflection) }),
		s.Left(func() float32 { return cf.width.Get()/2 - size()/2 }),
		s.Top(func() float32 { return cf.metrics.Get().stripPadTop }),
		s.ZIndex(func() int { return -int(abs32(float32(i)-cf.pos.Get()) * 100) }),
		s.Origin(0.5, 0.5/(1+flowReflection)),
		ui.Transforms(func() []s.Transform {
			p := pose()
			// Moved and pushed back before the perspective is taken, so the
			// covers at the sides draw in toward the stage's middle. The turn
			// goes the other way from Flutter's, whose positive turn takes
			// the left edge back.
			return []s.Transform{{X: p.x, Z: -p.z, RotateY: -p.angle}, {Perspective: cf.metrics.Get().camera}}
		}),
	).Children(func() {
		// Nothing here clips: a clip under the 3D transform is masked anew on
		// the CPU each frame it moves (see widget.SquarePicture).
		round := s.Radius(radius)
		ui.Box().Style(s.Width(size), s.Height(size), round, s.NoShrink(true)).Children(func() {
			flowArt(cf.p, it, size, 0)
			ui.Box().IgnoreInput(true).Style(
				s.Position(s.Absolute), s.Insets(0), round, s.Background(black),
				ui.LiveOpacity(func() float32 { return pose().shade }),
			)
			// The pressed button stays, hidden, while the drag that began on
			// it takes another cover to the front: it holds the pointer.
			layered := ui.NewMemo(func() bool { return isFront.Get() || cf.held.Get() == i })
			ui.Show(layered.Get, func() { cf.frontLayer(it, i, isFront.Get) })
		})
		ui.Box().IgnoreInput(true).Style(
			s.Width(size), s.Height(func() float32 { return size() * flowReflection }), s.NoShrink(true),
			ui.LiveOpacity(func() float32 { return pose().reflection }),
		).Children(func() {
			whole := it.round || it.cover == ""
			if whole {
				ui.Box().Style(
					s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(size), s.Height(size), round, s.ScaleY(-1),
				).Children(func() { flowArt(cf.p, it, size, 0) })
			} else {
				flowArt(cf.p, it, size, flowReflection)
			}
			// The reflection fades out down: the floor under it is black.
			ui.Box().Style(
				s.Position(s.Absolute), s.Insets(0),
				ui.GradientFill(ui.LinearGradient{From: theme.Clear(black), To: black, Angle: 180}),
			)
			if whole {
				// The rest of the upside-down picture, which nothing cuts off,
				// goes under the floor's black.
				ui.Box().Style(
					s.Position(s.Absolute), s.Left(0), s.Width(size), s.Background(black),
					s.Top(func() float32 { return size()*flowReflection - 1 }),
					s.Height(func() float32 { return size()*(1-flowReflection) + 1 }),
				)
			}
		})
	})
}

// flowArt is a cover's picture, dark gray with an icon without one.
// With mirror above 0, that share of its bottom upside down.
func flowArt(p *Pages, it flowItem, size func() float32, mirror float32) {
	if it.cover != "" {
		// Read in steps of 128 pixels, so that a window changing size does not
		// read them all again; the reflection shares the picture.
		px := float64(ui.Untrack(size) * ui.Current().Scale().Peek())
		pixels := min(max(int(math.Ceil(px/128))*128, 128), 4096)
		if it.round {
			widget.RoundPicture(p.Artwork, it.cover, pixels)
		} else {
			widget.SquarePicture(p.Artwork, it.cover, pixels, mirror)
		}
		return
	}
	icon := "music"
	if it.round {
		icon = "user"
	}
	ui.Row().Style(s.Size(s.Fill), s.When(it.round, s.Radius(10000)), s.Background(s.Hex("#1C1C1E")), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		side := func() float32 { return size() * 96 / flowDesignSize }
		ui.Icon(assets.Icon(icon, 24)).Style(s.Width(side), s.Height(side), s.TextColor(theme.White.Alpha(0.18)))
	})
}

// frontLayer is on the front cover: its menu, and the button that shows as
// the pointer comes over it.
func (cf *coverflow) frontLayer(it flowItem, i int, isFront func() bool) {
	// A double click on it is the strip's (coverflow.pointer): a handler
	// here would take the drags that start on the front cover.
	layer := ui.Row().OnHover(func(on bool) {
		if ui.Untrack(isFront) {
			cf.front.Set(on)
		}
	})
	if it.menu != nil {
		cf.p.contextMenu(layer, it.menu)
	}
	k := func() float32 { return cf.metrics.Get().scale }
	side := func() float32 { return min(max(80*k(), 64), 108) }
	iconSize := func() float32 { return min(max(36*k(), 28), 48) }
	playing := func() bool { return it.playing() && cf.p.Playback.Playing().Get() }
	icon := func() string {
		switch {
		case playing():
			return "pause"
		case it.playing() || it.play != nil:
			return "play"
		}
		return "arrow-right"
	}
	tip := func() string {
		switch icon() {
		case "pause":
			return l10n.ActionPause()
		case "play":
			return l10n.ActionPlay()
		}
		return l10n.ActionOpen()
	}
	shown := func() bool { return cf.front.Get() && isFront() }
	layer.Style(
		s.Position(s.Absolute), s.Insets(0), s.Align(s.Center), s.Justify(s.Center), s.When(it.round, s.Radius(10000)),
		s.Background(s.RGBA(0, 0, 0, 0.25)), theme.FadeOpacity, s.Opacity(0), s.When(shown, s.Opacity(1)),
	).Children(func() {
		// The button takes the presses on it, which the strip needs to drag,
		// as Flutter's drag wins over a tap. The strip spans the window.
		b := ui.ButtonBase().Label(tip).Tooltip(tip).OnClick(func() {
			if !cf.dragged {
				cf.act(it)
			}
		}).OnPointer(func(e ui.PointerEvent) {
			switch e.Kind {
			case ui.PointerPress:
				cf.held.Set(i)
			case ui.PointerRelease, ui.PointerCancel:
				defer cf.held.Set(-1)
			}
			e.X, e.Clicks = e.Window.X, 1
			cf.pointer(e)
		}).Group()
		b.Style(
			widget.Press(0.94), s.GroupHover(s.Scale(1.06)), s.Scale(0.88), s.When(shown, s.Scale(1)),
		).Children(func() {
			ui.Row().Style(
				s.Width(side), s.Height(side), s.Radius(func() float32 { return side() / 2 }),
				s.Background(theme.White), s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				ui.Icon(func() *ui.SVG { return assets.Icon(icon(), 24) }).Style(
					s.Width(iconSize), s.Height(iconSize), s.TextColor(theme.Ground),
				)
			})
		})
	})
}

// pills are the tabs at the top.
func (cf *coverflow) pills() {
	pill := func(tab, label string) {
		active := func() bool { return cf.tab.Get() == tab }
		ui.ButtonBase().Role(ui.RoleTab).Label(label).AccessSelected(active).OnClick(func() { cf.tab.Set(tab) }).Group().
			Style(widget.Press(0.95)).Children(func() {
			ui.Row().Style(
				s.Height(40), s.PaddingX(16), s.Gap(6), s.Radius(20), s.Align(s.Center), theme.FadeColors,
				s.Background(theme.White.Alpha(0.08)), s.GroupHover(s.Background(theme.White.Alpha(0.12))),
				s.GroupPressed(s.Background(theme.White.Alpha(0.04))),
				s.When(active, s.Background(s.Hex("#F7F7F8")), s.GroupHover(s.Background(s.Hex("#F7F7F8")))),
			).Children(func() {
				ui.Text(label).Style(
					theme.Text(14, 700, theme.Semi), s.TextColor(s.Hex("#F7F7F8")), s.When(active, s.TextColor(theme.Ground)),
				)
				ui.Text(func() string { return cf.p.tabCount(tab) }).Style(
					theme.Text(12, 700, theme.Body), theme.Digits, s.TextColor(theme.White.Alpha(0.5)),
					s.When(active, s.TextColor(s.RGBA(0, 0, 0, 0.5))),
				)
			})
		})
	}
	ui.Row().Role(ui.RoleTabList).Style(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(28), s.Gap(8), s.Justify(s.Center),
	).Children(func() {
		pill(navigation.Songs, l10n.TabSongs())
		pill(navigation.Albums, l10n.TabAlbums())
		pill(navigation.Playlists, l10n.TabPlaylists())
		ui.Show(cf.p.hasArtistTab, func() { pill(navigation.Artists, l10n.TabArtists()) })
	})
}

// title is the title and artist of the front cover, sliding in from the side
// the covers move from.
func (cf *coverflow) title() {
	ui.Box().IgnoreInput(true).Style(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(func() float32 { return cf.metrics.Get().titleTop() }),
	).Children(func() {
		ui.DynamicOn(cf.moved.Get, func(int) {
			it, ok := cf.current()
			if !ok {
				return
			}
			dx := float32(72 * cf.dir)
			ui.Column().Style(
				s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Align(s.Center), s.Gap(10), s.PaddingX(80),
				ui.Animate(&ui.Transition{
					Opacity: true, Pose: true, Animation: theme.Curve(320*time.Millisecond, theme.EaseOutCubic),
					ExitEase: theme.EaseInCubic,
				}),
				s.Enter(s.Opacity(0), s.X(dx)), s.Exit(s.Opacity(0), s.X(-dx)),
			).Children(func() {
				ui.Text(it.title).Style(theme.Text(30, 900, theme.Wide), s.TextColor(theme.White), s.TextAlign(s.Center))
				ui.Text(it.sub).Style(theme.Text(15, 600, theme.Body), s.TextColor(theme.White.Alpha(0.6)), s.TextAlign(s.Center))
			})
		})
	})
}
