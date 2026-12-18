package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestTheCachesAreWhereTheUserChose(t *testing.T) {
	if got := cacheRoot("  ", "/def"); got != "/def" {
		t.Errorf("no choice: %q", got)
	}
	if got := cacheRoot("/mine/./caches/", "/def"); got != "/mine/caches" {
		t.Errorf("chosen: %q", got)
	}
	if !sameDir(`/A/b/`, `/a/B`, true) || sameDir(`/A/b`, `/a/B`, false) || !sameDir("/a/b/", "/a/b", false) {
		t.Error("folders compared wrong")
	}
}

// scripts/package.sh reads the version from system.go with sed; this keeps
// the line it looks for, so the packages and the app agree.
func TestThePackagesTakeTheAppsVersion(t *testing.T) {
	src, err := os.ReadFile("system.go")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^const appVersion = "(.*)"$`).FindSubmatch(src)
	if m == nil || string(m[1]) != appVersion {
		t.Fatalf("package.sh would read %q, the app says %q", m, appVersion)
	}
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(appVersion) {
		t.Errorf("version %q is not major.minor.patch", appVersion)
	}
	script, err := os.ReadFile("scripts/package.sh")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(script), `s/^const appVersion = "\(.*\)"$/\1/p`) {
		t.Error("package.sh no longer reads appVersion from system.go")
	}
}
