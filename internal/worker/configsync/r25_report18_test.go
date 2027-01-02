//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The histories that the two reports of round 18 reproduced, one test for each. All
// fourteen fail at a532461 (context/evidence/P1-003J). The tests that go through the
// combinations of each rule are in the other files of r25.

const seven = "one\ntwo\nthree\nfour\nfive\nsix\nseven\n"

func (e *env) sentWith(text string) (at []string) {
	for i := range e.plane.published {
		for p, c := range e.plane.sentFiles(e.t, i) {
			if strings.Contains(c, text) {
				at = append(at, p)
			}
		}
	}
	return at
}

// R15-H5 (a), first: held a.md (taken back) over agreed z.md, with a peer's edit.
func TestR18MergeOfWhatWasTakenBack(t *testing.T) {
	t.Parallel()
	for _, start := range []bool{false, true} {
		e := newEnv(t)
		e.plane.scopes = []*Scope{e.personal}
		base := map[string]string{"z.md": seven, "k.md": "K\n"}
		e.plane.publish(e.personal, base)
		e.looks(2)
		e.plane.publish(e.personal, with(base, "n.md", "WITHDRAWN\n"+seven))
		if !e.crashAt("record", "") {
			t.Fatal("not stopped")
		}
		e.does(renamed("n.md", "a.md"))
		e.plane.publish(e.personal, base)
		e.restart()
		e.looks(3)
		if !e.ledger(e.personal).Held["a.md"] {
			t.Fatal("a.md is not held")
		}
		e.does(renamed("a.md", "z.md"))
		e.plane.publish(e.personal, with(base, "z.md", seven+"PEER\n"))
		if start {
			e.restart()
		}
		e.someLooks(6)
		if got := e.sentWith("WITHDRAWN"); got != nil {
			t.Errorf("start %v: published at %v", start, got)
		}
		l := e.ledger(e.personal)
		if _, c := l.Conflicts["z.md"]; !c && !l.marks("z.md") {
			t.Errorf("start %v: z.md waits for nobody", start)
		}
		// Each way out ends it.
		if err := Resolve(context.Background(), e.stateDir, "z.md", !start); err != nil {
			t.Fatal(err)
		}
		e.someLooks(4)
		if start {
			e.holds("personal/z.md", seven+"PEER\n")
			if got := e.sentWith("WITHDRAWN"); got != nil {
				t.Errorf("--theirs published at %v", got)
			}
		} else if got := e.sentOf()["z.md"]; got != "WITHDRAWN\n"+seven {
			t.Errorf("--mine published %q", got)
		}
	}
}

// R15-H5 (a), second: agreed at a.md, edited in place, a peer's edit before a look.
func TestR18MergeOfAnAgreedAlias(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	base := map[string]string{"z.md": "z\n"}
	e.plane.publish(e.personal, base)
	e.looks(2)
	e.plane.publish(e.personal, with(base, "n.md", seven))
	if !e.crashAt("record", "") {
		t.Fatal("not stopped")
	}
	e.does(renamed("n.md", "a.md"))
	e.plane.publish(e.personal, base)
	e.restart()
	e.looks(3)
	e.plane.publish(e.personal, with(base, "a.md", seven))
	e.looks(3)
	e.write("personal/a.md", "EDIT\n"+seven)
	e.plane.publish(e.personal, with(base, "a.md", seven+"PEER\n"))
	e.someLooks(6)
	if got := e.sentWith("EDIT"); got != nil {
		t.Errorf("published at %v", got)
	}
}

// R15-H5 (b), first: the modification time set to 1970 before the recovery.
func TestR18TheTimeOfMakingWasSet(t *testing.T) {
	t.Parallel()
	e := takenBack(t, false, func(e *env) error {
		return errors.Join(renamed("n.md", "a.md")(e), os.Chtimes(e.path("personal/a.md"), time.Unix(0, 0), time.Unix(0, 0)))
	})
	e.someLooks(6)
	if got := e.sentWith("taken back"); got != nil {
		t.Errorf("published at %v; held %v", got, e.heldNow())
	}
}

// R15-H5 (b), second: a query that fails is no answer.
func TestR18AQueryThatFails(t *testing.T) {
	t.Parallel()
	for _, no := range []error{syscall.EACCES, syscall.EIO} {
		e := takenBack(t, false, renamed("n.md", "a.md"))
		e.someLooks(3)
		root, err := os.OpenRoot(e.path("personal"))
		if err != nil {
			t.Fatal(err)
		}
		o, err := tree{root: root}.entry("a.md")
		root.Close()
		if err != nil {
			t.Fatal(err)
		}
		bornOther.Store(e.path("personal"), func(born string) (string, error) {
			if born == o.Born {
				return "", no
			}
			return born, nil
		})
		e.does(renamed("a.md", "b.md"))
		e.someLooks(4)
		bornOther.Delete(e.path("personal"))
		if got := e.sentWith("taken back"); got != nil {
			t.Errorf("%v: published at %v", no, got)
		}
	}
}

// R18-H1: an agreed path becomes another name of a held file.
func TestR18AnAgreedPathIsAnotherNameOfAHeldFile(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.write("personal/h.md", "private\n")
	e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
	e.looks(3)
	e.does(linked("h.md", "z.md"))
	e.someLooks(5)
	if got := e.sentWith("private"); got != nil {
		t.Errorf("published at %v", got)
	}
	if err := Resolve(context.Background(), e.stateDir, "z.md", true); err != nil {
		t.Fatal(err)
	}
	e.someLooks(4)
	if got := e.sentOf(); got["z.md"] != "private\n" || got["h.md"] != "" || !e.ledger(e.personal).Held["h.md"] {
		t.Errorf("--mine: published %q, held %v", got, e.heldNow())
	}
}

// R18-H2: a command that fails has changed nothing, whatever is done after it.
func TestR18AFailedCommandReleasesNothing(t *testing.T) {
	t.Parallel()
	for _, fails := range []string{"withdrawn", "record", "scope"} {
		for _, saved := range []string{"taken back\n", "changed\n"} {
			for _, at := range []string{"a.md", "z.md"} {
				t.Run(fails+", "+strings.TrimSpace(saved)+", "+at, func(t *testing.T) {
					t.Parallel()
					e := takenBack(t, false, renamed("n.md", at))
					e.someLooks(3)
					dir := map[string]string{"withdrawn": e.path("personal/" + withdrawnDir), "record": e.recordsOf(e.personal), "scope": e.path("personal")}[fails]
					if err := os.Chmod(dir, 0o500); err != nil {
						t.Fatal(err)
					}
					t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
					var err error
					if at == "a.md" {
						_, err = Add(context.Background(), e.stateDir, []string{at}, false)
					} else {
						err = Resolve(context.Background(), e.stateDir, at, true)
					}
					if (err != nil) != (fails != "withdrawn") {
						// It asks nothing of the kept directory any more, and does it. (One
						// that fails later: TestR25ACommandThatFailsChangesNoHold.)
						t.Errorf("the command says %v", err)
					}
					_ = os.Chmod(dir, 0o700)
					saveByRename(t, e.path("personal/"+at), saved)
					e.someLooks(4)
					got := e.sentOf()[at]
					if err != nil && got == saved || err == nil && got != saved {
						t.Errorf("the command: %v; published %q", err, got)
					}
				})
			}
		}
	}
}

// R18-H3: what is said of one path is said of no other.
func TestR18OnePathIsReleasedAlone(t *testing.T) {
	t.Parallel()
	e := takenBack(t, false, renamed("n.md", "a.md"))
	e.someLooks(3)
	e.does(linked("a.md", "z.md"))
	e.someLooks(2)
	if err := Resolve(context.Background(), e.stateDir, "z.md", true); err != nil {
		t.Fatal(err)
	}
	e.does(renamed("a.md", "b.md"))
	e.someLooks(5)
	if got := e.sentOf(); got["z.md"] != "taken back\n" || got["b.md"] != "" {
		t.Errorf("published %q", got)
	}
}

// M18-1: under the name of another file of the same revision.
func TestR18UnderTheNameOfAnotherOfTheRevision(t *testing.T) {
	t.Parallel()
	for _, names := range [][2]string{{"a.md", "b.md"}, {"n1.md", "n2.md"}, {"n1.md", "a.md"}} {
		for _, how := range []string{"swapped", "moved onto"} {
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			base := map[string]string{"a.md": "A\n", "b.md": "B\n", "z.md": "z\n"}
			e.plane.publish(e.personal, base)
			e.looks(2)
			e.plane.publish(e.personal, with(base, names[0], "CANCELLED 1\n", names[1], "CANCELLED 2\n"))
			if !e.crashAt("record", "") {
				t.Fatal("not stopped")
			}
			if how == "swapped" {
				e.does(renamed(names[0], "../tmp"), renamed(names[1], names[0]), renamed("../tmp", names[1]))
			} else {
				e.does(renamed(names[0], names[1]))
			}
			e.plane.publish(e.personal, base)
			e.restart()
			e.someLooks(5)
			if got := e.sentWith("CANCELLED"); got != nil {
				t.Errorf("%v %s: published at %v", names, how, got)
			}
		}
	}
}

// R17-H4: the removal of a file that was seen at a held name.
func TestR18ARemovalWaitsForEveryNameItWasSeenAt(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"live", "a start after the link", "a start before the end"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.write("personal/h.md", "held\n")
			e.plane.publish(e.personal, map[string]string{"q.md": "Q\n", "z.md": "z\n"})
			e.looks(3)
			e.does(renamed("q.md", "h.md"))
			e.looks(2)
			e.does(linked("h.md", "m.md"))
			e.looks(2)
			if how == "a start after the link" {
				e.restart()
				e.looks(1)
			}
			if how != "a start before the end" {
				saveByRename(t, e.path("personal/m.md"), "Q2\n")
			}
			e.remove("personal/h.md")
			if how == "a start before the end" {
				e.restart()
			}
			e.looks(5)
			e.nothingPublished()
			if !e.ledger(e.personal).marks("q.md") {
				t.Errorf("q.md is not marked: %v", e.unsynced())
			}
			if _, err := Add(context.Background(), e.stateDir, []string{"m.md"}, false); err != nil {
				t.Fatal(err)
			}
			if err := Resolve(context.Background(), e.stateDir, "q.md", true); err != nil {
				t.Fatal(err)
			}
			e.looks(4)
			if got := e.sentOf(); got["q.md"] != "" || got["m.md"] == "" {
				t.Errorf("published %q", got)
			}
		})
	}
}

// L18-2: the two removals that go out alone.
func TestR18ARemovalWaitsForWhatIsTakenBackAndForWhatIsUncertain(t *testing.T) {
	t.Parallel()
	t.Run("the Worker's version was moved", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t)
		e.plane.scopes = []*Scope{e.personal}
		base := map[string]string{"q.md": "Q\n", "z.md": "z\n"}
		e.plane.publish(e.personal, base)
		e.looks(3)
		e.plane.publish(e.personal, with(base, "q.md", "Q2\n"))
		if !e.crashAt("record", "") {
			t.Fatal("not stopped")
		}
		e.does(renamed("q.md", "new.md"))
		e.plane.publish(e.personal, base)
		e.restart()
		e.looks(5)
		e.nothingPublished()
		gone := "q.md"
		if !e.ledger(e.personal).marks("z.md") {
			e.holds("personal/new.md", "Q2\n")
		} else {
			gone = "k.md"
		}
		if !e.ledger(e.personal).marks(gone) {
			t.Errorf("%s is not marked", gone)
		}
		if err := Resolve(context.Background(), e.stateDir, gone, false); err != nil {
			t.Fatal(err)
		}
		e.looks(3)
		e.nothingPublished()
		e.holds("personal/"+gone, map[string]string{"q.md": "Q\n", "k.md": "K\n"}[gone])
	})
	t.Run("onto an uncertain name", func(t *testing.T) {
		t.Parallel()
		e := takenBack(t, false, renamed("n.md", "z.md"))
		e.looks(3)
		if !e.ledger(e.personal).marks("z.md") {
			t.Fatal("z.md is not marked")
		}
		e.does(renamed("k.md", "z.md"))
		e.looks(5)
		e.nothingPublished()
		gone := "q.md"
		if !e.ledger(e.personal).marks("z.md") {
			e.holds("personal/new.md", "Q2\n")
		} else {
			gone = "k.md"
		}
		if !e.ledger(e.personal).marks(gone) {
			t.Errorf("%s is not marked", gone)
		}
		if err := Resolve(context.Background(), e.stateDir, gone, false); err != nil {
			t.Fatal(err)
		}
		e.looks(3)
		e.nothingPublished()
		e.holds("personal/"+gone, map[string]string{"q.md": "Q\n", "k.md": "K\n"}[gone])
	})
}

// R9-H3: closed in the instant of the exchange, and written, or not to be read.
func TestR18ClosedAtTheExchange(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		to    fs.FileMode
		write bool
	}{"0600, written in place": {0o600, true}, "0200": {0o200, false}, "0600": {0o600, false}, "0200, written": {0o200, true}, "0000": {0, false}} {
		for _, way := range []string{"live", "stopped"} {
			t.Run(name+", "+way, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				e.plane.publish(e.personal, map[string]string{"k.md": "K\n"})
				e.looks(2)
				at, done := e.path("personal/k.md"), false
				if err := os.Chmod(at, 0o644); err != nil {
					t.Fatal(err)
				}
				do := func(step, p string) error {
					if p != "k.md" {
						return nil
					}
					if step == "rename" && !done {
						done = true
						return os.Chmod(at, c.to)
					}
					if step == "after" && done && c.write {
						c.write = false
						f, err := os.OpenFile(at, os.O_WRONLY|os.O_TRUNC, 0)
						if err != nil {
							return err
						}
						_, err = f.WriteString("the user's\n")
						return errors.Join(err, f.Close())
					}
					return nil
				}
				e.plane.publish(e.personal, map[string]string{"k.md": "K2\n"})
				if way == "live" {
					e.syncer.fault = do
					_ = e.once()
				} else {
					e.stopAt(func(step, p string) error {
						err := do(step, p)
						if step == "after" && p == "k.md" {
							panic(crash{})
						}
						return err
					})
				}
				if !done {
					t.Fatal("no exchange")
				}
				e.restart()
				e.someLooks(4)
				info, err := os.Lstat(at)
				if err != nil {
					t.Fatal(err)
				}
				if more := info.Mode().Perm() &^ c.to; more != 0 {
					t.Errorf("k.md is %o, and was closed to %o; %v", info.Mode().Perm(), c.to, e.unsure(e.personal))
				}
			})
		}
	}
}

// R9-H2: a directory that is kept stays whole.
func TestR18AKeptDirectoryStaysWhole(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
	e.looks(2)
	dir := e.path("personal/" + asideDir + "/123-0/project")
	if err := errors.Join(os.MkdirAll(dir, 0o755), os.WriteFile(filepath.Join(dir, "single.md"), []byte("single\n"), 0o644),
		os.WriteFile(filepath.Join(dir, "sibling.md"), []byte("sibling\n"), 0o644), os.Link(filepath.Join(dir, "single.md"), e.path("personal/a.md"))); err != nil {
		t.Fatal(err)
	}
	e.looks(3)
	if _, err := Add(context.Background(), e.stateDir, []string{"a.md"}, false); err != nil {
		t.Fatal(err)
	}
	e.looks(4)
	if a, b := fileHoldsOrNone(dir, "single.md"), fileHoldsOrNone(dir, "sibling.md"); a != "single\n" || b != "sibling\n" {
		t.Errorf("the directory holds %q and %q", a, b)
	}
	if got := e.sentOf()["a.md"]; got != "single\n" {
		t.Errorf("published %q", got)
	}
}

// R17-H5: nothing of the question is at the top of the directory.
func TestR18NoQuestionAtTheTop(t *testing.T) {
	t.Parallel()
	for _, stands := range []string{"a file", "a link", "shut"} {
		e := newEnv(t)
		e.plane.scopes = []*Scope{e.personal}
		e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
		e.write("personal/x.md", "x\n")
		at := e.path("personal/" + tmpDir)
		if err := map[string]func() error{
			"a file": func() error { return os.WriteFile(at, []byte("somebody's\n"), 0o644) },
			"a link": func() error { return os.Symlink(e.outsideDir(), at) },
			"shut":   func() error { return os.Mkdir(at, 0o500) },
		}[stands](); err != nil {
			t.Fatal(err)
		}
		dir, top := e.path("personal"), 0
		probeSteps.Store(dir, func(string) error {
			if got, _ := filepath.Glob(filepath.Join(dir, probePrefix+"*")); len(got) != 0 {
				top++
			}
			return nil
		})
		for range 3 {
			_ = e.once()
		}
		probeSteps.Delete(dir)
		if top != 0 {
			t.Errorf("%s: the question was at the top", stands)
		}
		st := e.asked(e.personal)
		t.Logf("%s: unasked %v; waiting %q; %+v", stands, st.Unasked, st.Waiting, st)
		if err := os.RemoveAll(at); err != nil {
			t.Fatal(err)
		}
		e.someLooks(3)
		e.holds("personal/z.md", "z\n")
	}
}

// R12-M1: a recovery that waits is said, whatever stands at the first name.
func TestR18ARecoveryThatWaitsIsSaid(t *testing.T) {
	t.Parallel()
	for name, do := range map[string]func(e *env) error{
		"one": renamed("n.md", "mine.md"),
		"its own name is used again": func(e *env) error {
			return errors.Join(renamed("n.md", "mine.md")(e), os.WriteFile(e.path("personal/n.md"), []byte("another\n"), 0o644))
		},
		"two": func(e *env) error {
			return errors.Join(renamed("n.md", "mine.md")(e), linked("mine.md", "other.md")(e))
		},
	} {
		e := takenBack(t, false, do)
		e.syncer.fault = func(step, _ string) error {
			if step == "link" {
				return syscall.EPERM
			}
			return nil
		}
		for range 3 {
			_ = e.once()
		}
		e.nothingPublished()
		if st := e.asked(e.personal); !strings.Contains(st.Waiting, e.path("personal/mine.md")) {
			t.Errorf("%s: the journal is left %v, and the status says %q", name, e.journalLeft(e.personal), st.Waiting)
		}
	}
}
