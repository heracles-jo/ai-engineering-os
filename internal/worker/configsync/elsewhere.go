package configsync

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"sync"
)

// Nothing of a file goes out while another name of it waits (owner decision 31,
// boundary 5): no content, new or changed or joined with another PC's, and no
// removal. A hard link is the file itself. What was written under one name is in
// all of them, so nobody can say of which name it is.
//
// What waits is a path that is held, in conflict or uncertain, and everything in
// the kept directory but what a revision removed (removedDir). This is the one
// place that says of a file whether it has such a name. The commands ask it. A
// question that fails is no "no": the file waits.

// waiting are the files that have a name that waits, by identity, each with those
// names. The error is that one of them could not be looked at: what is not found
// then may be it.
type waiting func() (names map[string][]string, err error)

// whoWaits is waiting for the record l, asked once.
func (t tree) whoWaits(l *ledger) waiting {
	return sync.OnceValues(func() (map[string][]string, error) {
		names := map[string][]string{}
		var unseen error
		add := func(name string) {
			id, err := t.identity(name)
			if err == nil {
				names[id] = append(names[id], name)
			} else if !nothingThere(err) {
				unseen = errors.Join(unseen, fmt.Errorf("configsync: look at %s: %w", name, err))
			}
		}
		for _, paths := range []map[string]bool{l.Held, keys(l.Conflicts), l.waiting()} {
			for _, p := range slices.Sorted(maps.Keys(paths)) {
				add(p)
			}
		}
		err := fs.WalkDir(t.root.FS(), asideDir, func(name string, d fs.DirEntry, err error) error {
			switch {
			case errors.Is(err, fs.ErrNotExist):
			case err != nil:
				unseen = errors.Join(unseen, fmt.Errorf("configsync: look into %s: %w", asideDir, err))
			case name == removedDir:
				return fs.SkipDir
			case d.Type().IsRegular():
				add(name)
			}
			return nil
		})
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

// away is a file the undone application of a placer had made, of which not
// every name is known yet (elsewhere).
type away struct {
	o object
	// at is the path it was made for.
	at string
	// seen are the names found, of the names it has: 0 while it was not
	// found at all.
	seen, names uint64
	// kept says that one of them is in the kept directory, or in the staging
	// directory, from where it goes there.
	kept bool
}

// elsewhere are the paths of the scope that hold a file the undone
// application of p had made, under another name than the one it was made for:
// a hard link the user gave it while it was in place, or the new name of the
// file, or of a directory above it. The file came from a revision that was not
// applied, so it is no new file of the user's, and is not published as one
// (owner decision 31, boundary 5). An independent copy is; it is not seen here.
//
// A file that is in the staging directory, was kept, or stands at its own path,
// and has no other name, is not looked for: in the ordinary undoing nothing is
// read but that. Else the scope is searched. Where a directory cannot be
// listed and a name is still missing after it, nobody can tell: that is an
// error and no answer, and the journal stays (conclude).
func (p *placer) elsewhere() ([]string, error) {
	files := map[string]*away{}
	for _, c := range p.j.Changes {
		if st := p.j.Steps[c.Path]; st != nil && c.After != absent {
			for _, o := range st.Own {
				if o.Sum == c.After {
					files[o.ID] = &away{o: o, at: c.Path}
				}
			}
		}
	}
	// found counts a name of the object now, and says whether it is one of
	// files.
	found := func(now object) *away {
		f := files[now.ID]
		if f == nil || now.Born != "" && f.o.Born != now.Born {
			return nil // (nothing says when it was made: it may be the one)
		}
		f.seen, f.names = f.seen+1, now.names
		return f
	}
	known := func(now object, err error) error {
		if err == nil {
			found(now)
		} else if errors.Is(err, fs.ErrNotExist) || errors.Is(err, errUnsafePath) {
			return nil
		}
		return err
	}
	if p.d != nil {
		names, err := p.d.names()
		if err != nil {
			return nil, err
		}
		for _, name := range names {
			if err := known(p.t.entryOf(p.d, name)); err != nil {
				return nil, err
			}
		}
	}
	for _, at := range p.j.Kept {
		if err := known(p.t.entry(at)); err != nil {
			return nil, err
		}
	}
	for _, f := range files {
		f.kept = f.seen > 0
		if err := known(p.t.entry(f.at)); err != nil {
			return nil, err
		}
	}
	missing := func() *away {
		for id, f := range files {
			if f.names == 0 || f.seen < f.names {
				return f
			}
			delete(files, id)
		}
		return nil
	}
	if missing() == nil {
		return nil, nil
	}
	var out []string
	var unlisted error
	err := fs.WalkDir(p.t.root.FS(), ".", func(name string, d fs.DirEntry, err error) error {
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return nil
		case err != nil:
			if unlisted == nil {
				unlisted = err
			}
			return nil
		case d.IsDir() && name != "." && ownName(name):
			return fs.SkipDir
		case !d.Type().IsRegular():
			return nil
		}
		now, err := p.t.entry(name)
		switch {
		case errors.Is(err, fs.ErrNotExist), errors.Is(err, errUnsafePath):
			return nil
		case errors.Is(err, fs.ErrPermission):
			if unlisted == nil {
				unlisted = err
			}
			return nil
		case err != nil:
			return err
		}
		if f := files[now.ID]; f != nil && name != f.at && found(now) != nil {
			out = append(out, name)
			if !f.kept {
				f.kept, f.seen = true, f.seen+1
				return p.keepName(f, name)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if f := missing(); f != nil && unlisted != nil {
		return nil, fmt.Errorf("configsync: %s was taken back, and whether the file has another name in the directory cannot be told: %w", f.at, unlisted)
	}
	return out, nil
}

// keepName gives the file f, which the user has at name, a name in the kept
// directory too, a hard link: by it the Worker knows the file wherever the user
// moves it, also after a start (sharing; Codex R15-H5). It is no copy: what is
// written under one name is in both. Where it cannot be made (a file system
// without hard links, a directory of another volume mounted there), the file
// would be a new one after the next renaming, so nothing is concluded.
func (p *placer) keepName(f *away, name string) error {
	to := withdrawnDir + "/" + f.at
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
		var now object
		if now, err = p.t.entry(to); err == nil && now.ID != f.o.ID {
			err = errOther // moved on in that instant: the next look finds it
		}
	}
	if err != nil {
		return fmt.Errorf("configsync: %s was taken back, and is at %s now, where the Worker can give it no name of its own; move it out of the directory: %w", f.at, name, err)
	}
	return nil
}

// holdElsewhere has what elsewhere finds wait for the user, in the record l of
// the owner's scope: held, or, at the path of a file of the configuration,
// marked in u as a path the Worker says nothing of. It says whether l changed.
// The shared scope publishes nothing.
func (p *placer) holdElsewhere(l *ledger, u map[string]conflict) (bool, error) {
	if l == nil || l.Kind != "user" || p.j.ended(*l) {
		return false, nil
	}
	at, err := p.elsewhere()
	if err != nil {
		return false, err
	}
	changed := false
	for _, name := range at {
		_, marked := u[name]
		has, platform := l.Files[name]
		switch {
		case marked || l.waits(name) || l.Held[name]:
		case platform:
			now, err := p.t.at(name)
			if err != nil {
				return changed, err
			}
			u[name] = conflict{Base: has, Mine: now.Sum, Theirs: has}
		default:
			if l.Held == nil {
				l.Held = map[string]bool{}
			}
			l.Held[name], changed = true, true
		}
	}
	return changed, nil
}

// sharing says what of the scope that waits for the user is the very file at
// the path p too, under another name: a path that is held, in conflict or
// uncertain, or something in the kept directory, but for what a revision
// removed; "" for nothing. A hard link to
// one of those is no new file: published, what waits would be sent without
// anybody having decided it, under another name. The paths of but are not
// asked. The number of names is asked first, so that a file with one costs no
// more than that.
//
// A hard link to any other file is an ordinary one, and so is one to a file
// outside the scope. That is so on purpose: a backup made of hard links gives
// every file a second name, and where such files waited, a file renamed after it
// would be sent as removed, and not as what it is now.
func (t tree) sharing(l *ledger, p string, but map[string]bool) (string, error) {
	file, err := t.entry(p)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, errUnsafePath) || errors.Is(err, fs.ErrPermission) || err == nil && (!file.plain || file.names < 2) {
		// Nothing is seen there: the look that sees it asks again.
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("configsync: look at %s: %w", p, err)
	}
	for _, waiting := range []map[string]bool{l.Held, keys(l.Conflicts), l.waiting()} {
		for q := range waiting {
			if q == p || but[q] {
				continue
			}
			now, err := t.entry(q)
			switch {
			case err == nil && now.ID == file.ID:
				return q, nil
			case err == nil, errors.Is(err, fs.ErrNotExist), errors.Is(err, errUnsafePath):
			default:
				return "", fmt.Errorf("configsync: look at %s: %w", q, err)
			}
		}
	}
	at := ""
	err = fs.WalkDir(t.root.FS(), asideDir, func(name string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err == nil && name == removedDir {
			return fs.SkipDir // what a revision removed had been agreed
		}
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		switch now, err := t.entry(name); {
		case errors.Is(err, fs.ErrNotExist), errors.Is(err, errUnsafePath):
		case err != nil:
			return err
		case now.ID == file.ID:
			at = name
			return fs.SkipAll
		}
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("configsync: %s has another name, and whether that is in %s cannot be told: %w", p, asideDir, err)
	}
	return at, nil
}
