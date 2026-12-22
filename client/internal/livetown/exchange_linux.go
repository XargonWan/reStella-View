package livetown

import (
	"errors"

	"golang.org/x/sys/unix"
)

// exchange swaps the two folders in one step (renameat2 RENAME_EXCHANGE), so there is no instant without a broadcast.
// Kernels or file systems without it fall back to two renames.
func exchange(staging, dir string) error {
	err := unix.Renameat2(unix.AT_FDCWD, staging, unix.AT_FDCWD, dir, unix.RENAME_EXCHANGE)
	if err == nil {
		return nil
	}
	if errors.Is(err, unix.ENOENT) || errors.Is(err, unix.EINVAL) || errors.Is(err, unix.ENOSYS) {
		return renameSwap(staging, dir)
	}
	return err
}
