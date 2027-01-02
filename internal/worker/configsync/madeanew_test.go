//go:build darwin || linux

package configsync

import (
	"context"
	"os"
	"strings"
	"testing"
)

// A directory of a scope that was removed and made again may have the
// identity (device and number) of the one removed: ext4 gives the number
// of a removed directory to the next one made when nothing else was made
// in between, APFS never does. Nothing the Worker concludes of such a
// directory rests on that identity alone:
//
//   - the owner's directory is known by the mark the Worker wrote in it
//     (.aeos-dir), which a directory made anew does not hold: the record
//     is rebound, nothing that is absent there is published as removed,
//     the revision's files are placed again, and a path that waits keeps
//     its mark (ADR-016, decision 11; binding invariant 3);
//   - the commands act on a path that waits only where the file holds
//     what the Worker's last look found (the owner's directory: only
//     after that look, by the mark of the directory).
//
// These tests hold whichever identity the file system gives, and say which
// it gave: on Linux, run by themselves, it is the same one.

func TestADirectoryMadeAnewIsANewOneWhateverItsIdentity(t *testing.T) {
	t.Parallel()
	e := r5Both(t)
	e.uncertainAt(e.personal, "a.md", "mine\n")
	before := e.onDisk(e.personal)
	was, old := before.Dir, e.selfOf("personal")
	if before.Uncertain["a.md"].In != old {
		t.Fatalf("the setup: the mark names %q, the directory is %q", before.Uncertain["a.md"].In, old)
	}
	if err := os.RemoveAll(e.path("personal")); err != nil {
		t.Fatal(err)
	}
	// The user makes it again before the Worker looks, with one file of
	// the revision as it was and none of the others.
	e.write("personal/b.md", "b1\n")
	now := e.selfOf("personal")
	t.Logf("the directory made anew has the identity of the one removed: %v", now == old)

	// Before the look, no command acts there: not the directory of the
	// record, whatever its identity.
	for _, mine := range []bool{false, true} {
		if _, err := ResolveIn(context.Background(), e.stateDir, ScopePersonal, "a.md", mine); err != ErrOtherDirectory {
			t.Fatalf("mine %v, before the look: %v; want ErrOtherDirectory", mine, err)
		}
	}
	if _, err := os.Lstat(e.path("personal/a.md")); !os.IsNotExist(err) {
		t.Fatalf("a.md after the commands: %v", err)
	}

	for look := 1; look <= 3; look++ {
		e.mustOnce()
		l := e.onDisk(e.personal)
		if l.Dir == "" || l.Dir == was {
			t.Fatalf("look %d: the record is of the directory %q, as before the directory was made anew (%q)", look, l.Dir, was)
		}
		if mark := strings.TrimSpace(fileHolds(t, e.path("personal/"+markFile))); mark != l.Dir {
			t.Fatalf("look %d: the directory is marked %q, the record is of %q", look, mark, l.Dir)
		}
		// Nothing was sent: a.md, which the directory made anew does not
		// hold, is not published as removed, and nothing else is.
		if n := len(e.plane.published); n != 0 {
			t.Fatalf("look %d: %d publications; the first holds %v", look, n, e.plane.sentFiles(t, 0))
		}
		e.holds("personal/b.md", "b1\n")
		// The path that waits is left as it is found, and its mark says
		// so, in this directory.
		c, waits := l.Uncertain["a.md"]
		if !waits || c.Mine != absent || c.In != now {
			t.Fatalf("look %d: a.md waits %v, holds %q in %q; want it to wait, with no file, in %q", look, waits, c.Mine, c.In, now)
		}
		if _, err := os.Lstat(e.path("personal/a.md")); !os.IsNotExist(err) {
			t.Fatalf("look %d: a.md: %v; a path that waits is not written", look, err)
		}
	}

	// The user ends it: the revision's file is written.
	if _, err := ResolveIn(context.Background(), e.stateDir, ScopePersonal, "a.md", false); err != nil {
		t.Fatal(err)
	}
	e.holds("personal/a.md", "A\n")
	e.mustOnce()
	if n := len(e.plane.published); n != 0 {
		t.Fatalf("%d publications after the path was resolved", n)
	}
}

// The shared directory has no mark of its own: what ties a path that waits
// to its directory is the identity its mark names and, whatever that is,
// what the file held at the Worker's last look. In a directory made anew,
// with the identity of the one removed or another, no command writes or
// ends anything before the Worker looked.
func TestASharedDirectoryMadeAnewIsNotActedOnBeforeALook(t *testing.T) {
	t.Parallel()
	e := r5Both(t)
	e.uncertainAt(e.shared, "a.md", "same\n")
	e.mustOnce()
	old := e.selfOf("shared")
	if c := e.onDisk(e.shared).Uncertain["a.md"]; c.In != old || c.Mine != sha256Hex([]byte("same\n")) {
		t.Fatalf("the setup: the mark says %q in %q, the directory is %q", c.Mine, c.In, old)
	}
	if err := os.RemoveAll(e.path("shared")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(e.path("shared"), 0o755); err != nil {
		t.Fatal(err)
	}
	now := e.selfOf("shared")
	t.Logf("the directory made anew has the identity of the one removed: %v", now == old)

	for _, mine := range []bool{false, true} {
		if _, err := ResolveIn(context.Background(), e.stateDir, ScopeShared, "a.md", mine); err == nil {
			t.Fatalf("mine %v: resolved in a directory made anew, before the Worker looked at it", mine)
		}
		if !e.stillWaits(e.shared, "a.md") {
			t.Fatalf("mine %v: the mark was ended", mine)
		}
		if found, err := os.ReadDir(e.path("shared")); err != nil || len(found) != 0 {
			t.Fatalf("mine %v: the directory holds %d entries after the command (%v)", mine, len(found), err)
		}
	}

	// The look: the shared files that are not there are written again,
	// the path that waits is not, and its mark says what is there now.
	e.mustOnce()
	e.holds("shared/b.md", "b1\n")
	if _, err := os.Lstat(e.path("shared/a.md")); !os.IsNotExist(err) {
		t.Fatalf("a.md: %v; a path that waits is not written", err)
	}
	if c, waits := e.onDisk(e.shared).Uncertain["a.md"]; !waits || c.Mine != absent || c.In != now {
		t.Fatalf("a.md waits %v, holds %q in %q; want it to wait, with no file, in %q", waits, c.Mine, c.In, now)
	}
	if n := len(e.plane.published); n != 0 {
		t.Fatalf("%d publications from the shared directory", n)
	}
	if _, err := ResolveIn(context.Background(), e.stateDir, ScopeShared, "a.md", false); err != nil {
		t.Fatal(err)
	}
	e.holds("shared/a.md", "A\n")
}

// The one case in which the identity decides: the shared directory made
// anew holds, at the path that waits, a file with the very content the
// Worker's last look found there. With another identity the command
// refuses (foundHere). With the identity of the directory removed, the
// identity cannot tell the two apart and only the content does, as where
// a system gives no identity at all: the command does what was asked, on
// a file that holds what the status showed. Either way nothing else in
// the directory changes and nothing is published.
func TestASharedDirectoryMadeAnewWithTheSameFileIsToldApartOnlyByItsIdentity(t *testing.T) {
	t.Parallel()
	for _, mine := range []bool{false, true} {
		e := r5Both(t)
		e.uncertainAt(e.shared, "a.md", "same\n")
		e.mustOnce()
		old := e.selfOf("shared")
		if err := os.RemoveAll(e.path("shared")); err != nil {
			t.Fatal(err)
		}
		e.write("shared/a.md", "same\n")
		same := e.selfOf("shared") == old
		_, err := ResolveIn(context.Background(), e.stateDir, ScopeShared, "a.md", mine)
		t.Logf("mine %v: the directory made anew has the identity of the one removed: %v; the command: %v", mine, same, err)
		want, waits := "same\n", true
		switch {
		case !same && err == nil:
			t.Fatalf("mine %v: resolved in a directory with another identity than the one the mark names", mine)
		case same && err != nil:
			t.Fatalf("mine %v: %v; the file holds what the last look found, in a directory of the identity the mark names", mine, err)
		case same && !mine:
			want, waits = "A\n", false
		case same:
			waits = false
		}
		e.holds("shared/a.md", want)
		if got := e.stillWaits(e.shared, "a.md"); got != waits {
			t.Fatalf("mine %v: a.md waits %v, want %v", mine, got, waits)
		}
		if found, err := os.ReadDir(e.path("shared")); err != nil || len(found) != 1 {
			t.Fatalf("mine %v: the directory holds %d entries after the command (%v), want a.md alone", mine, len(found), err)
		}
		if n := len(e.plane.published); n != 0 {
			t.Fatalf("mine %v: %d publications from the shared directory", mine, n)
		}
	}
}
