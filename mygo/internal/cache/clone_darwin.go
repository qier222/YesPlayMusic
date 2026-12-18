package cache

import (
	"errors"
	"syscall"

	"golang.org/x/sys/unix"
)

// clone copies a file on the same APFS disk without copying its bytes.
func clone(from, to string) error { return unix.Clonefile(from, to, unix.CLONE_NOFOLLOW) }

func diskFull(err error) bool {
	return errors.Is(err, syscall.ENOSPC) || errors.Is(err, syscall.EDQUOT)
}
