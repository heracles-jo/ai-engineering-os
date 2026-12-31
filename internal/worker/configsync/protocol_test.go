//go:build darwin || linux

package configsync

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The record protocol of a directory level, end to end (ADR-037 "한 단계의
// 기록 규약"). Nobody but the Worker touches anything here. A revision
// that makes and removes directories is applied; the Worker is
// interrupted at every boundary of the run (every seam, and every flush
// of the journal's log), by a death, by an error, and by a stop of the
// machine, which also loses what the log held and was not flushed. Then
// the Worker starts again until nothing is left to do.
//
// What holds in every cell: the journal ends, within protoRuns starts;
// nothing waits and no path is marked; the staging directory is gone;
// the directory holds exactly what it held before, or exactly what the
// revision holds, as the record says; and no directory is left empty.
//
// The cells are not the cases that were reported: they are every
// boundary of each batch. The pairs of the ADR's table that only an
// interruption of the Worker reaches are reached here.

// protoRuns is within how many starts after the interrupted run the
// journal ends.
const protoRuns = 1

// protoBatch is a revision: the files before, and what changes.
type protoBatch struct {
	name string
	from map[string]string
	// changes in the order of the application: path, content after (""
	// for a removal).
	changes [][2]string
}

var protoBatches = []protoBatch{
	{"a directory emptied and filled again", map[string]string{"e/x.md": "A\n", "top.md": "t\n"},
		[][2]string{{"e/x.md", ""}, {"e/y.md", "B\n"}}},
	{"a nested directory emptied and filled again", map[string]string{"d/a/x.md": "A\n", "top.md": "t\n"},
		[][2]string{{"d/a/x.md", ""}, {"d/a/y.md", "B\n"}}},
	{"a file put, then the only other file of the directory removed", map[string]string{"e/x.md": "A\n", "top.md": "t\n"},
		[][2]string{{"e/a.md", "B\n"}, {"e/x.md", ""}}},
	{"a file named anew in a directory that stays", map[string]string{"d/x.md": "A\n", "d/keep.md": "k\n"},
		[][2]string{{"d/x.md", ""}, {"d/y.md", "A\n"}}},
	{"a nested directory made", map[string]string{"top.md": "t\n"},
		[][2]string{{"n/m/y.md", "B\n"}}},
	{"a nested directory emptied", map[string]string{"d/a/x.md": "A\n", "top.md": "t\n"},
		[][2]string{{"d/a/x.md", ""}}},
	{"the two files of a directory removed", map[string]string{"e/x.md": "A\n", "e/z.md": "C\n", "top.md": "t\n"},
		[][2]string{{"e/x.md", ""}, {"e/z.md", ""}}},
	{"two files into a new directory", map[string]string{"top.md": "t\n"},
		[][2]string{{"f/a.md", "B\n"}, {"f/b.md", "C\n"}}},
	{"a file replaced beside a directory emptied and filled again", map[string]string{"e/x.md": "A\n", "r.md": "A\n"},
		[][2]string{{"e/x.md", ""}, {"e/y.md", "B\n"}, {"r.md", "B\n"}}},
	{"a file moved to another directory", map[string]string{"p/x.md": "A\n", "top.md": "t\n"},
		[][2]string{{"p/x.md", ""}, {"q/x.md", "A\n"}}},
	// Several directories of one depth, whose makings and removals are
	// told together (makeWays, clearWays): an interruption between the
	// acts of one depth leaves several intents without an outcome, some
	// acted on and some not.
	{"three directories made, one of them nested", map[string]string{"top.md": "t\n"},
		[][2]string{{"a/x.md", "A\n"}, {"b/y.md", "B\n"}, {"c/d/z.md", "C\n"}}},
	{"three directories emptied, one of them nested", map[string]string{"a/x.md": "A\n", "b/y.md": "B\n", "c/d/z.md": "C\n", "top.md": "t\n"},
		[][2]string{{"a/x.md", ""}, {"b/y.md", ""}, {"c/d/z.md", ""}}},
	{"two directories emptied and two made", map[string]string{"p/x.md": "A\n", "q/y.md": "B\n", "top.md": "t\n"},
		[][2]string{{"p/x.md", ""}, {"q/y.md", ""}, {"r/x.md", "A\n"}, {"s/y.md", "B\n"}}},
}

// to is what the directory holds when the revision is applied.
func (b protoBatch) to() map[string]string {
	out := map[string]string{}
	for p, c := range b.from {
		out[p] = c
	}
	for _, c := range b.changes {
		if c[1] == "" {
			delete(out, c[0])
		} else {
			out[c[0]] = c[1]
		}
	}
	return out
}

// How the Worker is interrupted at a boundary.
const (
	protoDeath = "death"
	protoError = "an error"
	// protoStop is a stop of the machine: the process ends, and the log
	// holds only what was flushed.
	protoStop = "the machine stops"
)

// protoFault interrupts one run at its at-th boundary; at < 0 for a run
// that is not interrupted.
type protoFault struct {
	at  int
	how string
}

// protoEvent is one boundary of a run: a seam, or a flush of the log
// (step "flush"). In a run that is told to look (protoCell.looks), death
// and stop are what a death of the process and a stop of the machine there
// leave on the disk (protoCell.left).
type protoEvent struct {
	step, path  string
	death, stop string
}

// leaves is what an interruption as how at e leaves on the disk.
func (e protoEvent) leaves(how string) string {
	if how == protoStop {
		return e.stop
	}
	return e.death
}

// protoSeen are the disks a sweep has started from. A start knows nothing
// but the disk: where two interruptions leave the same (nothing was done
// between two boundaries, or a stop of the machine lost nothing), the
// start after one is the start after the other, and one is run.
type protoSeen map[string]bool

// again says that an interruption as how at e leaves what one before left.
// (An error does not end the run, and is never the same as another.)
func (s protoSeen) again(how string, e protoEvent) bool {
	if how == protoError {
		return false
	}
	left := e.leaves(how)
	if left == "" || s[left] {
		return left != ""
	}
	s[left] = true
	return false
}

// protoCell is one cell: a batch, in a directory of its own.
type protoCell struct {
	*wayCell
	b protoBatch
	// fails says the record of the revision cannot be written (the
	// application is undone by the run itself); put, that the journal is
	// a command's (Kind "put"), as desk.resolve writes it.
	fails, put bool
	// durable is how much of the log was flushed.
	durable int64
	// looks has each boundary say what an interruption there leaves.
	looks bool
	// runs are the boundaries of each run so far.
	runs [][]protoEvent
	// kept counts what a run kept aside.
	kept int
	// unbegun says the application did not begin: an error met it before
	// its staging directory was recorded.
	unbegun bool
	// mayStay are the levels a stop, or an error of that record, met
	// between the making of the directory and the record that it was
	// made, on the disk. The
	// directory has no identity before it is made, so the journal tells
	// none: the next start does not know the directory there for the
	// Worker's, and does not remove it. Where the application is then
	// undone, the directory stays, empty (ADR-037, the making of a
	// level; nothing is ever made in the staging directory to get its
	// name later: Codex R9-H1).
	mayStay map[string]bool
	// synced has the run flush what it writes in the directory (the
	// staged files, and the directories of its ending), as the Worker
	// does; the journal's log is not flushed in a cell.
	synced bool
}

func newProtoCell(t *testing.T, b protoBatch, fails, put bool) *protoCell {
	t.Helper()
	w := &wayCell{t: t, dir: t.TempDir(), state: t.TempDir()}
	unsyncedDirs.Store(w.state, true)
	t.Cleanup(func() { unsyncedDirs.Delete(w.state) })
	contents := map[string][]byte{}
	for rel, content := range b.from {
		full := filepath.Join(w.dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		contents[waySum(content)] = []byte(content)
	}
	for _, c := range b.changes {
		contents[waySum(c[1])] = []byte(c[1])
		w.changes = append(w.changes, change{Path: c[0], Before: waySum(b.from[c[0]]), After: waySum(c[1])})
	}
	w.content = func(s string) ([]byte, bool) { d, ok := contents[s]; return d, ok }
	l := ledger{Version: ledgerVersion, ScopeID: "s", Kind: "user", RevisionID: "r-from", GitCommit: "from"}
	if err := l.forged(w.state); err != nil {
		t.Fatal(err)
	}
	return &protoCell{wayCell: w, b: b, fails: fails, put: put}
}

// run runs one run of the Worker (the application first, then a start
// after a stop), interrupted as f says, and says whether the boundary of
// f was reached and whether a journal was there to take up.
//
// The directory is opened for the run and closed when it ends, as by a
// process that ends: a cell holds no descriptor between its runs or after
// them. A test makes thousands of cells before it ends, and a directory
// held open by each until then was more than a process may hold (the
// limit of a hosted macOS runner was met so).
func (c *protoCell) run(f protoFault) (hit, ran bool) {
	c.t.Helper()
	root, err := os.OpenRoot(c.dir)
	if err != nil {
		c.t.Fatal(err)
	}
	defer root.Close()
	first := len(c.runs) == 0
	var events []protoEvent
	logAt := filepath.Join(c.state, logFile)
	failed := false
	event := func(step, p string) error {
		n := len(events)
		e := protoEvent{step: step, path: p}
		if c.looks {
			e.death, e.stop = c.left()
		}
		events = append(events, e)
		if n == f.at {
			hit = true
			// The record that a directory was made is written right
			// after the making (the seam "note" after the seam "mkdir"):
			// interrupted there, it is not written. The records of the
			// makings of one depth are flushed together, so a stop of
			// the machine loses the record of every directory made since
			// the log was last flushed.
			if made := n - 1; made >= 0 && events[made].step == "mkdir" && step == "note" && p == events[made].path {
				c.stays(p)
			}
			for k := n - 1; f.how == protoStop && k >= 0 && events[k].step != "flush"; k-- {
				if events[k].step == "mkdir" {
					c.stays(events[k].path)
				}
			}
			switch f.how {
			case protoDeath:
				panic(crash{})
			case protoStop:
				// What was not flushed is not there after.
				if err := os.Truncate(logAt, c.durable); err != nil && !errors.Is(err, fs.ErrNotExist) {
					c.t.Fatal(err)
				}
				panic(crash{})
			}
			if first && !slicesHas(events[:n], "stage") {
				c.unbegun = true
			}
			return errors.New("the disk said no")
		}
		if step == "record" && c.fails && !failed {
			failed = true
			return errors.New("the record could not be written")
		}
		if step == "flush" {
			// The flush is made: what the log holds now is on the disk.
			if info, err := os.Stat(logAt); err == nil {
				c.durable = info.Size()
			}
		}
		return nil
	}
	logSyncFaults.Store(c.state, func() error { return event("flush", "") })
	defer logSyncFaults.Delete(c.state)
	defer func() { c.runs = append(c.runs, events) }()
	tr := tree{root: root, fault: event, unsynced: !c.synced, kept: func(n int) { c.kept += n }}
	l := c.record()
	switch {
	case !first:
		j, err := loadJournal(c.state)
		if err != nil {
			c.t.Fatalf("the journal: %v", err)
		}
		if j == nil {
			return hit, false
		}
		_ = c.guarded(func() error { return tr.recover(c.app(&l), j, j.ToCommit == l.GitCommit) })
	case c.put:
		// The steps of desk.resolve for a path the revision holds no
		// file at (manage.go).
		_ = c.guarded(func() error {
			j := &journal{Version: journalVersion, Kind: "put", FromCommit: l.GitCommit, ToCommit: l.GitCommit, ToRevision: l.RevisionID, Changes: c.changes}
			pl, log, err := tr.begun(application{dir: c.state, l: &l}, j)
			if err != nil {
				return err
			}
			// As desk.resolve: also when the run dies here.
			defer pl.close()
			defer log.close()
			err = pl.stage(c.changes, c.content)
			if err == nil {
				err = pl.commit(c.changes)
			}
			if err == nil {
				err = pl.durable(c.changes)
			}
			if err == nil {
				err = tr.conclude(pl, c.state, &l, nil, false)
			}
			log.close()
			pl.close()
			if err != nil {
				return tr.stopped(application{dir: c.state, l: &l}, err)
			}
			return nil
		})
	default:
		_ = c.guarded(func() error {
			j := &journal{Version: journalVersion, FromCommit: "from", ToCommit: "to", Changes: c.changes}
			return tr.apply(c.app(&l), j)
		})
	}
	return hit, true
}

// left is what a death of the process and a stop of the machine leave now
// (onDisk), the log whole, or as far as it was flushed.
func (c *protoCell) left() (death, stop string) {
	c.t.Helper()
	log, err := os.ReadFile(filepath.Join(c.state, logFile))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		c.t.Fatal(err)
	}
	flushed := log[:min(int64(len(log)), c.durable)]
	rest := onDisk(c.t, func(p string) bool { return p == filepath.Join(c.state, logFile) }, c.dir, c.state)
	return fmt.Sprintf("%s %x", rest, sha256.Sum256(log)), fmt.Sprintf("%s %x", rest, sha256.Sum256(flushed))
}

// onDisk is a digest of every name under the directories tops with what is
// there: its identity, when it was made (which a recovery judges by too:
// Codex R12-M2), its mode, and its content or where a link leads (but for
// the content of what except names, nil for none). It is compared within one test directory:
// where it is the same at two boundaries of a run, a Worker that starts
// after a stop at the one starts from what it finds after a stop at the
// other, and one of the two stops is run.
func onDisk(t *testing.T, except func(p string) bool, tops ...string) string {
	t.Helper()
	sum := sha256.New()
	for _, top := range tops {
		if err := filepath.WalkDir(top, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			info, err := os.Lstat(p)
			if err != nil {
				return err
			}
			born, err := bornNamed(p)
			if err != nil {
				return err
			}
			fmt.Fprintf(sum, "%q %s %s %s\n", p, info.Mode(), fileID(info), born)
			if info.Mode()&fs.ModeSymlink != 0 {
				to, err := os.Readlink(p)
				fmt.Fprintf(sum, "%q\n", to)
				return err
			}
			if !info.Mode().IsRegular() || (except != nil && except(p)) {
				return nil
			}
			data, err := os.ReadFile(p)
			fmt.Fprintf(sum, "%d %x\n", len(data), sha256.Sum256(data))
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	return fmt.Sprintf("%x", sum.Sum(nil))
}

// tree is what the directory holds: its files, and its directories that
// are empty; the hidden directories of the Worker apart.
func (c *protoCell) tree() (files map[string]string, empty []string, hidden []string) {
	c.t.Helper()
	files = map[string]string{}
	err := filepath.WalkDir(c.dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(c.dir, p)
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if top := strings.Split(rel, "/")[0]; top == tmpDir || top == asideDir {
			if !tookAway(rel) && (rel != asideDir || keptElse(c.dir)) {
				hidden = append(hidden, rel)
			}
			return nil
		}
		if d.IsDir() {
			entries, err := os.ReadDir(p)
			if err != nil {
				return err
			}
			if len(entries) == 0 {
				empty = append(empty, rel)
			}
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		files[rel] = string(data)
		return nil
	})
	if err != nil {
		c.t.Fatal(err)
	}
	return files, empty, hidden
}

func slicesHas(events []protoEvent, step string) bool {
	for _, e := range events {
		if e.step == step {
			return true
		}
	}
	return false
}

func protoSame(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if got, ok := b[k]; !ok || got != v {
			return false
		}
	}
	return true
}

// quiet starts the Worker again until no journal is left, and holds the
// cell against what holds in every cell.
func (c *protoCell) quiet(where string) (starts int) {
	t := c.t
	t.Helper()
	for c.journal() && starts < protoRuns+3 {
		c.run(protoFault{at: -1})
		starts++
	}
	if c.journal() {
		t.Errorf("%s: nobody touched anything, and the journal still stays after %d starts", where, starts)
		return starts
	}
	if starts > protoRuns {
		t.Errorf("%s: the journal ended only after %d starts; want %d at most", where, starts, protoRuns)
	}
	l := c.record()
	if len(l.Uncertain) != 0 {
		t.Errorf("%s: nobody touched anything, and paths are marked: %v", where, l.Uncertain)
	}
	files, empty, hidden := c.tree()
	for _, h := range hidden {
		// (An application that could not record the staging directory
		// it made does not begin, and leaves that directory, empty, for
		// the next application to sweep: tree.begin, not this protocol.)
		if (h == tmpDir && !c.unbegun) || strings.HasPrefix(h, tmpDir+"/") {
			t.Errorf("%s: the staging directory is left: %s", where, h)
			break
		}
	}
	want := c.b.from
	switch {
	case c.put:
		// A command's journal: each file is removed or is not.
		for p, content := range files {
			if c.b.from[p] != content {
				t.Errorf("%s: %s holds %q; it held %q before", where, p, content, c.b.from[p])
			}
		}
		for p := range c.b.from {
			if _, there := files[p]; !there && c.b.to()[p] != "" {
				t.Errorf("%s: %s is gone, and the command did not remove it", where, p)
			}
		}
		return starts
	case l.GitCommit == "to":
		want = c.b.to()
	}
	if !protoSame(files, want) {
		t.Errorf("%s: the record names the revision %q, and the directory holds %v; want %v", where, l.GitCommit, files, want)
	}
	for _, level := range empty {
		if !c.mayStay[level] {
			t.Errorf("%s: directories are left empty: %v (a stop between a making and its record: %v)", where, empty, c.mayStay)
			break
		}
	}
	return starts
}

// stays notes that the directory level may stay, empty.
func (c *protoCell) stays(level string) {
	if c.mayStay == nil {
		c.mayStay = map[string]bool{}
	}
	c.mayStay[level] = true
}

func (e protoEvent) String() string { return strings.TrimSpace(e.step + " " + e.path) }

// TestTheDirectoryProtocolEndsByItself: every batch × the record of the
// revision written or not (then: every boundary after it, where the
// Worker undoes) × every boundary of the run × how the Worker is
// interrupted there.
func TestTheDirectoryProtocolEndsByItself(t *testing.T) {
	t.Parallel()
	for _, b := range protoBatches {
		for _, fails := range []bool{false, true} {
			name := b.name
			if fails {
				name += ", the record fails"
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				// The run nobody interrupts gives the boundaries.
				whole := newProtoCell(t, b, fails, false)
				whole.looks = true
				whole.run(protoFault{at: -1})
				whole.quiet("not interrupted")
				events := whole.runs[0]
				if len(events) == 0 {
					t.Fatal("the run has no boundary: the test does not run what it names")
				}
				starts, cells, seen := map[int]int{}, 0, protoSeen{}
				failed := !fails
				for at, e := range events {
					if !failed {
						// Up to the record that fails the run is the one
						// that is not told so, and is swept there.
						failed = e.step == "record"
						continue
					}
					for _, how := range []string{protoDeath, protoError, protoStop} {
						if seen.again(how, e) {
							continue
						}
						cells++
						c := newProtoCell(t, b, fails, false)
						where := fmt.Sprintf("%s at boundary %d (%s)", how, at, e)
						if hit, _ := c.run(protoFault{at, how}); !hit {
							t.Errorf("%s: the boundary was not reached: the run is not the same each time", where)
							continue
						}
						starts[c.quiet(where)]++
					}
				}
				if cells == 0 {
					t.Error("no boundary was interrupted: the test does not run what it names")
				}
				t.Logf("%d boundaries, %d cells; starts needed until the journal ended: %v", len(events), cells, starts)
			})
		}
	}
}

// TestTheDirectoryProtocolEndsAfterASecondStop: the batch that empties a
// directory in another and fills it again, and the one that empties two
// and makes two (several intents of one depth without an outcome),
// stopped at every boundary, and the start after that stopped again at
// every boundary of its own.
func TestTheDirectoryProtocolEndsAfterASecondStop(t *testing.T) {
	t.Parallel()
	for _, b := range []protoBatch{protoBatches[1], protoBatches[len(protoBatches)-1]} {
		for _, how := range []string{protoDeath, protoStop} {
			t.Run(b.name+", "+how, func(t *testing.T) {
				t.Parallel()
				whole := newProtoCell(t, b, false, false)
				whole.looks = true
				whole.run(protoFault{at: -1})
				cells, first := 0, protoSeen{}
				for at, e := range whole.runs[0] {
					if first.again(how, e) {
						continue
					}
					// The start after the first stop gives its boundaries.
					once := newProtoCell(t, b, false, false)
					once.run(protoFault{at, how})
					once.looks = true
					if _, ran := once.run(protoFault{at: -1}); !ran {
						continue
					}
					second := protoSeen{}
					for then, e2 := range once.runs[1] {
						if second.again(how, e2) || how == protoStop && e.stop == e.death && e2.stop == e2.death {
							// (The last: both stops lose nothing, and the two
							// deaths there are run.)
							continue
						}
						c := newProtoCell(t, b, false, false)
						c.run(protoFault{at, how})
						where := fmt.Sprintf("%s at boundary %d (%s), then at boundary %d of the start after (%s)", how, at, e, then, e2)
						if hit, _ := c.run(protoFault{then, how}); !hit {
							t.Errorf("%s: the boundary was not reached", where)
							continue
						}
						c.quiet(where)
						cells++
					}
				}
				t.Logf("%d cells", cells)
			})
		}
	}
}

// TestACommandsJournalEndsByItself: the journal of a command that
// removes a file (desk.resolve, for a path the revision holds no file
// at), interrupted at every boundary. The file is removed or it is not;
// the journal ends and nothing waits.
func TestACommandsJournalEndsByItself(t *testing.T) {
	t.Parallel()
	for _, b := range []protoBatch{protoBatches[5], {"the only file of a directory removed", map[string]string{"e/x.md": "A\n", "top.md": "t\n"}, [][2]string{{"e/x.md", ""}}}} {
		t.Run(b.name, func(t *testing.T) {
			t.Parallel()
			whole := newProtoCell(t, b, false, true)
			whole.looks = true
			whole.run(protoFault{at: -1})
			whole.quiet("not interrupted")
			if files, empty, _ := whole.tree(); len(empty) != 0 || !protoSame(files, b.to()) {
				t.Errorf("not interrupted: the directory holds %v, empty %v; want %v and none", files, empty, b.to())
			}
			seen := protoSeen{}
			for at, e := range whole.runs[0] {
				for _, how := range []string{protoDeath, protoError, protoStop} {
					if seen.again(how, e) {
						continue
					}
					c := newProtoCell(t, b, false, true)
					where := fmt.Sprintf("%s at boundary %d (%s)", how, at, e)
					if hit, _ := c.run(protoFault{at, how}); !hit {
						t.Errorf("%s: the boundary was not reached", where)
						continue
					}
					c.quiet(where)
				}
			}
		})
	}
}
