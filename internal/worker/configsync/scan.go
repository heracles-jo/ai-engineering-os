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
	// listed it found in it is held (goesOver).
	whyCase = "path.case_conflict"
	// whyMoving: it changed while it was read. The next look reads it
	// again.
	whyMoving = "file.changing"
	// whyMoved, with the name after it: the file is gone from its path, and
	// is held at that name. The first look after a start goes by it, and only
	// so that the removal waits on (wentTo).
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
	// needs is, of a removal, what it does not go without (fitting).
	needs map[string][]need
}

// need is what a removal goes with: one of files, new ones, that goes out too. Else it
// stays, for the reason why.
type need struct {
	files []string
	why   string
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
	found, sizes, dirs, unseen, err := t.walk()
	if err != nil {
		return local{}, false, err
	}
	maps.Copy(unseen, t.unseen)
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
	// gone, and the files in the directory are new ones. Unless the name is
	// held: what is held, or in conflict with its removal, and has another name
	// now is held by that one before anything is asked of it (goesOver). (One that
	// cannot be listed is listed as such by the walk, and says nothing; Codex R15-H4
	// in round 16.) A name of the revision, or one the user is to resolve, says that a
	// directory stands there.
	if err := t.bearings(*l, found); err != nil {
		return local{}, false, err
	}
	changed = l.goesOver(keys(found), dirs, t.distinct)
	respelled := map[string]string{}                     // what the other files hold that have a name of the revision in another case
	cased := make(map[string]bool, len(found)+len(dirs)) // the names the walk came by, but for their case
	for _, names := range []map[string]bool{keys(found), dirs} {
		for q := range names {
			cased[fold(q)] = true
		}
	}
	for _, known := range []map[string]bool{keys(l.Files), l.Held, keys(l.Conflicts), l.waiting(), keys(l.RefusedFiles)} {
		for p := range known {
			if _, platform := l.Files[p]; platform && l.Held[p] && hiddenBy(unseen, p) {
				found[p] = unsafe // what waits may be there: whose this is, nobody can say
			}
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
					if platform {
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
	// name the revision has a file for: it is in place, or in conflict. Neither is said of
	// one that may be, in another case, in a directory that this look did not see. This is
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

	if l.nothingToAsk(found) {
		changed = true
	}

	// Nothing of a file goes out while another name of it waits (besides): a new
	// path waits with it, held; a path of the revision with other content than it
	// has there is marked; and where nobody can tell, neither is sent now. cleared
	// is which file was found free at each path: what is read below is that one.
	cleared, untold := map[string]string{}, map[string]bool{}
	who := t.whoWaits(l)
	for _, p := range slices.Sorted(maps.Keys(found)) {
		now, has := found[p], l.Files[p]
		_, platform := l.Files[p]
		_, conflicting := l.Conflicts[p]
		if now == has || conflicting || now == absent || now == unsafe || l.Held[p] && !platform || l.waits(p) {
			continue
		}
		id, name, err := t.besides(p, nil, who)
		switch cleared[p] = id; {
		case err != nil:
			untold[p] = true
		case name == "":
		case platform:
			l.mark(map[string]conflict{p: {Base: has, Mine: now, Theirs: has}}, in)
			changed = true
		default:
			if l.Held == nil {
				l.Held = map[string]bool{}
			}
			l.Held[p], changed = true, true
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

	// The names that wait and hold something, for the removals (wentTo); and the
	// content of those that wait since the last survey, which says of each that it is held
	// (ledger.Why, until this one says its own at the end): an application may have said so
	// since then, and have been stopped (M21-1). Of a mark nothing says since when it is there. What a removal
	// goes out with is judged after everything else of this look (fitting).
	var wait []string
	since, moved := map[string]string{}, map[string]string{}
	lc.needs = map[string][]need{}
	for _, p := range slices.Sorted(maps.Keys(found)) {
		if found[p] == absent || !l.holdsBack(p) {
			continue
		}
		if wait = append(wait, p); l.Why[p] != whyHeld && since[found[p]] == "" {
			since[found[p]] = p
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
			// The other PCs would lose a file its user only moved to where it
			// waits (moved). It goes only with what they have it by instead.
			at := MovedTo(l.Why[p])
			if at == "" {
				at = t.wentTo(p, wait, since[was])
			}
			if at != "" {
				moved[p] = at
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
		if err != nil || sum != now || stamp.id != cleared[p] {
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
	isNew := func(p string) bool {
		_, added := lc.changes[p]
		return added && l.Files[p] == ""
	}
	for p, sum := range lc.changes {
		if same := byCase[fold(p)]; sum == absent && len(same) > 0 {
			lc.needs[p] = []need{{same, whyCase}}
		}
	}
	for p, at := range moved {
		// A file with its identity is at a name that waits: nothing else is it. Where
		// only the content tells, for this Worker has not seen the file since it
		// started, a new one that goes out with it is as good.
		_, seen := t.last[p]
		var as []string
		for q, sum := range lc.changes {
			if !seen && sum == l.Files[p] && isNew(q) {
				as = append(as, q)
			}
		}
		lc.needs[p] = append([]need{{as, whyMoved + at}}, lc.needs[p]...)
	}
	left := fitting(holds, lc.changes, lc.needs, isNew)
	for p, why := range left {
		delete(lc.changes, p)
		delete(lc.content, p)
		lc.unsynced[p] = why
	}
	for p, at := range moved {
		// The record says it as long as the removal is not sent, also where it is to go
		// with a new file: that one may be gone, or another, at the next look, which may be
		// one after a start.
		lc.unsynced[p] = whyMoved + at
		if MovedTo(left[p]) != "" && MovedTo(t.why[p]) != "" {
			// Seen so in two looks running (a program that saves by moving the file
			// aside is done by then), whatever became of it since: the path waits for
			// its user.
			l.mark(map[string]conflict{p: {Base: l.Files[p], Mine: absent, Theirs: l.Files[p]}}, in)
			delete(lc.unsynced, p)
			delete(t.last, p) // the user's word is the last on it
			changed = true
		}
	}

	if t.last != nil {
		for _, names := range []map[string]bool{keys(l.Files), l.Held, keys(l.Conflicts)} {
			for p := range names {
				// Not while what waits by p may be where nobody can look: what is at p
				// now is then not known to be that. What was seen before stays.
				_, conflicting := l.Conflicts[p]
				seen := !l.Held[p] && !conflicting || mayBeIn(unseen, p) == ""
				if id := t.ids[p]; id != "" && found[p] != absent && seen {
					t.last[p] = sighting{id, t.ids, t.made}
				}
			}
		}
		maps.DeleteFunc(t.last, func(p string, _ sighting) bool { return l.Files[p] == absent && !l.taken(p) })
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

// mayBeIn is a directory of shut, none of which could be listed, in which what has the
// name p may be under another case of it, "" for none.
func mayBeIn[V any](shut map[string]V, p string) string {
	for _, at := range slices.Sorted(maps.Keys(shut)) {
		if at == "." || at != p && covers(at, p) {
			return at
		}
	}
	return ""
}

// sighting is what the surveys remember of a file of the revision, or of what waits by a
// name: its identity in the last one that found it there, and those of all files there
// were then, by name, and when some were made (one map for all: tree.ids, tree.made).
type sighting struct {
	id        string
	ids, made map[string]string
}

// bearings reads which objects stand at the names by which something waits in l, and beside
// them in another case, of what the walk found (tree.ids, tree.made). An identity alone is
// not enough to tell one from another: Linux gives it at once to the next file that is made.
func (t *tree) bearings(l ledger, found map[string]string) error {
	names := map[string]bool{} // but for their case
	for _, of := range []map[string]bool{l.Held, keys(l.Conflicts)} {
		for p := range of {
			if l.taken(p) {
				names[fold(p)] = true
			}
		}
	}
	t.made = map[string]string{}
	for p := range found {
		if len(names) == 0 {
			return nil
		}
		if !slices.ContainsFunc(append(levels(p), p), func(at string) bool { return names[fold(at)] }) {
			continue
		}
		switch o, err := t.entry(p); {
		case err == nil:
			if t.made[p] = o.Born; t.ids[p] == "" {
				t.ids[p] = o.ID // of no file: the walk has those
			}
		case !errors.Is(err, fs.ErrNotExist): // the walk could look at it just now
			return fmt.Errorf("configsync: look at %s: %w", p, err)
		}
	}
	return nil
}

// distinct says that q, another case of the name p by which something waits, is another file
// than that, where both stand: p has the very object the last look saw there, or q has. It
// says no where nothing is remembered: in the first look after a start, and outside a survey.
func (t tree) distinct(p, q string) bool {
	was := t.last[p]
	same := func(at string) bool {
		return was.ids[at] != "" && t.ids[at] == was.ids[at] && t.made[at] == was.made[at]
	}
	return same(p) || same(q)
}

// wentTo is a name that waits (of wait: held or uncertain, and something is there)
// at which the file is now that the revision has at p and that is gone from there,
// "" for none: one with its identity, which it had not when the file was at p (that
// is a hard link, and p was deleted). In the first look after a start nothing is
// remembered: then it is one that waits since the look before and has the content the
// revision has at p (alike).
func (t tree) wentTo(p string, wait []string, alike string) string {
	was, seen := t.last[p]
	if !seen {
		return alike
	}
	for _, q := range wait {
		if id := t.ids[q]; id != "" && id == was.id && was.ids[q] != id {
			return q
		}
	}
	return ""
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
// goes once the names agree. And no removal goes without what it needs (needs): of a
// path that is here in another case, a file with that name, for it was renamed, and
// where it is not sent, whatever the reason (it is not text, it cannot be read, it is
// still being saved, it is held), the other PCs would lose it (Codex R15-H6); of a file
// that looks as moved to where it waits, a new file that has what it held (R20-M1: asked
// before the rest was left out, one that then was not sent let the removal go alone). A
// file the revision never had holds nothing up.
// The paths of the removals that stay are put into holds. changes are what
// was changed, by path: "" for a removal.
//
// It is the one rule for a revision of every change (survey) and for one of
// a part of them (Syncer.settled).
func fitting(holds map[string]bool, changes map[string]string, needs map[string][]need, isNew func(string) bool) map[string]string {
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
			if i := slices.IndexFunc(needs[p], func(n need) bool { return !slices.ContainsFunc(n.files, goes) }); i >= 0 {
				stay[p], holds[p], more = needs[p][i].why, true, true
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
