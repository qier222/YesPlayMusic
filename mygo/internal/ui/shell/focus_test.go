package shell_test

import (
	"image"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/plugins"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
)

// focus is the name of what has the keyboard focus, and its bounds.
func (w *window) focus() (string, ui.Rect, bool) {
	for _, a := range w.AccessAll() {
		if a.Focused {
			return a.Name, a.Bounds, true
		}
	}
	return "", ui.Rect{}, false
}

// tabs are the names of what n presses of Tab go to.
func (w *window) tabs(n int) []string {
	var out []string
	for range n {
		w.Key(0, ui.KeyTab)
		w.step(50 * time.Millisecond)
		name, _, _ := w.focus()
		out = append(out, name)
	}
	return out
}

// Tab goes round the composer, not on to the page under it, and a long
// comment has the room down to the bottom of the buttons.
func TestTabKeepsToTheComposer(t *testing.T) {
	w := withSource(t, talk+`export function postComment() {}`)
	w.openSong(navigation.Comments)
	w.waitFor("短")
	w.click(l10n.CommentWrite())
	w.step(time.Second)
	w.Type("好")
	w.step(100 * time.Millisecond)
	hint, r, _ := w.focus()
	if got, want := w.tabs(4), []string{l10n.ActionCancel(), l10n.CommentPost(), hint, l10n.ActionCancel()}; !slices.Equal(got, want) {
		t.Errorf("Tab goes to %q, want %q", got, want)
	}
	if r.Y+r.H != height-168 {
		t.Errorf("the field ends at %v", r.Y+r.H)
	}
	w.Key(0, ui.KeyEscape)
	w.step(time.Second)
	if _, ok := w.shown(l10n.CommentWrite()); !ok {
		t.Error("the page is still out of reach")
	}
}

// Tab keeps to the code of a sign-in, not the page under it.
func TestTabKeepsToTheCodeOfASignIn(t *testing.T) {
	w := openSources(t)
	w.addSource("src.one", `
export async function account() { return null; }
export function signIn() { host.signInPrompt({ text: "请用手机扫码", qr: "https://example.invalid" }); return new Promise(() => {}); }
export function search() { return { tracks: [] }; }`)
	w.until(func() bool {
		return slices.ContainsFunc(w.plugins.Cards(), func(c plugins.Card) bool { return c.ID == "src.one" && c.CanSignIn })
	})
	w.step(300 * time.Millisecond)
	w.pluginMenu()
	w.choose("登录账号")
	w.waitFor("请用手机扫码")
	w.step(300 * time.Millisecond)
	if got, want := w.tabs(3), []string{l10n.ActionCancel(), "", l10n.ActionCancel()}; !slices.Equal(got, want) {
		t.Errorf("Tab goes to %q, want %q", got, want)
	}
	w.Key(0, ui.KeyEscape)
	w.step(300 * time.Millisecond)
	if _, ok := w.shown("重新加载"); !ok {
		t.Error("the page is still out of reach")
	}
}

// The second step of installing a plugin has the focus that went with the
// field of the first.
func TestTheReviewOfAPluginHasTheFocus(t *testing.T) {
	w := openPlugins(t)
	w.pick = demoPlugin(t)
	w.click("安装插件")
	w.click("从本地文件夹安装…")
	w.waitFor("需要这些权限")
	w.step(time.Second)
	if _, _, ok := w.focus(); !ok {
		t.Fatal("nothing has the focus")
	}
	if got := w.tabs(1); got[0] != l10n.ActionClose() {
		t.Errorf("Tab goes to %q", got)
	}
}

// ring tells whether the line of the focus shows somewhere in r.
func (w *window) ring(r ui.Rect) bool {
	img := w.Image()
	scale := float32(img.Bounds().Dy()) / height
	in := image.Rect(int((r.X-6)*scale), int((r.Y-6)*scale), int((r.X+r.W+6)*scale), int((r.Y+r.H+6)*scale)).Intersect(img.Bounds())
	blue := 0
	for x := in.Min.X; x < in.Max.X; x++ {
		for y := in.Min.Y; y < in.Max.Y; y++ {
			if r, g, b, _ := img.At(x, y).RGBA(); b>>8 > r>>8+60 && b>>8 > g>>8+30 {
				blue++
			}
		}
	}
	return blue > 100
}

// Only Tab draws a line around what has the focus, as Flutter has none: not a
// click, and not around a whole dialog.
func TestOnlyTabDrawsTheLineOfTheFocus(t *testing.T) {
	w := openPlugins(t)
	w.addSource("src.one", `export function search() { return { tracks: [] }; }`)
	w.clickNth("设置", 1)
	w.step(time.Second)
	done := w.role(ui.RoleButton, l10n.ActionDone())
	if done.W != 96 || done.H != 48 {
		t.Errorf("the button is %v by %v to the keyboard", done.W, done.H)
	}
	if w.ring(done) {
		t.Error("a line before any key")
	}
	dialog := w.role(ui.RoleDialog, "src.one")
	for name := ""; name != l10n.ActionDone(); {
		if name = w.tabs(1)[0]; name == "" {
			t.Fatal("Tab never reaches the button")
		}
	}
	w.step(300 * time.Millisecond)
	if !w.ring(done) {
		t.Error("no line around the button Tab went to")
	}
	if got := w.tabs(1); got[0] != "src.one" {
		t.Fatalf("after the last button comes %q", got)
	}
	w.step(300 * time.Millisecond)
	if w.ring(dialog) {
		t.Error("a line around the dialog")
	}
	w.Key(0, ui.KeyEscape)
	w.step(time.Second)

	// A click leaves a button as it is.
	reload := w.role(ui.RoleButton, "重新加载")
	w.ClickAt(ui.Point{X: reload.X + reload.W/2, Y: reload.Y + reload.H/2})
	w.MoveTo(ui.Point{})
	w.step(time.Second)
	if w.ring(reload) {
		t.Error("a line around a button that was clicked")
	}
}
