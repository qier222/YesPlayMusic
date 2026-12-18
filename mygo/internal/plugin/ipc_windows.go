package plugin

import (
	"io"
	"os"
)

func dialIPC(name string, _ func(string) string) (io.ReadWriteCloser, error) {
	return os.OpenFile(`\\.\pipe\`+name, os.O_RDWR, 0)
}
