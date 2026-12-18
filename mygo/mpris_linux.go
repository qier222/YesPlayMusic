//go:build linux && !e2e

package main

import (
	"crypto/sha1"
	"encoding/hex"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// Linux serves MPRIS itself, as the Flutter version's runner does: mygo
// owns a name of each instance (org.mpris.MediaPlayer2.<app>.instance<pid>),
// where desktops and scripts look for org.mpris.MediaPlayer2.YesPlayMusic.
func init() {
	m := &mprisMedia{}
	nowPlaying = m
	listenToMedia = func(func(shell.MediaCommand, time.Duration)) {}
	startMedia = m.start
}

type mprisMedia struct {
	mu      sync.Mutex
	server  *platform.MPRIS
	art     string // the file the cover was last written to
	artFor  string
	pending *platform.MPRISState
}

func (m *mprisMedia) start(app shell.App, post func(func()), raise, quit func()) {
	run := func(c platform.MPRISCommand) {
		post(func() { runMPRIS(app, c, raise, quit) })
	}
	go func() {
		s, err := platform.StartMPRIS(run)
		if err != nil {
			log.Printf("mpris: %v", err)
			return
		}
		m.mu.Lock()
		m.server = s
		pending := m.pending
		m.mu.Unlock()
		if pending != nil {
			s.Update(*pending)
		}
	}()
}

func runMPRIS(app shell.App, c platform.MPRISCommand, raise, quit func()) {
	pb := app.Playback
	switch c.Name {
	case "play":
		shell.RunMedia(app, shell.MediaPlay, 0)
	case "pause":
		shell.RunMedia(app, shell.MediaPause, 0)
	case "toggle":
		pb.Toggle()
	case "stop":
		shell.RunMedia(app, shell.MediaStop, 0)
	case "next":
		shell.RunMedia(app, shell.MediaNext, 0)
	case "previous":
		shell.RunMedia(app, shell.MediaPrevious, 0)
	case "seek":
		shell.RunMedia(app, shell.MediaSeek, c.Pos)
	case "shuffle":
		if pb.Shuffle().Peek() != c.On {
			pb.ToggleShuffle()
		}
	case "repeat":
		for range 3 {
			if string(pb.Repeat().Peek()) == c.Repeat {
				break
			}
			pb.CycleRepeat()
		}
	case "volume":
		pb.SetVolume(min(c.Volume, 1))
	case "raise":
		raise()
	case "quit":
		quit()
	}
}

func (m *mprisMedia) Show(i shell.MediaInfo) {
	s := platform.MPRISState{
		Key: i.Key, Title: i.Title, Album: i.Album, Artists: i.Artists, Duration: i.Duration, Position: i.Position,
		Playing: i.Playing, Shuffle: i.Shuffle, Repeat: i.Repeat, Volume: i.Volume,
	}
	m.mu.Lock()
	s.ArtURL = m.artURL(i.Key, i.Art)
	server := m.server
	if server == nil {
		m.pending = &s
	}
	m.mu.Unlock()
	if server != nil {
		server.Update(s)
	}
}

func (m *mprisMedia) Clear() {
	m.mu.Lock()
	server := m.server
	m.pending = nil
	m.dropArt()
	m.mu.Unlock()
	if server != nil {
		server.Clear()
	}
}

// artURL writes the cover where clients can read it, a file for each song
// since they keep what a URL showed.
func (m *mprisMedia) artURL(key string, art []byte) string {
	if len(art) == 0 {
		return ""
	}
	if m.artFor == key && m.art != "" {
		return (&url.URL{Scheme: "file", Path: m.art}).String()
	}
	dir := filepath.Join(os.TempDir(), "yesplaymusic-mpris-"+strconv.Itoa(os.Getuid()))
	if os.MkdirAll(dir, 0o700) != nil {
		return ""
	}
	sum := sha1.Sum([]byte(key))
	path := filepath.Join(dir, hex.EncodeToString(sum[:8])+".jpg")
	if os.WriteFile(path, art, 0o600) != nil {
		return ""
	}
	if m.art != path {
		m.dropArt()
	}
	m.art, m.artFor = path, key
	return (&url.URL{Scheme: "file", Path: path}).String()
}

func (m *mprisMedia) dropArt() {
	if m.art != "" {
		_ = os.Remove(m.art)
	}
	m.art, m.artFor = "", ""
}
