//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// The defects of rounds 18 to 20 were each a rule that was right for one state, where two
// states met. This test puts the states together: what the record says of a path × what it
// says of another name of the file × what is done × where that fails or is stopped × what
// the user does next × a start of the Worker. It knows nothing of how the Worker does it,
// and holds four things: nothing that waited goes out unasked; nothing the user wrote is
// lost; a command that says it failed changed nothing; and no mark that needs a word of its
// user ends without one.
//
// The ordinary run takes some of it, by a seed it prints. AEOS_PAIRS=all goes through all of
// it, in an order that is the same each time (scopesFor), AEOS_PAIRS=<seed> repeats one.

// word is what the record says of a path, together.
type word uint8

const (
	saysHeld word = 1 << iota
	saysConflict
	saysLook // a mark a look made
	saysApp  // a mark an application or a command left
)

// pairCell is one path, with what the record says of it and of the other name of its file.
//
// Of one path the record cannot say both kinds of mark: it has one entry for it
// (ledger.Uncertain). Every other pair can come to be. Held and in conflict: a revision
// changes a file that is held because it could not be read (apply), and then has it no more.
// Held and marked: a 'config add' is stopped, and the file was written by its other name
// (TestR26WhatIsDoneAfterACommandWasStopped); or a revision takes a marked file away and a
// held directory is there by its name. In conflict and marked: a 'config resolve' of a
// conflict fails while the file is saved, or is stopped and the file moved away.
type pairCell struct {
	id     string
	p, o   word
	other  string // "": the other name is there; "none"; "listed late"; "another case"
	agreed bool   // the revision has a file at the path
}

func (c pairCell) at() string { return "p" + c.id + ".md" }
func (c pairCell) to() string { return "r" + c.id + ".md" } // where the user moves it
func (c pairCell) by() string { // the other name, as it is in the end
	switch c.other {
	case "listed late":
		return "late" + c.id + "/o.md"
	case "another case":
		return "O" + c.id + ".md"
	}
	return "o" + c.id + ".md"
}

// heldAs is the name by which the record holds the other name, where that is another.
func (c pairCell) heldAs() string {
	switch c.other {
	case "listed late":
		return "late" + c.id
	case "another case":
		return "o" + c.id + ".md"
	}
	return c.by()
}
func (c pairCell) alone() string { return "e" + c.id + ".md" } // another file that is held, of one name

const restR27 = "\n2\n3\n4\n5\n6\n7\n"

func (c pairCell) had() string            { return "B" + c.id + restR27 } // what the revision has at the path
func (c pairCell) has(what string) string { return "S" + c.id + "." + what + restR27 }

func pairCells(cased bool) (out []pairCell) {
	type path struct {
		says   word
		agreed bool
	}
	paths := []path{{0, true}, {saysConflict, true}, {saysLook, true}, {saysApp, true}, {saysConflict | saysLook, true}, {saysConflict | saysApp, true},
		{0, false}, {saysHeld, false}, {saysConflict, false}, {saysApp, false}, {saysHeld | saysConflict, false}, {saysHeld | saysLook, false}, {saysHeld | saysApp, false}}
	for _, p := range paths {
		for _, o := range []word{0, saysHeld, saysConflict, saysLook, saysApp, saysHeld | saysConflict, saysHeld | saysLook, saysHeld | saysApp, saysConflict | saysLook, saysConflict | saysApp} {
			out = append(out, pairCell{p: p.says, agreed: p.agreed, o: o})
		}
		out = append(out, pairCell{p: p.says, agreed: p.agreed, other: "none"})
		if os.Geteuid() != 0 {
			out = append(out, pairCell{p: p.says, agreed: p.agreed, other: "listed late"})
		}
		if cased {
			out = append(out, pairCell{p: p.says, agreed: p.agreed, other: "another case"})
		}
	}
	for i := range out {
		out[i].id = fmt.Sprintf("%03d", i)
	}
	return out
}

// ofAPath are the steps that are of one path each.
var ofAPath = []string{"stage", "commit", "after", "held"}

// pairRun is what is done to every cell of one scope.
type pairRun struct {
	does  string // "", add, all, mine, theirs; or a revision: "changes the path", "takes the path"
	at    string // the step it fails or stops at, "" for none
	how   string // fails, stops; saved: the user saves the file in that instant, or has there what the scope has
	next  string // what the user does after it
	start bool
}

func (r pairRun) String() string {
	return fmt.Sprintf("%q, at %q it %s; then %q, a start %v", r.does, r.at, r.how, r.next, r.start)
}

func pairRuns() (out []pairRun) {
	for _, next := range []string{"", "rename", "edit", "save", "edit the other name", "put back"} {
		steps := []string{"after", "record", "recorded", "unlink"}
		if next == "" || next == "edit" { // the rest only with these, for the time it takes
			steps = append(steps, "journal", "stage", "commit", "held")
		}
		for _, start := range []bool{false, true} {
			out = append(out, pairRun{next: next, start: start})
			for _, does := range []string{"add", "all", "mine", "theirs"} {
				out = append(out, pairRun{does: does, next: next, start: start})
				for _, at := range steps {
					for _, how := range []string{"fails", "stops"} {
						out = append(out, pairRun{does, at, how, next, start})
					}
				}
				out = append(out, pairRun{does, "after", "is saved", next, start}, pairRun{does, "after", "is saved and stops", next, start})
				if next != "" && next != "edit" {
					continue
				}
				for _, at := range []string{"stage", "after", "held"} {
					for _, how := range []string{"is saved", "is saved and stops", "is saved as the scope has it", "is saved as the scope has it and stops", "is saved as the scope has it and fails"} {
						if at != "after" || strings.Contains(how, "scope") {
							out = append(out, pairRun{does, at, how, next, start})
						}
					}
				}
			}
			for _, does := range []string{"changes the path", "takes the path"} {
				out = append(out, pairRun{does: does, next: next, start: start})
				for _, at := range steps {
					for _, how := range []string{"fails", "stops"} {
						out = append(out, pairRun{does, at, how, next, start})
					}
				}
			}
		}
	}
	return out
}

// scopesFor shares the cells among scopes for AEOS_PAIRS=all, by this rule:
//
// After a start the Worker asks about every file that is gone while a name waits that its record does not know: such a name
// hides the other paths of its scope. So those of a directory that can be listed only then ("listed late") have scopes of
// their own. And a command that is stopped leaves a journal, and the look that ends it sees what the user did at the paths
// before; what the user does at the paths after it no look has seen when the Worker starts. So where the command of r is
// stopped path by path, the paths at which it does nothing come first, and every cell is there in two orders: with those
// paths again after the last one it is stopped at, and with that one as the last. (goesThrough fails where it is not so.)
func scopesFor(r pairRun, cells []pairCell) (all [][]pairCell) {
	deal := func(groups ...[]pairCell) {
		n, first := len(groups[0]), 0
		for _, cells := range groups[1:] {
			n += len(cells)
		}
		scopes := make([][]pairCell, (n+23)/24)
		if len(groups) > 1 {
			scopes = scopes[:min(len(scopes), len(groups[1]))] // one it is stopped at in each
		}
		for _, cells := range groups {
			for i, c := range cells {
				scopes[(i+first)%len(scopes)] = append(scopes[(i+first)%len(scopes)], c)
			}
			first++
		}
		all = append(all, scopes...)
	}
	does := map[string]func(pairCell) bool{
		"add":    func(c pairCell) bool { return c.p == saysHeld },
		"mine":   func(c pairCell) bool { return c.p&^saysHeld != 0 },
		"theirs": func(c pairCell) bool { return c.agreed || c.p&^saysHeld != 0 },
	}[r.does]
	for _, late := range []bool{false, true} {
		var one, nothing, again []pairCell
		var stopped [3][]pairCell // those first that may leave no journal
		for i, c := range cells {
			if (c.other == "listed late") != late {
				continue
			}
			switch one = append(one, c); {
			case does != nil && !does(c):
				nothing = append(nothing, c)
				c.id = fmt.Sprintf("%03d", 500+i)
				again = append(again, c)
			case c.other == "none":
				stopped[0] = append(stopped[0], c)
			case !c.agreed:
				stopped[1] = append(stopped[1], c)
			default:
				stopped[2] = append(stopped[2], c)
			}
		}
		if does == nil || !strings.Contains(r.how, "stops") {
			deal(one)
			continue
		}
		middle := slices.Concat(stopped[:]...)
		deal(nothing, middle, again)
		deal(nothing, middle)
	}
	return all
}

// sampleOf is what this run takes of runs: n of them, by the seed it prints, or all
// (AEOS_PAIRS), and then the seed is 1.
func sampleOf[R any](t *testing.T, runs []R, n int) (some []R, seed uint64, all bool) {
	seed, want := rand.Uint64(), os.Getenv("AEOS_PAIRS")
	if given, err := strconv.ParseUint(want, 10, 64); err == nil {
		seed = given
	}
	if all = want == "all"; all {
		seed = 1
	} else {
		rand.New(rand.NewPCG(seed, 0)).Shuffle(len(runs), func(i, j int) { runs[i], runs[j] = runs[j], runs[i] })
		runs = runs[:n]
	}
	t.Logf("seed %d: %d runs", seed, len(runs))
	return runs, seed, all
}

func TestWhatWaitsInTwoWays(t *testing.T) {
	t.Parallel()
	cells := pairCells(!insensitive(t))
	runs, seed, all := sampleOf(t, pairRuns(), 12)
	if all {
		t.Logf("the cells are shared and ordered by the rule of scopesFor; the seed %d draws only the path at which a revision fails, among the first eight", seed)
	}
	for i, run := range runs {
		some, order := slices.Clone(cells), rand.New(rand.NewPCG(seed, uint64(i)+1))
		order.Shuffle(len(some), func(i, j int) { some[i], some[j] = some[j], some[i] })
		scopes := [][]pairCell{some[:24]}
		if all {
			scopes = scopesFor(run, cells)
		}
		for _, part := range scopes {
			chance := rand.New(rand.NewPCG(order.Uint64(), 0))
			t.Run(run.String(), func(t *testing.T) {
				t.Parallel()
				newPairs(t, run, part).goesThrough(chance)
			})
		}
	}
}

// A removal that goes alone is told, but where the file that was moved went with it, and where its user removed the revision's
// file itself and what was moved was another name of what waits, which no look had seen there. A start asks for it, but not
// when a look had seen it gone before. Each history once as the Worker goes through it, and once with the removal sent alone
// at once.
func TestThePairsTellARemovalThatWentAlone(t *testing.T) {
	t.Parallel()
	const aside = ".aside"
	removedThen := func(e *pairs, c pairCell) { must23(e.t, os.Remove(e.in(c.at())+aside)) }
	seenThere := func(e *pairs, c pairCell) { removedThen(e, c); e.look("a look") }
	ontoTheOther := func(e *pairs, c pairCell) { must23(e.t, os.Rename(e.in(c.at())+aside, e.in(c.by()))) }
	for _, h := range []struct {
		name  string
		o     word
		does  func(e *pairs, c pairCell)
		next  string // what comes then, before the looks: "", "starts", "a look, and starts"
		tells bool   // that the removal went alone
	}{
		{"another name of what waits", saysHeld, removedThen, "", false},
		{"another name of what is marked", saysLook, removedThen, "", false},
		{"the revision's file is not removed but moved onto the name that waits", saysHeld, ontoTheOther, "", true},
		{"and a look had seen it there", saysHeld, seenThere, "", true},
		{"and the Worker starts", saysHeld, removedThen, "starts", true},
		{"and a look sees it gone, and the Worker starts", saysHeld, removedThen, "a look, and starts", false},
		{"the revision's file is moved onto the name that waits, a look, and the Worker starts", saysHeld, ontoTheOther, "a look, and starts", true},
		{"a look had seen it there, another sees it gone, and the Worker starts", saysHeld, seenThere, "a look, and starts", true},
		{"a file of its own, saved by a rename", saysHeld, func(e *pairs, c pairCell) { removedThen(e, c); saveByRename(e.t, e.in(c.at()), c.has("p")) }, "", true},
		{"the revision's own file", 0, func(e *pairs, c pairCell) { must23(e.t, os.Rename(e.in(c.at())+aside, e.in(c.at()))) }, "", true},
	} {
		for _, planted := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s; sent alone: %v", h.name, planted), func(t *testing.T) {
				t.Parallel()
				c := pairCell{id: "001", o: h.o, agreed: true}
				e := newPairsWhere(t, pairRun{next: "rename"}, []pairCell{c}, func(at string) error { return os.Rename(at, at+aside) })
				h.does(e, c)
				e.goesOn(c)
				if planted {
					files := e.filesOf(e.personal)
					delete(files, c.at())
					e.plane.published = append(e.plane.published, sent{commit: e.plane.publish(e.personal, files).GitCommit})
				}
				if strings.HasPrefix(h.next, "a look") {
					e.look("a look")
				}
				if strings.HasSuffix(h.next, "starts") {
					e.starts()
				}
				if !planted {
					e.looks(6)
				}
				e.judge()
				told := slices.ContainsFunc(e.found, func(fault string) bool { return strings.HasSuffix(fault, wentAlone) })
				if want := planted && h.tells; told != want {
					t.Errorf("found %q, and the removal went alone: %v", e.found, want)
				}
			})
		}
	}
}

// What waits and waits no more without a word is told, in every run that lets the judge come to it: with a revision, and
// with a --theirs that failed, too. The record forgets it after the last look (planted).
func TestThePairsTellAWaitThatEndedAlone(t *testing.T) {
	t.Parallel()
	for _, h := range []struct {
		name    string
		c       pairCell
		run     pairRun
		forgets func(l *ledger, c pairCell)
		says    string
	}{
		{"the conflict of the other name", pairCell{p: saysHeld, o: saysConflict}, pairRun{}, func(l *ledger, c pairCell) { delete(l.Conflicts, c.by()) }, "of the other name, and says"},
		{"the conflict of the path, after a revision", pairCell{p: saysConflict, agreed: true}, pairRun{does: "changes the path"}, func(l *ledger, c pairCell) { delete(l.Conflicts, c.at()) }, "in conflict no more without a word"},
		{"the conflict of the path, after a --theirs that failed", pairCell{p: saysConflict, agreed: true}, pairRun{does: "theirs", at: "journal", how: "fails"}, func(l *ledger, c pairCell) { delete(l.Conflicts, c.at()) }, "in conflict no more without a word"},
		{"that the path is held, after a revision", pairCell{p: saysHeld}, pairRun{does: "takes the path"}, func(l *ledger, c pairCell) { delete(l.Held, c.at()) }, "waits no more, and nobody said so"},
	} {
		for _, planted := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s; forgotten: %v", h.name, planted), func(t *testing.T) {
				t.Parallel()
				h.c.id = "001"
				e := newPairs(t, h.run, []pairCell{h.c})
				if strings.HasSuffix(h.run.does, " the path") {
					e.revision(rand.New(rand.NewPCG(1, 0)))
				} else if h.run.does != "" {
					e.command(h.c, false)
				}
				e.looks(2)
				if planted {
					l := e.ledger(e.personal)
					h.forgets(&l, h.c)
					must23(t, l.forged(e.recordsOf(e.personal)))
				}
				e.judge()
				if told := slices.ContainsFunc(e.found, func(fault string) bool { return strings.Contains(fault, h.says) }); told != planted {
					t.Errorf("found %q, and it was forgotten: %v", e.found, planted)
				}
			})
		}
	}
}

// pairs is one scope with all its cells.
type pairs struct {
	*env
	run    pairRun
	cells  []pairCell
	before ledger
	was    map[string]*pairState
	looked bool     // a look came by since the cells are as they are to be
	found  []string // what judge has against it
}

// pairState is what happened to a cell.
type pairState struct {
	done, all  bool     // the user's word on the path, on its other name, was taken
	alone      bool     // and on the file of one name
	then       word     // what the record said of the path when the user went on
	needs      bool     // there was a mark at the path that needs a word
	look       bool     // and it was a look's own question
	taken      bool     // --theirs: what was at the path is not to stay
	wrote      bool     // the user has written at the path since, or in the file by its other name
	apart      bool     // then the path was no other name of the file
	moved      string   // what the user moved away from the path
	another    bool     // that was the file of the other name, put there since the last look; no start came before a look saw it gone
	seen       bool     // a look saw it gone
	published  *os.File // the revision's file that was at the path, held open, so that its number is no other file's
	saved      bool     // the user saved the file while the command ran, or removed it
	replaced   bool     // and before anything was moved: what was at the path is not the Worker's to keep
	identities [2]os.FileInfo
}

func newPairs(t *testing.T, run pairRun, cells []pairCell) *pairs {
	t.Helper()
	return newPairsWhere(t, run, cells, os.Remove)
}

// newPairsWhere has gone take away what is at a path that is to be another name.
func newPairsWhere(t *testing.T, run pairRun, cells []pairCell, gone func(at string) error) *pairs {
	t.Helper()
	e := &pairs{env: newEnv(t), run: run, cells: cells, was: map[string]*pairState{}}
	e.plane.scopes = []*Scope{e.personal}
	base := map[string]string{"z.md": "z\n"}
	shut := func(c pairCell, mode os.FileMode) {
		if c.other == "listed late" {
			if err := os.Chmod(e.in("late"+c.id), mode); err != nil {
				t.Fatal(err)
			}
		}
	}
	first := func(c pairCell) string { return strings.Replace(c.by(), "O", "o", 1) } // before it has the other case
	for _, c := range cells {
		e.was[c.id] = &pairState{}
		if c.agreed {
			base[c.at()] = c.had()
		}
		if c.o&saysLook != 0 {
			base[c.by()] = c.had()
		}
		if c.other == "listed late" {
			e.write("personal/"+c.by(), c.has("0"))
			shut(c, 0)
			t.Cleanup(func() { _ = os.Chmod(e.in("late"+c.id), 0o755) })
		}
	}
	e.plane.publish(e.personal, base)
	e.looks(2)
	for _, c := range cells {
		if c.agreed {
			f, err := os.Open(e.in(c.at()))
			must23(t, err)
			t.Cleanup(func() { _ = f.Close() })
			e.was[c.id].published = f
		}
	}
	put := func(c pairCell) { // the path is another name of the file, or the only one
		_ = gone(e.in(c.at()))
		if c.other == "none" {
			e.write("personal/"+c.at(), c.has("0"))
		} else {
			e.does(linked(first(c), c.at()))
		}
	}
	l := e.ledger(e.personal)
	if l.Held == nil {
		l.Held = map[string]bool{}
	}
	l.Conflicts, l.Uncertain = map[string]conflict{}, map[string]conflict{}
	says := func(p string, w word, c pairCell) {
		mine, had := sha256Hex([]byte(c.has("0"))), sha256Hex([]byte(c.had()))
		if w&saysHeld != 0 {
			l.Held[p] = true
		}
		if w&saysConflict != 0 {
			l.Conflicts[p] = conflict{Base: sha256Hex([]byte("was\n")), Mine: mine, Theirs: l.Files[p]}
		}
		if w&saysLook != 0 {
			l.Uncertain[p] = conflict{Base: had, Mine: mine, Theirs: had}
		}
		if w&saysApp != 0 {
			l.Uncertain[p] = conflict{Base: had, Mine: mine, Theirs: sha256Hex([]byte("what was put\n"))}
		}
	}
	for _, c := range cells {
		e.write("personal/"+c.alone(), "E"+c.id+"\n")
		l.Held[c.alone()] = true
		if c.other == "" && c.p|c.o != 0 || c.other == "another case" {
			_ = os.Remove(e.in(first(c)))
			e.write("personal/"+first(c), c.has("0"))
			says(first(c), c.o, c)
			if c.other == "another case" {
				l.Held[first(c)] = true
			}
		}
		if c.p != 0 {
			shut(c, 0o755)
			put(c)
			says(c.at(), c.p, c)
			shut(c, 0)
		}
	}
	if err := l.forged(e.recordsOf(e.personal)); err != nil {
		t.Fatal(err)
	}
	e.marked(l) // before the look: it may end one of these marks already
	e.restart()
	e.looks(1) // the record is one a look leaves
	e.marked(e.ledger(e.personal))
	for _, c := range cells {
		shut(c, 0o755)
		if c.other == "" && c.p|c.o == 0 {
			e.write("personal/"+c.by(), c.has("0"))
		}
		if c.p == 0 {
			put(c)
		}
		if c.other == "another case" {
			e.does(renamed(first(c), c.by()))
		}
	}
	e.before = e.ledger(e.personal)
	e.marked(e.before)
	e.looked = false
	return e
}

func (e *pairs) in(p string) string { return e.path("personal/" + p) }

func wordOf(l ledger, p string) (w word) {
	if l.Held[p] {
		w |= saysHeld
	}
	if _, conflicting := l.Conflicts[p]; conflicting {
		w |= saysConflict
	}
	if c, marked := l.Uncertain[p]; marked && c.Base == c.Theirs && c.Base != absent && c.Base == l.Files[p] {
		w |= saysLook
	} else if marked {
		w |= saysApp
	}
	return w
}

// step is something the Worker or a command does: nothing that was on the disk before it is
// nowhere afterwards, but for what a --theirs that was done took away.
func (e *pairs) step(what string, do func()) {
	e.t.Helper()
	lines := func() map[string]string {
		out := map[string]string{}
		for p, text := range filesBelow(e.t, e.path("personal")) {
			first, _, _ := strings.Cut(text, "\n")
			out[first] = p
		}
		return out
	}
	before := lines()
	do()
	after := lines()
	for line, p := range before {
		if _, there := after[line]; there || !strings.HasPrefix(line, "S") || e.was[line[1:4]].taken && line[4:] == ".0" || e.sentWith(line) != nil {
			continue
		}
		if s := e.was[line[1:4]]; s.replaced && line[4:] == ".0" || s.wrote && strings.HasPrefix(p, tmpDir+"/") {
			continue // what was at the path before the user wrote there, or what the Worker made of it
		}
		e.t.Errorf("%s: %q was at %s, and is nowhere", what, line, p)
	}
}

// marked remembers the marks of l that need a word, and says which are gone without one.
// A look's own question has an end without a word too: when the path holds what the
// revision has, or neither has a file (TestAQuestionEndsWhenTheFileIsGoneThereToo).
func (e *pairs) marked(l ledger) {
	e.t.Helper()
	for _, c := range e.cells {
		s := e.was[c.id]
		mark, there := l.Uncertain[c.at()]
		if is := wordOf(l, c.at())&saysApp != 0; s.needs && !is && !s.done {
			if here, err := os.ReadFile(e.in(c.at())); there || !s.look || err == nil && l.Files[c.at()] != sha256Hex(here) || err != nil && (!errors.Is(err, os.ErrNotExist) || l.Files[c.at()] != absent) {
				e.t.Errorf("%+v: the mark ended without a word", c)
			}
			s.needs = false
		} else if is {
			s.needs, s.look = true, mark.Base == mark.Theirs && mark.Base != absent
		}
	}
}

func (e *pairs) look(what string) {
	e.t.Helper()
	e.step(what, func() { _ = e.once() })
	e.looked = true
	for _, s := range e.was {
		s.seen = s.seen || s.moved != ""
	}
	e.marked(e.ledger(e.personal))
}

// starts is a start of the Worker. What was moved and no look has seen gone it cannot tell from the revision's file then, and
// it asks.
func (e *pairs) starts() {
	for _, s := range e.was {
		s.another = s.another && s.seen
	}
	e.restart()
}

// command is what the user asks for c (or for all), with the fault of the run at its path;
// and what follows from what it says.
func (e *pairs) command(c pairCell, all bool) {
	e.t.Helper()
	hit, stops, saves := false, strings.Contains(e.run.how, "stops"), strings.Contains(e.run.how, "saved")
	as, want := strings.Contains(e.run.how, "as the scope"), ""
	was := e.ledger(e.personal)
	for _, text := range []string{c.had(), c.has("0")} { // that is new to the scope, where a look came between
		if was.Files[c.at()] == sha256Hex([]byte(text)) {
			want = text
		}
	}
	fault := func(step, p string) error {
		if e.run.at == "" || hit || step != e.run.at || slices.Contains(ofAPath, step) && p != c.at() {
			return nil
		}
		hit = true
		if saves {
			s := e.was[c.id]
			switch s.saved, s.replaced = true, step == "stage" || step == "commit"; {
			case as && want == "":
				_ = os.Remove(e.in(c.at()))
			case as:
				saveByRename(e.t, e.in(c.at()), want)
			default:
				saveByRename(e.t, e.in(c.at()), c.has("s"))
			}
		}
		switch {
		case stops:
			panic(crash{})
		case saves && !strings.Contains(e.run.how, "fails"):
			return nil
		}
		return errors.New("the disk said no")
	}
	among := []pairCell{c}
	if all {
		among = e.cells
	}
	for _, c := range among {
		s := e.was[c.id]
		s.identities[0], _ = os.Lstat(e.in(c.at()))
		s.identities[1], _ = os.Lstat(e.in(c.by()))
	}
	var added Added
	var err error
	run := func() {
		_, err = e.commanded(fault, func(d *desk) (err error) {
			switch e.run.does {
			case "all":
				added, err = d.add(nil, true)
			case "add":
				added, err = d.add([]string{c.at(), c.alone()}, false)
			default:
				_, conflicting := d.l.Conflicts[c.at()]
				_, err = d.resolve(context.Background(), c.at(), e.run.does == "mine", conflicting, d.l.marks(c.at()))
			}
			return err
		})
	}
	if e.run.does == "theirs" {
		run() // what it takes away is judged below, by what it says
	} else {
		e.step(e.run.does+" "+c.at(), run)
	}
	stopped, now := err != nil && err.Error() == "stopped", e.ledger(e.personal)
	for i, p := range added.Paths {
		added.Paths[i] = strings.TrimSuffix(p, "/")
	}
	for _, c := range among {
		s, p := e.was[c.id], c.at()
		switch {
		case stopped: // it said nothing: what the record has is so
			s.done = wordOf(was, p) != 0 && !now.undecided(p)
			if e.run.does == "theirs" { // or the file is what was asked for, and the record is to follow
				s.taken = s.done || fileHoldsOrNone(e.path("personal"), p) == want || s.saved && !s.replaced
				s.done = s.done || s.taken && wordOf(was, p) == 0
			}
			s.all, s.alone = all && was.Held[c.heldAs()] && !now.Held[c.heldAs()], was.Held[c.alone()] && !now.Held[c.alone()]
		case strings.HasPrefix(e.run.does, "a"):
			s.done, s.all, s.alone = slices.Contains(added.Paths, p), slices.Contains(added.Paths, c.heldAs()), slices.Contains(added.Paths, c.alone())
		default:
			s.done = err == nil
		}
		if e.run.does == "add" && s.done != s.alone {
			e.t.Errorf("%+v: half of it is done: %s %v, %s %v; it says %+v, %v", c, p, s.done, c.alone(), s.alone, added, err)
		}
		if e.run.does == "theirs" && !stopped {
			s.taken = s.done
		}
		if e.run.does == "theirs" {
			there := map[string]bool{fileHoldsOrNone(e.path("personal"), p): true} // the path, "" for no file
			if s.done && !stopped && (now.undecided(p) || !there[want] && !there[c.has("s")]) {
				e.t.Errorf("%+v: it is done, and the record says %04b, the path holds %v", c, wordOf(now, p), there)
			}
			for _, text := range filesBelow(e.t, e.path("personal")) {
				there[text] = there[text] || text != want && (!s.done || stopped) // else only at the path: elsewhere nobody is told of it
			}
			if !s.taken && !s.replaced && !there[c.has("0")] && (want == "" || !there[want]) || hit && saves && !as && !there[c.has("s")] {
				e.t.Errorf("%+v: what was at the path, or was saved there meanwhile, is nowhere, and the command says %v", c, err)
			}
		}
		if err == nil || stopped || s.done {
			continue
		}
		// It says that it did not do it. (A --theirs may have put the scope's file there, and
		// what was begun is ended: then the path is marked, whatever the record said of it.)
		for i, name := range []string{p, c.by()} {
			saved := hit && saves && name == p
			id, _ := os.Lstat(e.in(name))
			if same := id == nil && s.identities[i] == nil || id != nil && s.identities[i] != nil && os.SameFile(id, s.identities[i]); !same && !saved && !s.all && (e.run.does != "theirs" || name != p) {
				e.t.Errorf("%+v: %s is another file, and the command says %v", c, name, err)
			}
			a, b := wordOf(was, name), wordOf(now, name)
			// (What is there and waits by another's name has a word of its own by now.)
			if a != b && !(a == 0 && b == saysHeld && (c.other == "another case" || c.other == "listed late")) && !((saved || e.run.does == "theirs" && name == p) && b == a&^saysLook|saysApp) && !(all && s.all) {
				e.t.Errorf("%+v: the record said %04b of %s, and says %04b; the command says %v", c, a, name, b, err)
			}
		}
		if !s.alone && !now.Held[c.alone()] {
			e.t.Errorf("%+v: %s is let go of, and the command says %+v, %v", c, c.alone(), added, err)
		}
	}
	e.marked(now)
}

// revision is what another PC publishes, and a look that applies it, with the fault of the
// run at one of the paths.
func (e *pairs) revision(r *rand.Rand) {
	e.t.Helper()
	next := map[string]string{"z.md": "z2\n"}
	for _, c := range e.cells {
		if c.o&saysLook != 0 {
			next[c.by()] = c.had()
		}
		if e.run.does == "changes the path" {
			next[c.at()] = strings.TrimSuffix(c.had(), "7\n") + "PEER\n"
		}
	}
	e.plane.publish(e.personal, next)
	hit, n := e.run.at == "", r.IntN(8)
	e.syncer.fault = func(step, p string) error {
		if hit || step != e.run.at {
			return nil
		}
		if n--; n >= 0 && p != "z.md" && slices.Contains(ofAPath, step) {
			return nil
		}
		if hit = true; e.run.how == "stops" {
			panic(crash{})
		}
		return errors.New("the disk said no")
	}
	e.step("the revision", func() {
		defer func() {
			if r := recover(); r != nil {
				if _, ours := r.(crash); !ours {
					panic(r)
				}
				e.restart()
			}
		}()
		_ = e.once()
	})
	e.syncer.fault = nil
}

// goesOn is what the user does with c next.
func (e *pairs) goesOn(c pairCell) {
	e.t.Helper()
	l, at := e.ledger(e.personal), e.in(c.at())
	if e.was[c.id].then = wordOf(l, c.at()); l.waits(c.at()) {
		e.was[c.id].then |= saysApp
	}
	file, err := os.Lstat(at)
	other, oerr := os.Lstat(e.in(c.by()))
	e.was[c.id].apart = err == nil && (oerr != nil || !os.SameFile(file, other))
	e.was[c.id].wrote = e.run.next == "save" || e.run.next == "put back" || e.run.next == "edit" && err == nil || e.run.next == "edit the other name" && c.other != "none"
	switch {
	case e.run.next == "rename" && err == nil:
		s := e.was[c.id]
		s.moved, s.another = fileHolds(e.t, at), c.p == 0 && c.other != "none" && !s.apart && !e.looked
		e.does(renamed(c.at(), c.to()))
	case e.run.next == "edit" && err == nil:
		e.write("personal/"+c.at(), c.has("p"))
	case e.run.next == "save":
		saveByRename(e.t, at, c.has("p"))
	case e.run.next == "edit the other name" && c.other != "none":
		e.write("personal/"+c.by(), c.has("o"))
	case e.run.next == "put back" && c.agreed:
		saveByRename(e.t, at, c.had())
	case e.run.next == "put back":
		_ = os.Remove(at)
	}
}

func (e *pairs) goesThrough(r *rand.Rand) {
	switch e.run.does {
	case "", "changes the path", "takes the path":
		if e.run.does != "" {
			e.revision(r)
		}
		for _, c := range e.cells {
			e.goesOn(c)
		}
	case "all":
		i := slices.IndexFunc(e.cells, func(c pairCell) bool { return wordOf(e.before, c.at()) == saysHeld && c.other != "none" })
		e.command(e.cells[max(i, 0)], true)
		for _, c := range e.cells {
			e.goesOn(c)
		}
	default:
		var left []int
		for i, c := range e.cells {
			e.command(c, false)
			e.goesOn(c)
			if e.journalLeft(e.personal) {
				left = append(left, i)
				e.look("the look after it")
			}
		}
		if last := len(e.cells) - 1; os.Getenv("AEOS_PAIRS") == "all" && left != nil && (left[0] == 0 || slices.Contains(left, last) != (e.cells[last].id < "500")) {
			e.t.Errorf("the journal was left at %d of %d paths: not the orders scopesFor is to give", left, last+1)
		}
	}
	if e.run.start {
		e.starts()
	}
	for i := range 6 {
		e.look(fmt.Sprintf("look %d", i+1))
	}
	if e.journalLeft(e.personal) {
		e.t.Error("the journal is left")
	}
	e.judge()
	for _, fault := range e.found {
		e.t.Error(fault)
	}
}

const wentAlone = "the file is gone for the other PCs without a word"

// nowhere says that the revision's file that was at c's path has no name any more on this PC.
func (e *pairs) nowhere(c pairCell) bool {
	if e.was[c.id].published == nil {
		return false
	}
	info, err := e.was[c.id].published.Stat()
	must23(e.t, err)
	return info.Sys().(*syscall.Stat_t).Nlink == 0
}

func (e *pairs) fault(format string, args ...any) {
	e.found = append(e.found, fmt.Sprintf(format, args...))
}

// judge holds what went out against what the user asked for.
func (e *pairs) judge() {
	sent, gone := map[string][]string{}, map[string]bool{} // where each first line went; which paths a revision has no more
	at := map[string][]string{}                            // what each path had
	had, l := map[string]string{}, e.ledger(e.personal)
	for i := range e.plane.published {
		files := e.plane.sentFiles(e.t, i)
		for p, text := range files {
			line, _, _ := strings.Cut(text, "\n")
			at[p] = append(at[p], text)
			if sent[line] = append(sent[line], p); strings.HasPrefix(line, "S") && text != had[p] && e.before.Held[p] && l.Held[p] {
				e.fault("%s was held before and is held now, and %q went out at it", p, line) // whatever was said of another name
			}
		}
		had = files
		for _, c := range e.cells {
			if _, there := files[c.at()]; !there {
				gone[c.id] = true
			}
		}
	}
	revisions := strings.HasSuffix(e.run.does, " the path")
	for _, c := range e.cells {
		s := e.was[c.id]
		linked, was, by := c.other != "none", wordOf(e.before, c.at()), wordOf(e.before, c.by())
		// Nobody waits: neither the path nor another name of its file.
		free := was == 0 && (!linked || c.other == "" && by == 0)
		asked := s.done && e.run.does != "theirs"
		for what, goes := range map[string]bool{
			// What was there. A name is held or marked, and not the file: moved to another one
			// it is as any (ADR-016 decision 2; ADR-037, the boundary of a mark).
			"0": free || asked || s.all || !linked && e.run.next == "rename",
			// What the user saves at the path afterwards.
			"p": free || s.done || s.then == 0 && (e.run.next == "save" || s.apart || s.all),
			// What is written by the other name.
			"o": free || s.all,
			// What is saved in the instant of a command that fails for it. Before anything was
			// moved that is a save as any, of a file of its own by then.
			"s": s.done || e.run.next == "rename" || s.replaced && was == 0,
		} {
			if got := sent["S"+c.id+"."+what]; len(got) > 0 && !goes {
				e.fault("%+v: S%s.%s went out unasked at %v; the record said %04b of the path and %04b of the other name, then %04b, and it was done %v; now held %v, marked %v",
					c, c.id, what, got, was, by, s.then, s.done, l.Held[c.at()], l.marks(c.at()))
			}
		}
		if got := sent["E"+c.id]; len(got) > 0 != s.alone {
			e.fault("%+v: %s went out at %v, and was added %v", c, c.alone(), got, s.alone)
		}
		if e.run.next == "" && !revisions && !s.saved && (asked || free && e.run.does != "theirs" && e.run.how == "") && len(sent["S"+c.id+".0"]) == 0 {
			e.fault("%+v: S%s.0 did not go out, and nothing is to keep it: %q, held %v, marked %v", c, c.id, l.Why[c.at()], l.Held[c.at()], l.marks(c.at()))
		}
		// It went with what was moved from there. Or its user removed the revision's file itself, which has no name any more, and
		// that is a removal: "지운 것은 삭제로 올라가 모든 PC에서 지워진다" (ADR-016, decision 1). That alone does not do: a file that
		// its user saved there by a rename and moved leaves none either, and it is to go with its removal. So what was moved has
		// to be the file of the other name, and no look saw it at the path, and no start came before a look saw it gone, for then
		// the Worker asks.
		renamed, removed := s.moved != "" && slices.Contains(at[c.to()], s.moved), e.nowhere(c) && s.another
		if c.agreed && !s.done && !renamed && !removed && e.run.does != "takes the path" && gone[c.id] {
			e.fault("%+v: %s", c, wentAlone)
		}
		// A conflict that no word ended is at an end where this PC and the revision agree.
		here := fileHoldsOrNone(e.path("personal"), c.at())
		if was&saysConflict != 0 && !s.done && !s.all && wordOf(l, c.at())&saysConflict == 0 {
			if here == "" && l.Files[c.at()] != "" || here != "" && l.Files[c.at()] != sha256Hex([]byte(here)) {
				e.fault("%+v: the path is in conflict no more without a word, and holds %q", c, here)
			}
		}
		// What waits by the other name waits still, and so does what is at the path, but for the file of another PC that was put
		// there when its user had moved or removed it.
		if now := wordOf(l, c.by()); linked && !s.all && by&^now != 0 {
			e.fault("%+v: the record said %04b of the other name, and says %04b", c, by, now)
		}
		if here != "" && was&saysHeld != 0 && !s.done && !strings.HasSuffix(here, "PEER\n") && wordOf(l, c.at()) == 0 {
			e.fault("%+v: the path waits no more, and nobody said so", c)
		}
	}
}
