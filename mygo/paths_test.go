package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"

	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
)

// What mygo writes itself stays out of the Flutter version's data folder.
func TestMyGoWritesInTheAppsFolders(t *testing.T) {
	root := t.TempDir()
	dirs := platform.Dirs{Home: root, Data: filepath.Join(root, "data"), Cache: filepath.Join(root, "cache")}
	if err := setPaths(dirs); err != nil {
		t.Fatal(err)
	}
	for _, name := range []mygo.PathName{mygo.PathUserData, mygo.PathLogs, mygo.PathCache} {
		t.Cleanup(func() { mygo.App.SetPath(name, "") })
		dir, err := mygo.App.Path(name)
		if err != nil || !strings.HasPrefix(dir, root) {
			t.Errorf("%s is %s, %v", name, dir, err)
		}
		if _, err := os.Stat(dir); err != nil {
			t.Error(err)
		}
	}
}
