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

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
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

// holdsBack says whether the name p, of something that is there, is held back in l:
// it waits for the user (waits), or it is held. In a held directory each name the
// survey comes by has a word of its own; what lies too deep for it has that of the
// directory. It is the one question of who keeps a file from going out (whoWaits) and
// of where a file went that is gone from its path (survey).
func (l ledger) holdsBack(p string) bool {
	if l.Held[p] || l.waits(p) {
		return true
	}
	if strings.Count(p, "/") < configspec.MaxDepth {
		return false
	}
	for at := range l.Held {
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

// taken says whether something of the user's waits by the name p, held or in conflict with
// its removal: nothing of a revision is put at p before a look said where that is (plan).
func (l ledger) taken(p string) bool {
	_, conflicting := l.Conflicts[p]
	_, platform := l.Files[p]
	return l.Held[p] || conflicting && !platform
}

// elsewhere says why nobody can say what is let go of with the name p, which is held, ""
// where one can. files, dirs and shut are the names on the disk (tree.names). What waits by
// p may be in a directory that cannot be listed, or has its name in another case, and no
// look has said so yet: the Worker published that as a new file, which nobody named.
func (l ledger) elsewhere(p string, files, dirs map[string]bool, shut map[string]error) string {
	if at := mayBeIn(shut, p); at != "" {
		return "what waits by this name may be in " + at + ", which cannot be listed"
	}
	next := l
	next.Held = maps.Clone(l.Held)
	next.goesOver(files, dirs, func(_, _ string) bool { return false })
	for _, q := range slices.Sorted(maps.Keys(next.Held)) {
		_, conflicting := l.Conflicts[q] // has a word of its own, as what is marked
		if !l.Held[q] && l.Why[q] == "" && !conflicting && !l.marks(q) && covers(p, q) && !strings.HasPrefix(q, p+"/") {
			return q + " is there, and may be what waits by this name: let the Worker look at it, then see 'config status'"
		}
	}
	return ""
}

// goesOver has the record say of what is there now what it says of a name that is held,
// or in conflict with its removal from the scope, and is not there as itself any more:
// what was there has its name in another case now (ADR-016 decision 6; ADR-037 item 17),
// also where a revision has a file for the name since (Codex R16-M3), or
// the name is a directory that could not be listed before. Nobody asked to publish
// that. All that is there, under that name in any case or below it, is held but for the
// files of the revision (Codex round 14, R15-H4). The name itself then says nothing more,
// and that the look decides, which ends a hold where it could see that (survey); but for
// a directory at that very name, which stays held, as behind anything else that stands
// there: what waits may come back (a branch with a directory of that name, and back).
// What the first look that listed the directory found in it has a word of its own from
// then on, and what comes later is as any new file (whyCase).
//
// With something at the name itself, what else is there in another case is held too, unless
// distinct says that it is another file than the one that waits: the user may have given
// that one the other case, and put another at the name before any look (review round 22).
//
// files are the names of what is no directory, dirs the directories that were listed. It
// is written down by the look alone, together with what it means for the files that are
// gone (wentTo): a record that said first that a name waits, and was stopped there, let the
// removal of the file that was moved to it go out as if it had waited before (M21-1).
func (l *ledger) goesOver(files, dirs map[string]bool, distinct func(p, q string) bool) (changed bool) {
	names := maps.Clone(l.Held)
	for p := range l.Conflicts {
		if _, platform := l.Files[p]; !platform {
			if names == nil {
				names = map[string]bool{}
			}
			names[p] = true
		}
	}
	by := map[string][]string{} // those that say anything, by all their spellings
	for p := range names {
		if !dirs[p] || l.Held[p] && l.Why[p] != whyCase {
			by[fold(p)] = append(by[fold(p)], p)
		}
	}
	if len(by) == 0 {
		return false
	}
	there := func(p string) bool {
		_, platform := l.Files[p]
		_, any := files[p]
		return any && !platform
	}
	var over []string
	for q := range files {
		if _, platform := l.Files[q]; platform {
			continue
		}
		for _, at := range append(levels(q), q) {
			for _, p := range by[fold(at)] {
				if !there(p) || p != q && !distinct(p, q) {
					over = append(over, q)
				}
			}
		}
	}
	for q := range dirs {
		for _, p := range by[fold(q)] {
			if l.Held[p] && !there(p) && p != q {
				over = append(over, q)
			}
		}
	}
	for _, q := range over {
		if l.Held == nil {
			l.Held = map[string]bool{}
		}
		if !l.Held[q] {
			l.Held[q], changed = true, true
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
	if l.Why[p] == whyUnsafe {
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
	return t.plan(applied, target, own, unplaced, l.waits, l.marks, l.taken)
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
