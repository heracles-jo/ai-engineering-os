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

// What leaves a path of the scope without another taking its place is not
// deleted: a program that has the file open goes on writing into it, and what
// it writes is to be found (owner decision 31, boundary 1; ADR-037). When the
// journal ends the file is moved whole into the kept directory, and the Worker
// never deletes it there. The user may, at any time.
//
// The two names say to a person, and to 'config status', why a file is there. One
// thing rests on them: another name of a file in the kept directory waits, but for
// what a revision removed (whoWaits). A build that does not know them leaves them
// alone (ADR-037, item 24).
const (
	// removedDir is where the files go that a revision removed, each ending
	// in a directory of its own: removedDir/<time>/<path>.
	removedDir = asideDir + "/removed"
	// withdrawnDir is where the files go that the Worker had put and took back
	// (an application that was undone): withdrawnDir/<path>. Such a file may
	// be one the user has too, under another name (nameTaken); it is no copy
	// then. A path has one place, and staging takes
	// the file from there again (readopt): an application that fails at every
	// look leaves one file for a path, not one for a look.
	withdrawnDir = asideDir + "/withdrawn"
)

// adopted begins the name in the staging directory of a file taken from
// withdrawnDir (readopt). It was at a path once, whatever becomes of the
// application it is staged for.
const adopted = "again"

// leaving are the objects among the deletable ones that were at a path of the
// scope, by identity, each with the directory it is kept in: the file a
// revision removed, and every file the Worker had put at a path and that is not
// there now, whether it took it back or a save of that instant took its place.
// Of the Worker's own files only the staged one never was at a path.
func (p *placer) leaving() map[string]string {
	out := map[string]string{}
	for _, c := range p.j.Changes {
		st := p.j.Steps[c.Path]
		if st == nil {
			continue
		}
		if st.Taken && st.Out != nil {
			out[st.Out.ID] = removedDir
		}
		for _, o := range st.Own {
			if o.Sum == c.After && (st.Staged == nil || st.Staged.ID != o.ID || strings.HasPrefix(o.Name, adopted)) {
				out[o.ID] = withdrawnDir
			}
		}
	}
	return out
}

// leave moves name of the staging directory, which was at the path at, to its
// place in dir, one of the two above. Where something takes that place in the
// instant, or no directory can be made there, it is kept as anything is that
// the Worker does not know (setAside).
func (p *placer) leave(name, at, dir string) error {
	to := dir + "/" + at
	var err error
	if dir == removedDir {
		to = p.removed(at)
	} else {
		err = p.vacate(to)
	}
	if err == nil {
		err = p.keepAs(to, func() error { return p.t.moveToKept(p.d, name, to) })
	}
	if errors.Is(err, fs.ErrExist) || errors.Is(err, errUnsafePath) {
		err = p.t.setAside(p.d, name, at)
	}
	if err != nil {
		return fmt.Errorf("configsync: keep the file that was at %s: %w", at, err)
	}
	return nil
}

// removed is the place in removedDir of the path at, for this ending.
func (p *placer) removed(at string) string {
	if p.removedAt == "" {
		p.removedAt = removedDir + "/" + strconv.FormatInt(time.Now().UnixNano(), 10)
	}
	return p.removedAt + "/" + at
}

// keepAs has move move something to the name to of the kept directory. The
// name is in the journal before it is used, so that the ending flushes it also
// after a stop (newPlacer). It is not flushed for each: a stop of the machine
// that loses the record finds the file where the disk has it, durable there.
// The user may clear the directory at any time, also between the two calls.
func (p *placer) keepAs(to string, move func() error) error {
	if err := p.write(to, record{Kept: to}); err != nil {
		return err
	}
	p.j.Kept = append(p.j.Kept, to)
	for n := 0; ; n++ {
		err := p.t.makeDirs(path.Dir(to))
		if err == nil {
			err = move()
		}
		if !errors.Is(err, fs.ErrNotExist) || n == freshTries {
			return err
		}
	}
}

// vacate has nothing stand at the name to, a place in withdrawnDir, or at a
// name above it that is no directory. What does was not taken from there
// again: the revision has other content now, or a file where it had a
// directory; or it has a second name, or somebody wrote into it, and then it is
// kept as what a person has to look at (setAsidePath), and as what tells the
// file under the other name (whoWaits). So what is moved from there is as much as
// somebody did, and never one for a look.
func (p *placer) vacate(to string) error {
	for _, from := range append(levels(to)[1:], to) {
		info, err := p.t.lstat(from)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return nil
		case err != nil:
			return err
		case from != to && info.IsDir():
			continue
		}
		at := strings.TrimPrefix(strings.TrimPrefix(from, asideDir+"/"), "withdrawn/")
		if !writtenSince(info) && namesOf(info) < 2 {
			to := p.removed(at)
			err := p.keepAs(to, func() error { return p.t.renameOS(from, to, noReplace) })
			switch {
			case err == nil, errors.Is(err, fs.ErrNotExist):
				return nil
			case !errors.Is(err, fs.ErrExist) && !errors.Is(err, errUnsafePath):
				return err
			}
		}
		if _, err = p.t.setAsidePath(from, at); errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	return nil
}

// writtenSince is a hint that the file info tells of was written after it was
// moved to where it is: a move sets the inode change time and leaves the
// modification time. It is no proof, and nothing rests on it but what a person
// is told and which place in asideDir a file has (vacate): a program can set
// the modification time, a clock can be set back, a write through memory
// mapping shows late, and a file written and moved within one tick of a coarse
// clock looks so too.
func writtenSince(info fs.FileInfo) bool {
	at := touched(info)
	return info.Mode().IsRegular() && !at.IsZero() && !info.ModTime().Before(at)
}

// readopt takes from withdrawnDir, into the staging directory, what an
// application that was undone had put at the paths of changes, where it still
// is what goes there: a program that has it open goes on writing into the file
// at the path. Only a plain file with one name is taken: what has another name
// would be one file under both. Nothing is taken that cannot be read, or moved:
// a new file is made for it (stage).
func (p *placer) readopt(changes []change) error {
	if _, err := p.t.lstat(withdrawnDir); err != nil {
		return nil
	}
	var known []string
	for i, c := range changes {
		if c.After == absent {
			continue
		}
		h, err := p.t.pin(withdrawnDir + "/" + c.Path)
		if err != nil {
			continue
		}
		h.close()
		o := h.o
		if !o.plain || o.names != 1 || o.Sum != c.After || o.Born == "" {
			continue
		}
		st := p.step(c, i)
		o.Name = st.fresh(adopted)
		st.Staged, st.Own = &o, append(st.Own, o)
		if err := p.rec(c.Path, false); err != nil {
			return err
		}
		known = append(known, c.Path)
	}
	if len(known) == 0 {
		return nil
	}
	// Known before it is moved: a stop leaves nothing in the staging
	// directory of which only its name there is known.
	if err := p.sync(); err != nil {
		return err
	}
	for _, at := range known {
		st := p.j.Steps[at]
		if err := p.t.take(p.d, withdrawnDir+"/"+at, st.Staged.Name); err == nil {
			continue
		}
		st.Staged, st.Own = nil, st.Own[:len(st.Own)-1]
		if err := p.rec(at, false); err != nil {
			return err
		}
	}
	return nil
}
