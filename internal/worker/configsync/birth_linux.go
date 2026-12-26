package configsync

import "golang.org/x/sys/unix"

// bornOf is when the object held open as fd was made, as the file system
// says (the birth time, statx; bornText): "" where it says none (ext4 with
// inodes of 128 bytes, XFS of version 4, among others).
func bornOf(fd int, _ *unix.Stat_t) string {
	var st unix.Statx_t
	if err := unix.Statx(fd, "", unix.AT_EMPTY_PATH, unix.STATX_BTIME, &st); err != nil || st.Mask&unix.STATX_BTIME == 0 {
		return ""
	}
	return bornText(st.Btime.Sec, int64(st.Btime.Nsec))
}
