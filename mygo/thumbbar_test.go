package main

import (
	"bytes"
	"image/png"
	"testing"

	"github.com/egoist/mygo"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// What the app shows on the taskbar reaches the window as four buttons, with
// icons for its colour and scale, and a click does what the button says.
func TestTheButtonsOfTheTaskbar(t *testing.T) {
	var sent [][]mygo.ThumbButton
	var did []shell.TrayAction
	light, scale := false, 1.0
	b := &taskbar{run: func(a shell.TrayAction) { did = append(did, a) }, light: func() bool { return light }, scale: func() float64 { return scale }}
	b.Show(shell.TaskbarState{}) // before there is a window
	b.set = func(list []mygo.ThumbButton) error { sent = append(sent, list); return nil }
	b.refresh()
	if len(sent) != 1 || len(sent[0]) != 4 || !sent[0][0].Hidden || !sent[0][3].Hidden {
		t.Fatalf("with nothing to play sent %v", sent)
	}
	st := shell.TaskbarState{Active: true, Previous: "上一首", PlayPause: "播放", Next: "下一首", Like: "喜欢"}
	b.Show(st)
	b.Show(st)
	b.refresh()
	if len(sent) != 2 {
		t.Fatalf("sent %d times, want twice", len(sent))
	}
	for i, tip := range []string{"上一首", "播放", "下一首", "喜欢"} {
		x := sent[1][i]
		if x.ToolTip != tip || x.Hidden {
			t.Errorf("button %d is %q, hidden %v", i, x.ToolTip, x.Hidden)
		}
		x.Click(&x, nil)
	}
	if want := []shell.TrayAction{shell.TrayPrevious, shell.TrayPlayPause, shell.TrayNext, shell.TrayLike}; len(did) != 4 || did[0] != want[0] || did[1] != want[1] || did[2] != want[2] || did[3] != want[3] {
		t.Errorf("clicks did %v", did)
	}
	// pixel is the colour in the middle of a button's icon, of 32 pixels.
	pixel := func(i, size int) (r, a uint32) {
		img, err := png.Decode(bytes.NewReader(sent[len(sent)-1][i].Icon))
		if err != nil || img.Bounds().Dx() != size {
			t.Fatalf("icon %d: %v %v", i, err, img.Bounds())
		}
		r, _, _, a = img.At(size/2, size/2).RGBA()
		return r >> 8, a >> 8
	}
	if r, a := pixel(1, 32); r != 0xf7 || a != 0xff {
		t.Errorf("play on a dark taskbar is %x, alpha %x", r, a)
	}
	if _, a := pixel(3, 32); a != 0 {
		t.Error("a heart not liked is filled")
	}
	st.Playing, st.Liked = true, true
	b.Show(st)
	if _, a := pixel(1, 32); a != 0 {
		t.Error("shows play while it plays")
	}
	if r, a := pixel(3, 32); r != 0xff || a != 0xff {
		t.Errorf("a liked heart is %x, alpha %x", r, a)
	}
	st.Playing, light, scale = false, true, 1.5
	b.Show(st)
	if r, a := pixel(1, 48); r != 0x18 || a != 0xff {
		t.Errorf("play on a light taskbar is %x, alpha %x", r, a)
	}
}
