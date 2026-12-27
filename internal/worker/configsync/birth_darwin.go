package configsync

import "golang.org/x/sys/unix"

// bornOf is when the object st was read of was made, as the file system
// says (the birth time, bornText); where it is and its name are not asked
// here. The time is given as it is told, zero too: a program that sets a
// file's times to zero sets this one (an archive unpacked with no times),
// and zero is the file's time then. Whether the file system tells times
// at all is asked of files made that instant (tree.probe). It came with
// st: asking does not fail here.
func bornOf(_ int, _ string, st *unix.Stat_t) (string, error) {
	return bornText(st.Btim.Sec, st.Btim.Nsec), nil
}
