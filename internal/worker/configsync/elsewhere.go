package configsync

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"sync"
)

// Nothing of a file goes out while another name of it waits (owner decision 31,
// boundary 5): no content, new or changed or joined with another PC's, and no
// removal. A hard link is the file itself. What was written under one name is in
// all of them, so nobody can say of which name it is.
//
// What waits is a name that is held back (ledger.holding) or in conflict, and
// everything in the kept directory but what a revision removed (removedDir). This is
// the one place that says of a file whether it has such a name. The survey asks it of
// all it is to send, and merge of what it is to join, each of the very object it
// then reads. A question that fails is no "no": the file waits.

// waiting are the files that have a name that waits, by identity, each with those
// names. The error is that one of them could not be looked at: what is not found
// then may be it.
type waiting func() (names map[string][]string, err error)

// whoWaits is waiting for the record l, asked once. It goes over the names that are
// on the disk, and puts the one question to each (ledger.holding): more waits by the names
// of the record than has one of its own there, also before a look has given it one. Then it
// asks of the names of the record it did not come by: one in conflict, and one that is there
// in another case, or not at all. Where the way to one is no way now (a link, a file), or a
// directory that is such a name, or is above or below one, cannot be listed, nobody can tell.
func (t tree) whoWaits(l *ledger) waiting {
	return sync.OnceValues(func() (map[string][]string, error) {
		names, come := map[string][]string{}, map[string]bool{}
		var unseen error
		untold := func(name string, err error) {
			unseen = errors.Join(unseen, fmt.Errorf("configsync: look at %s: %w", name, err))
		}
		add := func(name string) {
			come[name] = true
			switch id, err := t.identity(name); {
			case err == nil:
				names[id] = append(names[id], name)
			case !errors.Is(err, fs.ErrNotExist):
				untold(name, err)
			}
		}
		files, kept, _, shut := t.names()
		holds := l.holding()
		of := []map[string]bool{l.Held, keys(l.Conflicts), l.waiting()}
		for _, name := range slices.Sorted(maps.Keys(shut)) {
			if errors.Is(shut[name], fs.ErrNotExist) {
				continue
			}
			if name == "." || inKept(name) || slices.ContainsFunc(of, func(paths map[string]bool) bool { return near(paths, name) }) {
				untold(name, shut[name])
			}
		}
		for _, name := range slices.Sorted(maps.Keys(files)) {
			if files[name] && holds(name) {
				add(name)
			}
		}
		for _, name := range kept {
			add(name)
		}
		for _, paths := range of {
			for _, p := range slices.Sorted(maps.Keys(paths)) {
				if !come[p] {
					add(p)
				}
			}
		}
		return names, unseen
	})
}

// names are the names below the directory, at every depth, and nothing is read but
// lists: files, what is no directory, or could not be listed as one, and of each whether
// it is a regular file; kept, the regular files of the kept directory, but for what a
// revision removed; dirs, the directories that were listed; and shut, why the others
// were not (also in the kept directory).
func (t tree) names() (files map[string]bool, kept []string, dirs map[string]bool, shut map[string]error) {
	files, dirs, shut = map[string]bool{}, map[string]bool{}, map[string]error{}
	_ = fs.WalkDir(t.root.FS(), ".", func(name string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			delete(dirs, name)
			if shut[name] = err; !errors.Is(err, fs.ErrNotExist) {
				files[name] = false
			}
		case name == removedDir, name != asideDir && ownName(name):
			if d.IsDir() {
				return fs.SkipDir
			}
		case d.IsDir():
			dirs[name] = true
		case !inKept(name):
			files[name] = d.Type().IsRegular()
		case d.Type().IsRegular():
			kept = append(kept, name)
		}
		return nil
	})
	return files, kept, dirs, shut
}

// aliases are the files of the revision in l that are in their place and wait, and are
// spelled otherwise there: the volume takes two cases for one name, and that is the file.
func (t tree) aliases(l ledger) (map[string]bool, error) {
	out, sp := map[string]bool{}, t.spellings()
	for p := range l.Files {
		if !l.inPlace(p) || !l.undecided(p) {
			continue
		}
		if info, err := t.lstat(p); err != nil || !info.Mode().IsRegular() {
			continue // no file is there, or nobody can tell
		}
		how, err := sp.of(p)
		if err != nil {
			return nil, err
		}
		out[p] = how == aliased
	}
	maps.DeleteFunc(out, func(_ string, is bool) bool { return !is })
	return out, nil
}

func inKept(name string) bool { return name == asideDir || strings.HasPrefix(name, asideDir+"/") }

// near says whether one of paths is dir, above it or below it.
func near(paths map[string]bool, dir string) bool {
	for p := range paths {
		if covers(p, dir) || covers(dir, p) {
			return true
		}
	}
	return false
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
// the scope: that one only where it is not the path's own by now (nameless).
type takenAlias struct {
	id, at string
	names  []string
}

// nameless are the files that the application j, which is undone, had made, and
// that are neither in its staging directory d nor kept, and stand under another
// name than the one they were made for: the user renamed one, or a directory
// above it, or made a hard link of it. So is one that is left at the path it was made
// for, where the undoing could not tell whose it is, and marked the path: the mark is
// of the path, and says nothing of the file under its next name (Codex R15-H5). And so
// is any that is left of files made ones of their own (own): each is of a file that
// waits, whatever was written into it. In the ordinary undoing nothing is read but
// the staging directory. Else the scope is searched; where a directory cannot be
// listed and one of the files is not found, nobody can tell: that is an error.
//
// A file is told by its identity alone. When it was made says no more: a program
// can set that (Codex R15-H5), and a file system that gives an identity again only
// has another file wait, which is said.
func (t tree) nameless(j *journal, d *staging) ([]takenAlias, error) {
	files, left := map[string]*takenAlias{}, map[string]bool{}
	for _, c := range j.Changes {
		if st := j.Steps[c.Path]; st != nil && c.After != absent {
			left[c.Path] = c.own() || st.Uncertain || st.Doubt && st.Save == nil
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
	search := false
	for id, f := range files {
		switch o, err := t.object(f.at, false); {
		case err != nil || o.ID != id:
			search = true
		case left[f.at]:
			f.names, search = []string{f.at}, search || o.names > 1
		case o.names == 1:
			delete(files, id) // at its own path, and nowhere else, and that is the user's
		default:
			search = true
		}
	}
	var shut error
	at := ""
	err := fs.WalkDir(t.root.FS(), ".", func(name string, d fs.DirEntry, err error) error {
		if !search {
			return fs.SkipAll
		}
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
