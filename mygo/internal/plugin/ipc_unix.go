//go:build !windows

package plugin

import (
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"time"
)

func dialIPC(name string, getenv func(string) string) (io.ReadWriteCloser, error) {
	last := errors.New("not found: " + name)
	for _, d := range IPCDirs(getenv) {
		p := filepath.Join(d, name)
		if st, err := os.Stat(p); err != nil || st.Mode()&os.ModeSocket == 0 {
			continue
		}
		c, err := net.DialTimeout("unix", p, 3*time.Second)
		if err == nil {
			return c, nil
		}
		last = err
	}
	return nil, last
}
