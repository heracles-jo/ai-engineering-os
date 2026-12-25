//go:build darwin || linux

package configsync

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The directories on the way to a path (ADR-037 W1–W6), tested against
// the invariants and not against one reported case: an operation of a
// revision × the boundary at which somebody changes a directory on the
// way × which level changes and how × whether the Worker goes on, gets
// an error, or dies there.

// The path every cell changes, its directory, and the one above.
const (
	wayPath   = "d/sub/a.md"
	wayParent = "d/sub"
	wayTop    = "d"
)

// wayOp is what the second revision does at wayPath.
type wayOp struct {
	name          string
	before, after string
}

var wayOps = []wayOp{
	{"replace", "A\n", "B\n"},
	{"create", "", "B\n"},
	{"remove", "A\n", ""},
}

// wayChange is what somebody does to a directory on the way, and how it
// is put right again (back).
type wayChange struct {
	name string
	// swapped is the directory put in the place of another, "" where the
	// level is left missing.
	swapped  string
	do, back func(dir string) error
}

var wayChanges = []wayChange{
	{
		// The level above the path's directory is moved aside and made
		// anew; the path's directory itself is moved back under it,
		// unchanged, with what is in it.
		name: "the level above made anew, the directory kept", swapped: wayTop,
		do: func(dir string) error {
			return errors.Join(
				os.Rename(filepath.Join(dir, "d"), filepath.Join(dir, "d-away")),
				os.Mkdir(filepath.Join(dir, "d"), 0o755),
				os.Rename(filepath.Join(dir, "d-away", "sub"), filepath.Join(dir, "d", "sub")))
		},
		back: func(dir string) error {
			return errors.Join(
				os.Rename(filepath.Join(dir, "d", "sub"), filepath.Join(dir, "d-away", "sub")),
				os.Remove(filepath.Join(dir, "d")),
				os.Rename(filepath.Join(dir, "d-away"), filepath.Join(dir, "d")))
		},
	},
	{
		name: "the directory made anew", swapped: wayParent,
		do: func(dir string) error {
			return errors.Join(
				os.Rename(filepath.Join(dir, "d", "sub"), filepath.Join(dir, "d", "sub-away")),
				os.Mkdir(filepath.Join(dir, "d", "sub"), 0o755))
		},
		back: func(dir string) error {
			return errors.Join(
				os.Remove(filepath.Join(dir, "d", "sub")),
				os.Rename(filepath.Join(dir, "d", "sub-away"), filepath.Join(dir, "d", "sub")))
		},
	},
	{
		name: "the level above moved away",
		do: func(dir string) error {
			return os.Rename(filepath.Join(dir, "d"), filepath.Join(dir, "d-away"))
		},
		back: func(dir string) error {
			return os.Rename(filepath.Join(dir, "d-away"), filepath.Join(dir, "d"))
		},
	},
}

// wayAt is a boundary of the application (the n-th time the seam is asked
// with step for wayPath), undo after the record of the revision failed.
type wayAt struct {
	name string
	step string
	n    int
	undo bool
	// concluded says the Worker has concluded what its move did when the
	// boundary is reached: a change from then on is a later change.
	concluded bool
}

var wayAts = []wayAt{
	{name: "place", step: "place", n: 1},
	{name: "rename", step: "rename", n: 1},
	{name: "after", step: "after", n: 1},
	{name: "held", step: "held", n: 1, concluded: true},
	{name: "record", step: "record", n: 1, concluded: true},
	{name: "record fails", step: "record", n: 1, undo: true},
	{name: "undo", step: "undo", n: 1, undo: true},
	{name: "undo rename", step: "rename", n: 2, undo: true},
	{name: "undo after", step: "after", n: 2, undo: true},
}

// How the Worker meets the boundary.
const (
	wayGoesOn = "goes on"
	wayError  = "an error"
	wayDeath  = "death"
)

// holdsAnywhere says whether a file under dir (hidden directories too)
// holds content.
func holdsAnywhere(t *testing.T, dir, content string) bool {
	t.Helper()
	found := false
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		if data, rerr := os.ReadFile(p); rerr == nil && string(data) == content {
			found = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// fileHoldsOrNone is what the file at rel under dir holds, "" where none.
func fileHoldsOrNone(dir, rel string) string {
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
	if err != nil {
		return ""
	}
	return string(data)
}

// wayCell is one cell: the placement and its recovery as the Worker runs
// them (tree.apply, tree.recover), with the journal and the record on
// disk, as the matrix runs them.
type wayCell struct {
	t          *testing.T
	op         wayOp
	dir, state string
	root       *os.Root
	content    func(string) ([]byte, bool)
	changes    []change
	// reached says the boundary of the cell was passed; swapped is the
	// directory somebody made there.
	reached bool
	swapped uint64
	// applied says the record named the revision after some run.
	applied bool
}

func waySum(s string) string {
	if s == "" {
		return absent
	}
	return sha256Hex([]byte(s))
}

func newWayCell(t *testing.T, op wayOp) *wayCell {
	t.Helper()
	c := &wayCell{t: t, op: op, dir: t.TempDir(), state: t.TempDir()}
	unsyncedDirs.Store(c.state, true)
	t.Cleanup(func() { unsyncedDirs.Delete(c.state) })
	files := map[string]string{"d/sub/b.md": "b\n", "top.md": "t\n"}
	if op.before != "" {
		files[wayPath] = op.before
	}
	for rel, content := range files {
		full := filepath.Join(c.dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	contents := map[string][]byte{waySum("A\n"): []byte("A\n"), waySum("B\n"): []byte("B\n")}
	c.content = func(s string) ([]byte, bool) { d, ok := contents[s]; return d, ok }
	c.changes = []change{{Path: wayPath, Before: waySum(op.before), After: waySum(op.after)}}
	l := ledger{Version: ledgerVersion, ScopeID: "s", Kind: "user", RevisionID: "r-from", GitCommit: "from"}
	if err := l.save(c.state); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(c.dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	c.root = root
	return c
}

func (c *wayCell) app(l *ledger) application {
	return application{
		dir: c.state, l: l, content: c.content,
		undo: func(p *placer) error { p.old = c.content; return p.undo() },
		record: func() error {
			next := l.carry()
			next.RevisionID, next.GitCommit = "r-to", "to"
			return next.save(c.state)
		},
	}
}

// guarded runs f, which a crash of the seam ends as a stop does.
func (c *wayCell) guarded(f func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			if _, ours := r.(crash); !ours {
				panic(r)
			}
			err = errStop
		}
		if c.record().GitCommit == "to" {
			c.applied = true
		}
	}()
	return f()
}

func (c *wayCell) record() ledger {
	c.t.Helper()
	var l ledger
	if _, err := readJSON(filepath.Join(c.state, ledgerFile), &l); err != nil {
		c.t.Fatal(err)
	}
	return l
}

// apply applies the revision, the seam at fault.
func (c *wayCell) apply(fault func(step, p string) error) error {
	l := c.record()
	tr := tree{root: c.root, fault: fault, unsynced: true}
	return c.guarded(func() error {
		j := &journal{Version: journalVersion, FromCommit: "from", ToCommit: "to", Changes: c.changes}
		return tr.apply(c.app(&l), j)
	})
}

// restart takes the journal up, if one is left, as a Worker started again
// does, and says whether one was.
func (c *wayCell) restart(fault func(step, p string) error) (bool, error) {
	c.t.Helper()
	j, err := loadJournal(c.state)
	if err != nil {
		c.t.Fatalf("the journal: %v", err)
	}
	if j == nil {
		return false, nil
	}
	l := c.record()
	tr := tree{root: c.root, fault: fault, unsynced: true}
	return true, c.guarded(func() error {
		return tr.recover(c.app(&l), j, j.ToCommit == l.GitCommit)
	})
}

func (c *wayCell) journal() bool {
	c.t.Helper()
	j, err := loadJournal(c.state)
	if err != nil {
		c.t.Fatalf("the journal: %v", err)
	}
	return j != nil
}

// check holds the cell against the invariants; when says where.
func (c *wayCell) check(change wayChange, when string) {
	t := c.t
	t.Helper()
	l := c.record()
	journal := c.journal()
	_, marked := l.Uncertain[wayPath]
	at := fileHoldsOrNone(c.dir, wayPath)
	// No loss: what the path held before is somewhere (the path, the
	// directory moved away, the staging directory, the kept directory)
	// while the revision is not applied.
	if c.op.before != "" && !c.applied && !holdsAnywhere(t, c.dir, c.op.before) {
		t.Errorf("%s: the content the path held before is nowhere (journal %v, marked %v)", when, journal, marked)
	}
	// No leak: the Worker's file of a revision that is not applied is
	// never left at the path with the journal gone and the path not
	// waiting: the next look would publish it as the user's.
	if c.op.after != "" && !c.applied && !journal && !marked && at == c.op.after {
		t.Errorf("%s: the revision's file is at the path, the revision is not applied, the journal is gone and the path does not wait", when)
	}
	// No removal invented: a path that held a file, in a revision that is
	// not applied, does not end empty with the journal gone and the path
	// not waiting: the next look would publish a removal.
	if c.op.before != "" && !c.applied && !journal && !marked && at == "" && fileHoldsOrNone(c.dir, "d-away/sub/a.md") == "" && fileHoldsOrNone(c.dir, "d/sub-away/a.md") == "" {
		t.Errorf("%s: the path is empty, the revision is not applied, the journal is gone and the path does not wait", when)
	}
	// Waiting is whole: a journal that stays, stays with the path marked.
	if journal && !marked {
		t.Errorf("%s: the journal stays and the path is not marked", when)
	}
	// Somebody else's directory is not removed, and none is made where
	// one was moved away.
	if change.swapped != "" && c.swapped != 0 && when != "put right" {
		if got := dirIno(t, filepath.Join(c.dir, filepath.FromSlash(change.swapped))); got != c.swapped {
			t.Errorf("%s: the directory somebody made at %s is gone or another (inode %d, was %d)", when, change.swapped, got, c.swapped)
		}
	}
	if change.swapped == "" && when != "put right" && c.reached {
		if _, err := os.Lstat(filepath.Join(c.dir, "d")); err == nil && journal {
			t.Errorf("%s: a directory was made where one was moved away, while the path waits", when)
		}
	}
}

// TestTheWayInvariants runs every cell: the application in which somebody
// changes a directory on the way at the boundary, then (the directory
// left as changed) restarts, then the directory put right and restarts
// again. The invariants hold after each (ADR-037 W1–W5).
func TestTheWayInvariants(t *testing.T) {
	t.Parallel()
	for _, op := range wayOps {
		for _, change := range wayChanges {
			for _, at := range wayAts {
				for _, how := range []string{wayGoesOn, wayError, wayDeath} {
					if at.step == "record" && how != wayGoesOn {
						continue // the record's own failure is the row "record fails"
					}
					if at.undo && how == wayError {
						continue
					}
					name := strings.Join([]string{op.name, change.name, at.name, how}, "/")
					t.Run(name, func(t *testing.T) {
						t.Parallel()
						runWayCell(t, op, change, at, how)
					})
				}
			}
		}
	}
}

func runWayCell(t *testing.T, op wayOp, change wayChange, at wayAt, how string) {
	c := newWayCell(t, op)
	seen := map[string]int{}
	failed := false
	fault := func(step, p string) error {
		if step == "record" && at.undo && !failed {
			failed = true
			if at.step != "record" {
				return errors.New("the record could not be written")
			}
		}
		if (p != wayPath && step != "record") || c.reached {
			return nil
		}
		seen[step]++
		if step != at.step || seen[step] != at.n {
			return nil
		}
		c.reached = true
		if err := change.do(c.dir); err != nil {
			t.Fatalf("the change of the directory: %v", err)
		}
		if change.swapped != "" {
			c.swapped = dirIno(t, filepath.Join(c.dir, filepath.FromSlash(change.swapped)))
		}
		switch {
		case how == wayDeath:
			panic(crash{})
		case how == wayError, at.step == "record" && at.undo:
			return errors.New("the disk said no")
		}
		return nil
	}
	_ = c.apply(fault)
	if !c.reached {
		// The operation has no such boundary (a removal exchanges
		// nothing; an application that was refused has no undo move).
		t.Skipf("the boundary %s was not reached", at.name)
	}
	if how != wayDeath {
		// The application the change met is not the one recorded, unless
		// the Worker had concluded its move before the change.
		if !at.concluded && c.applied {
			t.Errorf("the revision is recorded as applied, though a directory on the way changed at %s", at.name)
		}
		c.check(change, "after the run")
	}
	// Restarts, the directory left as somebody changed it.
	for range 3 {
		if _, err := c.restart(nil); err != nil && !c.journal() {
			t.Errorf("a restart failed and left no journal: %v", err)
		}
	}
	c.check(change, "after the restarts")
	if !c.journal() {
		return
	}
	// The directory is put right: the journal that waited is taken up
	// and ends, and the path, which waited, is marked.
	if err := change.back(c.dir); err != nil {
		t.Fatalf("a journal waited, and the directory cannot be put right: %v", err)
	}
	var last error
	for range 2 {
		_, last = c.restart(nil)
	}
	c.check(change, "put right")
	if c.journal() {
		t.Errorf("the directory is back, and the journal still stays: %v", last)
	}
	if _, marked := c.record().Uncertain[wayPath]; !marked {
		t.Errorf("the path waited for its directory, and is not marked after")
	}
	if !c.applied {
		if got := fileHoldsOrNone(c.dir, wayPath); got != op.before {
			t.Errorf("the application is undone, and the path holds %q; it held %q before", got, op.before)
		}
	}
}

// wayOne is a cell of one change at one path, with the files given.
func wayOne(t *testing.T, files map[string]string, c change) *wayCell {
	t.Helper()
	cell := &wayCell{t: t, dir: t.TempDir(), state: t.TempDir()}
	unsyncedDirs.Store(cell.state, true)
	t.Cleanup(func() { unsyncedDirs.Delete(cell.state) })
	for rel, content := range files {
		full := filepath.Join(cell.dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	contents := map[string][]byte{waySum("A\n"): []byte("A\n"), waySum("B\n"): []byte("B\n")}
	cell.content = func(s string) ([]byte, bool) { d, ok := contents[s]; return d, ok }
	cell.changes = []change{c}
	l := ledger{Version: ledgerVersion, ScopeID: "s", Kind: "user", RevisionID: "r-from", GitCommit: "from"}
	if err := l.save(cell.state); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(cell.dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	cell.root = root
	return cell
}

// W5, removal. The removal of the last file of a directory empties it,
// and the Worker removes the directory. In the instant between its look
// at the directory and the removal (the record of the removal: the seam
// "note"), somebody moves the directory away and makes another, empty,
// in its place; or puts a file in it. The directory that is there then is
// not removed in either case, and nothing of it is kept aside.
func TestADirectoryPutThereInTheInstantOfItsRemovalStays(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"another directory", "a file put in it"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			c := wayOne(t, map[string]string{"e/x.md": "A\n", "top.md": "t\n"}, change{Path: "e/x.md", Before: waySum("A\n"), After: absent})
			e := filepath.Join(c.dir, "e")
			var there uint64
			err := c.apply(func(step, p string) error {
				if step != "note" || p != "e" || there != 0 {
					return nil
				}
				if how == "another directory" {
					there = replaceDir(t, e)
					return nil
				}
				there = dirIno(t, e)
				return os.WriteFile(filepath.Join(e, "new.md"), []byte("n\n"), 0o644)
			})
			if there == 0 {
				t.Fatalf("no removal of the directory was recorded: the test does not run what it names (%v)", err)
			}
			if got := dirIno(t, e); got != there {
				t.Fatalf("the directory that was there in that instant is gone or another (inode %d, was %d)", got, there)
			}
			if how == "a file put in it" && fileHoldsOrNone(c.dir, "e/new.md") != "n\n" {
				t.Fatal("the file put in the directory is gone")
			}
			if how == "another directory" {
				if _, err := os.Lstat(e + "-away"); err != nil {
					t.Fatalf("the directory moved away: %v", err)
				}
			}
			for _, hidden := range []string{tmpDir, asideDir} {
				if _, err := os.Lstat(filepath.Join(c.dir, hidden)); err == nil {
					t.Errorf("%s is left", hidden)
				}
			}
			if c.journal() {
				t.Errorf("the journal is left: %v", err)
			}
		})
	}
}

// W5, making. The Worker makes the directory of a new file. In the
// instant between the making and the directory's getting its name (the
// seam "mkdir"), somebody makes a directory at the name, empty or with a
// file in it. That directory is not replaced: it is the one the Worker
// looks at then, and the new file goes into it. The directory the Worker
// made never had the name, and does not stay.
func TestADirectoryMadeThereInTheInstantOfItsMakingIsNotReplaced(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"empty", "with a file"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			c := wayOne(t, map[string]string{"top.md": "t\n"}, change{Path: "f/y.md", Before: absent, After: waySum("B\n")})
			f := filepath.Join(c.dir, "f")
			var there uint64
			err := c.apply(func(step, p string) error {
				if step != "mkdir" || p != "f" || there != 0 {
					return nil
				}
				if err := os.Mkdir(f, 0o755); err != nil {
					return err
				}
				there = dirIno(t, f)
				if how == "empty" {
					return nil
				}
				return os.WriteFile(filepath.Join(f, "user.md"), []byte("u\n"), 0o644)
			})
			if there == 0 {
				t.Fatalf("no directory was made: the test does not run what it names (%v)", err)
			}
			if got := dirIno(t, f); got != there {
				t.Fatalf("the directory somebody made is gone or another (inode %d, was %d)", got, there)
			}
			if how != "empty" && fileHoldsOrNone(c.dir, "f/user.md") != "u\n" {
				t.Fatal("the file in the directory somebody made is gone")
			}
			if err != nil || !c.applied || fileHoldsOrNone(c.dir, "f/y.md") != "B\n" {
				t.Fatalf("the revision is not applied into the directory that is there: %v", err)
			}
			for _, hidden := range []string{tmpDir, asideDir} {
				if _, err := os.Lstat(filepath.Join(c.dir, hidden)); err == nil {
					t.Errorf("%s is left", hidden)
				}
			}
			if c.journal() {
				t.Fatal("the journal is left")
			}
		})
	}
}

// W5, making: what gets the name of a level is the directory the Worker
// made and holds. In the instant between the making and the move (the
// seam "mkdir"), the directory at its name in the staging directory is
// exchanged for another, with a file in it. That one does not become a
// directory of the scope: it is not moved, stays in the staging directory
// and is kept as what is not known, and the Worker makes the level again.
//
// (Another program acting inside the staging directory is row 12 of the
// fault model, whose answer is awaited. This pins what the code does now
// in that event, not an answer to it.)
func TestWhatGetsTheNameOfALevelIsTheDirectoryTheWorkerMade(t *testing.T) {
	t.Parallel()
	c := wayOne(t, map[string]string{"top.md": "t\n"}, change{Path: "f/y.md", Before: absent, After: waySum("B\n")})
	done := false
	err := c.apply(func(step, p string) error {
		if step != "mkdir" || p != "f" || done {
			return nil
		}
		entries, err := os.ReadDir(filepath.Join(c.dir, tmpDir))
		if err != nil {
			return err
		}
		for _, e := range entries {
			if !strings.HasPrefix(e.Name(), "dir-") {
				continue
			}
			at := filepath.Join(c.dir, tmpDir, e.Name())
			if err := os.Rename(at, filepath.Join(c.dir, tmpDir, "moved-away")); err != nil {
				return err
			}
			if err := os.Mkdir(at, 0o755); err != nil {
				return err
			}
			done = true
			return os.WriteFile(filepath.Join(at, "other.md"), []byte("o\n"), 0o644)
		}
		return nil
	})
	if !done {
		t.Fatalf("nothing was exchanged: the test does not run what it names (%v)", err)
	}
	if fileHoldsOrNone(c.dir, "f/other.md") != "" {
		t.Fatal("a directory that was not the Worker's got the name of a directory of the scope")
	}
	if err != nil || !c.applied || fileHoldsOrNone(c.dir, "f/y.md") != "B\n" {
		t.Fatalf("the revision is not applied: %v", err)
	}
	if !holdsAnywhere(t, c.dir, "o\n") {
		t.Fatal("the file of the directory that was put in the staging directory is gone")
	}
	if c.journal() {
		t.Fatal("the journal is left")
	}
}

// W4. A path that waits for its way keeps the journal, whatever else the
// run that found it so returns: the journal's staying is said by the
// step, in the one place that says it (unfinished).
func TestAPathThatWaitsForItsWayKeepsTheJournal(t *testing.T) {
	t.Parallel()
	p := &placer{j: &journal{Steps: map[string]*step{"d/a.md": {Placed: &object{ID: "1:1", Sum: "s"}}}}}
	if p.unfinished() {
		t.Fatal("a file placed, with nothing else to do, keeps the journal")
	}
	p.j.Steps["d/a.md"].Unproven = true
	if !p.unfinished() {
		t.Fatal("a path that waits for its way does not keep the journal")
	}
}

// W1. The last record of a level decides. An identity the Worker made a
// directory with and then removed is no proof of a directory that has it
// later (an inode used again): no move of an application goes there. An
// undoing goes into what took the place of a directory the Worker
// removed. With no record, only the directory looked at is known; and a
// step looked at nothing knows no other directory by a record of another
// level.
func TestTheLastRecordOfADirectoryDecides(t *testing.T) {
	t.Parallel()
	p := &placer{j: &journal{}}
	ways := []string{"1:10", "1:11"}
	for _, c := range []struct {
		name       string
		dirs       []dirEvent
		id         string
		back, want bool
	}{
		{"looked at, no record", nil, "1:10", false, true},
		{"another than the one looked at", nil, "1:99", false, false},
		{"another than the one looked at, for an undoing", nil, "1:99", true, false},
		{"made by the Worker", []dirEvent{{Path: "d", ID: "1:20", Made: true}}, "1:20", false, true},
		{"the one looked at, after the Worker made another", []dirEvent{{Path: "d", ID: "1:20", Made: true}}, "1:10", false, false},
		{"made and removed, the identity used again", []dirEvent{{Path: "d", ID: "1:20", Made: true}, {Path: "d", ID: "1:20"}}, "1:20", false, false},
		{"looked at and removed, the identity used again", []dirEvent{{Path: "d", ID: "1:10"}}, "1:10", false, false},
		{"removed, what took its place, for an undoing", []dirEvent{{Path: "d", ID: "1:10"}}, "1:77", true, true},
		{"removed and made again", []dirEvent{{Path: "d", ID: "1:10"}, {Path: "d", ID: "1:30", Made: true}}, "1:30", false, true},
		{"removed and made again, the first identity", []dirEvent{{Path: "d", ID: "1:10"}, {Path: "d", ID: "1:30", Made: true}}, "1:10", true, false},
		{"a record of another level", []dirEvent{{Path: "d/sub", ID: "1:20", Made: true}}, "1:20", false, false},
		{"no identity on this system", nil, "", false, true},
	} {
		p.j.Dirs, p.lastDir, p.lastN = c.dirs, nil, 0
		if got := p.knows(ways, 0, "d", c.id, c.back); got != c.want {
			t.Errorf("%s: known %v, want %v", c.name, got, c.want)
		}
	}
}
