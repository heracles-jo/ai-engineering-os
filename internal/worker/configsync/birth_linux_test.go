package configsync

import "golang.org/x/sys/unix"

// bornNamed is bornOf of what stands at p, a link itself, not opened.
func bornNamed(p string) (string, error) {
	var st unix.Statx_t
	if err := unix.Statx(unix.AT_FDCWD, p, unix.AT_SYMLINK_NOFOLLOW, unix.STATX_BTIME, &st); err != nil || st.Mask&unix.STATX_BTIME == 0 {
		return "", err
	}
	return bornText(st.Btime.Sec, int64(st.Btime.Nsec)), nil
}
