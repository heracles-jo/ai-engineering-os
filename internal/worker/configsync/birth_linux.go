package configsync

import (
	"errors"

	"golang.org/x/sys/unix"
)

// bornOf is when the object held open as fd was made or, with a name, the
// object of that name in the directory fd, not followed: as the file
// system says (the birth time, statx; bornText). "" where it says none
// (ext4 with inodes of 128 bytes, XFS of version 4, among others), or
// the kernel does not have the question (ENOSYS, before 4.11). Any other
// error is no answer: it says nothing of the file system (Codex R13-M2).
func bornOf(fd int, name string, _ *unix.Stat_t) (string, error) {
	var st unix.Statx_t
	err := unix.Statx(fd, name, unix.AT_EMPTY_PATH|unix.AT_SYMLINK_NOFOLLOW, unix.STATX_BTIME, &st)
	switch {
	case errors.Is(err, unix.ENOSYS):
		return "", nil
	case err != nil:
		return "", err
	case st.Mask&unix.STATX_BTIME == 0:
		return "", nil
	}
	return bornText(st.Btime.Sec, int64(st.Btime.Nsec)), nil
}
