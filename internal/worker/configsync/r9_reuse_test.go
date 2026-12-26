//go:build darwin || linux

package configsync

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// Codex R9-H3 (TestZZReuse): a directory made anew that the system gives
// the identity of the one before it. An application that did not end was
// made in the directory before; its journal must not be acted on in the
// one made anew, at the top of the scope or at a level of a path.

// bornAt is when what is at p was made, as the system gives it (bornOf),
// "" where it gives none.
func bornAt(t *testing.T, p string) string {
	t.Helper()
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var st unix.Stat_t
	if err := unix.Fstat(int(f.Fd()), &st); err != nil {
		t.Fatal(err)
	}
	return bornOf(int(f.Fd()), &st)
}

// trueID is the identity of what is at p as the system gives it, not as a
// test has it read (identityAs).
func trueID(t *testing.T, p string) string {
	t.Helper()
	info, err := os.Lstat(p)
	if err != nil {
		t.Fatal(err)
	}
	return fileID(info)
}

// readAs has what is at p read under the identity as: the file system
// gave the inode number of an object that was removed to p.
func readAs(t *testing.T, p, as string) {
	t.Helper()
	id := trueID(t, p)
	if id == as {
		return
	}
	if _, taken := identityAs.LoadOrStore(id, as); taken {
		t.Fatalf("the identity %s is read as another already", id)
	}
	// Before the directories of the test go: a number that is free again
	// may be given to a file of another test.
	t.Cleanup(func() { identityAs.Delete(id) })
}

// reuse is one case of a directory made anew under the identity of the
// one a journal was written in.
type reuse struct {
	// kind: "personal" or "shared". level: the directory made anew is
	// the scope's own ("") or the directory "d" of the path.
	kind, level string
	// file: the revision replaces the file (the Worker's B is at the
	// path when it stops), and a file with B's content and identity is
	// in the directory made anew; else the revision removes the file.
	file bool
	// mark: the mark of the directory before is written into the one
	// made anew (the owner's own directory, made anew itself).
	mark bool
	// real: no identity is read as another. The case runs where the
	// file system itself gives the directory made anew the inode number
	// of the one removed (ext4), and is skipped where it does not (APFS).
	real bool
	// old: the directory made anew is given times before the journal's.
	// Where that sets its birth time back (APFS), it says that it is older
	// than the journal.
	old bool
	// alike: it is given the very birth time of the one before.
	alike bool
}

func (c reuse) name() string {
	n := c.kind + ", the scope made anew"
	if c.level != "" {
		n = c.kind + ", a directory above the path made anew"
	}
	if c.file {
		n += ", and the file"
	}
	if c.mark {
		n += ", with the mark copied"
	}
	return n
}

// stoppedThenMadeAnew is the situation: A at the path, followed; a
// revision that removes it (or replaces it with B) is applied and the
// Worker stops before the record is written; then the directory is
// removed with all in it and made again, and read under the identity it
// had. It returns the scope, the other scope, and the path in the scope.
func (c reuse) stoppedThenMadeAnew(t *testing.T) (e *env, sc, other *Scope, at string) {
	t.Helper()
	e = newEnv(t)
	sc, other = e.shared, e.personal
	if c.kind == "personal" {
		sc, other = e.personal, e.shared
	}
	at = path.Join(c.level, "a.md")
	keep := path.Join(c.level, "keep.md")
	e.plane.publish(sc, map[string]string{at: "A\n", keep: "k\n"})
	e.looks(2)
	e.holds(c.kind+"/"+at, "A\n")
	next := map[string]string{keep: "k\n"}
	if c.file {
		next[at] = "B\n"
	}
	e.plane.publish(sc, next)
	if !e.crashAt("record", "") || !e.journalLeft(sc) {
		t.Fatal("the Worker did not stop with a journal: the test does not run what it names")
	}
	dir := e.path(path.Join(c.kind, c.level))
	was, wasBorn := trueID(t, dir), bornAt(t, dir)
	wasFile, mark := "", ""
	if c.file {
		e.holds(c.kind+"/"+at, "B\n")
		wasFile = trueID(t, e.path(c.kind+"/"+at))
	}
	if c.mark {
		mark = fileHolds(t, filepath.Join(dir, markFile))
	}
	// Made before the removal, so that it takes no number that comes
	// free by it.
	holder := t.TempDir()
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	// The removal freed the numbers of the files as well, and the
	// directory made anew can get one of those: such a directory is put
	// away, holding its number, and another is made.
	for try := 0; c.real && trueID(t, dir) != was && try < 16; try++ {
		if err := os.Rename(dir, filepath.Join(holder, strconv.Itoa(try))); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	switch {
	case !c.real:
		readAs(t, dir, was)
	case trueID(t, dir) != was:
		t.Skipf("this file system gave the directory made anew another inode (%s, was %s)", trueID(t, dir), was)
	}
	if c.old {
		before := bornAt(t, dir)
		long := time.Now().Add(-24 * time.Hour)
		if err := os.Chtimes(dir, long, long); err != nil {
			t.Fatal(err)
		}
		if now := bornAt(t, dir); now == before || now == wasBorn {
			t.Skipf("this file system does not let the birth time of a directory be set back (%s, was %s)", now, before)
		}
	}
	if c.alike {
		var sec, nsec int64
		if _, err := fmt.Sscanf(wasBorn, "%d.%09d", &sec, &nsec); err != nil {
			t.Skipf("no birth time to give it (%q)", wasBorn)
		}
		at := time.Unix(sec, nsec)
		if err := os.Chtimes(dir, at, at); err != nil {
			t.Fatal(err)
		}
		if now := bornAt(t, dir); now != wasBorn {
			t.Skipf("this file system does not let the birth time of a directory be set (%s, wanted %s)", now, wasBorn)
		}
	}
	if c.mark {
		if err := os.WriteFile(filepath.Join(dir, markFile), []byte(mark), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if c.file {
		e.write(c.kind+"/"+at, "B\n")
		readAs(t, e.path(c.kind+"/"+at), wasFile)
	}
	e.restart()
	return e, sc, other, at
}

// The eight combinations of the review (two scopes; the scope's own
// directory or a directory above the path; with and without the file),
// and the owner's own directory with its mark copied into the one made
// anew, which the mark cannot tell. In each: nothing in the directory
// made anew is changed by any look or restart (A is not restored, the
// file there is not replaced), the journal stays, nothing of the scope is
// published, and the other scope is followed and published as ever. The
// next revision of the scope is kept from being applied, as in the
// review, so that what is seen is what the recovery does.
func TestR9AJournalIsNotActedOnInADirectoryMadeAnewUnderTheSameIdentity(t *testing.T) {
	t.Parallel()
	var cases []reuse
	for _, kind := range []string{"personal", "shared"} {
		for _, level := range []string{"", "d"} {
			for _, file := range []bool{false, true} {
				cases = append(cases, reuse{kind: kind, level: level, file: file})
			}
		}
	}
	cases = append(cases, reuse{kind: "personal", mark: true}, reuse{kind: "personal", file: true, mark: true})
	for _, c := range cases {
		t.Run(c.name(), func(t *testing.T) {
			t.Parallel()
			e, sc, other, at := c.stoppedThenMadeAnew(t)
			otherDir := kindDirs[other.Kind]
			e.plane.publish(other, map[string]string{"other.md": "o\n"})
			if sc == e.personal {
				// What the owner's own scope would publish at once.
				e.write("personal/local.md", "l\n")
			}
			was := everything(t, e.path(c.kind))
			e.syncer.fault = func(step, p string) error {
				if step == "commit" && (p == at || p == "keep.md" || p == "d/keep.md") {
					return errors.New("this revision is not applied in this test")
				}
				return nil
			}
			var last error
			for look := range 4 {
				last = e.once()
				if look == 1 {
					fault := e.syncer.fault
					e.restart()
					e.syncer.fault = fault
				}
			}
			if diff := sameEverything(was, everything(t, e.path(c.kind))); diff != "" {
				t.Errorf("the directory made anew was changed: %s", diff)
			}
			if !e.journalLeft(sc) {
				t.Error("the journal of the directory before was ended in the one made anew")
			}
			if last == nil || !strings.Contains(last.Error(), "RECOVERY.md") {
				t.Errorf("the look says %v; want that the recovery waits, and where to read on", last)
			}
			for i, s := range e.plane.published {
				if s.scopeID == sc.ID {
					t.Errorf("publication %d is of the scope whose recovery waits: %v", i, e.plane.sentFiles(t, i))
				}
			}
			// The other scope goes on.
			e.holds(otherDir+"/other.md", "o\n")
			if other == e.personal {
				e.write("personal/mine.md", "m\n")
				e.someLooks(3)
				found := false
				for i, s := range e.plane.published {
					found = found || (s.scopeID == other.ID && e.plane.sentFiles(t, i)["mine.md"] == "m\n")
				}
				if !found {
					t.Error("the owner's own scope did not publish while the shared one waits")
				}
			}
			// What the status says of the scope.
			st := e.asked(sc)
			if st.Waiting == "" || !strings.Contains(st.Waiting, "RECOVERY.md") {
				t.Errorf("the status of the scope does not say that its recovery waits: %+v", st)
			}
			marked := false
			for _, u := range st.Uncertain {
				marked = marked || u.Path == at
			}
			if c.level != "" && !marked {
				t.Errorf("the path is not marked: %v", st.Uncertain)
			}
		})
	}
}

// The same where the file system itself gives the inode number again (no
// identity is read as another here): ext4 does, as the Linux container of
// this repository showed (ADR-037); APFS does not, and the test is
// skipped there. What tells the directory made anew is its birth time,
// which is not the one the journal names.
//
// Not in parallel with the other tests: the number is given again only
// while nothing else is made on the file system between the removal and
// the making.
func TestR9AJournalIsNotActedOnWhereTheFileSystemGivesTheInodeAgain(t *testing.T) {
	for _, c := range []reuse{
		{kind: "shared", real: true},
		{kind: "shared", level: "d", real: true},
		{kind: "shared", level: "d", file: true, real: true},
		{kind: "personal", level: "d", real: true},
	} {
		t.Run(c.name(), func(t *testing.T) {
			e, sc, _, _ := c.stoppedThenMadeAnew(t)
			was := everything(t, e.path(c.kind))
			var last error
			for range 3 {
				last = e.once()
			}
			if diff := sameEverything(was, everything(t, e.path(c.kind))); diff != "" {
				t.Errorf("the directory made anew was changed: %s", diff)
			}
			if !e.journalLeft(sc) || last == nil {
				t.Errorf("the journal of the directory before was ended in the one made anew (journal left %v, the look says %v)", e.journalLeft(sc), last)
			}
		})
	}
}

// The limit of the time of making, pinned: a directory made anew under the
// identity of the one before it AND given the very birth time of that one,
// to the nanosecond, is not told from it, and the journal is acted on in
// it (A is put back). It takes both at once. On APFS a program can set the
// birth time (as here: a time before the birth is given as the
// modification time) and the inode number is not given again, so this runs
// only with the identity read as another; on ext4 the number is given
// again and the birth time cannot be set from outside the kernel, and the
// test is skipped. (ADR-037 states this as measured on these two systems,
// not as a law of all.) In the owner's own directory the mark would still
// tell a scope made anew; it does not tell a level.
func TestR9LimitADirectoryMadeAnewWithTheVeryBirthTimeIsNotTold(t *testing.T) {
	t.Parallel()
	c := reuse{kind: "shared", alike: true}
	e, sc, _, at := c.stoppedThenMadeAnew(t)
	e.syncer.fault = func(step, p string) error {
		if step == "commit" {
			return errors.New("this revision is not applied in this test")
		}
		return nil
	}
	e.someLooks(2)
	if e.journalLeft(sc) || fileHolds(t, e.path("shared/"+at)) != "A\n" {
		t.Fatalf("journal left %v, %s holds %q: the limit this test pins is gone; say so in ADR-037 and remove the test", e.journalLeft(sc), at, fileHolds(t, e.path("shared/"+at)))
	}
}

// without has the file system of the scope's directory give no birth
// times (bornOther), as ext4 with inodes of 128 bytes does.
func (e *env) without(kind string) {
	e.t.Helper()
	name := e.path(kind)
	bornOther.Store(name, func(string) string { return "" })
	e.t.Cleanup(func() { bornOther.Delete(name) })
}

// Where the file system gives no birth time, nothing says that the
// directory a journal names by its identity is not one made anew after
// the Worker stopped. A journal left by a real stop is then not acted on:
// in the shared directory not at all, in either scope not through a
// directory above a path. Nothing is restored and nothing is removed:
// what the Worker took out stays in the staging directory, the path
// under a directory is marked, and the status says that the recovery
// waits, why, and where the way out is written. The other scope goes on,
// and nothing of the waiting one is published.
//
// The way out is the runbook's ("journal이 다른 directory의 것이다" and
// "윗 directory가 바뀌어 기다리는 경로", 고치는 길 (나)): the person looks
// at what is there, then removes journal.json and journal.log and starts
// the Worker. The Worker then keeps the staging directory whole in the
// kept directory, deleting nothing, and follows the scope again.
func TestR9WithNoBirthTimeAJournalLeftByAStopWaitsForAPerson(t *testing.T) {
	t.Parallel()
	for _, c := range []reuse{{kind: "shared"}, {kind: "shared", level: "d"}, {kind: "personal", level: "d"}} {
		t.Run(c.kind+", level "+c.level, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			sc, other := e.shared, e.personal
			if c.kind == "personal" {
				sc, other = e.personal, e.shared
			}
			e.without(c.kind)
			at := path.Join(c.level, "a.md")
			keep := path.Join(c.level, "keep.md")
			e.plane.publish(sc, map[string]string{at: "A\n", keep: "k\n"})
			e.looks(2)
			e.plane.publish(sc, map[string]string{at: "B\n", keep: "k\n"})
			if !e.crashAt("record", "") || !e.journalLeft(sc) {
				t.Fatal("the Worker did not stop with a journal: the test does not run what it names")
			}
			e.restart()
			e.plane.publish(other, map[string]string{"other.md": "o\n"})
			was := everything(t, e.path(c.kind))
			if len(holdsUnder(t, e.path(c.kind+"/"+tmpDir), "A\n")) != 1 || was[filepath.FromSlash(at)] != "B\n" {
				t.Fatalf("the stop did not leave B at the path and A in the staging directory: %v", was)
			}
			var last error
			for look := range 4 {
				last = e.once()
				if look == 1 {
					e.restart()
				}
			}
			if diff := sameEverything(was, everything(t, e.path(c.kind))); diff != "" {
				t.Errorf("a journal left by a stop was acted on with no birth time to go by: %s", diff)
			}
			if !e.journalLeft(sc) || last == nil || !strings.Contains(last.Error(), "RECOVERY.md") || !strings.Contains(last.Error(), "nothing says when") {
				t.Errorf("journal left %v; the look says %v; want that the recovery waits, why, and where to read on", e.journalLeft(sc), last)
			}
			st := e.asked(sc)
			if !strings.Contains(st.Waiting, "RECOVERY.md") || !strings.Contains(st.Waiting, "nothing says when") {
				t.Errorf("the status of the scope: %q; want that the recovery waits, why, and where to read on", st.Waiting)
			}
			e.holds(kindDirs[other.Kind]+"/other.md", "o\n")
			for i, s := range e.plane.published {
				if s.scopeID == sc.ID {
					t.Errorf("publication %d is of the scope whose recovery waits", i)
				}
			}
			// The way out: the person removes the journal, and the Worker
			// is started.
			dir := filepath.Join(e.stateDir, ledgerDir, sc.ID)
			for _, name := range []string{journalFile, logFile} {
				if err := os.Remove(filepath.Join(dir, name)); err != nil {
					t.Fatal(err)
				}
			}
			e.restart()
			e.someLooks(3)
			if e.journalLeft(sc) {
				t.Fatal("a journal is left after the way out")
			}
			if st := e.asked(sc); st.Waiting != "" {
				t.Errorf("the status still says that a recovery waits: %q", st.Waiting)
			}
			if _, err := os.Lstat(e.path(c.kind + "/" + tmpDir)); err == nil {
				t.Error("the staging directory is left after the way out")
			}
			if got := holdsUnder(t, e.path(c.kind+"/"+asideDir), "A\n"); len(got) != 1 {
				t.Errorf("what the Worker had taken out is in %v of the kept directory, want once: nothing is deleted on the way out", got)
			}
			// The scope is followed again.
			e.plane.publish(sc, map[string]string{at: "B\n", keep: "k\n", "next.md": "n\n"})
			e.someLooks(3)
			e.holds(c.kind+"/next.md", "n\n")
			e.holds(c.kind+"/"+at, "B\n")
		})
	}
}

// A run that began the journal itself goes on through its directories by
// their identity where the file system gives no birth time, and nothing
// waits. An ordinary application leaves nothing marked and nothing kept.
// One that fails half way ends in the same run too, and this is what the
// missing times cost: the files the Worker had put stay where they are,
// every path of them marked, for nothing says that a file with the
// identity and the content is not one the user made again (identity and
// content alone take nothing away). Resolved, the paths are followed
// again.
func TestR9WithNoBirthTimeARunUndoesItsOwnApplication(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		e := newEnv(t)
		sc := e.shared
		if kind == "personal" {
			sc = e.personal
		}
		e.plane.scopes = []*Scope{sc}
		e.without(kind)
		e.plane.publish(sc, map[string]string{"d/a.md": "A\n", "d/b.md": "b\n", "top.md": "t\n"})
		e.looks(2)
		e.plane.publish(sc, map[string]string{"d/a.md": "A1\n", "d/b.md": "b\n", "top.md": "t\n"})
		e.someLooks(2)
		e.holds(kind+"/d/a.md", "A1\n")
		if got := e.keptOf(kind); len(got) != 0 || len(e.unsure(sc)) != 0 {
			t.Fatalf("%s: an ordinary application kept %v and marked %v", kind, got, e.unsure(sc))
		}
		e.plane.publish(sc, map[string]string{"d/a.md": "A2\n", "d/b.md": "b2\n", "top.md": "t2\n"})
		failed := false
		e.syncer.fault = func(step, p string) error {
			if step == "record" {
				failed = true
				return errors.New("the disk said no")
			}
			return nil
		}
		_ = e.once()
		e.syncer.fault = nil
		if !failed {
			t.Fatal("the application did not come to its record: the test does not run what it names")
		}
		if e.journalLeft(sc) {
			t.Fatalf("%s: the run did not end its own application", kind)
		}
		e.someLooks(2)
		e.holds(kind+"/d/a.md", "A2\n")
		e.holds(kind+"/top.md", "t2\n")
		if got, st := fmt.Sprint(e.unsure(sc)), e.asked(sc); st.Waiting != "" || got != "[d/a.md d/b.md top.md]" {
			t.Fatalf("%s: waiting %q, marked %s; want the three paths marked and nothing waiting", kind, st.Waiting, got)
		}
		if n := len(e.plane.published); n != 0 {
			t.Errorf("%s: %d publications", kind, n)
		}
		for _, at := range []string{"d/a.md", "d/b.md", "top.md"} {
			if _, err := ResolveIn(context.Background(), e.stateDir, kindDirs[sc.Kind], at, false); err != nil {
				t.Fatalf("%s: config resolve --theirs %s: %v", kind, at, err)
			}
		}
		e.restart()
		e.someLooks(3)
		e.holds(kind+"/d/a.md", "A2\n")
		if got := e.unsure(sc); len(got) != 0 {
			t.Errorf("%s: resolved, still marked %v", kind, got)
		}
	}
}

// The head of a journal is written once: whatever is found out later (a
// volume that has another device number now, too) is told in the log. At
// every step of an application that is undone, and of the recovery after
// a stop, the head is the file it was at the first step.
func TestR9TheHeadOfAJournalIsWrittenOnce(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"d/a.md": "A\n", "b.md": "b\n"})
	e.looks(2)
	e.plane.publish(e.personal, map[string]string{"d/a.md": "A2\n", "e/c.md": "c\n"})
	head := filepath.Join(e.stateDir, ledgerDir, e.personal.ID, journalFile)
	// By the mark of the journal (its "gen"): the files its head was.
	seen := map[string]map[string]bool{}
	steps := 0
	look := func(stop string) func(step, p string) error {
		return func(step, p string) error {
			if info, err := os.Lstat(head); err == nil {
				var j struct {
					Gen string `json:"gen"`
				}
				raw, _ := os.ReadFile(head)
				if err := json.Unmarshal(raw, &j); err != nil || j.Gen == "" {
					t.Errorf("the head at the step %s: %v, %s", step, err, raw)
				}
				born := bornAt(t, head)
				if seen[j.Gen] == nil {
					seen[j.Gen] = map[string]bool{}
				}
				seen[j.Gen][fileID(info)+" "+born] = true
				steps++
			}
			if step == stop {
				panic(crash{})
			}
			return nil
		}
	}
	e.crashWhere(look("record"))
	if !e.journalLeft(e.personal) || steps < 4 {
		t.Fatalf("journal left %v after %d steps: the test does not run what it names", e.journalLeft(e.personal), steps)
	}
	e.syncer.fault = look("")
	e.someLooks(2)
	if len(seen) < 2 {
		t.Fatalf("%d journals were seen; want the one that was stopped and undone, and the one of the application made again", len(seen))
	}
	for gen, files := range seen {
		if len(files) != 1 {
			t.Errorf("the head of the journal %s was %d files over its steps: %v", gen, len(files), files)
		}
	}
}
