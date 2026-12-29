package nowplaying

import (
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// sleepChoices are minutes.
var sleepChoices = []int{15, 30, 45, 60, 90}

const (
	longestSleep = 720 // minutes
	sleepDigits  = 3
)

// more opens the song actions and Now Playing controls.
func (n *Page) more(button ui.Element) {
	asking := ui.NewSignal(false)
	menu := button.MenuBase(ui.NewSignal(false))
	menu.Popup(func(panel ui.Element) {
		widget.MenuPanel(panel, s.Of(), func() {
			if t := n.Playback.Current().Peek(); t != nil {
				n.SongMenuItems(menu, t)
				widget.MenuLine(menu.Separator())
			}
			rows, lines, sleep := len(sleepChoices)+2, 1, n.Playback.Sleep().Peek()
			on := sleep.AfterSong || !sleep.At.IsZero()
			if on {
				rows, lines = rows+1, lines+1
			}
			widget.Submenu(menu, widget.MenuRow{Label: l10n.SleepTimer(), Checked: on}, widget.MenuHeight(rows, lines, false),
				func(sub *ui.MenuParts, _ func(float32)) { n.sleepItems(sub, asking) })
			if n.FullScreen != nil && n.ToggleFullScreen != nil && !n.FullScreen.Peek() {
				widget.MenuItem(menu.Item(), widget.MenuRow{Label: l10n.ActionEnterFullScreen()}).OnClick(func() {
					if !n.FullScreen.Peek() {
						n.ToggleFullScreen()
					}
				})
			}
		})
	}, ui.Placement{Side: ui.SideTop, Align: s.End, Offset: 8, EdgeMargin: 8})
	n.askSleep(asking)
}

func (n *Page) sleepItems(menu *ui.MenuParts, asking *ui.Signal[bool]) {
	pb := n.Playback
	item := func(label string, checked bool, do func()) {
		widget.MenuItem(menu.Item(), widget.MenuRow{Label: label, Checked: checked}).OnClick(do)
	}
	for _, minutes := range sleepChoices {
		item(l10n.Minutes(minutes), false, func() { n.sleepIn(minutes) })
	}
	item(l10n.SleepCustom(), false, func() { asking.Set(true) })
	widget.MenuLine(menu.Separator())
	sleep := pb.Sleep().Peek()
	item(l10n.SleepAfterSong(), sleep.AfterSong, func() {
		pb.SleepAfterSong()
		n.Notify(l10n.SleepingAfter())
	})
	off := l10n.SleepOff()
	switch {
	case !sleep.At.IsZero():
		off = l10n.SleepOffLeft(time.Until(sleep.At))
	case !sleep.AfterSong:
		return
	}
	widget.MenuLine(menu.Separator())
	item(off, false, func() {
		pb.CancelSleep()
		n.Notify(l10n.SleepIsOff())
	})
}

func (n *Page) sleepIn(minutes int) {
	n.Playback.SleepAfter(time.Duration(minutes) * time.Minute)
	n.Notify(l10n.SleepingIn(minutes))
}

// askSleep asks for a number of minutes.
func (n *Page) askSleep(asking *ui.Signal[bool]) {
	widget.Dialog(asking, "clock", l10n.SleepCustomTitle(), func() widget.DialogAction {
		text := ui.NewSignal("")
		minutes := func() int {
			v, _ := strconv.Atoi(strings.TrimSpace(text.Get()))
			return min(v, longestSleep)
		}
		start := func() {
			if m := ui.Untrack(minutes); m > 0 {
				asking.Set(false)
				n.sleepIn(m)
			}
		}
		ui.Watch(text.Get, func(now, _ string) {
			digits := strings.Map(func(r rune) rune {
				if r < '0' || r > '9' {
					return -1
				}
				return r
			}, now)
			if digits = digits[:min(len(digits), sleepDigits)]; digits != now {
				text.Set(digits)
			}
		})
		widget.DialogField(text, l10n.SleepCustomHint(), sleepDigits, start)
		return widget.DialogAction{Label: l10n.SleepCustomStart(), Do: start, Ready: func() bool { return minutes() > 0 }}
	})
}
