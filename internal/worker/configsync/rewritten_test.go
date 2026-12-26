//go:build darwin || linux

package configsync

import (
	"os"
	"testing"
	"time"
)

// Codex round 9, R9-M3 ("repeat"): a look finds half a file. Eight
// seconds later its writer writes the whole of it, then the same half
// again, and sets the modification time back to what it was. Its size,
// its modification time and its content are what the look read: only the
// inode change time, which no program sets, says that the file was
// written. Content found again in a file written in between did not stay:
// its age begins again at the look that finds it so, whether a look was
// made right after the writing or not. (Before, the age went on as for a
// change of the file's mode, and the half was published four seconds
// after it was written.)
func TestAFileWrittenAgainWithItsTimeSetBackDidNotStay(t *testing.T) {
	for _, between := range []bool{true, false} {
		name := "a look right after the writing"
		if !between {
			name = "no look until the quiet time is over"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			now := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)
			e.syncer.now = func() time.Time { return now }
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
			e.looks(2)
			e.syncer.confirmAge, e.syncer.unsureAge = 12*time.Second, 12*time.Second
			p := e.path("personal/notes.md")
			writtenAgain(t, p, "half\n", stampAt(t, p))
			first, err := os.Lstat(p)
			if err != nil {
				t.Fatal(err)
			}
			e.mustOnce() // 0 s: the half is found
			now = now.Add(8 * time.Second)
			// Written until the inode change time is another: a coarse
			// clock may give the writing the time the look read.
			again := first
			for i := 0; inode(again) == inode(first); i++ {
				if i == 1_000_000 {
					t.Fatal("the inode change time did not change")
				}
				for _, content := range []string{"done\n", "half\n"} {
					if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				if err := os.Chtimes(p, first.ModTime(), first.ModTime()); err != nil {
					t.Fatal(err)
				}
				if again, err = os.Lstat(p); err != nil {
					t.Fatal(err)
				}
			}
			if !again.ModTime().Equal(first.ModTime()) || again.Size() != first.Size() || fileID(again) != fileID(first) {
				t.Fatalf("the file is not as the look read it but for its inode change time: %v %d, was %v %d", again.ModTime(), again.Size(), first.ModTime(), first.Size())
			}
			if between {
				e.mustOnce() // 8 s
			}
			now = now.Add(4 * time.Second)
			e.mustOnce() // 12 s
			if n := len(e.plane.published); n != 0 {
				t.Fatalf("%d publications four seconds after the file was written again: %q", n, e.plane.sentFiles(t, 0)["notes.md"])
			}
			// When it does stay, it goes.
			now = now.Add(12 * time.Second)
			e.mustOnce() // 24 s
			if n := len(e.plane.published); n != 1 || e.plane.sentFiles(t, 0)["notes.md"] != "half\n" {
				t.Fatalf("%d publications of what stayed", n)
			}
		})
	}
}
