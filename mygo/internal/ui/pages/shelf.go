package pages

import (
	"math"
	"slices"
	"sort"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// The record shelf, in DIPs of a page 760 high, which it scales from.
const (
	shelfDesignHeight = 760
	shelfDragPx       = 115 // dragged per record
	shelfSpacing      = 4
	shelfOverscan     = 160
	shelfTall         = 548 // of a record pulled out
	shelfSpine        = 512 // of a record on the shelf
	shelfOpenWidth    = 420
	shelfFade         = 120
)

var shelfSpring = theme.Curve(520*time.Millisecond, theme.Springy(0.06))

// shelfState is what the shelf keeps while other pages show: the album at
// its middle.
type shelfState struct{ id *ui.Signal[string] }

func newShelfState() *shelfState { return &shelfState{id: ui.NewSignal("")} }

// spineOf is how thick a record is: by its songs, or by its ID when it is of
// a plugin, as not all of them say how many songs it has.
func spineOf(a *model.Album) float32 {
	if !remoteSource(a.Source) {
		return 42 + float32(min(max(len(a.Tracks), a.Count), 22))
	}
	return 42 + float32(dartHash(a.ID)%23)
}

// shelfOpen is how far record i is pulled out with the shelf at pos: all at
// the middle, and back on the shelf one record away.
func shelfOpen(i int, pos float32) float32 {
	return min(max(1-float32(math.Abs(float64(float32(i)-pos))), 0), 1)
}

// orderShelf puts albums by title, or by year with the newest first and
// those of no year last.
func orderShelf(albums []*model.Album, byTitle bool) []*model.Album {
	out := slices.Clone(albums)
	if byTitle {
		model.SortByText(out, func(a *model.Album) string { return a.Name }, false)
		return out
	}
	sort.SliceStable(out, func(i, j int) bool {
		x, y := out[i].Year, out[j].Year
		if x > 0 && y > 0 {
			return x > y
		}
		return x > 0 && y <= 0
	})
	return out
}

// shelfGeometry is where the records of a shelf are with all on the shelf.
type shelfGeometry struct {
	albums []*model.Album
	spines []float32
	lefts  []float32
	index  map[string]int
}

func newShelfGeometry(albums []*model.Album) *shelfGeometry {
	g := &shelfGeometry{albums: albums, index: map[string]int{}}
	x := float32(0)
	for i, a := range albums {
		spine := spineOf(a)
		g.spines = append(g.spines, spine)
		g.lefts = append(g.lefts, x)
		x += spine + shelfSpacing
		if _, ok := g.index[a.ID]; !ok {
			g.index[a.ID] = i
		}
	}
	return g
}

// shelfFrame is where the records are with the shelf at pos, in a view as
// wide as width. At most two records are pulled out, so the others are where
// they would be on the shelf, moved by those.
type shelfFrame struct {
	g        *shelfGeometry
	pos      float32
	width    float32
	affected [][2]float32 // index, and how much wider than on the shelf
	shift    float32      // that puts pos at the middle
}

func (g *shelfGeometry) frame(pos, width float32) shelfFrame {
	f := shelfFrame{g: g, pos: pos, width: width}
	n := len(g.spines)
	floor := int(math.Floor(float64(pos)))
	for i := floor - 1; i <= floor+2; i++ {
		if i >= 0 && i < n {
			if o := shelfOpen(i, pos); o > 0 {
				f.affected = append(f.affected, [2]float32{float32(i), (shelfOpenWidth + 16 - g.spines[i]) * o})
			}
		}
	}
	if n == 0 {
		return f
	}
	var anchor float32
	if n == 1 {
		// Pulled past either end, it goes on from the only record.
		anchor = f.centerAt(0) + pos*48
	} else {
		lo := min(max(floor, 0), n-2)
		a, b := f.centerAt(lo), f.centerAt(lo+1)
		anchor = a + (b-a)*(pos-float32(lo))
	}
	f.shift = width/2 - anchor
	return f
}

func (f shelfFrame) extraAt(i int) float32 {
	for _, a := range f.affected {
		if int(a[0]) == i {
			return a[1]
		}
	}
	return 0
}

func (f shelfFrame) extraBefore(i int) float32 {
	var out float32
	for _, a := range f.affected {
		if int(a[0]) < i {
			out += a[1]
		}
	}
	return out
}

func (f shelfFrame) widthAt(i int) float32  { return f.g.spines[i] + f.extraAt(i) }
func (f shelfFrame) leftAt(i int) float32   { return f.g.lefts[i] + f.extraBefore(i) }
func (f shelfFrame) rightAt(i int) float32  { return f.leftAt(i) + f.widthAt(i) }
func (f shelfFrame) centerAt(i int) float32 { return f.leftAt(i) + f.widthAt(i)/2 }

// visible are the records in view, with some room either side.
func (f shelfFrame) visible() (first, end int) {
	n := len(f.g.spines)
	if n == 0 || f.width <= 0 {
		return 0, 0
	}
	first = sort.Search(n, func(i int) bool { return f.shift+f.rightAt(i) > -shelfOverscan })
	end = first + sort.Search(n-first, func(k int) bool { return f.shift+f.leftAt(first+k) >= f.width+shelfOverscan })
	return first, end
}

// at is the record at x, y in the shelf, or -1.
func (f shelfFrame) at(x, y float32) int {
	n := len(f.g.spines)
	i := sort.Search(n, func(i int) bool { return f.shift+f.rightAt(i) > x }) // the first that ends after x
	if i == n || f.shift+f.leftAt(i) > x || y < shelfTall-shelfItemHeight(i, f.pos) {
		return -1
	}
	return i
}

func shelfItemHeight(i int, pos float32) float32 { return shelfSpine + 36*shelfOpen(i, pos) }

// shelf is the albums tab: the records side by side, the one at the middle
// pulled out, with a timeline below.
type shelf struct {
	l        *Library
	ctx      *ui.Context // its clock, which a test moves
	geometry *ui.Memo[*shelfGeometry]
	pos      *ui.Animated
	width    *ui.Memo[float32] // of the shelf, in design DIPs
	target   int
	dragging *ui.Signal[bool]
	dragPos  float32
	hovered  *ui.Signal[int]

	pressed  bool
	moved    bool
	pressX   float32
	samples  []dragSample
	touch    gesture
	lastWide time.Time // of the last precise scroll
}

type dragSample struct {
	at time.Time
	x  float32
}

// albums shows the albums on the shelf.
func (l *Library) albums() {
	geometry := ui.NewMemoFunc(func() *shelfGeometry {
		return newShelfGeometry(orderShelf(l.myAlbums(), l.shelfSort.Get() == 0))
	}, nil)
	sh := &shelf{l: l, ctx: ui.Current(), geometry: geometry, dragging: ui.NewSignal(false), hovered: ui.NewSignal(-1)}
	sh.view()
}

// selected is the place of the album at the middle.
func (sh *shelf) selected() int {
	g := sh.geometry.Get()
	if i, ok := g.index[sh.l.shelf.id.Get()]; ok {
		return i
	}
	return 0
}

func (sh *shelf) goTo(i int) {
	albums := sh.geometry.Peek().albums
	if len(albums) == 0 {
		return
	}
	i = min(max(i, 0), len(albums)-1)
	sh.target = i
	sh.dragging.Set(false)
	sh.pos.Animate(float32(i), shelfSpring)
	sh.l.shelf.id.Set(albums[i].ID)
}

func (sh *shelf) openAlbum(i int) {
	if albums := sh.geometry.Peek().albums; i >= 0 && i < len(albums) {
		sh.l.open(navigation.Route{Page: navigation.Album, ID: albums[i].ID, Source: albums[i].Source})
	}
}

func (sh *shelf) view() {
	sh.target = ui.Untrack(sh.selected)
	sh.pos = ui.NewAnimated(float32(sh.target), shelfSpring)
	ui.Watch(sh.selected, func(i, _ int) {
		// Chosen elsewhere, as by another order: slide there.
		if !sh.dragging.Peek() && i != sh.target {
			sh.target = i
			sh.pos.Animate(float32(i), shelfSpring)
		}
	})

	var outer ui.Element
	outer = ui.Box().Label(l10n.TabAlbums()).Focusable().AutoFocus().OnKey(sh.key).
		Style(s.Size(s.Fill), s.Overflow(s.Clip))
	size := outer.Size()
	scale := ui.NewMemo(func() float32 { return min(max(size.Get().Height/shelfDesignHeight, 0.55), 2) })
	sh.width = ui.NewMemo(func() float32 { return size.Get().Width / scale.Get() })
	outer.Children(func() {
		ui.Column().Style(
			s.Position(s.Absolute), s.Left(0), s.Top(0),
			s.Width(sh.width.Get), s.Height(func() float32 { return size.Get().Height / scale.Get() }),
			ui.LivePose(func() s.Transform {
				return s.Transform{Scale: scale.Get(), OriginX: s.Frac(0), OriginY: s.Frac(0)}
			}),
		).Children(func() {
			ui.Box().Style(s.Height(4), s.NoShrink(true))
			sh.records()
			ui.Box().Style(s.Height(12), s.NoShrink(true))
			sh.timeline()
		})
	})
}

func (sh *shelf) key(e ui.KeyEvent) bool {
	switch e.Key {
	case ui.KeyRight:
		sh.goTo(sh.target + 1)
	case ui.KeyLeft:
		sh.goTo(sh.target - 1)
	case ui.KeyEnter:
		sh.openAlbum(sh.target)
	default:
		return false
	}
	return true
}

// frame is where the records are now.
func (sh *shelf) frame() shelfFrame {
	return sh.geometry.Get().frame(sh.pos.Get(), sh.width.Get())
}

type shelfItem struct {
	album *model.Album
	i     int
}

func (sh *shelf) records() {
	frame := ui.NewMemoFunc(sh.frame, nil)
	items := ui.NewMemoFunc(func() []shelfItem {
		f := frame.Get()
		first, end := f.visible()
		out := make([]shelfItem, 0, end-first)
		for i := first; i < end; i++ {
			out = append(out, shelfItem{f.g.albums[i], i})
		}
		return out
	}, slices.Equal)
	sel := ui.NewMemo(sh.selected)
	still := func() bool { return !sh.dragging.Get() && sh.pos.Settled() }

	var area ui.Element
	area = ui.Box().Style(s.Height(shelfTall), s.NoShrink(true), s.Width(s.Fill), s.Overflow(s.Clip), s.Cursor(s.CursorPointer)).
		OnPointer(func(e ui.PointerEvent) { sh.pointer(e, frame) }).
		OnPointerMove(func(x, y float32) { sh.hovered.Set(ui.Untrack(frame.Get).at(x, y)) }).
		OnHover(func(in bool) {
			if !in {
				sh.hovered.Set(-1)
			}
		}).
		OnScroll(sh.scroll)
	area.Children(func() {
		ui.For(items.Get, func(it shelfItem) string { return strconv.Itoa(it.i) + "/" + it.album.ID }, func(it shelfItem) {
			sh.record(it, frame, sel, still)
		})
		for _, left := range []bool{true, false} {
			at, angle := s.Left(0), float32(270)
			if !left {
				at, angle = s.Right(0), 90
			}
			ui.Box().IgnoreInput(true).Style(
				s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(shelfFade), at,
				ui.GradientFill(ui.LinearGradient{From: theme.Clear(theme.Ground), To: theme.Ground, Angle: angle}),
			)
		}
	})
}

// pointer drags the shelf, or opens or goes to the record pressed.
func (sh *shelf) pointer(e ui.PointerEvent, frame *ui.Memo[shelfFrame]) {
	if e.Button != 0 {
		return
	}
	now := sh.ctx.Now()
	switch e.Kind {
	case ui.PointerPress:
		sh.pressed, sh.moved, sh.pressX = true, false, e.X
		sh.samples = append(sh.samples[:0], dragSample{now, e.X})
	case ui.PointerMove:
		if !sh.pressed {
			return
		}
		if !sh.moved && math.Abs(float64(e.X-sh.pressX)) >= 1 {
			sh.moved = true
			sh.startDrag()
			sh.dragBy(e.X - sh.pressX)
		} else if sh.moved {
			sh.dragBy(e.X - sh.samples[len(sh.samples)-1].x)
		}
		sh.samples = append(sh.samples, dragSample{now, e.X})
	case ui.PointerRelease:
		if !sh.pressed {
			return
		}
		sh.pressed = false
		if sh.moved {
			sh.endDrag(sh.velocity(now))
			return
		}
		if i := ui.Untrack(frame.Get).at(e.X, e.Y); i >= 0 {
			if i == sh.target {
				sh.openAlbum(i)
			} else {
				sh.goTo(i)
			}
		}
	case ui.PointerCancel:
		if sh.pressed && sh.moved {
			sh.goTo(int(math.Round(float64(sh.dragPos))))
		}
		sh.pressed = false
	}
}

func (sh *shelf) startDrag() {
	sh.pos.Stop()
	sh.dragPos = sh.pos.Peek()
	sh.dragging.Set(true)
}

// dragBy moves the shelf with the pointer, a little past either end.
func (sh *shelf) dragBy(dx float32) {
	n := float32(len(sh.geometry.Peek().albums))
	sh.dragPos = min(max(sh.dragPos-dx/shelfDragPx, -0.4), n-1+0.4)
	sh.pos.Jump(sh.dragPos)
}

// endDrag goes on as the pointer went for a moment, and to the nearest
// record.
func (sh *shelf) endDrag(velocity float32) {
	sh.goTo(int(math.Round(float64(sh.dragPos - velocity/shelfDragPx*0.15))))
}

// velocity is how fast the pointer went over its last tenth of a second, in
// DIPs a second.
func (sh *shelf) velocity(now time.Time) float32 {
	var first *dragSample
	for i := range sh.samples {
		if now.Sub(sh.samples[i].at) <= 100*time.Millisecond {
			first = &sh.samples[i]
			break
		}
	}
	last := sh.samples[len(sh.samples)-1]
	if first == nil || last.at.Sub(first.at) <= 0 {
		return 0
	}
	return (last.x - first.x) / float32(last.at.Sub(first.at).Seconds())
}

// scroll drags the shelf by a touchpad, and goes a record for a notch of a
// wheel.
func (sh *shelf) scroll(e ui.ScrollEvent) bool {
	if e.Precise {
		now := sh.ctx.Now()
		to, by, _ := sh.touch.feed(e, now)
		switch {
		case e.Momentum:
		case e.Phase == ui.ScrollEnded || e.Phase == ui.ScrollCanceled:
			if sh.dragging.Peek() {
				sh.endDrag(sh.velocity(now))
			}
		case to == axisHorizontal && e.Phase == ui.ScrollMoved:
			if !sh.dragging.Peek() {
				sh.startDrag()
				sh.samples = append(sh.samples[:0], dragSample{now, 0})
			}
			// The content follows the fingers, against the scroll.
			last := sh.samples[len(sh.samples)-1].x
			sh.dragBy(-by)
			sh.samples = append(sh.samples, dragSample{now, last - by})
		}
		return true
	}
	d := e.DY
	if math.Abs(float64(e.DX)) > math.Abs(float64(e.DY)) {
		d = e.DX
	}
	if math.Abs(float64(d)) > 4 {
		step := 1
		if d < 0 {
			step = -1
		}
		sh.goTo(sh.target + step)
	}
	return true
}

func (sh *shelf) record(it shelfItem, frame *ui.Memo[shelfFrame], sel *ui.Memo[int], still func() bool) {
	a, i := it.album, it.i
	spine := spineOf(a)
	open := ui.NewMemo(func() float32 { return shelfOpen(i, sh.pos.Get()) })
	palette := func() paletteColors { return paletteOf(sh.l, a.Cover) }
	height := func() float32 { return shelfSpine + 36*open.Get() }
	lifted := func() bool { return sh.hovered.Get() == i && still() && open.Get() == 0 }

	slot := ui.Box().Label(widget.RatingLabel(a.Name, a.ContentRating)).Style(
		s.Position(s.Absolute), s.Left(0), s.Bottom(0),
		s.Width(func() float32 { return max(spine+(shelfOpenWidth+16-spine)*open.Get(), 1) }), s.Height(height),
		ui.LivePose(func() s.Transform { f := frame.Get(); return s.Transform{X: f.shift + f.leftAt(i)} }),
	)
	sh.l.contextMenu(slot, func() menu { return sh.l.albumMenu(a) })
	delay := time.Duration(min(abs(i-ui.Untrack(sel.Get))*25, 400)) * time.Millisecond
	// An element has one live pose: the slot's places it, this one's comes in.
	slot.Children(func() {
		come := ui.Box().Style(s.Position(s.Absolute), s.Insets(0))
		widget.ComeIn(come, delay)
		come.Children(func() {
			lift := ui.Animate(&ui.Transition{Pose: true, Animation: theme.Curve(220*time.Millisecond, theme.EaseOut)})
			ui.Box().Style(
				s.Position(s.Absolute), s.Top(0), s.Bottom(0),
				s.Left(func() float32 { return 8 * open.Get() }),
				s.Width(func() float32 { return max(spine+(shelfOpenWidth-spine)*open.Get(), 1) }),
				s.Radius(func() float32 { return 8 + 10*open.Get() }),
				s.Background(func() s.Color { return palette().card }),
				s.Shadow(func() s.BoxShadow {
					o := open.Get()
					if o <= 0.01 {
						return s.BoxShadow{}
					}
					return s.BoxShadow{Y: 24 * o, Blur: 56.4, Spread: -8, Color: s.RGBA(0, 0, 0, 0.67*o)}
				}),
				s.Overflow(s.Clip), lift, s.When(lifted, s.Y(-10)),
			).Children(func() {
				ui.Show(func() bool { return open.Get() < 0.6 }, func() {
					sh.spine(a, spine, height, palette, ui.LiveOpacity(func() float32 { return min(max(1-open.Get()/0.6, 0), 1) }))
				})
				ui.Show(func() bool { return open.Get() > 0.4 }, func() {
					sh.card(a, palette, ui.LiveOpacity(func() float32 { return min(max((open.Get()-0.4)/0.6, 0), 1) }))
				})
			})
		})
	})
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// spine is the edge of a record on the shelf: its title and artist turned on
// their side, and a small cover at the bottom.
func (sh *shelf) spine(a *model.Album, spine float32, height func() float32, palette func() paletteColors, fade s.Attr) {
	ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Bottom(0), s.Width(spine), fade).Children(func() {
		title := s.Of(theme.Text(15, 800, theme.Semi))
		artist := s.Of(theme.Text(11, 600, theme.Body))
		ui.Box().AccessHidden(true).Style(
			s.Position(s.Absolute), s.Left(0), s.Top(18), s.Width(spine),
			s.Height(func() float32 { return height() - spine - 30 }),
		).Draw(func(p *ui.Painter, r ui.Rect) {
			c := palette()
			room := max(r.H-10, 0)
			t := p.ShapeText(a.Name, title, room*2/3)
			at := p.ShapeText(a.Artist, artist, room/3)
			if len(t.Lines) == 0 {
				return
			}
			// Turned a quarter clockwise, the lines read downwards, their
			// tops to the right, with the baselines of both on one line.
			base := t.Lines[0].Baseline
			middle := r.X + (spine+t.Height)/2
			p.Transform(ui.Matrix{B: 1, C: -1, X: middle, Y: r.Y}, func() {
				p.Text(t, 0, 0, c.onCard)
				if a.Artist != "" && len(at.Lines) > 0 {
					p.Text(at, t.Width+10, base-at.Lines[0].Baseline, c.onCard.Alpha(0.7))
				}
			})
		})
		ui.Box().Style(s.Position(s.Absolute), s.Left(6), s.Bottom(6)).Children(func() {
			widget.Cover(sh.l.Artwork, a.Cover, spine-12, 4)
		})
	})
}

// card is a record pulled out: its cover, title, artist and year, and what
// plays it.
func (sh *shelf) card(a *model.Album, palette func() paletteColors, fade s.Attr) {
	fg := func() s.Color { return palette().onCard }
	ui.Column().Style(s.Position(s.Absolute), s.Left(20), s.Top(20), s.Width(380), fade).Children(func() {
		widget.Cover(sh.l.Artwork, a.Cover, 380, 10)
		ui.Box().Style(s.MarginTop(10)).Children(func() {
			widget.RatedTitle(a.Name, a.ContentRating, theme.Text(30, 900, theme.Wide), s.TextColor(fg))
		})
		ui.Row().Style(s.MarginTop(6), s.PaddingLeft(2), s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Text(a.Artist).Style(theme.Text(13, 600, theme.Body), s.TextColor(func() s.Color { return fg().Alpha(0.75) }), s.Shrink(1))
			if a.Year > 0 {
				ui.Text(strconv.Itoa(a.Year)).Style(theme.Text(13, 600, theme.Body), s.TextColor(func() s.Color { return fg().Alpha(0.5) }), s.NoShrink(true))
			}
		})
		ui.Row().Style(s.MarginTop(12), s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.ButtonBase().Label(l10n.ActionPlay()).OnClick(func() { sh.l.playAlbum(a, false) }).Group().
				Style(widget.Press(0.94), s.GroupHover(s.Scale(1.06))).
				Children(func() {
					ui.Row().Style(s.Size(56), s.Radius(28), s.Background(theme.White), s.Align(s.Center), s.Justify(s.Center)).
						Children(func() { widget.Icon("play", 24, theme.Ground) })
				})
			more := widget.CoverIconButton("more", l10n.ActionMore(), func() bool { return palette().dark }, nil)
			sh.l.buttonMenu(more, func() menu { return sh.l.albumMenu(a) })
		})
	})
}
