package shell_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

func TestCaptionButtons(t *testing.T) {
	var did []string
	maximized := ui.NewSignal(false)
	w := openWith(t, nil, func(app *shell.App) {
		app.Caption = &shell.Caption{
			Minimize: func() { did = append(did, "minimize") }, Close: func() { did = append(did, "close") },
			Zoom: func() { did = append(did, "zoom"); maximized.Set(!maximized.Peek()) }, Maximized: maximized,
		}
	})
	for _, label := range []string{"最小化", "最大化", "向下还原", "关闭"} {
		w.click(label)
	}
	if len(did) != 4 || did[0] != "minimize" || did[1] != "zoom" || did[2] != "zoom" || did[3] != "close" {
		t.Errorf("the buttons did %q", did)
	}
	r, ok := w.Find("关闭")
	if !ok || r.W != 46 || r.H != 32 || r.Y != 0 || r.X+r.W != width {
		t.Errorf("close is at %+v", r)
	}
}

func TestNoCaptionButtonsWhereTheSystemDrawsThem(t *testing.T) {
	w := open(t)
	if _, ok := w.shown("最小化"); ok {
		t.Error("the app draws buttons of its own")
	}
}

// The buttons of the window are not shown in full screen; leaving it brings
// them back.
func TestCaptionButtonsGoInFullScreen(t *testing.T) {
	fullscreen := ui.NewSignal(false)
	w := openWith(t, nil, func(app *shell.App) {
		app.FullScreen = fullscreen
		app.Caption = &shell.Caption{
			Minimize: func() {}, Zoom: func() {}, Close: func() {},
			Maximized: ui.NewSignal(false), FullScreen: fullscreen,
		}
	})
	w.wants("最小化", true)
	w.wants("关闭", true)

	fullscreen.Set(true)
	w.Frame()
	w.wants("最小化", false)
	w.wants("最大化", false)
	w.wants("关闭", false)

	fullscreen.Set(false)
	w.Frame()
	w.wants("最小化", true)
	w.wants("关闭", true)
}
