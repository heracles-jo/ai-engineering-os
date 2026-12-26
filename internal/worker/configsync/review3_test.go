//go:build darwin || linux

package configsync

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// The reproductions of the third review (b5593be), each by its finding,
// run as cells of the matrix (matrix_test.go): the same oracle (ADR-037
// I1–I5), the same restarts, at the boundary the reviewer named.

// step names an action at the n-th boundary (from 0) whose name begins
// with at, of the application or, with rec, of the recovery after it.
type boundary struct {
	at  string
	n   int
	rec bool
	do  action
}

var (
	stopHere     = actionNamed("stop")
	savedByMove  = actionNamed("save by rename")
	savedInPlace = actionNamed("write in place")
	stagedEvil   = actionNamed("staged replaced by rename")
	stagedInside = actionNamed("staged written in place")
	stagedGone   = action{"the staged entry deleted", false, func(m *matrixCell) error {
		if name := m.entry(); name != "" {
			m.replacing(tmpDir + "/" + name)
			if os.Remove(m.abs(tmpDir+"/"+name)) == nil {
				m.tampered()
			}
		}
		return nil
	}}
	parentLinked = action{"the parent directory replaced by a link", true, func(m *matrixCell) error {
		if err := os.Rename(m.abs("d"), m.abs("moved-d")); err != nil {
			return nil
		}
		_ = os.MkdirAll(m.abs("victim"), 0o755)
		_ = os.Symlink("victim", m.abs("d"))
		m.parent = true
		m.acts()
		return nil
	}}
)

// reproduce runs the cell of op failing as fail with the steps, and
// fails t with what it breaks of the contract.
func reproduce(t *testing.T, op matrixOp, fail failMode, steps ...boundary) matrixResult {
	t.Helper()
	run := matrixRun{op: op, fail: fail, at: map[int]action{}, rec: map[int]action{}}
	for _, s := range steps {
		probe := runMatrix(t, run)
		trace := probe.trace
		if s.rec {
			trace = probe.recTrace
		}
		i, seen := -1, 0
		for k, b := range trace {
			if strings.HasPrefix(b, s.at) {
				if seen == s.n {
					i = k
					break
				}
				seen++
			}
		}
		if i < 0 {
			t.Fatalf("no boundary %q (%d) in %q", s.at, s.n, trace)
		}
		if s.rec {
			run.rec[i] = s.do
		} else {
			run.at[i] = s.do
		}
	}
	res := runMatrix(t, run)
	if bad := res.check(run); len(bad) > 0 {
		t.Fatalf("%s", strings.Join(bad, "; "))
	}
	if len(res.inert) > 0 {
		t.Fatalf("the case does not run what it names: %s", strings.Join(res.inert, "; "))
	}
	return res
}

func uncertainAt(res matrixResult) bool {
	_, u := res.ledger.Uncertain[matrixPath]
	return u
}

// Codex H1 (a): the file taken out for a removal is removed from the
// staging directory, and the Worker stops: no deletion is recorded or left
// unmarked.
func TestCodexH1InterruptedRemovalIsNoDeletion(t *testing.T) {
	t.Parallel()
	// Right after the move, and a stop at the record that follows it.
	res := reproduce(t, matrixOps[2], failNone, boundary{at: "after d/a.md", do: stagedGone}, boundary{at: "journal", n: 1, do: stopHere})
	if !uncertainAt(res) {
		t.Fatal("not marked")
	}
}

// Codex H1 (b): a journal an older Worker wrote (version 1) says only what
// was planned; that Worker removed files in place and renamed its staged
// file over the old one. Each state such a journal can be found with: a
// path that holds what it held before was not changed and is left; one
// that holds neither that nor what was to be there is the user's and is
// left, unmarked; one that holds what was to be there, or nothing where
// something was, may be the Worker's doing or the user's: it is left as it
// is and marked, so that neither an unmade deletion nor an unverified file
// is published. Nothing is changed at any path.
func TestCodexH1VersionOneJournalStates(t *testing.T) {
	t.Parallel()
	for _, op := range matrixOps {
		for _, c := range []struct {
			name, holds string
			uncertain   bool
		}{
			{"what it held before", op.before, false},
			{"what was to be there", op.then, op.before != op.then},
			{"nothing", "", op.before != ""},
			{"something else", "the user's\n", false},
		} {
			t.Run(op.name+"/the path holds "+c.name, func(t *testing.T) {
				t.Parallel()
				dir, state := t.TempDir(), t.TempDir()
				if err := os.MkdirAll(filepath.Join(dir, tmpDir), 0o755); err != nil {
					t.Fatal(err)
				}
				at := filepath.Join(dir, filepath.FromSlash(matrixPath))
				if c.holds != "" {
					if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(at, []byte(c.holds), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				sum := func(s string) string {
					if s == "" {
						return absent
					}
					return sha256Hex([]byte(s))
				}
				l := ledger{Version: ledgerVersion, ScopeID: "s", Kind: "user", RevisionID: "r-from", GitCommit: matrixFrom}
				if err := l.save(state); err != nil {
					t.Fatal(err)
				}
				head := map[string]any{"version": 1, "fromCommit": matrixFrom, "toCommit": matrixTo,
					"changes": []change{{Path: matrixPath, Before: sum(op.before), After: sum(op.then)}}}
				raw, _ := json.Marshal(head)
				if err := os.WriteFile(filepath.Join(state, journalFile), raw, 0o600); err != nil {
					t.Fatal(err)
				}
				root, err := os.OpenRoot(dir)
				if err != nil {
					t.Fatal(err)
				}
				defer root.Close()
				j, err := loadJournal(state)
				if err != nil || j == nil {
					t.Fatalf("journal: %v", err)
				}
				contents := map[string][]byte{sum(matrixPrev): []byte(matrixPrev)}
				a := application{dir: state, l: &l, undo: func(p *placer) error {
					p.old = func(s string) ([]byte, bool) { d, ok := contents[s]; return d, ok }
					return p.undo()
				}}
				if err := (tree{root: root}).recover(a, j, false); err != nil {
					t.Fatal(err)
				}
				var got ledger
				if _, err := readJSON(filepath.Join(state, ledgerFile), &got); err != nil {
					t.Fatal(err)
				}
				if _, u := got.Uncertain[matrixPath]; u != c.uncertain {
					t.Fatalf("uncertain %v; want %v (%+v)", u, c.uncertain, got.Uncertain)
				}
				if got.GitCommit != matrixFrom {
					t.Fatalf("the record names %q", got.GitCommit)
				}
				now, err := os.ReadFile(at)
				if err != nil && !os.IsNotExist(err) {
					t.Fatal(err)
				}
				if string(now) != c.holds {
					t.Fatalf("the path holds %q; it held %q", now, c.holds)
				}
				if j, _ := loadJournal(state); j != nil {
					t.Fatal("the journal is left")
				}
			})
		}
	}
}

// Codex H2a, Claude R3-M1: a save by rename at the boundary right before
// the move (after the Worker read what the path held and recorded the
// move) is the user's latest, and it ends in place: a replacement, a
// removal, and the undoing after the record failed. What came out of the
// path is another object than the one the Worker read there, and nothing
// tells it from one put into the staging directory: the path is marked,
// and nothing of it is published or deleted (owner decision 29, item 1).
func TestCodexH2aSaveRightBeforeTheMove(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		op   matrixOp
		fail failMode
		n    int
	}{{"replace", matrixOps[0], failNone, 0}, {"remove", matrixOps[2], failNone, 0}, {"undo after the record failed", matrixOps[0], failAfter, 1}} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			res := reproduce(t, c.op, c.fail, boundary{at: "rename d/a.md", n: c.n, do: savedByMove})
			if !res.cell.acted || res.files[matrixPath] != res.cell.latest {
				t.Fatalf("the path holds %q, the save was %q", res.files[matrixPath], res.cell.latest)
			}
			if !uncertainAt(res) {
				t.Fatal("an object that is not proven to be a save went back unmarked (owner decision 29, item 1)")
			}
		})
	}
}

// The same save written in place, in that instant (after the Worker's last
// look at the path, right before its move): what comes out is the object
// the Worker read, with other content. Who wrote those bytes nothing says:
// a write through the path before the move, or one through the object's
// name in the staging directory after it (Codex R9-H1, third path). So it
// ends in place like the save by rename, and the path is marked (owner
// decision 29, items 1 and 3). Until the ninth review such a write counted
// as proven by the object, and this test said "unmarked". A write in place
// before the last look, or after the move was judged, is ordinary:
// TestD29ASaveBeforeTheWorkersMoveMeetsTheRevisionAsEver and
// TestD29ASaveAfterTheWorkersMoveIsOrdinary, both ways of saving.
func TestD29ASaveInPlaceInTheInstantOfTheMoveGoesBackMarked(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		op   matrixOp
		fail failMode
		n    int
	}{{"replace", matrixOps[0], failNone, 0}, {"remove", matrixOps[2], failNone, 0}, {"undo after the record failed", matrixOps[0], failAfter, 1}} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			res := reproduce(t, c.op, c.fail, boundary{at: "rename d/a.md", n: c.n, do: savedInPlace})
			if !res.cell.acted || res.files[matrixPath] != res.cell.latest {
				t.Fatalf("the path holds %q, the save was %q", res.files[matrixPath], res.cell.latest)
			}
			if !uncertainAt(res) {
				t.Fatal("what was written into the object in the instant of the move went back unmarked (owner decision 29, items 1 and 3)")
			}
		})
	}
}

// Codex H5a (b): what was taken out for a removal is written in place in
// the staging directory, and the application is undone: what goes back is
// verified on the very object, and that content is never published.
func TestCodexH5aRestoredContentIsVerified(t *testing.T) {
	t.Parallel()
	res := reproduce(t, matrixOps[2], failAfter, boundary{at: "held d/a.md", do: stagedInside})
	if got := res.files[matrixPath]; strings.HasPrefix(got, "evil") && !uncertainAt(res) {
		t.Fatalf("unverified content %q restored and unmarked", got)
	}
}

// Codex H5b, Claude R3-L1: a stop between the mark and the clean-up, and
// at the mark: what is uncertain stays marked after the restart.
func TestCodexH5bUncertaintyOutlivesTheJournal(t *testing.T) {
	t.Parallel()
	for _, at := range []string{"marked", "journal"} {
		t.Run(at, func(t *testing.T) {
			t.Parallel()
			steps := []boundary{{at: "exchange d/a.md", do: stagedEvil}}
			if at == "marked" {
				steps = append(steps, boundary{at: "marked", do: stopHere})
			} else {
				steps = append(steps, boundary{at: "after d/a.md", do: stopHere})
			}
			res := reproduce(t, matrixOps[0], failNone, steps...)
			if !uncertainAt(res) {
				t.Fatalf("not marked after the restart; the path holds %q", res.files[matrixPath])
			}
		})
	}
}

// Codex N2: the directory of the path replaced by a link while a removal
// is made: nothing is taken through the link, and the revision is not
// recorded as applied.
func TestCodexN2ParentReplacedDuringARemoval(t *testing.T) {
	t.Parallel()
	res := reproduce(t, matrixOps[2], failNone, boundary{at: "place d/a.md", do: parentLinked})
	if res.ledger.GitCommit == matrixTo {
		t.Fatal("recorded as applied")
	}
	if data, err := os.ReadFile(res.cell.abs("moved-d/a.md")); err != nil || string(data) != matrixPrev {
		t.Fatalf("the file in the moved directory: %q, %v", data, err)
	}
}

// Claude R3-L1, Codex H5b: what ended uncertain is written in the record
// before the journal goes. A stop between the two (after the application
// that failed, and after the recovery of one that a stop cut short) leaves
// the path marked: it is not published, by any look after.
func TestR3ClaudeL1TheMarkIsWrittenBeforeTheJournalGoes(t *testing.T) {
	t.Parallel()
	for _, inRecovery := range []bool{false, true} {
		t.Run(fmt.Sprintf("in the recovery=%v", inRecovery), func(t *testing.T) {
			t.Parallel()
			e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"a.md": "B\n", "b.md": "b2\n"})
			hit := false
			stopped := e.stopAt(func(step, p string) error {
				switch {
				case step == justMoved && p == "a.md" && !hit:
					hit = true
					saveByRename(t, e.path("personal/a.md"), "mine\n")
					if inRecovery {
						panic(crash{})
					}
				case step == "marked" && hit:
					panic(crash{})
				}
				return nil
			})
			if !stopped {
				t.Fatal("the application did not stop where the test stops it")
			}
			e.restart()
			if inRecovery {
				// The recovery marks it, and stops before the journal goes.
				if !e.stopAt(func(step, _ string) error {
					if step == "marked" {
						panic(crash{})
					}
					return nil
				}) {
					t.Fatal("the recovery did not stop where the test stops it")
				}
				e.restart()
			}
			e.waits(e.personal, "a.md")
			e.someLooks(4)
			e.holds("personal/a.md", "mine\n")
			e.waits(e.personal, "a.md")
			e.nothingPublished()
		})
	}
}

// Codex H5b: the command that makes a file what the scope has for it
// (config resolve, without mine) places it through a journal of its own.
// Where the path does not hold what the command put there, and the
// command stops, before it recorded that or before its journal went, the
// Worker that starts next marks the path: what is there is not published.
func TestR3CodexH5bACommandThatEndsUncertainIsMarked(t *testing.T) {
	t.Parallel()
	for _, at := range []string{"journal", "unlink", ""} {
		name := "stopped at " + at
		if at == "" {
			// The command ends: its journal goes, and nothing but the
			// record it wrote first says what the path holds.
			name = "not stopped"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
			e.looks(2)
			// A change of this PC, in no conflict: the command takes it back.
			e.write("personal/a.md", "mine\n")
			ctx := context.Background()
			d, err := openDesk(ctx, e.stateDir)
			if err != nil {
				t.Fatal(err)
			}
			hit := false
			d.t.fault = func(step, p string) error {
				switch {
				case step == justMoved && p == "a.md" && !hit:
					hit = true
					saveByRename(t, e.path("personal/a.md"), "unsigned\n")
				case hit && step == at:
					panic(crash{})
				}
				return nil
			}
			if stopped := stopDesk(d, func() { _ = d.resolve(ctx, "a.md", false, false, false) }); stopped != (at != "") {
				t.Fatalf("the command stopped: %v", stopped)
			}
			if !hit {
				t.Fatal("the command moved nothing")
			}
			e.restart()
			e.someLooks(4)
			e.holds("personal/a.md", "unsigned\n")
			e.waits(e.personal, "a.md")
			e.nothingPublished()
		})
	}
}

// stopDesk runs a command of the desk d, closes d, and says whether the
// command was stopped by the test (crash).
func stopDesk(d *desk, run func()) (stopped bool) {
	defer d.close()
	defer func() {
		if r := recover(); r != nil {
			if _, ours := r.(crash); !ours {
				panic(r)
			}
			stopped = true
		}
	}()
	run()
	return false
}

// Codex H2b, on the command's path: a save lands at the path right before
// the command's exchange and comes out of it, and the command stops before
// that save went back. A command's journal is of an application that ended
// (nothing of it is undone): the Worker that starts next gives the save its
// place back all the same. It came out as another object than the one the
// command read at the path: it is in place, and the path is marked (owner
// decision 29, item 1).
func TestR3CodexH2bACommandStoppedBeforeASaveWentBack(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
	e.looks(2)
	e.write("personal/a.md", "mine\n")
	ctx := context.Background()
	d, err := openDesk(ctx, e.stateDir)
	if err != nil {
		t.Fatal(err)
	}
	hit := false
	d.t.fault = func(step, p string) error {
		switch {
		case p != "a.md":
		case step == "rename" && !hit:
			hit = true
			saveByRename(t, e.path("personal/a.md"), "saved meanwhile\n")
		case step == "held" && hit:
			// What came out is recorded; it has not gone back.
			panic(crash{})
		}
		return nil
	}
	if !stopDesk(d, func() { _ = d.resolve(ctx, "a.md", false, false, false) }) {
		t.Fatal("the command did not stop where the test stops it")
	}
	e.restart()
	e.someLooks(4)
	e.holds("personal/a.md", "saved meanwhile\n")
	e.waits(e.personal, "a.md")
	e.neverPublished("a.md", "saved meanwhile\n")
	if got := e.keptOf("personal"); len(got) != 0 {
		t.Fatalf("kept %+v: the save is in place, and nothing else was the user's", got)
	}
}

// Codex H9 (a): the head of a journal is written, and the Worker stops
// before its log says which staging directory is its own. A file in the
// staging directory that is there then is not known to be the Worker's,
// whatever it is named and whatever it holds: the directory is kept whole.
func TestR3CodexH9AStagingDirectoryTheJournalDoesNotTellOfIsKept(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"a.md": "B\n", "b.md": "b2\n"})
	if !e.stopAt(func(step, _ string) error {
		if step == "stage" {
			panic(crash{})
		}
		return nil
	}) {
		t.Fatal("the application did not stop where the test stops it")
	}
	// The log as it was before the staging directory was recorded: empty.
	if err := os.WriteFile(filepath.Join(e.stateDir, ledgerDir, e.personal.ID, logFile), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	e.write("personal/"+tmpDir+"/0", "A\n")
	e.restart()
	e.someLooks(2)
	e.holds("personal/a.md", "B\n")
	if got, want := e.keptOf("personal"), []kept{{tmpDir + "/0", "A\n"}}; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("kept %+v; want %+v", got, want)
	}
}

// Codex N4, Claude R3-L8: the Syncer of another connection, in the same
// process, takes up what the one before found and since when (Memory): a
// change that waited its quiet time under the first does not begin it
// again under the second. Here the second Syncer's clock is ahead by more
// than the quiet time, which is an hour: it publishes at its first look,
// and without the memory it would not within the test.
func TestR3CodexN4TheNextSyncerOfTheProcessKeepsTheAges(t *testing.T) {
	t.Parallel()
	if !stampsTell() {
		t.Skip("what a look found is kept only where its stamp tells a file written again")
	}
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	e.looks(2)
	mem := NewMemory()
	tm := testTiming
	tm.quiet = time.Hour
	run := func(now func() time.Time) (stop func(), count func(func() int) int) {
		srv := &served{mu: &sync.Mutex{}, p: e.plane, how: "absent"}
		s, err := New(Options{StateDir: e.stateDir, SyncDir: e.syncDir, TenantID: e.plane.tenant, Source: noAwaiter{srv}, Interval: never, Memory: mem})
		if err != nil {
			t.Fatal(err)
		}
		s.timing = tm
		if now != nil {
			s.now = now
		}
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})
		go func() {
			defer close(done)
			s.Run(ctx)
		}()
		var once sync.Once
		stop = func() {
			once.Do(func() {
				cancel()
				<-done
			})
		}
		t.Cleanup(stop)
		return stop, srv.count
	}
	e.write("personal/notes.md", "v2\n")
	stop, count := run(nil)
	// Run looks once at the start: that look finds the save.
	waitFor(t, "the first look", func() bool { return count(func() int { return len(e.plane.reports) }) >= 1 })
	stop()
	if n := count(func() int { return len(e.plane.published) }); n != 0 {
		t.Fatalf("published %d times within the quiet time", n)
	}
	_, count = run(func() time.Time { return time.Now().Add(3 * time.Hour) })
	waitFor(t, "the publication by the next Syncer", func() bool { return count(func() int { return len(e.plane.published) }) == 1 })
	if got := count(func() int {
		if e.plane.sentFiles(t, 0)["notes.md"] == "v2\n" {
			return 1
		}
		return 0
	}); got != 1 {
		t.Fatal("what was published is not the save")
	}
}
