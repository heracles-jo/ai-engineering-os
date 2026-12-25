package configsync

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strconv"
	"strings"
	"time"
)

// The directories on the way to a path (ADR-037 W1–W6; A 7, I5). One rule,
// kept in this file and in tree.dirAt:
//
//   - W1, one judge (knows). Whether the directory at a level is the one
//     the Worker knows is said from the journal alone. The last record of
//     the level decides: made by the Worker with an identity, it must be
//     that directory; removed by the Worker, nothing there is the Worker's
//     (no move of an application goes there; an undoing, which undoes that
//     removal, goes into what took its place). With no record of the
//     level, it must be the directory the Worker looked at when it judged
//     the change (step.Ways). A level that is missing and that the Worker
//     did not remove was moved away by somebody else.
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
//     directory above and on the directory held, never by a name alone. A
//     removal is told in the journal, durably, before it is made; a
//     directory made is told right after it has its name (told before,
//     a stop in between left a record of a directory that never was
//     there, which no later run could prove). None is made or removed
//     while the log cannot be written.
//   - W6, what is not proven: a step of a journal written before the
//     directories were recorded (taken as they are, as that build did); a
//     system that gives no identity of a directory (every level is taken
//     as the Worker's); a system without directory handles (W2 by name,
//     right before the operation).
//
// What the identity is: device and inode where the system gives directory
// handles, the volume and file index on Windows; elsewhere none.

// dirEvent is the record of a directory of the scope the Worker made
// (Made) or removed in this application, with its identity.
type dirEvent struct {
	Path string `json:"path"`
	ID   string `json:"id"`
	Made bool   `json:"made,omitempty"`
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

// lastAt is the last the journal tells of the directory at level.
func (p *placer) lastAt(level string) (dirEvent, bool) {
	if p.lastDir == nil {
		p.lastDir = map[string]dirEvent{}
	}
	for ; p.lastN < len(p.j.Dirs); p.lastN++ {
		p.lastDir[p.j.Dirs[p.lastN].Path] = p.j.Dirs[p.lastN]
	}
	e, ok := p.lastDir[level]
	return e, ok
}

// knows is the one judge (W1): whether the directory with the identity id
// at level, the k-th on the way to a path whose step looked at ways, is
// the one the Worker knows; back for an undoing.
func (p *placer) knows(ways []string, k int, level, id string, back bool) bool {
	if id == "" {
		return true // no identity on this system (W6)
	}
	if e, ok := p.lastAt(level); ok {
		if e.Made {
			return e.ID == id
		}
		return back
	}
	return k < len(ways) && ways[k] == id
}

// way is the proof of the directories on the way to at, for the step st
// of the path (nil: the look that judges the change, which takes every
// level as it is and has the missing ones made); back for an undoing. nil
// for a path at the top.
func (p *placer) way(at string, st *step, back bool) *way {
	dir := path.Dir(at)
	if dir == "." {
		return nil
	}
	// A step with no directories recorded is of a journal written before
	// they were (W6).
	asIs := st == nil || len(st.Ways) == 0
	return &way{
		dir: dir,
		ok: func(k int, level, id string) bool {
			return asIs || p.knows(st.Ways, k, level, id, back)
		},
		gone: func(level string) bool {
			if asIs {
				return true
			}
			e, ok := p.lastAt(level)
			return ok && !e.Made
		},
	}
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
	err := p.t.through(&way{
		dir:  dir,
		ok:   func(k int, _, id string) bool { ids = append(ids[:k], id); return true },
		gone: func(string) bool { return true },
	}).reach(dir)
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

// ownDir says whether h, an entry of the staging directory, is a
// directory the journal tells of: one the Worker took there from a level
// to remove it, when a stop came in between (tree.removeLevel).
func (p *placer) ownDir(h *pin) bool {
	if h.f == nil || h.o.ID == "" || h.o.Sum != unsafe {
		return false
	}
	if info, err := h.f.Stat(); err != nil || !info.IsDir() {
		return false
	}
	for _, e := range p.j.Dirs {
		if e.ID == h.o.ID {
			return true
		}
	}
	return false
}

// unproven is the one reaction to a way that is not proven (W4). Where
// nothing of the application is at the path, the move was not made, and
// the change is refused. Else the step says so, durably, before anything
// else: the path waits. Nothing there is concluded to be the user's, to be
// back, or to be occupied; nothing is moved, made or removed; the journal
// stays (unfinished) and the path is marked (uncertainties). Each later
// run reads the path through its way again (seen), and goes on only when
// the way is proven.
func (p *placer) unproven(at string, st *step) error {
	if st.state() == stateNone {
		return refuse("apply.changed_meanwhile")
	}
	st.Unproven = true
	if err := p.rec(at, true); err != nil {
		return err
	}
	return fmt.Errorf("configsync: %s waits: %w", at, errUnproven)
}

// note records e in the journal; durable, on the disk before the caller
// goes on.
func (p *placer) note(e dirEvent, durable bool) error {
	p.j.Dirs = append(p.j.Dirs, e)
	if p.log == nil {
		return nil
	}
	if err := p.write(e.Path, record{Way: &e}); err != nil || !durable {
		return err
	}
	return p.sync()
}

// dirName is a name of the staging directory for a directory on its way
// in or out, that nothing there has.
func (p *placer) dirName() string {
	return "dir-" + strconv.Itoa(len(p.j.Dirs)) + "-" + strconv.FormatInt(time.Now().UnixNano(), 36)
}

// wayTries bounds how often a level is looked at again after somebody
// made it in the instant the Worker did.
const wayTries = 4

// makeWay has the directories on the way to at there, each the one the
// Worker knows (W1), making those that are missing where it may: for the
// look that judges a change (st nil), and where the Worker removed the
// directory itself. errUnproven where the way is not the Worker's. The
// directory made is told in the journal right after it has its name (W5),
// durably with the next durable record, which is before anything is moved
// into it; none is made while the log cannot be written.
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
			if err := p.ensure(); err != nil {
				return err
			}
			err = via.makeLevel(p.d, p.dirName(), level, func(id string) error {
				return p.note(dirEvent{Path: level, ID: id, Made: true}, false)
			})
			// Somebody made one there in that instant: it is judged as
			// any directory found there.
			if err != nil && !errors.Is(err, fs.ErrExist) {
				return err
			}
		}
	}
	return nil
}

// clearWay removes the directories on the way to at that are empty, the
// deepest first, each only where it is the one the Worker knows (W1);
// made, only those the Worker made itself in this application (a
// directory made for a file that was not put there, or that was taken
// out again). The first that is not empty, or not the Worker's, stays,
// and those above it. Each removal is in the journal, durably, before it
// is made (W5): a stop of the machine in between leaves an empty
// directory, never a directory gone that the journal does not tell of.
//
// The error is errUnproven where a level is not the one the Worker knows
// (it stays, and the caller reacts as to any way not proven: unproven),
// or is of the journal's log: a removal that cannot be recorded is not
// made, and the caller stops before another move (J6; Codex R8-M1).
func (p *placer) clearWay(at string, st *step, made bool) error {
	ls := levels(at)
	via := p.via(at, st, false)
	for k := len(ls) - 1; k >= 0; k-- {
		level := ls[k]
		if p.broken != nil {
			return p.broken
		}
		if err := p.ensure(); err != nil {
			return err
		}
		removed, err := via.removeLevel(p.d, p.dirName(), level,
			func(id string) error {
				if e, ok := p.lastAt(level); made && (!ok || !e.Made || e.ID != id) {
					return errStays
				}
				return p.note(dirEvent{Path: level, ID: id}, true)
			},
			func(id string, there bool) error {
				return p.note(dirEvent{Path: level, ID: id, Made: there}, false)
			})
		switch {
		case p.broken != nil:
			return p.broken
		case errors.Is(err, errUnproven):
			return err
		case err != nil || !removed:
			// Not empty, to stay, gone by the Worker's own removal, or
			// not to be looked at: it stays, and those above it.
			return nil
		}
	}
	return nil
}
