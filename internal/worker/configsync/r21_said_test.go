//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Codex R12-M1 in round 16: what a person is told has to be so, and what it
// says to do has to help.

// A scope refused from its first look has no record, and gets none when the
// Worker runs again. The commands give the refusal, and do not send a person
// to run the Worker, nor say that there is no shared scope.
func TestR21ACommandSaysTheRefusalWhereThereIsNoRecord(t *testing.T) {
	t.Parallel()
	for _, sc := range []func(e *env) *Scope{func(e *env) *Scope { return e.personal }, func(e *env) *Scope { return e.shared }} {
		for _, c := range []struct {
			name string
			make func(e *env, dir string)
			want func(err error) bool
		}{
			{"the file system", func(e *env, dir string) { noExchange(t, dir) },
				func(err error) bool { var u Unsupported; return errors.As(err, &u) }},
			{"a file in its place", func(e *env, dir string) {
				if err := errors.Join(os.Remove(dir), os.WriteFile(dir, []byte("x\n"), 0o644)); err != nil {
					t.Fatal(err)
				}
			}, func(err error) bool { var n notDirectory; return errors.As(err, &n) }},
		} {
			e := newEnv(t)
			scope := sc(e)
			name := kindDirs[scope.Kind]
			e.plane.scopes = []*Scope{scope}
			e.plane.publish(scope, map[string]string{"s.md": "S\n"})
			if err := os.MkdirAll(e.path(name), 0o755); err != nil {
				t.Fatal(err)
			}
			c.make(e, e.path(name))
			_ = e.once() // a file in its place is an error of the look
			ctx := context.Background()
			_, err := ResolveIn(ctx, e.stateDir, name, "s.md", false)
			if !c.want(err) {
				t.Errorf("%s, %s: config resolve says %v", name, c.name, err)
			}
			if scope.Kind == "user" {
				if _, err := Add(ctx, e.stateDir, nil, true); !c.want(err) {
					t.Errorf("%s, %s: config add says %v", name, c.name, err)
				}
			}
		}
	}
}

// where.json that names no directory: whether the scopes are refused was not
// asked, and the status says so. It ended as one that found nothing.
func TestR21AStatusThatDoesNotKnowTheDirectorySaysSo(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"s.md": "S\n"})
	e.looks(2)
	all, err := ReadStatus(e.stateDir)
	if err != nil {
		t.Fatal(err)
	}
	at := filepath.Join(e.stateDir, ledgerDir, whereFile)
	for _, holds := range []string{"{}", "null", `{"syncDir":"sync"}`} {
		if err := os.WriteFile(at, []byte(holds), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := AskFileSystems(context.Background(), e.stateDir, all); err == nil || !strings.Contains(err.Error(), "run the Worker") {
			t.Errorf("where.json is %s: %v", holds, err)
		}
	}
	// Gone, with a file where the directory of the scope was (Codex R12-M1).
	if err := errors.Join(os.Remove(at), os.Rename(e.path("personal"), e.path("away")), os.WriteFile(e.path("personal"), nil, 0o600)); err != nil {
		t.Fatal(err)
	}
	if _, err := AskFileSystems(context.Background(), e.stateDir, all); err == nil || !strings.Contains(err.Error(), "run the Worker") {
		t.Errorf("where.json is gone: %v", err)
	}
	if _, err := AskFileSystems(context.Background(), e.stateDir, nil); err != nil {
		t.Errorf("where.json is not there, and nothing was followed: %v", err)
	}
	if err := errors.Join(os.Remove(e.path("personal")), os.Rename(e.path("away"), e.path("personal"))); err != nil {
		t.Fatal(err)
	}
	e.restart()
	if _, err := AskFileSystems(context.Background(), e.stateDir, all); err != nil {
		t.Errorf("the Worker started, and: %v", err)
	}
}

// A journal of version 1 whose application ended is no application that did
// not end: the command says what is left, and the Worker removes it.
func TestR21ACommandBesideTheJournalOfAnEndedApplication(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"s.md": "S\n"})
	e.looks(2)
	head := e.ledger(e.personal).GitCommit
	if err := os.WriteFile(filepath.Join(e.recordsOf(e.personal), journalFile), fmt.Appendf(nil, `{"version":1,"fromCommit":%q,"toCommit":%q,"changes":[]}`, head, head), 0o600); err != nil {
		t.Fatal(err)
	}
	add := func() error { _, err := Add(context.Background(), e.stateDir, nil, true); return err }
	if err := add(); err == nil || !strings.Contains(err.Error(), "an application that ended") {
		t.Errorf("config add says %v", err)
	}
	e.looks(1)
	if err := add(); err != nil {
		t.Errorf("after the next look: %v", err)
	}
	// So is one of today, of a revision that was recorded, and of a command
	// that was stopped (Codex R12-M1).
	e.plane.publish(e.personal, map[string]string{"s.md": "S2\n"})
	if !e.stopAt(func(step, _ string) error {
		if step == "recorded" {
			panic(crash{})
		}
		return nil
	}) || !e.journalLeft(e.personal) {
		t.Fatal("not stopped, or no journal is left")
	}
	e.restart()
	if err := add(); err == nil || !strings.Contains(err.Error(), "an application that ended") {
		t.Errorf("beside the journal of a recorded revision config add says %v", err)
	}
	e.looks(1)
	e.write("personal/s.md", "mine\n")
	d, err := openDesk(context.Background(), e.stateDir)
	if err != nil {
		t.Fatal(err)
	}
	d.t.fault = func(step, _ string) error {
		if step == "after" {
			panic(crash{})
		}
		return nil
	}
	if !stopDesk(d, func() { _, _ = d.resolve(context.Background(), "s.md", false, false, false) }) || !e.journalLeft(e.personal) {
		t.Fatal("the command was not stopped, or no journal is left")
	}
	if err := add(); err == nil || !strings.Contains(err.Error(), "a command that was stopped") {
		t.Errorf("beside the journal of a command config add says %v", err)
	}
	e.looks(2)
	if err := add(); err != nil {
		t.Errorf("in the end: %v", err)
	}
}

// What the refusal says was left is what is known of it: a journal that
// is not read is not called unfinished, and what could not be looked at is not
// said to be there.
func TestR21WhatIsNotKnownOfWhatWasLeft(t *testing.T) {
	t.Parallel()
	for _, code := range []string{UnsupportedFileSystem, NoBirthTime, MarkIsDirectory} {
		got := Unsupported{Code: code, Dir: "d", Journal: true, Unread: "configsync: why", Staged: true, StagedUnseen: true}.Error()
		if strings.Contains(got, "did not end") || strings.Contains(got, "files in "+tmpDir) || !strings.Contains(got, "which this Worker does not take up") || !strings.Contains(got, "could not be looked at") {
			t.Errorf("%s: %s", code, got)
		}
	}
	if os.Geteuid() == 0 {
		t.Skip("as root every directory can be passed")
	}
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if u := refusalIn(NoBirthTime, "", "user", "", dir, tree{root: root}); u.Staged || u.StagedUnseen {
		t.Errorf("nothing was left: %+v", u)
	}
	if err := os.Chmod(dir, 0); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0o755)
	if u := refusalIn(NoBirthTime, "", "user", "", dir, tree{root: root}); !u.StagedUnseen {
		t.Errorf("it could not be looked at: %+v", u)
	}
}

// A directory that is held because it could not be listed is added by its
// name, and the answer says that it is one: everything in it goes.
func TestR21AddOfADirectorySaysThatItIsOne(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every directory can be listed")
	}
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
	e.write("personal/a.md", "a\n")
	e.write("personal/d/x.md", "x\n")
	e.write("personal/d/y.md", "y\n")
	at := e.path("personal/d")
	if err := os.Chmod(at, 0); err != nil {
		t.Fatal(err)
	}
	e.looks(2)
	// Not before it can be listed: nobody knows what is in it.
	if added, err := Add(context.Background(), e.stateDir, []string{"a.md", "d"}, false); err == nil {
		t.Errorf("added %v", added)
	}
	if err := os.Chmod(at, 0o755); err != nil {
		t.Fatal(err)
	}
	added, err := Add(context.Background(), e.stateDir, []string{"a.md", "d"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(added.Paths, []string{"a.md", "d/", "d/x.md", "d/y.md"}) {
		t.Errorf("added %v", added)
	}
	e.looks(3)
	if n := len(e.plane.published); n == 0 {
		t.Error("nothing was published")
	} else if got := e.plane.sentFiles(t, n-1); got["d/x.md"] != "x\n" || got["d/y.md"] != "y\n" || got["a.md"] != "a\n" {
		t.Errorf("published %v", got)
	}
}
