package shell

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
)

// Notifier shows a system notification.
type Notifier interface {
	Notify(TrackNotice)
}

// TrackNotice is the notification of a song starting.
type TrackNotice struct {
	// ID is the same for each, so a new one replaces the one shown.
	ID          string
	Title, Body string
	Art         []byte
}

// TrackNoticeID names the track-change notification, as in Flutter.
const TrackNoticeID = "yesplaymusic.track_change"

// noticeDelay lets quick skips notify only of the song they end on.
const noticeDelay = 350 * time.Millisecond

type noticeState struct {
	key     string
	playing bool
}

// notifyTracks tells of each song as playback moves to it, while the user
// keeps the notification on. The song there at the start, resumed, and a
// song only paused and played again tell nothing.
func notifyTracks(app App) {
	n := app.Notifier
	if n == nil {
		return
	}
	pb := app.Playback
	c := ui.Current()
	on := func() bool { return app.Settings == nil || app.Settings.Settings.On(settings.TrackChangeNotification) }
	last := ""
	if t := pb.Current().Peek(); t != nil {
		last = t.Key()
	}
	revision := 0
	cancel := func() {}
	stop := func() {
		cancel()
		cancel = func() {}
		revision++
	}
	current := func(rev int) bool { return rev == revision && pb.Playing().Peek() && on() }
	ui.Watch(func() noticeState {
		t := pb.Current().Get()
		if t == nil {
			return noticeState{}
		}
		return noticeState{key: t.Key(), playing: pb.Playing().Get()}
	}, func(st, _ noticeState) {
		switch {
		case st.key == "":
			last = ""
			stop()
			return
		case !st.playing:
			stop()
			return
		case st.key == last:
			return
		}
		last = st.key
		t := pb.Current().Peek()
		title := strings.TrimSpace(t.Title)
		if !on() || title == "" {
			stop()
			return
		}
		stop()
		rev := revision
		notice := TrackNotice{ID: TrackNoticeID, Title: title, Body: strings.TrimSpace(t.ArtistNames())}
		cover := t.Cover
		cancel = c.After(noticeDelay, func() {
			if !current(rev) {
				return
			}
			if cover == "" || app.MediaArt == nil {
				n.Notify(notice)
				return
			}
			app.MediaArt(cover, func(art []byte) {
				if current(rev) {
					notice.Art = art
					n.Notify(notice)
				}
			})
		})
	})
}
