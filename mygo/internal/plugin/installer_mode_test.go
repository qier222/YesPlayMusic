//go:build !windows

package plugin

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestAZipKeepsItsProgramsRunnable(t *testing.T) {
	e := newInstallEnv(t)
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	add := func(name, body string, mode os.FileMode) {
		h := &zip.FileHeader{Name: name, Method: zip.Store}
		h.SetMode(mode)
		w, err := z.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(body))
	}
	add("plugin.json", `{"id":"tool","name":"Tool","version":"1.0.0","permissions":{"process":["bin/tool"]}}`, 0o644)
	add("index.js", "export async function search(){}", 0o644)
	add("bin/tool", "#!/bin/sh\necho hi\n", 0o755)
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	zipFile := filepath.Join(e.tmp, "tool.zip")
	if err := os.WriteFile(zipFile, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	pkg, err := e.in.FromZip(zipFile)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := e.in.Install(pkg, "")
	if err != nil {
		t.Fatal(err)
	}
	if st, err := os.Stat(filepath.Join(dir, "bin", "tool")); err != nil || st.Mode().Perm()&0o111 == 0 {
		t.Errorf("bin/tool lost its executable bit: %v %v", st.Mode(), err)
	}
	if st, _ := os.Stat(filepath.Join(dir, "index.js")); st.Mode().Perm()&0o111 != 0 {
		t.Errorf("index.js was made runnable: %v", st.Mode())
	}
}
