//go:build darwin || linux

package configsync

import (
	"errors"
	"os"
	"runtime"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// putBack writes content into the file at p, in place, and sets its
// modification time to what at says: nothing but the inode change time
// says that it was written. On Linux the clock of a file goes in ticks of some
// milliseconds, and of two writes within one nothing tells (ADR-037 C, what
// remains): it goes on until the time is another.
func putBack(t *testing.T, p, content string, at os.FileInfo) {
	t.Helper()
	was, none := os.Stat(p)
	for range 1000 {
		writeInPlace(t, p, content)
		if err := os.Chtimes(p, at.ModTime(), at.ModTime()); err != nil {
			t.Fatal(err)
		}
		now, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if none != nil || !touched(now).Equal(touched(was)) {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("the clock of %s stands still", p)
}

// Codex R9-M3 in round 11 ("gap", "look"): a glance reads half a draft;
// the draft is finished, moved into place, opened again and written to
// the same half, its modification time set back each time. What the
// glances and the look read in the file is the same content, and the
// Worker took the file for one that had arrived whole: the half was
// published two seconds after it was found. No content a file holds goes
// out before the Worker has read it there for the whole quiet time of a
// file being written, however the file came to its path.
func TestR11HalfADraftIsNotPublishedAfterItsMove(t *testing.T) {
	t.Parallel()
	for _, looked := range []bool{false, true} {
		name := "the finished draft is seen by nothing"
		if looked {
			name = "a look sees the finished draft"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			q := newQuietEnv(t)
			draft, notes := q.path("personal/draft.md"), q.path("personal/notes.md")
			writeInPlace(t, draft, "half")
			at, err := os.Stat(draft)
			if err != nil {
				t.Fatal(err)
			}
			q.glance()
			putBack(t, draft, "done", at)
			if looked {
				q.mustOnce()
			}
			if err := os.Rename(draft, notes); err != nil {
				t.Fatal(err)
			}
			putBack(t, notes, "half", at)
			q.after(time.Second) // the half is found at its path
			for i := range 11 {
				q.after(time.Second)
				for n := range q.plane.published {
					if q.plane.sentFiles(t, n)["notes.md"] == "half" {
						t.Fatalf("the half was published %d s after it was found", i+1)
					}
				}
			}
		})
	}
}

// Codex R11-M1: a file that was saved whole is published in its time
// though a program changes its mode, or an extended attribute of it, every
// few seconds: that writes nothing into it, and the Worker reads the same
// content in it after each. (The age began again at every change of the
// inode change time: nothing was published for as long as the program went
// on.) A program that sets the modification time again and again holds the
// file back as before: that rule stays as it was approved.
func TestR11AttributesDoNotHoldASavedFileBack(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"mode", "attribute", "mode once, late"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			q := newQuietEnv(t)
			notes := q.path("personal/notes.md")
			saveByRename(t, notes, "saved whole\n")
			q.after(time.Second)
			since := 0 * time.Second
			for i := 0; len(q.plane.published) == 0; i++ {
				if since > defaultTiming.unsure+2*time.Second {
					t.Fatalf("not published %v after it was found", since)
				}
				switch {
				case how == "mode" && i%2 == 0, how == "mode once, late" && i == 4:
					if err := os.Chmod(notes, os.FileMode(0o600+(i%4)*0o022)); err != nil {
						t.Fatal(err)
					}
				case how == "attribute" && i%2 == 0:
					name := "user.aeos"
					if runtime.GOOS == "darwin" {
						name = "com.apple.TextEncoding"
					}
					if err := unix.Setxattr(notes, name, []byte{byte('a' + i)}, 0); errors.Is(err, unix.ENOTSUP) {
						t.Skip("the file system keeps no extended attributes")
					} else if err != nil {
						t.Fatal(err)
					}
				}
				q.after(2 * time.Second)
				since += 2 * time.Second
			}
			q.wantSent("notes.md", "saved whole\n")
			if since < defaultTiming.unsure {
				t.Errorf("published %v after it was found: before its time", since)
			}
		})
	}
}

// However a file comes to its path, it goes after the unsure time and not
// before: moved from another path of the scope, or from a draft the
// glances saw there. (Until 2026-12-27 these two went after the quiet
// time.) The path it left goes with it, in one revision.
func TestR11AFileMovedToItsPathWaitsAsAnyOther(t *testing.T) {
	t.Parallel()
	for _, draft := range []bool{false, true} {
		t.Run(map[bool]string{false: "a file of the scope", true: "a draft"}[draft], func(t *testing.T) {
			t.Parallel()
			q := newQuietEnv(t)
			from, to, holds := "notes.md", "moved.md", "v1\n"
			if draft {
				from, to, holds = "draft.md", "notes.md", "v2\n"
				writeInPlace(t, q.path("personal/draft.md"), holds)
				q.glance()
			}
			if err := os.Rename(q.path("personal/"+from), q.path("personal/"+to)); err != nil {
				t.Fatal(err)
			}
			q.after(time.Second)
			q.after(defaultTiming.unsure - time.Second)
			if n := len(q.plane.published); n != 0 {
				t.Fatalf("published %v before the unsure time was over", q.plane.sentFiles(t, 0))
			}
			q.after(time.Second)
			if len(q.plane.published) != 1 {
				t.Fatalf("%d publications after the unsure time", len(q.plane.published))
			}
			if got := q.plane.sentFiles(t, 0); got[to] != holds || got[from] != "" {
				t.Fatalf("published %v", got)
			}
		})
	}
}

// Codex R9-M3 ("repeat"): a look finds half a file; its writer writes the
// whole of it and then the same half again, and sets the modification time
// back each time. Where a glance or a look reads the file while it holds
// the whole, the half did not stay, and waits its whole time anew. Where
// none does, the Worker read the same half every time: this is what the
// quiet time does not see (ADR-037 C, what remains), and the last case
// says so.
func TestR11AHalfThatWasReadAsSomethingElseDidNotStay(t *testing.T) {
	t.Parallel()
	for _, seen := range []string{"by a glance", "by a look", "by nothing"} {
		t.Run(seen, func(t *testing.T) {
			t.Parallel()
			q := newQuietEnv(t)
			notes := q.path("personal/notes.md")
			writeInPlace(t, notes, "half\n")
			at, err := os.Stat(notes)
			if err != nil {
				t.Fatal(err)
			}
			q.after(time.Second) // 0 s: the half is found
			q.after(8 * time.Second)
			putBack(t, notes, "done\n", at)
			switch seen {
			case "by a glance":
				q.glance()
			case "by a look":
				q.mustOnce()
			}
			putBack(t, notes, "half\n", at)
			q.after(4 * time.Second) // 12 s
			if n := len(q.plane.published); (n != 0) != (seen == "by nothing") {
				t.Fatalf("%d publications four seconds after the file was written again", n)
			}
			if seen != "by nothing" {
				q.after(defaultTiming.unsure)
				q.wantSent("notes.md", "half\n")
			}
		})
	}
}

// While no Worker runs its glances nothing reads a file that changes. An
// age kept over that time (Memory) is dropped for a file that is not
// exactly as the look that found it left it, its inode change time
// included; one that is keeps it.
func TestR11AnAgeIsNotKeptOverATimeNobodyWatched(t *testing.T) {
	t.Parallel()
	for _, touched := range []bool{false, true} {
		t.Run(map[bool]string{false: "as it was", true: "written again, its time set back"}[touched], func(t *testing.T) {
			t.Parallel()
			q := newQuietEnv(t)
			notes := q.path("personal/notes.md")
			writeInPlace(t, notes, "half\n")
			at, err := os.Stat(notes)
			if err != nil {
				t.Fatal(err)
			}
			q.after(time.Second)
			if touched {
				putBack(t, notes, "done\n", at)
				putBack(t, notes, "half\n", at)
			}
			q.was = q.syncer.glance()
			q.syncer.unwatched(q.was)
			if _, kept := q.syncer.ages[q.personal.ID]["notes.md"]; kept == touched {
				t.Errorf("the age is kept: %v", kept)
			}
		})
	}
}
