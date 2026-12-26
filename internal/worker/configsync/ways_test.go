//go:build darwin || linux

package configsync

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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
	// A level that is no directory any more (fault-model row 18 names the
	// link first): replaced by a link to where it went, and by a file.
	{
		name: "the level above replaced by a link to where it went", swapped: wayTop,
		do: func(dir string) error {
			return errors.Join(
				os.Rename(filepath.Join(dir, "d"), filepath.Join(dir, "d-away")),
				os.Symlink("d-away", filepath.Join(dir, "d")))
		},
		back: func(dir string) error {
			return errors.Join(
				os.Remove(filepath.Join(dir, "d")),
				os.Rename(filepath.Join(dir, "d-away"), filepath.Join(dir, "d")))
		},
	},
	{
		name: "the directory replaced by a link to where it went", swapped: wayParent,
		do: func(dir string) error {
			return errors.Join(
				os.Rename(filepath.Join(dir, "d", "sub"), filepath.Join(dir, "d", "sub-away")),
				os.Symlink("sub-away", filepath.Join(dir, "d", "sub")))
		},
		back: func(dir string) error {
			return errors.Join(
				os.Remove(filepath.Join(dir, "d", "sub")),
				os.Rename(filepath.Join(dir, "d", "sub-away"), filepath.Join(dir, "d", "sub")))
		},
	},
	{
		name: "the level above replaced by a file", swapped: wayTop,
		do: func(dir string) error {
			return errors.Join(
				os.Rename(filepath.Join(dir, "d"), filepath.Join(dir, "d-away")),
				os.WriteFile(filepath.Join(dir, "d"), []byte("f\n"), 0o644))
		},
		back: func(dir string) error {
			return errors.Join(
				os.Remove(filepath.Join(dir, "d")),
				os.Rename(filepath.Join(dir, "d-away"), filepath.Join(dir, "d")))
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
	// users is the directory that holds a file of the user's the
	// revision does not touch (d/sub, with b.md), where the cell has one.
	users uint64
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
	c.users = dirIno(t, filepath.Join(c.dir, "d", "sub"))
	return c
}

// usersDirectoryStands holds the cell against the condition of owner
// decision 29, item 9: a directory of the user's with content is never
// removed and never moved by the Worker. The directory that held b.md
// when the cell began is the same directory still (its inode), holds the
// file still, and is under a name somebody else gave it: where it was, or
// where the change of the cell moved it. It is in neither of the Worker's
// own directories.
func (c *wayCell) usersDirectoryStands(when string) {
	c.t.Helper()
	if c.users == 0 {
		return
	}
	for _, at := range []string{"d/sub", "d-away/sub", "d/sub-away"} {
		full := filepath.Join(c.dir, filepath.FromSlash(at))
		if dirIno(c.t, full) == c.users {
			if got := fileHoldsOrNone(c.dir, at+"/b.md"); got != "b\n" {
				c.t.Errorf("%s: the user's directory is at %s, and its file b.md holds %q", when, at, got)
			}
			return
		}
	}
	c.t.Errorf("%s: the user's directory with a file in it is at none of the names it was given: removed, or moved by the Worker (%v)", when, everything(c.t, c.dir))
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
			died()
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
	c.usersDirectoryStands(when)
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
	// Applied is whole: the file of a revision recorded as applied is
	// there: at the path, or in the directory somebody moved away after
	// the Worker put it there.
	if c.op.after != "" && c.applied && !holdsAnywhere(t, c.dir, c.op.after) {
		t.Errorf("%s: the revision is recorded as applied, and its file is nowhere", when)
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
// at the directory and the removal (the seam "rmdir": the intent is on
// the disk, the removal is next), somebody moves the directory away and
// makes another, empty, in its place; or puts a file in it. The directory
// that is there then is not removed in either case, and nothing of it is
// kept aside. With a file put in it, the directory is the one the Worker
// knows and only stays: the revision is applied. With another directory
// there, the one the Worker knows was moved away: the path waits for it,
// as it does when the same happens an instant earlier.
func TestADirectoryPutThereInTheInstantOfItsRemovalStays(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"another directory", "a file put in it"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			c := wayOne(t, map[string]string{"e/x.md": "A\n", "top.md": "t\n"}, change{Path: "e/x.md", Before: waySum("A\n"), After: absent})
			e := filepath.Join(c.dir, "e")
			var there uint64
			err := c.apply(func(step, p string) error {
				if step != "rmdir" || p != "e" || there != 0 {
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
				if _, marked := c.record().Uncertain["e/x.md"]; !c.journal() || !marked || c.applied {
					t.Fatalf("the directory the Worker knows was moved away: journal %v, marked %v, applied %v; want the path to wait", c.journal(), marked, c.applied)
				}
				if _, err := os.Lstat(filepath.Join(c.dir, asideDir)); err == nil {
					t.Errorf("%s is left", asideDir)
				}
				// The directory is back: the wait ends.
				if err := errors.Join(os.Remove(e), os.Rename(e+"-away", e)); err != nil {
					t.Fatal(err)
				}
				c.restart(nil)
				if c.journal() || fileHoldsOrNone(c.dir, "e/x.md") != "A\n" {
					t.Errorf("the directory is back: journal %v, e/x.md %q; want it ended and the file back", c.journal(), fileHoldsOrNone(c.dir, "e/x.md"))
				}
				return
			}
			if !c.applied {
				t.Errorf("the revision is not applied: %v", err)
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
// file in it. That directory is not replaced, and what is in it stays.
// The Worker made none (its making found the name taken), and nothing of
// the application is in it yet: it is judged as any directory found there,
// recorded with when it was made, and the new file is put into it by this
// very application. (While a directory was told by whether it is younger
// than the journal, this application refused it, and the next one put the
// file there.)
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
				t.Fatalf("the application in whose instant the directory was made: %v, applied %v; want it made into that directory", err, c.applied)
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

// W5, making: a directory of the scope is made at its name and nowhere
// else. No directory stands in the staging directory at any boundary of
// an application that makes two levels: one that did could be filled by
// anybody before it got its name, and what was put into it entered the
// scope with it (Codex R9-H1; the making before this one made the
// directory in the staging directory, told its identity and moved it).
func TestNoDirectoryIsMadeInTheStagingDirectory(t *testing.T) {
	t.Parallel()
	c := wayOne(t, map[string]string{"top.md": "t\n"}, change{Path: "f/g/y.md", Before: absent, After: waySum("B\n")})
	made := 0
	err := c.apply(func(step, p string) error {
		if step == "mkdir" {
			made++
		}
		entries, _ := os.ReadDir(filepath.Join(c.dir, tmpDir))
		for _, e := range entries {
			if e.IsDir() {
				t.Errorf("at %s %s a directory stands in the staging directory: %s", step, p, e.Name())
			}
		}
		return nil
	})
	if made != 2 {
		t.Fatalf("%d directories were made: the test does not run what it names (%v)", made, err)
	}
	if err != nil || !c.applied || fileHoldsOrNone(c.dir, "f/g/y.md") != "B\n" {
		t.Fatalf("the revision is not applied: %v", err)
	}
	if c.journal() {
		t.Fatal("the journal is left")
	}
}

// W5, making: the journal tells a making before, with no identity (the
// directory has none yet), and that it was made right after, with the
// identity of the directory at the name. A stop between the two leaves
// the directory where it is: the next start does not know it for the
// Worker's, so it does not remove it. The revision is undone (its file is
// not there) or applied (it is), and in either case the directory is the
// one that was made: an empty directory may stay behind, and nothing of
// the user's is touched.
func TestAStopBetweenAMakingAndItsRecordLeavesTheDirectory(t *testing.T) {
	t.Parallel()
	c := wayOne(t, map[string]string{"top.md": "t\n"}, change{Path: "f/y.md", Before: absent, After: waySum("B\n")})
	f := filepath.Join(c.dir, "f")
	var was uint64
	notes := 0
	_ = c.apply(func(step, p string) error {
		if step == "note" && p == "f" {
			if notes++; notes == 2 {
				was = dirIno(t, f)
				panic(crash{})
			}
		}
		return nil
	})
	if was == 0 {
		t.Fatal("the Worker did not stop between the making and its record: the test does not run what it names")
	}
	var told []string
	for _, r := range protoRecords(t, filepath.Join(c.state, logFile), -1) {
		if r.Way != nil && r.Way.Path == "f" {
			told = append(told, r.Way.State+":"+r.Way.ID)
		}
	}
	if strings.Join(told, " ") != "making:" {
		t.Fatalf("the journal tells %v of the level; want the making alone, with no identity", told)
	}
	for range 2 {
		c.restart(nil)
	}
	if c.journal() {
		t.Fatal("the journal is left")
	}
	if got := dirIno(t, f); got != was {
		t.Fatalf("the directory is gone or another (inode %d, was %d)", got, was)
	}
	switch got := fileHoldsOrNone(c.dir, "f/y.md"); {
	case c.applied && got != "B\n", !c.applied && got != "":
		t.Fatalf("applied %v, and f/y.md holds %q", c.applied, got)
	}
	t.Logf("after the stop the revision is applied: %v; the directory stays", c.applied)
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

// W4, the fourth thing at stake: a save to go back. A replacement; the
// user saves by a rename right before the Worker's exchange, so the save
// comes out and is to go back (give). Somebody changes a directory on the
// way before give looks ("held"), right before give's move (the second
// "rename"), or right after it (the second "after"). The save is never
// lost, the path waits marked, and once the directory is back the path
// holds the save and the journal ends.
func TestASaveToGoBackWaitsForItsWay(t *testing.T) {
	t.Parallel()
	const save = "S\n"
	for _, change := range wayChanges[:4] {
		for _, at := range []wayAt{{name: "held", step: "held", n: 1}, {name: "give rename", step: "rename", n: 2}, {name: "give after", step: "after", n: 2}} {
			for _, how := range []string{wayGoesOn, wayDeath} {
				t.Run(strings.Join([]string{change.name, at.name, how}, "/"), func(t *testing.T) {
					t.Parallel()
					c := newWayCell(t, wayOps[0])
					seen := map[string]int{}
					saved := false
					err := c.apply(func(step, p string) error {
						if p != wayPath || c.reached {
							return nil
						}
						seen[step]++
						if step == "rename" && seen[step] == 1 {
							tmp := filepath.Join(c.dir, "d", "sub", ".~save")
							if err := os.WriteFile(tmp, []byte(save), 0o644); err != nil {
								t.Fatal(err)
							}
							if err := os.Rename(tmp, filepath.Join(c.dir, wayPath)); err != nil {
								t.Fatal(err)
							}
							saved = true
							return nil
						}
						if step != at.step || seen[step] != at.n {
							return nil
						}
						c.reached = true
						if err := change.do(c.dir); err != nil {
							t.Fatalf("the change of the directory: %v", err)
						}
						if how == wayDeath {
							panic(crash{})
						}
						return nil
					})
					if !saved || !c.reached {
						t.Fatalf("the boundary was not reached (saved %v): the test does not run what it names (%v)", saved, err)
					}
					holds := func(when string) {
						t.Helper()
						_, marked := c.record().Uncertain[wayPath]
						if !holdsAnywhere(t, c.dir, save) {
							t.Errorf("%s: the user's save is nowhere (journal %v, marked %v)", when, c.journal(), marked)
						}
						if !c.journal() && !marked && fileHoldsOrNone(c.dir, wayPath) == "B\n" {
							t.Errorf("%s: the revision's file is at the path, the journal is gone and the path does not wait (applied %v)", when, c.applied)
						}
						if c.journal() && !marked {
							t.Errorf("%s: the journal stays and the path is not marked", when)
						}
						if c.applied {
							t.Errorf("%s: the revision is recorded as applied over a save of the user's", when)
						}
					}
					if how != wayDeath {
						holds("after the run")
					}
					for range 3 {
						c.restart(nil)
					}
					holds("after the restarts")
					if !c.journal() {
						return
					}
					if err := change.back(c.dir); err != nil {
						t.Fatalf("the directory cannot be put right: %v", err)
					}
					var last error
					for range 3 {
						_, last = c.restart(nil)
					}
					holds("put right")
					if c.journal() {
						t.Errorf("the directory is back, and the journal still stays: %v", last)
					}
					if got := fileHoldsOrNone(c.dir, wayPath); got != save {
						t.Errorf("the directory is back, and the path holds %q, not the user's save", got)
					}
				})
			}
		}
	}
}

// W1, W3, for a removal that empties its directories: the Worker removes
// d/sub and d after the file, the record of the revision fails, and
// somebody acts on the directories at a boundary of the undoing. What the
// path held is never lost. A directory somebody made where the Worker
// removed one is what the undoing goes into; where the one the Worker
// knows was moved away, the path waits, marked, and ends when it is back.
func TestTheUndoingOfARemovalThatEmptiedItsDirectories(t *testing.T) {
	t.Parallel()
	type act struct {
		name     string
		do, back func(dir string) error
	}
	acts := []act{
		{name: "the directories made again, empty", do: func(dir string) error {
			return os.MkdirAll(filepath.Join(dir, "d", "sub"), 0o755)
		}},
		{name: "the top directory made again", do: func(dir string) error {
			if err := os.Mkdir(filepath.Join(dir, "d"), 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
				return err
			}
			return nil
		}},
		{name: "whatever is at d moved away and d made anew", do: func(dir string) error {
			if err := os.Rename(filepath.Join(dir, "d"), filepath.Join(dir, "d-away")); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			return os.Mkdir(filepath.Join(dir, "d"), 0o755)
		}, back: func(dir string) error {
			if err := os.RemoveAll(filepath.Join(dir, "d")); err != nil {
				return err
			}
			if err := os.Rename(filepath.Join(dir, "d-away"), filepath.Join(dir, "d")); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			return nil
		}},
	}
	ats := []wayAt{
		{name: "held", step: "held", n: 1},
		{name: "record fails", step: "record", n: 1},
		{name: "undo", step: "undo", n: 1},
		{name: "undo mkdir d", step: "mkdir", n: 1},
		{name: "undo rename", step: "rename", n: 2},
	}
	for _, a := range acts {
		for _, at := range ats {
			for _, how := range []string{wayGoesOn, wayDeath} {
				t.Run(strings.Join([]string{a.name, at.name, how}, "/"), func(t *testing.T) {
					t.Parallel()
					c := wayOne(t, map[string]string{wayPath: "A\n", "top.md": "t\n"}, change{Path: wayPath, Before: waySum("A\n"), After: absent})
					seen := map[string]int{}
					failed := false
					err := c.apply(func(step, p string) error {
						if step == "record" && !failed {
							failed = true
							if at.step != "record" {
								return errors.New("the record could not be written")
							}
						}
						if c.reached || (step != "record" && step != "mkdir" && p != wayPath) {
							return nil
						}
						seen[step]++
						if step != at.step || seen[step] != at.n {
							return nil
						}
						c.reached = true
						if err := a.do(c.dir); err != nil {
							t.Fatalf("the action: %v", err)
						}
						if how == wayDeath {
							panic(crash{})
						}
						if at.step == "record" {
							return errors.New("the record could not be written")
						}
						return nil
					})
					if !c.reached {
						t.Skipf("the boundary %s was not reached: %v", at.name, err)
					}
					var last error
					for range 3 {
						_, last = c.restart(nil)
					}
					_, marked := c.record().Uncertain[wayPath]
					if c.applied {
						t.Errorf("recorded as applied")
					}
					if !holdsAnywhere(t, c.dir, "A\n") {
						t.Errorf("the content the path held before is nowhere")
					}
					if c.journal() && !marked {
						t.Errorf("the journal stays and the path is not marked")
					}
					if !c.journal() && !marked && fileHoldsOrNone(c.dir, wayPath) != "A\n" {
						t.Errorf("the journal is gone, the path does not wait, and the path holds %q: a removal would be published", fileHoldsOrNone(c.dir, wayPath))
					}
					if !c.journal() {
						return
					}
					if a.back == nil {
						t.Fatalf("the journal stays after three restarts, though what somebody did is no change of a directory the Worker knows: %v", last)
					}
					if err := a.back(c.dir); err != nil {
						t.Fatalf("back: %v", err)
					}
					for range 3 {
						_, last = c.restart(nil)
					}
					if c.journal() {
						t.Errorf("put right, and the journal still stays: %v", last)
					}
					if got := fileHoldsOrNone(c.dir, wayPath); got != "A\n" {
						t.Errorf("put right, and the path holds %q", got)
					}
				})
			}
		}
	}
}

// W5: of the empty directories, the Worker removes only those it made
// itself in this application. The user has an empty directory f; a
// revision puts f/y.md there; the application is undone (the record
// fails), or is cancelled before its move (another change of the batch
// is changed meanwhile). The user's directory, empty again, stays.
func TestAnEmptyDirectoryOfTheUsersStaysAfterTheUndoing(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"undone", "cancelled"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			c := wayOne(t, map[string]string{"top.md": "t\n", "z.md": "A\n"}, change{Path: "f/y.md", Before: absent, After: waySum("B\n")})
			if how == "cancelled" {
				// A second change that cannot be made: z.md does not hold
				// what the change says.
				c.changes = append(c.changes, change{Path: "z.md", Before: waySum("B\n"), After: waySum("A\n")})
			}
			f := filepath.Join(c.dir, "f")
			if err := os.Mkdir(f, 0o755); err != nil {
				t.Fatal(err)
			}
			was := dirIno(t, f)
			_ = c.apply(func(step, p string) error {
				if step == "record" && how == "undone" {
					return errors.New("the record could not be written")
				}
				return nil
			})
			for range 2 {
				c.restart(nil)
			}
			if c.applied {
				t.Fatal("applied: the test does not run what it names")
			}
			if got := dirIno(t, f); got != was {
				t.Errorf("the user's empty directory is gone or another (inode %d, was %d)", got, was)
			}
			if fileHoldsOrNone(c.dir, "f/y.md") != "" {
				t.Errorf("the revision's file is left")
			}
			if c.journal() {
				t.Errorf("the journal stays")
			}
		})
	}
}

// W5: none is made or removed while the log cannot be written, and no
// file is moved after. A revision empties d/a and fills it again: the
// Worker removes d/a and d and makes them again. Each record of a
// directory in turn cannot be written (the intent of a removal or of a
// making, or its outcome). After it, nothing is made, removed or moved by
// that run: the batch stops there.
func TestARecordOfADirectoryThatFailsStopsTheBatch(t *testing.T) {
	t.Parallel()
	acts := map[string]bool{"mkdir": true, "rmdir": true, "rename": true, "link": true}
	for n := 0; ; n++ {
		c := wayOne(t, map[string]string{"d/a/x.md": "A\n", "top.md": "t\n"}, change{Path: "d/a/x.md", Before: waySum("A\n"), After: absent})
		c.changes = append(c.changes, change{Path: "d/a/y.md", Before: absent, After: waySum("B\n")})
		notes, failed := 0, ""
		var later []string
		l := c.record()
		tr := tree{root: c.root, unsynced: true, fault: func(step, p string) error {
			switch {
			case failed != "" && acts[step]:
				later = append(later, step+" "+p)
			case failed == "" && step == "note":
				if notes++; notes == n+1 {
					failed = p
					return errors.New("short write")
				}
			}
			return nil
		}}
		// The application alone, without the recovery the Worker runs
		// after it (tree.apply): what that run does after the record
		// failed.
		j := &journal{Version: journalVersion, FromCommit: "from", ToCommit: "to", Changes: c.changes}
		p, log, err := tr.begun(c.app(&l), j)
		if err != nil {
			t.Fatal(err)
		}
		err = tr.forward(p, c.app(&l), c.changes)
		log.close()
		p.close()
		if failed == "" {
			if n < 8 {
				t.Fatalf("the batch has %d records of directories; want the eight of two removals and two makings", n)
			}
			break
		}
		if err == nil {
			t.Errorf("the %d-th record of a directory (%s) could not be written, and the application went on to its end", n+1, failed)
		}
		if len(later) != 0 {
			t.Errorf("after the %d-th record of a directory (%s) could not be written, the batch went on: %q", n+1, failed, later)
		}
	}
}

// A removal the journal tells of without its outcome, where the name has
// a directory of the identity told, made at another time: the
// removal was made, and the file system gave the identity to a directory
// somebody made there since (ext4 gives the inode number again; a run of
// the matrix on Linux met it). That directory is what took the place of
// the one the Worker removed: the undoing goes into it, and the recovery
// ends by itself. Concluded "not removed" by the identity alone, it was
// then refused as a directory made anew, and the path waited for a
// person.
//
// "the birth told": the directory is not removed (the stop comes right
// before), and the file system is taken to say it was made now, which is
// all the Worker can read of the other case, on any system. "the inode
// given again": the stop comes after the removal, somebody makes the
// directory again, and the case runs where the system gives it the same
// inode.
func TestARemovalWithoutItsOutcomeUnderAnIdentityGivenAgain(t *testing.T) {
	t.Parallel()
	for _, real := range []bool{false, true} {
		name := map[bool]string{false: "the birth told", true: "the inode given again"}[real]
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := wayOne(t, map[string]string{"f/y.md": "A\n", "top.md": "t\n"}, change{Path: "f/y.md", Before: waySum("A\n"), After: absent})
			f := filepath.Join(c.dir, "f")
			was := dirIno(t, f)
			notes, stopped := 0, false
			_ = c.apply(func(step, p string) error {
				switch {
				case p != "f":
				case step == "note":
					notes++
					if real && notes == 2 {
						stopped = true
						panic(crash{})
					}
				case step == "rmdir" && !real:
					stopped = true
					panic(crash{})
				}
				return nil
			})
			if !stopped {
				t.Fatal("the Worker did not stop at the removal of the directory: the test does not run what it names")
			}
			var told []string
			for _, r := range protoRecords(t, filepath.Join(c.state, logFile), -1) {
				if r.Way != nil && r.Way.Path == "f" {
					told = append(told, r.Way.State)
				}
			}
			if strings.Join(told, " ") != dirRemoving {
				t.Fatalf("the journal tells %v of the level; want the removal alone, without its outcome", told)
			}
			if real {
				if _, err := os.Lstat(f); err == nil {
					t.Fatal("the directory was not removed before the stop: the test does not run what it names")
				}
				if err := os.Mkdir(f, 0o755); err != nil {
					t.Fatal(err)
				}
				if got := dirIno(t, f); got != was {
					t.Skipf("this file system gave the directory made anew another inode (%d, was %d)", got, was)
				}
			} else {
				at := bornText(time.Now().Unix(), 5)
				bornOther.Store(c.dir, func(string) string { return at })
				t.Cleanup(func() { bornOther.Delete(c.dir) })
			}
			if _, err := c.restart(nil); err != nil {
				t.Fatalf("the recovery: %v", err)
			}
			if c.journal() {
				t.Fatal("the journal is left")
			}
			if l := c.record(); len(l.Uncertain) != 0 {
				t.Fatalf("marked: %v", l.Uncertain)
			}
			if got := fileHoldsOrNone(c.dir, "f/y.md"); got != "A\n" {
				t.Fatalf("the application is undone, and f/y.md holds %q", got)
			}
			if got := dirIno(t, f); got != was {
				t.Fatalf("the directory at the name is another (inode %d, was %d)", got, was)
			}
		})
	}
}

// Where the conclusion "removed" is wrong (ADR-037, limit 22): the
// directory of the removal is still there, not removed, and the file
// system says it was made at another time than the removal told. This
// takes a time of making that changed after the Worker told the removal:
// a program may set it (APFS lets it). Nothing is removed or overwritten by
// that reading: the Worker stops before the removal, the user saves a
// file of their own in the directory, and the recovery puts the file of
// the application back into it, leaves the user's file and the directory
// as they are, marks nothing and ends by itself.
func TestADirectoryReadAsRemovedThatWasNotKeepsWhatIsInIt(t *testing.T) {
	t.Parallel()
	c := wayOne(t, map[string]string{"f/y.md": "A\n", "top.md": "t\n"}, change{Path: "f/y.md", Before: waySum("A\n"), After: absent})
	f := filepath.Join(c.dir, "f")
	was := dirIno(t, f)
	stopped := false
	_ = c.apply(func(step, p string) error {
		if step == "rmdir" && p == "f" {
			stopped = true
			panic(crash{})
		}
		return nil
	})
	if !stopped {
		t.Fatal("the Worker did not stop before the removal of the directory: the test does not run what it names")
	}
	if err := os.WriteFile(filepath.Join(f, "mine.md"), []byte("the user's\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	at := bornText(time.Now().Unix(), 5)
	bornOther.Store(c.dir, func(string) string { return at })
	t.Cleanup(func() { bornOther.Delete(c.dir) })
	// How the removal was concluded, as the log tells while it is there.
	told := ""
	if _, err := c.restart(func(string, string) error {
		if _, err := os.Stat(filepath.Join(c.state, logFile)); err != nil {
			return nil
		}
		for _, r := range protoRecords(t, filepath.Join(c.state, logFile), -1) {
			if r.Way != nil && r.Way.Path == "f" {
				told = r.Way.State
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("the recovery: %v", err)
	}
	if told != dirRemoved {
		t.Fatalf("the removal was concluded %q; the limit this test shows is its being read as made", told)
	}
	if c.journal() {
		t.Fatal("the journal is left")
	}
	if l := c.record(); len(l.Uncertain) != 0 {
		t.Fatalf("marked: %v", l.Uncertain)
	}
	if got := dirIno(t, f); got != was {
		t.Fatalf("the directory is gone or another (inode %d, was %d)", got, was)
	}
	if got := fileHoldsOrNone(c.dir, "f/mine.md"); got != "the user's\n" {
		t.Fatalf("the user's file holds %q", got)
	}
	if got := fileHoldsOrNone(c.dir, "f/y.md"); got != "A\n" {
		t.Fatalf("the application is undone, and f/y.md holds %q", got)
	}
}

// A directory the user puts at the name when the journal is there already,
// before the Worker looks at the path, with the file the change expects in
// it, is as one put there before the application began: the change is
// judged by what the Worker finds and records then. The file, which holds
// what the revision before had, is removed as the revision says; what else
// the user has in the directory stays, and so does the directory.
func TestADirectoryPutThereBeforeTheWorkerLooksIsTakenAsItIs(t *testing.T) {
	t.Parallel()
	c := wayOne(t, map[string]string{"f/y.md": "A\n", "top.md": "t\n"}, change{Path: "f/y.md", Before: waySum("A\n"), After: absent})
	f := filepath.Join(c.dir, "f")
	var users uint64
	err := c.apply(func(step, p string) error {
		if users == 0 {
			// The first boundary of the application: its journal is
			// there, and nothing of the path was looked at.
			if !c.journal() {
				t.Error("the journal is not there at the first boundary: the test does not run what it names")
			}
			if err := errors.Join(
				os.Rename(f, filepath.Join(c.dir, "f-away")),
				os.Mkdir(f, 0o755),
				os.WriteFile(filepath.Join(f, "y.md"), []byte("A\n"), 0o644),
				os.WriteFile(filepath.Join(f, "mine.md"), []byte("mine\n"), 0o644)); err != nil {
				t.Error(err)
			}
			users = dirIno(t, f)
		}
		return nil
	})
	if err != nil || c.journal() {
		t.Fatalf("the application: %v, journal left %v", err, c.journal())
	}
	if got := dirIno(t, f); got != users {
		t.Fatalf("the user's directory is gone or another (inode %d, was %d)", got, users)
	}
	if got := fileHoldsOrNone(c.dir, "f/mine.md"); got != "mine\n" {
		t.Fatalf("the user's f/mine.md holds %q", got)
	}
	if _, err := os.Lstat(filepath.Join(f, "y.md")); err == nil {
		t.Fatal("f/y.md is there: the revision removes it")
	}
}

// Why taking such a directory as it is loses nothing of what is in it: the
// path is judged by the file found there then. A file of the user's of the
// very name the change is for, with a content the change does not expect,
// is a change made meanwhile: it is not replaced, not moved and not
// removed (the same file, by inode, with its content), the revision is
// refused as changed meanwhile, and nothing of the Worker's is left in the
// directory. For a file the revision adds, replaces and removes, with the
// directory put there at the first boundary of the application; and for
// one it adds, also in the instant the Worker makes the directory itself.
func TestAUsersFileInADirectoryPutThereBeforeTheWorkerLooksStays(t *testing.T) {
	t.Parallel()
	for _, op := range []struct{ name, had, becomes, seam string }{
		{"added", "", "B\n", ""},
		{"added, in the instant of the making", "", "B\n", "mkdir"},
		{"replaced", "A\n", "B\n", ""},
		{"removed", "A\n", "", ""},
	} {
		t.Run(op.name, func(t *testing.T) {
			t.Parallel()
			files := map[string]string{"top.md": "t\n"}
			c := change{Path: "f/y.md", Before: absent, After: absent}
			if op.had != "" {
				files["f/y.md"], c.Before = op.had, waySum(op.had)
			}
			if op.becomes != "" {
				c.After = waySum(op.becomes)
			}
			w := wayOne(t, files, c)
			f := filepath.Join(w.dir, "f")
			var dir, file uint64
			err := w.apply(func(step, p string) error {
				if dir != 0 || (op.seam != "" && step != op.seam) {
					return nil
				}
				if !w.journal() {
					t.Error("the journal is not there yet: the test does not run what it names")
				}
				if op.had != "" {
					if err := os.Rename(f, filepath.Join(w.dir, "f-away")); err != nil {
						t.Error(err)
					}
				}
				if err := errors.Join(
					os.Mkdir(f, 0o755),
					os.WriteFile(filepath.Join(f, "y.md"), []byte("the user's\n"), 0o644)); err != nil {
					t.Error(err)
				}
				dir, file = dirIno(t, f), dirIno(t, filepath.Join(f, "y.md"))
				return nil
			})
			if dir == 0 {
				t.Fatalf("no directory was put there: the test does not run what it names (%v)", err)
			}
			if ruleOf(err) != "apply.changed_meanwhile" || w.applied {
				t.Errorf("the application: %v, applied %v; want it refused as changed meanwhile", err, w.applied)
			}
			if w.journal() {
				t.Error("the journal is left")
			}
			if got := dirIno(t, f); got != dir {
				t.Errorf("the user's directory is gone or another (inode %d, was %d)", got, dir)
			}
			if got := dirIno(t, filepath.Join(f, "y.md")); got != file || fileHoldsOrNone(w.dir, "f/y.md") != "the user's\n" {
				t.Errorf("the user's file is gone or another (inode %d, was %d), and the path holds %q", got, file, fileHoldsOrNone(w.dir, "f/y.md"))
			}
			if got := everything(t, f); len(got) != 2 { // the directory itself, and the file
				t.Errorf("the user's directory holds more than the user's file: %v", got)
			}
			for _, hidden := range []string{tmpDir, asideDir} {
				if _, err := os.Lstat(filepath.Join(w.dir, hidden)); err == nil {
					t.Errorf("%s is left", hidden)
				}
			}
			if l := w.record(); len(l.Uncertain) != 0 {
				t.Errorf("marked: %v", l.Uncertain)
			}
		})
	}
}
