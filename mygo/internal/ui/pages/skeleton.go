package pages

import (
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/online"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// A skeleton is the outline of a page, shown while its content loads: what
// comes takes the same places, so that nothing jumps.

var (
	boneCard = s.RGBA(255, 255, 255, 0.05) // covers and cards
	boneText = s.RGBA(255, 255, 255, 0.07)

	// A skeleton and the page it makes way for go through each other.
	skeletonFade = ui.Animate(&ui.Transition{
		Opacity: true, Animation: theme.Curve(260*time.Millisecond, ui.EaseOut), ExitEase: ui.Linear,
	})
	skeletonGoes = s.Of(skeletonFade, s.Exit(s.Opacity(0)))
	contentComes = s.Of(skeletonFade, s.Enter(s.Opacity(0)))
)

// The widths of the titles of songs: a little unlike each other, as names are.
var boneWidths = []float32{220, 168, 252, 196, 140, 236, 180, 208}

func boneBox(w, h, radius float32, color s.Color) {
	ui.Box().Style(s.Width(w), s.Height(h), s.Radius(radius), s.Background(color), s.NoShrink(true))
}

func boneLine(w, h float32) { boneBox(w, h, h/3, boneText) }
func boneDot(d float32)     { boneBox(d, d, d/2, boneCard) }
func spaceH(h float32)      { ui.Box().Style(s.Height(h), s.NoShrink(true)) }
func spaceW(w float32)      { ui.Box().Style(s.Width(w), s.NoShrink(true)) }
func spring()               { ui.Box().Style(s.Grow(1)) }

func boneRow(h float32, fn func()) {
	ui.Row().Style(s.Width(s.Fill), s.Height(h), s.Align(s.Center), s.NoShrink(true)).Children(fn)
}

// phase is how far the content of a page is.
type phase struct {
	page   string
	value  any // a pointer: one that changed is shown anew
	ready  bool
	failed bool
}

func phaseOf[T any](r *online.Result[T], page string) phase {
	if v := r.Value().Get(); v != nil {
		return phase{page: page, value: v, ready: true}
	}
	return phase{page: page, failed: r.Err().Get() != nil}
}

// faded shows bones while nothing is there, and then what show makes: the
// content, or why there is none. What is there from the start shows at once.
func faded(at func() phase, bones func(), show func(phase)) {
	ui.Box().Style(s.Width(s.Fill)).Children(func() {
		waited := false
		ui.DynamicOn(at, func(now phase) {
			if !now.ready && !now.failed {
				waited = true
				// Out of the flow, so that the content is in its place at once; the
				// room it takes lets the page scroll.
				over := ui.Box()
				size := over.Size()
				over.Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), skeletonGoes).Children(bones)
				ui.Box().Style(s.Height(func() float32 { return size.Get().Height }))
				return
			}
			look := s.Of()
			if waited {
				look = contentComes
			}
			waited = false
			ui.Column().Style(s.Width(s.Fill), look).Children(func() { show(now) })
		})
	})
}

// hung keeps bones from making their page scroll.
func hung(bones func()) {
	ui.Box().Style(s.Width(s.Fill), s.Height(0)).Children(func() {
		ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0)).Children(bones)
	})
}

// wholePage is faded for a page that fills the window, bones and all.
func wholePage(at func() phase, bones func(), show func(phase)) {
	ui.Box().Style(s.Size(s.Fill), s.MinHeight(0)).Children(func() {
		waited := false
		ui.DynamicOn(at, func(now phase) {
			if !now.ready && !now.failed {
				waited = true
				ui.Box().Style(
					s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0), s.Overflow(s.Clip), skeletonGoes,
				).Children(bones)
				return
			}
			look := s.Of()
			if waited {
				look = contentComes
			}
			waited = false
			ui.Box().Style(s.Size(s.Fill), s.MinHeight(0), look).Children(func() { show(now) })
		})
	})
}

// boneSongs are rows of songs: with a cover, or a number when cover is 0.
func boneSongs(h, gap, cover float32) {
	for i := range 14 {
		ui.Row().Style(s.Width(s.Fill), s.Height(h), s.MarginBottom(gap), s.PaddingX(20), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			if cover > 0 {
				boneBox(cover, cover, 6, boneCard)
				spaceW(12)
			} else {
				boneLine(14, 12)
				spaceW(26)
			}
			boneLine(boneWidths[i%len(boneWidths)], 14)
			spring()
			boneLine(32, 12)
		})
	}
}

func boneRule() {
	ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(theme.Line), s.NoShrink(true))
}

// albumBones is the outline of an album's page.
func (p *Pages) albumBones() {
	ui.Row().Style(s.Size(s.Fill), s.PaddingX(40), s.Align(s.Start)).Children(func() {
		ui.Column().Style(s.Width(400), s.NoShrink(true), s.PaddingTop(20), s.Align(s.Start)).Children(func() {
			widget.BackButton(p.Navigation.Back)
			spaceH(36)
			boneBox(400, 400, 20, boneCard)
			spaceH(18)
			boneLine(72, 13)
			spaceH(14)
			boneLine(300, 52)
			spaceH(18)
			boneRow(28, func() {
				boneDot(28)
				spaceW(10)
				boneLine(96, 15)
			})
			spaceH(24)
			boneRow(48, func() {
				boneBox(112, 48, 24, boneCard)
				for range 3 {
					spaceW(10)
					boneDot(48)
				}
			})
		})
		spaceW(64)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.PaddingTop(96)).Children(func() {
			boneRow(28, func() {
				boneLine(48, 20)
				spring()
				boneLine(96, 13)
			})
			spaceH(12)
			boneRule()
			spaceH(12)
			boneSongs(46, 2, 0)
		})
	})
}

// playlistBones is the outline of a playlist's page.
func (p *Pages) playlistBones() {
	ui.Box().Style(s.Position(s.Absolute), s.Left(40), s.Top(20)).Children(func() { widget.BackButton(p.Navigation.Back) })
	ui.Column().Style(
		s.Position(s.Absolute), s.Left(40), s.Top(84), s.Width(340), s.Height(600), s.Padding(20), s.Radius(32),
		s.Background(boneCard), s.Align(s.Start),
	).Children(func() {
		boneBox(300, 300, 16, boneText)
		spaceH(24)
		boneLine(220, 22)
		spaceH(14)
		boneRow(24, func() {
			boneBox(24, 24, 12, boneText)
			spaceW(8)
			boneLine(88, 13)
		})
		spaceH(18)
		boneLine(260, 12)
		spaceH(8)
		boneLine(200, 12)
		spring()
		boneRow(48, func() {
			boneBox(112, 48, 24, boneText)
			for range 2 {
				spaceW(10)
				boneBox(48, 48, 24, boneText)
			}
		})
		spaceH(4)
	})
	ui.Column().Style(s.Position(s.Absolute), s.Left(412), s.Right(40), s.Top(84), s.Bottom(0)).Children(func() {
		boneRow(40, func() {
			boneBox(240, 40, 20, boneCard)
			spring()
			for _, w := range []float32{32, 60, 60} {
				spaceW(24)
				boneLine(w, 14)
			}
		})
		spaceH(20)
		boneRow(14, func() {
			spaceW(12)
			boneLine(240, 12)
		})
		spaceH(7)
		boneRule()
		spaceH(11)
		boneSongs(52, 4, 40)
	})
}

// artistBones is the outline of an artist's page.
func (p *Pages) artistBones() {
	ui.Column().Style(s.Width(s.Fill), s.Padding(20, 40, 0), s.Align(s.Start)).Children(func() {
		widget.BackButton(p.Navigation.Back)
		spaceH(32)
		boneRow(148, func() {
			boneDot(148)
			spaceW(32)
			ui.Column().Style(s.NoShrink(true), s.Align(s.Start)).Children(func() {
				boneLine(36, 13)
				spaceH(12)
				boneLine(320, 52)
			})
			spring()
			boneBox(96, 48, 24, boneCard)
			spaceW(10)
			boneDot(48)
		})
		spaceH(48)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.NoShrink(true)).Children(func() {
			ui.Column().Style(s.Width(400), s.NoShrink(true)).Children(func() {
				boneRow(28, func() { boneLine(88, 20) })
				spaceH(16)
				boneBox(400, 276, 28, boneCard)
			})
			spaceW(56)
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				boneRow(28, func() { boneLine(88, 20) })
				spaceH(14)
				for i := range 5 {
					boneRow(52, func() {
						boneBox(40, 40, 6, boneCard)
						spaceW(12)
						boneLine(boneWidths[i], 14)
						spring()
						boneLine(32, 12)
						spaceW(20)
					})
				}
			})
		})
		spaceH(36)
		ui.Row().Style(s.Height(28), s.Align(s.End), s.NoShrink(true)).Children(func() {
			boneLine(56, 20)
			spaceW(28)
			boneLine(96, 20)
		})
		spaceH(16)
		ui.Row().Style(s.Width(s.Fill), s.Gap(20), s.NoShrink(true)).Children(func() {
			for range 6 {
				ui.Box().Style(s.Grow(1), s.Basis(0), s.AspectRatio(1), s.Radius(14), s.Background(boneCard))
			}
		})
	})
}

// categoryBones are the outline of Discover's tabs, if cards, and of rows of
// its filters.
func categoryBones(cards bool, chips int) {
	if cards {
		spaceH(32)
		boneRow(categoryHeight, func() {
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(categoryGap), s.Overflow(s.Clip)).Children(func() {
				for _, w := range []float32{72, 116, 92, 76, 76, 76, 84, 76, 76, 76, 76, 76} {
					boneBox(w, categoryHeight, 14, boneCard)
				}
			})
			spaceW(categoryGap)
			boneDot(40)
		})
	}
	for i := range chips {
		gap := float32(8)
		if i == 0 {
			gap = 16
		}
		ui.Row().Style(s.MarginTop(gap), s.Width(s.Fill), s.Gap(8), s.Wrap(true)).Children(func() {
			for _, w := range []float32{56, 56, 56, 56, 56, 56, 56, 56, 68, 84} {
				boneBox(w, 36, 18, boneCard)
			}
		})
	}
}

// sectionBones are the outline of the sections of a home or Discover page,
// each "style:count", as drawn names them.
func sectionBones(layout []string) {
	all := ui.Column()
	width := all.Size()
	all.Style(s.Width(s.Fill)).Children(func() {
		for i, spec := range layout {
			style, count, _ := strings.Cut(spec, ":")
			n, _ := strconv.Atoi(count)
			if n <= 0 {
				continue
			}
			top := float32(48)
			if i == 0 {
				top = 32
			}
			ui.Column().Style(s.MarginTop(top), s.Width(s.Fill)).Children(func() {
				switch style {
				case "modes":
					modeBones(n)
				case "shelf":
					shelfBones(n, width)
				case "songs":
					songBones(n)
				case "charts":
					headBones(nil)
					boneColumns(16, 268, 16, 20, chartCards, n)
				case "grid", "grid+":
					if style == "grid+" {
						headBones(nil)
					}
					gridBones(n, width)
				}
			})
		}
	})
}

func headBones(right func()) {
	boneRow(32, func() {
		boneLine(96, 20)
		spring()
		if right != nil {
			right()
		}
	})
}

// boneColumns is a row of as many columns, of which n hold a card.
func boneColumns(top, h, gap, radius float32, columns, n int) {
	ui.Row().Style(s.MarginTop(top), s.Height(h), s.Width(s.Fill), s.Gap(gap), s.NoShrink(true)).Children(func() {
		for i := range columns {
			ui.Box().Style(s.Grow(1), s.Basis(0), s.Height(s.Fill), s.Radius(radius), s.When(i < n, s.Background(boneCard)))
		}
	})
}

func modeBones(n int) {
	boneColumns(0, modeHeroH, 24, 20, 2, min(n, 2))
	for rest := n - 2; rest > 0; rest -= 3 {
		boneColumns(24, modeRowH, 16, 16, 3, rest)
	}
}

// perRow is how many cards of a shelf or grid fit a width.
func perRow(width float32) int {
	return min(max(int((width+shelfGap)/(shelfCard+shelfGap)), 3), 10)
}

// Below a card's cover: its title and what it is about.
const shelfText = 12 + 20 + 4 + 18

func shelfBones(n int, width ui.Reader[ui.Size]) {
	headBones(func() {
		ui.Show(func() bool { return shelfScrolls(n, width.Get().Width) }, func() {
			ui.Row().Style(s.Gap(shelfPagerGap)).Children(func() {
				boneDot(32)
				boneDot(32)
			})
		})
	})
	side := func() float32 { return shelfSide(width.Get().Width) }
	ui.Box().Style(s.MarginTop(10), s.PaddingY(6), s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
		ui.DynamicOn(func() int { return perRow(width.Get().Width) }, func(per int) {
			rows, text := shelfRows(n, per), float32(shelfText)
			if rows == 2 {
				text += 20 // titles may take two lines
			}
			ui.Column().Style(s.Gap(28)).Children(func() {
				for r := range rows {
					ui.Row().Style(s.Gap(shelfGap), s.PaddingBottom(text), s.Align(s.Start)).Children(func() {
						for c := range min((n+rows-1)/rows, per+1) {
							if c*rows+r < n {
								boneCover(side)
							}
						}
					})
				}
			})
		})
		ui.Show(func() bool { return shelfScrolls(n, width.Get().Width) }, func() {
			ui.Box().IgnoreInput(true).Style(
				s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Right(0), s.Width(func() float32 { return side()/2 + shelfGap }),
				ui.GradientFill(ui.LinearGradient{From: theme.Clear(theme.Ground), To: theme.Ground, Angle: 90}),
			)
		})
	})
}

func boneCover(side func() float32) {
	ui.Box().Style(s.Size(side), s.Radius(14), s.Background(boneCard), s.NoShrink(true))
}

// shelfRows is how many rows a shelf of n cards has, per in each in view: two
// when there are enough to fill both.
func shelfRows(n, per int) int {
	if n >= 2*(per+1) {
		return 2
	}
	return 1
}

// shelfSide is how wide a shelf's cards are: half of one more shows.
func shelfSide(width float32) float32 {
	k := float32(perRow(width))
	return float32(int((width - shelfGap*k) / (k + 0.5)))
}

func shelfScrolls(n int, width float32) bool {
	rows := shelfRows(n, perRow(width))
	return float32((n+rows-1)/rows)*(shelfSide(width)+shelfGap)-shelfGap > width
}

// gridSide is how wide a grid's cards are, which fill its rows.
func gridSide(width float32) float32 {
	n := float32(perRow(width))
	return float32(int((width - shelfGap*(n-1)) / n))
}

func gridBones(n int, width ui.Reader[ui.Size]) {
	side := func() float32 { return gridSide(width.Get().Width) }
	ui.Box().Style(s.MarginTop(10), s.PaddingY(6), s.Width(s.Fill)).Children(func() {
		ui.DynamicOn(func() int { return perRow(width.Get().Width) }, func(per int) {
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.GapX(shelfGap), s.GapY(32), s.Align(s.Start)).Children(func() {
				for range min(n, 2*per) {
					ui.Box().Style(s.PaddingBottom(shelfText)).Children(func() { boneCover(side) })
				}
			})
		})
	})
}

func songBones(n int) {
	boneRow(32, func() {
		boneLine(200, 20)
		spring()
		boneBox(98, 32, 16, boneCard)
		if n > songsPage {
			spaceW(16)
			boneDot(32)
			spaceW(shelfPagerGap)
			boneDot(32)
		}
	})
	shown := min(n, songsPage)
	per := (shown + songsCols - 1) / songsCols
	ui.Row().Style(s.MarginTop(12), s.Gap(32), s.Align(s.Start), s.Width(s.Fill)).Children(func() {
		for c := range songsCols {
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
				for i := c * per; i < min(shown, (c+1)*per); i++ {
					ui.Box().Style(s.Width(s.Fill), s.PaddingY(8)).Children(func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(40), s.Radius(10), s.Background(boneCard))
					})
				}
			})
		}
	})
}

// drawn is the layout a section shows in, which its style asks for where what
// it holds allows, and how many it holds; "" for none.
func drawn(x *model.Section) (style string, n int) {
	cards := len(x.Playlists) + len(x.Albums) + len(x.Artists)
	switch {
	case len(x.Modes)+len(x.Tracks)+cards == 0:
		return "", 0
	case x.Style == "modes" && len(x.Modes) > 0:
		return "modes", len(x.Modes)
	case x.Style == "songs" && len(x.Tracks) > 0:
		return "songs", len(x.Tracks)
	case x.Style == "charts" && len(x.Playlists) > 0:
		return "charts", len(x.Playlists)
	case x.Style == "grid" && cards > 0:
		return "grid", cards
	case len(x.Tracks)+cards == 0:
		return "modes", len(x.Modes)
	case cards == 0:
		return "songs", len(x.Tracks)
	}
	return "shelf", cards + len(x.Tracks)
}

// layoutOf is the layout of a page's sections, for its skeleton next time.
func layoutOf(sections []*model.Section) []string {
	var out []string
	for _, x := range sections {
		style, n := drawn(x)
		if style == "" {
			continue
		}
		if style == "grid" && x.Title != "" {
			style = "grid+"
		}
		out = append(out, style+":"+strconv.Itoa(n))
	}
	return out
}

// layout is how the page of a key looked last, or the first of the keys that
// looked any way; a usual page when none is known.
func (p *Pages) layout(keys ...string) []string {
	for _, key := range keys {
		if key == "" {
			continue
		}
		if at, ok := p.layouts[key]; ok {
			return at
		}
		if p.Settings != nil {
			if at, ok := p.Settings.HomeLayout(key); ok {
				return at
			}
		}
	}
	if strings.HasSuffix(keys[0], "/discover") {
		return []string{"shelf:14", "songs:12"}
	}
	return []string{"modes:5", "shelf:10", "songs:12"}
}

// keepLayout remembers how the page of some keys looks.
func (p *Pages) keepLayout(layout []string, keys ...string) {
	for _, key := range keys {
		if key == "" || slices.Equal(p.layouts[key], layout) {
			continue
		}
		p.layouts[key] = layout
		if p.Settings != nil {
			p.Settings.SetHomeLayout(key, layout)
		}
	}
}
