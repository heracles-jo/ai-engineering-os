package configsync

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

// The reproductions of the third review of P1-003J (of b5593be), each by
// its finding and as it was reported, through the Syncer: what the path
// holds, what the record says, what waits for the user, and what was
// published (ADR-037 I1–I5). The same cases run as cells of the matrix in
// review3_test.go.

// stagedHolding returns the entries of the staging directory of the scope
// directory dir that hold content.
func (e *env) stagedHolding(dir, content string) []string {
	e.t.Helper()
	top := e.path(dir + "/" + tmpDir)
	entries, err := os.ReadDir(top)
	if err != nil {
		e.t.Fatal(err)
	}
	var out []string
	for _, entry := range entries {
		p := filepath.Join(top, entry.Name())
		if data, err := os.ReadFile(p); err == nil && string(data) == content {
			out = append(out, p)
		}
	}
	return out
}

// replaceStaged puts a new file holding content at every entry of the
// staging directory of dir that holds was (by a rename over it), and says
// whether there was any.
func (e *env) replaceStaged(dir, was, content string) bool {
	e.t.Helper()
	names := e.stagedHolding(dir, was)
	for _, p := range names {
		tmp := p + ".x"
		if err := os.WriteFile(tmp, []byte(content), 0o644); err != nil {
			e.t.Fatal(err)
		}
		if err := os.Rename(tmp, p); err != nil {
			e.t.Fatal(err)
		}
	}
	return len(names) > 0
}

// someLooks looks n times; a look that refuses a revision is no failure of
// the test.
func (e *env) someLooks(n int) {
	for range n {
		_ = e.once()
	}
}

// neverPublished says that no publication holds content at the path p.
func (e *env) neverPublished(p, content string) {
	e.t.Helper()
	for i := range e.plane.published {
		if got, ok := e.plane.sentFiles(e.t, i)[p]; ok && got == content {
			e.t.Fatalf("publication %d holds %q at %s", i, got, p)
		}
	}
}

// keptOf returns what the kept directory of the scope directory dir holds,
// sorted.
func (e *env) keptOf(dir string) []kept {
	got := keptFiles(e.t, e.path(dir))
	sort.Slice(got, func(i, j int) bool {
		if got[i].path != got[j].path {
			return got[i].path < got[j].path
		}
		return got[i].content < got[j].content
	})
	return got
}

// Codex H1 (a): the file taken out of its path for a removal is gone from
// the staging directory when the Worker stops, right after the move. After
// the start nobody can tell who removed the file: no deletion is recorded,
// and none is published; the path waits for the user.
func TestR3CodexH1ARemovalCutShortIsNoPublishedDeletion(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"b.md": "b1\n"})
	stopped := e.stopAt(func(step, p string) error {
		if step == justMoved && p == "a.md" {
			for _, name := range e.stagedHolding("personal", "A\n") {
				if err := os.Remove(name); err != nil {
					t.Fatal(err)
				}
			}
			panic(crash{})
		}
		return nil
	})
	if !stopped {
		t.Fatal("the application did not stop where the test stops it")
	}
	e.restart()
	// A head that still has the file.
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "b2\n"})
	e.someLooks(4)
	e.holds("personal/a.md", "")
	e.holds("personal/b.md", "b2\n")
	e.nothingPublished()
	e.waits(e.personal, "a.md")
	if l := e.ledger(e.personal); l.Files["a.md"] != sha256Hex([]byte("A\n")) {
		t.Fatalf("the record has %q at a.md: a deletion nobody made", l.Files["a.md"])
	}
}

// Codex H1 (b): a journal an older Worker wrote (version 1), whose staging
// directory is empty and whose file is gone: that Worker removed files in
// place, and so may the user have. No deletion is published.
func TestR3CodexH1AVersionOneJournalWithTheFileGone(t *testing.T) {
	t.Parallel()
	e, _, two := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"b.md": "b1\n"})
	l := e.ledger(e.personal)
	head := fmt.Sprintf(`{"version":1,"fromCommit":%q,"toCommit":%q,"changes":[{"path":"a.md","before":%q,"after":""}]}`,
		l.GitCommit, two.GitCommit, sha256Hex([]byte("A\n")))
	if err := os.WriteFile(filepath.Join(e.stateDir, ledgerDir, e.personal.ID, journalFile), []byte(head), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(e.path("personal/"+tmpDir), 0o755); err != nil {
		t.Fatal(err)
	}
	e.remove("personal/a.md")
	e.restart()
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "b2\n"})
	e.someLooks(4)
	e.holds("personal/a.md", "")
	e.nothingPublished()
	e.waits(e.personal, "a.md")
}

// Codex H2a, Claude R3-M1: a save right before the move (after the Worker
// read what the path held and recorded the move) is the user's latest: it
// ends in place, not only in the kept directory, in a replacement, a
// removal, and the undoing of a replacement after the record failed.
// Made by a rename, it is another object, which nothing tells from one put
// into the staging directory; written in place, it is the object the
// Worker read with other content, which nothing tells from a write through
// its name in the staging directory (Codex R9-H1). Either way it is in
// place, the path is marked, and nothing of it is published (owner
// decision 29, items 1 and 3).
func TestR3CodexH2aASaveRightBeforeTheMoveEndsInPlace(t *testing.T) {
	t.Parallel()
	const save = "the user's save\n"
	for _, c := range []struct {
		name       string
		second     map[string]string
		failRecord bool
		at         int // which move of the path
	}{
		{"a replacement", map[string]string{"a.md": "B\n", "b.md": "b2\n"}, false, 1},
		{"a removal", map[string]string{"b.md": "b2\n"}, false, 1},
		{"the undoing of a replacement", map[string]string{"a.md": "B\n", "b.md": "b2\n"}, true, 2},
	} {
		for _, inPlace := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, in place=%v", c.name, inPlace), func(t *testing.T) {
				t.Parallel()
				e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, c.second)
				moves, failed := 0, false
				e.syncer.fault = func(step, p string) error {
					switch {
					case step == "rename" && p == "a.md":
						if moves++; moves == c.at {
							if inPlace {
								writeInPlace(t, e.path("personal/a.md"), save)
							} else {
								saveByRename(t, e.path("personal/a.md"), save)
							}
						}
					case step == "record" && c.failRecord && !failed:
						failed = true
						return errors.New("the disk said no")
					}
					return nil
				}
				_ = e.once()
				if moves < c.at {
					t.Fatalf("%d moves of the path", moves)
				}
				check := func(when string) {
					t.Helper()
					if got := fileHolds(t, e.path("personal/a.md")); got != save {
						t.Fatalf("%s: a.md holds %q; the save is %v", when, got, e.keptOf("personal"))
					}
					if got := e.keptOf("personal"); len(got) != 0 {
						t.Fatalf("%s: kept %+v", when, got)
					}
					if u := e.unsure(e.personal); fmt.Sprint(u) != "[a.md]" {
						t.Fatalf("%s: marked %v; want a.md: what came out is not proven to be a save", when, u)
					}
				}
				check("after the look")
				e.syncer.fault = nil
				e.someLooks(4)
				check("after four more looks")
				e.neverPublished("a.md", "B\n")
				e.neverPublished("a.md", save)
			})
		}
	}
}

// Codex H2b (a): a save right before the first exchange, another right
// before the exchange that gives the first its place back, and a stop:
// right after that exchange, or before the Worker recorded what came out
// of it. The Worker makes one correction and no more (owner decision 29,
// item 3): after the start the first save stays in place, the second,
// which the correction took out, is kept, and the path is marked. Neither
// is lost, neither is deleted as a file of the Worker's, neither is
// published, and no further move is made at the path.
func TestR3CodexH2bACorrectiveExchangeCutShort(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		// stop is the step of a.md at which the Worker stops, once the
		// second save is made; moves is how many moves it made by then.
		stop  string
		moves int
	}{
		{"before the record of what came out", "journal", 2},
		{"right after the exchange that gives the first save its place", justMoved, 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"a.md": "B\n", "b.md": "b2\n"})
			moves, armed := 0, false
			stopped := e.stopAt(func(step, p string) error {
				if p != "a.md" {
					return nil
				}
				if step == "rename" {
					// Right before each exchange, after the Worker's
					// last look at the path: the first takes the first
					// save out, the second gives it its place back and
					// takes the second save out.
					switch moves++; moves {
					case 1:
						saveByRename(t, e.path("personal/a.md"), "one\n")
					case 2:
						saveByRename(t, e.path("personal/a.md"), "two\n")
						armed = true
					}
				}
				if armed && step == c.stop && moves == c.moves {
					panic(crash{})
				}
				return nil
			})
			if !stopped {
				t.Fatalf("the application did not stop where the test stops it (%d moves)", moves)
			}
			e.restart()
			after := 0
			e.syncer.fault = func(step, p string) error {
				if step == "rename" && p == "a.md" {
					after++
				}
				return nil
			}
			e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "b3\n"})
			e.someLooks(4)
			e.holds("personal/a.md", "one\n")
			if got, want := e.keptOf("personal"), []kept{{"a.md", "two\n"}}; fmt.Sprint(got) != fmt.Sprint(want) {
				t.Fatalf("kept %+v; want %+v", got, want)
			}
			e.waits(e.personal, "a.md")
			if after != 0 {
				t.Fatalf("%d more moves at the path after the one correction", after)
			}
			e.neverPublished("a.md", "one\n")
			e.neverPublished("a.md", "two\n")
			e.neverPublished("a.md", "")
		})
	}
}

// Codex H2b (b): a new file of the revision is withdrawn by the undoing,
// and a save by rename landed at its path right before: the save ends in
// place, whether the Worker goes on or stops before it recorded what came
// out.
func TestR3CodexH2bASaveRightBeforeTheWithdrawal(t *testing.T) {
	t.Parallel()
	const save = "the user's save\n"
	for _, stop := range []bool{false, true} {
		t.Run(fmt.Sprintf("stopped=%v", stop), func(t *testing.T) {
			t.Parallel()
			e, _, _ := atFirstOwn(t, map[string]string{"b.md": "b1\n"}, map[string]string{"b.md": "b2\n", "n.md": "new\n"})
			moves, failed, armed := 0, false, false
			fault := func(step, p string) error {
				switch {
				case step == "record" && !failed:
					failed = true
					return errors.New("the disk said no")
				case step == "rename" && p == "n.md":
					if moves++; moves == 2 {
						saveByRename(t, e.path("personal/n.md"), save)
						armed = true
					}
				case step == "journal" && p == "n.md" && armed && stop:
					panic(crash{})
				}
				return nil
			}
			if stop {
				if !e.stopAt(fault) {
					t.Fatalf("the undoing did not stop where the test stops it (%d moves)", moves)
				}
				e.restart()
			} else {
				e.syncer.fault = fault
				_ = e.once()
				if moves < 2 {
					t.Fatalf("%d moves of the path", moves)
				}
				e.syncer.fault = nil
			}
			e.someLooks(4)
			e.holds("personal/n.md", save)
			if got := e.keptOf("personal"); len(got) != 0 {
				t.Fatalf("kept %+v", got)
			}
			e.neverPublished("n.md", "new\n")
		})
	}
}

// Codex H3: what is uncertain (owner decision 28) waits for the user: it
// is not cleared because what the path holds equals the record or the
// revision, a later revision is not put there, and a restart forgets
// nothing.
func TestR3CodexH3WhatIsUncertainWaitsForTheUser(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, path string
		act        func(e *env)
		stop       bool
		holds      string
	}{
		{"an incoming new file removed", "n.md", func(e *env) { e.remove("personal/n.md") }, false, ""},
		{"the old content put back", "a.md", func(e *env) { saveByRename(e.t, e.path("personal/a.md"), "A\n") }, false, "A\n"},
		{"the old content put back, and a stop", "a.md", func(e *env) { saveByRename(e.t, e.path("personal/a.md"), "A\n") }, true, "A\n"},
		{"another file with the new content", "a.md", func(e *env) { saveByRename(e.t, e.path("personal/a.md"), "B\n") }, false, "B\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"a.md": "B\n", "b.md": "b2\n", "n.md": "new\n"})
			hit := false
			fault := func(step, p string) error {
				if step == justMoved && p == c.path && !hit {
					hit = true
					c.act(e)
					if c.stop {
						panic(crash{})
					}
				}
				return nil
			}
			if c.stop {
				if !e.stopAt(fault) {
					t.Fatal("the application did not stop where the test stops it")
				}
			} else {
				e.syncer.fault = fault
				_ = e.once()
			}
			if !hit {
				t.Fatal("the path was not moved")
			}
			e.restart()
			e.someLooks(4)
			e.holds("personal/"+c.path, c.holds)
			e.waits(e.personal, c.path)
			// A later revision is not put there either.
			e.plane.publish(e.personal, map[string]string{"a.md": "C\n", "b.md": "b3\n", "n.md": "newer\n"})
			e.someLooks(4)
			e.holds("personal/"+c.path, c.holds)
			e.holds("personal/b.md", "b3\n")
			e.waits(e.personal, c.path)
			e.nothingPublished()
		})
	}
}

// Codex H5a: what the Worker took out of a path and kept in the staging
// directory is put back only when it is still the very object with the
// content it was read with: content somebody put in its place, or wrote
// into it, is never restored as what the path held, and never published.
func TestR3CodexH5aWhatGoesBackIsVerified(t *testing.T) {
	t.Parallel()
	const unsigned = "unsigned\n"
	for _, c := range []struct {
		name   string
		second map[string]string
		// at is the step of a.md at which the staged file is spoiled; by
		// a rename over it, or written in place.
		// (after is the step of a.md after at, when one is named.)
		at, after   string
		byRename    bool
		stop        bool
		failsRecord bool
	}{
		{"a removal undone, the file taken out replaced right before it goes back", map[string]string{"b.md": "b2\n"}, "undo", "journal", true, false, true},
		{"a removal undone, the file taken out written in place", map[string]string{"b.md": "b2\n"}, "held", "", false, false, true},
		{"a replacement, the file that came out written in place, and a stop", map[string]string{"a.md": "B\n", "b.md": "b2\n"}, "held", "", false, true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, c.second)
			hit, failed, armed := false, false, false
			fault := func(step, p string) error {
				switch {
				case step == c.at && p == "a.md" && c.after != "" && !armed:
					armed = true
				case (step == c.at && c.after == "" || step == c.after && armed) && p == "a.md" && !hit:
					if c.byRename {
						hit = e.replaceStaged("personal", "A\n", unsigned)
					} else {
						for _, name := range e.stagedHolding("personal", "A\n") {
							writeInPlace(t, name, unsigned)
							hit = true
						}
					}
					if hit && c.stop {
						panic(crash{})
					}
				case step == "record" && c.failsRecord && !failed:
					failed = true
					return errors.New("the disk said no")
				}
				return nil
			}
			if c.stop {
				if !e.stopAt(fault) {
					t.Fatal("the application did not stop where the test stops it")
				}
			} else {
				e.syncer.fault = fault
				_ = e.once()
			}
			if !hit {
				t.Fatal("nothing was staged with what the path held")
			}
			e.restart()
			// A head that still has the file as it was.
			e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "b3\n"})
			e.someLooks(4)
			e.nothingPublished()
			if got := fileHolds(t, e.path("personal/a.md")); got == unsigned && c.after != "" {
				// The name was given another file after the Worker held
				// and read the one it had recorded, right before the move
				// (a move is made by name): the path waits for the user
				// (decision 28). In the other rows the file is spoiled
				// before the Worker reads it, and is never put back.
				if u := e.unsure(e.personal); len(u) != 1 || u[0] != "a.md" {
					t.Fatalf("a.md holds %q, restored as what it held, and nothing says so (%v)", got, u)
				}
				return
			} else if got != "A\n" {
				t.Fatalf("a.md holds %q", got)
			}
			// What was put in the staging directory is kept, not deleted.
			if got := e.keptOf("personal"); len(got) != 1 || got[0].content != unsigned {
				t.Fatalf("kept %+v; want the one file that is not the Worker's", got)
			}
		})
	}
}

// Codex H9 (a): a staging directory that no journal tells of holds a file
// with the content a path of the next revision held before: it is nobody's
// that the Worker knows, and is kept, not deleted.
func TestR3CodexH9AStagingDirectoryNotTheWorkersIsKept(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"a.md": "B\n", "b.md": "b2\n"})
	e.write("personal/"+tmpDir+"/0", "A\n")
	e.someLooks(2)
	e.holds("personal/a.md", "B\n")
	found := false
	for _, k := range e.keptOf("personal") {
		found = found || k.content == "A\n"
	}
	if !found {
		t.Fatalf("the file that was in the staging directory is gone: kept %+v", e.keptOf("personal"))
	}
}

// Codex H9 (b): a file put in the Worker's staging directory under a name
// like the Worker's own, with the content a path held before, is not the
// Worker's: no name and no digest make it so. It is kept.
func TestR3CodexH9ANameLikeTheWorkersIsNotTheWorkers(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"a.md": "B\n", "b.md": "b2\n"})
	names := []string{"keep-0-stranger", "held-0-9", "undo-0-9", "gone-0"}
	put := false
	e.syncer.fault = func(step, p string) error {
		if step == "stage" && !put {
			put = true
			for _, name := range names {
				e.write("personal/"+tmpDir+"/"+name, "A\n")
			}
		}
		return nil
	}
	e.someLooks(2)
	if !put {
		t.Fatal("nothing was staged")
	}
	e.holds("personal/a.md", "B\n")
	got := e.keptOf("personal")
	if len(got) != len(names) {
		t.Fatalf("kept %+v; want the %d files that were put there", got, len(names))
	}
	for _, k := range got {
		if k.content != "A\n" {
			t.Fatalf("kept %+v", got)
		}
	}
}

// Codex N1: a save made right before the exchange is given its place back,
// and the application is undone. Since the ninth review the save, written
// in place in the instant of the move, is not proven (it is the object
// the Worker read, with bytes that may have been written through its name
// in the staging directory): the path waits, and nothing is published.
// The way out is the user's word: after 'config resolve --mine' the save
// is an ordinary change of this PC, in no conflict with a revision that
// leaves the file as it was, and is published once.
func TestR3CodexN1ASaveGivenBackIsAnOrdinaryChange(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"a.md": "B\n", "b.md": "b2\n"})
	saved := false
	e.syncer.fault = func(step, p string) error {
		if step == "rename" && p == "a.md" && !saved {
			saved = true
			writeInPlace(t, e.path("personal/a.md"), "one\n")
		}
		return nil
	}
	_ = e.once()
	if !saved {
		t.Fatal("the path was not moved")
	}
	e.holds("personal/a.md", "one\n")
	// The head is now a revision that leaves a.md as it was.
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "b3\n"})
	e.restart()
	e.someLooks(4)
	e.holds("personal/a.md", "one\n")
	e.waits(e.personal, "a.md")
	e.nothingPublished()
	if err := Resolve(context.Background(), e.stateDir, "a.md", true); err != nil {
		t.Fatal(err)
	}
	e.someLooks(4)
	e.holds("personal/a.md", "one\n")
	l := e.ledger(e.personal)
	if len(l.Conflicts) != 0 || len(e.unsure(e.personal)) != 0 {
		t.Fatalf("the save is held back: conflicts %+v, uncertain %v", l.Conflicts, e.unsure(e.personal))
	}
	if n := len(e.plane.published); n != 1 || e.plane.sentFiles(t, 0)["a.md"] != "one\n" {
		t.Fatalf("%d publications; want the save, once", n)
	}
}

// Codex N2: the directory of a file that is removed is replaced by a link
// meanwhile. Nothing is taken through the link, and the revision is not
// recorded as applied: it was changed meanwhile.
func TestR3CodexN2AParentReplacedDuringARemovalIsNotApplied(t *testing.T) {
	t.Parallel()
	e, one, _ := atFirstOwn(t, map[string]string{"d/a.md": "A\n", "b.md": "b1\n"}, map[string]string{"b.md": "b2\n"})
	hit := false
	e.syncer.fault = func(step, p string) error {
		if step == "place" && p == "d/a.md" && !hit {
			hit = true
			if err := os.Rename(e.path("personal/d"), e.path("personal/other")); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("other", e.path("personal/d")); err != nil {
				t.Fatal(err)
			}
		}
		return nil
	}
	_ = e.once()
	if !hit {
		t.Fatal("the path was not moved")
	}
	e.holds("personal/other/a.md", "A\n")
	if l := e.ledger(e.personal); l.RevisionID != one.ID {
		t.Fatalf("the record names %s: the revision is recorded as applied", l.RevisionID)
	}
	if r := e.last(e.personal); !r.Failed || r.Reason != "apply.changed_meanwhile" {
		t.Fatalf("reported %+v", r)
	}
}

// Codex M3: where the bundle of a proposal is written down there is a
// directory that is not empty, so that writing it fails. Nothing that was
// not sent becomes a proposal: the queue of unanswered proposals does not
// fill with them, the saves go, and what stood there is not deleted.
func TestR3CodexM3ABundleThatCannotBeWrittenDownFillsNoQueue(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "0\n"})
	e.looks(2)
	dir := filepath.Join(e.stateDir, ledgerDir, e.personal.ID)
	if err := os.MkdirAll(filepath.Join(dir, sentFile, "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	for i := range maxUnanswered + 1 {
		e.write("personal/a.md", fmt.Sprintf("%d\n", i+1))
		e.someLooks(2)
		// A proposal is one that was sent.
		if n := len(e.ledger(e.personal).proposals()); n > e.plane.attempts {
			t.Fatalf("after save %d: %d proposals of %d sendings", i+1, n, e.plane.attempts)
		}
	}
	e.restart()
	e.write("personal/a.md", "last\n")
	e.someLooks(4)
	if n := len(e.plane.published); n == 0 || e.plane.sentFiles(t, n-1)["a.md"] != "last\n" {
		t.Fatalf("%d publications; the last save did not go", n)
	}
	if l := e.ledger(e.personal); l.Files["a.md"] != sha256Hex([]byte("last\n")) || len(l.proposals()) != 0 {
		t.Fatalf("the record has %q at a.md, %d proposals", l.Files["a.md"], len(l.proposals()))
	}
	// What stood where the bundle goes is beside it still.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	aside := false
	for _, entry := range entries {
		if entry.IsDir() {
			if _, err := os.Stat(filepath.Join(dir, entry.Name(), "x")); err == nil {
				aside = true
			}
		}
	}
	if !aside {
		t.Fatal("the directory that stood where the bundle goes is gone")
	}
}

// Codex N3, Claude R3-L7: a proposal sent again and refused for who sends
// it (publish.forbidden) is held back as that statement, for its time. A
// change made after it is another statement: it is sent, and not held
// back for the hour.
func TestR3CodexN3ARefusedSendingDoesNotHoldBackOtherChanges(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "0\n", "b.md": "0\n"})
	e.looks(2)
	e.write("personal/a.md", "1\n")
	// The first sending gets no answer, and never lands.
	e.plane.delay = func([]byte) bool { return len(e.plane.delayed) == 0 }
	for look := 0; look < 3 && len(e.plane.delayed) == 0; look++ {
		_ = e.once()
	}
	if len(e.plane.delayed) != 1 {
		t.Fatal("the first sending was not made")
	}
	// The file is saved again, so that the proposal is sent again as it
	// was (ADR-037 B 3); that sending is refused for who sends it.
	e.write("personal/a.md", "2\n")
	e.plane.answer = &Published{Violations: []Violation{{Rule: forbidden}}}
	before := e.plane.attempts
	for look := 0; look < 3 && e.plane.attempts == before; look++ {
		_ = e.once()
	}
	if e.plane.attempts != before+1 || e.plane.published[len(e.plane.published)-1].commit == "" {
		t.Fatalf("%d sendings after the first", e.plane.attempts-before)
	}
	// The permission is back, and another file is saved.
	e.plane.answer = nil
	e.write("personal/b.md", "1\n")
	e.someLooks(12)
	l := e.ledger(e.personal)
	if l.Files["b.md"] != sha256Hex([]byte("1\n")) || l.Files["a.md"] != sha256Hex([]byte("2\n")) {
		t.Fatalf("after twelve looks the record has a.md %q, b.md %q: %d sendings in all", l.Files["a.md"], l.Files["b.md"], e.plane.attempts)
	}
	e.holds("personal/a.md", "2\n")
	e.holds("personal/b.md", "1\n")
}

// Codex M1: a file seen to arrive whole (moved to its path) and written
// again through a new handle, with the same length and its modification
// time set back, is not the file that arrived whole: the look reads
// another stamp than the glance saw, and the glances after it, which do
// not see the whole directory, leave nothing standing. It waits the
// unsure time.
func TestR3CodexM1AWriteOfTheSameLengthIsNotWhatArrivedWhole(t *testing.T) {
	t.Parallel()
	if !stampsTellHere() {
		t.Skip("the inode change time is read on darwin and linux only")
	}
	q := newQuietEnv(t)
	writeInPlace(t, q.path("personal/temp.md"), "full\n")
	q.glance()
	if err := os.Rename(q.path("personal/temp.md"), q.path("personal/notes.md")); err != nil {
		t.Fatal(err)
	}
	q.glance()
	if _, whole := q.syncer.whole["notes.md"]; !whole {
		t.Fatal("the file that was moved is not taken as one that arrived whole")
	}
	info, err := os.Stat(q.path("personal/notes.md"))
	if err != nil {
		t.Fatal(err)
	}
	// Before the next look: entries that sort first, a write in place of
	// the same length, and the time set back.
	if err := os.MkdirAll(q.path("personal/a/b/c"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeInPlace(t, q.path("personal/notes.md"), "half\n")
	if err := os.Chtimes(q.path("personal/notes.md"), info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	q.c.pass(time.Second)
	q.mustOnce()
	q.syncer.glanceLimit = 2
	for range 4 {
		q.after(time.Second)
	}
	for i := range q.plane.published {
		if got := q.plane.sentFiles(t, i)["notes.md"]; got == "half\n" {
			t.Fatalf("published %q within 5 s of the write", got)
		}
	}
}

// Claude R3-M1, as the reviewer wrote it (TestX3…): a save between the
// Worker's reading of what the path holds and its move. In either kind of
// scope the save is in place after the look and after four more, and not
// in the kept directory.
func TestR3ClaudeASaveBetweenTheReadingAndTheMove(t *testing.T) {
	t.Parallel()
	const save = "the user's save\n"
	for _, c := range []struct {
		name   string
		second map[string]string
		before string // the step before the journal is written
		write  func(t *testing.T, path, content string)
	}{
		{"saved by rename before the exchange", map[string]string{"a.md": "a2\n", "b.md": "b2\n"}, "exchange", saveByRename},
		{"written in place before the exchange", map[string]string{"a.md": "a2\n", "b.md": "b2\n"}, "exchange", writeInPlace},
		{"saved by rename before the taking", map[string]string{"b.md": "b2\n"}, "place", saveByRename},
	} {
		for _, own := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, own=%v", c.name, own), func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				sc, dir := e.shared, "shared"
				if own {
					sc, dir = e.personal, "personal"
				}
				e.plane.scopes = []*Scope{sc}
				e.plane.publish(sc, map[string]string{"a.md": "a1\n", "b.md": "b1\n"})
				e.looks(2)
				e.plane.publish(sc, c.second)
				armed, hit := false, false
				e.syncer.fault = func(step, p string) error {
					if p != "a.md" || hit {
						return nil
					}
					switch step {
					case c.before:
						armed = true
					case "journal":
						if armed {
							hit = true
							c.write(t, e.path(dir+"/a.md"), save)
						}
					}
					return nil
				}
				_ = e.once()
				if !hit {
					t.Fatal("the save was not made")
				}
				check := func(when string) {
					t.Helper()
					if got := fileHolds(t, e.path(dir+"/a.md")); got != save {
						t.Fatalf("%s: a.md holds %q; kept %+v", when, got, e.keptOf(dir))
					}
					if got := e.keptOf(dir); len(got) != 0 {
						t.Fatalf("%s: kept %+v", when, got)
					}
				}
				check("after the look")
				e.syncer.fault = nil
				e.syncer.retryAfter = 0
				e.someLooks(4)
				check("after four more looks")
			})
		}
	}
}

// Codex N5, Claude R3-L2: what the Worker writes down of an application
// grows with the number of its changes, not with its square: the head of
// the journal is written once, and each path adds a few short records to
// the log. (The time an application takes is measured in the evidence;
// this holds what it depends on.)
func TestR3CodexN5TheJournalIsNotWrittenAgainForEachFile(t *testing.T) {
	t.Parallel()
	const files = 400
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.shared}
	e.plane.publish(e.shared, map[string]string{"keep.md": "k\n"})
	e.looks(2)
	second := map[string]string{"keep.md": "k\n"}
	for i := range files {
		second[fmt.Sprintf("f/%04d.md", i)] = "small\n"
	}
	e.plane.publish(e.shared, second)
	dir := filepath.Join(e.stateDir, ledgerDir, e.shared.ID)
	var head os.FileInfo
	var logBytes int64
	records := 0
	e.syncer.fault = func(step, _ string) error {
		switch step {
		case "journal":
			records++
		case "commit":
			if head == nil {
				head, _ = os.Stat(filepath.Join(dir, journalFile))
			}
		case "record":
			now, err := os.Stat(filepath.Join(dir, journalFile))
			if err != nil || head == nil || !os.SameFile(head, now) || !head.ModTime().Equal(now.ModTime()) {
				t.Errorf("the head of the journal was written again while the files were placed")
			}
			if log, err := os.Stat(filepath.Join(dir, "journal.log")); err == nil {
				logBytes = log.Size()
			}
		}
		return nil
	}
	flushes := 0
	e.syncer.flushed = func() { flushes++ }
	e.mustOnce()
	if head == nil {
		t.Fatal("nothing was placed")
	}
	if records > 4*files {
		t.Errorf("%d records of %d files", records, files)
	}
	// The log is put on the disk for a batch of moves, not for each record.
	if flushes == 0 || flushes > files/8 {
		t.Errorf("the log was flushed %d times for %d files", flushes, files)
	}
	// What is bounded is that the log grows with the files and not with
	// their square: a record is some 270 bytes (three objects with their
	// digests, and the mark of the journal it is of), a file has at most
	// four.
	if logBytes == 0 || logBytes > 2048*files {
		t.Errorf("the log of %d files is %d bytes", files, logBytes)
	}
}
