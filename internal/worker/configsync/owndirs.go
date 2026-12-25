package configsync

import (
	"errors"
	"io/fs"
	"path"
	"strings"
)

// The directories on the way to a path (ADR-037 A 7, I5; Codex R5-M2 and
// R7-M1). The Worker knows, by identity, each directory it moves through:
// the ones it looked at when it judged the change (step.Ways, recorded
// with the move), and every directory it made or removed itself in this
// application (journal.Dirs, a record each). A directory on the way that
// is none of these, or one missing that the Worker did not remove, is
// what somebody else did: the change is refused (apply.changed_meanwhile),
// nothing is put in that directory, it is not removed, and the Worker does
// not make one again in its place. A directory the Worker removed (the
// last file there taken out) and makes again for a later file of the same
// application, at any level, is its own.
//
// What the identity is: device and inode where the system gives directory
// handles (tree.dirID), the volume and file index on Windows; elsewhere
// none, and every directory there is taken as the Worker's (as before).
// A directory made or removed is recorded right after the system call,
// not durably by itself: a stop in between leaves a directory the journal
// does not tell of, which is then not the Worker's (an empty directory
// left, or a path marked; nothing is lost).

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

// ways reads the identity of each directory on the way to at, the top
// first; errUnsafePath where one is no directory, fs.ErrNotExist where
// one is missing.
func (p *placer) ways(at string) ([]string, error) {
	var out []string
	for _, level := range levels(at) {
		id, err := p.t.dirID(level)
		if err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}

// ours says whether id is, at level (the k-th on the way), a directory the
// Worker knows: the one it looked at (ways) or one it made there in this
// application. A directory with no identity (a system that gives none) is
// taken as the Worker's.
func (p *placer) ours(ways []string, k int, level, id string) bool {
	if id == "" || (k < len(ways) && ways[k] == id) {
		return true
	}
	for _, e := range p.j.Dirs {
		if e.Made && e.Path == level && e.ID == id {
			return true
		}
	}
	return false
}

// goneByWorker says that the last the journal tells of level is that the
// Worker removed the directory there.
func (p *placer) goneByWorker(level string) bool {
	for i := len(p.j.Dirs) - 1; i >= 0; i-- {
		if p.j.Dirs[i].Path == level {
			return !p.j.Dirs[i].Made
		}
	}
	return false
}

// noted records e in the journal.
func (p *placer) noted(e dirEvent) error {
	p.j.Dirs = append(p.j.Dirs, e)
	if p.log == nil {
		return nil
	}
	return p.write("", record{Way: &e})
}

// legacy says that st was recorded before the directories on the way were
// (a journal of an earlier build): what is there is taken as it is, as
// that build did.
func legacy(st *step, at string) bool {
	return st != nil && len(st.Ways) == 0 && len(levels(at)) > 0
}

// How makeWay takes a directory on the way that is there.
type wayMode int

const (
	// wayFresh: a new file judged now (prepare): what is there is what
	// the Worker looks at, and a missing directory is made.
	wayFresh wayMode = iota
	// wayForward: a move of the application: what is there must be the
	// Worker's (ours), and a missing one is made only where the Worker
	// removed it.
	wayForward
	// wayBack: an undoing, which puts back what the path held before:
	// what is there is where it goes (the path's directory now, as it
	// was before the application), and a missing one is made only where
	// the Worker removed it.
	wayBack
)

// makeWay makes the directories on the way to at that are missing, where
// the Worker may (mode). It returns the identity of the directory of at
// ("" at the top), and errUnsafePath where the way is not the Worker's.
// Nothing is made while the journal's log cannot be written: what is made
// is recorded right after.
func (p *placer) makeWay(at string, st *step, mode wayMode) (string, error) {
	fresh := mode == wayFresh
	old := legacy(st, at) || mode == wayBack
	var ways []string
	if st != nil {
		ways = st.Ways
	}
	parent := ""
	for k, level := range levels(at) {
		id, err := p.t.dirID(level)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			if !fresh && !legacy(st, at) && !p.goneByWorker(level) {
				// Moved away or removed by somebody else.
				return "", errUnsafePath
			}
			if p.broken != nil {
				return "", p.broken
			}
			if err := p.t.makeDirAlone(level); err != nil {
				if !errors.Is(err, fs.ErrExist) {
					return "", pathErr(err)
				}
				// Made by somebody else in that instant.
				if id, err = p.t.dirID(level); err != nil {
					return "", err
				}
				if !fresh && !old && !p.ours(ways, k, level, id) {
					return "", errUnsafePath
				}
				break
			}
			if id, err = p.t.dirID(level); err != nil {
				return "", err
			}
			if err := p.noted(dirEvent{Path: level, ID: id, Made: true}); err != nil {
				return "", err
			}
		case err != nil:
			return "", err
		case !fresh && !old && !p.ours(ways, k, level, id):
			return "", errUnsafePath
		}
		parent = id
	}
	return parent, nil
}

// wayHolds says whether each directory on the way to at is there and the
// Worker's, for st, and returns the identity of the directory of at.
func (p *placer) wayHolds(at string, st *step) (string, bool) {
	old := legacy(st, at)
	parent := ""
	for k, level := range levels(at) {
		id, err := p.t.dirID(level)
		if err != nil || (!old && !p.ours(st.Ways, k, level, id)) {
			return "", false
		}
		parent = id
	}
	return parent, true
}

// clearWay removes the directories on the way to at that are empty, the
// deepest first, each only where it is the Worker's: the one looked at
// (ways; nil: none of them) or one it made in this application. It says
// whether one on the way is not the Worker's (somebody else's directory
// there, or a directory missing that the Worker did not remove): that one
// and those above it stay.
func (p *placer) clearWay(at string, ways []string) (notOurs bool) {
	ls := levels(at)
	for k := len(ls) - 1; k >= 0; k-- {
		level := ls[k]
		id, err := p.t.dirID(level)
		if errors.Is(err, fs.ErrNotExist) {
			return !p.goneByWorker(level)
		}
		if err != nil || !p.ours(ways, k, level, id) {
			return true
		}
		if p.broken != nil {
			return false // what is removed is recorded: not now
		}
		if p.t.removeDir(level) != nil {
			return false // not empty: it stays, and those above it
		}
		if p.noted(dirEvent{Path: level, ID: id}) != nil {
			return false
		}
	}
	return false
}
