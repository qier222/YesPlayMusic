package widget

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LinkPart is a piece of a line of text. Without Open it is plain.
type LinkPart struct {
	Text string
	Open func()
}

// Links is a line of text whose parts each open their own page: one takes the
// color hover and a line under it while the pointer is on it. style is that of
// the whole line, and color that of its words.
func Links(parts []LinkPart, color, hover s.Color, style ...s.Attr) ui.Element {
	button, opens := 0, false
	line := ui.RichText(func() {
		for _, p := range parts {
			if p.Text == "" {
				continue
			}
			t := ui.Text(p.Text)
			if p.Open != nil {
				opens = true
				t.OnClick(func() {
					if button == 0 {
						p.Open()
					}
				}).Style(s.TextColor(color), s.Hover(s.TextColor(hover), s.Underline(true)))
			}
		}
	}).Style(append([]s.Attr{s.TextColor(color)}, style...)...)
	if opens {
		// mygo opens a link with any button of the mouse; only the first is
		// to. This hears of a press before the link does.
		line.OnPointer(func(ev ui.PointerEvent) { button = ev.Button })
	}
	return line
}
