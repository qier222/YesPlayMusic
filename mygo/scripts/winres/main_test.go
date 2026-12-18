package main

import (
	"bytes"
	"debug/pe"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

const appIcon = "../../packaging/windows/app_icon.ico"

// The resources are read back from linked exes of both architectures, as
// Windows reads them: the icon's images are the Flutter version's, unchanged.
func TestLinkedResources(t *testing.T) {
	ico, err := os.ReadFile(appIcon)
	if err != nil {
		t.Fatal(err)
	}
	for _, arch := range []string{"amd64", "arm64"} {
		t.Run(arch, func(t *testing.T) {
			dir := t.TempDir()
			write := func(name, text string) {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			write("go.mod", "module x\n")
			write("main.go", "package main\n\nfunc main() {}\n")
			if err := run(appIcon, "3.1.1", arch, filepath.Join(dir, "rsrc_windows_"+arch+".syso")); err != nil {
				t.Fatal(err)
			}
			build := exec.Command("go", "build", "-o", "x.exe", ".")
			build.Dir = dir
			build.Env = append(os.Environ(), "GOOS=windows", "GOARCH="+arch, "CGO_ENABLED=0", "GOWORK=off", "GOFLAGS=")
			if out, err := build.CombinedOutput(); err != nil {
				t.Fatalf("%v: %s", err, out)
			}
			got := readResources(t, filepath.Join(dir, "x.exe"))

			group := got[[2]uint32{typeGroupIcon, 1}]
			count := int(le.Uint16(ico[4:]))
			if len(group) != 6+14*count {
				t.Fatalf("the group has %d bytes for %d images", len(group), count)
			}
			for i := range count {
				entry := ico[6+16*i:]
				size, at := le.Uint32(entry[8:]), le.Uint32(entry[12:])
				id := le.Uint16(group[6+14*i+12:])
				if !bytes.Equal(got[[2]uint32{typeIcon, uint32(id)}], ico[at:at+size]) {
					t.Errorf("image %d isn't the one of the .ico", i)
				}
			}
			version := got[[2]uint32{typeVersion, 1}]
			for _, s := range []string{"ProductName", "YesPlayMusic", "0xTangerine", "3.1.1"} {
				if !bytes.Contains(version, wide(s)) {
					t.Errorf("the version information lacks %q", s)
				}
			}
			if ms, ls := le.Uint32(version[48:]), le.Uint32(version[52:]); ms != 3<<16|1 || ls != 1<<16 {
				t.Errorf("the file version is %x %x", ms, ls)
			}
		})
	}
}

func TestRefusesWhatItCantUse(t *testing.T) {
	for _, ico := range []string{"", "\x00\x00\x01\x00\x00\x00", "\x00\x00\x01\x00\x01\x00short", "\x89PNG\r\n\x1a\n"} {
		if _, err := iconResources([]byte(ico)); err == nil {
			t.Errorf("took %q as an icon", ico)
		}
	}
	for _, version := range []string{"", "3.x", "1.2.3.4.5", "70000", "3.2.0+", "3.2.0+x"} {
		if _, err := versionResource(version); err == nil {
			t.Errorf("took %q as a version", version)
		}
	}
	if _, err := versionResource("3.2.0+30200"); err != nil {
		t.Errorf("refused a version with its build: %v", err)
	}
	if _, err := coff(nil, "386"); err == nil {
		t.Error("took 386")
	}
}

// readResources are the resources of an exe by type and id.
func readResources(t *testing.T, path string) map[[2]uint32][]byte {
	t.Helper()
	f, err := pe.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	s := f.Section(".rsrc")
	if s == nil {
		t.Fatal("no .rsrc section")
	}
	b, err := s.Data()
	if err != nil {
		t.Fatal(err)
	}
	found := map[[2]uint32][]byte{}
	var walk func(at uint32, path []uint32)
	walk = func(at uint32, path []uint32) {
		n := uint32(le.Uint16(b[at+12:])) + uint32(le.Uint16(b[at+14:]))
		for i := range n {
			entry := b[at+16+8*i:]
			next := append(path[:len(path):len(path)], le.Uint32(entry))
			to := le.Uint32(entry[4:])
			if to&0x80000000 != 0 {
				walk(to&^0x80000000, next)
				continue
			}
			from := le.Uint32(b[to:]) - s.VirtualAddress
			found[[2]uint32{next[0], next[1]}] = b[from : from+le.Uint32(b[to+4:])]
		}
	}
	walk(0, nil)
	return found
}
