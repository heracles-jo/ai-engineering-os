package configsync

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

// The directories on the way to a path (ADR-037 W1–W6, and "한 단계의 기록
// 규약"; A 7, I5). One rule, kept in this file and in tree.dirAt:
//
//   - W1, one judge (level, knows). Whether the directory at a level is
//     the one the Worker knows is said from the journal alone. A step
//     knows one directory at each level of its way: the one the Worker
//     looked at when it judged the change (step.Ways), changed, in the
//     order of the log, only by what the Worker did to that directory:
//     removed, the step knows the level gone; a directory made by the
//     Worker at a level the step knows gone is the one it knows then. A
//     level the step knows gone holds nothing of the Worker's (no move of
//     an application goes there; an undoing, which undoes that removal,
//     goes into what took its place). A level that is missing and that
//     the Worker did not remove was moved away by somebody else.
//   - W2, proof at the operation (way, tree.dirAt). Every move at a path,
//     and every read a conclusion is drawn from, is made through
//     directories opened one from the other and judged on their handles.
//   - W3. What a move did is concluded only from its two ends read so
//     (seen, in judged and after the moves that are not judged).
//   - W4, one reaction (unproven). A way that is not proven concludes
//     nothing: where nothing of the application is at the path, the move
//     is not made (apply.changed_meanwhile); where something is (a move
//     recorded, the Worker's file placed, a file taken out, a save to go
//     back), the step says so durably, nothing is moved, made or removed,
//     the journal and the staging directory stay, the path is marked, and
//     each later run proves again before it does anything there.
//   - W5, directories made and removed (makeWay, clearWay): only where W1
//     says, by tree.makeLevel and tree.removeLevel, through the proven
//     directory above. Each is told in the journal as an intent, on the
//     disk before the act, and as an outcome after it (dirEvent): what an
//     intent without an outcome did is read from the level itself by the
//     next operation there (settle). None is made or removed while the
//     log cannot be written.
//   - W6, what is not proven: a step of a journal written before the
//     directories were recorded (taken as they are, as that build did); a
//     system that gives no identity of a directory (every level is taken
//     as the Worker's); a system without directory handles (W2 by name,
//     right before the operation).
//
// What the identity is: device and inode where the system gives directory
// handles, the volume and file index on Windows; elsewhere none.

// The states of a dirEvent. Two are intents, on the disk before the act
// they tell of; two are facts, what the Worker did; dirNot says that the
// act of the intent before it was not made.
const (
	// dirMaking: a directory is about to be made at the name. On the disk
	// before the making. It tells no identity: the directory has none
	// before it is made. (A build before the ninth review made the
	// directory in the staging directory first and told its identity
	// here; so does no build now. Where the system gives no identity, W6,
	// there is none to tell.)
	dirMaking = "making"
	// dirMade: the directory ID has the name, and is of the Worker's own
	// making. On the disk before anything is moved into it.
	dirMade = "made"
	// dirRemoving: the directory ID at the name, seen empty, is about to
	// be removed. On the disk before the removal.
	dirRemoving = "removing"
	// dirRemoved: the Worker removed the directory ID.
	dirRemoved = "removed"
	// dirNot: the act of the intent before was not made; what was known
	// of the level before that intent holds again. After a removal not
	// made, on the disk before anything else is done through the level.
	dirNot = "not"
)

// dirEvent is one record of a directory of the scope in the protocol of
// its level (ADR-037 "한 단계의 기록 규약"): what the Worker is about to
// do to the directory ID at Path, or what it did. Records tell only what
// the Worker did: an act that failed adds no fact (dirNot).
//
// Made is how the builds before State said it (true: made; false:
// removed, written before the removal): such a record is read as that
// build read it.
type dirEvent struct {
	Path  string `json:"path"`
	ID    string `json:"id"`
	State string `json:"state,omitempty"`
	Made  bool   `json:"made,omitempty"`
}

// kind is the state of e, also of a record written before State was.
func (e dirEvent) kind() string {
	switch {
	case e.State != "":
		return e.State
	case e.Made:
		return dirMade
	}
	return dirRemoved
}

// levels are the directories on the way to at, the top first: "d" and
// "d/a" for "d/a/x.md"; none for a path at the top.
func levels(at string) []string {
	dir := path.Dir(at)
	if dir == "." {
		return nil
	}
	parts := strings.Split(dir, "/")
	out := make([]string, len(parts))
	for k := range parts {
		out[k] = strings.Join(parts[:k+1], "/")
	}
	return out
}

// wayLog is what the journal tells of one level, in order: the facts
// (made, removed), and the intent that has no outcome yet.
type wayLog struct {
	acts    []dirEvent
	pending *dirEvent
}

// wayOf reads what the journal tells of the directory at level.
func (p *placer) wayOf(level string) *wayLog {
	if p.ways == nil {
		p.ways = map[string]*wayLog{}
	}
	for ; p.waysN < len(p.j.Dirs); p.waysN++ {
		e := p.j.Dirs[p.waysN]
		w := p.ways[e.Path]
		if w == nil {
			w = &wayLog{}
			p.ways[e.Path] = w
		}
		switch e.kind() {
		case dirMaking, dirRemoving:
			w.pending = &e
		case dirMade, dirRemoved:
			w.acts, w.pending = append(w.acts, e), nil
		default:
			w.pending = nil
		}
	}
	if w := p.ways[level]; w != nil {
		return w
	}
	return &wayLog{}
}

// knows is what a step that looked at ways knows of the directory at
// level, the k-th on its way (W1): its identity, or that the Worker
// removed it and made none since (gone). ok is false for a level the step
// did not look at.
func (p *placer) knows(ways []string, k int, level string) (id string, gone, ok bool) {
	if k >= len(ways) {
		return "", false, false
	}
	id = ways[k]
	for _, e := range p.wayOf(level).acts {
		switch {
		case e.kind() == dirRemoved && !gone && e.ID == id:
			gone = true
		case e.kind() == dirMade && gone:
			id, gone = e.ID, false
		}
	}
	return id, gone, true
}

// madeHere says whether the last the Worker did at level was to make the
// directory id: it is of the Worker's own making, and still the level's.
func (p *placer) madeHere(level, id string) bool {
	w := p.wayOf(level)
	if w.pending != nil || len(w.acts) == 0 {
		return false
	}
	last := w.acts[len(w.acts)-1]
	return last.kind() == dirMade && last.ID == id
}

// settle concludes an intent of level that has no outcome in the journal
// (a stop came between the two, or the outcome was not on the disk yet),
// from what the level holds now: the directory id, or nothing (there
// false). A making that told no identity is concluded not made, whatever
// the name has now (where the system gives identities); one that told it,
// or of a system without identities, was made when the name has the
// directory. The directory of a removal that still has the name was not
// removed. A making concluded made and a removal concluded not made are
// on the disk before the caller goes on: what follows moves through the
// directory. The others say what the intent and the level say together
// already.
//
// The identity alone does not say that the name still has the directory
// of a removal: the system may have given it to one made since (ext4
// gives the inode number again). born is the evidence of time where the
// caller has it (the zero birth where it has none). A directory there
// that was made when the journal was there already, and not by the
// Worker, is not the one the removal was told of: that one is gone, the
// removal was made, and what is there took its place. (Concluded not
// removed, it would be refused right after as a directory made anew
// under the same identity, dated, and an ordinary stop would end with a
// path that waits for a person.) Where the evidence does not say so, the
// identity decides as before.
func (p *placer) settle(level, id string, there bool, born birth) error {
	e := p.wayOf(level).pending
	if e == nil || p.acting[level] {
		// (acting: the intent is this run's own, told for a batch, and
		// its act is the operation that goes through the level now.)
		return nil
	}
	// With no identity (W6), a directory at the name is the one.
	is := there && (id == e.ID || id == "" || e.ID == "")
	switch {
	case e.State == dirMaking && e.ID == "" && id != "":
		// The making tells no identity, and the system gives one: the
		// directory was made at its name, and the stop came before the
		// Worker read which one the name has. Nothing says the one there
		// now is of the Worker's making: it is not (it is used as any
		// directory found there, and the Worker does not remove it).
		return p.note(dirEvent{Path: level, State: dirNot}, false)
	case e.State == dirMaking && is:
		// Of a system that gives no identity, or of a build that made the
		// directory in the staging directory and told its identity.
		made := e.ID
		if made == "" {
			made = id
		}
		return p.note(dirEvent{Path: level, ID: made, State: dirMade}, true)
	case e.State == dirMaking:
		return p.note(dirEvent{Path: level, ID: e.ID, State: dirNot}, false)
	case is && !(id == e.ID && id != "" && p.madeSince(level, id, born)):
		return p.note(dirEvent{Path: level, ID: e.ID, State: dirNot}, true)
	}
	return p.note(dirEvent{Path: level, ID: e.ID, State: dirRemoved}, false)
}

// madeSince says that the directory id at level was made when the journal
// was there already, and not by the Worker (no record of its making):
// the evidence of time against its being a directory the journal was
// written of (errReborn). False where the file system does not say when
// it was made.
func (p *placer) madeSince(level, id string, born birth) bool {
	if !born.known || p.j.since.IsZero() || born.at.Before(p.j.since) {
		return false
	}
	for _, e := range p.wayOf(level).acts {
		if e.kind() == dirMade && e.ID == id {
			return false
		}
	}
	return true
}

// level is the one judge (W1), asked by tree.dirAt for each level it
// opens: whether what is at level, the k-th on the way to a path whose
// step is st, is what that step knows; id is the identity of the
// directory there, read on its handle, or nothing is there (there
// false); back for an undoing. nil: proven. fs.ErrNotExist: missing, and
// the Worker may make it (it removed the directory, or st is nil: the
// look that judges a change, which takes every level as it is; so does a
// step of a journal written before the directories were recorded, W6).
// errUnproven: not the one the step knows. Any other error is of the
// journal's log.
//
// The rows are the table of ADR-037 ("복구가 (log, disk)의 모든 쌍에서
// 결론짓는 것"); its test is TestWhatTheJournalAndTheDiskSayOfALevel.
func (p *placer) level(st *step, k int, level, id string, there, back bool) error {
	if err := p.settle(level, id, there, birth{}); err != nil {
		return err
	}
	if st == nil || len(st.Ways) == 0 {
		if !there {
			return fs.ErrNotExist
		}
		return nil
	}
	known, gone, ok := p.knows(st.Ways, k, level)
	switch {
	case !ok:
		return errUnproven
	case gone && !there:
		return fs.ErrNotExist
	case gone:
		// What took the place of the directory the Worker removed: an
		// undoing goes into it; no move of an application does.
		if back {
			return nil
		}
		return errUnproven
	case !there:
		// Moved away, or removed, by somebody else.
		return errUnproven
	case id == "" || id == known:
		return nil
	}
	return errUnproven
}

// dated is the evidence of time for a directory that level accepted by
// its identity (errReborn, errUndated in apply.go): the directory id at
// level, the k-th on the way of the step st, made at born. It is asked
// only where the identity is all that says the directory is the one the
// step knows: not of a look that takes the levels as they are, not of
// what took the place of a directory the Worker removed (an undoing goes
// into that whatever it is), and not of a directory this journal says
// the Worker made (it was made after the journal began, by the Worker).
// The reason is kept for what the step is told (unproven).
func (p *placer) dated(st *step, k int, level, id string, born birth) error {
	if st == nil || len(st.Ways) == 0 || id == "" {
		return nil
	}
	if _, gone, ok := p.knows(st.Ways, k, level); !ok || gone {
		return nil
	}
	switch {
	case p.madeSince(level, id, born):
		p.why = fmt.Errorf("%w: %s: %w", errUnproven, level, errReborn)
	case born.known && !p.j.since.IsZero(), !p.left:
		return nil
	default:
		for _, e := range p.wayOf(level).acts {
			if e.kind() == dirMade && e.ID == id {
				return nil
			}
		}
		p.why = fmt.Errorf("%w: %s: %w", errUnproven, level, errUndated)
	}
	return p.why
}

// way is the proof of the directories on the way to at, for the step st
// of the path (nil: the look that judges the change); back for an
// undoing. nil for a path at the top.
func (p *placer) way(at string, st *step, back bool) *way {
	dir := path.Dir(at)
	if dir == "." {
		return nil
	}
	return &way{dir: dir, at: func(k int, level, id string, there bool, born birth) error {
		if k == 0 {
			p.why = nil
		}
		// An intent a stop left is concluded with the evidence of time
		// too, before the level is judged (settle).
		if err := p.settle(level, id, there, born); err != nil {
			return err
		}
		if err := p.level(st, k, level, id, there, back); err != nil || !there {
			return err
		}
		return p.dated(st, k, level, id, born)
	}}
}

// goneFor says whether a directory on the way to at is one the step st
// knows gone: the Worker removed it and made none there since. Nothing of
// the Worker's is under it, and no move of the application was made
// through it: nothing is moved through a level before the record of its
// making is on the disk. What the levels hold is looked at first, so
// that an intent a stop left without its outcome is concluded (settle).
func (p *placer) goneFor(at string, st *step) (bool, error) {
	if st == nil || len(st.Ways) == 0 {
		return false, nil
	}
	err := p.via(at, st, false).reach(path.Dir(at))
	if p.broken != nil {
		return false, p.broken
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, errUnsafePath) {
		return false, err
	}
	for k, level := range levels(at) {
		if _, gone, ok := p.knows(st.Ways, k, level); ok && gone {
			return true, nil
		}
	}
	return false, nil
}

// via is the tree whose operations at the path at prove its way (W2).
func (p *placer) via(at string, st *step, back bool) tree {
	return p.t.through(p.way(at, st, back))
}

// backward says whether a move of the kind is an undoing's: it puts back
// what a path held, or takes the Worker's file out of it again.
func backward(kind string) bool {
	return kind == moveGive || kind == moveBack || kind == moveDraw
}

// looked reads the identity of each directory on the way to at, the top
// first, each on its handle: fs.ErrNotExist where one is missing,
// errUnsafePath where one is no directory.
func (p *placer) looked(at string) ([]string, error) {
	dir := path.Dir(at)
	if dir == "." {
		return nil, nil
	}
	var ids []string
	err := p.t.through(&way{dir: dir, at: func(k int, level, id string, there bool, born birth) error {
		if err := p.settle(level, id, there, born); err != nil {
			return err
		}
		if !there {
			return fs.ErrNotExist
		}
		ids = append(ids[:k], id)
		return nil
	}}).reach(dir)
	if err != nil {
		return nil, err
	}
	return ids, nil
}

// seen holds what the path at holds, read through its proven way (W2,
// W3): what a conclusion about the path is drawn from, and the first
// thing every undoing does at a path. A way that is not proven is the one
// reaction (unproven). A path that waited for its way, and whose way is
// proven now, goes on as its step stands: what is at the path and in the
// staging directory is then judged by identity and content as ever. (The
// mark the run that waited made in the record stays until the user
// resolves it.)
func (p *placer) seen(at string, st *step, back bool) (*pin, error) {
	h, err := p.via(at, st, back).pin(at)
	if errors.Is(err, errUnproven) {
		return nil, p.unproven(at, st)
	}
	if err == nil {
		st.Unproven = false
	}
	return h, err
}

// unproven is the one reaction to a way that is not proven (W4). Where
// nothing of the application is at the path, the move was not made, and
// the change is refused. Else the step says so, durably, before anything
// else: the path waits. Nothing there is concluded to be the user's, to be
// back, or to be occupied; nothing is moved, made or removed; the journal
// stays (unfinished) and the path is marked (uncertainties). Each later
// run reads the path through its way again (seen), and goes on only when
// the way is proven. A run that finds the path waiting as the journal
// says already adds nothing to the log: a path that waits costs one
// record, not one for each run that looks at it.
func (p *placer) unproven(at string, st *step) error {
	if st.state() == stateNone {
		return refuse("apply.changed_meanwhile")
	}
	st.Unproven = true
	if !p.told(at, st) {
		if err := p.rec(at, true); err != nil {
			return err
		}
	}
	if p.why != nil {
		return fmt.Errorf("configsync: %s waits: %w", at, p.why)
	}
	return fmt.Errorf("configsync: %s waits: %w", at, errUnproven)
}

// again proves the way of a path that waited (W4), where the application
// ended and nothing is undone: the directories a removal emptied go once
// the way is proven. Under a level the step knows gone there is nothing
// to prove: the Worker removed that directory itself.
func (p *placer) again(at string, st *step) error {
	gone, err := p.goneFor(at, st)
	if err != nil {
		return err
	}
	if !gone {
		h, err := p.seen(at, st, false)
		if err != nil {
			return err
		}
		h.close()
	}
	st.Unproven = false
	if err := p.rec(at, false); err != nil {
		return err
	}
	if st.state() == stateTaken && !gone {
		return p.cleared(at, st)
	}
	return nil
}

// note adds e to what the journal tells of the directories; durable, on
// the disk before the caller goes on. A record that cannot be written is
// not told (the placer is broken then: write).
func (p *placer) note(e dirEvent, durable bool) error {
	if p.log != nil {
		if err := p.write(e.Path, record{Way: &e}); err != nil {
			return err
		}
	}
	p.j.Dirs = append(p.j.Dirs, e)
	if p.log == nil || !durable {
		return nil
	}
	return p.sync()
}

// wayTries bounds how often a level is looked at again after somebody
// made it in the instant the Worker did.
const wayTries = 4

// makeWay has the directories on the way to at there, each the one the
// Worker knows (W1), making those that are missing where it may: for the
// look that judges a change (st nil), and where the Worker removed the
// directory itself. errUnproven where the way is not the Worker's. Each
// making is told before the directory gets its name, and that it got it
// right after, both on the disk before makeWay returns (W5): nothing is
// moved into a directory the journal does not durably tell as made. None
// is made while the log cannot be written.
func (p *placer) makeWay(at string, st *step, back bool) error {
	via := p.via(at, st, back)
	for _, level := range levels(at) {
		for try := 0; ; try++ {
			err := via.reach(level)
			if err == nil {
				break
			}
			if !errors.Is(err, fs.ErrNotExist) || try == wayTries {
				return err
			}
			if p.broken != nil {
				return p.broken
			}
			err = via.makeLevel(level,
				func() error {
					return p.note(dirEvent{Path: level, State: dirMaking}, true)
				},
				func(id string, made bool) error {
					if made {
						return p.note(dirEvent{Path: level, ID: id, State: dirMade}, true)
					}
					return p.note(dirEvent{Path: level, ID: id, State: dirNot}, false)
				})
			if p.broken != nil {
				return p.broken
			}
			// Somebody made one there in that instant: it is judged as
			// any directory found there.
			if err != nil && !errors.Is(err, fs.ErrExist) {
				return err
			}
		}
	}
	return nil
}

// makeWays makes the directories that are missing on the way to the paths
// ats, before the changes of a batch are judged (the look that judges a
// change takes every level as it is, as makeWay with no step does), a
// depth at a time, the top first: the makings of a depth are told, all of
// them on the disk by one flush; then each directory is made; then what
// came of each is told, on the disk by one flush before a directory is
// made in one of them, and before anything is moved into one. So W5 holds
// as in makeWay, and a revision that makes two thousand directories costs
// two flushes for each depth of a batch, not two for each directory.
//
// A stop between the two flushes leaves as many makings without an
// outcome as the depth had, some made and some not, and loses the
// outcomes written and not flushed: each is concluded where the level is
// next gone through (settle), as one is; the directories that were made
// stay behind empty, as one does.
//
// It only makes what is missing. A level that cannot be gone through or
// made for another reason is left to the change it is on the way of
// (prepare, by makeWay), which reacts as it always did. The error is of
// the journal's log, or of a making that failed: the application stops.
func (p *placer) makeWays(ats []string) error {
	for depth := 0; ; depth++ {
		var missing []string
		asked, deeper := map[string]bool{}, false
		for _, at := range ats {
			ls := levels(at)
			if depth >= len(ls) {
				continue
			}
			deeper = true
			level := ls[depth]
			if asked[level] {
				continue
			}
			asked[level] = true
			if err := p.via(at, nil, false).reach(level); errors.Is(err, fs.ErrNotExist) {
				missing = append(missing, level)
			}
		}
		if !deeper {
			return nil
		}
		if len(missing) == 0 {
			continue
		}
		for _, level := range missing {
			if err := p.note(dirEvent{Path: level, State: dirMaking}, false); err != nil {
				return err
			}
		}
		if err := p.sync(); err != nil {
			return err
		}
		for _, level := range missing {
			told := false
			err := p.via(level, nil, false).makeLevel(level,
				func() error { return p.broken },
				func(id string, made bool) error {
					told = true
					if made {
						return p.note(dirEvent{Path: level, ID: id, State: dirMade}, false)
					}
					return p.note(dirEvent{Path: level, ID: id, State: dirNot}, false)
				})
			if p.broken != nil {
				return p.broken
			}
			if !told {
				// The making was not come to (the directory above is not
				// there any more, or is none).
				if nerr := p.note(dirEvent{Path: level, State: dirNot}, false); nerr != nil {
					return nerr
				}
			}
			switch {
			case err == nil, errors.Is(err, fs.ErrExist), errors.Is(err, fs.ErrNotExist), errors.Is(err, errUnsafePath):
				// Made; or somebody made one there in that instant, or
				// changed the directory above: judged by the change.
			default:
				return errors.Join(fmt.Errorf("configsync: make the directory %s: %w", level, err), p.sync())
			}
		}
		if err := p.sync(); err != nil {
			return err
		}
	}
}

// clearing is a path whose directories are to go where they are empty,
// with its step.
type clearing struct {
	at string
	st *step
}

// clearWay removes the directories on the way to at that are empty, the
// deepest first, each only where it is the one the Worker knows (W1);
// made, only those the Worker made itself in this application (a
// directory made for a file that was not put there, or that was taken
// out again). The first that is not empty, or not the Worker's, stays,
// and those above it. Each removal is told in the journal before it is
// made, on the disk (W5), and what came of it after: a removal that was
// not made is told so, on the disk, before anything else is done there.
//
// The error is errUnproven where a level is not the one the Worker knows,
// or was moved away in the instant of its removal (it stays, and the
// caller reacts as to any way not proven: unproven), or is of the
// journal's log: a removal that cannot be recorded is not made, and the
// caller stops before another move (J6; Codex R8-M1).
func (p *placer) clearWay(at string, st *step, made bool) error {
	unproven, err := p.clearWays([]clearing{{at, st}}, made)
	if err == nil && len(unproven) > 0 {
		return errUnproven
	}
	return err
}

// clearWays is clearWay for several paths, a depth at a time, the deepest
// first: the removals of a depth are told, all of them on the disk by one
// flush, and then made. So the files of two thousand directories removed
// by a revision cost one flush for each depth of a batch, not one for
// each directory. Each path is judged by its own step, as in clearWay;
// unproven are the paths clearWay would have answered errUnproven for.
// Any other error ends it for all of them.
//
// A stop after the flush leaves as many removals without an outcome as
// the depth had, some made and some not: each is concluded where the
// level is next gone through (settle), as one is. A directory that is
// not removable any more when its turn comes (a file was put in it,
// another has the name, it was moved away) is told as not removed, on the
// disk, before anything else is done there.
func (p *placer) clearWays(paths []clearing, made bool) (unproven []clearing, err error) {
	// plan is one directory to remove: the identity it was seen empty
	// under, the way it is removed through, and the paths it is on the
	// way of.
	type plan struct {
		id   string
		via  tree
		over []int
	}
	deepest := 0
	ways := make([][]string, len(paths))
	for i, c := range paths {
		ways[i] = levels(c.at)
		deepest = max(deepest, len(ways[i]))
	}
	done := make([]bool, len(paths)) // the path's way is cleared as far as it goes
	for depth := deepest; depth > 0; depth-- {
		if p.broken != nil {
			return nil, p.broken
		}
		plans := map[string]*plan{}
		var order []string
		for i, c := range paths {
			if done[i] || len(ways[i]) < depth {
				continue
			}
			level := ways[i][depth-1]
			via := p.via(c.at, c.st, false)
			id, removable := "", false
			_, err := via.removeLevel(level, func(found string) error {
				id, removable = found, !made || p.madeHere(level, found)
				return errStays
			}, nil)
			switch {
			case p.broken != nil:
				return nil, p.broken
			case removable:
				pl := plans[level]
				if pl == nil {
					pl = &plan{id: id, via: via}
					plans[level] = pl
					order = append(order, level)
				}
				if pl.id != id {
					// Another directory than the one planned, in this
					// instant: it stays.
					done[i] = true
					continue
				}
				pl.over = append(pl.over, i)
			case errors.Is(err, errUnproven):
				unproven, done[i] = append(unproven, c), true
			case errors.Is(err, fs.ErrNotExist):
				// Nothing is there (the Worker removed it, or never made
				// it): the one above is looked at.
			default:
				// Not empty, to stay, or not to be removed: it stays, and
				// those above it.
				done[i] = true
			}
		}
		if len(order) == 0 {
			continue
		}
		for _, level := range order {
			if err := p.note(dirEvent{Path: level, ID: plans[level].id, State: dirRemoving}, false); err != nil {
				return nil, err
			}
		}
		if err := p.sync(); err != nil {
			return nil, err
		}
		p.acting = make(map[string]bool, len(order))
		defer func() { p.acting = nil }()
		for _, level := range order {
			p.acting[level] = true
		}
		for _, level := range order {
			pl := plans[level]
			var stop error
			told := false
			removed, err := pl.via.removeLevel(level,
				func(id string) error {
					if id != pl.id {
						return errStays
					}
					// The seam, between the intent, on the disk, and the
					// removal. Stopped here, nothing is removed, and the
					// intent has no outcome: the next operation at the level
					// concludes it (settle).
					stop = p.t.check("rmdir", level)
					return stop
				},
				func(id string, removed bool) error {
					told = true
					if removed {
						return p.note(dirEvent{Path: level, ID: id, State: dirRemoved}, false)
					}
					return p.note(dirEvent{Path: level, ID: id, State: dirNot}, true)
				})
			delete(p.acting, level)
			switch {
			case p.broken != nil:
				return nil, p.broken
			case stop != nil:
				return nil, stop
			}
			if !told {
				// The removal was not come to.
				if nerr := p.note(dirEvent{Path: level, ID: pl.id, State: dirNot}, true); nerr != nil {
					return nil, nerr
				}
			}
			switch {
			case errors.Is(err, errUnproven):
				for _, i := range pl.over {
					unproven, done[i] = append(unproven, paths[i]), true
				}
			case errors.Is(err, fs.ErrNotExist):
			case err != nil || !removed:
				for _, i := range pl.over {
					done[i] = true
				}
			}
		}
	}
	return unproven, nil
}
