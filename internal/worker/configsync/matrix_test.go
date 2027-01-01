// The interleavings are run where the Worker places by an exchange
// (ADR-037 A 1): elsewhere every scope is refused and nothing is placed
// (owner decision 29, item 4).

//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// The interleavings of ADR-037 A, over the placement and its recovery as
// the Worker runs them (tree.apply, tree.recover), with the journal and the
// record on disk: every boundary the placement passes (each call of its
// fault seam: staging, the look before a move, right after each move,
// after its verification, each record of the journal, the record of the
// revision, the mark of what is uncertain, the clean-up), every outside
// action at it, alone and two at consecutive boundaries; for a replacement,
// a new file and a removal; in an application that is made, one that
// fails in the middle (a second change fails right after its move, with
// the first in place) and one that fails after every change was made (the
// record of the revision is not written); after
// a save made right before a move (which the Worker gives its place back
// by further exchanges), the user's actions and a stop at every boundary
// that follows, to the end of the run; and, after a stop at any boundary,
// every outside action at each boundary of the recovery that follows. A
// stop is followed by the restart: the journal and the record read again
// from the disk.
//
// The oracle is ADR-037's contract (I1–I5), on what the scope holds after
// the last recovery and what the record says:
//
//   - I1: where the user acted at the path, the path holds the user's
//     latest action (content, or nothing after a deletion);
//   - I2/I3: a path that holds anything but the user's latest action or
//     what the record says it holds (the revision's content) is marked
//     uncertain: else the next look would publish it as a change of the
//     user's. The mark is judged both ways. It must be there where the
//     user changed the path right after a move put a file there, before
//     the Worker read it (owner decision 28). It must not be there where
//     nothing could have made the path uncertain (Codex N1): in an
//     application that is made, with no stop, nothing put in the staging
//     directory and nothing done at the path right after a move; in one
//     that fails and is undone, with no stop, nothing put in the staging
//     directory and nothing done at the path from the Worker's first move
//     there on; and after a stop, where nobody did anything at the path
//     from the Worker's look at it on, or in the staging directory. A
//     mark does not excuse the path from I1, unless somebody changed the
//     staging directory: after a stop too, the path holds the user's
//     latest;
//   - I4: no content an outside action made, or that the path held, is
//     gone from the scope, unless an outside action replaced or deleted it
//     where it stood; nothing outside the planned paths and the Worker's
//     own directories is made or changed; no link is followed;
//   - I5: an application nothing disturbed is recorded as applied, one
//     that failed is not, and a file of a revision that failed is not left;
//   - every run ends, the staging directory is gone, and so is the journal.
//
// A cell says something of what it names only if every action in it did
// something: a stop the run did not end by, an action that changed
// nothing (a file made where one is, an entry replaced where none is), or
// a boundary the run never passed, makes the cell inert. Inert cells are
// counted apart and listed by kind in the log of the test: they are not
// cells that passed what they name.
//
// A cell whose last action finds nothing to act on (can) is the run
// without that action, which is a cell itself or the run nobody
// disturbed, and both are judged: it is counted as inert and not run. The
// generator knows it from the run the cell continues, which says at each
// boundary which actions find something (able). One in matrixCheckEvery
// of these cells, of each action, is run all the same, and fails where
// its action does something; so does any run in which an action that
// found nothing changed something, and any cell that is run and whose
// action does not find what the generator saw. An action that finds
// something and changes nothing all the same, and a stop the run does
// not end by, are known only by running: those cells are run and judged
// like the others.
//
// What it does not prove: an action in the staging directory in the
// instant between a move and the Worker's open of what the move put there
// is not run in the cells, only a stop or a crash there (ADR-037, the open
// question put to the owner about what came out of an exchange: until it
// is answered the cells stay as they are, and the cases the reviews
// reproduced there are named tests); what the Syncer proposes after a
// cell's outcome is judged in named tests (review3_sync_test.go,
// review4_sync_test.go), not in the cells; and the file system is the one
// the test runs on (APFS on macOS, ext4 or what the runner has on Linux).

// matrixPath is the path the cells change; other.md is outside them.
const (
	matrixPath = "d/a.md"
	matrixPrev = "prev\n"
	matrixNext = "next\n"
)

type matrixOp struct {
	name         string
	before, then string // content, "" for none
}

var matrixOps = []matrixOp{
	{"replace", matrixPrev, matrixNext},
	{"new", "", matrixNext},
	{"remove", matrixPrev, ""},
}

// How an application of a cell fails.
type failMode int

const (
	failNone  failMode = iota
	failMid            // a second change (z.md) fails right after its move: the first is in place
	failAfter          // every change made, the record not written
)

func (f failMode) String() string { return [...]string{"none", "mid", "after"}[f] }

// action is an outside action at a boundary.
type action struct {
	name string
	// path says the action is the user's at the path.
	path bool
	do   func(m *matrixCell) error
}

// errStop is the stop signal: what the look's context returns.
var errStop = errors.New("stop")

var matrixActions = []action{
	{"write in place", true, func(m *matrixCell) error { return m.writeInPlace() }},
	{"save by rename", true, func(m *matrixCell) error { return m.saveByRename() }},
	{"delete", true, func(m *matrixCell) error { return m.delete() }},
	{"create", true, func(m *matrixCell) error { return m.create() }},
	{"staged replaced by rename", false, func(m *matrixCell) error { return m.replaceEntry(false) }},
	{"staged replaced by a link", false, func(m *matrixCell) error { return m.replaceEntry(true) }},
	{"staged written in place", false, func(m *matrixCell) error { return m.writeEntry() }},
	{"staging replaced by a link", false, func(m *matrixCell) error { return m.replaceStaging() }},
	{"a staged name made first", false, func(m *matrixCell) error { return m.preCreate() }},
	{"stop", false, func(*matrixCell) error { return errStop }},
	{"crash", false, func(*matrixCell) error { panic(crash{}) }},
}

// matrixCan says, by action, whether it finds what it acts on: where it
// does not, the action changes nothing. An action that is not here always
// finds it.
var matrixCan = map[string]func(m *matrixCell) bool{
	"delete":                     func(m *matrixCell) bool { return m.there(matrixPath) },
	"create":                     func(m *matrixCell) bool { return !m.there(matrixPath) },
	"staged replaced by rename":  func(m *matrixCell) bool { return m.entry() != "" },
	"staged replaced by a link":  func(m *matrixCell) bool { return m.entry() != "" },
	"staged written in place":    func(m *matrixCell) bool { return m.usersEntry() != "" },
	"staging replaced by a link": func(m *matrixCell) bool { return m.there(tmpDir) },
	"a staged name made first":   func(m *matrixCell) bool { return m.stagingIsADir() },
}

// can says whether the action finds what it acts on now.
func (a action) can(m *matrixCell) bool {
	finds := matrixCan[a.name]
	return finds == nil || finds(m)
}

// matrixBit is the bit of the action in what able returns.
func matrixBit(name string) uint16 {
	for i, a := range matrixActions {
		if a.name == name {
			return 1 << i
		}
	}
	panic(name)
}

// recoveryActions are the actions run at the boundaries of a recovery.
var recoveryActions = []string{"write in place", "save by rename", "delete", "staged replaced by rename", "staged written in place", "stop"}

// laterActions are the actions run at every boundary that follows a save
// made right before a move: while the Worker gives the save its place
// back.
// After a second save right before one of those moves, a stop is put at
// every boundary that follows (three events in a cell).
var laterActions = []string{"write in place", "save by rename", "delete", "stop"}

// beforeAMove says whether the boundary is one between the Worker's look
// at the path of the cell and its move there.
func beforeAMove(boundary string) bool {
	step, p, _ := strings.Cut(boundary, " ")
	return p == matrixPath && (step == "place" || step == "swap" || step == "exchange" || step == "rename")
}

func actionNamed(name string) action {
	for _, a := range matrixActions {
		if a.name == name {
			return a
		}
	}
	panic(name)
}

type matrixCell struct {
	t   *testing.T
	dir string
	n   int
	// made are the contents outside actions made; gone, the contents an
	// outside action replaced or deleted where they stood.
	made map[string]bool
	gone map[string]bool
	// acted says the user acted at the path; latest is what the path held
	// right after the last action ("" for nothing).
	acted  bool
	latest string
	// before is what the path held right before the user's action that
	// is running; base, before the first.
	before, base string
	// staged says an outside action changed the staging directory.
	staged bool
	// looked says the Worker looked at the path to change it (the
	// boundary "place" passed); late, that the user acted after that.
	looked, late bool
	// moved says the Worker moved something at the path (the boundary
	// "after" was reached); afterMove, that the user acted from then on;
	// afterLast, that the user acted after the last move at the path
	// (from its boundary "after" on).
	moved, afterMove, afterLast bool
	// parent says an outside action moved the path's directory away and
	// put a link in its place.
	parent bool
	// did counts what the outside actions changed: an action after which
	// it is as before did nothing.
	did int
	// afterInto says the user changed the path right after a move that
	// put a file there, before the Worker read it (owner decision 28).
	afterInto bool
	// unmade says that the run ended while the move of a removal (the path's
	// file into the staging directory) was recorded and not made, with an
	// action of the user at the path since the look, and with no record
	// to tell that the move was not made: the process died, or the log
	// could not be written any more (the stop is the error of a record:
	// of any path, or of a directory), so that the record "not made" is
	// not there; and that the user removed the path's file. The name the
	// file goes to is empty either way, and nobody can tell from the disk
	// whether the move was made: the path has to be marked. (Where the
	// path holds something, a save, it is the user's: an ordinary change,
	// and a mark is wrong.) It is never so where the
	// move's call returned an error and the run recorded that the move
	// was not made, or where the move's own record was not written: the
	// user's action is an ordinary change then, and a mark is wrong
	// (Codex R5-M5, the eighth review: before, any stop there excused a
	// mark, and only the removal required one). Of a move that puts the
	// staged file at the path, the staged file is at its name until the
	// move (nothing was done in the staging directory), and the journal
	// tells it was not made; of the undoing of a new file, both readings
	// leave the path as the record says: no such case in either (the
	// seventh review). actedSince, recorded, first and undoing are what
	// it is reckoned from (first: the boundary is the record of the move
	// itself).
	unmade, actedSince, recorded, first, undoing bool
	// unjudged says a move of the Worker at the path was made (the
	// boundary "after") and what the Worker found of it is not in the
	// journal yet; took, that this move came after a late action of the
	// user at the path (it took what the user put there out of its
	// place); judging, that the record of what the Worker found is being
	// written (its boundary "journal" was passed: the record is in the
	// log when the next boundary comes). doubt says a run ended by a stop
	// while a move that took the user's out was unjudged: the next start
	// finds the save, and does not know when it came.
	unjudged, took, judging, doubt bool
	// state is the directory of the cell's record and journal. id is
	// which object the path held after the user's last action there (""
	// for none). other says a move of the Worker took out of the path an
	// object that is not the one the Worker read there (the journal's
	// record of the move names that one): what came out is not proven to
	// be a save, and the path is marked, stop or not (owner decision 29,
	// item 1). second says the user acted at the path while the Worker
	// gave a save its place back, and that move was made: the one
	// correction did not end with a path the Worker can establish, and
	// the path is marked (item 3).
	state         string
	id            string
	other, second bool
	// unread says the Worker moved something at the path and has not read
	// what came out of it (from the boundary "after" to the next).
	unread bool
	// stagingMade are the contents an outside action made in the staging
	// directory; into28 is one of them that a move of the Worker put at
	// the path, with no action of the user at the path after (owner
	// decision 28: the path keeps it, marked).
	stagingMade map[string]bool
	into28      string
	// open is what the outcome has that owner decision 46 accepts for a time
	// (8): counted and said by the test, and no pass.
	open string
}

// tampered notes that an outside action changed the staging directory.
func (m *matrixCell) tampered() {
	m.staged = true
	m.did++
}

func (m *matrixCell) abs(rel string) string { return filepath.Join(m.dir, filepath.FromSlash(rel)) }

// there says something is at rel: a file, a link, a directory.
func (m *matrixCell) there(rel string) bool {
	_, err := os.Lstat(m.abs(rel))
	return err == nil
}

func (m *matrixCell) stagingIsADir() bool {
	info, err := os.Lstat(m.abs(tmpDir))
	return err == nil && info.IsDir()
}

// able says which of matrixActions find what they act on now, by
// matrixBit: the others would change nothing.
func (m *matrixCell) able() (mask uint16) {
	for i, a := range matrixActions {
		if a.can(m) {
			mask |= 1 << i
		}
	}
	return mask
}

func (m *matrixCell) content(tag string) string {
	m.n++
	c := fmt.Sprintf("%s %d\n", tag, m.n)
	m.made[c] = true
	if tag == "evil" || tag == "pre" {
		if m.stagingMade == nil {
			m.stagingMade = map[string]bool{}
		}
		m.stagingMade[c] = true
	}
	return c
}

// identity is which object the path holds now, as the Worker names
// objects; "" where none is.
func (m *matrixCell) identity() string {
	root, err := os.OpenRoot(m.dir)
	if err != nil {
		m.t.Fatal(err)
	}
	defer root.Close()
	id, _ := (tree{root: root}).identity(matrixPath)
	return id
}

// moving is the move the journal last recorded for the path before it
// was made: its kind, and which object the Worker read at the path right
// before ("" for none), with the content it read.
func (m *matrixCell) moving() (kind, from, sum string) {
	for _, r := range protoRecords(m.t, filepath.Join(m.state, logFile), -1) {
		if r.Path != matrixPath || r.Step == nil || r.Step.Moving == nil {
			continue
		}
		kind, from, sum = r.Step.Kind, "", ""
		if r.Step.From != nil {
			from, sum = r.Step.From.ID, r.Step.From.Sum
		}
	}
	return kind, from, sum
}

// pending says the journal's last record of the path is of a move to be
// made: no record after it says the move was not made, or what it did.
func (m *matrixCell) pending() bool {
	last := false
	for _, r := range protoRecords(m.t, filepath.Join(m.state, logFile), -1) {
		if r.Path == matrixPath && r.Step != nil {
			last = r.Step.Moving != nil
		}
	}
	return last
}

// replacing notes what is at rel before an outside action replaces it.
func (m *matrixCell) replacing(rel string) {
	if data, err := os.ReadFile(m.abs(rel)); err == nil {
		m.gone[string(data)] = true
	}
}

// acts notes what the path holds after a user's action there.
func (m *matrixCell) acts() {
	if !m.acted {
		m.base = m.before
	}
	m.acted = true
	m.did++
	if m.looked {
		m.late, m.actedSince = true, true
	}
	if m.moved {
		m.afterMove, m.afterLast = true, true
	}
	m.into28 = ""
	m.id = m.identity()
	data, err := os.ReadFile(m.abs(matrixPath))
	if err != nil {
		m.latest = ""
		return
	}
	m.latest = string(data)
}

func (m *matrixCell) writeInPlace() error {
	if err := os.MkdirAll(filepath.Dir(m.abs(matrixPath)), 0o755); err != nil {
		return nil
	}
	m.replacing(matrixPath)
	f, err := os.OpenFile(m.abs(matrixPath), os.O_WRONLY|os.O_CREATE|os.O_TRUNC|syscall.O_NOFOLLOW, 0o644)
	if err != nil {
		return nil
	}
	_, _ = f.WriteString(m.content("mine"))
	f.Close()
	m.acts()
	return nil
}

func (m *matrixCell) saveByRename() error {
	if err := os.MkdirAll(filepath.Dir(m.abs(matrixPath)), 0o755); err != nil {
		return nil
	}
	tmp := m.abs("d/.~save")
	if err := os.WriteFile(tmp, []byte(m.content("save")), 0o644); err != nil {
		return nil
	}
	m.replacing(matrixPath)
	if os.Rename(tmp, m.abs(matrixPath)) == nil {
		m.acts()
	}
	return nil
}

func (m *matrixCell) delete() error {
	m.replacing(matrixPath)
	if os.Remove(m.abs(matrixPath)) == nil {
		m.acts()
	}
	return nil
}

func (m *matrixCell) create() error {
	if err := os.MkdirAll(filepath.Dir(m.abs(matrixPath)), 0o755); err != nil {
		return nil
	}
	f, err := os.OpenFile(m.abs(matrixPath), os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0o644)
	if err != nil {
		return nil
	}
	_, _ = f.WriteString(m.content("made"))
	f.Close()
	m.acts()
	return nil
}

// entry is the entry of the staging directory for the path the Worker
// gave last ("0", held-0-n, undo-0-n), "" for none.
func (m *matrixCell) entry() string {
	entries, err := os.ReadDir(m.abs(tmpDir))
	if err != nil {
		return ""
	}
	best, bestN := "", -1
	for _, e := range entries {
		name := e.Name()
		n := -1
		switch {
		case name == "0":
			n = 0
		case strings.HasPrefix(name, "held-0-"), strings.HasPrefix(name, "undo-0-"):
			fmt.Sscan(name[len("held-0-"):], &n)
		}
		if n > bestN {
			best, bestN = name, n
		}
	}
	return best
}

func (m *matrixCell) replaceEntry(link bool) error {
	name := m.entry()
	if name == "" {
		return nil
	}
	at := m.abs(tmpDir + "/" + name)
	m.replacing(tmpDir + "/" + name)
	m.tampered()
	if link {
		_ = os.Remove(at)
		_ = os.Symlink("../other.md", at)
		return nil
	}
	tmp := m.abs(tmpDir + "/.~evil")
	if err := os.WriteFile(tmp, []byte(m.content("evil")), 0o644); err != nil {
		return nil
	}
	_ = os.Rename(tmp, at)
	return nil
}

// usersEntry is the entry of the staging directory that writeEntry
// writes into, "" for none.
func (m *matrixCell) usersEntry() string {
	name := m.entry()
	if name == "" {
		return ""
	}
	// Into an object that holds what a user had: what came out of the
	// path, or a copy of it. Not into a file the Worker is writing, or
	// one that holds the revision's content: what is written into the
	// Worker's own files is not anybody's.
	if data, err := os.ReadFile(m.abs(tmpDir + "/" + name)); err != nil || len(data) == 0 || string(data) == matrixNext || string(data) == "z\n" {
		return ""
	}
	return name
}

func (m *matrixCell) writeEntry() error {
	name := m.usersEntry()
	if name == "" {
		return nil
	}
	m.replacing(tmpDir + "/" + name)
	f, err := os.OpenFile(m.abs(tmpDir+"/"+name), os.O_WRONLY|os.O_TRUNC|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil
	}
	m.tampered()
	c := m.content("evil")
	_, _ = f.WriteString(c)
	f.Close()
	return nil
}

func (m *matrixCell) replaceStaging() error {
	if _, err := os.Lstat(m.abs(tmpDir)); err != nil {
		return nil
	}
	if err := os.Rename(m.abs(tmpDir), m.abs("moved-tmp")); err != nil {
		return nil
	}
	m.tampered()
	_ = os.MkdirAll(m.abs("victim"), 0o755)
	_ = os.Symlink("victim", m.abs(tmpDir))
	return nil
}

func (m *matrixCell) preCreate() error {
	if info, err := os.Lstat(m.abs(tmpDir)); err != nil || !info.IsDir() {
		return nil
	}
	for _, name := range []string{"0", "1", "held-0-1", "held-0-2", "undo-0-1", "undo-0-2", "gone"} {
		f, err := os.OpenFile(m.abs(tmpDir+"/"+name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			continue
		}
		m.tampered()
		_, _ = f.WriteString(m.content("pre"))
		f.Close()
	}
	return nil
}

// files are the regular files of the scope by path, and the links.
func (m *matrixCell) files() (map[string]string, map[string]bool) {
	out, links := map[string]string{}, map[string]bool{}
	_ = filepath.WalkDir(m.dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == m.dir {
			return nil
		}
		rel, _ := filepath.Rel(m.dir, p)
		rel = filepath.ToSlash(rel)
		if d.Type()&fs.ModeSymlink != 0 {
			links[rel] = true
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if data, err := os.ReadFile(p); err == nil {
			out[rel] = string(data)
		}
		return nil
	})
	return out, links
}

// matrixRun is one run of a cell: the operation, how it fails, the outside
// actions at the boundaries of the application by index, and at the
// boundaries of the recoveries that follow a stop, by index.
type matrixRun struct {
	op   matrixOp
	fail failMode
	at   map[int]action
	rec  map[int]action
	// probe says at which boundaries (by index; of the recoveries, rec)
	// the run tells which actions find something to act on (able, recAble
	// of the result). nil for none.
	probe func(i int, rec bool) bool
	// disks has the run tell what is on the disk at each boundary of the
	// application (disks of the result).
	disks bool
}

// matrixAt is an action at a boundary of a run, by index: of the
// application, or of the recoveries (rec).
type matrixAt struct {
	action string
	i      int
	rec    bool
}

type matrixResult struct {
	trace    []string // the boundaries of the application
	recTrace []string // the boundaries of the recoveries
	// able and recAble are, by boundary, the actions that found something
	// to act on there before the boundary's own action (matrixCell.able),
	// where the run was asked (matrixRun.probe); 0 elsewhere.
	able, recAble []uint16
	// disks is what is on the disk at each boundary of the application
	// (onDisk), where the run was asked (matrixRun.disks).
	disks []string
	// unable are the actions of the run that found nothing to act on;
	// reached, those of them that changed something all the same: can
	// does not say what do does.
	unable, reached []string
	// nothing are the actions that changed nothing or whose boundary was
	// not passed, by boundary (inert tells them with the boundary's
	// name, which is not the same in two runs where it holds a time).
	nothing []matrixAt
	// stopped says a stop or a crash ended a run: it came back out of the
	// application or the recovery it was put in.
	stopped bool
	// inert are the actions of the cell that did nothing: a stop the run
	// did not end by, an action that changed nothing, a boundary that was
	// never passed. Such a cell says nothing of what it names.
	inert []string
	// errs are what the application and the recoveries returned, for the
	// text of a failure.
	errs      []string
	after     bool // a user's action at a boundary right after a move
	ledger    ledger
	journal   bool // a journal is left
	recovered bool
	files     map[string]string
	links     map[string]bool
	cell      *matrixCell
}

const (
	matrixFrom = "from"
	matrixTo   = "to"
)

func runMatrix(t *testing.T, run matrixRun) (res matrixResult) {
	t.Helper()
	dir, state := t.TempDir(), t.TempDir()
	// No cell stops the machine: what is written is not flushed.
	unsyncedDirs.Store(state, true)
	defer unsyncedDirs.Delete(state)
	m := &matrixCell{t: t, dir: dir, state: state, made: map[string]bool{}, gone: map[string]bool{}}
	res.cell = m
	if err := os.WriteFile(m.abs("other.md"), []byte("o\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if run.op.before != "" {
		if err := os.MkdirAll(m.abs("d"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(m.abs(matrixPath), []byte(run.op.before), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sum := func(s string) string {
		if s == "" {
			return absent
		}
		return sha256Hex([]byte(s))
	}
	changes := []change{{Path: matrixPath, Before: sum(run.op.before), After: sum(run.op.then)}}
	if run.fail == failMid {
		changes = append(changes, change{Path: "z.md", After: sum("z\n")})
	}
	contents := map[string][]byte{sum(matrixNext): []byte(matrixNext), sum("z\n"): []byte("z\n"), sum(matrixPrev): []byte(matrixPrev)}
	content := func(s string) ([]byte, bool) { d, ok := contents[s]; return d, ok }
	l := ledger{Version: ledgerVersion, ScopeID: "s", Kind: "user", RevisionID: "r-from", GitCommit: matrixFrom}
	if err := l.forged(state); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	// stop is the stop or the crash put in the run that is going on, ""
	// for none.
	stop := ""
	// at runs the action of a boundary: of the application (trace, at)
	// or of a recovery (recTrace, rec).
	at := func(trace *[]string, able *[]uint16, acts map[int]action, step, p string) error {
		i := len(*trace)
		*trace = append(*trace, step+" "+p)
		*able = append(*able, 0)
		if run.disks && trace == &res.trace {
			res.disks = append(res.disks, onDisk(t, nil, dir, state))
		}
		if run.probe != nil && run.probe(i, trace == &res.recTrace) {
			(*able)[i] = m.able()
		}
		m.first, m.unread = false, false
		if m.judging {
			m.judging, m.unjudged, m.took = false, false, false
		}
		if p == matrixPath {
			switch step {
			case "place":
				m.looked = true
			case "journal":
				m.first, m.recorded = !m.recorded, true
				m.judging = m.unjudged
			case "after":
				m.moved, m.afterLast = true, false
				m.unjudged, m.took = true, m.actedSince
				if kind, from, sum := m.moving(); m.actedSince {
					switch {
					case kind == moveGive:
						m.second = true
					case from != "" && (from != m.id || sum != sha256Hex([]byte(m.latest))):
						m.other = true
					}
				}
				m.actedSince, m.unread = false, true
				if data, err := os.ReadFile(m.abs(matrixPath)); err == nil && m.stagingMade[string(data)] {
					m.into28 = string(data)
				}
			case "held":
				m.recorded = false
			}
		}
		if step == "undo" {
			m.undoing = true
		}
		a, ok := acts[i]
		if !ok {
			return nil
		}
		if a.path && step == "after" {
			res.after = true
		}
		held := false
		if a.path {
			m.before = ""
			if data, err := os.ReadFile(m.abs(matrixPath)); err == nil {
				m.before, held = string(data), true
			}
		}
		if a.name == "stop" || a.name == "crash" {
			// The record of the move is written after its hook: an end
			// there leaves it unwritten (first). A death, or an error of
			// a record (the log is written no more), leaves the disk
			// without the word that the move was not made; any other
			// error returned is followed by that word.
			untold := a.name == "crash" || step == "journal" || step == "note"
			// The removal's own move is the first at the path: a later
			// one puts a save back (its file is at its name in the
			// staging directory until it is made, and the journal tells).
			// Where the Worker found the path changed at its last look
			// before the move, it did not make the move and wrote so:
			// the journal's last record of the path tells (pending).
			if m.actedSince && m.recorded && run.op.then == "" && !m.undoing && !m.moved && !m.first && untold && m.pending() {
				_, err := os.Lstat(m.abs(matrixPath))
				m.unmade = errors.Is(err, fs.ErrNotExist)
			}
			if m.unjudged && m.took {
				m.doubt = true
			}
			stop = a.name + " at " + step + " " + p
			return a.do(m)
		}
		unable := !a.can(m)
		if unable {
			res.unable = append(res.unable, a.name+" at "+step+" "+p)
		}
		did := m.did
		err := a.do(m)
		if unable && m.did != did {
			res.reached = append(res.reached, a.name+" at "+step+" "+p)
		}
		if m.did == did {
			res.nothing = append(res.nothing, matrixAt{a.name, i, trace == &res.recTrace})
		}
		switch {
		case m.did == did:
			res.inert = append(res.inert, a.name+" at "+step+" "+p+" changed nothing")
		case a.path && step == "after" && p == matrixPath && held:
			m.afterInto = true
		}
		return err
	}
	failed := false
	fault := func(step, p string) error {
		if err := at(&res.trace, &res.able, run.at, step, p); err != nil {
			return err
		}
		if run.fail == failMid && step == "after" && p == "z.md" && !failed {
			// The first change is in place, and this one was just moved.
			failed = true
			return errors.New("the disk said no")
		}
		if run.fail == failAfter && step == "record" {
			return errors.New("the record could not be written")
		}
		return nil
	}
	app := func(l *ledger) application {
		return application{
			dir: state, l: l, content: content,
			undo: func(p *placer) error { p.old = content; return p.undo() },
			record: func() error {
				next := l.carry()
				next.RevisionID, next.GitCommit = "r-to", matrixTo
				return next.forged(state)
			},
		}
	}
	// One run, which a crash (a panic of the seam) ends as a stop does. A
	// stop that was put in it and did not come back out of it did nothing.
	guarded := func(f func() error) (err error) {
		stop = ""
		defer func() {
			if r := recover(); r != nil {
				if _, ours := r.(crash); !ours {
					panic(r)
				}
				err = errStop
				died()
			}
			if err != nil {
				res.errs = append(res.errs, err.Error())
			}
			// The run failed, or left its journal for the next start.
			j, _ := loadJournal(state)
			switch {
			case stop == "":
			case err != nil || j != nil:
				res.stopped = true
			default:
				res.inert = append(res.inert, stop+" did not end the run")
			}
		}()
		return f()
	}
	tr := tree{root: root, fault: fault, unsynced: true}
	_ = guarded(func() error {
		j := &journal{Version: journalVersion, FromCommit: matrixFrom, ToCommit: matrixTo, Changes: changes}
		a := app(&l)
		return tr.apply(a, j)
	})
	// The restarts that follow: the record and the journal read again
	// from the disk, a tree whose seam runs the recovery's actions. Three
	// at most: a stop in a recovery is followed by another.
	rfault := func(step, p string) error { return at(&res.recTrace, &res.recAble, run.rec, step, p) }
	for try := 0; try < 3; try++ {
		j, err := loadJournal(state)
		if err != nil {
			t.Fatalf("the journal: %v", err)
		}
		if j == nil {
			break
		}
		var l ledger
		if _, err := readJSON(filepath.Join(state, ledgerFile), &l); err != nil {
			t.Fatal(err)
		}
		tr2 := tree{root: root, fault: rfault, unsynced: true}
		_ = guarded(func() error {
			a := app(&l)
			return tr2.recover(a, j, j.ToCommit == l.GitCommit)
		})
	}
	if j, _ := loadJournal(state); j != nil {
		res.journal = true
	}
	if _, err := readJSON(filepath.Join(state, ledgerFile), &res.ledger); err != nil {
		t.Fatal(err)
	}
	res.files, res.links = m.files()
	for i, a := range run.at {
		if i >= len(res.trace) {
			res.inert = append(res.inert, a.name+": its boundary of the application was not passed")
			res.nothing = append(res.nothing, matrixAt{a.name, i, false})
		}
	}
	for i, a := range run.rec {
		if i >= len(res.recTrace) {
			res.inert = append(res.inert, a.name+": its boundary of the recovery was not passed")
			res.nothing = append(res.nothing, matrixAt{a.name, i, true})
		}
	}
	return res
}

// check returns what the run breaks of the contract.
func (res matrixResult) check(run matrixRun) []string {
	var bad []string
	m := res.cell
	if res.journal {
		bad = append(bad, "the journal is left after the restarts")
	}
	if _, err := os.Lstat(m.abs(tmpDir)); err == nil {
		bad = append(bad, "the staging directory is left")
	}
	present := map[string]bool{}
	for _, c := range res.files {
		present[c] = true
	}
	// I4: nothing is lost.
	for c := range m.made {
		if !present[c] && !m.gone[c] {
			bad = append(bad, fmt.Sprintf("lost %q", c))
		}
	}
	// And what the path held before the application: a revision of its scope
	// has it, for a file with a change of this PC is not applied over. (What its user does at the path takes its place.)
	if c := run.op.before; c != "" && !m.acted && !present[c] && !m.gone[c] && res.ledger.GitCommit != matrixTo {
		if at := res.files[matrixPath]; m.staged && res.ledger.Uncertain[matrixPath].Mine != "" && (m.stagingMade[at] || res.links[matrixPath]) {
			m.open = "what the path held before is only in the history: another program's file, put in the staging directory while the application was undone, is in its place, marked"
		} else {
			bad = append(bad, fmt.Sprintf("lost %q, which the path held before", c))
		}
	}
	if res.files["other.md"] != "o\n" {
		bad = append(bad, "other.md changed")
	}
	for p := range res.files {
		switch {
		case p == matrixPath || p == "other.md" || p == "z.md" || p == "d/.~save":
		case strings.HasPrefix(p, asideDir+"/"), strings.HasPrefix(p, "moved-tmp/"), m.parent && strings.HasPrefix(p, "moved-d/"):
		default:
			bad = append(bad, "made "+p)
		}
	}
	_, uncertain := res.ledger.Uncertain[matrixPath]
	for p := range res.links {
		switch {
		case p == "d" && m.parent:
		case p == matrixPath && uncertain:
			// Left in place, marked (owner decision 28).
		case p == tmpDir, strings.HasPrefix(p, asideDir+"/"), strings.HasPrefix(p, "moved-tmp/"):
		default:
			bad = append(bad, "a link at "+p)
		}
	}
	at, there := res.files[matrixPath]
	if res.links[matrixPath] {
		there, at = true, "a link"
	}
	recorded := run.op.before
	if res.ledger.GitCommit == matrixTo {
		recorded = run.op.then
	}
	// What the user did left the path as it was before they began (a
	// file made and deleted again): where the Worker did not see it, it
	// cannot be told from no action, and where it did, it is theirs. The
	// path holds either what the record says or the user's last (the
	// oracle does not decide between them: ADR-037 A, what it does not
	// prove).
	nothing := m.acted && m.latest == m.base
	asBefore := nothing && (there == (m.latest != "")) && (!there || at == m.latest)
	// Such actions are judged as none below; the cell's history is not
	// changed for the judgements after (Codex R5-M5, the sixth review).
	acted := m.acted && !nothing
	// Owner decision 28: where what the Worker moved to the path was not
	// what it made (somebody changed it in the staging directory), the
	// path stays as it is, marked, and a save that came out of it is kept:
	// the path then holds something else than the user's latest. A stop
	// alone is no such case, and neither is what the user did at the path:
	// after either, the path holds the user's latest (I1).
	// That holds only of a save a move of the Worker displaced: one the
	// user made before the last move at the path (of the application or
	// of its undoing). A save made after that move is the latest at the
	// path, whatever was done in the staging directory, and a mark does
	// not excuse its going (Codex R5-M5, the second false pass).
	decided28 := uncertain && m.staged && !m.afterLast
	// Owner decision 29, item 3: the Worker gives a save its place back
	// once. Where the user saved again while it did, that later save came
	// out of the path by the Worker's move, and no second move puts it
	// back: the path holds the earlier save, marked, and the later one is
	// kept (I4 says it is somewhere). A save made after that move is the
	// latest at the path, as above.
	decided29 := uncertain && m.second && !m.afterLast
	switch {
	case asBefore:
		// The path's content is the user's last, and what it was before they
		// began; the mark and the record are judged below.
	case acted && (decided28 || decided29):
		// Something is there, where the user left something, and it is somebody's.
		if (at != run.op.before && at != run.op.then && !m.made[at] && !res.links[matrixPath]) || !there && m.latest != "" {
			bad = append(bad, fmt.Sprintf("the path holds %q (there %v), which nobody put there; the user's latest was %q", at, there, m.latest))
		}
	case acted && (there != (m.latest != "") || (there && at != m.latest)):
		// I1.
		bad = append(bad, fmt.Sprintf("the user's latest %q is not at the path, which holds %q (there %v)", m.latest, at, there))
	case acted && there == (m.latest != "") && (!there || at == m.latest):
		// The user's: published as theirs, or marked.
	case uncertain:
	case !there && recorded != "":
		bad = append(bad, fmt.Sprintf("the path is gone (the record says %q) and not marked: a deletion would be published", recorded))
	case there && at != recorded:
		bad = append(bad, fmt.Sprintf("the path holds %q (the record says %q) and is not marked", at, recorded))
	}
	// I2, the mark that must be there: the user changed the path right
	// after a move put a file there, before the Worker read it. What the
	// Worker found was not what it moved there (owner decision 28). Said
	// here of a cell with something done in the staging directory; of any
	// other, by the one expectation below.
	if m.afterInto && m.staged && !uncertain {
		bad = append(bad, "the path was changed right after a move put a file there, and is not marked")
	}
	// Owner decision 28, the outcome it decided: an object somebody put in
	// the staging directory reached the path by a move of the Worker, and
	// nobody acted at the path after. The path keeps it, marked: neither
	// the file of before put back nor the mark cleared (Codex R5-M5, the
	// second wrong outcome of the sixth review).
	if m.into28 != "" && (!uncertain || !there || at != m.into28) {
		bad = append(bad, fmt.Sprintf("%q, which was not the Worker's, was moved to the path; the path holds %q (marked %v): owner decision 28 keeps it there, marked", m.into28, at, uncertain))
	}
	// Owner decision 29, item 1 (I3): an object somebody made in the
	// staging directory is not proven to be a save made at the path,
	// wherever a move of the Worker took it and whenever it was made.
	// Where the path ends holding it, the path is marked: it is not
	// published as a change of this PC, by this look or a later one. So
	// is what was written, through its name there, into the object the
	// Worker read at the path and moved out of it: the object is known,
	// who wrote its bytes is not (Codex R9-H1).
	if there && m.stagingMade[at] && !uncertain {
		bad = append(bad, fmt.Sprintf("the path holds %q, which somebody made in the staging directory, and is not marked: it would be published as a change of this PC", at))
	}
	// I2, the mark of a cell with nothing done in the staging directory:
	// the oracle says whether the path is marked, and the other answer is
	// wrong (Codex R5-M5; the pre-verification of the ninth round, PRE-7:
	// before, a cell that ended by a stop was excused a mark, or its
	// absence, wherever a move had come after an action of the user, or
	// an action after a move). A path is marked there for four things,
	// and for nothing else:
	//   - the user changed it right after a move put a file there, before
	//     the Worker read it (afterInto: owner decision 28), stop or not;
	//   - a move of the Worker took out of the path what is not the object
	//     the Worker read there with the content it read (other): a save
	//     made in the instant before the move, by a rename (which nothing
	//     the Worker can read tells from an object put into the staging
	//     directory) or in place (which nothing tells from a write through
	//     the object's name there: Codex R9-H1). It goes back in place, or
	//     is kept where the user has put something else there since, and
	//     the path is marked, stop or not (owner decision 29, items 1 and
	//     3);
	//   - the user acted at the path while the Worker gave a save its
	//     place back, and that move was made (second): the Worker makes
	//     one correction and no more, and the path is marked (item 3);
	//   - a run ended by a stop while a move that took the user's out of
	//     the path was not judged in the journal (doubt): the next start
	//     finds the save, and holds nothing that proves where it came
	//     from: it puts it back and marks the path (J3; item 1);
	//   - a run ended while the move of a removal was recorded and not
	//     made, and the user had removed the path's file: nothing is at
	//     either end, and nobody can tell who took it away (unmade).
	// What the user did after the Worker read the path and recorded what
	// it found is an ordinary change, with a stop after it or without.
	// Of a cell with something done in the staging directory the lines
	// above say what must be marked (owner decisions 28 and 29, item 1:
	// what the Worker did not make and cannot prove a save is never at
	// the path unmarked); a mark more is not refused there, for what the
	// Worker cannot prove it marks.
	if !m.staged {
		want, why := false, "nothing could make it uncertain"
		switch {
		case m.afterInto:
			want, why = true, "the path was changed right after a move put a file there"
		case m.other:
			want, why = true, "a move took out of the path what is not the object the Worker read there with the content it read"
		case m.second:
			want, why = true, "the user acted at the path while a save was given its place back"
		case res.stopped && m.doubt:
			want, why = true, "a run ended while a move that took the user's out of the path was not judged"
		case res.stopped && m.unmade:
			want, why = true, "a removal recorded was not made, the user removed the file, and the disk does not tell which"
		}
		switch {
		case want && !uncertain:
			bad = append(bad, "not marked, and "+why)
		case !want && uncertain:
			bad = append(bad, "marked, and "+why)
		}
	}
	if run.fail != failNone && res.ledger.GitCommit == matrixTo {
		bad = append(bad, "recorded as applied")
	}
	// I5 after owner decision 28: where what a move of the Worker put at
	// the path was not what it made, or the user changed the path right
	// after such a move, the revision is not recorded as applied (Codex
	// R5-M5, the seventh review).
	if (m.into28 != "" || m.afterInto) && res.ledger.GitCommit == matrixTo {
		bad = append(bad, "recorded as applied, though what a move put at the path was not found as the Worker made it")
	}
	// I5: an application nothing disturbed is recorded, and one that
	// failed leaves nothing of the revision.
	if run.fail == failNone && !res.stopped && m.did == 0 && res.ledger.GitCommit != matrixTo {
		bad = append(bad, "not recorded as applied, and nothing disturbed the application")
	}
	if _, left := res.files["z.md"]; left && run.fail == failMid {
		if _, marked := res.ledger.Uncertain["z.md"]; !marked || !m.staged {
			bad = append(bad, "z.md, a file of the revision that failed, is left")
		}
	}
	return bad
}

// inverted is the outcome with the mark of the path the other way, and
// nothing else changed.
func (res matrixResult) inverted() matrixResult {
	marks := map[string]conflict{}
	for p, c := range res.ledger.Uncertain {
		marks[p] = c
	}
	if _, marked := marks[matrixPath]; marked {
		delete(marks, matrixPath)
	} else {
		marks[matrixPath] = conflict{Mine: sha256Hex([]byte(res.files[matrixPath]))}
	}
	res.ledger.Uncertain = marks
	return res
}

// refused says the oracle refuses the outcome.
func (res matrixResult) refused(run matrixRun) bool { return len(res.check(run)) > 0 }

// matrixCheckEvery: of the cells the generator counts as inert without
// running them, one in so many of each action is run all the same.
const matrixCheckEvery = 8

type matrixCellSpec struct {
	run  matrixRun
	name string
	// inert is, of a cell the generator counts as inert, what in it does
	// nothing, as a run says it (matrixResult.inert), and idle the action
	// and its boundary; "" and nil of a cell that is run for what it
	// names.
	inert string
	idle  *matrixAt
}

// matrixJudged is a cell that was run: what its run told the generator,
// and what the oracle says of it.
type matrixJudged struct {
	trace, recTrace []string
	able, recAble   []uint16
	disks           []string
	bad             []string
	inert, errs     []string
	hung            bool
	open            string
}

// judgeMatrix runs the cells, as many at a time as there are processors,
// and judges each.
func judgeMatrix(t *testing.T, cells []matrixCellSpec) []matrixJudged {
	out := make([]matrixJudged, len(cells))
	var wg sync.WaitGroup
	next := make(chan int)
	// On APFS the cells wait for each other in the kernel: on a Mac of ten
	// cores ten at a time took 91 s, six 60 s, four 40 s, two 49 s, with
	// 747, 342, 149 and 90 s of the system's time.
	workers := max(runtime.GOMAXPROCS(0), 2)
	if runtime.GOOS == "darwin" {
		workers = min(workers, 4)
	}
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				c := cells[i]
				done := make(chan matrixJudged, 1)
				go func() {
					res := runMatrix(t, c.run)
					bad := res.check(c.run)
					if len(bad) == 0 && !res.cell.staged {
						// The oracle judges the mark: the same outcome
						// with the mark of the path the other way is
						// refused, in every cell with nothing done in
						// the staging directory.
						if !res.inverted().refused(c.run) {
							bad = append(bad, "the oracle accepts this outcome with the mark of the path inverted")
						}
					}
					// What the generator counts by, held to what the runs do.
					for _, what := range res.reached {
						bad = append(bad, what+" found nothing to act on and changed something: cells are counted as inert, and not run, by what it finds")
					}
					switch {
					case c.idle != nil && !slices.Contains(res.nothing, *c.idle):
						bad = append(bad, fmt.Sprintf("counted as inert and not run (%s), and run as a check that is not so: what did nothing in it is %q", c.inert, res.inert))
					case c.idle == nil && len(res.unable) > 0:
						bad = append(bad, fmt.Sprintf("%q found nothing to act on, and did in the run this cell continues: the two runs differ", res.unable))
					}
					// The cell's directories go with it: left to the end
					// of the test, they are removed one after another.
					_ = os.RemoveAll(res.cell.dir)
					_ = os.RemoveAll(res.cell.state)
					done <- matrixJudged{res.trace, res.recTrace, res.able, res.recAble, res.disks, bad, res.inert, res.errs, false, res.cell.open}
				}()
				select {
				case out[i] = <-done:
				case <-time.After(60 * time.Second):
					out[i] = matrixJudged{hung: true}
				}
			}
		}()
	}
	for i := range cells {
		next <- i
	}
	close(next)
	wg.Wait()
	return out
}

// inertKind is what did nothing without the boundary: the action and how
// it did nothing.
func inertKind(what string) string {
	head, rest, at := strings.Cut(what, " at ")
	if !at {
		return what
	}
	how := "changed nothing"
	if strings.HasSuffix(rest, "did not end the run") {
		how = "did not end the run"
	}
	return head + ": " + how
}

// It is not parallel: beside the other tests its cells and theirs wait for
// each other in the file system. On a Mac of ten cores the package took 279 s
// so, and 177 s without it, which alone takes 40 s.
func TestPlacementInterleavings(t *testing.T) {
	var (
		failed []string
		// ran counts the cells that were run; inertRan, those of them one
		// of whose actions did nothing, and inert by what did nothing:
		// they are judged, and not counted as cells that show what they
		// name.
		ran, inertRan int
		// open counts the cells whose outcome is a limit (matrixCell.open), by what it is.
		open  = map[string]int{}
		inert = map[string]int{}
		// unrun counts the cells counted as inert and not run, by what
		// does nothing in them; checks are those of them that are run all
		// the same, and seen how many there were of each action.
		unrunCells int
		unrun      = map[string]int{}
		checks     []matrixCellSpec
		seen       = map[string]int{}
	)
	// judge runs the cells of a step of the generation. Those of the
	// later steps are made from what the runs of this one told.
	judge := func(cells []matrixCellSpec, counted bool) []matrixJudged {
		got := judgeMatrix(t, cells)
		var hung []string
		for i, g := range got {
			switch {
			case g.hung:
				hung = append(hung, cells[i].name)
				continue
			case len(g.bad) > 0:
				failed = append(failed, cells[i].name+": "+strings.Join(g.bad, "; ")+fmt.Sprintf(" (the runs returned %q)", g.errs))
			}
			if g.open != "" {
				open[g.open]++
			}
			if !counted {
				continue
			}
			ran++
			if len(g.inert) > 0 {
				inertRan++
				for _, what := range g.inert {
					inert[inertKind(what)]++
				}
			}
		}
		if len(hung) > 0 {
			sort.Strings(hung)
			t.Fatalf("the run did not end: %s", strings.Join(hung, "; "))
		}
		return got
	}
	// idle is a cell whose action finds nothing to act on, as the run it
	// continues told: it is counted, and run only as a check.
	idle := func(r matrixRun, name string, at matrixAt, why string) {
		seen[at.action]++
		if seen[at.action]%matrixCheckEvery == 1 {
			checks = append(checks, matrixCellSpec{r, name, why, &at})
			return
		}
		unrunCells++
		unrun[inertKind(why)]++
	}
	nothing := func(a, boundary string) string { return a + " at " + boundary + " changed nothing" }

	// The runs nobody disturbs: their boundaries, and what each action
	// finds at each. A cell whose one action finds nothing is such a run.
	var bases []matrixCellSpec
	for _, op := range matrixOps {
		for _, fail := range []failMode{failNone, failMid, failAfter} {
			bases = append(bases, matrixCellSpec{
				run:  matrixRun{op: op, fail: fail, probe: func(int, bool) bool { return true }, disks: true},
				name: fmt.Sprintf("%s/fails=%v/nobody", op.name, fail),
			})
		}
	}
	undisturbed := judge(bases, false)

	// One action at each boundary.
	type single struct {
		base  matrixRun
		trace []string
		i     int
		a     action
		name  string
		pairs bool
		// died says the Worker dies here with nothing done on the disk
		// since the boundary before: its start is the one after a death
		// there, and what is done in that recovery is run there.
		died bool
	}
	// ends says that an action ends the run whose record fails before
	// that record is asked for (its own boundary included: the end there
	// comes before it fails). Nothing in the run or in its recovery, which
	// asks for no record, is then of that failure: the cell is the one of
	// the run whose record is written, and is run there.
	diedBefore, ended := 0, 0
	ends := func(base matrixRun, trace []string, i int, a action) bool {
		if base.fail != failAfter || a.name != "stop" && a.name != "crash" ||
			slices.ContainsFunc(trace[:i], func(b string) bool { return strings.HasPrefix(b, "record") }) {
			return false
		}
		ended++
		return true
	}
	var (
		first  []matrixCellSpec
		firsts []single
	)
	then := func(trace []string, i int, b action) bool {
		return b.path || b.name == "stop" || b.name == "crash" || !strings.HasPrefix(trace[i+1], "after ")
	}
	for n, c := range bases {
		base := matrixRun{op: c.run.op, fail: c.run.fail}
		trace := undisturbed[n].trace
		for i := range trace {
			for _, a := range matrixActions {
				r := base
				r.at = map[int]action{i: a}
				s := single{base, trace, i, a, fmt.Sprintf("%s/fails=%v/%d %s/%s", base.op.name, base.fail, i, trace[i], a.name), false, false}
				s.died = a.name == "crash" && i > 0 && undisturbed[n].disks[i] == undisturbed[n].disks[i-1]
				s.pairs = i+1 < len(trace) && a.name != "crash" && a.name != "stop"
				if undisturbed[n].able[i]&matrixBit(a.name) == 0 {
					// With another action at the next boundary it is the
					// cell of that action alone.
					why := nothing(a.name, trace[i])
					idle(r, s.name, matrixAt{a.name, i, false}, why)
					for _, b := range matrixActions {
						if s.pairs && then(trace, i, b) {
							rr := base
							rr.at = map[int]action{i: a, i + 1: b}
							idle(rr, fmt.Sprintf("%s, then %s", s.name, b.name), matrixAt{a.name, i, false}, why)
						}
					}
					continue
				}
				if ends(base, trace, i, a) {
					continue
				}
				// What the cells that continue this one are made from.
				switch {
				case a.name == "stop" || a.name == "crash":
					r.probe = func(_ int, rec bool) bool { return rec }
				case (a.name == "save by rename" || a.name == "write in place") && beforeAMove(trace[i]):
					r.probe = func(k int, rec bool) bool { return !rec && k > i }
				case s.pairs:
					r.probe = func(k int, rec bool) bool { return !rec && k == i+1 }
				}
				first, firsts = append(first, matrixCellSpec{run: r, name: s.name}), append(firsts, s)
			}
		}
	}
	told := judge(first, true)

	// A second action: at a boundary of the recovery that follows a stop
	// or a crash, at a boundary after a save made right before a move, at
	// the next boundary.
	type save struct {
		s           single
		k           int
		b           action
		name        string
		beforeAMove bool
	}
	var (
		second []matrixCellSpec
		saves  []save
	)
	add := func(r matrixRun, name string, sv save) {
		second, saves = append(second, matrixCellSpec{run: r, name: name}), append(saves, sv)
	}
	for n, s := range firsts {
		g := told[n]
		r := s.base
		r.at = map[int]action{s.i: s.a}
		if s.a.name == "stop" || s.a.name == "crash" {
			// The recovery that follows a stop or a crash (Codex
			// R5-M5, the sixth review: crashes too), with every action at
			// each of its boundaries.
			rt := g.recTrace
			if s.died {
				diedBefore++
				rt = nil
			}
			for k := range rt {
				for _, rn := range recoveryActions {
					if rn != "stop" && !actionNamed(rn).path && strings.HasPrefix(rt[k], "after ") {
						continue
					}
					rr := r
					rr.rec = map[int]action{k: actionNamed(rn)}
					name := fmt.Sprintf("%s, recovery %d %s/%s", s.name, k, rt[k], rn)
					if g.recAble[k]&matrixBit(rn) == 0 {
						idle(rr, name, matrixAt{rn, k, true}, nothing(rn, rt[k]))
						continue
					}
					add(rr, name, save{})
				}
			}
		}
		if (s.a.name == "save by rename" || s.a.name == "write in place") && beforeAMove(s.trace[s.i]) {
			// What follows a save made right before a move: the
			// boundaries of this run, not of the one nobody
			// disturbed.
			lt := g.trace
			for k := s.i + 2; k < len(lt); k++ {
				for _, ln := range laterActions {
					b := actionNamed(ln)
					rr := s.base
					rr.at = map[int]action{s.i: s.a, k: b}
					later := fmt.Sprintf("%s, later %d %s/%s", s.name, k, lt[k], ln)
					if g.able[k]&matrixBit(ln) == 0 {
						idle(rr, later, matrixAt{ln, k, false}, nothing(ln, lt[k]))
						continue
					}
					if ends(s.base, lt, k, b) {
						continue
					}
					add(rr, later, save{s, k, b, later, (ln == "save by rename" || ln == "write in place") && beforeAMove(lt[k])})
				}
			}
		}
		if !s.pairs {
			continue
		}
		for _, b := range matrixActions {
			if !then(s.trace, s.i, b) {
				continue
			}
			rr := s.base
			rr.at = map[int]action{s.i: s.a, s.i + 1: b}
			name := fmt.Sprintf("%s, then %s", s.name, b.name)
			switch {
			case s.i+1 >= len(g.trace):
				idle(rr, name, matrixAt{b.name, s.i + 1, false}, b.name+": its boundary of the application was not passed")
			case g.able[s.i+1]&matrixBit(b.name) == 0:
				idle(rr, name, matrixAt{b.name, s.i + 1, false}, nothing(b.name, g.trace[s.i+1]))
			case ends(s.base, g.trace, s.i+1, b):
			default:
				add(rr, name, save{})
			}
		}
	}
	told = judge(second, true)

	// A second save right before the move that gives the first its place
	// back, and a stop at every boundary after it.
	var third []matrixCellSpec
	for n, sv := range saves {
		if !sv.beforeAMove {
			continue
		}
		lt2 := told[n].trace
		for at := sv.k + 1; at < len(lt2); at++ {
			if ends(sv.s.base, lt2, at, actionNamed("stop")) {
				continue
			}
			r3 := sv.s.base
			r3.at = map[int]action{sv.s.i: sv.s.a, sv.k: sv.b, at: actionNamed("stop")}
			third = append(third, matrixCellSpec{run: r3, name: fmt.Sprintf("%s, and %d %s/stop", sv.name, at, lt2[at])})
		}
	}
	judge(third, true)
	judge(checks, true)

	sort.Strings(failed)
	// A cell whose injected action did nothing shows nothing of what it
	// names: it is not counted.
	cells := ran + unrunCells
	// The cells that have a limit are no part of what passes here: a line of their own says so, and is skipped.
	for what, n := range open {
		t.Run("open", func(t *testing.T) {
			t.Skipf("A LIMIT, accepted for a time by owner decision 46, 8, and no pass: %d cells: %s", n, what)
		})
	}
	t.Logf("%d cells counted (every action in them did something); %d more have an action that does nothing, and are not counted", ran-inertRan, inertRan+unrunCells)
	t.Logf("%d cells: %d were run and judged, %d of them inert (%d of those as a check of the ones not run); %d were not run, their action finding nothing to act on in the run they continue; and the %d runs nobody disturbs were judged", cells, ran, inertRan, len(checks), unrunCells, len(bases))
	t.Logf("%d of the crashes leave the disk of the one before: each was run, and the actions in the recovery after it only in the recovery after that one", diedBefore)
	t.Logf("%d cells end the run whose record fails before that record: each is the cell of the run whose record is written, and is run and counted there", ended)
	for _, by := range []struct {
		what string
		n    map[string]int
	}{{"did nothing, %d times: %s", inert}, {"not run, %d cells: %s", unrun}} {
		kinds := make([]string, 0, len(by.n))
		for k := range by.n {
			kinds = append(kinds, k)
		}
		sort.Strings(kinds)
		for _, k := range kinds {
			t.Logf("  "+by.what, by.n[k], k)
		}
	}
	if len(failed) > 0 {
		t.Fatalf("%d of %d cells failed:\n%s", len(failed), cells, strings.Join(failed, "\n"))
	}
}
