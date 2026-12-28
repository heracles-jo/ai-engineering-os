package configsync

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
)

// Nothing of a file goes out while another name of it waits (owner decision 31,
// boundary 5): no content, new or changed or joined with another PC's, and no
// removal. A hard link is the file itself. What was written under one name is in
// all of them, so nobody can say of which name it is.
//
// What waits is a path that is held, in conflict or uncertain, and everything in
// the kept directory but what a revision removed (removedDir). This is the one
// place that says of a file whether it has such a name. The survey asks it of all
// it is to send, and merge of what it is to join, each of the very object it
// then reads. A question that fails is no "no": the file waits.

// waiting are the files that have a name that waits, by identity, each with those
// names. The error is that one of them could not be looked at: what is not found
// then may be it.
type waiting func() (names map[string][]string, err error)

// whoWaits is waiting for the record l, asked once.
func (t tree) whoWaits(l *ledger) waiting {
	return sync.OnceValues(func() (map[string][]string, error) {
		names := map[string][]string{}
		var unseen error
		add := func(name string) (there bool) {
			id, err := t.identity(name)
			if err == nil {
				names[id] = append(names[id], name)
			} else if !nothingThere(err) {
				unseen = errors.Join(unseen, fmt.Errorf("configsync: look at %s: %w", name, err))
			}
			return err == nil
		}
		// into looks into the directory dir: whether it can be listed, and, where all
		// is asked, for every file in it, which waits.
		into := func(dir string, all bool) error {
			return fs.WalkDir(t.root.FS(), dir, func(name string, d fs.DirEntry, err error) error {
				switch {
				case errors.Is(err, fs.ErrNotExist):
				case err != nil:
					unseen = errors.Join(unseen, fmt.Errorf("configsync: look into %s: %w", dir, err))
				case name == removedDir, !all && d.IsDir() && name != dir:
					return fs.SkipDir
				case all && d.Type().IsRegular():
					add(name)
				}
				return nil
			})
		}
		for _, paths := range []map[string]bool{l.Held, keys(l.Conflicts), l.waiting()} {
			for _, p := range slices.Sorted(maps.Keys(paths)) {
				if !add(p) {
					continue
				}
				// A directory waits by its name for what is in it, where the survey
				// does not list it (walk): nobody may, or it lies too deep. What is in
				// one it lists has names of its own that wait, or do not.
				info, err := t.lstat(p)
				if err == nil && info.IsDir() {
					err = into(p, strings.Count(p, "/")+1 >= configspec.MaxDepth)
				}
				if err != nil {
					unseen = errors.Join(unseen, fmt.Errorf("configsync: look at %s: %w", p, err))
				}
			}
		}
		err := into(asideDir, true)
		return names, errors.Join(unseen, err)
	})
}

// nothingThere says that err tells of nothing at the name asked for.
func nothingThere(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, errUnsafePath)
}

// besides says which file is at the path p, by identity ("" for none), and which
// other name of it waits, "" for none: not one of but. who is asked only where the
// file has more than one name. The error says that nobody can tell.
func (t tree) besides(p string, but map[string]bool, who waiting) (id, name string, err error) {
	file, err := t.object(p, false)
	switch {
	case nothingThere(err):
		return "", "", nil
	case err != nil:
		return "", "", fmt.Errorf("configsync: look at %s: %w", p, err)
	case !file.plain || file.names == 1:
		return file.ID, "", nil
	}
	names, err := who()
	for _, name := range names[file.ID] {
		if name != p && !but[name] {
			return file.ID, name, nil
		}
	}
	return file.ID, "", err
}

// takenAlias is a file an undone application had made that the Worker has no name
// of, and the user has: its identity, the path it was made for, and its names in
// the scope but that one.
type takenAlias struct {
	id, at string
	names  []string
}

// nameless are the files that the application j, which is undone, had made, and
// that are neither in its staging directory d nor kept, and stand under another
// name than the one they were made for: the user renamed one, or a directory
// above it, or made a hard link of it. In the ordinary undoing nothing is read but
// the staging directory. Else the scope is searched; where a directory cannot be
// listed and one of the files is not found, nobody can tell: that is an error.
//
// A file is told by its identity alone. When it was made says no more: a program
// can set that (Codex R15-H5), and a file system that gives an identity again only
// has another file wait, which is said.
func (t tree) nameless(j *journal, d *staging) ([]takenAlias, error) {
	files := map[string]*takenAlias{}
	for _, c := range j.Changes {
		if st := j.Steps[c.Path]; st != nil && c.After != absent {
			for _, o := range st.Own {
				if o.Sum == c.After {
					files[o.ID] = &takenAlias{id: o.ID, at: c.Path}
				}
			}
		}
	}
	known := func(id string, err error) error {
		if err == nil {
			delete(files, id)
		} else if nothingThere(err) {
			return nil
		}
		return err
	}
	if d != nil {
		names, err := d.names()
		if err != nil {
			return nil, err
		}
		for _, name := range names {
			id, _, err := d.identity(name)
			if err := known(id, err); err != nil {
				return nil, err
			}
		}
	}
	for _, at := range j.Kept {
		if err := known(t.identity(at)); err != nil {
			return nil, err
		}
	}
	for id, f := range files {
		if o, err := t.object(f.at, false); err == nil && o.ID == id && o.names == 1 {
			delete(files, id) // at its own path, and nowhere else
		}
	}
	if len(files) == 0 {
		return nil, nil
	}
	var shut error
	at := ""
	err := fs.WalkDir(t.root.FS(), ".", func(name string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() && name != "." && ownName(name) {
			return fs.SkipDir
		}
		if err == nil && d.Type().IsRegular() {
			var id string
			if id, err = t.identity(name); err == nil {
				if f := files[id]; f != nil && name != f.at {
					f.names = append(f.names, name)
				}
			}
		}
		switch {
		case err == nil, nothingThere(err):
			return nil
		case !errors.Is(err, fs.ErrPermission):
			return err
		case shut == nil:
			shut, at = err, name
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	var out []takenAlias
	for _, f := range files {
		if len(f.names) > 0 {
			out = append(out, *f)
		} else if shut != nil {
			return nil, fmt.Errorf("configsync: %s was taken back, and nobody can tell whether the file has another name here: %s cannot be listed: %w", f.at, at, shut)
		}
	}
	slices.SortFunc(out, func(a, b takenAlias) int { return slices.Compare([]string{a.at, a.id}, []string{b.at, b.id}) })
	return out, nil
}

// takenElsewhere is nameless for the application of p, where it is undone in the
// owner's scope: the shared one publishes nothing. Where such a file had taken the
// place of one of the revision, and that path is empty now, the user moved it from
// there: the path is marked in u, or its removal would go out alone.
func (p *placer) takenElsewhere(l *ledger, u map[string]conflict) ([]takenAlias, error) {
	if l == nil || l.Kind != "user" || p.j.ended(*l) {
		return nil, nil
	}
	files, err := p.t.nameless(p.j, p.d)
	for _, f := range files {
		was := l.Files[f.at]
		if _, marked := u[f.at]; marked || l.marks(f.at) || was == absent {
			continue
		}
		now, err := p.t.look(f.at)
		if err != nil {
			return nil, err
		}
		if now == absent {
			u[f.at] = conflict{Base: was, Mine: absent, Theirs: was}
		}
	}
	return files, err
}

// nameTaken gives each of files (takenElsewhere) a name in the kept directory too, a
// hard link: by it the Worker knows the file wherever the user moves it, also after a
// start (whoWaits). It is no copy: what is written under one name is in both. The
// Worker never gives that name up. Where it cannot be made (a file system without
// hard links, a directory of another volume mounted there) nothing is concluded.
func (p *placer) nameTaken(files []takenAlias) error {
	for _, f := range files {
		name, to := f.names[0], withdrawnDir+"/"+f.at
		err := p.vacate(to)
		if err == nil {
			err = p.keepAs(to, func() error {
				if err := p.t.check("link", name); err != nil {
					return err
				}
				return p.t.root.Link(name, to)
			})
		}
		if err == nil {
			var id string
			if id, err = p.t.identity(to); err == nil && id != f.id {
				err = errOther // moved on in that instant: the next look finds it
			}
		}
		if err != nil {
			return fmt.Errorf("configsync: %s was taken back, and is at %s now, where the Worker can give it no name of its own; move it out of the directory: %w", f.at, name, err)
		}
	}
	return nil
}
