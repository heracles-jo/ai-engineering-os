package configsync

import (
	"time"

	"golang.org/x/sys/unix"
)

// bornOf is when the object st was read of was made, as the file system
// says (the birth time): false where it says none. fd is not asked here.
func bornOf(_ int, st *unix.Stat_t) (time.Time, bool) {
	if st.Btim.Sec <= 0 {
		return time.Time{}, false
	}
	return time.Unix(st.Btim.Sec, st.Btim.Nsec), true
}

// bornAt is bornOf of what is at the path p, not following a link.
func bornAt(p string) (time.Time, bool) {
	var st unix.Stat_t
	if err := unix.Lstat(p, &st); err != nil {
		return time.Time{}, false
	}
	return bornOf(-1, &st)
}
