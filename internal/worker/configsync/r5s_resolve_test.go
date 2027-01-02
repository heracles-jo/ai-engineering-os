package configsync

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// The reproductions of the fourth review of P1-003J (of d02c806) on the
// Syncer's side, each by its finding: `config resolve` and its scope
// (Codex R4-H5, Claude R4-M1). The marks are written as the Worker writes
// them (mark): how a path comes to wait is the placement's, and is tested
// there.

// r5Both returns a Worker that follows one revision of each scope, both
// holding a.md and b.md.
func r5Both(t *testing.T) *env {
	t.Helper()
	e := newEnv(t)
	files := map[string]string{"a.md": "A\n", "b.md": "b1\n"}
	e.plane.publish(e.shared, files)
	e.plane.publish(e.personal, files)
	e.looks(2)
	return e
}

// uncertainAt makes the path p of the scope sc hold content and wait for
// the user, as mark records it (ADR-037 A 2) where an application was between
// two contents. (With the same on both sides it would be a look's own question,
// which ends by itself: nothingToAsk.)
func (e *env) uncertainAt(sc *Scope, p, content string) {
	e.t.Helper()
	e.write(kindDirs[sc.Kind]+"/"+p, content)
	l := e.ledger(sc)
	was := l.Files[p]
	if err := e.mark(sc, map[string]conflict{p: {Base: was, Mine: sha256Hex([]byte(content)), Theirs: sha256Hex([]byte("of the application\n"))}}, &l); err != nil {
		e.t.Fatal(err)
	}
}

// stillWaits says whether p waits for the user in the record of sc.
func (e *env) stillWaits(sc *Scope, p string) bool {
	e.t.Helper()
	_, waits := e.ledger(sc).Uncertain[p]
	return waits
}

// r5Resolve runs the command and fails the test when it took longer than
// a command that waits for nobody takes: the lock is free.
func r5Resolve(t *testing.T, e *env, name string, mine bool) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	start := time.Now()
	err := Resolve(ctx, e.stateDir, name, mine)
	if took := time.Since(start); took > lockWait/2 {
		t.Errorf("the command took %v with nobody holding the lock (err %v)", took.Round(time.Millisecond), err)
	}
	return err
}

// Claude R4-M1, Codex R4-H5: a path that waits in the shared scope is
// resolved by the command, either way, at once: the command asks for the
// state directory's lock once.
func TestR5S1ASharedUncertainPathIsResolved(t *testing.T) {
	t.Parallel()
	for _, mine := range []bool{true, false} {
		name := "theirs"
		if mine {
			name = "mine"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := r5Both(t)
			e.uncertainAt(e.shared, "a.md", "the user's\n")
			if err := r5Resolve(t, e, "a.md", mine); err != nil {
				t.Fatalf("the user could not end the uncertainty: %v", err)
			}
			if e.stillWaits(e.shared, "a.md") {
				t.Fatal("a.md still waits in the shared scope")
			}
			want := "A\n"
			if mine {
				want = "the user's\n"
			}
			e.holds("shared/a.md", want)
			e.holds("personal/a.md", "A\n")
		})
	}
}

// Codex R4-H5: the path waits in the shared scope, and the personal file
// of the same relative path holds an edit that conflicts with nothing. The
// command settles the shared one and leaves the edit alone.
func TestR5S1ASharedResolutionLeavesAPersonalEditAlone(t *testing.T) {
	t.Parallel()
	e := r5Both(t)
	e.uncertainAt(e.shared, "a.md", "unknown\n")
	e.write("personal/a.md", "precious\n")
	if err := r5Resolve(t, e, "a.md", false); err != nil {
		t.Fatal(err)
	}
	e.holds("personal/a.md", "precious\n")
	e.holds("shared/a.md", "A\n")
	if e.stillWaits(e.shared, "a.md") {
		t.Fatal("a.md still waits in the shared scope")
	}
}

// Claude R4-M1 (4): the documented take-back of a change of this PC that
// conflicts with nothing does not wait on the command's own lock.
func TestR5S1ATakeBackDoesNotWaitOnItsOwnLock(t *testing.T) {
	t.Parallel()
	e := r5Both(t)
	e.write("personal/b.md", "mine\n")
	if err := r5Resolve(t, e, "b.md", false); err != nil {
		t.Fatal(err)
	}
	e.holds("personal/b.md", "b1\n")
	e.holds("shared/b.md", "b1\n")
}

// A path that waits in both scopes names neither by itself: the command
// says so and changes nothing.
func TestR5S1APathThatWaitsInBothScopesChangesNothingUnnamed(t *testing.T) {
	t.Parallel()
	for _, mine := range []bool{true, false} {
		e := r5Both(t)
		e.uncertainAt(e.personal, "a.md", "here\n")
		e.uncertainAt(e.shared, "a.md", "there\n")
		if err := r5Resolve(t, e, "a.md", mine); err == nil {
			t.Fatalf("mine=%v: the command chose a scope by itself", mine)
		}
		e.holds("personal/a.md", "here\n")
		e.holds("shared/a.md", "there\n")
		if !e.stillWaits(e.personal, "a.md") || !e.stillWaits(e.shared, "a.md") {
			t.Fatalf("mine=%v: a mark went: personal %v, shared %v", mine, e.stillWaits(e.personal, "a.md"), e.stillWaits(e.shared, "a.md"))
		}
	}
}

// A record that cannot be read is no reason to act on the other scope: a
// path given without its scope changes nothing then.
func TestR5S1ARecordThatCannotBeReadIsNotAnotherScope(t *testing.T) {
	t.Parallel()
	e := r5Both(t)
	e.write("personal/a.md", "precious\n")
	if err := os.WriteFile(filepath.Join(e.stateDir, ledgerDir, e.shared.ID, ledgerFile), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := r5Resolve(t, e, "a.md", false); err == nil {
		t.Fatal("the command went on though the shared record cannot be read")
	}
	e.holds("personal/a.md", "precious\n")
}
