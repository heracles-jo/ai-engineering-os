//go:build darwin || linux

package configsync

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// joinedEnv is a PC with an edit of notes.md, its first line, that the look at
// the time 0 found; the revisions of the other PC change the last line.
type joinedEnv struct {
	*quietEnv
	notes string
}

func newJoinedEnv(t *testing.T, edit string) *joinedEnv {
	t.Helper()
	q := newQuietEnv(t)
	q.plane.publish(q.personal, map[string]string{"notes.md": joinBase})
	q.after(time.Second)
	h := &joinedEnv{quietEnv: q, notes: q.path("personal/notes.md")}
	writeInPlace(t, h.notes, edit)
	q.after(time.Second)
	return h
}

// revise publishes content of notes.md as the other PC.
func (h *joinedEnv) revise(content string) {
	h.t.Helper()
	h.plane.publish(h.personal, map[string]string{"notes.md": content})
}

// holdsNow wants notes.md to hold content.
func (h *joinedEnv) holdsNow(content string) {
	h.t.Helper()
	if got := fileHolds(h.t, h.notes); got != content {
		h.t.Fatalf("notes.md holds %q, want %q: the test does not run what it names", got, content)
	}
}

// A file saved here waits the unsure time, and a revision that changes other
// lines of it arrives meanwhile. The two are merged, and what was saved goes on
// waiting from where it was: the program that wrote it is no nearer to writing
// again (ADR-037 C 4). Before, the merged file began the time anew, and the
// save needed up to 33 s to the other PC, and more with every further revision.
//
// The time is taken over only where everything says that nobody wrote: the
// file that was taken away is the edit as it was found, when it came out and
// once more when it is deleted, and the merged file is the one the Worker put
// there. In each other cell the wait begins anew.
func TestAMergedFileTakesOverTheAgeOfTheEdit(t *testing.T) {
	t.Parallel()
	merged := theirs(joinEdit, 1)
	// rewrite writes what is there once more, so that only the times differ.
	rewrite := func(t *testing.T, p string) { writeInPlace(t, p, fileHolds(t, p)) }
	for _, c := range []struct {
		how string
		// at is the step of the application at which do is done; "" for
		// before the revision comes, "later" for after the look that merged.
		at   string
		do   func(t *testing.T, h *joinedEnv, old *os.File)
		over bool // the age is taken over
		// back sets the time of the edit back, after do and before the file is
		// read for the last time.
		back bool
	}{
		{"nobody writes", "", func(*testing.T, *joinedEnv, *os.File) {}, true, false},
		{"the mode of the merged file is changed", "later", func(t *testing.T, h *joinedEnv, _ *os.File) {
			if err := os.Chmod(h.notes, 0o600); err != nil {
				t.Error(err)
			}
		}, true, false},
		// What the rule for every file does not see either (ADR-037 C).
		{"the merged file is written again, the same, its time set back", "later", func(t *testing.T, h *joinedEnv, _ *os.File) {
			at, err := os.Stat(h.notes)
			if err != nil {
				t.Error(err)
				return
			}
			putBack(t, h.notes, fileHolds(t, h.notes), at)
		}, true, false},
		{"the edit is written again after it was read for the merge", "merge", func(t *testing.T, h *joinedEnv, _ *os.File) {
			rewrite(t, h.notes)
		}, false, false},
		{"the edit is written again as it came out", "after", func(t *testing.T, _ *joinedEnv, old *os.File) {
			if _, err := old.WriteAt([]byte("o"), 0); err != nil {
				t.Error(err)
			}
		}, false, false},
		{"the edit is written again as it came out, its time set back after", "after", func(t *testing.T, _ *joinedEnv, old *os.File) {
			if _, err := old.WriteAt([]byte("o"), 0); err != nil {
				t.Error(err)
			}
		}, false, true},
		{"the merged file is written again at once", "held", func(t *testing.T, h *joinedEnv, _ *os.File) {
			rewrite(t, h.notes)
		}, false, false},
		{"the merged file is written again after the look", "later", func(t *testing.T, h *joinedEnv, _ *os.File) {
			rewrite(t, h.notes)
		}, false, false},
		{"the file taken out is written again before it is deleted", "unlink", func(t *testing.T, _ *joinedEnv, old *os.File) {
			if _, err := old.WriteAt([]byte("o"), 0); err != nil {
				t.Error(err)
			}
		}, false, false},
		{"the file taken out is gone before it was read again", "record", func(t *testing.T, h *joinedEnv, _ *os.File) {
			staged, err := filepath.Glob(h.path("personal/" + tmpDir + "/*"))
			if err != nil || len(staged) != 1 {
				t.Errorf("the staging directory holds %v (%v), want the file taken out", staged, err)
				return
			}
			if err := os.Remove(staged[0]); err != nil {
				t.Error(err)
			}
		}, false, false},
		{"the file system tells no identity", "", func(_ *testing.T, h *joinedEnv, _ *os.File) {
			ages := h.syncer.ages[h.personal.ID]
			a := ages["notes.md"]
			a.stamp.id = ""
			ages["notes.md"] = a
		}, false, false},
	} {
		t.Run(c.how, func(t *testing.T) {
			t.Parallel()
			h := newJoinedEnv(t, joinEdit)
			old, err := os.OpenFile(h.notes, os.O_WRONLY, 0)
			if err != nil {
				t.Fatal(err)
			}
			defer old.Close()
			found, err := old.Stat()
			if err != nil {
				t.Fatal(err)
			}
			did := false
			do := func() { did = true; c.do(t, h, old) }
			if c.at == "" {
				do()
			}
			h.revise(theirs(joinBase, 1))
			h.syncer.fault = func(step, _ string) error {
				if step == c.at && !did {
					do()
				}
				if step == "record" && c.back {
					staged, err := filepath.Glob(h.path("personal/" + tmpDir + "/*"))
					if err != nil || len(staged) != 1 {
						t.Errorf("the staging directory holds %v (%v), want the file taken out", staged, err)
						return nil
					}
					if err := os.Chtimes(staged[0], found.ModTime(), found.ModTime()); err != nil {
						t.Error(err)
					}
				}
				return nil
			}
			h.after(8 * time.Second) // 8 s: the merge
			h.syncer.fault = nil
			if c.at == "later" {
				do()
			}
			if !did {
				t.Fatalf("no step %q: the test does not run what it names", c.at)
			}
			h.holdsNow(merged)
			h.wantSent("notes.md")
			h.after(4 * time.Second) // 12 s
			if c.over {
				h.wantSent("notes.md", merged)
				return
			}
			h.wantSent("notes.md")
			h.after(12 * time.Second)
			h.wantSent("notes.md", merged)
		})
	}
}

// However many revisions of the file come in, the edit goes out once its time
// is over, in the look that merges the last of them if need be.
func TestAnEditGoesOutHoweverManyRevisionsAreMergedIntoIt(t *testing.T) {
	t.Parallel()
	for name, at := range map[string][]time.Duration{
		"one, as the time is over": {12 * time.Second},
		"one at every look":        {3 * time.Second, 3 * time.Second, 3 * time.Second, 3 * time.Second},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := newJoinedEnv(t, joinEdit)
			for i, d := range at {
				h.wantSent("notes.md")
				h.revise(theirs(joinBase, i))
				h.after(d)
			}
			h.wantSent("notes.md", theirs(joinEdit, len(at)-1))
		})
	}
}

// Both PCs change the file, each its own line, at nearly the same time. Each
// has both changes well within the time one of them would need alone, twice.
func TestTwoPCsThatEditOneFileHaveBothEditsSoon(t *testing.T) {
	t.Parallel()
	for _, apart := range []int{0, 1, 3} {
		t.Run(strconv.Itoa(2*apart)+" s apart", func(t *testing.T) {
			t.Parallel()
			a := newQuietEnv(t)
			a.plane.publish(a.personal, map[string]string{"notes.md": joinBase})
			b := &quietEnv{env: a.peer(), c: a.c}
			b.syncer.now = a.c.now
			b.syncer.confirmAge, b.syncer.unsureAge, b.syncer.groupWait = a.syncer.confirmAge, a.syncer.unsureAge, a.syncer.groupWait
			a.after(time.Second)
			b.after(time.Second)
			writeInPlace(t, a.path("personal/notes.md"), joinEdit)
			both := theirs(joinEdit, 1)
			for look := 0; ; look++ {
				if look == apart {
					writeInPlace(t, b.path("personal/notes.md"), theirs(joinBase, 1))
				}
				// A look of each every two seconds.
				a.after(2 * time.Second)
				b.after(0)
				if fileHolds(t, a.path("personal/notes.md")) == both && fileHolds(t, b.path("personal/notes.md")) == both {
					return
				}
				if since := time.Duration(look-apart+1) * 2 * time.Second; since >= 18*time.Second {
					t.Fatalf("%s after the later save the PCs hold %q and %q", since, fileHolds(t, a.path("personal/notes.md")), fileHolds(t, b.path("personal/notes.md")))
				}
			}
		})
	}
}

// A program writes half of the file and pauses, and the half is merged with a
// revision meanwhile. The rest, written by the file's name, is written into the
// merged file: the half does not go out, and the whole does in its time.
func TestAHalfThatWasMergedIsNotPublishedDuringThePause(t *testing.T) {
	t.Parallel()
	for _, pause := range []time.Duration{5 * time.Second, 11 * time.Second} {
		t.Run(pause.String(), func(t *testing.T) {
			t.Parallel()
			h := newJoinedEnv(t, joinBase+"the first half")
			h.revise("ONE\n" + strings.TrimPrefix(joinBase, "1\n"))
			h.after(3 * time.Second)
			half := "ONE\n" + strings.TrimPrefix(joinBase, "1\n") + "the first half"
			h.holdsNow(half)
			h.after(pause - 3*time.Second)
			appendTo(t, h.notes, ", and the rest\n")
			h.after(12*time.Second - pause) // 12 s after the half was found
			h.wantSent("notes.md")
			h.after(11 * time.Second)
			h.wantSent("notes.md")
			h.after(time.Second)
			h.wantSent("notes.md", half+", and the rest\n")
		})
	}
}

// The same program writes the rest through the file it has open, which the
// merge took away. Until the Worker reads that file for the last time it sees
// it: what was written is kept, and the merged half begins its time anew. (The
// half goes out after that, as it did before.)
func TestWhatIsWrittenIntoTheFileAMergeTakesAwayIsSeen(t *testing.T) {
	t.Parallel()
	h := newJoinedEnv(t, joinBase+"the first half")
	old, err := os.OpenFile(h.notes, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer old.Close()
	h.revise("ONE\n" + strings.TrimPrefix(joinBase, "1\n"))
	wrote := false
	h.syncer.fault = func(step, _ string) error {
		if step == "unlink" && !wrote {
			wrote = true
			if _, err := old.WriteString(", and the rest\n"); err != nil {
				t.Error(err)
			}
		}
		return nil
	}
	h.after(3 * time.Second)
	h.syncer.fault = nil
	h.keeps("personal", "notes.md", joinBase+"the first half, and the rest\n")
	h.after(9 * time.Second) // 12 s
	h.wantSent("notes.md")
	h.after(3 * time.Second) // 12 s after the merge
	h.wantSent("notes.md", "ONE\n"+strings.TrimPrefix(joinBase, "1\n")+"the first half")
}

// The limit: what the program writes into that file after the Worker read it
// for the last time goes with the file, and nobody sees it. The half goes out
// when its own time is over. (It went out before as well, 12 s after the
// merge.)
func TestWhatIsWrittenIntoTheFileAMergeTookAwayIsNotSeen(t *testing.T) {
	t.Parallel()
	h := newJoinedEnv(t, joinBase+"the first half")
	old, err := os.OpenFile(h.notes, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer old.Close()
	h.revise("ONE\n" + strings.TrimPrefix(joinBase, "1\n"))
	h.after(3 * time.Second)
	if _, err := old.WriteString(", and the rest\n"); err != nil {
		t.Fatal(err)
	}
	h.after(9 * time.Second) // 12 s
	h.wantSent("notes.md", "ONE\n"+strings.TrimPrefix(joinBase, "1\n")+"the first half")
}

// What was saved together with the edit goes with it, in one revision.
func TestAMergeDoesNotPartWhatWasSavedTogether(t *testing.T) {
	t.Parallel()
	q := newQuietEnv(t)
	q.plane.publish(q.personal, map[string]string{"notes.md": joinBase})
	q.after(time.Second)
	writeInPlace(t, q.path("personal/notes.md"), joinEdit)
	q.write("personal/new.md", "new\n")
	q.after(time.Second)
	q.plane.publish(q.personal, map[string]string{"notes.md": theirs(joinBase, 1)})
	q.after(8 * time.Second)
	q.after(4 * time.Second)
	q.wantSent("notes.md", theirs(joinEdit, 1))
	q.wantSent("new.md", "new\n")
}

// A merge that ends in a conflict hands no time on: what the user then decides
// for is found by the look after that, and waits its whole time.
func TestAConflictTakesOverNoAge(t *testing.T) {
	t.Parallel()
	h := newJoinedEnv(t, joinEdit)
	h.revise("ONE\n" + strings.TrimPrefix(joinBase, "1\n"))
	h.after(8 * time.Second)
	h.conflicting(h.personal, "notes.md")
	h.after(4 * time.Second)
	h.wantSent("notes.md")
	if err := Resolve(context.Background(), h.stateDir, "notes.md", true); err != nil {
		t.Fatal(err)
	}
	h.after(time.Second)
	h.after(11 * time.Second)
	h.wantSent("notes.md")
	h.after(time.Second)
	h.wantSent("notes.md", joinEdit)
}

// The time of a merged file is handed to the next connection as any other is,
// and is gone with the process as any other is.
func TestTheAgeOfAMergedFileOverAConnectionAndAStart(t *testing.T) {
	t.Parallel()
	if !stampsTell() {
		t.Skip("nothing is kept from one Syncer to the next here")
	}
	for _, started := range []bool{false, true} {
		t.Run(map[bool]string{false: "a connection", true: "a start"}[started], func(t *testing.T) {
			t.Parallel()
			h := newJoinedEnv(t, joinEdit)
			h.revise(theirs(joinBase, 1))
			h.after(8 * time.Second)
			h.holdsNow(theirs(joinEdit, 1))
			over, stop := context.WithCancel(context.Background())
			stop() // Run takes over, gives back, and does nothing between
			mem := NewMemory()
			h.syncer.o.Memory = mem
			h.syncer.Run(over)
			if started {
				mem = NewMemory()
			}
			was := h.syncer
			quiet, unsure, group := was.confirmAge, was.unsureAge, was.groupWait
			h.restart()
			next := h.syncer
			next.o.Memory = mem
			next.Run(over)
			next.confirmAge, next.unsureAge, next.groupWait, next.now = quiet, unsure, group, h.c.now
			h.after(4 * time.Second)
			if started {
				h.wantSent("notes.md")
				h.after(11 * time.Second)
				h.wantSent("notes.md")
				h.after(time.Second)
			}
			h.wantSent("notes.md", theirs(joinEdit, 1))
		})
	}
}
