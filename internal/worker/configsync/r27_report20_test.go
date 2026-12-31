//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
)

// The sequences the reports of round 20 give, one test for each (R18-H2, R19-H1, R19-M1,
// R20-M1). What each showed at 37678c0 is in context/evidence/P1-003J. The test that goes
// through the combinations is in r27_pairs_test.go.

// heldAndMarked is a scope in which a.md is held and marked, as a 'config add a.md'
// leaves it that was stopped at the exchange while the file was written by its other name
// (TestR26WhatIsDoneAfterACommandWasStopped), and only-waits.md, a file like any other, is
// held.
func heldAndMarked(t *testing.T) *env {
	t.Helper()
	e := takenBack(t, false, renamed("n.md", "a.md"))
	e.looks(2)
	e.write("personal/only-waits.md", "waits\n")
	l := e.ledger(e.personal)
	l.Held["only-waits.md"] = true
	if err := l.forged(e.recordsOf(e.personal)); err != nil {
		t.Fatal(err)
	}
	hit, _ := e.commanded(func(step, p string) error {
		if step == "after" && p == "a.md" {
			panic(crash{})
		}
		return nil
	}, func(d *desk) error { _, err := d.add([]string{"a.md"}, false); return err })
	e.write("personal/"+withdrawnDir+"/n.md", "MINE taken back\n")
	e.restart()
	e.looks(3)
	if l := e.ledger(e.personal); !hit || !l.Held["a.md"] || !l.marks("a.md") || !l.Held["only-waits.md"] {
		t.Fatalf("stopped %v; held %v, marked %v", hit, e.heldNow(), e.unsure(e.personal))
	}
	return e
}

// R18-H2: a path is held and marked too. A command that lets go of one of the two is stopped
// or fails after the record says so. What it says it did, that is done, and nothing else: a
// command that failed has changed nothing. (Of a --theirs that failed it says less: what
// was at the path is there or kept, and the mark stays.)
func TestR27ReportACommandOfAPathThatWaitsInTwoWays(t *testing.T) {
	t.Parallel()
	for _, what := range []string{"add a.md only-waits.md", "add --all", "resolve --mine a.md", "resolve --theirs a.md"} {
		for _, step := range []string{"", "recorded", "unlink", "record", "after"} {
			for _, stopped := range []bool{false, true} {
				if step == "" && stopped {
					continue
				}
				t.Run(fmt.Sprintf("%s, %q, stopped %v", what, step, stopped), func(t *testing.T) {
					t.Parallel()
					e := heldAndMarked(t)
					before := e.ledger(e.personal)
					hit := false
					var added Added
					_, err := e.commanded(func(s, _ string) error {
						if s != step || hit {
							return nil
						}
						if hit = true; stopped {
							panic(crash{})
						}
						return errors.New("the disk said no")
					}, func(d *desk) (err error) {
						switch mine := strings.Contains(what, "--mine"); {
						case what == "add --all":
							added, err = d.add(nil, true)
						case strings.HasPrefix(what, "add"):
							added, err = d.add([]string{"a.md", "only-waits.md"}, false)
						default:
							_, err = d.resolve(context.Background(), "a.md", mine, false, true)
						}
						return err
					})
					t.Logf("reached %v; it did %+v and says %v", hit, added, err)
					if what == "add --all" && !slices.Equal(added.Paths, []string{"only-waits.md"}) && err != nil && strings.Contains(err.Error(), "resolve --mine a.md") {
						t.Errorf("--all leaves out what it names, and did %+v: %v", added, err)
					}
					e.restart()
					e.looks(5)
					sent, l := e.sentOf(), e.ledger(e.personal)
					other := slices.Contains(added.Paths, "only-waits.md")
					stop := err != nil && err.Error() == "stopped" // it said nothing: all of it or none
					if _, goes := sent["only-waits.md"]; goes != other && !(stop && goes == (sent["a.md"] != "")) {
						t.Errorf("only-waits.md is published %v, and the command says %+v, %v", goes, added, err)
					}
					theirs := strings.Contains(what, "--theirs")
					if strings.HasPrefix(what, "add") && !slices.Contains(added.Paths, "a.md") && !stop || err != nil && !stop {
						if !l.Held["a.md"] && !theirs || !l.marks("a.md") || l.Uncertain["a.md"].Base != before.Uncertain["a.md"].Base || l.Uncertain["a.md"].Theirs != before.Uncertain["a.md"].Theirs {
							t.Errorf("the command says %v; a.md was held and marked %+v, and is held %v, marked %+v", err, before.Uncertain, e.heldNow(), l.Uncertain)
						}
					}
					if stop && !theirs && l.Held["a.md"] != l.marks("a.md") {
						t.Errorf("half of it is done: held %v, marked %v", e.heldNow(), e.unsure(e.personal))
					}
					if e.journalLeft(e.personal) {
						t.Error("the journal is left")
					}
				})
			}
		}
	}
}

// R19-H1, B1 and B2: what waits is there under a name the record does not have, for the
// Worker has not looked since. It could list the directory now, that is held as a whole; the
// file has its name in another case; or a directory above it has. Another name of the file is
// asked about first: by a revision whose lines would be joined with it, by 'config add', by
// 'config resolve --mine'. What waits is no less waiting for that.
func TestR27ReportWhatWaitsHasANameTheRecordDoesNot(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		at, is, word string // where it waits, where it is at the time, and in which way
	}{
		{"h/secret.md", "h/secret.md", "the directory is held"},
		{"h/e/secret.md", "h/e/secret.md", "the directory is held"},
		{"h.md", "H.md", "held"},
		{"h.md", "H.md", "in conflict"},
		{"D/h.md", "d/h.md", "held"},
	} {
		for _, asks := range []string{"a revision", "add", "resolve --mine"} {
			t.Run(flat(c.is)+", "+c.word+", "+asks, func(t *testing.T) {
				t.Parallel()
				shut := c.word == "the directory is held"
				if !shut {
					caseCounts(t)
				} else if os.Geteuid() == 0 {
					t.Skip("root reads every directory")
				}
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				secret := "SECRET\n" + strings.TrimPrefix(linesR25, "1\n")
				e.write("personal/"+c.at, secret)
				at := "z.md"
				if asks == "add" {
					at = "out.md"
					e.does(linked(c.at, at))
				}
				dir := e.path("personal/h")
				if shut {
					if err := os.Chmod(dir, 0); err != nil {
						t.Fatal(err)
					}
					t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
				}
				base := map[string]string{"z.md": linesR25, "k.md": "K\n"}
				e.plane.publish(e.personal, base)
				e.looks(2)
				open := func(mode os.FileMode) {
					if !shut {
						return
					}
					if err := os.Chmod(dir, mode); err != nil {
						t.Fatal(err)
					}
				}
				l := e.ledger(e.personal)
				if c.word == "in conflict" {
					delete(l.Held, c.at)
					l.Conflicts = map[string]conflict{c.at: {Base: sha256Hex([]byte("was\n")), Mine: sha256Hex([]byte(secret))}}
				}
				if asks == "resolve --mine" {
					aMark(&l, at)
				}
				if err := l.forged(e.recordsOf(e.personal)); err != nil {
					t.Fatal(err)
				}
				open(0o755)
				if asks != "add" {
					e.remove("personal/" + at)
					e.does(linked(c.at, at))
				}
				if asks == "resolve --mine" { // it says what the path holds
					open(0)
					e.restart()
					e.looks(1)
					open(0o755)
				}
				if c.is != c.at {
					from, to := c.at, c.is
					if strings.Contains(c.at, "/") {
						from, to = strings.TrimSuffix(from, "/h.md"), strings.TrimSuffix(to, "/h.md")
					}
					e.does(renamed(from, to))
				}
				var err error
				switch asks {
				case "a revision":
					e.plane.publish(e.personal, with(base, "z.md", strings.TrimSuffix(linesR25, "7\n")+"SEVEN\n"))
				case "add":
					_, err = e.commanded(func(string, string) error { return nil }, func(d *desk) error { _, err := d.add([]string{at}, false); return err })
				default:
					_, err = e.commanded(func(string, string) error { return nil }, func(d *desk) error {
						_, err := d.resolve(context.Background(), at, true, false, true)
						return err
					})
				}
				if err != nil {
					t.Fatal(err)
				}
				e.write("personal/"+c.is, "SECRET LATER\n"+secret)
				e.someLooks(6)
				if got := e.sentWith("SECRET"); asks == "a revision" && got != nil || e.sentWith("LATER") != nil {
					t.Errorf("published at %v, what was written to it later at %v; held %v, in conflict %v, marked %v",
						got, e.sentWith("LATER"), e.heldNow(), keys(e.ledger(e.personal).Conflicts), e.unsure(e.personal))
				}
				if asks != "a revision" && e.sentOf()[at] != secret {
					t.Errorf("%s is %q for the other PCs, and its user asked for it", at, e.sentOf()[at])
				}
			})
		}
	}
}

// R19-M1: a look marks a path, and then a command that fails there leaves its mark (owner
// decision 28). That one needs a word of its user, whatever the path holds later.
func TestR27ReportAFailedCommandAtAPathALookMarked(t *testing.T) {
	t.Parallel()
	for _, mine := range []bool{false, true} {
		for _, gone := range []bool{false, true} { // the file is another name of what is held and edited; it was moved to a held name
			if mine && gone {
				continue // --mine of a path nothing is at writes no file: nothing of it fails there
			}
			for _, how := range []string{"saved meanwhile", "stopped, then saved"} {
				t.Run(fmt.Sprintf("--mine %v, moved %v, %s", mine, gone, how), func(t *testing.T) {
					t.Parallel()
					e := newEnv(t)
					e.plane.scopes = []*Scope{e.personal}
					e.write("personal/h.md", "held\n")
					e.plane.publish(e.personal, map[string]string{"z.md": h19, "k.md": "K\n"})
					e.looks(2)
					if gone {
						e.remove("personal/h.md")
						e.does(renamed("z.md", "h.md"))
					} else {
						e.remove("personal/z.md")
						e.does(linked("h.md", "z.md"))
						e.write("personal/z.md", "M\n")
					}
					e.looks(3)
					if c := e.ledger(e.personal).Uncertain["z.md"]; c.Base != sha256Hex([]byte(h19)) || c.Theirs != c.Base {
						t.Fatalf("no look marked z.md: %+v; not sent %v", e.ledger(e.personal).Uncertain, e.unsynced())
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
					t.Logf("marked %+v", e.ledger(e.personal).Uncertain["z.md"])
					saveByRename(t, e.path("personal/z.md"), h19)
					e.someLooks(4)
					if !e.ledger(e.personal).marks("z.md") {
						t.Errorf("the mark of a command that failed (%v) ended without a word of the user", err)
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
}

// R20-M1: in the first look after a start the content tells where a file went. A new file
// with that content says the other PCs have it, and is then left out by the rules about a
// revision as a whole: the removal would go out alone. (Since owner decision 44 a copy that was made since says
// nothing of the kind also where it goes out: the last row.)
func TestR27ReportWhatIsLeftOutHidesNoMove(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		copied string
		base   map[string]string
		goes   bool
	}{
		{"a/b.md", map[string]string{"a": "a file\n"}, false},         // path.case_conflict: a stays, below
		{"OTHER.md", map[string]string{"other.md": "other\n"}, false}, // the same by case
		{"zz.md", nil, false}, // tree.too_many_files
		{"zz.md", nil, true},
	} {
		full := c.copied == "zz.md" && !c.goes
		for _, then := range []string{"", "the copy is deleted", "the copy is edited"} {
			t.Run(fmt.Sprintf("%s, it goes %v, %s", flat(c.copied), c.goes, then), func(t *testing.T) {
				if c.copied == "OTHER.md" {
					caseCounts(t)
				}
				if full && (then != "" || testing.Short()) {
					t.Skip("a revision of as many files as one may hold: once")
				}
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				e.write("personal/h", "held\n")
				base := with(c.base, "z.md", "z\n", "q.md", "Q\n")
				if full {
					for i := len(base); i < configspec.MaxFiles; i++ {
						base[fmt.Sprintf("m/%04d.md", i)] = "m\n"
					}
				}
				e.plane.publish(e.personal, base)
				e.looks(2)
				if c.copied == "a/b.md" {
					e.remove("personal/a")
				}
				e.remove("personal/h")
				e.does(func(e *env) error { return os.Mkdir(e.path("personal/h"), 0o755) }, renamed("q.md", "h/q.md"))
				e.write("personal/"+c.copied, "Q\n")
				if full {
					// q.md's place is free once it goes: one more file than there is room for.
					e.write("personal/y1.md", "1\n")
					e.write("personal/y2.md", "2\n")
				}
				e.restart()
				e.someLooks(1)
				switch then {
				case "the copy is deleted":
					e.remove("personal/" + c.copied)
				case "the copy is edited":
					e.write("personal/"+c.copied, "another\n")
				}
				e.someLooks(5)
				for i := range e.plane.published {
					if !slices.Contains(slices.Collect(maps.Values(e.plane.sentFiles(t, i))), "Q\n") {
						t.Errorf("revision %d has what q.md holds nowhere; held %v, marked %v, not sent %q", i, e.heldNow(), e.unsure(e.personal), e.unsynced()[c.copied])
						break
					}
				}
				_, stays := e.sentOf()["q.md"]
				if c.goes && then == "" && (e.sentOf()["zz.md"] != "Q\n" || !stays || !e.ledger(e.personal).marks("q.md")) {
					t.Errorf("q.md stays %v, marked %v, and zz.md holds %q for the other PCs", stays, e.unsure(e.personal), e.sentOf()["zz.md"])
				}
			})
		}
	}
}

// Of one name, with no other to be kept apart: what lets go of a path takes all that the
// record says of it, and 'config add', which says only that it is to go out, does not
// answer which side of it stays.
func TestR27WhatLetsGoOfAPathLetsGoOfAllOfIt(t *testing.T) {
	t.Parallel()
	is := conflict{Base: sha256Hex([]byte("was\n")), Mine: sha256Hex([]byte("mine\n")), Theirs: absent}
	for says, put := range map[string]func(l *ledger){
		"held and in conflict": func(l *ledger) { l.Held["a.md"], l.Conflicts = true, map[string]conflict{"a.md": is} },
		"held and marked":      func(l *ledger) { l.Held["a.md"], l.Uncertain = true, map[string]conflict{"a.md": is} },
		"all three": func(l *ledger) {
			l.Held["a.md"], l.Conflicts, l.Uncertain = true, map[string]conflict{"a.md": is}, map[string]conflict{"a.md": is}
		},
	} {
		for _, does := range []string{"add", "add with another", "add --all", "--mine", "--theirs"} {
			t.Run(says+", "+does, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				e.write("personal/a.md", "mine\n")
				e.write("personal/b.md", "B\n")
				e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
				e.looks(2)
				l := e.ledger(e.personal)
				put(&l)
				if err := l.forged(e.recordsOf(e.personal)); err != nil {
					t.Fatal(err)
				}
				e.looks(1)
				before := e.ledger(e.personal)
				var added Added
				var err error
				switch does {
				case "--mine", "--theirs":
					err = Resolve(context.Background(), e.stateDir, "a.md", does == "--mine")
				default:
					paths := map[string][]string{"add": {"a.md"}, "add with another": {"a.md", "b.md"}}[does]
					added, err = Add(context.Background(), e.stateDir, paths, paths == nil)
				}
				l = e.ledger(e.personal)
				if strings.HasPrefix(does, "add") {
					if err == nil || !strings.Contains(err.Error(), "config resolve --mine a.md") || slices.Contains(added.Paths, "a.md") {
						t.Errorf("it added %v and says %v", added.Paths, err)
					}
					if wordOf(l, "a.md") != wordOf(before, "a.md") || l.Held["b.md"] != (does != "add --all") {
						t.Errorf("the record said %04b of a.md and says %04b; b.md is held %v", wordOf(before, "a.md"), wordOf(l, "a.md"), l.Held["b.md"])
					}
				} else if err != nil || l.undecided("a.md") {
					t.Errorf("it says %v, and the record %04b", err, wordOf(l, "a.md"))
				}
				e.looks(4)
				want := map[string]string{"--mine": "mine\n"}[does]
				if len(e.plane.published) == 0 && want == "" {
					return
				}
				if got := e.sentOf()["a.md"]; got != want {
					t.Errorf("a.md went out as %q, want %q", got, want)
				}
			})
		}
	}
}

// What the running Worker saw move to a name that waits it goes by, and not by what else
// has the same in it: a new file that goes out is not where the file went.
func TestR27ACopyIsNotWhereAFileWentThatWasSeen(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.write("personal/h", "held\n")
	e.plane.publish(e.personal, map[string]string{"z.md": "z\n", "q.md": "Q\n"})
	e.looks(3)
	e.remove("personal/h")
	e.does(func(e *env) error { return os.Mkdir(e.path("personal/h"), 0o755) }, renamed("q.md", "h/q.md"))
	e.write("personal/copy.md", "Q\n")
	e.looks(5)
	if got := e.sentOf(); got["copy.md"] != "Q\n" || got["q.md"] != "Q\n" || !e.ledger(e.personal).marks("q.md") {
		t.Errorf("published %v, and marked %v", got, e.unsure(e.personal))
	}
}

// A look that surveys twice, for it wrote a file that was never put here, still knows what
// waits since it began: after a start nothing else says where the file went.
func TestR27ASecondSurveyOfALookForgetsNothing(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.write("personal/h", "held\n")
	e.plane.publish(e.personal, map[string]string{"z.md": "z\n", "u.md": "u\n", "q.md": "Q\n"})
	e.looks(3)
	e.remove("personal/u.md")
	l := e.ledger(e.personal)
	l.Unplaced = map[string]bool{"u.md": true}
	if err := l.forged(e.recordsOf(e.personal)); err != nil {
		t.Fatal(err)
	}
	e.remove("personal/h")
	e.does(func(e *env) error { return os.Mkdir(e.path("personal/h"), 0o755) }, renamed("q.md", "h/q.md"))
	e.restart()
	e.looks(5)
	e.nothingPublished()
	if l := e.ledger(e.personal); !l.marks("q.md") || !l.Held["h/q.md"] {
		t.Errorf("held %v, marked %v", l.Held, e.unsure(e.personal))
	}
	if b, err := os.ReadFile(e.path("personal/u.md")); err != nil || string(b) != "u\n" {
		t.Errorf("u.md holds %q (%v)", b, err)
	}
}

// A held name below a directory that cannot be listed now, and another file in another case
// of both: the file may be either, and both wait, also once the directory can be listed.
func TestR27WhatIsHiddenIsHeldThereToo(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	if os.Geteuid() == 0 {
		t.Skip("as root every directory can be listed")
	}
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.write("personal/x/h.md", "held\n")
	e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
	e.looks(2)
	at := e.path("personal/X")
	e.does(func(*env) error { return os.Mkdir(at, 0o755) }, renamed("x/h.md", "X/h.md"))
	e.write("personal/x/H.md", "another\n")
	e.does(func(*env) error { return os.Chmod(at, 0) })
	t.Cleanup(func() { _ = os.Chmod(at, 0o755) })
	e.looks(3)
	e.does(func(*env) error { return os.Chmod(at, 0o755) })
	e.looks(3)
	e.nothingPublished()
}

// A --theirs whose writing fails says so, and the path waits until the command is given
// again, also where the scope's file is in place by then: what was begun is ended, never
// undone, but what the path holds says nothing of what else came of it (R21-H1).
func TestR27TheirsThatFailedIsNotDone(t *testing.T) {
	t.Parallel()
	for _, always := range []bool{false, true} {
		for _, agreed := range []bool{true, false} {
			t.Run(fmt.Sprintf("it always fails %v, the scope has a file %v", always, agreed), func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				base := map[string]string{"z.md": "z\n"}
				if agreed {
					base["a.md"] = "theirs\n"
				}
				e.plane.publish(e.personal, base)
				e.looks(2)
				e.uncertainAt(e.personal, "a.md", "mine\n")
				e.looks(1)
				failed := false
				theirs := func(fails bool) error {
					_, err := e.commanded(func(step, _ string) error {
						if !fails || step != "unlink" || failed && !always {
							return nil
						}
						failed = true
						return errors.New("the disk said no")
					}, func(d *desk) error {
						_, err := d.resolve(context.Background(), "a.md", false, false, d.l.marks("a.md"))
						return err
					})
					return err
				}
				err := theirs(true)
				if agreed && !failed {
					t.Fatal("nothing failed: the test does not run what it names")
				}
				if waits := e.ledger(e.personal).marks("a.md"); (err != nil) != waits || waits != failed {
					t.Errorf("it says %v, and the path waits %v", err, waits)
				}
				if got := fileHoldsOrNone(e.path("personal"), "a.md"); got != base["a.md"] {
					t.Errorf("a.md holds %q", got)
				}
				e.looks(1)
				if err := theirs(false); err != nil && e.ledger(e.personal).marks("a.md") {
					t.Errorf("done again: %v", err)
				}
				e.looks(3)
				e.nothingPublished()
			})
		}
	}
}

// A command that would leave a word of the path in the record is refused before anything is
// touched: nothing could say of it that it is done (journal.ended).
func TestR27AReleaseThatLeavesAWordIsNone(t *testing.T) {
	t.Parallel()
	e := heldAndMarked(t)
	before, was := e.ledger(e.personal), filesBelow(t, e.path("personal"))
	_, err := e.commanded(func(string, string) error { return nil }, func(d *desk) error {
		now, err := d.t.here("a.md")
		if err != nil {
			return err
		}
		return d.release(map[string]string{"a.md": now}, func(l *ledger) { delete(l.Held, "a.md") })
	})
	l := e.ledger(e.personal)
	if err == nil || wordOf(l, "a.md") != wordOf(before, "a.md") || !maps.Equal(filesBelow(t, e.path("personal")), was) {
		t.Errorf("it says %v; the record said %04b and says %04b", err, wordOf(before, "a.md"), wordOf(l, "a.md"))
	}
}

// What goes over to the name a file has now does not stay with the one it had. A revision
// that is applied says nothing of either: after a stop in it the record has the word it had,
// and at that name is nothing of the revision (review round 22). One look has it right.
func TestR27WhatIsHeldIsHeldByTheNameItHas(t *testing.T) {
	t.Parallel()
	for _, step := range []string{"journal", "after", "record", "recorded", "unlink"} {
		for _, fills := range []bool{false, true} {
			t.Run(fmt.Sprintf("stopped at %q, the revision has the name %v", step, fills), func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				e.write("personal/h.md", "held\n")
				e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
				e.looks(2)
				e.recase("h.md", "H.md")
				next := map[string]string{"z.md": "z2\n"}
				if fills {
					next["h.md"] = "of another PC\n"
				}
				e.plane.publish(e.personal, next)
				if !e.stopAt(func(at, _ string) error {
					if at == step {
						panic(crash{})
					}
					return nil
				}) {
					t.Fatal("not stopped")
				}
				e.restart()
				if held := e.heldNow(); !slices.Equal(held, []string{"h.md"}) {
					t.Errorf("held %v after the stop", held)
				}
				if at := filesBelow(t, e.path("personal"))["h.md"]; at != "" {
					t.Errorf("h.md holds %q after the stop", at)
				}
				e.recordIsRight(e.ledger(e.personal), false)
				e.looks(1)
				want := []string{"H.md"}
				switch {
				case fills && insensitive(t):
					want = []string{"H.md", "h.md"} // H.md is in the way of the revision's file
				case fills:
					if l := e.ledger(e.personal); !l.Unplaced["h.md"] || fileHoldsOrNone(e.path("personal"), "h.md") != "" {
						t.Error("the revision's file is put beside what waits by its name")
					}
				}
				if held := e.heldNow(); !slices.Equal(held, want) {
					t.Errorf("held %v", held)
				}
				e.looks(4)
				e.nothingPublished()
			})
		}
	}
}

// Which marks a look may take back: those it made, once the path holds what the revision
// has there, or nothing where that has nothing. No other, whatever is there.
func TestR27WhichMarksALookEnds(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		mark       conflict
		has, holds string
		lookEndsIt bool
	}{
		"a look's, and it is there again":     {conflict{Base: "b", Theirs: "b"}, "b", "b", true},
		"a look's, and it is not":             {conflict{Base: "b", Theirs: "b"}, "b", "x", false},
		"a look's, of a revision before":      {conflict{Base: "b", Theirs: "b"}, "c", "b", false},
		"a look's, and nobody has it":         {conflict{Base: "b", Theirs: "b"}, absent, absent, true},
		"a look's, and it is gone here":       {conflict{Base: "b", Theirs: "b"}, "b", absent, false},
		"a look's, and it is gone there":      {conflict{Base: "b", Theirs: "b"}, absent, "b", false},
		"a look's, and another is there":      {conflict{Base: "b", Theirs: "b"}, absent, unsafe, false},
		"a look's, and all have another":      {conflict{Base: "b", Theirs: "b"}, "c", "c", true},
		"an application's":                    {conflict{Base: "b", Theirs: "c"}, "b", "b", false},
		"an application's, and nobody has it": {conflict{Base: "b", Theirs: "c"}, absent, absent, false},
		"of a path the scope has no file at":  {conflict{}, absent, absent, false},
	} {
		l := ledger{Files: map[string]string{}, Uncertain: map[string]conflict{"p.md": c.mark}}
		if c.has != absent {
			l.Files["p.md"] = c.has
		}
		if ended := l.nothingToAsk(map[string]string{"p.md": c.holds}); ended != c.lookEndsIt || l.marks("p.md") == ended {
			t.Errorf("%s: ended %v", name, ended)
		}
	}
}
