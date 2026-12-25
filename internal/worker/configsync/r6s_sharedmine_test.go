//go:build darwin || linux

package configsync

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Pre-review S5-shared-mine-absent: the shared directory is only
// received, and a shared file that is not there is written again at the
// next look (settle). So --mine of a shared path that holds no file here,
// where the configuration has one, has no file to leave as it is: it is
// refused, and the mark stays, rather than answer "this PC's file stays
// as it is" and have the next look write the configuration's file there.
// (At d6e3586 it was accepted, and two looks later shared/a.md held "A\n".)
// --theirs is the answer for it, and writes the configuration's file.
func TestR6S5SharedMineOfAPathWithNoFileIsRefused(t *testing.T) {
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.shared}
	e.plane.publish(e.shared, map[string]string{"a.md": "A\n", "b.md": "b\n"})
	e.looks(2)
	e.remove("shared/a.md")
	l := e.ledger(e.shared)
	was := l.Files["a.md"]
	if err := mark(map[string]conflict{"a.md": {Base: was, Mine: absent, Theirs: was}}, &l, filepath.Join(e.stateDir, ledgerDir, e.shared.ID)); err != nil {
		t.Fatal(err)
	}
	e.someLooks(2)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if _, err := ResolveIn(ctx, e.stateDir, ScopeShared, "a.md", true); err == nil {
		t.Fatal("--mine of a shared path with no file here was accepted")
	}
	if l := e.ledger(e.shared); !l.waits("a.md") {
		t.Fatal("a refused --mine ended the mark")
	}
	e.someLooks(2)
	if _, err := os.Stat(e.path("shared/a.md")); !os.IsNotExist(err) {
		t.Fatalf("the waiting path was written: %v", err)
	}
	if _, err := ResolveIn(ctx, e.stateDir, ScopeShared, "a.md", false); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(e.path("shared/a.md")); err != nil || string(got) != "A\n" {
		t.Fatalf("after --theirs shared/a.md = %q, %v", got, err)
	}
}

// --mine of a shared path that holds a file still leaves it as it is, at
// the next looks as well (ADR-037 A 2).
func TestR6S5SharedMineOfAFileLeavesIt(t *testing.T) {
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.shared}
	e.plane.publish(e.shared, map[string]string{"a.md": "A\n"})
	e.looks(2)
	e.write("shared/a.md", "mine\n")
	l := e.ledger(e.shared)
	was := l.Files["a.md"]
	if err := mark(map[string]conflict{"a.md": {Base: was, Mine: sha256Hex([]byte("mine\n")), Theirs: was}}, &l, filepath.Join(e.stateDir, ledgerDir, e.shared.ID)); err != nil {
		t.Fatal(err)
	}
	e.someLooks(2)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if _, err := ResolveIn(ctx, e.stateDir, ScopeShared, "a.md", true); err != nil {
		t.Fatal(err)
	}
	e.someLooks(2)
	if got, err := os.ReadFile(e.path("shared/a.md")); err != nil || string(got) != "mine\n" {
		t.Fatalf("shared/a.md = %q, %v", got, err)
	}
}
