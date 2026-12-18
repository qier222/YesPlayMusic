package main

import (
	"encoding/base64"
	"log"

	"github.com/egoist/mygo"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/about"
	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
)

// updates is "sparkle" in the releases built with the updater's key
// (scripts/package.sh with SPARKLE_PUBLIC_KEY or WINDOWS_DSA_PUBLIC_KEY): they
// update with Sparkle on macOS and WinSparkle on Windows, as the Flutter app's
// releases did. Other builds check GitHub's latest release and link to it.
var updates = ""

// winSparkleDSA is the PEM of WinSparkle's public DSA key in base64, set as
// updates is on Windows.
var winSparkleDSA = ""

// updateFeed is the appcast, set apart from the release's for a test.
var updateFeed = ""

// systemUpdater starts the system's updater where the build has it, nil
// where it has not or it cannot start, which is logged.
func systemUpdater(autoCheck bool) about.Native {
	if updates != "sparkle" {
		return nil
	}
	pem, err := base64.StdEncoding.DecodeString(winSparkleDSA)
	if err != nil {
		log.Printf("updater: the DSA key: %v", err)
		return nil
	}
	u, err := platform.StartSystemUpdater(platform.SystemUpdaterOptions{
		Feed: updateFeed, AutoCheck: autoCheck, DSAPublicKey: string(pem),
		Quit: func() { mygo.App.Quit() },
	})
	if err != nil {
		log.Printf("updater: %v", err)
		return nil
	}
	return u
}
