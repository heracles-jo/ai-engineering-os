//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// Owner decision 29 (2026-12-26), item 4: where the file system of a
// scope's directory does not exchange two names in one step, or rename
// without replacing, the scope is refused. Nothing is applied, published
// or deleted in it, what is there is left untouched, and the status and
// the log say so (ADR-037, "결함 모델", the addition of 2026-12-26 on rows
// 5, 12 and 14). There is no other
// way to move a file, and nothing of a refusal is stored: the Worker holds
// the answer of the file system in memory, and the status and the commands
// ask the file system themselves.

// asked is the status of the scope sc as a person reads it: what the
// records say (ReadStatus), and what the file system of each scope's
// directory answers (AskFileSystems).
func (e *env) asked(sc *Scope) ScopeStatus {
	e.t.Helper()
	all, err := ReadStatus(e.stateDir)
	if err != nil {
		e.t.Fatal(err)
	}
	if all, err = AskFileSystems(context.Background(), e.stateDir, all); err != nil {
		e.t.Fatal(err)
	}
	for _, st := range all {
		if st.ScopeID == sc.ID || (st.ScopeID == "" && st.Name == kindDirs[sc.Kind]) {
			return st
		}
	}
	e.t.Fatalf("no status of the %s scope", sc.Kind)
	return ScopeStatus{}
}

// noExchange makes the file system of dir answer that it exchanges no
// files, until the test ends or back is called, and counts how often it
// was asked.
func noExchange(t *testing.T, dir string) (asked *int, back func()) {
	t.Helper()
	return answersNo(t, dir, errNoSwap)
}

// answersNo makes the file system of dir answer no, until the test ends or
// back is called, and counts how often it was asked.
func answersNo(t *testing.T, dir string, no error) (asked *int, back func()) {
	t.Helper()
	var mu sync.Mutex
	n := 0
	probeFaults.Store(dir, func() error {
		mu.Lock()
		defer mu.Unlock()
		n++
		return fmt.Errorf("asked: %w", no)
	})
	back = func() { probeFaults.Delete(dir) }
	t.Cleanup(back)
	return &n, back
}

// logSink collects what the Worker logs.
type logSink struct {
	mu   sync.Mutex
	recs []slog.Record
}

func (s *logSink) Enabled(context.Context, slog.Level) bool { return true }
func (s *logSink) WithAttrs([]slog.Attr) slog.Handler       { return s }
func (s *logSink) WithGroup(string) slog.Handler            { return s }
func (s *logSink) Handle(_ context.Context, r slog.Record) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.recs = append(s.recs, r)
	return nil
}

// refusals are the lines that say a scope is not synced, each with its
// attributes.
func (s *logSink) refusals() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for _, r := range s.recs {
		if !strings.HasPrefix(r.Message, "a scope is not synced") {
			continue
		}
		line := r.Level.String()
		r.Attrs(func(a slog.Attr) bool {
			line += " " + a.Key + "=" + a.Value.String()
			return true
		})
		out = append(out, line)
	}
	return out
}

// Item 4: the question to the file system (tree.probe) is asked with
// files of the Worker's own, and leaves the directory as it was: with no
// staging directory, none is left; one that is there keeps every entry,
// and gains none.
func TestD29TheQuestionToTheFileSystemLeavesNothing(t *testing.T) {
	t.Parallel()
	for _, staging := range []bool{false, true} {
		t.Run(fmt.Sprintf("a staging directory there=%v", staging), func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "a.md"), []byte("A\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if staging {
				if err := os.MkdirAll(filepath.Join(dir, tmpDir, "sub"), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, tmpDir, "held-0-1"), []byte("left by a stop\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			was := everything(t, dir)
			root, err := os.OpenRoot(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			if err := (tree{root: root}).probe(); err != nil {
				t.Fatalf("the file system of the tests' directory is asked: %v (the tests run where files are exchanged)", err)
			}
			if diff := sameEverything(was, everything(t, dir)); diff != "" {
				t.Fatalf("the question changed the directory: %s", diff)
			}
		})
	}
}

// Item 4: the question is asked in the staging directory and nowhere else (Codex
// R17-H5). Where that place holds a link it is not asked: nothing is made beyond the
// link or beside it, and the link is as it was. That is no answer, so the look does
// not go on (Codex R9-H4), and the error says what has to be moved away.
func TestD29TheQuestionIsNotAskedThroughALink(t *testing.T) {
	t.Parallel()
	dir, elsewhere := t.TempDir(), t.TempDir()
	if err := os.Symlink(elsewhere, filepath.Join(dir, tmpDir)); err != nil {
		t.Fatal(err)
	}
	was := everything(t, dir)
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	var no *noWorkspace
	if err := (tree{root: root}).probe(); !errors.As(err, &no) || !strings.Contains(err.Error(), filepath.Join(dir, tmpDir)) || refusalCode(err) != "" {
		t.Fatalf("the question: %v, want that %s cannot be used, and no refusal", err, tmpDir)
	}
	if got := everything(t, elsewhere); len(got) != 1 {
		t.Fatalf("the Worker wrote where the link leads: %v", got)
	}
	if diff := sameEverything(was, everything(t, dir)); diff != "" {
		t.Fatalf("the question changed the directory: %s", diff)
	}
}

// refusedText is what a person reads of a refused scope, word for word
// (config status and the commands; RECOVERY.md quotes it).
func refusedText(dir string, left ...string) string {
	s := dir + " is not synced (scope.unsupported_filesystem): the file system there cannot exchange two files in one step or rename a file without replacing another, or part of the directory is on another volume. Without that the Worker cannot keep a file that is saved at the moment it puts another in its place, so it does nothing in this directory: nothing is applied, published or removed, and everything in it is left as it is."
	if len(left) > 0 {
		s += " What an earlier run left there (" + strings.Join(left, ", ") + ") is left untouched as well."
	}
	return s + " To sync it, put the Worker's sync directory (--sync-dir) on a local volume whose file system does both (for example APFS on macOS, ext4 on Linux) and start the Worker again."
}

// Item 4: a scope whose file system exchanges no files is refused. The
// look does not fail; nothing is applied, published or deleted there, and
// the record of the scope is not rewritten, and nothing is written beside
// it. The status says the refusal, word for word, and the log says it
// once, not at every look; the Worker asks the file system once for the
// directory. The other scope, on a file system that does exchange, is
// followed as ever. When the directory is on such a file system again
// (the Worker started anew), the scope is followed again and the status
// says nothing of a refusal.
func TestD29AScopeWithoutAnExchangeIsRefused(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "b1\n"})
	e.plane.publish(e.shared, map[string]string{"s.md": "S1\n"})
	e.looks(2)
	e.holds("personal/a.md", "A\n")
	e.holds("shared/s.md", "S1\n")

	// A change of this PC, a deletion of this PC, and a newer revision of
	// each scope: none of them is acted on in the refused scope.
	e.write("personal/a.md", "mine\n")
	e.remove("personal/b.md")
	e.plane.publish(e.personal, map[string]string{"a.md": "A2\n", "b.md": "b2\n", "c.md": "new\n"})
	e.plane.publish(e.shared, map[string]string{"s.md": "S2\n"})
	state := filepath.Join(e.stateDir, ledgerDir, e.personal.ID)
	was, record, published := everything(t, e.path("personal")), everything(t, state), len(e.plane.published)

	asked, back := noExchange(t, e.path("personal"))
	e.restart()
	sink := &logSink{}
	e.syncer.log = slog.New(sink)
	moved := 0
	e.syncer.fault = func(step, p string) error {
		if step == "rename" && !strings.HasPrefix(p, "s.md") && p != tmpDir+"/0" {
			moved++
		}
		return nil
	}
	for i := range 4 {
		if err := e.once(); err != nil {
			t.Fatalf("look %d failed: %v (a refused scope is no failure of the look)", i, err)
		}
	}
	e.holds("shared/s.md", "S2\n")
	if diff := sameEverything(was, everything(t, e.path("personal"))); diff != "" {
		t.Fatalf("the refused directory changed: %s", diff)
	}
	if diff := sameEverything(record, everything(t, state)); diff != "" {
		t.Fatalf("the records of the refused scope changed (nothing of a refusal is stored): %s", diff)
	}
	if n := len(e.plane.published); n != published {
		t.Fatalf("%d publications from a refused scope", n-published)
	}
	if *asked != 1 {
		t.Fatalf("the file system was asked %d times in 4 looks; want once for the directory", *asked)
	}
	if got := sink.refusals(); len(got) != 1 {
		t.Fatalf("logged %d times in 4 looks: %q", len(got), got)
	} else if want := "WARN scope=" + e.personal.ID + " dir=personal code=scope.unsupported_filesystem journalLeft=false stagingLeft=false"; got[0] != want {
		t.Fatalf("logged %q; want %q", got[0], want)
	}
	st := e.asked(e.personal)
	if st.Unsupported == nil {
		t.Fatalf("config status does not say the scope is refused: %+v", st)
	}
	if got, want := st.Unsupported.Error(), refusedText(e.path("personal")); got != want {
		t.Fatalf("the status says:\n%s\nwant:\n%s", got, want)
	}
	if st.Unsupported.Code != UnsupportedFileSystem || st.Unsupported.Kind != "user" || st.Unsupported.ScopeID != e.personal.ID {
		t.Fatalf("the status has %+v", st.Unsupported)
	}
	if st.Seq == 0 || len(st.Conflicts) != 0 {
		t.Fatalf("the status of the refused scope lost what the record says: %+v", st)
	}
	if other := e.asked(e.shared); other.Unsupported != nil {
		t.Fatalf("the other scope is said to be refused: %+v", other.Unsupported)
	}
	// The status asked the file system, and left the directory and the
	// records as they were.
	if diff := sameEverything(was, everything(t, e.path("personal"))); diff != "" {
		t.Fatalf("the status changed the refused directory: %s", diff)
	}
	if diff := sameEverything(record, everything(t, state)); diff != "" {
		t.Fatalf("the status changed the records: %s", diff)
	}

	// The file system exchanges again: the same Worker goes on refusing
	// the directory it asked (it asks at its start and of another
	// directory), and one started anew follows the scope.
	back()
	if err := e.once(); err != nil {
		t.Fatal(err)
	}
	if diff := sameEverything(was, everything(t, e.path("personal"))); diff != "" {
		t.Fatalf("the refusal ended without a start and without another directory: %s", diff)
	}
	e.restart()
	e.someLooks(4)
	if st := e.asked(e.personal); st.Unsupported != nil {
		t.Fatalf("still said to be refused after a start on a file system that exchanges: %+v", st.Unsupported)
	}
	// What waited is acted on now, as it would have been: the change of
	// this PC meets the newer revision.
	if l := e.ledger(e.personal); len(l.Conflicts) == 0 && fileHolds(t, e.path("personal/a.md")) == "mine\n" && len(e.plane.published) == published {
		t.Fatalf("the scope is not followed after the refusal ended: %+v", l)
	}
	e.holds("personal/c.md", "new\n")
}

// Item 4: the file system is asked again when the scope's directory is
// another one (moved away and made anew).
func TestD29ARefusedDirectoryIsAskedAgainWhenItIsAnotherOne(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.shared}
	e.plane.publish(e.shared, map[string]string{"s.md": "S1\n"})
	asked, _ := noExchange(t, e.path("shared"))
	e.looks(3)
	if *asked != 1 {
		t.Fatalf("asked %d times in 3 looks of one directory", *asked)
	}
	if err := os.Rename(e.path("shared"), e.path("shared-away")); err != nil {
		t.Fatal(err)
	}
	e.looks(3)
	if *asked != 2 {
		t.Fatalf("asked %d times; want once more for the new directory", *asked)
	}
	if got := everything(t, e.path("shared")); len(got) != 1 {
		t.Fatalf("the Worker wrote in the refused directory: %v", got)
	}
}

// Item 4: what an earlier run left in a scope that is refused now (an
// application that did not end: its journal, its staging directory, the
// files as the stop left them) is left byte for byte, and the status and
// the log say that it is there. Started again where files are exchanged,
// the Worker takes the journal up as after any stop.
func TestD29WhatAnEarlierRunLeftInARefusedScopeIsUntouched(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"a.md": "B\n", "b.md": "b2\n"})
	if !e.stopAt(func(step, p string) error {
		if step == justMoved && p == "a.md" {
			panic(crash{})
		}
		return nil
	}) {
		t.Fatal("the application did not stop where the test stops it")
	}
	state := filepath.Join(e.stateDir, ledgerDir, e.personal.ID)
	wasDir, wasState := everything(t, e.path("personal")), everything(t, state)
	if _, ok := wasDir[tmpDir]; !ok || wasState[journalFile] == "" {
		t.Fatalf("no staging directory or no journal is left: the test does not run what it names (%v)", wasState)
	}
	_, back := noExchange(t, e.path("personal"))
	e.restart()
	sink := &logSink{}
	e.syncer.log = slog.New(sink)
	for i := range 3 {
		if err := e.once(); err != nil {
			t.Fatalf("look %d failed: %v", i, err)
		}
	}
	if diff := sameEverything(wasDir, everything(t, e.path("personal"))); diff != "" {
		t.Fatalf("the refused directory changed: %s", diff)
	}
	if diff := sameEverything(wasState, everything(t, state)); diff != "" {
		t.Fatalf("the records of the refused scope changed: %s", diff)
	}
	st := e.asked(e.personal)
	if diff := sameEverything(wasDir, everything(t, e.path("personal"))); diff != "" {
		t.Fatalf("the status changed the refused directory: %s", diff)
	}
	if st.Unsupported == nil || !st.Unsupported.Journal || !st.Unsupported.Staged {
		t.Fatalf("the status does not say what is left there: %+v", st.Unsupported)
	}
	if got, want := st.Unsupported.Error(), refusedText(e.path("personal"), "an application that did not end", "files in .aeos-tmp"); got != want {
		t.Fatalf("the status says:\n%s\nwant:\n%s", got, want)
	}
	if got := sink.refusals(); len(got) != 1 || !strings.HasSuffix(got[0], "journalLeft=true stagingLeft=true") {
		t.Fatalf("logged %q", got)
	}
	back()
	e.restart()
	e.someLooks(4)
	if e.journalLeft(e.personal) {
		t.Fatal("the journal was not taken up after the refusal ended")
	}
	if _, err := os.Lstat(e.path("personal/" + tmpDir)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("the staging directory is left: %v", err)
	}
	e.holds("personal/a.md", "B\n")
}

// Item 4: there is no other way to move a file. A move that meets no
// exchange after the question was answered (another volume mounted inside
// the scope, at one path) is not made: nothing is copied, linked or
// deleted in its place. The application fails as for any failure of the
// disk, what it had placed is put back, and the files are as before it;
// the look after finds the same and leaves the same.
func TestD29AMoveThatMeetsNoExchangeIsNotMade(t *testing.T) {
	t.Parallel()
	e, one, two := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"a.md": "B\n", "b.md": "b2\n"})
	was := everything(t, e.path("personal"))
	met := 0
	e.syncer.fault = func(step, p string) error {
		if step == "rename" && p == "b.md" {
			met++
			return errNoSwap
		}
		return nil
	}
	for look := range 3 {
		_ = e.once()
		if met == 0 {
			t.Fatal("no move was tried at b.md: the test does not run what it names")
		}
		if diff := sameEverything(was, everything(t, e.path("personal"))); diff != "" {
			t.Fatalf("look %d: the directory is not as before the application: %s", look, diff)
		}
		if r := e.last(e.personal); !r.Failed || r.Reason != "apply.failed" || r.FailedRevisionID != two.ID || r.AppliedRevisionID != one.ID {
			t.Fatalf("look %d: reported %+v", look, r)
		}
		if e.journalLeft(e.personal) {
			t.Fatalf("look %d: a journal is left", look)
		}
	}
	e.nothingPublished()
}

// Item 4: the commands change nothing in a scope whose file system
// exchanges no files: they ask as the Worker asks, and say what the
// status says.
func TestD29ACommandChangesNothingInARefusedScope(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
	e.looks(2)
	e.write("personal/a.md", "mine\n")
	e.plane.publish(e.personal, map[string]string{"a.md": "A2\n"})
	e.someLooks(3)
	e.conflicting(e.personal, "a.md")
	ctx := context.Background()
	d, err := openDesk(ctx, e.stateDir)
	if err != nil {
		t.Fatal(err)
	}
	target := rootName(d.t.root)
	d.close()
	noExchange(t, target)
	was, record := everything(t, e.path("personal")), e.stateBytes(e.personal)
	var refused Unsupported
	if err := Resolve(ctx, e.stateDir, "a.md", false); !errors.As(err, &refused) {
		t.Fatalf("config resolve: %v, want the refusal", err)
	}
	if got, want := refused.Error(), refusedText(target); got != want {
		t.Fatalf("the command says:\n%s\nwant:\n%s", got, want)
	}
	if _, err := Add(ctx, e.stateDir, []string{"a.md"}, false); !errors.As(err, &refused) {
		t.Fatalf("config add: %v, want the refusal", err)
	}
	if diff := sameEverything(was, everything(t, e.path("personal"))); diff != "" {
		t.Fatalf("a command changed the refused directory: %s", diff)
	}
	if got := e.stateBytes(e.personal); string(got) != string(record) {
		t.Fatal("a command rewrote the record of the refused scope")
	}
}

// Item 4: a scope refused before the Worker ever wrote a record of it is
// said in the status all the same (by its directory), and nothing is made
// in a directory that is not there.
func TestD29ARefusedScopeWithNoRecordIsSaid(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.shared}
	e.plane.publish(e.shared, map[string]string{"s.md": "S1\n"})
	noExchange(t, e.path("shared"))
	e.looks(2)
	st := e.asked(e.shared)
	if st.Unsupported == nil || st.Seq != 0 || st.Name != "shared" {
		t.Fatalf("the status of a scope refused from its first look: %+v", st)
	}
	if _, err := os.Lstat(e.path("personal")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("the status made the directory of a scope that is not followed: %v", err)
	}
	if got := everything(t, e.path("shared")); len(got) != 1 {
		t.Fatalf("something was written in the refused directory: %v", got)
	}
}

// Item 4: the status asks the file system under the lock of the state
// directory. While a Worker holds it the question is not asked (the two
// would meet in the staging directory): the status says that it was not,
// and what it read stays as read.
func TestD29TheStatusDoesNotAskWhileAWorkerLooks(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.shared}
	e.plane.publish(e.shared, map[string]string{"s.md": "S1\n"})
	e.looks(2)
	unlock, err := lockDir(filepath.Join(e.stateDir, ledgerDir))
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	read, err := ReadStatus(e.stateDir)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	was := everything(t, e.path("shared"))
	got, err := AskFileSystems(ctx, e.stateDir, read)
	if err == nil {
		t.Fatal("the file system was asked while the lock was held")
	}
	if fmt.Sprint(got) != fmt.Sprint(read) {
		t.Fatalf("the status changed though nothing was asked: %+v", got)
	}
	if diff := sameEverything(was, everything(t, e.path("shared"))); diff != "" {
		t.Fatalf("the directory changed though the lock was held: %s", diff)
	}
}
