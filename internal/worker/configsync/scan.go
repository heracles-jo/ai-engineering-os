package configsync

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"sort"
	"strings"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
)

// maxScanned is how many entries of a directory the Worker looks at. A
// revision holds at most configspec.MaxFiles files; a directory with many
// times that is not one the Worker can follow changes in.
const maxScanned = 8 * configspec.MaxFiles

// markFile, in the directory of the owner's own scope, holds what the
// record of the scope says in Dir. A directory without it, or with
// another, is not the one the record describes: another path given to the
// Worker, a volume that is not mounted, a directory made anew. It is the
// platform's like tmpDir, and no file of a revision: a revision holds no
// hidden name.
const markFile = ".aeos-dir"

// mark returns what the mark of the directory says, "" when there is
// none that the Worker wrote. A mark that could not be read for a reason
// that may pass is an error: the look is given up, and the record is not
// begun anew for it.
func (t tree) mark() (string, error) {
	info, err := t.root.Lstat(markFile)
	switch {
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, fs.ErrPermission):
		return "", nil
	case err != nil:
		return "", fmt.Errorf("configsync: read the mark of the directory: %w", err)
	case !info.Mode().IsRegular() || info.Size() > 128:
		return "", nil
	}
	data, _, err := t.read(markFile)
	switch {
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, fs.ErrPermission):
		return "", nil
	case err != nil:
		return "", fmt.Errorf("configsync: read the mark of the directory: %w", err)
	}
	return strings.TrimSpace(string(data)), nil
}

// setMark marks the directory with a new id and returns it.
func (t tree) setMark(id string) error {
	if err := t.root.RemoveAll(markFile); err != nil {
		return fmt.Errorf("configsync: mark the directory: %w", err)
	}
	if err := t.write(markFile, []byte(id+"\n")); err != nil {
		return fmt.Errorf("configsync: mark the directory: %w", err)
	}
	return nil
}

func newMark() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw[:]), nil
}

// scan returns what look finds of everything under the directory, by
// path. Directories are walked and a link is not followed: it is listed
// as unsafe, and so is a directory deeper than a path may be. The staging
// directory is the platform's and is left out.
func (t tree) scan() (map[string]string, error) {
	found, _, err := t.walk()
	return found, err
}

// walk is scan, with the size of each file it read.
func (t tree) walk() (map[string]string, map[string]int64, error) {
	found, sizes := map[string]string{}, map[string]int64{}
	var walk func(dir string, depth int) error
	walk = func(dir string, depth int) error {
		entries, err := fs.ReadDir(t.root.FS(), dir)
		if errors.Is(err, fs.ErrPermission) {
			if dir != "." {
				found[dir] = unsafe
			}
			return nil
		}
		if err != nil {
			return fmt.Errorf("configsync: list %s: %w", dir, err)
		}
		for _, e := range entries {
			name := e.Name()
			if dir != "." {
				name = dir + "/" + name
			} else if name == tmpDir || name == markFile {
				continue
			}
			if len(found) >= maxScanned {
				return errors.New("configsync: the directory holds more files than changes can be followed in")
			}
			switch {
			case e.Type()&fs.ModeSymlink != 0:
				found[name] = unsafe
			case e.IsDir():
				if depth >= configspec.MaxDepth {
					found[name] = unsafe
					continue
				}
				if err := walk(name, depth+1); err != nil {
					return err
				}
			default:
				sum, size, err := t.measure(name)
				if err != nil {
					return fmt.Errorf("configsync: look at %s: %w", name, err)
				}
				if sum != absent {
					found[name], sizes[name] = sum, size
				}
			}
		}
		return nil
	}
	if err := walk(".", 1); err != nil {
		return nil, nil, err
	}
	return found, sizes, nil
}

// read returns the content of the file at name and its SHA-256. The
// caller looked at it first: a file is never larger than one of a revision
// may be when it is read here.
func (t tree) read(name string) ([]byte, string, error) {
	f, err := t.root.Open(name)
	if err != nil {
		return nil, "", err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, configspec.MaxFileBytes+1))
	if err != nil {
		return nil, "", err
	}
	sum := sha256.Sum256(data)
	return data, hex.EncodeToString(sum[:]), nil
}

// Why a file of the directory is not sent, where no rule of a revision
// names it.
const (
	// whyHeld: it was here before the Worker kept a record of the
	// directory, and its owner has not added it.
	whyHeld = "held"
	// whyUnsafe: a link, something that cannot be read, a file larger
	// than one of a revision may be.
	whyUnsafe = "file.unsafe"
	// whyMoving: it changed while it was read. The next look reads it
	// again.
	whyMoving = "file.changing"
)

// local is what the directory of the owner's own scope holds that the
// revision it follows does not (ADR-016, decisions 1 to 3).
type local struct {
	// changes are what to publish, by path: the SHA-256 of the content
	// the file has now, "" for a file that is gone.
	changes map[string]string
	// content is the content of the changed files that are there, by
	// path, as it was read once.
	content map[string][]byte
	// unsynced are the files that are not sent, by path, with why.
	unsynced map[string]string
	// drift is how many files of the revision differ in the directory.
	drift int
	// moving says a file changed while it was read: that file is not
	// published at this look, and the others go only as a part
	// (Syncer.settled), not as the whole.
	moving bool
	// missing are the files of the revision that were never put in the
	// directory and have nothing in their place now: they are written,
	// not published as removed (see ledger.Unplaced).
	missing []string
	// uncounted says a file of the revision is not as the revision has
	// it and is not sent (being written, refused, in conflict, missing):
	// a publication keeps it as the revision has it, at a size survey did
	// not count. What goes is then measured by the sizes git has
	// (Syncer.settled), as a part is.
	uncounted bool
}

// only returns lc with the changes at paths alone (none for none).
func (lc local) only(paths map[string]bool) local {
	out := lc
	out.changes, out.content = map[string]string{}, map[string][]byte{}
	for p := range paths {
		out.changes[p] = lc.changes[p]
		if data, ok := lc.content[p]; ok {
			out.content[p] = data
		}
	}
	return out
}

// survey compares the directory with the revision l follows and returns
// what is to be published and what is not sent. It brings what l says of
// conflicts and held files up to what the directory holds now; changed
// reports whether l is another than before.
func (t tree) survey(l *ledger) (lc local, changed bool, err error) {
	found, sizes, err := t.walk()
	if err != nil {
		return local{}, false, err
	}
	lc = local{changes: map[string]string{}, content: map[string][]byte{}, unsynced: map[string]string{}}
	// A path the walk did not come by is looked at by itself: "not
	// listed" is not "gone". Under a directory that cannot be read, or
	// that is a link now, a file is unsafe and not a file that was
	// removed.
	//
	// A file that is found though it is not listed is there under
	// another spelling ("Foo" for "foo", where the file system takes
	// one for the other): it was renamed, the walk came by it under the
	// name it has now, and under this one it is gone. Unless the Worker
	// never put the file of this name here: then something is in its
	// way.
	sp := t.spelling()
	respelled := map[string]bool{} // held files that have another spelling now
	for _, known := range []map[string]bool{keys(l.Files), l.Held, keys(l.Conflicts), keys(l.RefusedFiles)} {
		for p := range known {
			if _, listed := found[p]; listed {
				continue
			}
			now, err := t.look(p)
			if err != nil {
				return local{}, false, fmt.Errorf("configsync: look at %s: %w", p, err)
			}
			switch {
			case now == unsafe:
			case now != absent:
				how, err := sp.of(p)
				switch {
				case err != nil:
					return local{}, false, err
				case how == spelled:
					// It came to be since the walk.
				case how == aliased && !l.Unplaced[p]:
					now = absent
					if l.Held[p] {
						respelled[p] = true
					}
				default:
					now = unsafe
				}
			case l.Unplaced[p]:
				// Still to be written, and not under a directory of
				// another spelling: there it would be another file.
				how, err := sp.way(p)
				if err != nil {
					return local{}, false, err
				}
				if how != spelled {
					now = unsafe
				}
			}
			if now != absent {
				found[p] = now
			}
		}
	}

	// A held file under another spelling of its name is the file that was
	// held: nobody asked for it to be published since. (Its owner may
	// have given a directory the spelling a revision has for it.)
	for p := range respelled {
		for q := range found {
			if _, platform := l.Files[q]; !platform && !l.Held[q] && strings.EqualFold(p, q) {
				l.Held[q] = true
				changed = true
			}
		}
	}

	// A file of the revision that was never put here: with nothing in
	// its place it is still to be written; with the revision's content
	// it is in place; with another, the two were made apart.
	for p := range l.Unplaced {
		want, has := l.Files[p]
		switch now := found[p]; {
		case !has || now == want:
			delete(l.Unplaced, p)
			changed = true
		case now == absent:
			lc.missing = append(lc.missing, p)
		case now == unsafe:
		default:
			if _, already := l.Conflicts[p]; !already {
				if l.Conflicts == nil {
					l.Conflicts = map[string]conflict{}
				}
				l.Conflicts[p] = conflict{Mine: now, Theirs: want}
			}
			delete(l.Unplaced, p)
			changed = true
		}
	}
	sort.Strings(lc.missing)

	// A held file that is gone is no longer held; a conflict is over when
	// the file is what the revision has for it.
	for p := range l.Held {
		if found[p] == absent {
			delete(l.Held, p)
			changed = true
		}
	}
	for p, c := range l.Conflicts {
		// This side is what the file is now, unless something that is
		// no file is there; the other side is what the revision has
		// now. When they are the same the conflict is over.
		mine, theirs := c.Mine, l.Files[p]
		if now := found[p]; now != unsafe {
			mine = now
		}
		switch {
		case mine == theirs:
			delete(l.Conflicts, p)
			changed = true
		case mine != c.Mine || theirs != c.Theirs:
			c.Mine, c.Theirs = mine, theirs
			l.Conflicts[p] = c
			changed = true
		}
	}
	for p, r := range l.RefusedFiles {
		if found[p] != r.SHA256 {
			delete(l.RefusedFiles, p)
			changed = true
		}
	}

	paths := make([]string, 0, len(found)+len(l.Files))
	for p := range found {
		paths = append(paths, p)
	}
	for p := range l.Files {
		if _, there := found[p]; !there {
			paths = append(paths, p)
		}
	}
	sort.Strings(paths)

	// What a revision of these changes would hold, to check the rules
	// about a revision as a whole.
	holds := make(map[string]bool, len(l.Files))
	for p := range l.Files {
		holds[p] = true
	}
	// What a revision of these changes would hold in all, as far as it
	// is known here, by the Control Plane's measure (every blob of its
	// tree: the files and the manifest): the files of the revision that
	// are as it has them, and its manifest. More than a revision may hold
	// is not read to be sent. (A file of the revision that is changed
	// here and not sent, one being written say, keeps its content in the
	// revision, whose size is not known here: it is not counted, and
	// lc.uncounted says so.)
	total := int64(manifestHeadBytes)
	for p, was := range l.Files {
		if total += manifestEntryBytes(p); found[p] == was {
			total += sizes[p]
		}
	}
	for _, p := range paths {
		now, was := found[p], l.Files[p]
		if now == was {
			continue
		}
		if was != "" {
			lc.drift++
		}
		if _, conflicting := l.Conflicts[p]; conflicting {
			continue
		}
		switch {
		case now == unsafe:
			lc.unsynced[p] = whyUnsafe
			continue
		case now == absent && l.Unplaced[p]:
			// Never here, so not removed: it is written (missing).
			continue
		case now == absent:
			lc.changes[p] = ""
			delete(holds, p)
			continue
		case was == "" && l.Held[p]:
			lc.unsynced[p] = whyHeld
			continue
		}
		// A file that is new or was changed. Its path first: a file of
		// the revision has a path the rules allow, a new one may not.
		// The directory of the manifest is the platform's in a revision.
		if was == "" {
			rule := configspec.CheckPath(p)
			if rule == "" && strings.HasPrefix(p, ".aeos/") {
				rule = "path.reserved"
			}
			if rule != "" {
				lc.unsynced[p] = rule
				continue
			}
		}
		// Read once, and what is read is what is sent. (Tests change the
		// file between the look and the read.)
		if err := t.check("read", p); err != nil {
			return local{}, false, err
		}
		data, sum, err := t.read(p)
		if err != nil || sum != now {
			lc.unsynced[p] = whyMoving
			lc.moving = true
			continue
		}
		if broken := configspec.CheckContent(data); len(broken) > 0 {
			lc.unsynced[p] = broken[0].Rule
			continue
		}
		if r, refused := l.RefusedFiles[p]; refused && r.SHA256 == now {
			lc.unsynced[p] = r.Rule
			continue
		}
		// First fit in order of paths, at the new size: the size of the
		// file in the revision is not known here, so a file made smaller
		// may not fit after a file before it that grows (tree.too_large),
		// though alone it would only make room. (The measure of a part,
		// leftOut, never leaves out a change that does not grow.)
		size := int64(len(data))
		if was == "" {
			size += manifestEntryBytes(p)
		}
		if total+size > configspec.MaxTotalBytes {
			lc.unsynced[p] = "tree.too_large"
			continue
		}
		total += size
		lc.changes[p], lc.content[p] = now, data
		holds[p] = true
	}

	// The rules about a revision as a whole.
	for p, why := range leftOut(holds, func(p string) bool {
		_, added := lc.changes[p]
		return added && l.Files[p] == ""
	}, nil) {
		delete(lc.changes, p)
		delete(lc.content, p)
		lc.unsynced[p] = why
	}
	for p, was := range l.Files {
		if _, sent := lc.changes[p]; !sent && found[p] != was {
			lc.uncounted = true
		}
	}

	if l.Drift != lc.drift || l.Pending != len(lc.changes) || l.Unsynced != len(lc.unsynced) || !sameText(l.Why, lc.unsynced) {
		l.Drift, l.Pending, l.Unsynced, l.Why = lc.drift, len(lc.changes), len(lc.unsynced), lc.unsynced
		changed = true
	}
	return lc, changed, nil
}

// leftOut returns the changes a revision that holds the paths of holds
// leaves out, each with the rule it would break, so that the rest is
// within the rules about a revision as a whole: two names that differ
// only in case, or a file where another path has a directory (collisions:
// the Control Plane names the later of the two, which may be the
// revision's; the new one is left out), and more files than one may hold
// (the new ones last in order of their paths) leave out new files only;
// and, when the sizes are known (sized), more bytes than a revision may
// have leaves out changes that grow the tree (a new file counts from
// nothing): those that do not fit, taken in order of their paths, first
// fit. In this measure a change that does not grow the tree is never left
// out; survey, which takes the changes of the whole first fit at their
// new size without the sizes of the revision, may leave out one that
// makes a file smaller behind one that grows it (see survey). It is the one rule for a revision of
// every change (survey, which measures the size of that revision as it
// reads the files: sized is nil) and for one of a part of them
// (Syncer.settled).
func leftOut(holds map[string]bool, isNew func(string) bool, sized *sizes) map[string]string {
	names := make([]string, 0, len(holds))
	for p := range holds {
		names = append(names, p)
	}
	sort.Strings(names)
	out := map[string]string{}
	for _, p := range collisions(names, isNew) {
		out[p] = "path.case_conflict"
	}
	over := len(holds) - len(out) - configspec.MaxFiles
	for i := len(names) - 1; i >= 0 && over > 0; i-- {
		if p := names[i]; isNew(p) && out[p] == "" {
			out[p] = "tree.too_many_files"
			over--
		}
	}
	if sized == nil {
		return out
	}
	// The tree's size by the Control Plane's measure: every file and the
	// manifest. First with every change that grows the tree left at its
	// size in the revision (a new file not there), which is within the
	// limit whenever the revision is; then the changes that grow it, in
	// order of their paths, each taken when it still fits and left out
	// when it does not (first fit, as survey takes the changes of the
	// whole).
	grows := func(p string) bool {
		n, changed := sized.now[p]
		return changed && out[p] == "" && n > sized.was[p]
	}
	total := int64(manifestHeadBytes)
	var growing []string
	for _, p := range names {
		switch {
		case isNew(p) && out[p] != "":
		case grows(p):
			growing = append(growing, p)
			if !isNew(p) {
				total += manifestEntryBytes(p) + sized.was[p]
			}
		default:
			n, changed := sized.now[p]
			if !changed || out[p] != "" {
				n = sized.was[p]
			}
			total += manifestEntryBytes(p) + n
		}
	}
	for _, p := range growing {
		more := sized.now[p] - sized.was[p]
		if isNew(p) {
			more = manifestEntryBytes(p) + sized.now[p]
		}
		if total+more > configspec.MaxTotalBytes {
			out[p] = "tree.too_large"
			continue
		}
		total += more
	}
	return out
}

// sizes are the sizes of the files of a revision (was: as git has them,
// the files of the revision) and of the changes made to them (now: the
// changes sent, not removals).
type sizes struct {
	was, now map[string]int64
}

// The manifest of a revision, as configspec.BuildManifestOfSums writes it:
// manifestHeadBytes, and manifestEntryBytes for each file (paths are
// written as they are: the characters a path may have need no escape).
const manifestHeadBytes = 68

func manifestEntryBytes(p string) int64 { return 158 + int64(len(p)) }

// collisions returns the new paths among names that cannot be in one
// revision with the rest: a name on the way that another path spells in
// another case, or has as a file where this one has a directory
// (configspec.CaseConflicts). Of the spellings of one name, the one a path
// that is not new has stays; where all are new, the first.
func collisions(names []string, isNew func(string) bool) []string {
	type variant struct {
		name string
		dir  bool
	}
	groups := map[string]map[variant][]string{}
	note := func(name string, dir bool, p string) {
		lower := strings.ToLower(name)
		if groups[lower] == nil {
			groups[lower] = map[variant][]string{}
		}
		v := variant{name, dir}
		groups[lower][v] = append(groups[lower][v], p)
	}
	for _, p := range names {
		for i := 0; i < len(p); i++ {
			if p[i] == '/' {
				note(p[:i], true, p)
			}
		}
		note(p, false, p)
	}
	drop := map[string]bool{}
	for _, variants := range groups {
		if len(variants) < 2 {
			continue
		}
		ordered := make([]variant, 0, len(variants))
		for v := range variants {
			ordered = append(ordered, v)
		}
		sort.Slice(ordered, func(i, j int) bool {
			if ordered[i].name != ordered[j].name {
				return ordered[i].name < ordered[j].name
			}
			return !ordered[i].dir && ordered[j].dir
		})
		keep := ordered[0]
	search:
		for _, v := range ordered {
			for _, p := range variants[v] {
				if !isNew(p) {
					keep = v
					break search
				}
			}
		}
		for v, paths := range variants {
			if v == keep {
				continue
			}
			for _, p := range paths {
				if isNew(p) {
					drop[p] = true
				}
			}
		}
	}
	out := make([]string, 0, len(drop))
	for p := range drop {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

func sameText(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			return false
		}
	}
	return true
}

// statementOf is the SHA-256 of a set of changes and the commit they are
// made on: what a proposal to the Control Plane is, whatever the time.
func statementOf(base string, changes map[string]string) string {
	paths := make([]string, 0, len(changes))
	for p := range changes {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	sum := sha256.New()
	fmt.Fprintf(sum, "base:%s\n", base)
	for _, p := range paths {
		fmt.Fprintf(sum, "%d:%s %s\n", len(p), p, changes[p])
	}
	return hex.EncodeToString(sum.Sum(nil))
}

func keys[V any](m map[string]V) map[string]bool {
	out := make(map[string]bool, len(m))
	for k := range m {
		out[k] = true
	}
	return out
}
