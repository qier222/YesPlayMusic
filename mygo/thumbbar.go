package main

import (
	"bytes"
	"image/png"
	"log"
	"math"
	"runtime"

	"github.com/egoist/mygo"

	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/assets"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// taskbar keeps the buttons under the window's preview on the Windows
// taskbar, with icons for the taskbar's colour and the screen's scale.
type taskbar struct {
	// set sends the buttons to the window; nil until there is one.
	set   func([]mygo.ThumbButton) error
	light func() bool
	scale func() float64
	run   func(shell.TrayAction)

	state shell.TaskbarState
	sent  look
	icons map[assets.Glyph][]byte // of sent
}

// look is all that the buttons look like.
type look struct {
	state shell.TaskbarState
	light bool
	size  int
}

// newTaskbar gives the buttons where a taskbar has them: Windows.
var newTaskbar = func(run func(shell.TrayAction)) *taskbar {
	if runtime.GOOS != "windows" {
		return nil
	}
	return &taskbar{run: run, light: platform.TaskbarIsLight}
}

// attach gives the buttons to the window, and follows its screen and the
// system's colours.
func (b *taskbar) attach(w *mygo.Window) {
	b.set = w.SetThumbBar
	b.scale = func() float64 { return mygo.Screen.DisplayMatching(w.Bounds()).ScaleFactor }
	b.refresh()
	mygo.Theme.OnUpdated(b.refresh)
	w.OnMove(b.refresh)
	w.OnResize(b.refresh)
}

func (b *taskbar) Show(st shell.TaskbarState) {
	b.state = st
	b.refresh()
}

// refresh sends the buttons when they look other than those sent.
func (b *taskbar) refresh() {
	if b.set == nil {
		return
	}
	// mygo makes icons of 32 pixels for a screen of scale 1.
	now := look{b.state, b.light(), int(math.Round(32 * max(b.scale(), 1)))}
	if now == b.sent {
		return
	}
	if b.icons == nil || now.light != b.sent.light || now.size != b.sent.size {
		b.icons = map[assets.Glyph][]byte{}
	}
	button := func(g assets.Glyph, tip string, does shell.TrayAction) mygo.ThumbButton {
		icon := b.icons[g]
		if icon == nil {
			var out bytes.Buffer
			_ = png.Encode(&out, g.Image(now.size, now.light))
			icon = out.Bytes()
			b.icons[g] = icon
		}
		return mygo.ThumbButton{Icon: icon, ToolTip: tip, Hidden: !now.state.Active || does == shell.TrayLike && tip == "",
			Click: func(*mygo.ThumbButton, *mygo.Window) { b.run(does) }}
	}
	play, heart := assets.GlyphPlay, assets.GlyphHeart
	if now.state.Playing {
		play = assets.GlyphPause
	}
	if now.state.Liked {
		heart = assets.GlyphHeartFilled
	}
	b.sent = now
	if err := b.set([]mygo.ThumbButton{
		button(assets.GlyphPrevious, now.state.Previous, shell.TrayPrevious),
		button(play, now.state.PlayPause, shell.TrayPlayPause),
		button(assets.GlyphNext, now.state.Next, shell.TrayNext),
		button(heart, now.state.Like, shell.TrayLike),
	}); err != nil {
		log.Printf("taskbar buttons: %v", err)
	}
}
