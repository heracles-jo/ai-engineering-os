package configsync

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec/spectest"
)

// journalLeft reports whether the record of an unfinished application is
// on disk.
func (e *env) journalLeft(sc *Scope) bool {
	e.t.Helper()
	_, err := os.Stat(filepath.Join(e.stateDir, ledgerDir, sc.ID, journalFile))
	return err == nil
}

// packs returns how many packs the Worker's repository of a scope holds.
func (e *env) packs(sc *Scope) int {
	e.t.Helper()
	found, err := filepath.Glob(filepath.Join(e.stateDir, ledgerDir, sc.ID, repoDir, "objects", "pack", "*.pack"))
	if err != nil {
		e.t.Fatal(err)
	}
	return len(found)
}

// The files of the two revisions the tests below move between, and what
// else is in the directory: a file the platform never put there and a
// file of the revision that was changed here.
var (
	firstFiles = map[string]string{
		"a.md": "a1\n", "b.md": "b1\n", "c.md": "c1\n", "d/e.md": "e1\n", "edited.md": "v1\n",
	}
	secondFiles = map[string]string{
		"a.md": "a2\n", "c.md": "c1\n", "d/e.md": "e2\n", "f/g.md": "g2\n", "edited.md": "v2\n",
	}
	withFirst = map[string]string{
		"shared/a.md": "a1\n", "shared/b.md": "b1\n", "shared/c.md": "c1\n", "shared/d/e.md": "e1\n",
		"shared/edited.md": "edited here\n", "shared/mine.md": "mine\n",
	}
	withSecond = map[string]string{
		"shared/a.md": "a2\n", "shared/c.md": "c1\n", "shared/d/e.md": "e2\n", "shared/f/g.md": "g2\n",
		"shared/edited.md": "edited here\n", "shared/mine.md": "mine\n",
	}
)

// atFirst returns a Worker that follows the first revision, with the
// second published.
func atFirst(t *testing.T) (e *env, first, second *Revision) {
	t.Helper()
	e = newEnv(t)
	e.plane.scopes = []*Scope{e.shared}
	first = e.plane.publish(e.shared, firstFiles)
	e.mustOnce()
	e.write("shared/edited.md", "edited here\n")
	e.write("shared/mine.md", "mine\n")
	e.mustOnce()
	e.wantFiles(withFirst)
	e.wantReport(e.shared, Report{AppliedRevisionID: first.ID, Drift: 1})
	second = e.plane.publish(e.shared, secondFiles)
	return e, first, second
}

// AT-008: an application that fails leaves the directory as the previous
// revision had it, wherever it fails.
func TestAFailedApplicationRestoresThePreviousRevision(t *testing.T) {
	t.Parallel()
	broken := errors.New("the disk said no")
	for name, at := range map[string]struct{ step, path string }{
		"staging the first file":           {"stage", "a.md"},
		"staging the last file":            {"stage", "f/g.md"},
		"before the first change":          {"commit", "a.md"},
		"after one file was replaced":      {"commit", "b.md"},
		"after a file was removed":         {"commit", "d/e.md"},
		"before the last change":           {"commit", "f/g.md"},
		"right after a file was replaced":  {"after", "a.md"},
		"right after a new file was put":   {"after", "f/g.md"},
		"every change made, none recorded": {"record", ""},
	} {
		t.Run(name, func(t *testing.T) {
			e, first, second := atFirst(t)
			hit := false
			e.syncer.fault = func(step, path string) error {
				// Once: the undoing passes some of these steps too.
				if step == at.step && path == at.path && !hit {
					hit = true
					return broken
				}
				return nil
			}
			e.mustOnce()
			if !hit {
				t.Fatal("the application never reached the step the test breaks")
			}
			e.wantFiles(withFirst)
			e.wantReport(e.shared, Report{AppliedRevisionID: first.ID, Failed: true, FailedRevisionID: second.ID, Reason: "apply.failed", Drift: 1})
			if l := e.ledger(e.shared); l.RevisionID != first.ID || l.Refused != nil {
				t.Fatalf("the record after a failed application: revision %s, refused %+v", l.RevisionID, l.Refused)
			}
			if e.journalLeft(e.shared) {
				t.Fatal("the journal of an application that was undone is still there")
			}
			for _, dir := range e.dirs() {
				if dir == "shared/"+tmpDir || dir == "shared/f" {
					t.Fatalf("%s was left behind", dir)
				}
			}

			// Nothing is wrong with the revision: it is applied at the
			// next look, and is not fetched for it again.
			fetched := len(e.plane.fetched)
			e.syncer.fault = nil
			e.mustOnce()
			e.wantFiles(withSecond)
			e.wantReport(e.shared, Report{AppliedRevisionID: second.ID, Drift: 1})
			if len(e.plane.fetched) != fetched {
				t.Fatal("the revision was fetched again")
			}
			if n := e.packs(e.shared); n != 1 {
				t.Fatalf("the Worker's repository holds %d packs, want that of the applied revision", n)
			}
		})
	}
}

// What was staged is not what was sent: as when another process writes in
// the staging directory at that moment. The application fails and the
// file is as the previous revision had it; what was staged is not put in
// place. (A file of the directory that is written after it was put in
// place is somebody's save, not what was staged: it is kept,
// TestASaveWhileAFileIsPutInPlaceIsKept.) A staged file that no longer
// holds what the Worker wrote is not removed either: it is kept, by the
// name of its path (ADR-037 A 5).
func TestAFileThatIsNotWhatWasSentIsTakenBack(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		step   string
		spoil  func(e *env)
		before bool // whether the file was still the previous revision's when it was seen
	}{
		"the staged file was changed before it was put in place": {"commit", func(e *env) {
			found, _ := filepath.Glob(e.path("shared/" + tmpDir + "/*"))
			if len(found) == 0 {
				e.t.Fatal("nothing is staged")
			}
			for _, f := range found {
				if err := os.WriteFile(f, []byte("not what was signed\n"), 0o644); err != nil {
					e.t.Fatal(err)
				}
			}
		}, true},
	} {
		t.Run(name, func(t *testing.T) {
			e, first, second := atFirst(t)
			hit, placed := false, false
			e.syncer.fault = func(step, path string) error {
				if step == tt.step && path == "a.md" && !hit {
					hit = true
					tt.spoil(e)
				} else if step == "held" && path == "a.md" {
					placed = true
				}
				return nil
			}
			e.mustOnce()
			if !hit {
				t.Fatal("the application never reached the step the test spoils")
			}
			if tt.before && placed {
				t.Fatal("what was staged was put in place though it was not what was sent")
			}
			e.wantFilesButKept(withFirst)
			e.wantReport(e.shared, Report{AppliedRevisionID: first.ID, Failed: true, FailedRevisionID: second.ID, Reason: "apply.failed", Drift: 1})
			if e.journalLeft(e.shared) {
				t.Fatal("the journal of an application that was undone is still there")
			}
			got := keptFiles(t, e.path("shared"))
			sort.Slice(got, func(i, j int) bool { return got[i].path < got[j].path })
			if want := []kept{{"a.md", "not what was signed\n"}, {"d/e.md", "not what was signed\n"}, {"f/g.md", "not what was signed\n"}}; fmt.Sprint(got) != fmt.Sprint(want) {
				t.Fatalf("kept %+v; want %+v", got, want)
			}
			if err := os.RemoveAll(e.path("shared/" + asideDir)); err != nil {
				t.Fatal(err)
			}
			e.mustOnce()
			e.wantFiles(withSecond)
			e.wantReport(e.shared, Report{AppliedRevisionID: second.ID, Drift: 1})
		})
	}
}

// A Worker told to stop in the middle of an application undoes it before
// it stops: the directory is not left between two revisions until the
// next start.
func TestStoppingInTheMiddleUndoesTheApplication(t *testing.T) {
	t.Parallel()
	e, first, _ := atFirst(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	e.syncer.fault = func(step, path string) error {
		if step == "commit" && path == "d/e.md" {
			cancel()
			return ctx.Err()
		}
		return nil
	}
	if err := e.syncer.Once(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("a look that was stopped: %v", err)
	}
	e.wantFiles(withFirst)
	if e.journalLeft(e.shared) {
		t.Fatal("the journal of an application that was undone is still there")
	}
	if l := e.ledger(e.shared); l.RevisionID != first.ID {
		t.Fatalf("the record names revision %s", l.RevisionID)
	}
}

// Undoing puts back what the record says a file held, or nothing: content
// of the repository that is not that is not written in its place. (What
// the application took out of the place is put back from the staging
// directory, whatever it held: here that is gone too.)
func TestUndoingPutsBackOnlyWhatTheRecordSays(t *testing.T) {
	t.Parallel()
	e, _, second := atFirst(t)
	// The record says a.md held something the first revision does not
	// have, and the directory agrees with the record.
	dir := filepath.Join(e.stateDir, ledgerDir, e.shared.ID)
	l := e.ledger(e.shared)
	l.Files["a.md"] = sha256Hex([]byte("not of the first revision\n"))
	if err := l.forged(dir); err != nil {
		t.Fatal(err)
	}
	e.write("shared/a.md", "not of the first revision\n")
	var logs bytes.Buffer
	e.syncer.log = slog.New(slog.NewJSONHandler(&logs, nil))
	e.syncer.fault = func(step, path string) error {
		if step == "record" {
			if err := os.RemoveAll(e.path("shared/" + tmpDir)); err != nil {
				t.Fatal(err)
			}
			return errors.New("the disk said no")
		}
		return nil
	}
	e.mustOnce()
	e.wantReport(e.shared, Report{AppliedRevisionID: l.RevisionID, Failed: true, FailedRevisionID: second.ID, Reason: "apply.not_undone", Drift: 2})
	// The log says that the undoing failed and what kind of failure it
	// was. This one is not a fault of the disk, and its text, which names
	// a file, is not repeated.
	if out := logs.String(); !strings.Contains(out, `"msg":"an application could not be undone"`) || !strings.Contains(out, `"errorClass":"internal"`) || strings.Contains(out, "a.md") || strings.Contains(out, "held before") {
		t.Fatalf("the log of an undoing that failed:\n%s", out)
	}
	// a.md could not be put back and holds what the application wrote;
	// the first revision's a.md, which the record does not name, was
	// not written over it. Everything else was put back. What the
	// undoing took out stays in the staging directory with the journal:
	// it is emptied only by an undoing that ends (ADR-037 A 6).
	want := map[string]string{}
	for path, content := range withFirst {
		want[path] = content
	}
	want["shared/a.md"] = "a2\n"
	e.wantFilesButStaging(want)
	if !e.journalLeft(e.shared) {
		t.Fatal("the journal of an application that was not undone is gone")
	}
}

// docs/runbooks/RECOVERY.md sends the operator to the log for the cause of
// apply.not_undone, "mostly the permissions or the disk of the PC". The
// line says which, by its class.
func TestAnUndoingStoppedByTheDirectoryIsLoggedByItsClass(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root writes where the mode says no")
	}
	e, _, _ := atFirst(t)
	var logs bytes.Buffer
	e.syncer.log = slog.New(slog.NewJSONHandler(&logs, nil))
	dir := e.path("shared")
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	e.syncer.fault = func(step, path string) error {
		if step == "commit" && path == "d/e.md" {
			// From here on nothing can be written in the directory:
			// neither the rest of the application nor its undoing.
			if err := os.Chmod(dir, 0o500); err != nil {
				return err
			}
			return &fs.PathError{Op: "write", Path: "/private-fixture", Err: syscall.ENOSPC}
		}
		return nil
	}
	// The look itself may end with an error: the directory stays closed.
	_ = e.once()
	out := logs.String()
	if !strings.Contains(out, `"msg":"an application could not be undone"`) || !strings.Contains(out, `"errorClass":"fs.permission"`) {
		t.Fatalf("expected the class of what stopped the undoing:\n%s", out)
	}
	if strings.Contains(out, dir) || strings.Contains(out, "private-fixture") || strings.Contains(out, "permission denied") {
		t.Fatalf("the log repeats the error's text:\n%s", out)
	}
	if !e.journalLeft(e.shared) {
		t.Fatal("the journal of an application that was not undone is gone")
	}
}

// Undoing reads the Worker's own repository to the end, whoever gave up;
// it does not wait for the Control Plane on behalf of one who did.
func TestUndoingDoesNotWaitForAFetchNobodyWaitsFor(t *testing.T) {
	t.Parallel()
	e, first, _ := atFirst(t)
	if !e.crashAt("record", "") {
		t.Fatal("the application did not stop where the test stops it")
	}
	if err := os.RemoveAll(filepath.Join(e.stateDir, ledgerDir, e.shared.ID, repoDir)); err != nil {
		t.Fatal(err)
	}
	// Nor is anything left in the staging directory to put back: the
	// content of the revision before is what the undoing needs.
	if err := os.RemoveAll(e.path("shared/" + tmpDir)); err != nil {
		t.Fatal(err)
	}
	e.syncer = e.newSyncer()
	e.plane.fetchHangs = true
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- e.syncer.Once(ctx) }()
	time.Sleep(200 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the look still waits after its caller gave up")
	}
	// The journal kept the undoing for the next look.
	if !e.journalLeft(e.shared) {
		t.Fatal("the journal is gone though nothing was undone")
	}
	e.plane.fetchHangs = false
	e.shared.Head = first
	e.mustOnce()
	e.wantFiles(withFirst)
}

type crash struct{}

// crashAt makes the Worker stop dead at a step, as when the process is
// killed, and returns whether it did.
func (e *env) crashAt(step, path string) (crashed bool) {
	e.t.Helper()
	e.syncer.fault = func(s, p string) error {
		if s == step && p == path {
			panic(crash{})
		}
		return nil
	}
	defer func() {
		if r := recover(); r != nil {
			if _, ours := r.(crash); !ours {
				panic(r)
			}
			crashed = true
		}
	}()
	_ = e.once()
	return false
}

// A Worker that was stopped in the middle of an application undoes it
// when it starts again, before anything else.
func TestAnApplicationThatWasCutOffIsUndone(t *testing.T) {
	t.Parallel()
	for name, at := range map[string]struct{ step, path string }{
		"while staging":                    {"stage", "d/e.md"},
		"after one file was replaced":      {"commit", "b.md"},
		"after a file was removed":         {"commit", "d/e.md"},
		"every change made, none recorded": {"record", ""},
	} {
		t.Run(name, func(t *testing.T) {
			e, first, second := atFirst(t)
			if !e.crashAt(at.step, at.path) {
				t.Fatal("the application never reached the step the test stops it at")
			}
			if !e.journalLeft(e.shared) {
				t.Fatal("no journal was written before the directory was changed")
			}

			// The Worker starts again. The Control Plane shows the
			// revision it follows, so that only the undoing is seen.
			e.syncer = e.newSyncer()
			e.shared.Head = first
			e.mustOnce()
			e.wantFiles(withFirst)
			e.wantReport(e.shared, Report{AppliedRevisionID: first.ID, Drift: 1})
			if e.journalLeft(e.shared) {
				t.Fatal("the journal is still there")
			}

			e.shared.Head = second
			e.mustOnce()
			e.wantFiles(withSecond)
			e.wantReport(e.shared, Report{AppliedRevisionID: second.ID, Drift: 1})
		})
	}
}

// What a person did to a file between the stop and the restart is theirs.
func TestUndoingLeavesWhatWasChangedSince(t *testing.T) {
	t.Parallel()
	e, first, second := atFirst(t)
	if !e.crashAt("record", "") {
		t.Fatal("the application was not stopped")
	}
	e.write("shared/a.md", "changed after the stop\n")
	e.write("shared/b.md", "written after the stop\n") // the application had removed it
	e.syncer = e.newSyncer()
	e.shared.Head = first
	e.mustOnce()
	want := map[string]string{}
	for k, v := range withFirst {
		want[k] = v
	}
	want["shared/a.md"], want["shared/b.md"] = "changed after the stop\n", "written after the stop\n"
	e.wantFiles(want)
	e.wantReport(e.shared, Report{AppliedRevisionID: first.ID, Drift: 3})
	_ = second
}

// A journal next to a record that already names the new revision means
// only the last step was missed: nothing is undone.
func TestAJournalOfAFinishedApplicationIsDropped(t *testing.T) {
	t.Parallel()
	e, _, second := atFirst(t)
	e.mustOnce()
	e.wantFiles(withSecond)
	l := e.ledger(e.shared)
	dir := filepath.Join(e.stateDir, ledgerDir, e.shared.ID)
	j := journal{Version: journalVersion, FromCommit: "0000000000000000000000000000000000000000", ToCommit: l.GitCommit,
		Changes: []change{{Path: "a.md", Before: sha256Hex([]byte("a1\n")), After: sha256Hex([]byte("a2\n"))}}}
	log, err := createLog(dir, j.Gen)
	if err != nil {
		t.Fatal(err)
	}
	log.close()
	if err := j.save(dir); err != nil {
		t.Fatal(err)
	}
	e.syncer = e.newSyncer()
	e.mustOnce()
	e.wantFiles(withSecond)
	e.wantReport(e.shared, Report{AppliedRevisionID: second.ID, Drift: 1})
	if e.journalLeft(e.shared) {
		t.Fatal("the journal is still there")
	}
}

// A file that changes between the look at the directory and its
// replacement is not replaced.
func TestAFileChangedDuringTheApplicationIsLeft(t *testing.T) {
	t.Parallel()
	e, first, second := atFirst(t)
	changed := false
	e.syncer.fault = func(step, path string) error {
		if step == "commit" && path == "b.md" {
			// a.md is replaced by now; d/e.md comes after b.md.
			changed = true
			e.write("shared/d/e.md", "changed just now\n")
		}
		return nil
	}
	e.mustOnce()
	if !changed {
		t.Fatal("the application never reached the step the test changes a file at")
	}
	want := map[string]string{}
	for k, v := range withFirst {
		want[k] = v
	}
	want["shared/d/e.md"] = "changed just now\n"
	e.wantFiles(want)
	e.wantReport(e.shared, Report{AppliedRevisionID: first.ID, Failed: true, FailedRevisionID: second.ID, Reason: "apply.changed_meanwhile", Drift: 2})
	if l := e.ledger(e.shared); l.Refused != nil {
		t.Fatalf("a revision that is sound was remembered as refused: %+v", l.Refused)
	}

	// At the next look the file is one that was changed here, and the
	// rest of the revision is applied.
	e.syncer.fault = nil
	e.mustOnce()
	want = map[string]string{}
	for k, v := range withSecond {
		want[k] = v
	}
	want["shared/d/e.md"] = "changed just now\n"
	e.wantFiles(want)
	e.wantReport(e.shared, Report{AppliedRevisionID: second.ID, Drift: 2})
}

// Only the pack of the applied revision is kept, and it is enough to
// write a file again that went missing. A repository that was lost is
// filled again from the Control Plane.
func TestTheWorkersRepository(t *testing.T) {
	t.Parallel()
	e, _, second := atFirst(t)
	e.mustOnce()
	if n := e.packs(e.shared); n != 1 {
		t.Fatalf("%d packs after the second revision", n)
	}
	fetched := len(e.plane.fetched)
	e.remove("shared/a.md")
	e.mustOnce()
	e.wantFiles(withSecond)
	if len(e.plane.fetched) != fetched {
		t.Fatal("a file of the applied revision was fetched to write it again")
	}

	if err := os.RemoveAll(filepath.Join(e.stateDir, ledgerDir, e.shared.ID, repoDir)); err != nil {
		t.Fatal(err)
	}
	e.remove("shared/f/g.md")
	e.mustOnce()
	e.wantFiles(withSecond)
	if len(e.plane.fetched) != fetched+1 || e.plane.fetched[fetched] != second.GitCommit {
		t.Fatalf("the lost repository was not filled again: fetched %v", e.plane.fetched[fetched:])
	}

	// What is fetched again is checked like anything fetched: a pack of
	// something else does not become the applied revision.
	if err := os.RemoveAll(filepath.Join(e.stateDir, ledgerDir, e.shared.ID, repoDir)); err != nil {
		t.Fatal(err)
	}
	other, _ := e.plane.author.Commit("", map[string]string{"a.md": "not a2\n"})
	e.plane.packs[second.GitCommit] = e.plane.author.Pack(other)
	e.remove("shared/a.md")
	// The file is not written again, and that is reported as a failed
	// application (ADR-034, N21), not left for the log alone.
	e.mustOnce()
	if got := e.last(e.shared); !got.Failed || got.FailedRevisionID != second.ID {
		t.Fatalf("the report of a look that could not read the applied revision: %+v", got)
	}
	if _, err := os.Stat(e.path("shared/a.md")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a file was written from a pack that is not the revision's: %v", err)
	}
}

// A refused revision leaves nothing in the Worker's repository.
func TestTheRefusedRevisionIsNotKept(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	commit := e.plane.author.CommitEntries("", []spectest.Entry{{Path: "notes.md", Content: "no manifest\n"}})
	e.plane.head(e.shared, commit, sha256Sum(""))
	if got := e.reason(e.shared); got != "manifest.missing" {
		t.Fatalf("refused for %q", got)
	}
	if n := e.packs(e.shared); n != 0 {
		t.Fatalf("%d packs kept of a revision that was refused", n)
	}
	if l := e.ledger(e.shared); l.Fetched != nil {
		t.Fatalf("the record still names it as fetched: %+v", l.Fetched)
	}
}
