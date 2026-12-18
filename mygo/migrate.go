package main

import (
	"context"
	"log"
	"os"
	"sync"

	"github.com/qier222/YesPlayMusic/mygo/internal/cache"
	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
)

// release is set by release builds (-ldflags "-X main.release=1"): they
// keep their own data and bring in the Flutter version's on first start.
var release = ""

// flutterData is the Flutter version's data folder to import, "" for none.
var flutterData = func(dirs platform.Dirs) string {
	if release == "" {
		return ""
	}
	return platform.FlutterDataDir(dirs.Home, os.Getenv)
}

// importFlutter brings the Flutter version's data in once, but for the songs
// it cached; what fails is logged and the app starts all the same.
func importFlutter(dirs platform.Dirs) {
	platform.KeepPrivate(dirs.Data)
	from := flutterData(dirs)
	if from == "" {
		return
	}
	r, err := platform.FlutterImport{From: from, To: dirs.Data}.Run()
	if r.Done {
		log.Printf("import: from %s: %v, %d files could not be read", from, r.Items, len(r.Failed))
	}
	if err != nil {
		log.Printf("import: %v", err)
	}
}

// adoptSongs takes over the songs the Flutter version cached, in the
// background. stop ends it and waits until it has; the next start goes on.
func adoptSongs(dirs platform.Dirs, audio *cache.Audio) (stop func()) {
	from := flutterData(dirs)
	if from == "" {
		return func() {}
	}
	ctx, cancel := context.WithCancel(context.Background())
	var running sync.WaitGroup
	running.Go(func() {
		imp := platform.FlutterImport{From: from, To: dirs.Data}
		songs, pending := imp.PendingAudio()
		if !pending {
			return
		}
		found := make([]cache.Found, len(songs))
		for i, s := range songs {
			found[i] = cache.Found(s)
		}
		n, done := audio.Adopt(ctx, found)
		log.Printf("import: %d of %d cached songs, to the end %v", n, len(found), done)
		if done {
			if err := imp.AudioDone(); err != nil {
				log.Printf("import: %v", err)
			}
		}
	})
	return func() { cancel(); running.Wait() }
}
