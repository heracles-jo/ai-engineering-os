//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The sequences the first reviewer's report of round 19 gives, one test for each
// (R15-H5 (b), R18-H2, R19-H1, R19-M1). What each showed at 6fc05c8 and at 71e516c is
// in context/evidence/P1-003J. The tests that go through the combinations are in the
// other files of r26.

const h19 = "H\n" // what the applied revision has at the path of a mark

// R15-H5 (b): a file of the cancelled revision is left at its own path, since nobody
// can tell whose it is, and the user gives it another name afterwards.
func TestR26ReportAFileLeftAtItsPathGoesNowhere(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ before, after func(at string) error }{
		"its time of making was set": {
			func(at string) error { return os.Chtimes(at, time.Unix(0, 0), time.Unix(0, 0)) },
			func(string) error { return nil }},
		"it could not be read": {
			func(at string) error { return os.Chmod(at, 0o200) },
			func(at string) error { return os.Chmod(at, 0o644) }},
	} {
		for _, p := range []string{"n.md", "q.md"} { // added by the revision, changed by it
			t.Run(name+", "+p, func(t *testing.T) {
				t.Parallel()
				if os.Geteuid() == 0 && strings.Contains(name, "read") {
					t.Skip("root reads every file")
				}
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				base := map[string]string{"z.md": "z\n", "q.md": "Q\n"}
				e.plane.publish(e.personal, base)
				e.looks(2)
				e.plane.publish(e.personal, with(base, p, "taken back\n"))
				if !e.crashAt("record", "") {
					t.Fatal("not stopped")
				}
				at := e.path("personal/" + p)
				if err := c.before(at); err != nil {
					t.Fatal(err)
				}
				e.plane.publish(e.personal, base)
				e.restart()
				e.someLooks(3)
				if !e.ledger(e.personal).marks(p) {
					if strings.Contains(name, "time") {
						t.Skipf("%s was taken back: the file system lets nobody set the time of making", p)
					}
					t.Fatalf("%s is not marked", p)
				}
				e.does(renamed(p, "a.md"), func(e *env) error { return c.after(e.path("personal/a.md")) })
				e.someLooks(6)
				if got := e.sentWith("taken back"); got != nil {
					t.Errorf("published at %v; marked %v, held %v", got, e.unsure(e.personal), e.heldNow())
				}
				e.nothingPublished()
			})
		}
	}
}

// R18-H2, sequence A: a command of two files fails, or is stopped, at the second. The
// user is told that nothing is added, and gives the first another name.
func TestR26ReportAReleaseThatFailsAtTheSecondFile(t *testing.T) {
	t.Parallel()
	for _, all := range []bool{false, true} {
		for _, how := range []string{"fails", "is stopped"} {
			t.Run(fmt.Sprintf("--all %v, it %s", all, how), func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				base := map[string]string{"z.md": "z\n"}
				e.plane.publish(e.personal, base)
				e.looks(2)
				e.plane.publish(e.personal, with(base, "n1.md", "taken back 1\n", "n2.md", "taken back 2\n"))
				if !e.crashAt("record", "") {
					t.Fatal("not stopped")
				}
				e.does(renamed("n1.md", "m1.md"), renamed("n2.md", "m2.md"))
				e.plane.publish(e.personal, base)
				e.restart()
				e.looks(2)
				names := []string{"m1.md", "m2.md"}
				if all {
					names = nil
				}
				hit, err := e.commanded(func(step, p string) error {
					if step != "rename" || p != "m2.md" {
						return nil
					}
					if how == "is stopped" {
						panic(crash{})
					}
					return errors.New("the disk said no")
				}, func(d *desk) error { _, err := d.add(names, all); return err })
				if !hit || err == nil {
					t.Fatalf("the step is reached %v, the command says %v", hit, err)
				}
				e.does(renamed("m1.md", "moved.md"))
				e.restart()
				e.someLooks(6)
				if got := e.sentWith("taken back"); got != nil {
					t.Errorf("the command said %q; published at %v", err, got)
				}
			})
		}
	}
}

// commanded runs do at a desk with the fault, and says whether that was hit, and what
// the command says; a stop (crash) is an error too.
func (e *env) commanded(fault func(step, p string) error, do func(d *desk) error) (hit bool, err error) {
	e.t.Helper()
	d, err := openDesk(context.Background(), e.stateDir)
	if err != nil {
		e.t.Fatal(err)
	}
	defer d.close()
	d.t.fault = func(step, p string) error {
		was := hit
		hit = true // also where it stops the command
		err := fault(step, p)
		hit = was || err != nil
		return err
	}
	defer func() {
		if r := recover(); r != nil {
			if _, ours := r.(crash); !ours {
				panic(r)
			}
			err = errors.New("stopped")
		}
	}()
	err = do(d)
	return hit, err
}

// R18-H2, sequence B: the file is one of its own, and the record cannot be written: a
// directory stands at its name from the moment of the exchange.
func TestR26ReportAReleaseWhoseRecordFails(t *testing.T) {
	t.Parallel()
	for _, waits := range []string{"a.md", "z.md", "z.md in conflict"} { // held: add; of the revision, marked: --mine
		t.Run(waits, func(t *testing.T) {
			t.Parallel()
			at, _, conflicting := strings.Cut(waits, " ")
			e := takenBack(t, false, renamed("n.md", at))
			e.someLooks(3)
			if conflicting {
				l := e.ledger(e.personal)
				l.Conflicts, l.Uncertain = l.Uncertain, nil
				if err := l.forged(e.recordsOf(e.personal)); err != nil {
					t.Fatal(err)
				}
				e.restart()
				e.someLooks(1)
			}
			record, away := filepath.Join(e.recordsOf(e.personal), ledgerFile), e.path("the record")
			done := false
			_, err := e.commanded(func(step, p string) error {
				if step == "after" && p == at && !done {
					done = true
					return errors.Join(os.Rename(record, away), os.MkdirAll(record+"/x", 0o755))
				}
				return nil
			}, func(d *desk) error {
				if at == "a.md" {
					_, err := d.add([]string{at}, false)
					return err
				}
				_, err := d.resolve(context.Background(), at, true, conflicting, !conflicting)
				return err
			})
			if !done || err == nil {
				t.Fatalf("the exchange is reached %v, the command says %v", done, err)
			}
			if err := errors.Join(os.RemoveAll(record), os.Rename(away, record)); err != nil {
				t.Fatal(err)
			}
			e.does(renamed(at, "b.md"))
			e.restart()
			e.someLooks(6)
			if got := e.sentWith("taken back"); got != nil {
				t.Errorf("the command said %q; published at %v", err, got)
			}
		})
	}
}

// aMark is the mark an application leaves at the path p of the revision l follows.
func aMark(l *ledger, p string) {
	l.Uncertain = map[string]conflict{p: {Base: l.Files[p], Mine: unsafe, Theirs: sha256Hex([]byte("what was put\n"))}}
}

// withWord is a scope with z.md, q.md and base, after two looks; then word says in
// the record what waits, as an application or a look leaves it, and no Worker runs.
func withWord(t *testing.T, base map[string]string, word func(l *ledger)) *env {
	t.Helper()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, with(base, "z.md", "z\n", "q.md", "Q\n"))
	e.looks(2)
	l := e.ledger(e.personal)
	word(&l)
	if err := l.forged(e.recordsOf(e.personal)); err != nil {
		t.Fatal(err)
	}
	e.restart()
	return e
}

// caseCounts skips a test of two names that differ by case where they are one.
func caseCounts(t *testing.T) {
	t.Helper()
	if insensitive(t) {
		t.Skip("the file system takes the two names for one")
	}
}

func flat(p string) string { return strings.ReplaceAll(p, "/", "|") }

// R19-H1, sequence A: a hard link to what waits below an uncertain directory, or
// under another case of an uncertain name.
func TestR26ReportALinkToWhatWaitsBelowAMark(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ marked, secret string }{{"d", "d/secret.md"}, {"d", "d/e/secret.md"}, {"d", "D/secret.md"}, {"u.md", "U.md"}} {
		for _, at := range []string{"out.md", "z.md"} {
			t.Run(c.marked+", "+flat(c.secret)+", "+at, func(t *testing.T) {
				t.Parallel()
				if strings.ToLower(c.secret) != c.secret {
					caseCounts(t)
				}
				e := withWord(t, map[string]string{c.marked: "a file\n"}, func(l *ledger) { aMark(l, c.marked) })
				e.remove("personal/" + c.marked)
				e.write("personal/"+c.secret, "secret\n")
				e.looks(2)
				if at == "z.md" {
					e.remove("personal/z.md")
				}
				e.does(linked(c.secret, at))
				e.someLooks(6)
				if got := e.sentWith("secret"); got != nil {
					t.Errorf("published at %v; marked %v, held %v", got, e.unsure(e.personal), e.heldNow())
				}
			})
		}
	}
}

// R19-H1, sequence B: a hard link, made before the first look, to a file in a
// directory that cannot be listed. As the report has it, and with another name given
// to the link: the first look holds both.
func TestR26ReportALinkIntoADirectoryNobodyMayList(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root reads every directory")
	}
	for _, next := range []string{"", "out2.md"} {
		t.Run("another name "+next, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.write("personal/h/secret.md", "secret\n")
			e.does(linked("h/secret.md", "out.md"))
			at := e.path("personal/h")
			if err := os.Chmod(at, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(at, 0o755) })
			e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
			e.looks(2)
			t.Logf("held at first %v", e.heldNow())
			if next != "" {
				e.does(renamed("out.md", next))
			}
			e.someLooks(6)
			if got := e.sentWith("secret"); got != nil {
				t.Errorf("published at %v; not sent %v", got, e.unsynced())
			}
		})
	}
}

// R19-H1, sequence C: a link stands where the way to a held name went.
func TestR26ReportALinkOnTheWayToWhatWaits(t *testing.T) {
	t.Parallel()
	for _, to := range []string{"b", "../outside"} {
		for _, word := range []string{"held", "in conflict", "uncertain"} {
			t.Run(flat(to)+", "+word, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				base := map[string]string{"z.md": "z\n"}
				if word != "held" {
					base["a/h.md"] = "before\n"
				} else {
					e.write("personal/a/h.md", "secret\n")
				}
				e.plane.publish(e.personal, base)
				e.looks(2)
				if word != "held" {
					e.write("personal/a/h.md", "secret\n")
					l := e.ledger(e.personal)
					if word == "uncertain" {
						aMark(&l, "a/h.md")
					} else {
						l.Conflicts = map[string]conflict{"a/h.md": {Base: l.Files["a/h.md"], Mine: sha256Hex([]byte("secret\n")), Theirs: sha256Hex([]byte("theirs\n"))}}
					}
					if err := l.forged(e.recordsOf(e.personal)); err != nil {
						t.Fatal(err)
					}
				}
				e.does(renamed("a", to), linked(to+"/h.md", "pub.md"),
					func(e *env) error { return os.Symlink(to, e.path("personal/a")) })
				e.someLooks(6)
				for _, p := range e.sentWith("secret") {
					if p == "pub.md" {
						t.Errorf("published at pub.md; marked %v, held %v, not sent %v", e.unsure(e.personal), e.heldNow(), e.unsynced())
					}
				}
			})
		}
	}
}

// R19-H1, sequence D: a file of the revision moved to where something waits by the
// name above it, or by another case of its name.
func TestR26ReportAMoveToWhatWaitsBelowAMark(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ marked, to string }{{"d", "d/q.md"}, {"u.md", "U.md"}} {
		t.Run(flat(c.to), func(t *testing.T) {
			t.Parallel()
			if c.marked == "u.md" {
				caseCounts(t)
			}
			e := withWord(t, map[string]string{c.marked: "a file\n"}, func(l *ledger) { aMark(l, c.marked) })
			e.remove("personal/" + c.marked)
			if c.marked == "d" {
				e.write("personal/d/i.md", "i\n")
			}
			e.looks(2)
			e.does(renamed("q.md", c.to))
			e.someLooks(6)
			if n := len(e.plane.published); n != 0 {
				t.Errorf("%d revisions, the last without q.md: %q", n, e.sentOf())
			}
			if !e.ledger(e.personal).marks("q.md") {
				t.Errorf("q.md waits for nobody: %v", e.unsynced())
			}
		})
	}
}

// R19-H1, the last of sequence D: in the first look after a start the content tells
// where a file went. One that does not go out (it waits below a mark, is in conflict or
// refused, or nobody can tell whether it waits) says nothing of that, and no more does
// a file of the revision that has it by a change. And where a new file does go out with it, of
// whatever name, it was made since, so it is not the one that went (owner decision 44; one that was
// renamed is: TestR24WhatIsKnownOfAFileThatIsGone): the others get it, and the removal waits.
func TestR26ReportWhatWaitsBelowAMarkHidesNoMove(t *testing.T) {
	t.Parallel()
	for _, copied := range []string{"", "below the mark", "in conflict", "not to be told", "refused", "over z.md", "at copy.md", "at zz.md"} {
		t.Run("a copy "+copied, func(t *testing.T) {
			t.Parallel()
			e := withWord(t, map[string]string{"d": "a file\n"}, func(l *ledger) { aMark(l, "d") })
			e.remove("personal/d")
			e.write("personal/d/i.md", "i\n")
			l := e.ledger(e.personal)
			l.Held = map[string]bool{"h": true}
			switch copied {
			case "below the mark":
				e.write("personal/d/copy.md", "Q\n")
			case "in conflict":
				e.write("personal/copy.md", "Q\n")
				l.Conflicts = map[string]conflict{"copy.md": {Base: sha256Hex([]byte("was\n")), Mine: sha256Hex([]byte("Q\n"))}}
			case "not to be told":
				e.write("personal/copy.md", "Q\n")
				e.does(linked("copy.md", "copy2.md"), func(e *env) error { return os.Symlink("d", e.path("personal/way")) })
				l.Held["way/x"] = true
			case "refused":
				e.write("personal/copy.md", "Q\n")
				l.RefusedFiles = map[string]refusedFile{"copy.md": {SHA256: sha256Hex([]byte("Q\n")), Rule: "content.secret"}}
			}
			if err := l.forged(e.recordsOf(e.personal)); err != nil {
				t.Fatal(err)
			}
			e.write("personal/h", "held\n")
			e.looks(2)
			// What was held is a directory by then, and what is found in it is held
			// since that look. (The row "into a directory at a held name" of r21.)
			e.remove("personal/h")
			e.write("personal/h/i.md", "i\n")
			e.does(renamed("q.md", "h/q.md"))
			_, at, _ := strings.Cut(copied, " ")
			late := strings.HasSuffix(at, ".md") // what goes out itself
			if late {
				e.write("personal/"+at, "Q\n")
			}
			e.restart()
			e.someLooks(6)
			if got, sent := e.sentOf()["q.md"]; late != sent || late && copied != "over z.md" && e.sentOf()[at] != "Q\n" {
				t.Errorf("%d revisions, the last %q (q.md %q)", len(e.plane.published), e.sentOf(), got)
			}
			if !e.ledger(e.personal).marks("q.md") {
				t.Errorf("q.md does not wait for its user, not sent %v", e.unsynced())
			}
		})
	}
}

// markedAndFailed marks the path p, which holds mine, as an application does that is
// stopped there, and then as a 'config resolve --theirs' does that fails: the user's
// word is still to come. (At 6fc05c8 the second made the two sides of the mark one,
// as they are in a look's own: R19-M1.)
func (l *ledger) markedAndFailed(p, mine, self string) {
	l.mark(map[string]conflict{p: {Base: l.Files[p], Mine: mine, Theirs: sha256Hex([]byte("what was put\n"))}}, self)
	l.mark(map[string]conflict{p: {Base: mine, Mine: mine, Theirs: l.Files[p]}}, self)
}

// markedAt28 is a scope in which z.md is marked by owner decision 28: another file was
// there than the one the Worker had put, for the revision that has H2.
func markedAt28(t *testing.T) *env {
	t.Helper()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	base := map[string]string{"z.md": h19, "k.md": "K\n"}
	e.plane.publish(e.personal, base)
	e.looks(2)
	done := false
	e.syncer.fault = func(step, p string) error {
		if step == "after" && p == "z.md" && !done {
			done = true
			saveByRename(t, e.path("personal/z.md"), "M\n")
		}
		return nil
	}
	e.plane.publish(e.personal, with(base, "z.md", "H2\n"))
	_ = e.once()
	e.syncer.fault = nil
	e.plane.publish(e.personal, base)
	e.looks(2)
	if c := e.ledger(e.personal).Uncertain["z.md"]; !done || c.Base != sha256Hex([]byte(h19)) || c.Theirs != sha256Hex([]byte("H2\n")) {
		t.Fatalf("z.md is not marked by an application: %+v", e.ledger(e.personal).Uncertain)
	}
	return e
}

// R19-M1: a command that fails at a marked path leaves the mark what it was, and the
// path waits for its user whatever it holds (owner decision 28).
func TestR26ReportAFailedCommandLeavesTheMark(t *testing.T) {
	t.Parallel()
	for _, mine := range []bool{false, true} {
		for _, how := range []string{"saved meanwhile", "stopped, then saved"} {
			t.Run(fmt.Sprintf("--mine %v, %s", mine, how), func(t *testing.T) {
				t.Parallel()
				e := markedAt28(t)
				if mine {
					// It holds what the revision has, and is another name of what waits.
					e.write("personal/"+asideDir+"/1-0/kept.md", h19)
					e.remove("personal/z.md")
					e.does(linked(asideDir+"/1-0/kept.md", "z.md"))
				}
				e.looks(2)
				if !e.ledger(e.personal).marks("z.md") {
					t.Fatal("the mark ended before")
				}
				hit := false
				_, err := e.commanded(func(step, p string) error {
					if step != "after" || p != "z.md" || hit {
						return nil
					}
					hit = true
					if how != "saved meanwhile" {
						panic(crash{})
					}
					saveByRename(t, e.path("personal/z.md"), "S\n")
					return nil
				}, func(d *desk) error {
					_, err := d.resolve(context.Background(), "z.md", mine, false, true)
					return err
				})
				if !hit || err == nil {
					t.Fatalf("the exchange is reached %v, the command says %v", hit, err)
				}
				if how != "saved meanwhile" {
					saveByRename(t, e.path("personal/z.md"), "S\n")
				}
				e.restart()
				e.someLooks(2)
				if !e.ledger(e.personal).marks("z.md") {
					t.Fatalf("the mark ended in the command that failed (%v)", err)
				}
				// The user puts back what the revision has, and edits it later.
				saveByRename(t, e.path("personal/z.md"), h19)
				e.someLooks(4)
				if !e.ledger(e.personal).marks("z.md") {
					t.Error("the mark ended without a word of the user")
				}
				e.write("personal/z.md", "later\n")
				e.someLooks(5)
				if got := e.sentWith("later"); got != nil {
					t.Errorf("published at %v", got)
				}
			})
		}
	}
}
