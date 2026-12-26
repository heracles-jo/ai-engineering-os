package configsync

import (
	"os"
	"testing"
	"time"
)

// writtenAgain writes content at p over what is there (truncated, then
// written, as os.WriteFile does) until the file's stamp (what a write
// changes of it) is another than was: a file system whose clock is coarse
// may give two writes made at once the same time. No sleep: the stamp is
// checked.
func writtenAgain(t *testing.T, p, content, was string) {
	t.Helper()
	for range 1_000_000 {
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		info, err := os.Lstat(p)
		if err != nil {
			t.Fatal(err)
		}
		if stampOf(info).all != was {
			return
		}
	}
	t.Fatal("the file's stamp did not change")
}

func stampAt(t *testing.T, p string) string {
	t.Helper()
	info, err := os.Lstat(p)
	if err != nil {
		t.Fatal(err)
	}
	return stampOf(info).all
}

// Two looks that find the same content are not two sightings of a file
// that stayed: a writer that saves version after version passes through
// the same content again and again (an empty file, between the truncation
// and the write of each save; the CI runs of 2026-12-24 published one,
// TestWhatDidNotStayIsNotPublished/a_short_interval and
// TestSavesThatGoOnDoNotPutOffLooksForGood/a_file_that_keeps_changing).
// The age of a change begins again when the file was written in between
// (its stamp), whatever it holds; no timing is involved: the clock is the
// test's.
func TestTheSameContentWrittenAgainDidNotStay(t *testing.T) {
	for _, content := range []string{"", "v2\n"} {
		name := "an empty file"
		if content != "" {
			name = "the same content"
		}
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			now := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)
			e.syncer.now = func() time.Time { return now }
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
			e.looks(2)
			e.syncer.confirmAge, e.syncer.unsureAge = 3*time.Second, 3*time.Second
			p := e.path("personal/notes.md")
			// A look finds the content in the middle of one save.
			writtenAgain(t, p, content, stampAt(t, p))
			seen := stampAt(t, p)
			e.mustOnce()
			// The save goes on, others follow, no look sees them, and a
			// look finds the same content again in the middle of another,
			// more than the quiet time later: in a file whose stamp is not
			// the one the first look read (a coarse clock may give two
			// writes the same time: the write is made again until it is
			// not).
			writtenAgain(t, p, "v3, written whole\n", seen)
			writtenAgain(t, p, content, seen)
			now = now.Add(4 * time.Second)
			e.mustOnce()
			for i := range e.plane.published {
				if got, ok := e.plane.sentFiles(t, i)["notes.md"]; ok && got == content {
					t.Fatalf("publication %d has notes.md %q, which was written again between the looks that found it", i, got)
				}
			}
			// When it does stay, it goes.
			now = now.Add(4 * time.Second)
			e.mustOnce()
			if n := len(e.plane.published); n != 1 || e.plane.sentFiles(t, 0)["notes.md"] != content {
				t.Fatalf("%d publications of what stayed", n)
			}
			if e.plane.published[0].commit == "" {
				t.Fatal("no commit was sent")
			}
		})
	}
}

// The same when a glance watched: it saw the file change and read the same
// content in it, and that tells nothing of the time before the glance. A
// writer under one processor shows why: the Worker runs while the writer
// waits between its truncation and its write, so look and glance alike
// read the empty file of one save after another
// (TestWhatDidNotStayIsNotPublished/the_shared_scope_moving_all_the_time
// published it, eighteen times of thirty-two with four copies of the
// tests under GOMAXPROCS=1, while a glance vouched for the age). The age
// begins again at the look that finds the file written again.
func TestTheSameContentAGlanceSawWrittenAgainDidNotStay(t *testing.T) {
	for _, content := range []string{"", "v2\n"} {
		name := "an empty file"
		if content != "" {
			name = "the same content"
		}
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			now := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)
			e.syncer.now = func() time.Time { return now }
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
			e.looks(2)
			e.syncer.confirmAge, e.syncer.unsureAge = 3*time.Second, 3*time.Second
			p := e.path("personal/notes.md")
			writtenAgain(t, p, content, stampAt(t, p))
			seen := stampAt(t, p)
			e.mustOnce()
			// Another save passes through the same content, and a glance
			// reads it there.
			writtenAgain(t, p, "v3, written whole\n", seen)
			writtenAgain(t, p, content, seen)
			e.syncer.sawChange(e.syncer.glance(), "notes.md")
			now = now.Add(4 * time.Second)
			e.mustOnce()
			if n := len(e.plane.published); n != 0 {
				t.Fatalf("%d publications of content a glance read in a file written again: %q", n, e.plane.sentFiles(t, 0)["notes.md"])
			}
			// When it does stay, it goes.
			now = now.Add(4 * time.Second)
			e.mustOnce()
			if n := len(e.plane.published); n != 1 || e.plane.sentFiles(t, 0)["notes.md"] != content {
				t.Fatalf("%d publications of what stayed", n)
			}
		})
	}
}

// A file whose times were set cannot be told from one written again with
// the same content (the size is the same, the modification time is
// another), and one whose mode alone changed cannot be told from one
// written again with its modification time set back
// (TestAFileWrittenAgainWithItsTimeSetBackDidNotStay): the age of either
// begins again at the look that finds it so, which is late and never early
// (ADR-037 C 4 and its addition of 2026-12-26. Until then the age of a
// file whose mode alone changed went on, and this test said so.)
func TestTheAgeOfAFileThatWasOnlyTouched(t *testing.T) {
	for _, how := range []string{"mode", "times"} {
		t.Run(how, func(t *testing.T) {
			e := newEnv(t)
			now := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)
			e.syncer.now = func() time.Time { return now }
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
			e.looks(2)
			e.syncer.confirmAge, e.syncer.unsureAge = 3*time.Second, 3*time.Second
			p := e.path("personal/notes.md")
			writtenAgain(t, p, "v2\n", stampAt(t, p))
			e.mustOnce()
			if how == "mode" {
				if err := os.Chmod(p, 0o600); err != nil {
					t.Fatal(err)
				}
			} else {
				at := time.Now().Add(time.Hour)
				if err := os.Chtimes(p, at, at); err != nil {
					t.Fatal(err)
				}
			}
			e.syncer.sawChange(e.syncer.glance(), "notes.md")
			now = now.Add(4 * time.Second)
			e.mustOnce()
			if n := len(e.plane.published); n != 0 {
				t.Fatalf("%d publications at the look after the quiet time of the first sighting", n)
			}
			now = now.Add(4 * time.Second)
			e.mustOnce()
			if n := len(e.plane.published); n != 1 || e.plane.sentFiles(t, 0)["notes.md"] != "v2\n" {
				t.Fatalf("%d publications in the end", n)
			}
		})
	}
}
