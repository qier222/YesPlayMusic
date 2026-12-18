package main

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
)

// broken is the standard error of a Windows app without a console.
type broken struct{}

func (broken) Write([]byte) (int, error) { return 0, errors.New("the handle is invalid") }

func TestLogOutlastsStderr(t *testing.T) {
	dir := t.TempDir()
	l, err := platform.OpenLog(dir)
	if err != nil {
		t.Fatal(err)
	}
	log.New(logOutput(l, broken{}), "", 0).Print("a line")
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "app.log")); !strings.Contains(string(b), "a line") {
		t.Errorf("the log holds %q", b)
	}
}
