package configsync

import (
	"os"
	"path/filepath"
	"testing"
)

// The reproductions of the fourth review of P1-003J (of d02c806) on the
// Syncer's side: a path that waits for the user is always shown, whatever
// it holds, in the scope it waits in (Codex R4-M1; Claude R4-M2). That
// nothing is sent for it is in r5s_unanswered_test.go.

// statusOf returns what config status says of the scope sc.
func (e *env) statusOf(sc *Scope) ScopeStatus {
	e.t.Helper()
	all, err := ReadStatus(e.stateDir)
	if err != nil {
		e.t.Fatal(err)
	}
	for _, st := range all {
		if st.ScopeID == sc.ID {
			return st
		}
	}
	e.t.Fatalf("no status of the %s scope", sc.Kind)
	return ScopeStatus{}
}

func listed(conflicts []Conflict, p string) (Conflict, bool) {
	for _, c := range conflicts {
		if c.Path == p {
			return c, true
		}
	}
	return Conflict{}, false
}

// Claude R4-M2, Codex R4-M1: a path waits, and what it held when it was
// marked becomes what the revision has (the same content published from
// another PC). The mark still holds the path, so the status still shows
// it; and when the user edits the file later, the edit is not published,
// and the status and the report say which path waits, holding what.
func TestR5S3AMarkIsShownWhateverThePathHolds(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "b1\n"})
	e.looks(2)
	e.uncertainAt(e.personal, "a.md", "A2\n")
	e.plane.publish(e.personal, map[string]string{"a.md": "A2\n", "b.md": "b2\n"})
	e.someLooks(3)
	e.holds("personal/b.md", "b2\n")
	e.waits(e.personal, "a.md")
	if _, shown := listed(e.statusOf(e.personal).Conflicts, "a.md"); !shown {
		t.Fatalf("a.md waits for the user and the status does not show it: %+v", e.statusOf(e.personal))
	}

	e.write("personal/a.md", "later\n")
	e.someLooks(4)
	e.nothingPublished()
	e.waits(e.personal, "a.md")
	if _, shown := listed(e.statusOf(e.personal).Conflicts, "a.md"); !shown {
		t.Fatalf("after the later edit the status does not show a.md: %+v", e.statusOf(e.personal))
	}
	c, reported := listed(e.last(e.personal).Conflicts, "a.md")
	if !reported || c.Mine != sha256Hex([]byte("later\n")) || c.Theirs != sha256Hex([]byte("A2\n")) {
		t.Fatalf("the report does not say what a.md holds against the revision followed: %+v", e.last(e.personal))
	}
}

// The same in the shared scope, which is only received: the status of the
// shared scope shows the path, whatever it holds.
func TestR5S3ASharedMarkIsShownWhateverThePathHolds(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.shared}
	e.plane.publish(e.shared, map[string]string{"a.md": "A\n", "b.md": "b1\n"})
	e.looks(2)
	e.uncertainAt(e.shared, "a.md", "A2\n")
	e.plane.publish(e.shared, map[string]string{"a.md": "A2\n", "b.md": "b2\n"})
	e.someLooks(3)
	e.holds("shared/b.md", "b2\n")
	e.waits(e.shared, "a.md")
	if _, shown := listed(e.statusOf(e.shared).Conflicts, "a.md"); !shown {
		t.Fatalf("a.md waits for the user and the status does not show it: %+v", e.statusOf(e.shared))
	}
}

// A path that waits and holds no plain file (a directory stands there, and
// the mark says so, as the placement records it) is shown too. The report
// names no hash for it: the Control Plane takes none that is no SHA-256
// (the plane of these tests refuses such a report as the Control Plane
// does).
func TestR5S3AMarkOfAPathThatHoldsNoFileIsShown(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "b1\n"})
	e.looks(2)
	e.remove("personal/a.md")
	if err := os.Mkdir(e.path("personal/a.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	l := e.ledger(e.personal)
	was := l.Files["a.md"]
	if err := mark(map[string]conflict{"a.md": {Base: was, Mine: unsafe, Theirs: was}}, &l, filepath.Join(e.stateDir, ledgerDir, e.personal.ID)); err != nil {
		t.Fatal(err)
	}
	e.someLooks(3)
	e.waits(e.personal, "a.md")
	c, shown := listed(e.statusOf(e.personal).Conflicts, "a.md")
	if !shown {
		t.Fatalf("a.md waits for the user and the status does not show it: %+v", e.statusOf(e.personal))
	}
	if c.Mine != "" && len(c.Mine) != 64 {
		t.Fatalf("the status names %q as the content of what is no file", c.Mine)
	}
	if len(e.plane.refusedReports) != 0 {
		t.Fatalf("a report the Control Plane does not take was sent: %+v", e.plane.refusedReports)
	}
}

// Codex R4-M1, second observation (contract I5): a revision is followed
// while a path that waits for the user holds something else than the
// revision has for it. The report names the revision followed, and says
// that not all of it is in place here: the count of files that differ, and
// in the owner's own scope the path, with what it holds against what the
// revision has. (That such a path waits for the user, and is no ordinary
// change of this PC, the report has no field for: the status says it.)
func TestR5S3TheReportSaysWhatIsNotInPlace(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"user", "tenant"} {
		t.Run(kindDirs[kind], func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			sc := e.personal
			if kind == "tenant" {
				sc = e.shared
			}
			dir := kindDirs[kind]
			e.plane.scopes = []*Scope{sc}
			e.plane.publish(sc, map[string]string{"a.md": "A\n", "b.md": "b1\n"})
			e.looks(2)
			e.uncertainAt(sc, "a.md", "unknown\n")
			second := e.plane.publish(sc, map[string]string{"a.md": "A2\n", "b.md": "b2\n"})
			e.someLooks(3)
			e.holds(dir+"/a.md", "unknown\n")
			e.holds(dir+"/b.md", "b2\n")
			report := e.last(sc)
			if report.AppliedRevisionID != second.ID || report.Failed {
				t.Fatalf("the report: %+v", report)
			}
			if report.Drift != 1 {
				t.Fatalf("the report counts %d files of the revision that differ here; a.md does", report.Drift)
			}
			c, reported := listed(report.Conflicts, "a.md")
			if own := kind == "user"; reported != own || (own && (c.Mine != sha256Hex([]byte("unknown\n")) || c.Theirs != sha256Hex([]byte("A2\n")))) {
				t.Fatalf("the report lists %+v", report.Conflicts)
			}
			shown, ok := listed(e.statusOf(sc).Conflicts, "a.md")
			if !ok || shown.Mine != sha256Hex([]byte("unknown\n")) || shown.Theirs != sha256Hex([]byte("A2\n")) {
				t.Fatalf("the status: %+v", e.statusOf(sc))
			}
		})
	}
}
