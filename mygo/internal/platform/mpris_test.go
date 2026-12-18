package platform

import (
	"testing"
	"time"
)

func TestTrackIDsAreTheFlutterOnes(t *testing.T) {
	if got := TrackID("local:1"); got != "/org/mpris/MediaPlayer2/Track/t6c6f63616c3a31" {
		t.Errorf("track id %s", got)
	}
	if got := TrackID(""); got != "/org/mpris/MediaPlayer2/Track/tnone" {
		t.Errorf("no track id %s", got)
	}
}

func TestOnlyWhatChangedIsTold(t *testing.T) {
	a := &MPRISState{Key: "k", Title: "A", Duration: time.Minute, Playing: true, Repeat: "all", Volume: 1}
	all := MPRISChanges(nil, a)
	if all["PlaybackStatus"].Value() != "Playing" || all["LoopStatus"].Value() != "Playlist" || all["CanSeek"].Value() != true {
		t.Errorf("first update %v", all)
	}
	b := *a
	b.Playing, b.Repeat = false, "one"
	got := MPRISChanges(a, &b)
	if len(got) != 2 || got["PlaybackStatus"].Value() != "Paused" || got["LoopStatus"].Value() != "Track" {
		t.Errorf("changes %v", got)
	}
	gone := MPRISChanges(&b, nil)
	if gone["PlaybackStatus"].Value() != "Stopped" || gone["CanPlay"].Value() != false {
		t.Errorf("clear %v", gone)
	}
	if repeatMode(loopStatus("off")) != "off" || repeatMode("Nope") != "" {
		t.Error("loop status round trip")
	}
}

func TestNotificationsAreNamedAsInFlutter(t *testing.T) {
	a := NotifyArgs(7, "", "Song", "Artist")
	if a[0] != "YesPlayMusic" || a[1] != uint32(7) || a[2] != "yesplaymusic" || a[3] != "Song" || a[7] != int32(-1) {
		t.Errorf("args %v", a)
	}
}
