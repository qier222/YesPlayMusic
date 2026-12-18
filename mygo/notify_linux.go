//go:build linux && !e2e

package main

import (
	"log"
	"os"
	"path/filepath"
	"strconv"

	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// Linux sends notifications itself, named YesPlayMusic as Flutter's are:
// through mygo they are named after the program until its desktop entry is
// installed.
func init() { notifier = &linuxNotifier{} }

type linuxNotifier struct{ n platform.Notifications }

func (l *linuxNotifier) Notify(n shell.TrackNotice) {
	go func() {
		icon := ""
		if len(n.Art) > 0 {
			dir := filepath.Join(os.TempDir(), "yesplaymusic-notify-"+strconv.Itoa(os.Getuid()))
			path := filepath.Join(dir, "art.jpg")
			if os.MkdirAll(dir, 0o700) == nil && os.WriteFile(path, n.Art, 0o600) == nil {
				icon = path
			}
		}
		if err := l.n.Show(icon, n.Title, n.Body); err != nil {
			log.Printf("notification: %v", err)
		}
	}()
}
