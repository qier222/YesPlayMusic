package shell

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// Media shows what plays in the system's media controls: Now Playing on
// macOS, the media overlay on Windows, MPRIS on Linux.
type Media interface {
	Show(MediaInfo)
	Clear()
}

// MediaInfo is what the controls show.
type MediaInfo struct {
	Title, Album       string
	Artists            []string
	Duration, Position time.Duration
	Playing            bool
	Art                []byte
	// For MPRIS, which shows and sets these too.
	Key     string
	Shuffle bool
	Repeat  string // off, all or one
	Volume  float64
}

// MediaCommand is what the media keys and the controls ask.
type MediaCommand int

const (
	MediaPlay MediaCommand = iota
	MediaPause
	MediaStop
	MediaNext
	MediaPrevious
	MediaSeek
)

// RunMedia does what the media keys and the controls ask; pos is where a
// seek goes.
func RunMedia(app App, cmd MediaCommand, pos time.Duration) {
	pb := app.Playback
	switch cmd {
	case MediaPlay:
		if !pb.Playing().Peek() {
			pb.Toggle()
		}
	case MediaPause:
		if pb.Playing().Peek() {
			pb.Toggle()
		}
	case MediaStop:
		if pb.Playing().Peek() {
			pb.Toggle()
		}
		pb.Seek(0)
	case MediaNext:
		pb.Next()
	case MediaPrevious:
		pb.Previous()
	case MediaSeek:
		pb.Seek(pos)
	}
}

type mediaState struct {
	key      string
	playing  bool
	duration time.Duration
	position time.Duration
	shuffle  bool
	repeat   string
	volume   float64
}

// showMedia keeps the controls showing what plays: again as it changes,
// and as the position jumps from where the system counts it.
func showMedia(app App) {
	m := app.Media
	if m == nil {
		return
	}
	pb := app.Playback
	var (
		sent    *mediaState
		sentAt  time.Time
		art     []byte
		artKey  string
		current *model.Track
	)
	show := func(st mediaState) {
		t := current
		info := MediaInfo{Title: t.Title, Album: t.Album.Name, Duration: st.duration, Position: st.position, Playing: st.playing,
			Key: st.key, Shuffle: st.shuffle, Repeat: st.repeat, Volume: st.volume}
		for _, a := range t.Artists {
			info.Artists = append(info.Artists, a.Name)
		}
		if artKey == st.key {
			info.Art = art
		}
		m.Show(info)
		sent, sentAt = &st, time.Now()
	}
	ui.Watch(func() mediaState {
		t := pb.Current().Get()
		if t == nil {
			return mediaState{}
		}
		volume := pb.Volume().Get()
		if pb.Muted().Get() {
			volume = 0
		}
		return mediaState{key: t.Key(), playing: pb.Playing().Get(), duration: pb.Duration().Get(), position: pb.Position().Get(),
			shuffle: pb.Shuffle().Get(), repeat: string(pb.Repeat().Get()), volume: volume}
	}, func(st, _ mediaState) {
		if st.key == "" {
			if sent != nil {
				m.Clear()
				sent, art, artKey = nil, nil, ""
			}
			return
		}
		current = pb.Current().Peek()
		changed := sent == nil || st.key != sent.key
		expected := sent
		if !changed {
			at := expected.position
			if expected.playing {
				at += time.Since(sentAt)
			}
			d := st.position - at
			same := st.playing == sent.playing && st.duration == sent.duration &&
				st.shuffle == sent.shuffle && st.repeat == sent.repeat && st.volume == sent.volume
			if same && d < 1500*time.Millisecond && d > -1500*time.Millisecond {
				return
			}
		}
		show(st)
		if changed && app.MediaArt != nil {
			key, cover := st.key, current.Cover
			app.MediaArt(cover, func(b []byte) {
				if sent == nil || sent.key != key || b == nil {
					return
				}
				art, artKey = b, key
				show(*sent)
			})
		}
	})
}
