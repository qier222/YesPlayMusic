package platform

import (
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"
)

// The log keeps the last run's lines over a megabyte as app.1.log, and a run
// writes at most five.
const (
	LogRotateBytes  = 1 << 20
	LogSessionBytes = 5 << 20
)

var (
	// A link is often signed, or has a name and password before its host.
	linkUser    = regexp.MustCompile(`(?i)\b([a-z][a-z0-9+.-]*://)[^/?#\s"'<>]*@`)
	linkQuery   = regexp.MustCompile(`(?i)\b([a-z][a-z0-9+.-]*://[^?#\s"'<>]*)[?#][^\s"'<>]+`)
	secretLine  = regexp.MustCompile(`(?i)\b((?:set-)?cookie|(?:proxy-)?authorization)(\s*[:=]\s*)[^\n]*`)
	secretParam = regexp.MustCompile(`(?i)\b(\w*(?:token|password|passwd|secret))=[^&\s"']+`)
	secretJSON  = regexp.MustCompile(`(?i)("\w*(?:token|password|passwd|secret)"\s*:\s*)"[^"]*"`)
)

// Redact masks the credentials in a line: cookies, authorizations, tokens
// and passwords, and of a link all but its host and path.
func Redact(s string) string {
	s = linkUser.ReplaceAllString(s, "${1}***@")
	s = linkQuery.ReplaceAllString(s, "${1}?***")
	s = secretLine.ReplaceAllString(s, "${1}${2}***")
	s = secretParam.ReplaceAllString(s, "${1}=***")
	return secretJSON.ReplaceAllString(s, `${1}"***"`)
}

// AppLog is the app's log file, as the log package's output: a line each
// write, with its time, its level and its credentials masked.
type AppLog struct {
	mu      sync.Mutex
	f       *os.File
	path    string
	written int
	capped  bool
}

// OpenLog opens app.log in dir, keeping a big one from before as app.1.log.
func OpenLog(dir string) (*AppLog, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "app.log")
	if st, err := os.Stat(path); err == nil && st.Size() > LogRotateBytes {
		_ = os.Rename(path, filepath.Join(dir, "app.1.log"))
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	return &AppLog{f: f, path: path}, nil
}

// Dir is the folder of the log.
func (l *AppLog) Dir() string { return filepath.Dir(l.path) }

// Write writes p as a line of level I.
func (l *AppLog) Write(p []byte) (int, error) {
	msg := string(p)
	if n := len(msg); n > 0 && msg[n-1] == '\n' {
		msg = msg[:n-1]
	}
	l.Line("I", msg)
	return len(p), nil
}

// Line writes a line of a level, I, W or E.
func (l *AppLog) Line(level, msg string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.f == nil || l.capped {
		return
	}
	now := time.Now().Format("2006-01-02T15:04:05.000000")
	line := now + " " + level + " " + Redact(msg) + "\n"
	if l.written+len(line) > LogSessionBytes {
		l.capped = true
		_, _ = l.f.WriteString(now + " W Log limit reached for this run, nothing more will be recorded\n")
		return
	}
	if _, err := l.f.WriteString(line); err != nil {
		l.capped = true
		return
	}
	l.written += len(line)
}

// Close closes the file.
func (l *AppLog) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.f == nil {
		return nil
	}
	err := l.f.Close()
	l.f = nil
	return err
}
