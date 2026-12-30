package configsync

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// A path that waits for the user (ledger.Uncertain: ADR-037 A 2, owner
// decision 28) is held by everything that reads the record. Nothing is
// sent from it, planned for it or put at it, and every status of its scope
// shows it, until the user resolves it.
//
// This file is where the record is asked about it. Round 4 had each
// consumer read ledger.Uncertain for itself, and the ones that did not
// (the sending of a proposal again, the status) were the findings of the
// fourth review. Now:
//
//   - waits is the one question "does this path wait";
//   - what is sent leaves by offer, which sends nothing for a path that
//     waits, and is the only caller of Source.Publish;
//   - what is planned is planned by planFor, the only caller of tree.plan;
//   - what is put in place by the Syncer passes noneWaits first (change,
//     put); the command that resolves a path is the user's decision and
//     the only way past it;
//   - what is shown is shown (the status: every mark) and reportable (the
//     report: what its contract can say).
//
// TestR5S2TheRecordIsAskedInOnePlace holds the rest of the package to
// that: a consumer that is added and reads the map for itself fails it.

// waits says whether the path p waits for the user in l: it is marked, or
// a path above it is. What stands at a marked path may be a directory, and
// nobody proved what is in it (one somebody put where the Worker's staged
// file was, or at the path in the instant of a move: Codex R9-H1, R9-H2):
// nothing below a marked path is published, and nothing is put there,
// until the user resolves the path.
//
// A mark is by path, and a path is compared as a file system that
// ignores case compares it (covers): a marked directory renamed to
// another spelling of its name, or below a directory so renamed, is at
// the marked path still (Codex round 10, R9-H1: compared as a string,
// what was in it was published under the other spelling). One renamed to
// another name is at another path: what is in it is a change there like
// any other (ADR-037, the boundary of a mark).
func (l ledger) waits(p string) bool {
	for at := range l.Uncertain {
		if covers(at, p) {
			return true
		}
	}
	return false
}

// undecided says whether the record says of the path p itself, by whatever word of it,
// that it waits: held, in conflict or marked. A command that lets go of a path takes
// all of that out of the record (add, settled), so that one that made the path a file of
// its own is told as done by the record alone (journal.ended).
func (l ledger) undecided(p string) bool {
	_, conflicting := l.Conflicts[p]
	return l.Held[p] || conflicting || l.marks(p)
}

// inPlace says that p is a file of the revision that was put here: what is at that name is
// that file, whatever its user made of it.
func (l ledger) inPlace(p string) bool {
	_, platform := l.Files[p]
	return platform && !l.Unplaced[p]
}

// speaks says whether p is a name by which something waits that nobody agreed to send: held,
// marked, or in conflict where no revision had what is here, or another PC removed it. A
// conflict of two changes of one file is none: that is a file of the scope, and renamed to
// another case it is as any other that is (the old name is resolved, and the whole goes).
func (l ledger) speaks(p string) bool {
	c, conflicting := l.Conflicts[p]
	_, platform := l.Files[p]
	return l.Held[p] || l.marks(p) || conflicting && (!platform || c.Base == absent)
}

// words are the names that speak in a record (speaks), by what they are but for their case.
// Such a word is said of its name in every case, and of all that is below it: a revision holds
// one of those names at most, and which of them what waits has by now, nobody can say (review
// round 23). Not of what is in the directory of that very name once a look has listed it
// (listed): all that was in it has a word of its own since, and what comes later is as any new
// file (ADR-016, 2026-12-28, 4).
type words struct {
	names  map[string][]string
	listed map[string]bool
}

func (l ledger) words() words {
	out := words{map[string][]string{}, map[string]bool{}}
	for _, names := range []map[string]bool{l.Held, keys(l.Conflicts), l.waiting()} {
		for _, p := range slices.Sorted(maps.Keys(names)) {
			if !l.speaks(p) {
				continue
			}
			out.names[fold(p)] = append(out.names[fold(p)], p)
			out.listed[p] = !l.marks(p) && l.Why[p] == whyCase
		}
	}
	return out
}

// over is a name, but p itself, by which what is at p waits, "" for none.
func (w words) over(p string) string {
	if len(w.names) == 0 {
		return ""
	}
	for _, at := range append(levels(p), p) {
		for _, other := range w.names[fold(at)] {
			if other != p && !(other == at && w.listed[other]) {
				return other
			}
		}
	}
	return ""
}

// inOtherCases are the names that speak of p and are another case of it, or of a directory it
// is in: not those that p is below by that very name.
func (w words) inOtherCases(p string) (names []string) {
	for _, at := range append(levels(p), p) {
		for _, other := range w.names[fold(at)] {
			if other != at {
				names = append(names, other)
			}
		}
	}
	return names
}

// emptyWhenMarked says that p is marked and that nothing was there when that was said, or when
// it was last looked at (Mine): then what waits by that name is no file that was there.
func (l ledger) emptyWhenMarked(p string) bool {
	c, marked := l.Uncertain[p]
	return marked && c.Mine == absent
}

// holding says of a name of what is there whether that waits in l: by a word of its own,
// or by one of another name (words), but for a file of the revision in its place, which
// waits by another's only below a mark. It is the one question of who keeps a file from
// going out (survey, whoWaits), of where a file went that is gone from its path (survey), and
// of where nothing of a revision is put (plan).
func (l ledger) holding() func(p string) bool {
	w := l.words()
	return func(p string) bool { return l.speaks(p) || l.waits(p) || !l.inPlace(p) && w.over(p) != "" }
}

// keptOut is the name that waits and for which the revision's file p is not put here, "" for none.
func (l ledger) keptOut(p string) string {
	if !l.Unplaced[p] {
		return ""
	}
	return l.words().over(p)
}

// notPut is why a file of the revision is not here: something else waits by its name in
// another case, or by that of a directory above it. nil says nothing of the kind.
func (l ledger) notPut(p string) error {
	other := l.keptOut(p)
	if other == "" {
		return nil
	}
	return fmt.Errorf("configsync: the configuration has a file %s, which is not here: it is not put while %s waits, which is the same name but for its case, or a directory it would be in. Move %s out of the directory, and the Worker puts it at its next look", p, other, other)
}

// hold has the file at p wait for its user's word ('config add'). What the last look said of
// the name was said of something else, or of nothing there: a name that is held and has no
// reason (Why) is one that no survey has found held yet.
func (l *ledger) hold(p string) {
	if l.Held[p] {
		return
	}
	if l.Held == nil {
		l.Held = map[string]bool{}
	}
	l.Held[p] = true
	delete(l.Why, p)
}

// heldAnew says that p is held and that no survey has found it held yet (hold): a command or
// the application of a revision held it, and what is there no look has seen. Of a marked name
// the record keeps no reason.
func (l ledger) heldAnew(p string) bool { return l.Held[p] && !l.marks(p) && l.Why[p] == "" }

// goesOver gives everything that is there and waits by another name's word one of its own:
// it is held. files are the names of what is no directory, dirs the directories that were
// listed. A directory has one where nothing is at the name any more by which it waits: it may
// have been renamed. alias are names whose own file is there, under another case: the volume
// takes the two for one, and there is no other file (tree.aliases).
func (l *ledger) goesOver(files, dirs, alias map[string]bool) (changed bool) {
	w := l.words()
	for p := range alias {
		w.names[fold(p)] = slices.DeleteFunc(w.names[fold(p)], func(q string) bool { return q == p })
	}
	hold := func(q string) { // (what is below a marked path is named with that)
		if !l.undecided(q) && !slices.ContainsFunc(levels(q), l.marks) {
			l.hold(q)
			changed = true
		}
	}
	for q := range files {
		if !l.inPlace(q) && w.over(q) != "" {
			hold(q)
		}
	}
	for q := range dirs {
		if slices.ContainsFunc(w.names[fold(q)], func(p string) bool { _, file := files[p]; return p != q && !file && !dirs[p] }) {
			hold(q)
		}
	}
	return changed
}

// covers says whether the path p is the path at or is below it, under any
// spelling that differs in case only (fold).
func covers(at, p string) bool {
	for _, a := range at {
		q, size := utf8.DecodeRuneInString(p)
		if size == 0 || foldLetter(q) != foldLetter(a) {
			return false
		}
		p = p[size:]
	}
	return p == "" || p[0] == '/'
}

// fold is name as every name that differs from it in case only folds: the
// one comparison by case there is here. Names of a revision are ASCII
// (configspec.PathChar), and for them it is the one configspec makes
// (configspec.CaseConflicts); names here need not be, and the other case of
// a letter of ASCII can lie outside it, in more bytes (U+212A of "k",
// U+017F of "s").
func fold(name string) string { return strings.Map(foldLetter, name) }

// foldLetter is the first of the letters that r differs from in case only
// (as strings.EqualFold has it), or r.
func foldLetter(r rune) rune {
	first := r
	for o := unicode.SimpleFold(r); o != r; o = unicode.SimpleFold(o) {
		first = min(first, o)
	}
	return first
}

// marks says whether the path p itself is marked in l: what a command
// resolves.
func (l ledger) marks(p string) bool {
	_, marked := l.Uncertain[p]
	return marked
}

// lastFound is what the Worker's last look found at the path p, which waits
// for the user in l or is in conflict there: what the status shows of it, and
// the user decides by (sees, seesWaiting, survey). It is unsafe where the
// look could not read the file: a conflict then still has what was read
// before, and the status does not show that as what is there.
func (l ledger) lastFound(p string) string {
	if c, waits := l.Uncertain[p]; waits {
		return c.Mine
	}
	if why := l.Why[p]; why == whyUnsafe || why == whyCase { // the latter: a directory is there
		return unsafe
	}
	return l.Conflicts[p].Mine
}

// settled ends what l holds of the path p as waiting for a decision, once
// the user decided it ('config resolve'): from now on the path is the
// user's as it is (--mine), or the revision's as the command put it
// (--theirs), and the next look takes it so. It is the one place that says
// what a resolution clears: the conflict, the mark, that the path is held, for
// this is the user's whole word on it (R18-H2), what the last look said of it, and that the
// revision's file is still to be written there (Unplaced: left, the survey
// took the user's file for a conflict again, or wrote the revision's file
// where the user removed it: Codex R5-H8).
func (l *ledger) settled(p string) {
	delete(l.Held, p)
	delete(l.Conflicts, p)
	delete(l.Uncertain, p)
	delete(l.Unplaced, p)
	delete(l.Why, p)
}

// waiting returns the paths that wait for the user in l.
func (l ledger) waiting() map[string]bool { return keys(l.Uncertain) }

// waitingAmong returns the paths of changes that wait for the user in l,
// sorted.
func (l ledger) waitingAmong(changes map[string]string) []string {
	var out []string
	for p := range changes {
		if l.waits(p) {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

// errWaits is why nothing is sent or put for a path that waits for the
// user. No consumer is meant to come by it: each leaves such a path out
// before (survey, plan, place, publish). It is what stops one that did
// not.
type errWaits struct {
	doing string
	n     int
}

func (e *errWaits) Error() string {
	return fmt.Sprintf("configsync: %s: %d path(s) wait for the user (config resolve)", e.doing, e.n)
}

// noneWaits is nil when none of paths waits for the user in l, and
// errWaits when one does: doing says what was about to be done there.
func (l ledger) noneWaits(doing string, paths ...string) error {
	n := 0
	for _, p := range paths {
		if l.waits(p) {
			n++
		}
	}
	if n > 0 {
		return &errWaits{doing: doing, n: n}
	}
	return nil
}

// pathsOf returns the paths of changes.
func pathsOf(changes []change) []string {
	out := make([]string, 0, len(changes))
	for _, c := range changes {
		out = append(out, c.Path)
	}
	return out
}

// offer sends bundle, a commit that changes the paths of changes on the
// revision l follows, to become the next revision of the scope. It is the
// one place a Syncer sends content, whichever way it came to (a proposal
// built now, or one sent before and sent again), and it sends none for a
// path that waits for the user (ADR-037 I3; owner decision 28: such a
// path is not published by itself).
func (s *Syncer) offer(ctx context.Context, l *ledger, changes map[string]string, bundle []byte) (Published, error) {
	if err := l.noneWaits("send changes", pathsIn(changes)...); err != nil {
		return Published{}, err
	}
	return s.o.Source.Publish(ctx, l.ScopeID, l.RevisionID, bundle)
}

func pathsIn(changes map[string]string) []string {
	out := make([]string, 0, len(changes))
	for p := range changes {
		out = append(out, p)
	}
	return out
}

// planFor is tree.plan for the record l: the directory against applied and
// target, the paths that wait for the user in l left as they are. It is
// the one way a Syncer plans.
func (t tree) planFor(l ledger, applied, target map[string]string, own bool, unplaced map[string]bool) (outcome, error) {
	return t.plan(applied, target, own, unplaced, l.waits, l.marks, l.holding())
}

// sees records what each path that waits for the user holds at this look,
// and where: found is what the look found by path (the SHA-256 of a file,
// absent, unsafe), in the directory in (tree.self of the tree it read
// through). The mark stays whatever that is (but for one of a look's own: nothingToAsk);
// what it says the path holds, and in which directory, is what the status, the
// report and resolve go by (shown, reportable, foundHere), so that they say what
// is there now and not what was there when the path was marked (binding
// invariant 3).
// It says whether l is another than before.
func (l *ledger) sees(found map[string]string, in string) (changed bool) {
	for p, c := range l.Uncertain {
		if now := found[p]; c.Mine != now || c.In != in {
			c.Mine, c.In = now, in
			l.Uncertain[p] = c
			changed = true
		}
	}
	return changed
}

// ofLook says that the mark c is one a look made itself (survey, takenElsewhere), of a
// path of which something would have gone out that is not to: it says so by the
// revision's own content on both sides. One that an application or a command left is
// between two contents.
func (c conflict) ofLook() bool { return c.Base != absent && c.Base == c.Theirs }

// nothingToAsk ends the marks of a look that have become pointless, and says
// whether there was one. Where the path holds what the revision had again (found)
// there is nothing to send, and nobody has anything to decide. One that an
// application left waits for its user whatever the path holds (owner decision 28).
func (l *ledger) nothingToAsk(found map[string]string) (ended bool) {
	for p, c := range l.Uncertain {
		if c.ofLook() && c.Base == l.Files[p] && c.Base == found[p] {
			delete(l.Uncertain, p)
			ended = true
		}
	}
	return ended
}

// seesWaiting is sees for a scope whose directory no survey reads (the
// shared one): each path that waits is looked at by itself.
func (t tree) seesWaiting(l *ledger) (changed bool, err error) {
	if len(l.Uncertain) == 0 {
		return false, nil
	}
	in, err := t.self()
	if err != nil {
		return false, err
	}
	found := make(map[string]string, len(l.Uncertain))
	for p := range l.Uncertain {
		now, err := t.here(p)
		if err != nil {
			return false, err
		}
		found[p] = now
	}
	return l.sees(found, in), nil
}

// foundHere is nil when the path p, which waits for the user in l (waits),
// was found in the directory of t: what the record says p holds is of
// this directory, and resolve may act on it (binding invariant 4); else
// why it does not. Where the system gives no identity (self ""), the
// content check of resolve (asFound) is the only one.
func (t tree) foundHere(l ledger, p string, waits bool) error {
	if !waits {
		return nil
	}
	here, err := t.self()
	if err != nil || here == "" {
		return err
	}
	if l.Uncertain[p].In != here {
		return fmt.Errorf("configsync: %s was found in another directory than the one given now (another --sync-dir, the directory was made anew or remounted), or was not looked at since this Worker started: nothing is changed and the mark stays; run the Worker so that it looks at it, see 'config status', then try again", p)
	}
	return nil
}

// markUncertain records in l the paths that ended uncertain (ADR-037 A 2),
// at once and durably: in either kind of scope, no look publishes such a
// path, puts anything there or takes anything from it before the user
// resolves it. Each mark says, in the same save, the directory it was
// found in: t's, the tree whose placer concluded or whose recovery found
// it (binding invariant 3; Codex R7-H2).
func (t tree) markUncertain(u map[string]conflict, l *ledger, dir string) error {
	if len(u) == 0 {
		return nil
	}
	in, err := t.self()
	if err != nil {
		return err
	}
	l.mark(u, in)
	return l.save(dir)
}

// mark is markUncertain without the save, for a look that saves what it found
// before it does anything with it (survey): in is the directory it read. A path that
// an application marked keeps the two sides it was marked with: what comes to it
// afterwards is a command that failed, and that decides nothing. One that a look marked
// takes those of the command: from then on it needs its user's word (owner decision 28;
// R19-M1). So whichever came first, no look ends a mark that needs a word (nothingToAsk).
func (l *ledger) mark(u map[string]conflict, in string) {
	if l.Uncertain == nil {
		l.Uncertain = map[string]conflict{}
	}
	for p, c := range u {
		if before, already := l.Uncertain[p]; already && !before.ofLook() {
			c.Base, c.Theirs = before.Base, before.Theirs
		}
		c.In = in
		l.Uncertain[p] = c
	}
}

// UncertainPath is a path that waits for 'config resolve' because the
// Worker could not establish its state (ADR-037 A 2).
type UncertainPath struct {
	Path string
	// NoFile says the path held, at the Worker's last look, something
	// that is no plain file (a link, a directory, something that cannot
	// be read, another spelling of its name): its Conflict names no
	// content for this PC then.
	NoFile bool
}

// shown lists what waits for a decision in l, for a person: the conflicts
// (of the owner's own scope) and every path that waits for the user,
// whatever it holds (Claude R4-M2, Codex R4-M1: a mark that holds a path
// is always shown), sorted by path; and which of them are the latter.
// Mine is what the path held at the last look (sees), "" for no file and
// where it is no plain file; Theirs, what the revision followed has.
func (l ledger) shown() ([]Conflict, []UncertainPath) {
	if len(l.Conflicts) == 0 && len(l.Uncertain) == 0 {
		return nil, nil
	}
	var out []Conflict
	var waiting []UncertainPath
	if l.Kind == "user" {
		for p, c := range l.Conflicts {
			out = append(out, Conflict{Path: p, Base: c.Base, Mine: c.Mine, Theirs: c.Theirs})
		}
	}
	for p, c := range l.Uncertain {
		u := UncertainPath{Path: p, NoFile: c.Mine == unsafe}
		waiting = append(waiting, u)
		if _, also := l.Conflicts[p]; also && l.Kind == "user" {
			continue
		}
		mine := c.Mine
		if u.NoFile {
			mine = absent
		}
		out = append(out, Conflict{Path: p, Base: c.Base, Mine: mine, Theirs: l.Files[p]})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	sort.Slice(waiting, func(i, j int) bool { return waiting[i].Path < waiting[j].Path })
	return out, waiting
}

// reportable lists the paths that wait for the user in l as the report to
// the Control Plane can name them: its contract takes a conflict of two
// contents that differ, each a SHA-256 or none. A path that waits holding
// what the revision has, or something that is no plain file, is not in it
// (the status shows it: shown).
func (l ledger) reportable() []Conflict {
	var out []Conflict
	for p, c := range l.Uncertain {
		if _, also := l.Conflicts[p]; !also && c.Mine != l.Files[p] && c.Mine != unsafe {
			out = append(out, Conflict{Path: p, Base: c.Base, Mine: c.Mine, Theirs: l.Files[p]})
		}
	}
	return out
}

// scopeNames are the scopes as a command names them: the directories
// under the directory configuration is applied to.
func scopeNames() string {
	names := make([]string, 0, len(kindDirs))
	for _, name := range kindDirs {
		names = append(names, name)
	}
	sort.Strings(names)
	return strings.Join(names, " or ")
}
