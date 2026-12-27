package configsync

import (
	"testing"

	"golang.org/x/sys/unix"
)

// An error of the question is no answer: it is not the empty time of a file
// system that has none (Codex R13-M2).
func TestR13AnErrorOfStatxIsNoAnswer(t *testing.T) {
	t.Parallel()
	if born, err := bornOf(-1, "", nil); err != unix.EBADF || born != "" {
		t.Errorf("of no handle: %q, %v; want EBADF", born, err)
	}
	fd, err := unix.Open(t.TempDir(), unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(fd)
	if born, err := bornOf(fd, "missing", nil); err != unix.ENOENT || born != "" {
		t.Errorf("of a name nothing has: %q, %v; want ENOENT", born, err)
	}
}
