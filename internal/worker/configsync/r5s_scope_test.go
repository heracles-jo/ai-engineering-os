package configsync

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// What the fifth correction of P1-003J decided for `config resolve` and
// the status (Codex R4-H5, R4-M1; Claude R4-M1, R4-M2): the scope of a
// path is named or follows from the records, one scope is opened, and the
// status says which scope a path waits in. (These use what that
// correction added; the reproductions of the findings are in
// r5s_resolve_test.go and r5s_uncertain_test.go.)

// r5ResolveIn is r5Resolve with the scope named.
func r5ResolveIn(t *testing.T, e *env, scope, name string, mine bool) (string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	start := time.Now()
	done, err := ResolveIn(ctx, e.stateDir, scope, name, mine)
	in := done.Scope
	if took := time.Since(start); took > lockWait/2 {
		t.Errorf("the command took %v with nobody holding the lock (err %v)", took.Round(time.Millisecond), err)
	}
	return in, err
}

// A path that waits in both scopes is resolved in the one that is named,
// and the other is left as it is: its mark, and its file.
func TestR5S1APathThatWaitsInBothIsResolvedWhereNamed(t *testing.T) {
	t.Parallel()
	e := r5Both(t)
	e.uncertainAt(e.shared, "a.md", "shared here\n")
	e.uncertainAt(e.personal, "a.md", "personal here\n")

	in, err := r5ResolveIn(t, e, ScopeShared, "a.md", false)
	if err != nil || in != ScopeShared {
		t.Fatalf("resolved in %q: %v", in, err)
	}
	e.holds("shared/a.md", "A\n")
	e.holds("personal/a.md", "personal here\n")
	if e.stillWaits(e.shared, "a.md") || !e.stillWaits(e.personal, "a.md") {
		t.Fatalf("after the shared one was resolved: shared waits %v, personal waits %v", e.stillWaits(e.shared, "a.md"), e.stillWaits(e.personal, "a.md"))
	}

	// Now it waits in one scope only, and names it by itself.
	in, err = r5ResolveIn(t, e, "", "a.md", true)
	if err != nil || in != ScopePersonal {
		t.Fatalf("resolved in %q: %v", in, err)
	}
	e.holds("personal/a.md", "personal here\n")
	if e.stillWaits(e.personal, "a.md") {
		t.Fatal("a.md still waits in the personal scope")
	}
}

// With the scope named, what the record of the other says is nothing to
// the command: a record that cannot be read there does not keep the user
// from the scope that is meant, and is no reason to work on it; and a
// command that names the scope whose record cannot be read fails, and
// changes nothing in the other.
func TestR5S1ANamedScopeIsTheOnlyOneWorkedOn(t *testing.T) {
	t.Parallel()
	for _, broken := range []string{ScopeShared, ScopePersonal} {
		t.Run("the "+broken+" record cannot be read", func(t *testing.T) {
			t.Parallel()
			e := r5Both(t)
			bad, good := e.shared, e.personal
			if broken == ScopePersonal {
				bad, good = e.personal, e.shared
			}
			other := kindDirs[good.Kind]
			e.uncertainAt(good, "a.md", "waits here\n")
			e.write(broken+"/a.md", "edited\n")
			if err := os.WriteFile(filepath.Join(e.stateDir, ledgerDir, bad.ID, ledgerFile), []byte("{"), 0o600); err != nil {
				t.Fatal(err)
			}
			if in, err := r5ResolveIn(t, e, broken, "a.md", false); err == nil {
				t.Fatalf("the %s record cannot be read, and the command resolved in %q", broken, in)
			}
			e.holds(other+"/a.md", "waits here\n")
			e.holds(broken+"/a.md", "edited\n")
			if !e.stillWaits(good, "a.md") {
				t.Fatalf("the mark of the %s scope was ended by a command that named the other", other)
			}
			in, err := r5ResolveIn(t, e, other, "a.md", false)
			if err != nil || in != other {
				t.Fatalf("resolved in %q: %v", in, err)
			}
			e.holds(other+"/a.md", "A\n")
			e.holds(broken+"/a.md", "edited\n")
		})
	}
}

// A path that waits in the shared scope only names it; and when the
// shared scope cannot be opened, that is the answer: the personal file at
// the same path, which conflicts with nothing, is not taken back instead
// (Codex R4-H5).
func TestR5S1AnErrorInTheScopeMeantIsTheAnswer(t *testing.T) {
	t.Parallel()
	e := r5Both(t)
	e.uncertainAt(e.shared, "a.md", "unknown\n")
	e.write("personal/a.md", "precious\n")
	// The shared directory is no directory now.
	if err := os.RemoveAll(e.path("shared")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(e.path("shared"), []byte("in the way\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, scope := range []string{"", ScopeShared} {
		if in, err := r5ResolveIn(t, e, scope, "a.md", false); err == nil {
			t.Fatalf("scope %q: the shared directory cannot be opened, and the command resolved in %q", scope, in)
		}
		e.holds("personal/a.md", "precious\n")
		if !e.stillWaits(e.shared, "a.md") {
			t.Fatalf("scope %q: the mark was ended though nothing was done", scope)
		}
	}
}

// The shared scope is only received: the command resolves there what
// waits for the user, and nothing else. A file changed there that is not
// uncertain is left as it is, either way.
func TestR5S1TheSharedScopeResolvesOnlyWhatWaits(t *testing.T) {
	t.Parallel()
	e := r5Both(t)
	e.write("shared/b.md", "edited in shared\n")
	for _, mine := range []bool{true, false} {
		if in, err := r5ResolveIn(t, e, ScopeShared, "b.md", mine); err == nil {
			t.Fatalf("mine=%v: resolved in %q a path that does not wait there", mine, in)
		}
		e.holds("shared/b.md", "edited in shared\n")
	}
	if _, err := r5ResolveIn(t, e, "organization", "b.md", false); err == nil {
		t.Fatal("a scope that is none was taken")
	}
}

// A Worker that follows no shared scope has nothing to resolve there, and
// says so; it does not take the path for one of the owner's own scope.
func TestR5S1NoSharedScopeIsSaid(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
	e.looks(2)
	e.write("personal/a.md", "precious\n")
	if _, err := r5ResolveIn(t, e, ScopeShared, "a.md", false); !errors.Is(err, ErrNoSharedScope) {
		t.Fatalf("got %v", err)
	}
	e.holds("personal/a.md", "precious\n")
}

// The status says, for each path that waits for the user, which scope it
// waits in and that it is no conflict of two changes; and whether what
// stands there is a file.
func TestR5S3TheStatusNamesTheScopeOfWhatWaits(t *testing.T) {
	t.Parallel()
	e := r5Both(t)
	e.uncertainAt(e.shared, "a.md", "shared here\n")
	e.uncertainAt(e.personal, "a.md", "personal here\n")
	e.uncertainAt(e.personal, "b.md", "x\n")
	e.remove("personal/b.md")
	if err := os.Mkdir(e.path("personal/b.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	e.someLooks(2)
	for _, sc := range []*Scope{e.shared, e.personal} {
		st := e.statusOf(sc)
		if st.Name != kindDirs[sc.Kind] {
			t.Fatalf("the status of the %s scope is named %q", sc.Kind, st.Name)
		}
		c, shown := listed(st.Conflicts, "a.md")
		if !shown || len(st.Uncertain) == 0 || st.Uncertain[0] != (UncertainPath{Path: "a.md"}) {
			t.Fatalf("%s: a.md is not shown as a path that waits: %+v", st.Name, st)
		}
		if want := sha256Hex([]byte(st.Name + " here\n")); c.Mine != want || c.Theirs != sha256Hex([]byte("A\n")) {
			t.Fatalf("%s: the status says a.md holds %q against %q", st.Name, c.Mine, c.Theirs)
		}
	}
	st := e.statusOf(e.personal)
	if len(st.Uncertain) != 2 || st.Uncertain[1] != (UncertainPath{Path: "b.md", NoFile: true}) {
		t.Fatalf("b.md, where a directory stands, is not shown so: %+v", st.Uncertain)
	}
	if c, _ := listed(st.Conflicts, "b.md"); c.Mine != "" {
		t.Fatalf("the status names a content for what is no file: %q", c.Mine)
	}
	// The report names what its contract can say: a.md, whose content is
	// another than the revision's. b.md is in the status only.
	report := e.last(e.personal)
	if _, reported := listed(report.Conflicts, "a.md"); !reported || len(report.Conflicts) != 1 {
		t.Fatalf("the report lists %+v", report.Conflicts)
	}
	if len(e.plane.refusedReports) != 0 {
		t.Fatalf("a report the Control Plane does not take was sent: %+v", e.plane.refusedReports)
	}
}
