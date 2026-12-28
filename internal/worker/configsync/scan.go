package configsync

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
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

// markOf is the id data says, if data is a mark as the Worker writes it
// (setMark, newMark): 32 hexadecimal digits in lower case and a line
// feed, and nothing else. Any other bytes are not the Worker's: it wrote
// none of them, whatever they look like (Codex round 10, R10-H3: an id in
// upper case between spaces was read as a mark, and removed as one).
func markOf(data []byte) (string, bool) {
	if len(data) != 33 || data[32] != '\n' {
		return "", false
	}
	for _, c := range data[:32] {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return "", false
		}
	}
	return string(data[:32]), true
}

// errMarkUnread: something stands at the name of the mark, or may, and it
// could not be read. That says nothing of whose directory it is: the scope
// waits, and nothing is bound anew, concluded, published or written.
var errMarkUnread = errors.New("the Worker's mark of the directory (" + markFile + ") could not be read, so it is not known whether this is the directory the record is of. Nothing is applied, published or removed there. Let the Worker's user read that file; the Worker goes on by itself")

// mark returns what the mark of the directory says, "" when there is
// none that the Worker wrote (markOf): nothing is there, or something of
// another form. One that could not be read, for whatever reason, is
// errMarkUnread and never no mark.
func (t tree) mark() (string, error) {
	info, err := t.lstat(markFile)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "", nil
	case err != nil:
		return "", fmt.Errorf("configsync: %w: %w", errMarkUnread, err)
	case !info.Mode().IsRegular() || info.Size() != 33:
		return "", nil
	}
	data, _, err := t.read(markFile)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "", nil
	case err != nil:
		return "", fmt.Errorf("configsync: %w: %w", errMarkUnread, err)
	}
	id, _ := markOf(data)
	return id, nil
}

// markTaken says a directory stands at the name of the mark: in the owner's
// own scope (kind), the only one the Worker marks. It is the user's, or it
// is not known whose; the Worker does not move it, and does nothing in the
// scope while it is there (Codex R12-H2; owner decision 30, item 1).
// errMarkUnread where what stands there cannot be looked at.
func (t tree) markTaken(kind string) (bool, error) {
	if kind != "user" {
		return false, nil
	}
	info, err := t.lstat(markFile)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	case err != nil:
		return false, fmt.Errorf("configsync: %w: %w", errMarkUnread, err)
	}
	return info.IsDir(), nil
}

// setMark marks the directory with the new id. It is called where the mark
// that stands there, if any, is not the one the record names (follow), so
// whatever stands there is not known to be the Worker's: a mark of another
// record or of one that was lost, or something of somebody's. A directory
// is left where it is, and the mark is not set (markTaken: a look does not
// come here with one, unless it was put there since it began). The rest is kept,
// whole, in the kept directory, replacing nothing, and nothing is removed
// for its form (Codex R9-H6, R10-H3). Where nothing stands there no kept
// directory is made.
//
// A directory put there between that look and the move comes out by the
// move. It goes back to its name, once, replacing nothing, and the mark is
// not set: the next look finds it there (markTaken). Where the name is
// taken again by then the directory stays in the kept directory, whole,
// and the log counts it; no path is marked for it, since there is none
// (Codex R9-H2; ADR-037).
func (t tree) setMark(id string) error {
	info, err := t.lstat(markFile)
	if err == nil && info.IsDir() {
		return errors.New("configsync: a directory stands at the name of the mark of the directory")
	}
	if err == nil {
		var to string
		if to, err = t.setAsidePath(markFile, markFile); err == nil {
			if info, err := t.lstat(to); err != nil || info.IsDir() {
				if back := t.renameOS(to, markFile, noReplace); back != nil {
					t.keptOne()
				}
				return errors.New("configsync: a directory was put at the name of the mark of the directory")
			}
			t.keptOne()
		}
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("configsync: keep what stands at the name of the mark of the directory: %w", err)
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
// as unsafe, and so are a directory deeper than a path may be and a name that
// was listed and then could not be seen (walk). The staging directory is the
// platform's and is left out.
func (t tree) scan() (map[string]string, error) {
	found, _, _, unseen, err := t.walk()
	for name := range unseen {
		found[name] = unsafe
	}
	return found, err
}

// walk is scan, with the size of each file it read, and the directories it
// listed: every name in one of those was come by. Of unseen it knows no more
// than the name, which was listed: a directory that could not be listed, and
// what was gone when its turn came. Nothing is said of what is there, or below
// it: it is no answer to "is that file gone" (Codex R15-H4, R17-H2).
func (t tree) walk() (found map[string]string, sizes map[string]int64, dirs, unseen map[string]bool, err error) {
	found, sizes, dirs, unseen = map[string]string{}, map[string]int64{}, map[string]bool{}, map[string]bool{}
	var walk func(dir string, depth int) error
	walk = func(dir string, depth int) error {
		entries, err := fs.ReadDir(t.root.FS(), dir)
		if t.listed != nil {
			t.listed(t, dir, entries, err)
		}
		if errors.Is(err, fs.ErrPermission) && dir != "." {
			// (Of the scope's directory itself it is an error: not to
			// see its files is not to see that they are gone.)
			found[dir], unseen[dir] = unsafe, true
			return nil
		}
		if errors.Is(err, fs.ErrNotExist) && dir != "." {
			// Gone since the directory above was listed, as a program's
			// own directory of a moment is: nothing of it is found, and
			// nothing follows from that. What the record knows at its name
			// and below keeps its word until a look that lists no such name
			// (survey).
			unseen[dir] = true
			return nil
		}
		if err != nil {
			return fmt.Errorf("configsync: list %s: %w", dir, err)
		}
		dirs[dir] = true
		for _, e := range entries {
			name := e.Name()
			if dir != "." {
				name = dir + "/" + name
			} else if ownName(name) {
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
				} else {
					unseen[name] = true
				}
			}
		}
		return nil
	}
	if err := walk(".", 1); err != nil {
		return nil, nil, nil, nil, err
	}
	return found, sizes, dirs, unseen, nil
}

// read returns the content of the file at name and its SHA-256. The
// caller looked at it first: a file is never larger than one of a revision
// may be when it is read here.
func (t tree) read(name string) ([]byte, string, error) {
	data, sum, _, err := t.readStamped(name)
	return data, sum, err
}

// errChanging: the file changed while it was read.
var errChanging = errors.New("configsync: the file changed while it was read")

// readStamped is read, with the stamp of the file read (stampOf): taken
// from the file opened, before and after it was read, and the same both
// times (else errChanging).
func (t tree) readStamped(name string) ([]byte, string, fileStamp, error) {
	f, err := t.open(name)
	if err != nil {
		return nil, "", fileStamp{}, err
	}
	defer f.Close()
	var data bytes.Buffer
	r, err := t.readOpen(name, f, &data)
	switch {
	case err != nil:
		return nil, "", fileStamp{}, err
	case r.before != r.after || r.sum == unsafe:
		return nil, "", fileStamp{}, errChanging
	}
	return data.Bytes(), r.sum, r.after, nil
}

// fileStamp is what a look knows of a file besides its content (stampOf).
type fileStamp struct {
	// all is which file it is, its inode change time (which no write
	// leaves as it was, and no program can set), its size and its
	// modification time. Two looks that find the same content under the
	// same all found a file nobody wrote in between.
	all string
	// written is the part of all that a writer changes who does not set
	// the times back: without the inode change time, which a change of the
	// mode, the owner, the links or an extended attribute changes too.
	written string
	// id is the part of both that says which file it is (fileID).
	id string
}

// stampOf is the stamp of the file info tells of.
func stampOf(info fs.FileInfo) fileStamp {
	stamp := writtenStamp(fileID(info), info.Size(), info.ModTime().UnixNano())
	stamp.all = stamp.written + inode(info)
	return stamp
}

// writtenStamp is the stamp of the file id, but for all.
func writtenStamp(id string, size, modified int64) fileStamp {
	return fileStamp{written: fmt.Sprintf("%s %d %d", id, size, modified), id: id}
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
	// whyCase: its name, or one above it, is in the revision in another
	// case, or as a file where this path has a directory. Of a held name: a
	// directory is in the place of what waits, and what the first look that
	// listed it found in it is held (survey).
	whyCase = "path.case_conflict"
	// whyMoving: it changed while it was read. The next look reads it
	// again.
	whyMoving = "file.changing"
	// whyMoved, with the name after it: the file is gone from its path, and
	// is held at that name. The first look after a start goes by it, and only
	// so that the removal waits on (heldAt).
	whyMoved = "file.moved:"
)

// local is what the directory of the owner's own scope holds that the
// revision it follows does not (ADR-016, decisions 1 to 3).
type local struct {
	// changes are what to publish, by path: the SHA-256 of the content
	// the file has now, "" for a file that is gone.
	changes map[string]string
	// content is the content of the changed files that are there, by
	// path, as it was read once; stamps, the stamps of those files as
	// they were read (stampOf).
	content map[string][]byte
	stamps  map[string]fileStamp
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
	// other is, of a removal, the files under another spelling of its name
	// that the revision does not have (fitting).
	other map[string][]string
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
	t.sp = t.spelling() // the names of a directory are listed once, for the ages too (saw)
	t.ids = map[string]string{}
	before := maps.Clone(l.Held)
	found, sizes, dirs, unseen, err := t.walk()
	if err != nil {
		return local{}, false, err
	}
	maps.Copy(unseen, t.unseen)
	walked := maps.Clone(found)
	lc = local{changes: map[string]string{}, content: map[string][]byte{}, stamps: map[string]fileStamp{}, unsynced: map[string]string{}}
	// A path the walk did not come by is looked at by itself: "not
	// listed" is not "gone". Under a directory that cannot be read, or
	// that is a link now, a file is unsafe and not a file that was
	// removed.
	//
	// A file that is found though it is not listed is there under
	// another spelling ("Foo" for "foo", where the file system takes
	// one for the other): it was renamed, and the walk came by it under the
	// name it has now. A revision of what is here has it under that name,
	// and not under this one; but it is here, and what the record says of
	// this name goes by what it holds (respelled). Unless the Worker never
	// put the file of this name here: then something is in its way. Or
	// unless no name the walk came by is this one but for case: the file
	// system takes more for one name than the rules of a revision do ("ss"
	// and "ß"), and then nothing can be said of it.
	sp := t.sp
	//
	// So is one with a directory in its place, which was listed: the file is
	// gone, and the files in the directory are new ones. Unless the name was
	// held. Then it stays held, as behind anything else that stands there: what
	// waits may come back (a branch with a directory of that name, and back).
	// And it may have been this directory all the while: what the first look
	// that lists it finds in it is held too, and has a word of its own from then
	// on. (One that cannot be listed is listed as such by the walk, and says
	// nothing; Codex R15-H4 in round 16.) A name of the revision, or one the
	// user is to resolve, says that a directory stands there.
	moved := map[string]bool{}                            // names nobody asked to publish that what is there now has under others
	respelled := map[string]string{}                      // what the other files hold that have a known name in another case
	cased := make(map[string]bool, len(walked)+len(dirs)) // the names the walk came by, but for their case
	for _, names := range []map[string]bool{keys(walked), dirs} {
		for q := range names {
			cased[fold(q)] = true
		}
	}
	for _, known := range []map[string]bool{keys(l.Files), l.Held, keys(l.Conflicts), l.waiting(), keys(l.RefusedFiles)} {
		for p := range known {
			if _, listed := found[p]; listed {
				continue
			}
			now, err := t.look(p)
			if err != nil {
				return local{}, false, fmt.Errorf("configsync: look at %s: %w", p, err)
			}
			if now == absent && hiddenBy(unseen, p) {
				// Its directory, or the file itself, may be what the walk
				// listed and could not see, renamed by case: this look does
				// not know (Codex R17-H2).
				now = unsafe
				found[p] = now
				continue
			}
			_, platform := l.Files[p]
			_, conflicting := l.Conflicts[p]
			if now == absent && (l.Held[p] || conflicting && !platform) {
				// Nothing is here in any case the file system takes for this
				// name: where it takes none, what the walk came by under
				// another case is what was held (ADR-016 decision 6), or was
				// in conflict with its removal (ADR-037 item 17).
				moved[p] = true
			}
			switch {
			case now == unsafe:
				// The walk came by it: a directory it listed, or what this
				// name leads to and has another case.
				seen := dirs[p]
				if !seen && cased[fold(p)] {
					how, err := sp.of(p)
					if err != nil {
						return local{}, false, err
					}
					seen = how == aliased
				}
				if seen && l.Held[p] && !(dirs[p] && l.Why[p] == whyCase) {
					moved[p] = true
				}
				if seen && !(dirs[p] && l.Held[p]) && !platform && !conflicting && !l.marks(p) {
					now = absent
				}
			case now != absent:
				how, err := sp.of(p)
				switch {
				case err != nil:
					return local{}, false, err
				case how == spelled:
					// It came to be since the walk.
				case how == aliased && !l.Unplaced[p] && !l.marks(p) && cased[fold(p)]:
					if l.Held[p] || conflicting && !platform {
						moved[p] = true
					} else {
						respelled[p] = now
					}
					now = absent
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

	// What was held, or in conflict with its removal from the scope, is not
	// published by the name it has now: nobody asked for that. All that is
	// there, in any case, is held (Codex round 14, R15-H4), and the name says
	// nothing more, but for a directory in its place: that is of the name.
	for p := range moved {
		l.goesOver(p, walked)
		for q := range dirs {
			if l.Held[p] && covers(p, q) && covers(q, p) {
				l.Held[q], found[q] = true, unsafe
			}
		}
		if l.Held[p] && !dirs[p] {
			delete(l.Held, p)
			changed = true
		}
	}

	// A file of the revision that was never put here: with nothing in
	// its place it is still to be written; with the revision's content
	// it is in place; with another, the two were made apart.
	for p := range l.Unplaced {
		if l.waits(p) {
			continue
		}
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

	// A held file that is gone is no longer held, nor is one that is read at a
	// name the revision has a file for: it is in place, or in conflict. This is
	// where a hold ends, by what was seen; else the user ends it (Add). A
	// conflict is over when the file is what the revision has for it.
	for p := range l.Held {
		if _, platform := l.Files[p]; found[p] == absent || platform && found[p] != unsafe {
			delete(l.Held, p)
			changed = true
		}
	}
	for p, c := range l.Conflicts {
		// This side is what the file is now, unless something that is
		// no file is there, or it cannot be read: then it is what was
		// read last, and the status says so (unsynced). The other side is
		// what the revision has now, in every case (ADR-016 decision 7;
		// Codex R16-H1). When they are the same the conflict is over: where
		// the file was read, that is. What it was when it was last read says
		// nothing of what it is (Codex R15-H2).
		mine, theirs := c.Mine, l.Files[p]
		now := found[p]
		if holds := respelled[p]; holds != "" {
			now = holds
		}
		if now != unsafe {
			mine = now
		}
		switch {
		case mine == theirs && now != unsafe:
			delete(l.Conflicts, p)
			changed = true
		case mine != c.Mine || theirs != c.Theirs:
			c.Mine, c.Theirs = mine, theirs
			l.Conflicts[p] = c
			changed = true
		}
	}
	for p, r := range l.RefusedFiles {
		if now := found[p]; now != unsafe && now != r.SHA256 {
			delete(l.RefusedFiles, p)
			changed = true
		}
	}
	// A path that waits for the user stays marked whatever it holds; what
	// it holds now, and the directory it was found in, is what the status,
	// the report and resolve go by: both in the same save (sees).
	in, err := t.self()
	if err != nil {
		return local{}, false, err
	}
	if l.sees(found, in) {
		changed = true
	}

	// A new path that is another name of a file that waits, waits with it
	// (sharing). Where that cannot be told now it is not sent now.
	//
	// So does a path of the revision with other content than it has there,
	// where that is a file the Worker took back or keeps (Codex R15-H5): it is
	// marked, as where the taking back finds it there (holdElsewhere). What is
	// held is not asked for it: a held file that was here before the Worker may
	// be a link of an agreed one.
	untold := map[string]bool{}
	for p, now := range found {
		has, platform := l.Files[p]
		_, conflicting := l.Conflicts[p]
		if now == has || conflicting || now == absent || now == unsafe || l.Held[p] || l.waits(p) {
			continue
		}
		among := l
		if platform {
			among = &ledger{}
		}
		if with, err := t.sharing(among, p, nil); err != nil {
			untold[p] = true
		} else if with != "" && platform {
			l.mark(map[string]conflict{p: {Base: has, Mine: now, Theirs: has}}, in)
			changed = true
		} else if with != "" {
			if l.Held == nil {
				l.Held = map[string]bool{}
			}
			l.Held[p], changed = true, true
		}
	}

	// A file the Worker took back that is at a path of the revision, as the
	// revision has it, is as agreed as any: the name by which the Worker knows it
	// goes (release), and what is written there from now on is an edit. Where the
	// name does not go the next look tries again, and such an edit waits until
	// then.
	agreed := map[string]bool{}
	for p, has := range l.Files {
		agreed[t.ids[p]] = agreed[t.ids[p]] || found[p] == has && !l.waits(p)
	}
	_ = fs.WalkDir(t.root.FS(), asideDir, func(name string, d fs.DirEntry, err error) error {
		switch {
		case err == nil && name == removedDir:
			return fs.SkipDir // what is there holds nothing back (sharing)
		case err == nil && d.Type().IsRegular():
			if file, err := t.entry(name); err == nil && file.names > 1 && agreed[file.ID] {
				_, _ = t.release(name)
			}
		}
		return nil
	})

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

	// The held files by what tells them (heldAt): their identity (byID), those
	// that are held since this look first, and of these the content, where no new
	// file that is not held has it too.
	held := map[string][]string{}
	for _, was := range []bool{false, true} {
		for _, p := range slices.Sorted(maps.Keys(l.Held)) {
			if before[p] != was || found[p] == absent {
				continue
			}
			if !was {
				held[found[p]] = append(held[found[p]], p)
			}
			if id := t.ids[p]; id != "" {
				held[byID+id] = append(held[byID+id], p)
			}
		}
	}
	for p, sum := range found {
		if l.Files[p] == absent && !l.Held[p] {
			delete(held, sum)
		}
	}

	// What a revision of these changes would hold, to check the rules
	// about a revision as a whole.
	holds := make(map[string]bool, len(l.Files))
	for p := range l.Files {
		holds[p] = true
	}
	// What a revision of these changes would hold in all, as far as it
	// is known here: the files of the revision that are as it has them,
	// and its manifest (a line to a file). More than a revision may hold
	// is not read to be sent.
	total := int64(256)
	for p, was := range l.Files {
		if total += int64(len(p)) + 80; found[p] == was {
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
			if now == unsafe {
				lc.unsynced[p] = whyUnsafe
			}
			continue
		}
		if l.waits(p) {
			// Not published before the user resolves it (ADR-037 A 2).
			continue
		}
		switch {
		case l.Held[p] && dirs[p]:
			lc.unsynced[p] = whyCase
			continue
		case now == unsafe, untold[p]:
			lc.unsynced[p] = whyUnsafe
			continue
		case now == absent && l.Unplaced[p]:
			// Never here, so not removed: it is written (missing).
			continue
		case now == absent:
			if at := t.heldAt(p, l, held, found, before); at != "" {
				lc.unsynced[p] = whyMoved + at
				continue
			}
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
		data, sum, stamp, err := t.readStamped(p)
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
		size := int64(len(data)) + int64(len(p)) + 80
		if total+size > configspec.MaxTotalBytes {
			lc.unsynced[p] = "tree.too_large"
			continue
		}
		total += size
		lc.changes[p], lc.content[p], lc.stamps[p] = now, data, stamp
		holds[p] = true
	}

	// The rules about a revision as a whole.
	byCase := map[string][]string{}
	for q := range found {
		if _, platform := l.Files[q]; !platform {
			byCase[fold(q)] = append(byCase[fold(q)], q)
		}
	}
	lc.other = map[string][]string{}
	for p, sum := range lc.changes {
		if same := byCase[fold(p)]; sum == absent && len(same) > 0 {
			lc.other[p] = same
		}
	}
	for p, why := range fitting(holds, lc.changes, lc.other, func(p string) bool {
		_, added := lc.changes[p]
		return added && l.Files[p] == ""
	}) {
		delete(lc.changes, p)
		delete(lc.content, p)
		lc.unsynced[p] = why
	}

	if t.last != nil {
		for p := range l.Files {
			if id := t.ids[p]; id != "" { // else what was seen before stays
				t.last[p] = sighting{id: id, ids: t.ids}
			}
		}
		maps.DeleteFunc(t.last, func(p string, _ sighting) bool { return l.Files[p] == absent })
	}

	if l.Drift != lc.drift || l.Pending != len(lc.changes) || l.Unsynced != len(lc.unsynced) || !sameText(l.Why, lc.unsynced) {
		l.Drift, l.Pending, l.Unsynced, l.Why = lc.drift, len(lc.changes), len(lc.unsynced), lc.unsynced
		changed = true
	}
	return lc, changed, nil
}

// hiddenBy says whether p, for all that is known, is or is below one of the
// names of unseen (walk), in any case.
func hiddenBy(unseen map[string]bool, p string) bool {
	for name := range unseen {
		if covers(name, p) {
			return true
		}
	}
	return false
}

// goesOver has what a walk found under the name p in any case, or below it,
// held, but for the files of the revision: a word of the record on a name
// nothing is at any more (ADR-016 decision 6).
func (l *ledger) goesOver(p string, walked map[string]string) {
	for q := range walked {
		if _, platform := l.Files[q]; !platform && covers(p, q) {
			if l.Held == nil {
				l.Held = map[string]bool{}
			}
			l.Held[q] = true
		}
	}
}

// sighting is what the surveys remember of a file of the revision: its identity
// in the last one that found it (where it is held once it was gone from its path,
// in that one), those of all files there were when it was last at its path, by
// name (one map for all), and the held name it was found at.
type sighting struct {
	id  string
	ids map[string]string
	at  string
}

// heldAt is the held name at which the file is now that the revision has at p
// and that is gone from there, "" for none. The removal of p waits as long:
// nobody asked to publish the file under that name, whatever it is held for (it
// was moved onto a held name or into a held directory, or it is another name of
// something that waits), and the other PCs would lose it. Added, both go out
// together; deleted there, or moved on, the removal goes.
//
// It is the file with the identity that was last seen at p, unless it had the
// other name already then (a hard link, and p was deleted); it stays that file
// however it is saved. Where the name it was found at is gone, and no other has
// that identity, it may be whatever is held since this look (not in before): it
// was saved as it was moved on, or moved on before anybody saw which file it
// was. Nobody can tell, so the removal waits, and the status names that file
// (Codex R17-H4; ADR-037). But not for what was another file already when p was at
// its path: a hard link of one that is still there, or one renamed by case. (That
// it has the identity of a file that is gone says nothing: a file system gives
// the number to the next one made.) Where nothing is remembered, in the first look after a
// start, it is what the last look said it is (whyMoved), as long as that name is
// held and something is there: a record that says anything else says nothing.
// Else it is one that is held since this look and has the content that the
// revision has at p, if no other new file has that. (A held copy that was there
// before keeps nothing back: p was deleted. What was moved onto a held name
// while the Worker did not run cannot be told from that, and is not.)
func (t tree) heldAt(p string, l *ledger, held map[string][]string, found map[string]string, before map[string]bool) string {
	was, seen := t.last[p]
	near, at := held[byID+was.id], ""
	if !seen {
		was.at, near = MovedTo(l.Why[p]), held[l.Files[p]]
	}
	if l.Held[was.at] && found[was.at] != absent {
		at = was.at
	}
	for _, q := range near {
		if at == "" && (!seen || was.ids[q] != was.id) {
			at = q
		}
	}
	another := func(q string) bool {
		for r, id := range was.ids {
			if r != p && id == t.ids[q] && (t.ids[r] == id || fold(r) == fold(q)) {
				return true
			}
		}
		return false
	}
	for _, q := range slices.Sorted(maps.Keys(l.Held)) {
		if at == "" && was.at != "" && !before[q] && found[q] != absent && !another(q) {
			at = q
		}
	}
	if at != "" {
		// Not the names of this look: one that was made of it since p was seen
		// is a name of it, and not one it had. (After a start the names of the
		// first look are all there is to go by.)
		if was.id, was.at = t.ids[at], at; was.ids == nil {
			was.ids = t.ids
		}
	}
	if t.last != nil {
		t.last[p] = was
	}
	return at
}

// fitting returns the changes a revision that is to hold the paths of holds
// leaves out, each with the rule: the new files it cannot hold (leftOut),
// and the removals that would go without them. A directory renamed by case
// here, whose files are left out because the revision has other files in it
// under its former name, is not sent as the removal of what was in it: the
// other PCs would lose files nobody deleted (sweep of round 14, N1). So no
// removal goes of a path that a file left out for its spelling has a name
// on the way of, or all of it, in another case: what was removed in that
// directory, moved in it, or renamed with it cannot be told apart. All of it
// goes once the names agree. And no removal goes of a path that is here in
// another case (other), unless a file with that name goes too: it was
// renamed, and where it is not sent, whatever the reason (it is not text, it
// cannot be read, it is still being saved, it is held), the other PCs would
// lose it (Codex R15-H6). A file the revision never had holds nothing up.
// The paths of the removals that stay are put into holds. changes are what
// was changed, by path: "" for a removal.
//
// It is the one rule for a revision of every change (survey) and for one of
// a part of them (Syncer.settled).
func fitting(holds map[string]bool, changes map[string]string, other map[string][]string, isNew func(string) bool) map[string]string {
	stay := map[string]string{}
	for {
		left := leftOut(holds, isNew)
		spellings := map[string][]string{} // of the names files are left out for, by what they fold to
		for p, why := range left {
			if why != whyCase {
				continue
			}
			for _, name := range append(levels(p), p) {
				if k := fold(name); !slices.Contains(spellings[k], name) {
					spellings[k] = append(spellings[k], name)
				}
			}
		}
		more := false
		for p, sum := range changes {
			if sum != absent || stay[p] != "" || holds[p] {
				continue
			}
			goes := func(q string) bool { return changes[q] != absent && left[q] == "" }
			if same := other[p]; len(same) > 0 && !slices.ContainsFunc(same, goes) {
				stay[p], holds[p], more = whyCase, true, true
				continue
			}
			for _, name := range append(levels(p), p) {
				if slices.ContainsFunc(spellings[fold(name)], func(s string) bool { return s != name }) {
					stay[p], holds[p], more = whyCase, true, true
					break
				}
			}
		}
		if !more {
			maps.Copy(stay, left)
			return stay
		}
	}
}

// leftOut returns the new files a revision that holds the paths of holds
// leaves out, each with the rule it would break, so that the rest is
// within the rules about a revision as a whole (the files that are not new
// stay): two names that differ only in case, or a file where another path
// has a directory (collisions: the Control Plane names the later of the
// two, which may be the revision's; the new one is left out), and more
// files than one may hold (the new ones last in order of their paths). The
// size of a revision is not judged here: see survey.
func leftOut(holds map[string]bool, isNew func(string) bool) map[string]string {
	names := make([]string, 0, len(holds))
	for p := range holds {
		names = append(names, p)
	}
	sort.Strings(names)
	out := map[string]string{}
	for _, p := range collisions(names, isNew) {
		out[p] = whyCase
	}
	over := len(holds) - len(out) - configspec.MaxFiles
	for i := len(names) - 1; i >= 0 && over > 0; i-- {
		if p := names[i]; isNew(p) && out[p] == "" {
			out[p] = "tree.too_many_files"
			over--
		}
	}
	return out
}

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
		k := fold(name)
		if groups[k] == nil {
			groups[k] = map[variant][]string{}
		}
		v := variant{name, dir}
		groups[k][v] = append(groups[k][v], p)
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
