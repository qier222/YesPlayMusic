package library

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var (
	spaces       = regexp.MustCompile(`\s+`)
	trackPrefix  = regexp.MustCompile(`^\d{1,3}[\s.\-_]+`)
	discFolder   = regexp.MustCompile(`(?i)^(?:cd|disc|disk)\s*(\d+)$`)
	spacedSlash  = regexp.MustCompile(`\s/(\s)`)
	artistBreaks = strings.NewReplacer(";", "\x00", "、", "\x00")
)

// fold reduces a name to what its IDs compare by.
func fold(s string) string {
	return spaces.ReplaceAllString(strings.TrimSpace(strings.ToLower(s)), " ")
}

// clean drops the NULs and spaces that tags pad their values with.
func clean(s string) string {
	return strings.TrimSpace(strings.ReplaceAll(s, "\x00", ""))
}

// splitArtists splits a tag naming several artists. A slash separates them
// only between spaces, as names such as AC/DC hold one.
func splitArtists(s string) []string {
	s = artistBreaks.Replace(spacedSlash.ReplaceAllString(s, " \x00$1"))
	var out []string
	for part := range strings.SplitSeq(s, "\x00") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

// fromFilename guesses from the name of a file without tags, as
// "01. Artist - Title.mp3".
func fromFilename(path string) (artist, title string) {
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	name = trackPrefix.ReplaceAllString(name, "")
	if a, t, ok := strings.Cut(name, " - "); ok && a != "" {
		return strings.TrimSpace(a), strings.TrimSpace(t)
	}
	return "", strings.TrimSpace(name)
}

// albumLocation returns the folder an album in dir lives in, and the number of
// its disc. Folders such as "CD1" or "Disc 2" belong to their parent.
func albumLocation(dir string) (folder string, disc int) {
	m := discFolder.FindStringSubmatch(filepath.Base(dir))
	if m == nil {
		return dir, 0
	}
	disc, _ = strconv.Atoi(m[1])
	return filepath.Dir(dir), disc
}

// leadingInt reads numbers such as "5/12" and "2013-09-09".
func leadingInt(s string) int {
	s = strings.TrimSpace(s)
	end := strings.IndexFunc(s, func(r rune) bool { return r < '0' || r > '9' })
	if end >= 0 {
		s = s[:end]
	}
	n, _ := strconv.Atoi(s)
	return n
}
