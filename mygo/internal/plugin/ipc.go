package plugin

import (
	"errors"
	"io"
	"os"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
)

var ipcName = regexp.MustCompile(`^[A-Za-z0-9._-]+(/[A-Za-z0-9._-]+)*$`)

// IPCNameValid reports whether name can name a local channel: a socket in a
// temporary folder, or on Windows a named pipe.
func IPCNameValid(name string) bool {
	if !ipcName.MatchString(name) {
		return false
	}
	if slices.ContainsFunc(strings.Split(name, "/"), func(s string) bool { return s == "." || s == ".." }) {
		return false
	}
	return !(runtime.GOOS == "windows" && strings.Contains(name, "/"))
}

// IPCAllowed reports whether the ipc permission lists name.
func IPCAllowed(name string, allowed []string) bool {
	if !IPCNameValid(name) {
		return false
	}
	for _, e := range allowed {
		if globPattern(e).MatchString(name) {
			return true
		}
	}
	return false
}

// IPCDirs are the folders searched for a channel's socket.
func IPCDirs(getenv func(string) string) []string {
	var out []string
	for _, k := range []string{"XDG_RUNTIME_DIR", "TMPDIR", "TMP", "TEMP"} {
		if v := getenv(k); v != "" && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	if !slices.Contains(out, "/tmp") {
		out = append(out, "/tmp")
	}
	return out
}

// ipcConn is a connection to a local channel. Reads and writes each go in
// order.
type ipcConn struct {
	rw           io.ReadWriteCloser
	readMu, wrMu sync.Mutex
	closeOnce    sync.Once
}

var errIPCClosed = errors.New("ipc closed")

func (c *ipcConn) write(b []byte) error {
	c.wrMu.Lock()
	defer c.wrMu.Unlock()
	_, err := c.rw.Write(b)
	return err
}

// read gives the next chunk, or nil at the end.
func (c *ipcConn) read() []byte {
	c.readMu.Lock()
	defer c.readMu.Unlock()
	buf := make([]byte, 64<<10)
	n, err := c.rw.Read(buf)
	if n > 0 {
		return buf[:n]
	}
	_ = err
	return nil
}

func (c *ipcConn) close() { c.closeOnce.Do(func() { _ = c.rw.Close() }) }

func connectIPC(name string) (*ipcConn, error) {
	if !IPCNameValid(name) {
		return nil, errors.New("invalid ipc name: " + name)
	}
	rw, err := dialIPC(name, os.Getenv)
	if err != nil {
		return nil, err
	}
	return &ipcConn{rw: rw}, nil
}
