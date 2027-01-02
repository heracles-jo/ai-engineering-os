//go:build darwin || linux

package configsync

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"maps"
	"os"
	"slices"
	"testing"
	"time"
)

// Round 27. A reason says one thing or two (because), and whoever asks it for the rule asks RuleOf: R27-M1 and R27-M2 were
// places that compared the whole of it. In each history a file left its name for one that waits, and the other thing that
// the reason says is what the place has to see.

// whileItIsWritten has q changed each time that it is read.
func (r *row23) whileItIsWritten(q string) {
	n := 0
	r.syncer.fault = func(step, p string) error {
		if step == "read" && p == q {
			n++
			r.wr(q, fmt.Sprintf("being written %d\n", n))
		}
		return nil
	}
}

// R27-M1: the file at the old name of one that was moved is being written. So nothing goes before it is still, or before
// the rest has waited for it as long as it waits, and it is read again a quiet time on.
func TestReport27AFileIsWrittenWhereAnotherWas(t *testing.T) {
	t.Parallel()
	for _, moved := range []bool{false, true} {
		for _, other := range []bool{false, true} {
			t.Run(fmt.Sprintf("the file of before was moved to one that waits: %v; another was saved with it: %v", moved, other), func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				r.wr("h.md", "WAITS\n")
				r.peer("a.md", "A\n", "p.md", "P\n")
				r.looks(3)
				aStep()
				c := r.clocked(10 * time.Second) // and the rest waits for 20
				if other {
					r.wr("a.md", "A 2\n")
				}
				r.looks(1)
				c.pass(10 * time.Second)
				if moved {
					r.mv("p.md", "h.md")
				}
				r.whileItIsWritten("p.md")
				r.wr("p.md", "being written\n")
				r.syncer.unconfirmed, r.syncer.ripe = false, time.Time{}
				r.looks(1)
				why := r.statusOf(r.personal).Unsynced["p.md"]
				if RuleOf(why) != whyMoving || (MovedTo(why) == "h.md") != moved {
					t.Fatalf("not what this asks about: %q; %s", why, r.statusLines())
				}
				if n := len(r.plane.published); n != 0 {
					t.Errorf("published %d times beside a file that is being written; %s", n, r.statusLines())
				}
				if want := c.at.Add(10 * time.Second); !r.syncer.unconfirmed || !r.syncer.ripe.Equal(want) {
					t.Errorf("it is read again: %v, at %s, not at %s", r.syncer.unconfirmed, r.syncer.ripe, want)
				}
				// It is still.
				r.syncer.fault = nil
				r.looks(1)
				c.pass(10 * time.Second)
				r.looks(1)
				if got, a := r.filesOf(r.personal), map[bool]string{true: "A 2\n", false: "A\n"}[other]; got["p.md"] != "being written 1\n" || got["a.md"] != a || len(r.plane.published) != 1 {
					t.Errorf("once it is still the others have %q, after %d publications; %s", got, len(r.plane.published), r.statusLines())
				}
			})
		}
	}
}

// R27-M2: a directory is where a file of the scope was that was moved to one that waits, and where a second name of
// that one, this name in another case, waited. A look lists the directory, and what was in it waits. What is made in it later is as any new file.
func TestReport27ANewFileInADirectoryThatWasListed(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	for _, moved := range []bool{false, true} {
		for _, restart := range []bool{false, true} {
			t.Run(fmt.Sprintf("the file of before is at h.md: %v (or removed: nobody knows that what is in the directory is not it); after a start: %v", moved, restart), func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				r.wr("h.md", "WAITS\n")
				r.peer("d", "D OF THE SCOPE\n")
				r.looks(3)
				must23(t, os.Link(r.path("personal/h.md"), r.path("personal/D")))
				r.looks(2)
				if l := r.ledger(r.personal); !l.Held["D"] || l.Held["d"] || l.Unplaced["d"] {
					t.Fatalf("not what this asks about: %s", r.statusLines())
				}
				aStep()
				r.rm("D")
				if moved {
					r.mv("d", "h.md")
				} else {
					r.rm("d")
				}
				r.wr("d/old.md", "OLD\n")
				aStep()
				r.looks(1)
				if why := r.statusOf(r.personal).Unsynced["d"]; RuleOf(why) != whyCase || (MovedTo(why) == "h.md") != moved {
					t.Fatalf("not what this asks about: %q; %s", why, r.statusLines())
				}
				if restart {
					r.restart()
					r.looks(1)
				}
				r.wr("d/new.md", "NEW\n")
				r.looks(3)
				if l := r.ledger(r.personal); l.Held["d/new.md"] || !l.Held["d/old.md"] {
					t.Errorf("held are %v; %s", l.Held, r.statusLines())
				}
				// Once the scope has no file d any more, it goes out with no further word, and what waits stays.
				r.peer()
				r.looks(5)
				if got := r.filesOf(r.personal); got["d/new.md"] != "NEW\n" || got["d"] != "" || got["d/old.md"] != "" || got["h.md"] != "" || len(r.errs) > 0 {
					t.Errorf("without d the others have %q; %q; %s", got, r.errs, r.statusLines())
				}
			})
		}
	}
}

// The two other readers of a rule: what came to a name that nobody could see (arrivals), and what the last look found
// at a name in conflict (lastFound).
func TestReport27TheRuleIsReadWhateverElseTheReasonSays(t *testing.T) {
	t.Parallel()
	for _, at := range []string{"", "h.md"} {
		for _, c := range []struct {
			rule           string
			anew, unsafely bool
		}{{whyUnsafe, true, true}, {whyCase, false, true}, {"content.secret", false, false}} {
			var l ledger
			raw, err := json.Marshal(map[string]any{"held": map[string]bool{"p.md": true}, "why": map[string]string{"p.md": string(because(c.rule, at)), "c.md": string(because(c.rule, at))},
				"conflicts": map[string]conflict{"c.md": {Mine: "read"}}})
			if err = errors.Join(err, json.Unmarshal(raw, &l)); err != nil {
				t.Fatal(err)
			}
			if got := (tree{}).arrivals(&l, map[string]string{"p.md": "sum"}, nil); slices.Contains(got.anew, "p.md") != c.anew {
				t.Errorf("%q: what is at p.md came since: %v", l.Why["p.md"], got.anew)
			}
			if got := l.lastFound("c.md"); (got == unsafe) != c.unsafely {
				t.Errorf("%q: the look found %q at c.md", l.Why["c.md"], got)
			}
		}
	}
}

// Whether the file at a name is the one that had a stamp goes by when it was made, and that time is compared as a number, also
// before 1970 and where it gets a digit more (R26-L2): as text -1 is before -9, and 1000000000 before 999999999.
func TestReport27TheTimeOfMakingIsANumber(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		made, seen time.Duration // when the file was made that is there now, and when the stamp was of
		stays      bool
	}{
		{-9 * time.Second, -time.Second, true},
		{-time.Second, -9 * time.Second, false},
		{-time.Second, time.Second, true},
		{time.Second, -time.Second, false},
		{999999999 * time.Second, 1000000000 * time.Second, true},
		{1000000000 * time.Second, 999999999 * time.Second, false},
		{5 * time.Second, 5 * time.Second, true},
		{5*time.Second + 1, 5 * time.Second, false},
	} {
		made, seen := textOf(time.Unix(0, int64(c.made)), 0), textOf(time.Unix(0, int64(c.seen)), 0)
		now := tree{ids: map[string]fileStamp{"p.md": {id: "1", written: "now"}}}
		if got := now.stays(fileStamp{id: "1", written: "then", changed: seen}, "p.md", map[string]string{"p.md": made}); got != c.stays {
			t.Errorf("made at %s, and the stamp is of %s: it is the same file: %v, not %v", made, seen, got, c.stays)
		}
	}
}

// The judge of the walks had compared the whole reason too, and so took the fault for what is right: in a directory that
// waits and that a look has listed nothing is known of what comes there, whatever else the reason says of its name.
func TestReport27TheJudgeReadsTheRule(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		rule, at string
		known    bool
	}{{whyCase, "", false}, {whyCase, "h.md", false}, {whyHeld, "", true}, {whyUnsafe, "", true}, {whyUnsafe, "h.md", true}} {
		w := start29(t, false)
		l := w.ledger(w.personal)
		for _, p := range []string{"o", "c"} {
			if l.Why == nil {
				l.Why = map[string]reason{}
			}
			l.Why[p] = because(c.rule, c.at)
		}
		l.Held["o"] = true
		l.Conflicts = map[string]conflict{"c": {Mine: "1"}} // (one where another PC removed the file)
		must23(t, l.forged(w.recordsOf(w.personal)))
		if w.moves("o/new.md", false, false); w.said != c.known || w.rest == c.known {
			t.Errorf("%q: what comes to o/new.md is known to come where it waits: %v, not %v", l.Why["o"], w.said, c.known)
		}
		if got := w.speaksOf("c/new.md"); got != c.known {
			t.Errorf("%q: c speaks of c/new.md: %v, not %v", l.Why["c"], got, c.known)
		}
	}
}

// No code compares a reason with a rule, and none makes a string of one but for the status, whose readers have RuleOf and
// MovedTo too: so the next thing that a reason says beside the rule blinds nobody. (That a rule is a string and a reason is not
// keeps most of it from being built at all; a word written out, or made a reason first, is found here.)
func TestReport27NoReasonIsComparedWithARule(t *testing.T) {
	t.Parallel()
	found := map[string]bool{}
	for _, p := range typed(t, "func zz(l ledger) bool { return l.Why[\"p\"] == \"held\" }\nfunc zzz(l ledger) bool { return reason(whyCase) != l.Why[\"p\"] }\n"+
		"func zzzz(l ledger) bool { switch l.Why[\"p\"] { case \"\", \"held\": return true }; return l.Why[\"p\"] == \"\" }\nfunc zzzzz(l ledger) string { return string(l.Why[\"p\"]) }") {
		is := func(e ast.Expr) bool {
			of, ok := p.info.Types[e].Type.(*types.Named)
			return ok && of.Obj().Name() == "reason"
		}
		says := func(e ast.Expr) bool {
			v := p.info.Types[e].Value
			return v != nil && v.Kind() == constant.String && constant.StringVal(v) != ""
		}
		p.each(func(at string, fn *ast.FuncDecl) {
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				bad := false
				switch n := n.(type) {
				case *ast.BinaryExpr:
					bad = (n.Op == token.EQL || n.Op == token.NEQ) && is(n.X) && is(n.Y) && (says(n.X) || says(n.Y))
				case *ast.SwitchStmt:
					for _, c := range n.Body.List {
						bad = bad || n.Tag != nil && is(n.Tag) && slices.ContainsFunc(c.(*ast.CaseClause).List, says)
					}
				case *ast.CallExpr:
					bad = len(n.Args) == 1 && p.info.Types[n.Fun].IsType() && !is(n.Fun) && is(n.Args[0])
				}
				if bad {
					found[at+" "+fn.Name.Name] = true
				}
				return true
			})
		})
	}
	if got, want := slices.Sorted(maps.Keys(found)), []string{"sample.go zz", "sample.go zzz", "sample.go zzzz", "sample.go zzzzz", "status.go ReadStatus"}; !slices.Equal(got, want) {
		t.Errorf("found in %q, not in %q: ask RuleOf or MovedTo", got, want)
	}
}
