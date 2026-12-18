package cache

import (
	"errors"

	"golang.org/x/sys/windows"
)

// clone has no way on NTFS: the file is copied.
func clone(from, to string) error { return errors.ErrUnsupported }

func diskFull(err error) bool {
	return errors.Is(err, windows.ERROR_DISK_FULL) || errors.Is(err, windows.ERROR_HANDLE_DISK_FULL)
}
