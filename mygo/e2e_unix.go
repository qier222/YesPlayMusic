//go:build e2e && !windows

package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/egoist/mygo"
)

// SIGUSR1 closes the window as its close button would, and SIGUSR2 tells
// whether it shows: the window takes no focus, so the menus can't close it.
func init() {
	opening = func(w *mygo.Window) {
		c := make(chan os.Signal, 1)
		signal.Notify(c, syscall.SIGUSR1, syscall.SIGUSR2)
		go func() {
			for sig := range c {
				if sig == syscall.SIGUSR1 {
					w.Close()
				} else {
					log.Printf("e2e: window visible %v", w.IsVisible())
				}
			}
		}()
	}
}
