//go:build darwin || linux

package configsync

import (
	"os"
	"testing"

	"golang.org/x/sys/unix"
)

// swapHandle puts a pipe, which no system flushes to a disk, in the place of
// every open descriptor of this process that is the object at name, and says
// how many there were. The handle the Worker holds is then one whose flush
// fails: closing it, and opening the object by its name, are as ever.
func swapHandle(t *testing.T, name string) (n int) {
	t.Helper()
	var want, st unix.Stat_t
	if err := unix.Stat(name, &want); err != nil {
		t.Fatal(err)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	for fd := range 4096 {
		if unix.Fstat(fd, &st) == nil && st.Dev == want.Dev && st.Ino == want.Ino {
			if err := unix.Dup2(int(w.Fd()), fd); err != nil {
				t.Fatal(err)
			}
			n++
		}
	}
	return n
}

// The two flushes of a scope, seen by what they do and not by the seam around
// them: a revision with a file that cannot be made durable, or with names that
// cannot, is not applied. It is undone, the record is still that of the
// revision before, and the next look applies it. No other test of the package
// can tell whether the drive was asked at all: none stops the machine.
func TestD31WhatCannotBeMadeDurableIsNotApplied(t *testing.T) {
	t.Parallel()
	one, two := map[string]string{"d/a.md": "one\n", "z.md": "one\n"}, map[string]string{"d/a.md": "two\n", "z.md": "two\n"}
	for _, c := range []struct{ name, step, path, of string }{
		// The first file is written, and still open, when the second is begun.
		{"a file of the revision", "stage", "z.md", tmpDir + "/0"},
		{"a directory of the scope", "flushdir", "d", "d"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			unsyncedDirs.Delete(e.path("personal"))
			first := e.plane.publish(e.personal, one)
			e.mustOnce()
			e.plane.publish(e.personal, two)
			swapped := 0
			e.syncer.fault = func(step, p string) error {
				if swapped == 0 && step == c.step && p == c.path {
					swapped = swapHandle(t, e.path("personal/"+c.of))
				}
				return nil
			}
			e.mustOnce() // what could not be applied is in the report
			if swapped != 1 {
				t.Fatalf("%d handles of %s were replaced, want the one of the Worker", swapped, c.of)
			}
			for p, content := range one {
				e.holds("personal/"+p, content)
			}
			if got := e.onDisk(e.personal).GitCommit; got != first.GitCommit {
				t.Errorf("the record names %q as applied", got)
			}
			e.mustOnce()
			for p, content := range two {
				e.holds("personal/"+p, content)
			}
		})
	}
}
