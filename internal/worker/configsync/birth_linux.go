package configsync

import (
	"time"

	"golang.org/x/sys/unix"
)

// bornOf is when the object held open as fd was made, as the file system
// says (the birth time, statx): false where it says none (ext4 with
// inodes of 128 bytes, XFS of version 4, among others).
func bornOf(fd int, _ *unix.Stat_t) (time.Time, bool) {
	return bornBy(fd, "", unix.AT_EMPTY_PATH)
}

// bornAt is bornOf of what is at the path p, not following a link.
func bornAt(p string) (time.Time, bool) {
	return bornBy(unix.AT_FDCWD, p, unix.AT_SYMLINK_NOFOLLOW)
}

func bornBy(fd int, p string, flags int) (time.Time, bool) {
	var st unix.Statx_t
	if err := unix.Statx(fd, p, flags, unix.STATX_BTIME, &st); err != nil || st.Mask&unix.STATX_BTIME == 0 {
		return time.Time{}, false
	}
	return time.Unix(st.Btime.Sec, int64(st.Btime.Nsec)), true
}
