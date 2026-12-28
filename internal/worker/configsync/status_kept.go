package configsync

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
)

// KeptItem is something of the user's that is not at its path, for a person to
// look at and to put back by hand: what the Worker moved into the kept
// directory because it could not put it back or did not know it, or a file it
// had taken away that was written since. It is read from the directory each
// time it is asked: nothing of it is stored, so a stop or a new start changes
// nothing of what is said, and it is said until the user moves or deletes it.
type KeptItem struct {
	// Path is the path of the scope it was at, and At where it is now, in
	// full.
	Path, At string
	// In is the directory of the kept one that was made for this keeping, in full,
	// "" for what is not in one. Everything below it is at the path it had in the
	// scope: that is so whichever of the levels on the way was moved, a file, or a
	// directory with what is in it. Which it was nothing says (Codex R9-H2).
	In string
	// Dir says it is a directory: one that holds nothing, or cannot be read
	// (Unread). While one cannot be, no change of a file with a second name is sent:
	// it may be a file in there (whoWaits).
	Dir, Unread bool
	// Late says it is a file the Worker had taken away (Taken), and that a
	// program seems to have written it after that (writtenSince: a hint).
	Late bool
	// Same says it is no copy: the file has another name too, in the directory
	// as a rule, and what is written under one is in both (nameTaken).
	Same bool
	// Known says, of a file with another name (Same), that this one is the
	// Worker's: by it the Worker knows a file it took back, whatever the user
	// calls it, and does not publish it (whoWaits). Without it that file is a new
	// one under its next name.
	Known bool
	// Waits says it is in the staging directory of an application that did not
	// end: the Worker puts it back, or keeps it, when it looks next.
	Waits bool
}

// Taken is what the Worker took away and did not delete (removedDir,
// withdrawnDir): files a revision removed, and files of an application that
// was undone. The user may delete it at any time, and nobody else does.
type Taken struct {
	Files int
	Bytes int64
	// Dirs are the directories it is in.
	Dirs []string
	// Asked are the directories, in full, that look like what a question to the
	// file system left that was stopped (probe), by their name and the names in
	// them: what is in the files a person has to see, somebody may have written it.
	Asked []string
}

// keptAsks, in tests, holds for the directory of a scope a func(at string) that
// is called before keptIn asks for what is at at, listed before. In the Worker it
// is empty.
var keptAsks sync.Map

// keptIn is what the kept directory of the scope's directory target holds.
// What cannot be read is an item itself; what is not there any more when it is
// asked for is none: the user may clear all of it at any time. No link is followed.
func keptIn(target string) ([]KeptItem, Taken) {
	var items []KeptItem
	var taken Taken
	asks := func(at string) {
		if f, ok := keptAsks.Load(target); ok {
			f.(func(string))(at)
		}
	}
	add := func(p, at string, dir, late bool) {
		items = append(items, KeptItem{Path: filepath.ToSlash(p), At: at, Dir: dir, Late: late})
	}
	// took counts the files under dir, which were at the paths they have
	// below it.
	took := func(dir string, known bool) (found bool) {
		_ = filepath.WalkDir(dir, func(at string, d fs.DirEntry, err error) error {
			rel, _ := filepath.Rel(dir, at)
			if rel == "." {
				rel = filepath.Base(at)
			}
			if errors.Is(err, fs.ErrNotExist) {
				return nil // cleared in that instant
			}
			if err != nil {
				// (d is nil where nothing could be asked of it: Codex R17-M1.)
				add(rel, at, d != nil && d.IsDir(), false)
				items[len(items)-1].Unread = known
				return nil
			}
			if d.IsDir() {
				return nil
			}
			info, err := d.Info()
			switch {
			case errors.Is(err, fs.ErrNotExist):
			case err != nil:
				add(rel, at, false, false)
			case known && namesOf(info) > 1:
				add(rel, at, false, writtenSince(info))
				items[len(items)-1].Same, items[len(items)-1].Known = true, true
			default:
				found = true
				taken.Files++
				taken.Bytes += info.Size()
				if writtenSince(info) {
					add(rel, at, false, true)
					items[len(items)-1].Same = namesOf(info) > 1
				}
			}
			return nil
		})
		return found
	}
	// each adds what is at p, below the directory in of one keeping: a directory
	// is what is in it, but for one that holds nothing or cannot be read.
	var each func(in, p string, d fs.DirEntry)
	each = func(in, p string, d fs.DirEntry) {
		at, unread := filepath.Join(in, p), false
		asks(at)
		if d.IsDir() {
			below, err := os.ReadDir(at)
			unread = err != nil
			if err == nil && questions(at, below) {
				taken.Asked = append(taken.Asked, at)
				return
			}
			if err == nil && len(below) > 0 {
				for _, d := range below {
					each(in, filepath.Join(p, d.Name()), d)
				}
				return
			}
		}
		info, err := d.Info()
		if errors.Is(err, fs.ErrNotExist) {
			return
		}
		add(p, at, d.IsDir(), false)
		items[len(items)-1].In, items[len(items)-1].Unread = in, unread
		items[len(items)-1].Same = err == nil && namesOf(info) > 1
	}
	top := filepath.Join(target, asideDir)
	info, err := os.Lstat(top)
	var entries []fs.DirEntry
	if err == nil && info.IsDir() {
		asks(top)
		entries, err = os.ReadDir(top)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil, Taken{}
	}
	if err != nil || !info.IsDir() {
		add(asideDir, top, err == nil && info.IsDir(), false)
		items[len(items)-1].Unread = err != nil
		return items, taken
	}
	for _, d := range entries {
		at, name := filepath.Join(top, d.Name()), asideDir+"/"+d.Name()
		asks(at)
		var in []fs.DirEntry
		_, err := d.Info()
		if err == nil && d.IsDir() {
			in, err = os.ReadDir(at)
		}
		switch {
		case errors.Is(err, fs.ErrNotExist):
		case err != nil || !d.IsDir():
			add(d.Name(), at, d.IsDir(), false)
			items[len(items)-1].Unread = err != nil && name != removedDir
		case name == withdrawnDir:
			if took(at, true) {
				taken.Dirs = append(taken.Dirs, at)
			}
		case name == removedDir:
			found := false
			for _, ending := range in {
				found = took(filepath.Join(at, ending.Name()), false) || found
			}
			if found {
				taken.Dirs = append(taken.Dirs, at)
			}
		default:
			for _, was := range in {
				each(at, was.Name(), was)
			}
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Path < items[j].Path })
	return items, taken
}

// questions says whether the directory at, which holds in, looks like what a
// question to the file system leaves that was stopped: its name, and no other
// names in it.
func questions(at string, in []fs.DirEntry) bool {
	return strings.HasPrefix(filepath.Base(at), probePrefix) && !slices.ContainsFunc(in, func(d fs.DirEntry) bool {
		return !d.Type().IsRegular() || !slices.Contains([]string{"a", "b", "c"}, d.Name())
	})
}

// waitingItems are the entries of the staging directory of the application j,
// which did not end, that are none of the files the Worker moves there itself:
// what came out of a path in the instant before a move and has not gone back.
func (t tree) waitingItems(j *journal) []KeptItem {
	var out []KeptItem
	for p, st := range j.Steps {
		if st == nil {
			continue
		}
		// What the journal names as the user's, and what is at the end of a move
		// not judged yet, where that is neither of the two files moved.
		names, ours := map[string]bool{}, map[string]bool{}
		for _, o := range st.Kept {
			names[o.Name] = true
		}
		if st.Save != nil {
			names[st.Save.Name] = true
		}
		if m := st.Moving; m != nil && st.Kind != moveGive {
			names[m.Name], names[st.To] = true, true
			ours[m.ID] = true
			if st.From != nil {
				ours[st.From.ID] = true
			}
		}
		delete(names, "")
		for name := range names {
			at := tmpDir + "/" + name
			info, err := t.lstat(at)
			if errors.Is(err, fs.ErrNotExist) || err == nil && ours[fileID(info)] {
				continue
			}
			// One that cannot be looked at is said too.
			out = append(out, KeptItem{Path: p, At: filepath.Join(t.root.Name(), filepath.FromSlash(at)), Dir: err == nil && info.IsDir(), Waits: true})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Path < out[j].Path || out[i].Path == out[j].Path && out[i].At < out[j].At
	})
	return out
}

// hindered says, for the status, what in the scope's directory keeps the
// application j from ending, where a person has to do something about it: nothing
// can be kept (the Worker deletes nothing instead), or, where j is undone (undone),
// a file it took back is there under another name, and the Worker has none of its
// own on it so far, or nobody can tell (nameless, which the ending goes by). "" for
// nothing that can be seen here.
func (t tree) hindered(j *journal, undone bool) string {
	in := func(name string) string { return filepath.Join(t.root.Name(), filepath.FromSlash(name)) }
	for _, dir := range []string{asideDir, removedDir, withdrawnDir} {
		info, err := t.lstat(dir)
		switch {
		case errors.Is(err, fs.ErrNotExist):
		case err != nil || !info.IsDir():
			if dir == asideDir {
				return "what it took away has to be kept, and " + in(dir) + " is no directory the Worker can use. It deletes nothing instead: move away what stands there"
			}
		case info.Mode().Perm()&0o300 != 0o300:
			return "what it took away has to be kept, and the Worker may not write into " + in(dir) + ". It deletes nothing instead: let the Worker's user write there"
		}
	}
	if !undone {
		return ""
	}
	d, err := t.openStaging()
	if d != nil {
		defer d.close()
	}
	var files []takenAlias
	if err == nil {
		files, err = t.nameless(j, d)
	}
	if err != nil {
		return strings.TrimPrefix(err.Error(), "configsync: ") + " (in " + t.root.Name() + "). The Worker publishes nothing before it can tell: let its user list that directory, or move it out"
	}
	var names []string
	for _, f := range files {
		for _, name := range f.names {
			names = append(names, in(name))
		}
	}
	if len(names) == 0 {
		return ""
	}
	return strings.Join(names, " and ") + ": a file it took back, under another name. The Worker holds it back once it has a name of its own on it, a hard link in " + in(withdrawnDir) + ". If this stays so after the next look, the file system gives it none: move the file out of the directory, under each of these names"
}

// keptOf is what is in the directory target of a scope and not at its path:
// what waits in the staging directory of an application that did not end, whose
// journal is in the directory dir of the scope's records ("" for none), and
// what keptIn finds. Nothing where target is no directory. The error is why
// what waits could not be asked; what is kept is told all the same.
func keptOf(dir, target string) ([]KeptItem, Taken, error) {
	info, err := os.Lstat(target)
	if errors.Is(err, fs.ErrNotExist) || err == nil && !info.IsDir() {
		return nil, Taken{}, nil
	}
	if err != nil {
		return nil, Taken{}, err
	}
	items, taken := keptIn(target)
	if dir == "" {
		return items, taken, nil
	}
	root, err := os.OpenRoot(target)
	if err != nil {
		return items, taken, err
	}
	defer root.Close()
	t := tree{root: root}
	j, err := t.ownJournal(dir)
	if err != nil || j == nil {
		return items, taken, err
	}
	return append(t.waitingItems(j), items...), taken, nil
}
