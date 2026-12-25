package configsync

import (
	"context"
	"fmt"
	"sort"
	"strings"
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

// waits says whether the path p waits for the user in l.
func (l ledger) waits(p string) bool {
	_, waits := l.Uncertain[p]
	return waits
}

// lastFound says whether the path p, which waits for the user in l, holds
// now what the Worker's last look found there (sees, seesWaiting): what
// the status showed of it.
func (l ledger) lastFound(p, now string) bool {
	c, waits := l.Uncertain[p]
	return waits && c.Mine == now
}

// settled ends what l holds of the path p as waiting for a decision, once
// the user decided it ('config resolve'): from now on the path is the
// user's as it is (--mine), or the revision's as the command put it
// (--theirs), and the next look takes it so. It is the one place that says
// what a resolution clears: the conflict, the mark, and that the
// revision's file is still to be written there (Unplaced: left, the survey
// took the user's file for a conflict again, or wrote the revision's file
// where the user removed it: Codex R5-H8).
func (l *ledger) settled(p string) {
	delete(l.Conflicts, p)
	delete(l.Uncertain, p)
	delete(l.Unplaced, p)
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
	return t.plan(applied, target, own, unplaced, l.Uncertain)
}

// sees records what each path that waits for the user holds at this look:
// found is what the look found by path (the SHA-256 of a file, absent,
// unsafe). The mark stays whatever that is; what it says the path holds is
// what the status and the report show (shown, reportable), so that they
// say what is there now and not what was there when the path was marked.
// It says whether l is another than before.
func (l *ledger) sees(found map[string]string) (changed bool) {
	for p, c := range l.Uncertain {
		if now := found[p]; c.Mine != now {
			c.Mine = now
			l.Uncertain[p] = c
			changed = true
		}
	}
	return changed
}

// seesWaiting is sees for a scope whose directory no survey reads (the
// shared one): each path that waits is looked at by itself.
func (t tree) seesWaiting(l *ledger) (changed bool, err error) {
	if l.RevisionID == "" && len(l.Uncertain) == 0 {
		// A record that follows nothing and holds no mark has nothing
		// to bind, and is not written for it.
		return false, nil
	}
	if changed, err = t.bindTo(l); err != nil || len(l.Uncertain) == 0 {
		return changed, err
	}
	found := make(map[string]string, len(l.Uncertain))
	for p := range l.Uncertain {
		now, err := t.here(p)
		if err != nil {
			return false, err
		}
		found[p] = now
	}
	return l.sees(found) || changed, nil
}

// bindTo records in l that what its marks say a path holds is found in
// the directory of t (ledger.Bound). It is called where that is found
// (seesWaiting), so that the record names the directory the finding is
// of. It says whether l is another than before.
func (t tree) bindTo(l *ledger) (changed bool, err error) {
	id, err := t.identity(".")
	if err != nil {
		return false, err
	}
	if l.Bound == id {
		return false, nil
	}
	l.Bound = id
	return true, nil
}

// boundHere is nil when what l's marks say a path holds was found in the
// directory of t (bindTo); else why a command that acts on it does not.
// A record of the shared scope that names no directory yet names none of
// t either. One of the owner's own scope that names none is bound by the
// mark of its directory (openLocked) until a look records it.
func (t tree) boundHere(l ledger) error {
	if l.Bound == "" && l.Kind != "tenant" {
		return nil
	}
	id, err := t.identity(".")
	if err != nil {
		return err
	}
	if l.Bound == "" || id != l.Bound {
		return fmt.Errorf("configsync: the %s directory is not the one the Worker found its marks in at its last look (another --sync-dir, or the directory was made anew): nothing is changed and the marks stay; run the Worker so that it looks at it, see 'config status', then try again", kindDirs[l.Kind])
	}
	return nil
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
