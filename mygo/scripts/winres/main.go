// Command winres writes the Windows resources of the app, its icon and its
// version information, as an object the Go linker puts in the exe when it is
// in the main package's directory (rsrc_windows_<arch>.syso).
//
// package.sh runs it; the app doesn't import it. It needs only the standard
// library and runs on any system.
//
//	go run ./scripts/winres -ico app.ico -version 3.2.0 -arch arm64 -o rsrc_windows_arm64.syso
package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"
)

const (
	typeIcon      = 3
	typeGroupIcon = 14
	typeVersion   = 16

	english = 0x0409 // the language of the resources, as the Flutter exe's
	unicode = 1200   // the code page of the version strings
)

var le = binary.LittleEndian

// resource is one resource. Those of a build are sorted by kind, then id, as
// Windows looks them up.
type resource struct {
	kind, id uint16
	data     []byte
}

func main() {
	ico := flag.String("ico", "", "the .ico file")
	version := flag.String("version", "", "the version of the app, as 3.2.0 or 3.2.0+30200")
	arch := flag.String("arch", "", "amd64 or arm64")
	out := flag.String("o", "", "the .syso file to write")
	flag.Parse()
	if err := run(*ico, *version, *arch, *out); err != nil {
		fmt.Fprintln(os.Stderr, "winres:", err)
		os.Exit(1)
	}
}

func run(ico, version, arch, out string) error {
	data, err := os.ReadFile(ico)
	if err != nil {
		return err
	}
	icons, err := iconResources(data)
	if err != nil {
		return fmt.Errorf("%s: %w", ico, err)
	}
	info, err := versionResource(version)
	if err != nil {
		return err
	}
	object, err := coff(append(icons, info), arch)
	if err != nil {
		return err
	}
	return os.WriteFile(out, object, 0o644)
}

// iconResources are the images of an .ico file, unchanged, and the group that
// lists them. Explorer shows the group with the lowest id: there is one.
func iconResources(ico []byte) ([]resource, error) {
	bad := errors.New("not an .ico file")
	if len(ico) < 6 || le.Uint16(ico) != 0 || le.Uint16(ico[2:]) != 1 {
		return nil, bad
	}
	count := int(le.Uint16(ico[4:]))
	if count == 0 || len(ico) < 6+16*count {
		return nil, bad
	}
	var list []resource
	group := slices.Clone(ico[:6])
	for i := range count {
		entry := ico[6+16*i:][:16]
		size, at := uint64(le.Uint32(entry[8:])), uint64(le.Uint32(entry[12:]))
		if at+size > uint64(len(ico)) {
			return nil, bad
		}
		id := uint16(i + 1)
		list = append(list, resource{typeIcon, id, ico[at : at+size]})
		// An entry of the group is that of the file, with the id of the
		// image where the file has its offset.
		group = le.AppendUint16(append(group, entry[:12]...), id)
	}
	return append(list, resource{typeGroupIcon, 1, group}), nil
}

// versionResource is what Explorer shows under Properties › Details, and the
// name Task Manager and the taskbar's menu show for the app. A version may end
// in +build, as the Flutter exe's 3.1.1+30101: the texts keep it, and
// WinSparkle compares them with the appcast's sparkle:version.
func versionResource(version string) (resource, error) {
	var v [4]uint16
	numbers, build, hasBuild := strings.Cut(version, "+")
	if _, err := strconv.ParseUint(build, 10, 32); hasBuild && err != nil {
		return resource{}, fmt.Errorf("version %q: build %w", version, err)
	}
	parts := strings.Split(numbers, ".")
	if len(parts) > len(v) {
		return resource{}, fmt.Errorf("version %q: too many parts", version)
	}
	for i, part := range parts {
		n, err := strconv.ParseUint(part, 10, 16)
		if err != nil {
			return resource{}, fmt.Errorf("version %q: %w", version, err)
		}
		v[i] = uint16(n)
	}
	var number []byte
	for _, n := range []uint16{v[1], v[0], v[3], v[2]} {
		number = le.AppendUint16(number, n)
	}
	fixed := make([]byte, 52)
	le.PutUint32(fixed[0:], 0xFEEF04BD) // the signature
	le.PutUint32(fixed[4:], 0x00010000) // the version of the structure
	copy(fixed[8:], number)             // of the file
	copy(fixed[16:], number)            // of the product
	le.PutUint32(fixed[24:], 0x3F)      // which flags mean something; none is set
	le.PutUint32(fixed[32:], 0x00040004)
	le.PutUint32(fixed[36:], 1) // an app

	var table []node
	for _, s := range [][2]string{
		{"CompanyName", "0xTangerine"},
		{"FileDescription", "YesPlayMusic"},
		{"FileVersion", version},
		{"InternalName", "YesPlayMusic"},
		{"LegalCopyright", "Copyright (C) 2026 0xTangerine"},
		{"OriginalFilename", "YesPlayMusic.exe"},
		{"ProductName", "YesPlayMusic"},
		{"ProductVersion", version},
	} {
		value := wide(s[1])
		table = append(table, node{key: s[0], text: true, value: value, length: len(value) / 2})
	}
	translation := le.AppendUint16(le.AppendUint16(nil, english), unicode)
	root := node{key: "VS_VERSION_INFO", value: fixed, length: len(fixed), children: []node{
		{key: "StringFileInfo", text: true, children: []node{
			{key: fmt.Sprintf("%04x%04x", english, unicode), text: true, children: table},
		}},
		{key: "VarFileInfo", text: true, children: []node{
			{key: "Translation", value: translation, length: len(translation)},
		}},
	}}
	return resource{typeVersion, 1, root.encode()}, nil
}

// node is a block of a version resource.
type node struct {
	key      string
	text     bool
	value    []byte
	length   int // of value: characters of text, else bytes
	children []node
}

func (n node) encode() []byte {
	b := align(append(make([]byte, 6), wide(n.key)...), 4)
	b = append(b, n.value...)
	for _, child := range n.children {
		b = append(align(b, 4), child.encode()...)
	}
	le.PutUint16(b[0:], uint16(len(b)))
	le.PutUint16(b[2:], uint16(n.length))
	if n.text {
		le.PutUint16(b[4:], 1)
	}
	return b
}

// wide is s in UTF-16 with the zero that ends it.
func wide(s string) []byte {
	var b []byte
	for _, u := range utf16.Encode([]rune(s + "\x00")) {
		b = le.AppendUint16(b, u)
	}
	return b
}

func align(b []byte, n int) []byte {
	for len(b)%n != 0 {
		b = append(b, 0)
	}
	return b
}

// coff is an object with one section, .rsrc, that holds list.
func coff(list []resource, arch string) ([]byte, error) {
	// The machine, and the relocation that makes an address relative to the
	// image.
	var machine, relative uint16
	switch arch {
	case "amd64":
		machine, relative = 0x8664, 3
	case "arm64":
		machine, relative = 0xAA64, 2
	default:
		return nil, fmt.Errorf("no resources for %q", arch)
	}
	section, addresses := resourceSection(list)

	const header, sectionHeader, relocation = 20, 40, 10
	dataAt := header + sectionHeader
	relocationsAt := dataAt + len(section)
	symbolsAt := relocationsAt + relocation*len(addresses)

	var b bytes.Buffer
	put := func(values ...any) {
		for _, v := range values {
			_ = binary.Write(&b, le, v) // a buffer takes every write
		}
	}
	name := [8]byte{'.', 'r', 's', 'r', 'c'}
	put(machine, uint16(1), uint32(0), uint32(symbolsAt), uint32(1), uint16(0), uint16(0))
	put(name, uint32(0), uint32(0), uint32(len(section)), uint32(dataAt), uint32(relocationsAt), uint32(0),
		uint16(len(addresses)), uint16(0), uint32(0x40000040)) // readable data
	b.Write(section)
	for _, at := range addresses {
		put(at, uint32(0), relative)
	}
	put(name, uint32(0), int16(1), uint16(0), uint8(3), uint8(0)) // the section's symbol
	put(uint32(4))                                                // no long names
	return b.Bytes(), nil
}

// resourceSection is the tree of list by type, id and language, then the
// data. addresses are the offsets of the fields the linker has to turn into
// addresses.
func resourceSection(list []resource) (section []byte, addresses []uint32) {
	list = slices.Clone(list)
	slices.SortFunc(list, func(a, b resource) int {
		if a.kind != b.kind {
			return int(a.kind) - int(b.kind)
		}
		return int(a.id) - int(b.id)
	})
	var kinds [][]resource
	for i, r := range list {
		if i == 0 || r.kind != list[i-1].kind {
			kinds = append(kinds, nil)
		}
		last := len(kinds) - 1
		kinds[last] = append(kinds[last], r)
	}

	const directory, entry, leaf = 16, 8, 16
	const isDirectory = 0x80000000
	idsAt := directory + entry*len(kinds)
	languagesAt := idsAt + directory*len(kinds) + entry*len(list)
	leavesAt := languagesAt + (directory+entry)*len(list)
	dataAt := leavesAt + leaf*len(list)

	var top, ids, languages, leaves, data []byte
	open := func(b []byte, entries int) []byte {
		return le.AppendUint16(append(b, make([]byte, 14)...), uint16(entries))
	}
	add := func(b []byte, id uint16, offset int, flag uint32) []byte {
		return le.AppendUint32(le.AppendUint32(b, uint32(id)), uint32(offset)|flag)
	}
	top = open(top, len(kinds))
	for _, kind := range kinds {
		top = add(top, kind[0].kind, idsAt+len(ids), isDirectory)
		ids = open(ids, len(kind))
		for _, r := range kind {
			ids = add(ids, r.id, languagesAt+len(languages), isDirectory)
			languages = add(open(languages, 1), english, leavesAt+len(leaves), 0)
			addresses = append(addresses, uint32(leavesAt+len(leaves)))
			leaves = le.AppendUint32(leaves, uint32(dataAt+len(data)))
			leaves = le.AppendUint32(leaves, uint32(len(r.data)))
			leaves = append(leaves, make([]byte, 8)...)
			data = align(append(data, r.data...), 8)
		}
	}
	return slices.Concat(top, ids, languages, leaves, data), addresses
}
