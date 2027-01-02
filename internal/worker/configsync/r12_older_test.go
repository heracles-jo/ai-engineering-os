//go:build darwin || linux

package configsync

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// mainsJournal puts the journal main's build keeps (version 1: what was
// planned, and nothing of what was done) beside the record of sc, which is
// written as main's (version 2): of an application to next, as main leaves
// it when it stops after it renamed the last file into place. ended says
// that the record names next: main stopped before it removed the journal.
func (e *env) mainsJournal(sc *Scope, was, next *Revision, before, after map[string]string, ended bool) {
	e.t.Helper()
	var changes []change
	for p := range before {
		if before[p] != after[p] {
			changes = append(changes, change{Path: p, Before: sha256Hex([]byte(before[p])), After: sha256Hex([]byte(after[p]))})
		}
	}
	raw, err := json.Marshal(map[string]any{"version": 1, "fromCommit": was.GitCommit, "toCommit": next.GitCommit, "toRevision": next.ID, "changes": changes})
	if err != nil {
		e.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(e.stateDir, ledgerDir, sc.ID, journalFile), raw, 0o600); err != nil {
		e.t.Fatal(err)
	}
	e.editRecord(sc, func(m map[string]any) {
		m["version"] = 2
		if !ended && m["gitCommit"] != was.GitCommit {
			e.t.Fatalf("the record names %v", m["gitCommit"])
		}
	})
	if !ended {
		for p, content := range after {
			e.write(kindDirs[sc.Kind]+"/"+p, content)
		}
	}
	e.write(kindDirs[sc.Kind]+"/"+tmpDir+"/0", "staged by main\n")
}

// Codex R12-H1: main's build stopped in an application, and this one is
// started in its place. The journal says only what was planned. A
// directory was renamed meanwhile, and the head is back at what it was:
// this build "undid" the application and published the half of a revision
// under the new name. It does nothing now: not in the scope, not in what is
// stored of it (the record stays main's, so main's build can go on), at no
// look, and says so in the status, the commands and the log. The other
// scope is followed.
func TestR12AnApplicationMainDidNotEndIsLeftToMain(t *testing.T) {
	t.Parallel()
	before := map[string]string{"a.md": "A\n", "d/z.md": "Z\n"}
	after := map[string]string{"a.md": "B\n", "d/z.md": "Y\n"}
	for _, kind := range []string{"user", "tenant"} {
		for _, moved := range []bool{false, true} {
			t.Run(kindDirs[kind]+map[bool]string{true: ", a directory renamed"}[moved], func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				sc, other, in := e.personal, e.shared, ScopePersonal
				if kind == "tenant" {
					sc, other, in = e.shared, e.personal, ScopeShared
				}
				was := e.plane.publish(sc, before)
				e.plane.publish(other, map[string]string{"o.md": "O\n"})
				e.looks(2)
				next := e.plane.publish(sc, after)
				e.mainsJournal(sc, was, next, before, after, false)
				if moved {
					if err := os.Rename(e.path(kindDirs[kind]+"/d"), e.path(kindDirs[kind]+"/other")); err != nil {
						t.Fatal(err)
					}
				}
				e.plane.publish(sc, before)
				o2 := e.plane.publish(other, map[string]string{"o.md": "O2\n"})
				dir := filepath.Join(e.stateDir, ledgerDir, sc.ID)
				state, files, published := everything(t, dir), everything(t, e.path(kindDirs[kind])), len(e.plane.published)
				sink := &logSink{}
				for range 2 {
					e.restart()
					e.syncer.log = slog.New(sink)
					for look := range 3 {
						if err := e.once(); err == nil || !strings.Contains(err.Error(), "an application that the Worker of before began did not end") {
							t.Fatalf("look %d: %v", look, err)
						}
					}
				}
				if diff := sameEverything(state, everything(t, dir)); diff != "" {
					t.Fatalf("what is stored of the scope changed: %s", diff)
				}
				if diff := sameEverything(files, everything(t, e.path(kindDirs[kind]))); diff != "" {
					t.Fatalf("the scope changed: %s", diff)
				}
				if n := len(e.plane.published); n != published {
					t.Fatalf("%d publications", n-published)
				}
				if got := e.ledger(other).RevisionID; got != o2.ID {
					t.Fatalf("the other scope is at %s, its head is %s", got, o2.ID)
				}
				if st := e.asked(sc); !strings.Contains(st.Waiting, "an application that the Worker of before began did not end") || !strings.Contains(st.Waiting, wayOut) {
					t.Fatalf("the status says: %q", st.Waiting)
				}
				if _, err := ResolveIn(context.Background(), e.stateDir, in, "a.md", true); err == nil || !strings.Contains(err.Error(), wayOut) {
					t.Fatalf("a command says: %v", err)
				}
				if got := sink.said("a scope was not followed this time", "cause"); len(got) == 0 || got[0] != CauseOlderBuild {
					t.Fatalf("the log names the causes %q", got)
				}
			})
		}
	}
}

// The application ended, and main stopped before it removed the journal:
// its record names the revision. This build takes that over by itself,
// marks no path and publishes nothing but what the user changed since;
// what is in the staging directory is kept.
func TestR12AnApplicationMainEndedIsTakenOver(t *testing.T) {
	t.Parallel()
	before := map[string]string{"a.md": "A\n", "d/z.md": "Z\n"}
	after := map[string]string{"a.md": "B\n", "d/z.md": "Y\n"}
	for _, kind := range []string{"user", "tenant"} {
		t.Run(kindDirs[kind], func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			sc := e.personal
			if kind == "tenant" {
				sc = e.shared
			}
			e.plane.scopes = []*Scope{sc}
			was := e.plane.publish(sc, before)
			e.looks(2)
			next := e.plane.publish(sc, after)
			e.looks(2)
			e.mainsJournal(sc, was, next, before, after, true)
			if err := os.Rename(e.path(kindDirs[kind]+"/d"), e.path(kindDirs[kind]+"/other")); err != nil {
				t.Fatal(err)
			}
			e.restart()
			e.someLooks(4)
			l := e.ledger(sc)
			if e.journalLeft(sc) || l.Version != ledgerVersion || len(l.Uncertain)+len(l.Conflicts) != 0 {
				t.Fatalf("not taken over: journal %v, record %+v", e.journalLeft(sc), l)
			}
			if got := e.keptOf(kindDirs[kind]); len(got) != 1 {
				t.Fatalf("kept: %v", got)
			}
			e.holds(kindDirs[kind]+"/a.md", "B\n")
			e.holds(kindDirs[kind]+"/other/z.md", "Y\n")
			if kind == "tenant" {
				e.nothingPublished()
				return
			}
			for n := range e.plane.published {
				if got := e.plane.sentFiles(t, n); got["a.md"] != "B\n" || got["other/z.md"] != "Y\n" || got["d/z.md"] != "" {
					t.Fatalf("published %v", got)
				}
			}
			if len(e.plane.published) != 1 {
				t.Fatalf("%d publications of the renamed directory", len(e.plane.published))
			}
		})
	}
}
