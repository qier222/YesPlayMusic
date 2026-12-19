package shell

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
)

// Island is the player around the notch of a Mac's screen.
type Island interface {
	SetEnabled(on, primaryDisplay bool)
	Update(IslandSong)
	// SetArt shows a cover, PNG or JPEG, or none.
	SetArt(art []byte)
}

// IslandSong is what the island shows. Without a title it shows nothing.
type IslandSong struct {
	Title, Artist      string
	Duration, Position time.Duration
	Playing            bool
}

type islandState struct {
	on, playing, primaryDisplay bool
	key                         string
	duration, position          time.Duration
}

// showIsland keeps the island showing what plays while the user has it on. It
// counts the position on by itself, and is told of jumps only.
func showIsland(app App) {
	island := app.Island
	if island == nil {
		return
	}
	pb := app.Playback
	var sent islandState
	var sentAt time.Time
	used := false // it is left alone until first turned on
	ui.Watch(func() islandState {
		st := islandState{on: app.Settings == nil || app.Settings.On(settings.DynamicIsland), playing: pb.Playing().Get(),
			duration: pb.Duration().Get(), position: pb.Position().Get()}
		st.primaryDisplay = app.Settings != nil && app.Settings.IslandPrimaryDisplay()
		if t := pb.Current().Get(); t != nil {
			st.key = t.Key()
		}
		return st
	}, func(st, _ islandState) {
		if !used && !st.on {
			return
		}
		at := sent.position
		if sent.playing {
			at += time.Since(sentAt)
		}
		jump, first, now := st.position-at, !used, st
		now.position = sent.position
		if !first && now == sent && jump < 1500*time.Millisecond && jump > -1500*time.Millisecond {
			return
		}
		turned, another := st.on != sent.on || (st.on && st.primaryDisplay != sent.primaryDisplay), first || st.key != sent.key
		used, sent, sentAt = true, st, time.Now()
		if turned {
			island.SetEnabled(st.on, st.primaryDisplay)
		}
		song := IslandSong{Duration: st.duration, Position: st.position, Playing: st.playing}
		t := pb.Current().Peek()
		if t != nil {
			song.Title, song.Artist = t.Title, t.ArtistNames()
		}
		if another {
			island.SetArt(nil)
			if t != nil && app.MediaArt != nil {
				app.MediaArt(t.Cover, func(art []byte) {
					if sent.key == st.key && art != nil {
						island.SetArt(art)
					}
				})
			}
		}
		island.Update(song)
	})
}
