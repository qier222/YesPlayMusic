package main

import (
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"strings"
	"testing"
)

const (
	module = "github.com/qier222/YesPlayMusic/mygo"
	uikit  = "github.com/egoist/mygo"
)

// The layers, from the bottom up. A package imports those of the layers below.
const (
	model = iota
	backend
	app
	view
)

var layers = map[string]int{
	"model":     model,
	"player":    backend,
	"library":   backend,
	"analytics": backend,
	"cache":     backend,
	"platform":  backend,
	"plugin":    backend,
	"mcp":       backend,
	"app":       app,
	"ui":        view,
}

type goPackage struct {
	ImportPath string
	Imports    []string
}

func TestImportsGoDown(t *testing.T) {
	for _, p := range packages(t) {
		if p.ImportPath == module || strings.HasPrefix(p.ImportPath, module+"/scripts/") {
			continue // main puts all together, and a script isn't in the app
		}
		own := layerOf(t, p.ImportPath)
		for _, imported := range p.Imports {
			if own < app && strings.HasPrefix(imported+"/", uikit+"/") {
				t.Errorf("%s uses MyGo", p.ImportPath)
			}
			if !strings.HasPrefix(imported, module) {
				continue
			}
			// The packages of the interface build on each other. Those of the
			// other layers know nothing of their neighbors.
			if to := layerOf(t, imported); to > own || to == own && own != view {
				t.Errorf("%s imports %s, which is not below it", p.ImportPath, imported)
			}
		}
	}
}

// The interface shows state and calls methods. It opens no file, and starts no
// player.
func TestInterfaceStaysOffTheSystem(t *testing.T) {
	backends := []string{"os", "os/exec", "net", "net/http"}
	for _, name := range []string{"player", "library", "cache", "platform"} {
		backends = append(backends, module+"/internal/"+name)
	}
	for _, p := range packages(t) {
		if !strings.HasPrefix(p.ImportPath, module+"/internal/ui/") {
			continue
		}
		for _, imported := range p.Imports {
			for _, backend := range backends {
				if imported == backend {
					t.Errorf("%s imports %s", p.ImportPath, imported)
				}
			}
		}
	}
}

func layerOf(t *testing.T, path string) int {
	t.Helper()
	name, _, _ := strings.Cut(strings.TrimPrefix(path, module+"/internal/"), "/")
	layer, ok := layers[name]
	if !ok {
		t.Fatalf("%s is in no layer", path)
	}
	return layer
}

func packages(t *testing.T) []goPackage {
	t.Helper()
	out, err := exec.Command("go", "list", "-json=ImportPath,Imports", "./...").Output()
	if err != nil {
		t.Fatal(err)
	}
	var found []goPackage
	for dec := json.NewDecoder(strings.NewReader(string(out))); ; {
		var p goPackage
		if err := dec.Decode(&p); errors.Is(err, io.EOF) {
			return found
		} else if err != nil {
			t.Fatal(err)
		}
		found = append(found, p)
	}
}
