// The interleavings are run where the Worker places by an exchange
// (ADR-037 A 1): elsewhere the limit owner decision 27 accepted (A 8)
// makes some of the invariants untrue by design.

//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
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
// fails in the middle (a second change refused) and one that fails after
// every change was made (the record of the revision is not written); after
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
//     user's. Where nothing could have made the path uncertain, it is not
//     marked (Codex N1): in an application that is made, with no stop,
//     nothing put in the staging directory and nothing done at the path
//     right after a move; and in one that fails and is undone, with no
//     stop, nothing put in the staging directory and nothing done at the
//     path from the Worker's first move there on;
//   - I4: no content an outside action made, or that the path held, is
//     gone from the scope, unless an outside action replaced or deleted it
//     where it stood; nothing outside the planned paths and the Worker's
//     own directories is made or changed; no link is followed;
//   - every run ends, the staging directory is gone, and so is the journal.
//
// What it does not prove: an action in the instant between a move and the
// Worker's open of what the move put in the staging directory (ADR-037 A
// 1, the residual instant, a question to the owner) is not run, only a
// stop or a crash there; and the file system is the one the test runs on
// (APFS on macOS, ext4 or what the runner has on Linux).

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
	failMid            // a second change (z.md) refused at its commit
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
	// "after" was reached); afterMove, that the user acted from then on.
	moved, afterMove bool
	// parent says an outside action moved the path's directory away and
	// put a link in its place.
	parent bool
}

func (m *matrixCell) abs(rel string) string { return filepath.Join(m.dir, filepath.FromSlash(rel)) }

func (m *matrixCell) content(tag string) string {
	m.n++
	c := fmt.Sprintf("%s %d\n", tag, m.n)
	m.made[c] = true
	return c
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
	if m.looked {
		m.late = true
	}
	if m.moved {
		m.afterMove = true
	}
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
	m.staged = true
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

func (m *matrixCell) writeEntry() error {
	name := m.entry()
	if name == "" {
		return nil
	}
	// Into an object that holds what a user had: what came out of the
	// path, or a copy of it. Not into a file the Worker is writing, or
	// one that holds the revision's content: what is written into the
	// Worker's own files is not anybody's.
	if data, err := os.ReadFile(m.abs(tmpDir + "/" + name)); err != nil || len(data) == 0 || string(data) == matrixNext || string(data) == "z\n" {
		return nil
	}
	m.replacing(tmpDir + "/" + name)
	f, err := os.OpenFile(m.abs(tmpDir+"/"+name), os.O_WRONLY|os.O_TRUNC|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil
	}
	m.staged = true
	_, _ = f.WriteString(m.content("evil"))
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
	m.staged = true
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
		m.staged = true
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
}

type matrixResult struct {
	trace     []string // the boundaries of the application
	recTrace  []string // the boundaries of the recoveries
	stopped   bool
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
	m := &matrixCell{t: t, dir: dir, made: map[string]bool{}, gone: map[string]bool{}}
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
	l := ledger{Version: ledgerVersion, ScopeID: "s", Kind: "user", GitCommit: matrixFrom}
	if err := l.save(state); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	// at runs the action of a boundary: of the application (trace, at)
	// or of a recovery (recTrace, rec).
	at := func(trace *[]string, acts map[int]action, step, p string) error {
		i := len(*trace)
		*trace = append(*trace, step+" "+p)
		if step == "place" && p == matrixPath {
			m.looked = true
		}
		if step == "after" && p == matrixPath {
			m.moved = true
		}
		a, ok := acts[i]
		if !ok {
			return nil
		}
		if a.path && step == "after" {
			res.after = true
		}
		if a.path {
			m.before = ""
			if data, err := os.ReadFile(m.abs(matrixPath)); err == nil {
				m.before = string(data)
			}
		}
		if a.name == "stop" || a.name == "crash" {
			res.stopped = true
		}
		return a.do(m)
	}
	fault := func(step, p string) error {
		if err := at(&res.trace, run.at, step, p); err != nil {
			return err
		}
		if run.fail == failMid && step == "commit" && p == "z.md" {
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
				next.GitCommit = matrixTo
				return next.save(state)
			},
			warn: func(string, error) {},
		}
	}
	// One run, which a crash (a panic of the seam) ends as a stop does.
	guarded := func(f func() error) (err error) {
		defer func() {
			if r := recover(); r != nil {
				if _, ours := r.(crash); !ours {
					panic(r)
				}
				err = errStop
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
	rfault := func(step, p string) error { return at(&res.recTrace, run.rec, step, p) }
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
	if nothing {
		m.acted = false
	}
	// Owner decision 28: where nothing can tell which of two is the
	// latest (what the Worker found at the path right after a move, and a
	// save that came out of it), the path stays as it is, marked, and the
	// save is kept. Only where something could have made it so.
	decided28 := uncertain && (m.staged || res.after || res.stopped)
	switch {
	case asBefore:
		// The path's content is not judged; the mark and the record are.
	case m.acted && decided28:
	case m.acted && (there != (m.latest != "") || (there && at != m.latest)):
		// I1.
		bad = append(bad, fmt.Sprintf("the user's latest %q is not at the path, which holds %q (there %v)", m.latest, at, there))
	case m.acted && there == (m.latest != "") && (!there || at == m.latest):
		// The user's: published as theirs, or marked.
	case uncertain:
	case !there && recorded != "":
		bad = append(bad, fmt.Sprintf("the path is gone (the record says %q) and not marked: a deletion would be published", recorded))
	case there && at != recorded:
		bad = append(bad, fmt.Sprintf("the path holds %q (the record says %q) and is not marked", at, recorded))
	}
	if run.fail == failNone && !res.stopped && !m.staged && !res.after && uncertain {
		bad = append(bad, "marked where nothing could make it uncertain")
	}
	if run.fail != failNone && !res.stopped && !m.staged && !m.afterMove && uncertain {
		// A save made before the Worker's move was given its place back,
		// and is an ordinary change (Codex N1).
		bad = append(bad, "marked, and nobody acted after the Worker moved anything there")
	}
	if run.fail != failNone && res.ledger.GitCommit == matrixTo {
		bad = append(bad, "recorded as applied")
	}
	return bad
}

type matrixCellSpec struct {
	run  matrixRun
	name string
}

func matrixCells(t *testing.T) []matrixCellSpec {
	var cells []matrixCellSpec
	for _, op := range matrixOps {
		for _, fail := range []failMode{failNone, failMid, failAfter} {
			base := matrixRun{op: op, fail: fail}
			trace := runMatrix(t, base).trace
			for i := range trace {
				for _, a := range matrixActions {
					if !a.path && a.name != "stop" && a.name != "crash" && strings.HasPrefix(trace[i], "after ") {
						// The residual instant (ADR-037 A 1): not run.
						continue
					}
					r := base
					r.at = map[int]action{i: a}
					name := fmt.Sprintf("%s/fails=%v/%d %s/%s", op.name, fail, i, trace[i], a.name)
					cells = append(cells, matrixCellSpec{r, name})
					if a.name == "stop" {
						// The recovery that follows, with every action at
						// each of its boundaries.
						rt := runMatrix(t, r).recTrace
						for k := range rt {
							for _, rn := range recoveryActions {
								if rn != "stop" && !actionNamed(rn).path && strings.HasPrefix(rt[k], "after ") {
									continue
								}
								rr := r
								rr.rec = map[int]action{k: actionNamed(rn)}
								cells = append(cells, matrixCellSpec{rr, fmt.Sprintf("%s, recovery %d %s/%s", name, k, rt[k], rn)})
							}
						}
					}
					if (a.name == "save by rename" || a.name == "write in place") && beforeAMove(trace[i]) {
						// What follows a save made right before a move: the
						// boundaries of this run, not of the one nobody
						// disturbed.
						lt := runMatrix(t, r).trace
						for k := i + 2; k < len(lt); k++ {
							for _, ln := range laterActions {
								b := actionNamed(ln)
								rr := base
								rr.at = map[int]action{i: a, k: b}
								later := fmt.Sprintf("%s, later %d %s/%s", name, k, lt[k], ln)
								cells = append(cells, matrixCellSpec{rr, later})
								if (ln != "save by rename" && ln != "write in place") || !beforeAMove(lt[k]) {
									continue
								}
								// A second save right before the move that
								// gives the first its place back, and a stop
								// at every boundary after it.
								lt2 := runMatrix(t, rr).trace
								for n := k + 1; n < len(lt2); n++ {
									r3 := base
									r3.at = map[int]action{i: a, k: b, n: actionNamed("stop")}
									cells = append(cells, matrixCellSpec{r3, fmt.Sprintf("%s, and %d %s/stop", later, n, lt2[n])})
								}
							}
						}
					}
					if i+1 >= len(trace) || a.name == "crash" || a.name == "stop" {
						continue
					}
					for _, b := range matrixActions {
						if !b.path && b.name != "stop" && b.name != "crash" && strings.HasPrefix(trace[i+1], "after ") {
							continue
						}
						r := base
						r.at = map[int]action{i: a, i + 1: b}
						cells = append(cells, matrixCellSpec{r, fmt.Sprintf("%s, then %s", name, b.name)})
					}
				}
			}
		}
	}
	return cells
}

func TestPlacementInterleavings(t *testing.T) {
	t.Parallel()
	cells := matrixCells(t)
	var (
		mu     sync.Mutex
		failed []string
		hung   []string
		wg     sync.WaitGroup
		next   = make(chan matrixCellSpec)
	)
	for range max(runtime.GOMAXPROCS(0), 2) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for c := range next {
				done := make(chan []string, 1)
				go func() {
					res := runMatrix(t, c.run)
					done <- res.check(c.run)
				}()
				select {
				case bad := <-done:
					if len(bad) > 0 {
						mu.Lock()
						failed = append(failed, c.name+": "+strings.Join(bad, "; "))
						mu.Unlock()
					}
				case <-time.After(60 * time.Second):
					mu.Lock()
					hung = append(hung, c.name)
					mu.Unlock()
				}
			}
		}()
	}
	for _, c := range cells {
		next <- c
	}
	close(next)
	wg.Wait()
	if len(hung) > 0 {
		sort.Strings(hung)
		t.Fatalf("the run did not end: %s", strings.Join(hung, "; "))
	}
	sort.Strings(failed)
	t.Logf("%d cells", len(cells))
	if len(failed) > 0 {
		t.Fatalf("%d of %d cells failed:\n%s", len(failed), len(cells), strings.Join(failed, "\n"))
	}
}
