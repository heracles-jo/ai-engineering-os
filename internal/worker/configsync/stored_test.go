//go:build darwin || linux

package configsync

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec/spectest"
)

// The stored forms, and the builds that meet them (the owner's decision 29
// of 2026-12-26, item 5: the record of version 3, the journal of version 4
// and the forms stored with them are approved, and the keeping of what was
// there, the reading across versions and what an upgrade and a downgrade
// do must be verified). The table is in the evidence of the task
// (context/evidence/P1-003J/README.md, "저장 형식의 표"); each row there
// that a test of this package runs names the test, and the rows that were
// run across two builds on one disk, once, by hand, say so.
//
// What is held here:
//
//   - upgrade: what the Worker of main (b0eca3d) and the development
//     builds of this branch wrote is read whole, or refused with nothing
//     written. The files under testdata/stored were written by those
//     builds (their code, run in a scratch tree; see the README there).
//   - downgrade: nothing this build leaves in the state directory is
//     something the Worker of main reads. mainReadsRecord and
//     mainReadsJournal are its two rules, copied.
//   - the moment between: a scope whose record main still reads holds
//     nothing this build did.

// storedFile is a file under testdata/stored.
func storedFile(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "stored", filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// storedTree is every file under dir by its path, with the SHA-256 of
// what it holds ("dir" for a directory).
func storedTree(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		if d.IsDir() {
			out[filepath.ToSlash(rel)] = "dir"
			return nil
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(raw)
		out[filepath.ToSlash(rel)] = hex.EncodeToString(sum[:])
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// storedDiff names what differs between two trees.
func storedDiff(before, after map[string]string) []string {
	var out []string
	for p, was := range before {
		if now, there := after[p]; !there {
			out = append(out, "gone "+p)
		} else if now != was {
			out = append(out, "changed "+p)
		}
	}
	for p := range after {
		if _, was := before[p]; !was {
			out = append(out, "new "+p)
		}
	}
	sort.Strings(out)
	return out
}

// mainReadsRecord is the rule by which the Worker of main (b0eca3d) takes
// a record, from its loader (internal/worker/configsync/ledger.go there,
// loadLedger; ledgerVersion is 2):
//
//	if err := json.Unmarshal(raw, into); err != nil { … is not what this Worker wrote … }
//	if (l.Version != ledgerVersion && l.Version != 1) || l.ScopeID != scopeID || l.Kind != kind {
//		return ledger{}, errors.New("configsync: the record of this scope is of another scope or another version")
//	}
//
// A record it takes, it writes again with the entries it knows. The record
// is reduced here to the three entries the rule looks at.
func mainReadsRecord(raw []byte, scopeID, kind string) bool {
	var l struct {
		Version int    `json:"version"`
		ScopeID string `json:"scopeId"`
		Kind    string `json:"kind"`
	}
	if json.Unmarshal(raw, &l) != nil {
		return false
	}
	return (l.Version == 2 || l.Version == 1) && l.ScopeID == scopeID && l.Kind == kind
}

// mainReadsJournal is the same for the journal (loadJournal there;
// journalVersion is 1):
//
//	if j.Version != journalVersion {
//		return nil, errors.New("configsync: the journal is of another version")
//	}
func mainReadsJournal(raw []byte) bool {
	var j struct {
		Version int `json:"version"`
	}
	return json.Unmarshal(raw, &j) == nil && j.Version == 1
}

// Upgrade, the record. The two records under testdata/stored/main-b0eca3d
// are what main's Worker wrote for a PC at rest that holds one of
// everything its record can hold. This Worker reads each whole, and what
// it writes forward holds every entry with what it held: only the version
// is another, nothing is added, and main no longer reads it.
func TestStoredARecordOfMainIsReadWholeAndWrittenForward(t *testing.T) {
	t.Parallel()
	for _, f := range []struct {
		file, scope, kind string
		holds             []string
	}{
		{"main-b0eca3d/record-user.json", spectest.ID('s', 1), "user",
			[]string{"conflicts", "dir", "files", "held", "proposed", "refusedFiles", "surveyed", "why", "pending", "unsynced", "drift", "pack", "gitCommit", "revisionId", "seq"}},
		{"main-b0eca3d/record-tenant.json", spectest.ID('s', 2), "tenant",
			[]string{"files", "drift", "pack", "gitCommit", "revisionId", "seq"}},
	} {
		t.Run(f.kind, func(t *testing.T) {
			t.Parallel()
			raw := storedFile(t, f.file)
			var was map[string]any
			if err := json.Unmarshal(raw, &was); err != nil {
				t.Fatal(err)
			}
			for _, entry := range f.holds {
				if _, there := was[entry]; !there {
					t.Fatalf("the record main wrote holds no %q: the file is not what the test says", entry)
				}
			}
			if !mainReadsRecord(raw, f.scope, f.kind) {
				t.Fatal("the rule copied from main does not read main's own record")
			}
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, ledgerFile), raw, 0o600); err != nil {
				t.Fatal(err)
			}
			l, found, err := readLedger(dir, f.scope)
			if err != nil || !found {
				t.Fatalf("read: found %v, %v", found, err)
			}
			if !l.forward() {
				t.Fatal("the record is not taken for an older one")
			}
			if err := l.save(dir); err != nil {
				t.Fatal(err)
			}
			written, err := os.ReadFile(filepath.Join(dir, ledgerFile))
			if err != nil {
				t.Fatal(err)
			}
			var now map[string]any
			if err := json.Unmarshal(written, &now); err != nil {
				t.Fatal(err)
			}
			for entry, held := range was {
				if entry == "version" {
					continue
				}
				if !reflect.DeepEqual(now[entry], held) {
					t.Errorf("%q held %v and holds %v after it was written forward", entry, held, now[entry])
				}
			}
			for entry := range now {
				if _, there := was[entry]; !there {
					t.Errorf("%q was added to a record that was only read and written forward", entry)
				}
			}
			if now["version"] != float64(ledgerVersion) {
				t.Errorf("version %v", now["version"])
			}
			if mainReadsRecord(written, f.scope, f.kind) {
				t.Error("main still reads the record this Worker wrote")
			}
		})
	}
}

// Upgrade, the journal of main. The two journals are what main's Worker
// left when it stopped in an application (before a file was placed, and
// after the last). This Worker reads each as written: every entry of the
// head with what it held. (What it then does with one is held by the
// tests of a journal of version 1 and was run on main's own directories:
// the table.)
func TestStoredAJournalOfMainIsReadAsWritten(t *testing.T) {
	t.Parallel()
	for _, file := range []string{"main-b0eca3d/journal-stopped.json", "main-b0eca3d/journal-placed.json"} {
		t.Run(file, func(t *testing.T) {
			t.Parallel()
			raw := storedFile(t, file)
			if !mainReadsJournal(raw) {
				t.Fatal("the rule copied from main does not read main's own journal")
			}
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, journalFile), raw, 0o600); err != nil {
				t.Fatal(err)
			}
			j, err := loadJournal(dir)
			if err != nil || j == nil {
				t.Fatalf("%v, %v", j, err)
			}
			var was struct {
				Version              int
				FromCommit, ToCommit string
				ToRevision           string
				Changes              []change
			}
			if err := json.Unmarshal(raw, &was); err != nil {
				t.Fatal(err)
			}
			if len(was.Changes) != 4 || was.ToRevision == "" || was.FromCommit == "" {
				t.Fatalf("the file is not what the test says: %+v", was)
			}
			if j.Version != 1 || j.FromCommit != was.FromCommit || j.ToCommit != was.ToCommit || j.ToRevision != was.ToRevision || !reflect.DeepEqual(j.Changes, was.Changes) {
				t.Fatalf("read %+v, written %+v", j, was)
			}
		})
	}
}

// Upgrade, the journals of the development builds of this branch that
// wrote version 4 (none was released; two Macs ran some of them for the
// measurements). Each directory holds the head and the log a build left
// when it stopped in an application. This Worker reads each, and each
// lacks what its row of the table says it lacks: that is what makes the
// reading of it a row of its own.
func TestStoredJournalsOfEarlierBuildsOfThisBranchAreRead(t *testing.T) {
	t.Parallel()
	for _, f := range []struct {
		build                string
		root, ways, unproven bool
	}{
		{"dev-a47726a", false, false, false},
		{"dev-ad319a7", false, false, false},
		{"dev-ea32584", true, false, false},
		{"dev-851c537", true, true, false},
		{"dev-9a1f65f", true, true, false},
	} {
		t.Run(f.build, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			for _, name := range []string{journalFile, logFile} {
				if err := os.WriteFile(filepath.Join(dir, name), storedFile(t, f.build+"/"+name), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			j, err := loadJournal(dir)
			if err != nil || j == nil {
				t.Fatalf("%v, %v", j, err)
			}
			if j.Version != journalVersion || len(j.Changes) != 4 || len(j.Steps) == 0 {
				t.Fatalf("version %d, %d changes, %d steps", j.Version, len(j.Changes), len(j.Steps))
			}
			if (j.Root != "") != f.root {
				t.Errorf("root %q", j.Root)
			}
			ways := false
			for _, st := range j.Steps {
				ways = ways || len(st.Ways) > 0
				if st.Unproven {
					t.Error("a step says unproven")
				}
			}
			if ways != f.ways {
				t.Errorf("ways recorded: %v", ways)
			}
			if mainReadsJournal(storedFile(t, f.build+"/"+journalFile)) {
				t.Error("main reads this journal")
			}
		})
	}
}

// Upgrade, a journal this Worker does not read: version 2 and 3 as two
// development builds wrote them (86c0978, d02c806), and a version not
// written yet. In either scope the Worker says so by name at every look,
// the commands refuse, and nothing is written: not the journal, not the
// record, not a file of the scope. The other scope is followed.
//
// The record beside the journal is of this Worker's version, or of the
// version before (the two builds wrote records of version 2). The record
// of before is the one thing written: it is brought forward as any is,
// with every entry as it was (the look writes it before it comes to the
// journal, which is judged in one place: tree.ownJournal). It is by that
// record that the commands can name the journal: beside a record of
// before they would send the user to run the Worker, which does nothing
// here. Leaving the record was tried and taken back for that reason.
func TestStoredAJournalThisWorkerDoesNotReadIsRefusedAndNothingIsWritten(t *testing.T) {
	t.Parallel()
	later := func(t *testing.T) []byte {
		var j map[string]any
		if err := json.Unmarshal(storedFile(t, "dev-9a1f65f/journal.json"), &j); err != nil {
			t.Fatal(err)
		}
		j["version"] = journalVersion + 1
		raw, _ := json.Marshal(j)
		return raw
	}
	for _, f := range []struct {
		name    string
		journal func(t *testing.T) []byte
		log     string
		says    string
	}{
		{"version 2 of 86c0978", func(t *testing.T) []byte { return storedFile(t, "dev-86c0978/journal.json") }, "", "the journal is of version 2, which this Worker does not read"},
		{"version 3 of d02c806", func(t *testing.T) []byte { return storedFile(t, "dev-d02c806/journal.json") }, "dev-d02c806/journal.log", "the journal is of version 3, which this Worker does not read"},
		{"a version not written yet", later, "dev-9a1f65f/journal.log", "the journal is of version 5, which this Worker does not read"},
	} {
		for _, kind := range []string{"user", "tenant", "user, beside a record of version 2", "tenant, beside a record of version 2"} {
			kind, older := strings.CutSuffix(kind, ", beside a record of version 2")
			t.Run(f.name+", "+kindDirs[kind]+map[bool]string{true: ", record of version 2"}[older], func(t *testing.T) {
				t.Parallel()
				e := r5Both(t)
				sc, other, in := e.personal, e.shared, ScopePersonal
				if kind == "tenant" {
					sc, other, in = e.shared, e.personal, ScopeShared
				}
				dir := filepath.Join(e.stateDir, ledgerDir, sc.ID)
				if older {
					e.editRecord(sc, func(m map[string]any) { m["version"] = 2 })
				}
				if err := os.WriteFile(filepath.Join(dir, journalFile), f.journal(t), 0o600); err != nil {
					t.Fatal(err)
				}
				if f.log != "" {
					if err := os.WriteFile(filepath.Join(dir, logFile), storedFile(t, f.log), 0o600); err != nil {
						t.Fatal(err)
					}
				}
				e.write(kindDirs[kind]+"/a.md", "the user's, saved while the journal waits\n")
				state, files := storedTree(t, dir), storedTree(t, e.path(kindDirs[kind]))
				var record map[string]any
				if err := json.Unmarshal(e.rawRecord(sc), &record); err != nil {
					t.Fatal(err)
				}
				e.restart()
				for look := range 3 {
					if err := e.once(); err == nil || !strings.Contains(err.Error(), f.says) {
						t.Fatalf("look %d: %v", look, err)
					}
				}
				ctx := context.Background()
				for _, mine := range []bool{false, true} {
					if _, err := ResolveIn(ctx, e.stateDir, in, "a.md", mine); err == nil || !strings.Contains(err.Error(), f.says) {
						t.Fatalf("resolve, mine %v: %v", mine, err)
					}
				}
				if kind == "user" {
					if _, err := Add(ctx, e.stateDir, nil, true); err == nil || !strings.Contains(err.Error(), f.says) {
						t.Fatalf("add: %v", err)
					}
					if _, err := Diff(ctx, e.stateDir, "a.md"); err == nil || !strings.Contains(err.Error(), f.says) {
						t.Fatalf("diff: %v", err)
					}
				}
				d := storedDiff(state, storedTree(t, dir))
				if older {
					if len(d) != 1 || d[0] != "changed "+ledgerFile {
						t.Fatalf("beside a record of before, the state of the scope differs by %q", d)
					}
					var now map[string]any
					if err := json.Unmarshal(e.rawRecord(sc), &now); err != nil {
						t.Fatal(err)
					}
					if now["version"] != float64(ledgerVersion) {
						t.Fatalf("the record is of version %v", now["version"])
					}
					now["version"] = record["version"]
					if !reflect.DeepEqual(now, record) {
						t.Fatalf("the record was written forward with more than its version changed:\n%v\n%v", record, now)
					}
				} else if len(d) != 0 {
					t.Fatalf("the state of the scope was written: %q", d)
				}
				if d := storedDiff(files, storedTree(t, e.path(kindDirs[kind]))); len(d) != 0 {
					t.Fatalf("the directory of the scope was written: %q", d)
				}
				if n := len(e.plane.published); n != 0 {
					t.Fatalf("%d commits were published", n)
				}
				// The other scope is followed.
				next := e.plane.publish(other, map[string]string{"a.md": "A\n", "b.md": "b1\n", "c.md": "new in the other scope\n"})
				for range 3 {
					_ = e.once()
				}
				if got := e.ledger(other).RevisionID; got != next.ID {
					t.Fatalf("the other scope is at %s, its head is %s", got, next.ID)
				}
				e.holds(kindDirs[other.Kind]+"/c.md", "new in the other scope\n")
			})
		}
	}
}

// storedStates are the states this Worker leaves a state directory in, by
// what it was doing. Each returns the PC.
var storedStates = []struct {
	name    string
	journal bool
	make    func(t *testing.T) *env
}{
	{"at rest, nothing waits", false, r5Both},
	{"at rest, a path waits in each scope", false, func(t *testing.T) *env {
		e := r5Both(t)
		e.uncertainAt(e.personal, "a.md", "unknown\n")
		e.uncertainAt(e.shared, "a.md", "unknown\n")
		return e
	}},
	{"at rest, a proposal that was not answered", false, func(t *testing.T) *env {
		e := r5Both(t)
		e.plane.delay = func([]byte) bool { return true }
		e.write("personal/b.md", "changed here\n")
		for look := 0; look < 6 && len(e.plane.delayed) == 0; look++ {
			_ = e.once()
		}
		if len(e.plane.delayed) == 0 {
			t.Fatal("nothing was sent")
		}
		if _, err := os.Stat(filepath.Join(e.stateDir, ledgerDir, e.personal.ID, sentFile)); err != nil {
			t.Fatalf("no bundle is kept: %v", err)
		}
		return e
	}},
	{"a record of main, after the first look", false, func(t *testing.T) *env {
		e := r5Both(t)
		for _, sc := range []*Scope{e.personal, e.shared} {
			e.editRecord(sc, func(m map[string]any) { m["version"] = 2 })
		}
		e.restart()
		e.mustOnce()
		return e
	}},
	{"an application that stopped", true, func(t *testing.T) *env {
		e := r5Both(t)
		e.plane.publish(e.personal, map[string]string{"a.md": "A2\n", "n/new.md": "N\n"})
		e.crashWhere(func(step, p string) error {
			if step == justMoved && p == "a.md" {
				panic(crash{})
			}
			return nil
		})
		return e
	}},
	{"a path that waits for its way", true, func(t *testing.T) *env {
		e, _, _, _ := wayStart(t, wayOps[0])
		done := false
		e.syncer.fault = func(step, p string) error {
			if step != "record" || done {
				return nil
			}
			done = true
			if err := wayChanges[0].do(e.path("personal")); err != nil {
				t.Fatal(err)
			}
			return errors.New("the record could not be written")
		}
		_ = e.once()
		e.syncer.fault = nil
		_ = e.once()
		return e
	}},
	{"the journal of no change", true, func(t *testing.T) *env {
		e := r5Both(t)
		e.leftStaging(e.personal)
		e.syncer.fault = func(step, p string) error {
			if step == "flushdir" && strings.HasPrefix(p, asideDir) {
				return errors.New("the directory could not be flushed")
			}
			return nil
		}
		_ = e.once()
		e.syncer.fault = nil
		return e
	}},
}

// Downgrade. Whatever this Worker was doing when it stopped, the Worker
// of main reads nothing it left: not the record of a scope this Worker
// has looked at (so it does nothing in that scope: it neither writes the
// record again without the entries it does not know, nor takes up a
// journal, nor publishes), and not a journal of this Worker's version.
// (That main, refusing, writes nothing was run with main's own code on
// directories this build wrote: the table.)
func TestStoredNothingThisWorkerLeavesIsReadByMain(t *testing.T) {
	t.Parallel()
	for _, state := range storedStates {
		t.Run(state.name, func(t *testing.T) {
			t.Parallel()
			e := state.make(t)
			journals := 0
			for _, sc := range e.plane.scopes {
				dir := filepath.Join(e.stateDir, ledgerDir, sc.ID)
				raw, err := os.ReadFile(filepath.Join(dir, ledgerFile))
				if err != nil {
					t.Fatal(err)
				}
				if mainReadsRecord(raw, sc.ID, sc.Kind) {
					t.Errorf("main reads the record of the %s scope", sc.Kind)
				}
				raw, err = os.ReadFile(filepath.Join(dir, journalFile))
				if errors.Is(err, fs.ErrNotExist) {
					continue
				}
				if err != nil {
					t.Fatal(err)
				}
				journals++
				if mainReadsJournal(raw) {
					t.Errorf("main reads the journal of the %s scope", sc.Kind)
				}
			}
			if state.journal != (journals > 0) {
				t.Fatalf("%d journals are left: the state is not what its name says", journals)
			}
		})
	}
}

// The moment between. This Worker starts on the state of main (records
// of version 2, a revision to apply) and stops dead at the n-th step, for
// every n up to the end of its first look. A scope whose record main
// still reads then holds nothing this Worker did: its state (but for the
// repository, which holds objects and no decision) and its directory are
// as main left them. So main, put back at any such moment, meets either
// its own state or a record it does not read.
func TestStoredAStoppedUpgradeLeavesMainItsOwnStateOrARecordItDoesNotRead(t *testing.T) {
	t.Parallel()
	start := func(t *testing.T) (*env, map[string]map[string]string) {
		e := r5Both(t)
		for _, sc := range []*Scope{e.personal, e.shared} {
			e.editRecord(sc, func(m map[string]any) { m["version"] = 2 })
		}
		e.plane.publish(e.personal, map[string]string{"a.md": "A2\n", "n/new.md": "N\n"})
		e.plane.publish(e.shared, map[string]string{"a.md": "A2\n", "b.md": "b1\n"})
		e.write("personal/"+tmpDir+"/0", "left by main in its staging directory\n")
		e.restart()
		before := map[string]map[string]string{}
		for _, sc := range e.plane.scopes {
			before[sc.Kind+" state"] = storedTree(t, filepath.Join(e.stateDir, ledgerDir, sc.ID))
			before[sc.Kind+" files"] = storedTree(t, e.path(kindDirs[sc.Kind]))
		}
		return e, before
	}
	stopAt := func(e *env, n int) (stopped bool) {
		asked := 0
		e.syncer.fault = func(string, string) error {
			if asked++; asked-1 == n {
				panic(crash{})
			}
			return nil
		}
		defer func() {
			if r := recover(); r != nil {
				if _, ours := r.(crash); !ours {
					panic(r)
				}
				stopped = true
			}
		}()
		_ = e.once()
		return false
	}
	outside := func(tree map[string]string) map[string]string {
		out := map[string]string{}
		for p, sum := range tree {
			if p != repoDir && !strings.HasPrefix(p, repoDir+"/") {
				out[p] = sum
			}
		}
		return out
	}
	// How many steps the first look asks about.
	steps := 0
	{
		e, _ := start(t)
		e.syncer.fault = func(string, string) error { steps++; return nil }
		_ = e.once()
	}
	if steps < 10 {
		t.Fatalf("%d steps: the look did not come to what the test asks about", steps)
	}
	var kept atomic.Int32
	t.Run("stops", func(t *testing.T) {
		for n := range steps {
			t.Run(strconv.Itoa(n), func(t *testing.T) {
				t.Parallel()
				e, before := start(t)
				if !stopAt(e, n) {
					t.Fatal("the look did not stop")
				}
				for _, sc := range e.plane.scopes {
					raw, err := os.ReadFile(filepath.Join(e.stateDir, ledgerDir, sc.ID, ledgerFile))
					if err != nil {
						t.Fatal(err)
					}
					if !mainReadsRecord(raw, sc.ID, sc.Kind) {
						continue
					}
					kept.Add(1)
					if d := storedDiff(outside(before[sc.Kind+" state"]), outside(storedTree(t, filepath.Join(e.stateDir, ledgerDir, sc.ID)))); len(d) != 0 {
						t.Errorf("main reads the %s record, and its state holds what this Worker did: %q", sc.Kind, d)
					}
					if d := storedDiff(before[sc.Kind+" files"], storedTree(t, e.path(kindDirs[sc.Kind]))); len(d) != 0 {
						t.Errorf("main reads the %s record, and its directory holds what this Worker did: %q", sc.Kind, d)
					}
				}
			})
		}
	})
	// The test asks something only where a record was still main's.
	if kept.Load() < 4 {
		t.Fatalf("at %d of %d stops a record was still one main reads: the test did not come to what it asks about", kept.Load(), steps)
	}
	t.Logf("%d stops; %d times a scope's record was still one main reads", steps, kept.Load())
}

// The cell of a scope that is refused (owner decision 29, item 4: the
// file system of its directory exchanges no files): what an earlier build
// left for it is left as it is, byte for byte, and is said to be there.
// The journals are the ones main and the development builds wrote, the
// record beside each is of this Worker's version or of the version
// before, and a file is left in the staging directory. At every look the
// Worker does nothing there: it does not take the journal up, does not
// refuse it by its version, and does not bring the record forward (in a
// scope that is followed, a record of before is written forward before
// the journal is judged: the test above). The commands answer the
// refusal, which says what to do, and not that the Worker is to be run,
// which does nothing there. The other scope is followed.
func TestStoredWhatAnEarlierBuildLeftInARefusedScopeIsLeft(t *testing.T) {
	t.Parallel()
	for _, f := range []struct{ name, journal, log string }{
		{"version 1 of main, stopped before a file was placed", "main-b0eca3d/journal-stopped.json", ""},
		{"version 1 of main, stopped after the last", "main-b0eca3d/journal-placed.json", ""},
		{"version 2 of 86c0978", "dev-86c0978/journal.json", ""},
		{"version 3 of d02c806", "dev-d02c806/journal.json", "dev-d02c806/journal.log"},
		{"version 4 of a47726a", "dev-a47726a/journal.json", "dev-a47726a/journal.log"},
		{"version 4 of 851c537", "dev-851c537/journal.json", "dev-851c537/journal.log"},
		{"version 4 of 9a1f65f", "dev-9a1f65f/journal.json", "dev-9a1f65f/journal.log"},
	} {
		for _, kind := range []string{"user", "tenant"} {
			for _, older := range []bool{true, false} {
				t.Run(f.name+", "+kindDirs[kind]+map[bool]string{true: ", record of version 2"}[older], func(t *testing.T) {
					t.Parallel()
					e := r5Both(t)
					sc, other, in := e.personal, e.shared, ScopePersonal
					if kind == "tenant" {
						sc, other, in = e.shared, e.personal, ScopeShared
					}
					dir, target := filepath.Join(e.stateDir, ledgerDir, sc.ID), e.path(kindDirs[kind])
					if older {
						e.editRecord(sc, func(m map[string]any) { m["version"] = 2 })
					}
					if err := os.WriteFile(filepath.Join(dir, journalFile), storedFile(t, f.journal), 0o600); err != nil {
						t.Fatal(err)
					}
					if f.log != "" {
						if err := os.WriteFile(filepath.Join(dir, logFile), storedFile(t, f.log), 0o600); err != nil {
							t.Fatal(err)
						}
					}
					if err := os.Mkdir(filepath.Join(target, tmpDir), 0o700); err != nil {
						t.Fatal(err)
					}
					e.write(kindDirs[kind]+"/"+tmpDir+"/0", "staged by the build of before\n")
					e.write(kindDirs[kind]+"/a.md", "the user's, saved while the journal waits\n")
					state, files := storedTree(t, dir), everything(t, target)
					noExchange(t, target)
					e.restart()
					for look := range 3 {
						if err := e.once(); err != nil {
							t.Fatalf("look %d: %v", look, err)
						}
					}
					st := e.asked(sc)
					if st.Unsupported == nil || !st.Unsupported.Journal || !st.Unsupported.Staged {
						t.Fatalf("the status does not say what is left there: %+v", st.Unsupported)
					}
					if got, want := st.Unsupported.Error(), refusedText(target, true); got != want {
						t.Fatalf("the status says:\n%s\nwant:\n%s", got, want)
					}
					ctx := context.Background()
					var refused Unsupported
					for _, mine := range []bool{false, true} {
						if _, err := ResolveIn(ctx, e.stateDir, in, "a.md", mine); !errors.As(err, &refused) || refused.Error() != refusedText(target, true) {
							t.Fatalf("resolve, mine %v: %v, want the refusal", mine, err)
						}
					}
					if kind == "user" {
						if _, err := Add(ctx, e.stateDir, nil, true); !errors.As(err, &refused) {
							t.Fatalf("add: %v, want the refusal", err)
						}
						if _, err := Diff(ctx, e.stateDir, "a.md"); !errors.As(err, &refused) {
							t.Fatalf("diff: %v, want the refusal", err)
						}
					}
					if d := storedDiff(state, storedTree(t, dir)); len(d) != 0 {
						t.Fatalf("the state of the refused scope was written: %q", d)
					}
					if diff := sameEverything(files, everything(t, target)); diff != "" {
						t.Fatalf("the directory of the refused scope was written: %s", diff)
					}
					if n := len(e.plane.published); n != 0 {
						t.Fatalf("%d commits were published", n)
					}
					// The other scope is followed.
					next := e.plane.publish(other, map[string]string{"a.md": "A\n", "b.md": "b1\n", "c.md": "new in the other scope\n"})
					for range 3 {
						_ = e.once()
					}
					if got := e.ledger(other).RevisionID; got != next.ID {
						t.Fatalf("the other scope is at %s, its head is %s", got, next.ID)
					}
					e.holds(kindDirs[other.Kind]+"/c.md", "new in the other scope\n")
					if d := storedDiff(state, storedTree(t, dir)); len(d) != 0 {
						t.Fatalf("the state of the refused scope was written: %q", d)
					}
				})
			}
		}
	}
}
