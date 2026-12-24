// The interleavings are run where the Worker places by an exchange
// (ADR-037 A 1): elsewhere the limit owner decision 27 accepted (A 8)
// makes some of the invariants untrue by design.

//go:build darwin || linux

package configsync

import (
	"context"
	"encoding/json"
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

// The interleavings of ADR-037 A, over the placement itself: every step
// boundary the placement passes (each call of its fault seam: staging,
// verification, before and after each exchange, the hold, each step of
// the undoing, the clean-up, each journal write), every outside action at
// it, alone and two at consecutive boundaries, for a replacement, a new
// file and a removal, in an application that is made and in one that
// fails after it and is undone, in either kind of scope. Each cell checks
// the invariants:
//
//   - no content that existed, and is not that path's content before or
//     to be, is gone from the scope, unless an outside action replaced it
//     where it stood;
//   - nothing outside the planned paths and the Worker's own directories
//     is made or changed (a directory a link points to stays empty);
//   - nothing the Worker did not verify is recorded as applied;
//   - a failed or interrupted application leaves nothing at the path that
//     would be published as a change the user did not make: the path holds
//     what it held, or what an outside action put there, or is a conflict
//     (owner decision 28);
//   - the record and the journal agree after the recovery;
//   - every run ends.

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

// action is an outside action at a boundary. It returns the contents it
// replaced where they stood (a user's own write over their own save),
// and the contents it made.
type action struct {
	name string
	do   func(m *matrixCell) error
}

// errStop is the stop signal: what the look's context returns.
var errStop = context.Canceled

var matrixActions = []action{
	{"write in place", func(m *matrixCell) error { return m.writeInPlace() }},
	{"save by rename", func(m *matrixCell) error { return m.saveByRename() }},
	{"delete", func(m *matrixCell) error { return m.delete() }},
	{"create", func(m *matrixCell) error { return m.create() }},
	{"staged replaced by rename", func(m *matrixCell) error { return m.replaceStaged(false) }},
	{"staged replaced by a link", func(m *matrixCell) error { return m.replaceStaged(true) }},
	{"staging replaced by a link", func(m *matrixCell) error { return m.replaceStaging() }},
	{"a staged name made first", func(m *matrixCell) error { return m.preCreate() }},
	{"stop", func(*matrixCell) error { return errStop }},
	{"crash", func(*matrixCell) error { panic(crash{}) }},
}

type matrixCell struct {
	t    *testing.T
	dir  string
	n    int
	made map[string]bool // contents outside actions made
	gone map[string]bool // contents an outside action replaced where they stood
	// after says an outside action ran after the read-back of the path.
	after bool
	// removed says an outside action removed the file at the path.
	removed bool
	// outReplaced says an outside action replaced, in the staging
	// directory, something that was not the Worker's new content: what
	// came out of the path.
	outReplaced bool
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

func (m *matrixCell) writeInPlace() error {
	if err := os.MkdirAll(filepath.Dir(m.abs(matrixPath)), 0o755); err != nil {
		return nil
	}
	m.replacing(matrixPath)
	// (Through a new handle; not through a link: what an outside action
	// does through a link is not the Worker's.)
	f, err := os.OpenFile(m.abs(matrixPath), os.O_WRONLY|os.O_CREATE|os.O_TRUNC|syscall.O_NOFOLLOW, 0o644)
	if err != nil {
		return nil
	}
	defer f.Close()
	_, _ = f.WriteString(m.content("mine"))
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
	_ = os.Rename(tmp, m.abs(matrixPath))
	return nil
}

func (m *matrixCell) delete() error {
	m.replacing(matrixPath)
	if os.Remove(m.abs(matrixPath)) == nil {
		m.removed = true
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
	defer f.Close()
	_, _ = f.WriteString(m.content("made"))
	return nil
}

// staged is the first entry of the staging directory, "" for none.
func (m *matrixCell) staged() string {
	entries, err := os.ReadDir(m.abs(tmpDir))
	if err != nil || len(entries) == 0 {
		return ""
	}
	return entries[0].Name()
}

func (m *matrixCell) replaceStaged(link bool) error {
	name := m.staged()
	if name == "" {
		return nil
	}
	at := m.abs(tmpDir + "/" + name)
	m.replacing(tmpDir + "/" + name)
	if data, err := os.ReadFile(at); err == nil && string(data) != matrixNext {
		// What came out of the path, replaced in the staging directory.
		m.outReplaced = true
	}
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

func (m *matrixCell) replaceStaging() error {
	if _, err := os.Lstat(m.abs(tmpDir)); err != nil {
		return nil
	}
	if err := os.Rename(m.abs(tmpDir), m.abs("moved-tmp")); err != nil {
		return nil
	}
	_ = os.MkdirAll(m.abs("victim"), 0o755)
	_ = os.Symlink("victim", m.abs(tmpDir))
	return nil
}

func (m *matrixCell) preCreate() error {
	if info, err := os.Lstat(m.abs(tmpDir)); err != nil || !info.IsDir() {
		return nil
	}
	for _, name := range []string{"0", "1", "held-0", "undo-0-1"} {
		f, err := os.OpenFile(m.abs(tmpDir+"/"+name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			continue
		}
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
		data, err := os.ReadFile(p)
		if err == nil {
			out[rel] = string(data)
		}
		return nil
	})
	return out, links
}

// matrixRun is one run of a cell: the operation, whether the application
// fails after it (a second change refused at its commit), and the outside
// actions at boundaries by the index of the boundary.
type matrixRun struct {
	op    matrixOp
	fails bool
	user  bool
	at    map[int]action
}

type matrixResult struct {
	undoFailed bool
	trace      []string
	applied    bool
	conflicts  map[string]conflict
	journal    *journal
	err        error
	files      map[string]string
	links      map[string]bool
	cell       *matrixCell
}

func runMatrix(t *testing.T, run matrixRun) (res matrixResult) {
	t.Helper()
	dir := t.TempDir()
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
	if run.fails {
		changes = append(changes, change{Path: "z.md", After: sum("z\n")})
	}
	contents := map[string][]byte{sum(matrixNext): []byte(matrixNext), sum("z\n"): []byte("z\n"), sum(matrixPrev): []byte(matrixPrev)}
	content := func(s string) ([]byte, bool) { d, ok := contents[s]; return d, ok }
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	var saved []byte
	save := func(j *journal) error {
		raw, err := json.Marshal(j)
		if err != nil {
			return err
		}
		saved = raw
		return nil
	}
	readBack := -1
	fault := func(step, p string) error {
		i := len(res.trace)
		res.trace = append(res.trace, step+" "+p)
		if step == "readback" && p == matrixPath {
			readBack = i
		}
		if run.fails && step == "commit" && p == "z.md" {
			if a, ok := run.at[i]; ok {
				if readBack >= 0 {
					m.after = true
				}
				if err := a.do(m); err != nil {
					return err
				}
			}
			return errors.New("the disk said no")
		}
		if a, ok := run.at[i]; ok {
			if readBack >= 0 && i > readBack {
				m.after = true
			}
			return a.do(m)
		}
		return nil
	}
	// (Not flushed to the disk: no cell stops the machine.)
	tr := tree{root: root, fault: fault, unsynced: true}
	var pl *placer
	crashed := func() (out bool) {
		defer func() {
			if r := recover(); r != nil {
				if _, ours := r.(crash); !ours {
					panic(r)
				}
				out = true
			}
		}()
		j := &journal{Version: journalVersion, Changes: changes}
		if err := save(j); err != nil {
			t.Fatal(err)
		}
		pl, err = tr.begin(j, save)
		if err != nil {
			res.err = err
			return false
		}
		pl.old = content
		err = pl.stage(changes, content)
		if err == nil {
			err = pl.commit(changes)
		}
		if err == nil {
			res.applied = true
			_, err = pl.clean()
			res.err = err
			return false
		}
		res.err = err
		if uerr := pl.undo(); uerr != nil {
			res.err, res.undoFailed = errors.Join(err, uerr), true
		}
		res.conflicts = pl.conflicts()
		res.journal = pl.j
		return false
	}()
	if pl != nil {
		pl.close()
	}
	// The start, or the look, that follows an undoing that did not end:
	// the journal on disk, a tree without outside actions, the undoing
	// again (the record was not written). Twice at most.
	for try := 0; try < 2 && (crashed || res.undoFailed); try++ {
		crashed = false
		var j journal
		if err := json.Unmarshal(saved, &j); err != nil {
			t.Fatal(err)
		}
		tr2 := tree{root: root, unsynced: true}
		p2, err := tr2.resume(&j, save)
		if err != nil {
			res.err, res.undoFailed = err, true
			continue
		}
		p2.old = content
		uerr := p2.undo()
		res.err, res.undoFailed = uerr, uerr != nil
		res.conflicts = p2.conflicts()
		res.journal = p2.j
		res.applied = false
		p2.close()
	}
	res.files, res.links = m.files()
	return res
}

// check returns what the run breaks of the invariants.
func (res matrixResult) check(run matrixRun) []string {
	var bad []string
	m := res.cell
	present := map[string]bool{}
	for _, c := range res.files {
		present[c] = true
	}
	// Nothing is lost.
	for c := range m.made {
		if !present[c] && !m.gone[c] {
			bad = append(bad, fmt.Sprintf("lost %q", c))
		}
	}
	if res.files["other.md"] != "o\n" {
		bad = append(bad, "other.md changed")
	}
	// Nothing outside is made or changed.
	for p := range res.files {
		switch {
		case p == matrixPath || p == "other.md" || p == "z.md" || p == "d/.~save":
		case strings.HasPrefix(p, tmpDir+"/"), strings.HasPrefix(p, asideDir+"/"), strings.HasPrefix(p, "moved-tmp/"):
		default:
			bad = append(bad, "made "+p)
		}
	}
	for p := range res.links {
		switch {
		case p == matrixPath:
		case p == tmpDir, strings.HasPrefix(p, tmpDir+"/"), strings.HasPrefix(p, asideDir+"/"), strings.HasPrefix(p, "moved-tmp/"):
		default:
			bad = append(bad, "a link at "+p)
		}
	}
	at, there := res.files[matrixPath]
	_, conflicting := res.conflicts[matrixPath]
	// No link stands at the path, but one an outside action made of
	// what came out of it, or one put there right after it was verified
	// (owner decision 28: a conflict).
	if res.links[matrixPath] && !conflicting && !m.outReplaced {
		bad = append(bad, "a link at the path")
	}
	if res.undoFailed {
		bad = append(bad, "not undone after the looks that follow")
	}
	// A user's content: written, saved or made at the path by an outside
	// action (not one put into the staging directory).
	users := func(c string) bool {
		return m.made[c] && (strings.HasPrefix(c, "mine ") || strings.HasPrefix(c, "save ") || strings.HasPrefix(c, "made "))
	}
	switch {
	case res.applied && there && at != run.op.then && !users(at):
		// Nothing unverified is recorded as applied.
		bad = append(bad, fmt.Sprintf("applied, and the path holds %q", at))
	case res.applied && !there && run.op.then != "" && !m.removed && !userRemoved(m):
		bad = append(bad, "applied, and the path is gone")
	case res.applied, conflicting:
		// (A conflict: owner decision 28.)
	case !there && (run.op.before == "" || m.removed || userRemoved(m) || m.gone[run.op.before]):
	case !there:
		bad = append(bad, "failed, and the path is gone")
	case at == run.op.before, users(at):
	case at == run.op.then:
		bad = append(bad, "failed, and the path holds the new content without a conflict")
	default:
		bad = append(bad, fmt.Sprintf("failed, and the path holds %q without a conflict", at))
	}
	// The record and the journal agree.
	if res.journal != nil {
		l := ledger{Kind: "tenant"}
		if run.user {
			l.Kind = "user"
		}
		var held map[string]conflict
		for _, c := range res.journal.Changes {
			if st := res.journal.Steps[c.Path]; st != nil && st.Conflict {
				if held == nil {
					held = map[string]conflict{}
				}
				held[c.Path] = conflict{}
			}
		}
		if len(held) != len(res.conflicts) {
			bad = append(bad, "the conflicts are not the journal's")
		}
	}
	return bad
}

// userRemoved says whether an outside action took the staging directory
// away, with what was in it.
func userRemoved(m *matrixCell) bool {
	_, err := os.Lstat(m.abs("moved-tmp"))
	return err == nil
}

func TestPlacementInterleavings(t *testing.T) {
	t.Parallel()
	type cell struct {
		run  matrixRun
		name string
	}
	var cells []cell
	for _, op := range matrixOps {
		for _, fails := range []bool{false, true} {
			for _, user := range []bool{false, true} {
				base := matrixRun{op: op, fails: fails, user: user}
				trace := runMatrix(t, base).trace
				for i := range trace {
					for _, a := range matrixActions {
						r := base
						r.at = map[int]action{i: a}
						cells = append(cells, cell{r, fmt.Sprintf("%s/fails=%v/user=%v/%d %s/%s", op.name, fails, user, i, trace[i], a.name)})
						if i+1 >= len(trace) || a.name == "crash" || a.name == "stop" {
							continue
						}
						for _, b := range matrixActions {
							r := base
							r.at = map[int]action{i: a, i + 1: b}
							cells = append(cells, cell{r, fmt.Sprintf("%s/fails=%v/user=%v/%d %s/%s, then %s", op.name, fails, user, i, trace[i], a.name, b.name)})
						}
					}
				}
			}
		}
	}
	// The cells are independent (each has a directory of its own) and
	// are run a few at a time: the package's tests are to end within the
	// default timeout of go test.
	var (
		mu     sync.Mutex
		failed []string
		hung   []string
		wg     sync.WaitGroup
		next   = make(chan cell)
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
