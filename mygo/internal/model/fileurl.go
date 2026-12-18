package model

import (
	"net/url"
	"path/filepath"
	"strings"
)

// FileURL is the file:// URL of a file: file:///C:/… on Windows.
func FileURL(path string) string {
	path = filepath.ToSlash(path)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path // before a drive, which would be the host otherwise
	}
	return (&url.URL{Scheme: "file", Path: path}).String()
}

// FilePath is the file that the path of a file:// URL names.
func FilePath(u *url.URL) string {
	p := u.Path
	if len(p) > 2 && p[0] == '/' && p[2] == ':' {
		p = p[1:] // file:///C:/… on Windows
	}
	return filepath.FromSlash(p)
}
