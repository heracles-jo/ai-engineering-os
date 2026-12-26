package configsync

import "golang.org/x/sys/unix"

// bornNamed is bornOf of what stands at p, a link itself, not opened.
func bornNamed(p string) (string, error) {
	var st unix.Stat_t
	if err := unix.Lstat(p, &st); err != nil {
		return "", err
	}
	return bornOf(-1, "", &st), nil
}
