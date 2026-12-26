//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The one way by which a person ends what waits for them in a scope
// (wayOut): docs/runbooks/RECOVERY.md 'scope를 옆으로 옮기고 새로 받는다'.
// With the Worker stopped the directory of the scope and what is stored of
// it are moved aside whole; the Worker makes the scope anew and gives it
// the head; the person copies back what they want. (The way before it was
// to judge every path of the journal and to remove the journal: with one
// path judged wrong, what a revision had half done was published as the
// user's, Codex R10-H2 and R11-M4.)

// setAside is the person's part of it, the Worker stopped: the directory
// of the scope and its state are moved aside. It returns where the
// directory is now, and starts the Worker.
func (e *env) setAside(sc *Scope) string {
	e.t.Helper()
	aside := e.t.TempDir()
	kind := kindDirs[sc.Kind]
	for from, to := range map[string]string{
		e.path(kind): filepath.Join(aside, kind),
		filepath.Join(e.stateDir, ledgerDir, sc.ID): filepath.Join(aside, "state"),
	} {
		if err := os.Rename(from, to); err != nil {
			e.t.Fatal(err)
		}
	}
	e.restart()
	return filepath.Join(aside, kind)
}

// userFiles is what the directory holds beside what is the Worker's.
func userFiles(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for p, c := range everything(t, dir) {
		if c != "/" && !strings.HasPrefix(p, ".aeos-") {
			out[p] = c
		}
	}
	return out
}

func TestR11AScopeSetAsideComesAnewAndOnlyWhatIsCopiedBackIsPublished(t *testing.T) {
	t.Parallel()
	before := map[string]string{"a.md": "A\n", "d/b.md": "B\n", "d/keep.md": "k\n", "e/c.md": "C\n", "e/keep.md": "k\n", "z.md": "Z\n"}
	next := map[string]string{"d/b.md": "other b\n", "d/keep.md": "k\n", "e/c2.md": "new c\n", "e/keep.md": "k\n", "z.md": "other z\n"}
	for _, kind := range []string{"personal", "shared"} {
		for _, why := range []string{"no birth time", "directories renamed", "the journal's log is damaged"} {
			for _, stop := range []string{"in the middle", "before the record"} {
				t.Run(fmt.Sprintf("%s, %s, stopped %s", kind, why, stop), func(t *testing.T) {
					t.Parallel()
					e := newEnv(t)
					sc := e.personal
					if kind == "shared" {
						sc = e.shared
					}
					e.plane.scopes = []*Scope{sc}
					if why == "no birth time" {
						e.without(kind)
					}
					e.plane.publish(sc, before)
					e.looks(2)
					e.plane.publish(sc, next)
					step, at, head := justMoved, "e/c.md", next
					if stop == "before the record" {
						step, at = "record", ""
					}
					if !e.crashAt(step, at) || !e.journalLeft(sc) {
						t.Fatal("the Worker did not stop with a journal: the test does not run what it names")
					}
					switch why {
					case "directories renamed":
						// Each is moved away, and another with the same
						// files stands at its name.
						for _, d := range []string{"d", "e"} {
							from := e.path(kind + "/" + d)
							if err := os.Rename(from, from+"-old"); err != nil {
								t.Fatal(err)
							}
							for p, c := range everything(t, from+"-old") {
								if c != "/" {
									e.write(kind+"/"+d+"/"+p, c)
								}
							}
						}
					case "the journal's log is damaged":
						name := filepath.Join(e.stateDir, ledgerDir, sc.ID, logFile)
						raw, err := os.ReadFile(name)
						if err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(name, append([]byte("no record\n"), raw...), 0o600); err != nil {
							t.Fatal(err)
						}
					}
					e.restart()
					e.someLooks(3)
					if !e.journalLeft(sc) {
						t.Fatal("the recovery does not wait: the test does not run what it names")
					}
					if stop == "before the record" {
						// The scope goes back to what it had meanwhile.
						head = before
						e.plane.publish(sc, before)
						e.someLooks(2)
					}
					// What the user did and nobody published: an edit, and a
					// new file.
					e.write(kind+"/z.md", "my z\n")
					e.write(kind+"/new/mine.md", "mine\n")
					e.someLooks(3)
					e.nothingPublished()
					was := everything(t, e.path(kind))

					aside := e.setAside(sc)
					e.someLooks(4)
					e.nothingPublished()
					if d := sameEverything(head, userFiles(t, e.path(kind))); d != "" {
						t.Fatalf("the directory made anew does not hold the head: %s", d)
					}
					if st := e.asked(sc); st.Waiting != "" || len(st.Uncertain) != 0 || len(st.Conflicts) != 0 || st.Drift != 0 || e.journalLeft(sc) {
						t.Errorf("the status after it: %+v, journal left %v", st, e.journalLeft(sc))
					}
					if d := sameEverything(was, everything(t, aside)); d != "" {
						t.Errorf("what was moved aside changed: %s", d)
					}

					// The person copies back what they want.
					want := map[string]string{}
					for p, c := range head {
						want[p] = c
					}
					for _, p := range []string{"z.md", "new/mine.md"} {
						want[p] = fileHolds(t, filepath.Join(aside, p))
						e.write(kind+"/"+p, want[p])
					}
					e.someLooks(5)
					if d := sameEverything(want, userFiles(t, e.path(kind))); d != "" {
						t.Errorf("after the copy: %s", d)
					}
					if kind == "shared" {
						e.nothingPublished()
						return
					}
					n := len(e.plane.published)
					if n == 0 {
						t.Fatal("what was copied back was not published")
					}
					for i := range n {
						for p, c := range e.plane.sentFiles(t, i) {
							if head[p] != c && want[p] != c {
								t.Errorf("publication %d holds %q at %s, which the user did not copy back", i, c, p)
							}
						}
					}
					if d := sameEverything(want, e.plane.sentFiles(t, n-1)); d != "" {
						t.Errorf("the last publication: %s", d)
					}
				})
			}
		}
	}
}

// What is put into the directory before the Worker gave the head is not
// published, and is not lost: a file the scope has not is held, and one it
// has otherwise is a conflict. (The runbook says to wait for that reason.)
func TestR11WhatIsCopiedBackTooEarlyIsHeldAndNotLost(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n"}, map[string]string{"a.md": "B\n"})
	if !e.crashAt("record", "") {
		t.Fatal("the Worker did not stop: the test does not run what it names")
	}
	e.setAside(e.personal)
	e.write("personal/a.md", "my a\n")
	e.write("personal/new.md", "new\n")
	e.someLooks(5)
	e.nothingPublished()
	e.holds("personal/a.md", "my a\n")
	e.holds("personal/new.md", "new\n")
	st := e.asked(e.personal)
	if len(st.Conflicts) != 1 || st.Conflicts[0].Path != "a.md" || st.Unsynced["new.md"] != Held {
		t.Errorf("the status: conflicts %v, not sent %v", st.Conflicts, st.Unsynced)
	}
}

// While a path waits for a person the recovery goes on past it and undoes
// the others, whichever comes first; nothing of the scope is published;
// and the status names the path, and with the log says where the way out
// is written.
func TestR11ARecoveryGoesOnPastAPathThatWaits(t *testing.T) {
	t.Parallel()
	for _, waits := range []string{"a/f.md", "b/f.md", "c/f.md"} {
		t.Run(waits, func(t *testing.T) {
			t.Parallel()
			before := map[string]string{"a/f.md": "1\n", "b/f.md": "2\n", "c/f.md": "3\n"}
			e, _, _ := atFirstOwn(t, before, map[string]string{"a/f.md": "x1\n", "b/f.md": "x2\n", "c/f.md": "x3\n"})
			if !e.crashAt("record", "") {
				t.Fatal("the Worker did not stop: the test does not run what it names")
			}
			dir := e.path("personal/" + filepath.Dir(waits))
			if err := os.Rename(dir, e.path("moved")); err != nil {
				t.Fatal(err)
			}
			e.write("personal/mine.md", "mine\n")
			e.restart()
			sink := &logSink{}
			e.syncer.log = slog.New(sink)
			e.someLooks(4)
			if !e.journalLeft(e.personal) {
				t.Fatal("nothing waits: the test does not run what it names")
			}
			for p, c := range before {
				if p != waits {
					e.holds("personal/"+p, c)
				}
			}
			e.nothingPublished()
			if st := e.asked(e.personal); !strings.Contains(st.Waiting, waits) || !strings.Contains(st.Waiting, wayOut) {
				t.Errorf("the status: %q", st.Waiting)
			}
			see := sink.said("a scope was not followed this time", "see")
			if len(see) == 0 || slices.ContainsFunc(see, func(s string) bool { return !strings.Contains(s, wayOut) }) {
				t.Errorf("the log says to read on at %q", see)
			}
			if err := os.Rename(e.path("moved"), dir); err != nil {
				t.Fatal(err)
			}
			e.someLooks(5)
			if e.journalLeft(e.personal) {
				t.Error("the directory is back, and the journal stays")
			}
			e.publishedLast("mine.md", "mine\n")
		})
	}
}

// The shared directory after a remount, where nothing says when it was
// made: it cannot be told from another one, and the whole of the journal
// waits. Nothing is changed or published, and the status names the
// directory and the way out.
func TestR11ASharedDirectoryRemountedWithNoBirthTimeWaits(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.shared}
	e.without("shared")
	e.plane.publish(e.shared, map[string]string{"a.md": "A\n", "d/b.md": "B\n"})
	e.looks(2)
	e.plane.publish(e.shared, map[string]string{"a.md": "A2\n", "d/b.md": "B2\n"})
	if !e.crashAt("record", "") {
		t.Fatal("the Worker did not stop: the test does not run what it names")
	}
	e.remountedJournal(e.shared)
	was := everything(t, e.path("shared"))
	e.restart()
	sink := &logSink{}
	e.syncer.log = slog.New(sink)
	for range 3 {
		if err := e.once(); !errors.Is(err, errRemounted) {
			t.Fatalf("the look says %v", err)
		}
	}
	if d := sameEverything(was, everything(t, e.path("shared"))); d != "" {
		t.Errorf("the directory changed: %s", d)
	}
	e.nothingPublished()
	if st := e.asked(e.shared); !strings.Contains(st.Waiting, wayOut) || !strings.Contains(st.Waiting, e.path("shared")) {
		t.Errorf("the status: %q", st.Waiting)
	}
	if got := sink.said("a scope was not followed this time", "cause"); len(got) != 3 || got[0] != CauseOtherDirectory {
		t.Errorf("the log names the causes %q", got)
	}
}
