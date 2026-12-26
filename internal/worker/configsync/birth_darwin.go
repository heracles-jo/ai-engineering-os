package configsync

import "golang.org/x/sys/unix"

// bornOf is when the object st was read of was made, as the file system
// says (the birth time, bornText): "" where it says none. fd is not asked
// here.
func bornOf(_ int, st *unix.Stat_t) string {
	if st.Btim.Sec <= 0 {
		return ""
	}
	return bornText(st.Btim.Sec, st.Btim.Nsec)
}
