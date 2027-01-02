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
	"time"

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
		entries, err := t.list(dir)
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
	// changed is its inode change time, as a time of making is told (bornText), "" where the
	// system does not say (tree.stays).
	changed string
}

// stampOf is the stamp of the file info tells of.
func stampOf(info fs.FileInfo) fileStamp {
	stamp := writtenStamp(fileID(info), info.Size(), info.ModTime().UnixNano())
	stamp.all = stamp.written + inode(info)
	if at := touched(info); !at.IsZero() {
		stamp.changed = bornText(at.Unix(), int64(at.Nanosecond()))
	}
	return stamp
}

// writtenStamp is the stamp of the file id, but for all.
func writtenStamp(id string, size, modified int64) fileStamp {
	return fileStamp{written: fmt.Sprintf("%s %d %d", id, size, modified), id: id}
}

// Why a file of the directory is not sent, where no rule of a revision
// names it. Each is a rule as any other, not what is said of a file: reason.
const (
	// whyHeld: it was here before the Worker kept a record of the
	// directory, and its owner has not added it.
	whyHeld string = "held"
	// whyUnsafe: a link, something that cannot be read, a file larger
	// than one of a revision may be.
	whyUnsafe string = "file.unsafe"
	// whyCase: its name, or one above it, is in the revision in another
	// case, or as a file where this path has a directory. Of a held name: a
	// directory is in the place of what waits.
	whyCase string = "path.case_conflict"
	// whyMoving: it changed while it was read. The next look reads it
	// again.
	whyMoving string = "file.changing"
	// whyMoved, with a name after it, and the rule before it where one keeps back what is there
	// now (because): the file left its path, whatever is there now, and may be
	// what is at that name, which waits, or in it, a directory that nobody can list. Its
	// removal waits by this word, also after a start (survey).
	whyMoved string = "file.moved:"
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
	unsynced map[string]reason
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
	why   reason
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
	t.ids = map[string]fileStamp{}
	if err := t.beforeReading(l); err != nil {
		return local{}, false, err
	}
	found, sizes, dirs, unseen, err := t.walk()
	if err != nil {
		return local{}, false, err
	}
	var shut []string // the directories that nobody can list
	for _, d := range slices.Sorted(maps.Keys(unseen)) {
		if found[d] == unsafe {
			shut = append(shut, d)
		}
	}
	maps.Copy(unseen, t.unseen)
	lc = local{changes: map[string]string{}, content: map[string][]byte{}, stamps: map[string]fileStamp{}, unsynced: map[string]reason{}}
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
	// held: something is there, and what waits by the name may come back (a branch with a
	// directory of that name, and back). (One that
	// cannot be listed is listed as such by the walk, and says nothing; Codex R15-H4
	// in round 16.) A name of the revision, or one the user is to resolve, says that a
	// directory stands there.
	//
	// First everything that is there has a word of its own where it waits by another's.
	alias, err := t.aliases(*l)
	if err != nil {
		return local{}, false, err
	}
	changed = l.goesOver(keys(found), dirs, alias)
	respelled := map[string]string{}                     // what the other files hold that have a name of the revision in another case
	cased := make(map[string]bool, len(found)+len(dirs)) // the names the walk came by, but for their case
	for _, names := range []map[string]bool{keys(found), dirs} {
		for q := range names {
			cased[fold(q)] = true
		}
	}
	for _, known := range []map[string]bool{keys(l.Files), l.Held, keys(l.Conflicts), l.waiting(), keys(l.RefusedFiles)} {
		for p := range known {
			if l.speaks(p) && hiddenBy(unseen, p) {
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

	came := t.arrivals(l, found, shut)

	// A held file that is gone is no longer held, nor is one that is read at a
	// name the revision has a file for: it is in place, or in conflict. Neither is said of
	// one that may be, in another case, in a directory that this look did not see, nor of
	// one below a mark: until that ends nothing is said to be in conflict there. This is
	// where a hold ends, by what was seen; else the user ends it (Add).
	for p := range l.Held {
		if _, platform := l.Files[p]; found[p] == absent || platform && found[p] != unsafe && !l.waits(p) {
			delete(l.Held, p)
			changed = true
		}
	}
	// A file of the revision that was never put here: with nothing in
	// its place it is still to be written; with the revision's content
	// it is in place; with another, the two were made apart. Not while something waits by
	// that name in another case, or by one above it: nothing is put there.
	by := l.words()
	for p := range l.Unplaced {
		if l.waits(p) {
			continue
		}
		want, has := l.Files[p]
		switch now := found[p]; {
		case !has || now == want:
			delete(l.Unplaced, p)
			changed = true
		case now == absent && by.over(p) != "":
			found[p] = unsafe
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

	// A conflict is over when the file is what the revision has for it.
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
	// is which file was found free at each path: what is read below is that one. (One that
	// cannot be read is asked about too: which file it is can be told, and once it can be read
	// its other name may be gone.)
	cleared, untold := map[string]string{}, map[string]bool{}
	who := t.whoWaits(l)
	for _, p := range slices.Sorted(maps.Keys(found)) {
		now, has := found[p], l.Files[p]
		_, platform := l.Files[p]
		_, conflicting := l.Conflicts[p]
		if now == has || conflicting || now == absent || l.Held[p] && !platform || l.waits(p) {
			continue
		}
		if now == unsafe {
			// (Where that cannot be told, a link on the way for one, besides says what is there.)
			if how, err := t.spellings().of(p); err == nil && how == aliased {
				continue // the volume takes it for another name, and that is the file: no second one
			}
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
			l.hold(p)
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

	// The names that wait and hold something, for the removals (wentTo), but for one that is
	// only in conflict: whether a removal waits for that is not decided (BL-318); and the
	// content of those that wait since the last survey, which says of each that it is held
	// (ledger.Why, until this one says its own at the end): an application may have said so
	// since then, and have been stopped (M21-1). Of a mark nothing says since when it is there. What a removal
	// goes out with is judged after everything else of this look (fitting).
	var wait []string
	since, moved := map[string]string{}, map[string]string{}
	lc.needs = map[string][]need{}
	waits := l.holding()
	for _, p := range slices.Sorted(maps.Keys(found)) {
		if _, conflicting := l.Conflicts[p]; found[p] == absent || !waits(p) || conflicting && !l.Held[p] && !l.waits(p) {
			continue
		}
		if wait = append(wait, p); RuleOf(l.Why[p]) != whyHeld && since[found[p]] == "" {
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
				lc.unsynced[p] = reason(whyUnsafe)
			}
			if dirs[p] && l.speaks(p) {
				lc.unsynced[p] = reason(whyCase) // a directory, and this look listed it (words)
			}
			continue
		}
		if l.waits(p) {
			// Not published before the user resolves it (ADR-037 A 2).
			if at := MovedTo(l.Why[p]); now == absent && at != "" {
				lc.unsynced[p] = because("", at) // why it is asked about
			}
			continue
		}
		if was != "" && !l.Unplaced[p] {
			// The other PCs would lose a file its user only moved to where it waits, or to where
			// nobody sees it. So the look in which it leaves its name says where it may be,
			// whatever is at the name now, and that stands (Why) until the user says what
			// became of it, or a file of this name went out. A look that cannot see the name has
			// nothing of its own to say of that, and takes nothing back (R28-M1).
			at := MovedTo(l.Why[p])
			// (A file at another case of it is at this name.)
			if at == "" && !hiddenBy(unseen, p) && (now == absent && respelled[p] == "" || t.isAnother(p, came.born)) {
				if at = t.wentTo(p, wait, since[was]); at == "" {
					at = t.cameTo(p, came, wait)
				}
			}
			if at != "" {
				moved[p] = at
			}
		}
		switch {
		case l.Held[p] && dirs[p]:
			lc.unsynced[p] = reason(whyCase)
			continue
		case now == unsafe, untold[p]:
			lc.unsynced[p] = reason(whyUnsafe)
			continue
		case now == absent && l.Unplaced[p]:
			// Never here, so not removed: it is written (missing).
			continue
		case now == absent:
			lc.changes[p] = "" // (only with what the others have it by instead: needs)
			delete(holds, p)
			continue
		case was == "" && l.Held[p]:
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
				lc.unsynced[p] = reason(rule)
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
			lc.unsynced[p] = reason(whyMoving)
			lc.moving = true
			continue
		}
		if broken := configspec.CheckContent(data); len(broken) > 0 {
			lc.unsynced[p] = reason(broken[0].Rule)
			continue
		}
		if r, refused := l.RefusedFiles[p]; refused && r.SHA256 == now {
			lc.unsynced[p] = reason(r.Rule)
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
			lc.needs[p] = []need{{same, reason(whyCase)}}
		}
	}
	for p, at := range moved {
		if respelled[p] != "" {
			continue // what is there goes out in its place, as at the name itself, or nothing does (whyCase; no revision has both: repo.go refuses it)
		}
		// A file with its identity is at a name that waits: nothing else is it. Where
		// only the content tells, for no look since the start has seen the file there, a new one
		// that goes out with it may be the file, renamed, if it was made before the record that
		// was found then: a copy made since is not, and the file is where it waits (28 (neo)).
		// That holds of a record which says that the file was at p. Of any other the file may have been gone before: said
		// to be elsewhere (L27-1), or nobody could see the name (R28-M1). What was made in between is before that
		// record too, and no file takes the removal along.
		renamed := t.lastAt(p).id == "" && t.thereAtStart(p, l.Files[p])
		var as []string
		for q, sum := range lc.changes {
			if renamed && sum == l.Files[p] && isNew(q) && t.madeBefore(q, came.born) {
				as = append(as, q)
			}
		}
		lc.needs[p] = append([]need{{as, because("", at)}}, lc.needs[p]...)
	}
	left := fitting(holds, lc.changes, lc.needs, isNew)
	for p, why := range left {
		delete(lc.changes, p)
		delete(lc.content, p)
		lc.unsynced[p] = why
	}
	for p := range l.Held { // each says why, also below a mark: the next look asks for it (came)
		if lc.unsynced[p] == "" && !l.marks(p) {
			lc.unsynced[p] = reason(whyHeld)
		}
	}
	for p, at := range moved {
		// The record says it as long as the removal is not sent, also where it is to go
		// with a new file: that one may be gone, or another, at the next look, which may be
		// one after a start. What keeps back the file that is at the name now is said
		// beside it: only by that rule does its user know what to put right (M26-1 in round 26).
		rule := RuleOf(lc.unsynced[p])
		if rule == whyHeld || found[p] == absent && left[p] != "" { // no rule, or nothing is here that it keeps back
			rule = ""
		}
		lc.unsynced[p] = because(rule, at)
		if MovedTo(left[p]) != "" && MovedTo(t.why[p]) != "" {
			// Seen so in two looks running (a program that saves by moving the file
			// aside is done by then), whatever became of it since: the path waits for
			// its user.
			l.mark(map[string]conflict{p: {Base: l.Files[p], Mine: absent, Theirs: l.Files[p]}}, in)
			changed = true
		}
	}

	if t.last != nil {
		before := t.last[everyName].past
		look := before.number() + 1
		// With the files of the revision, those on their way to it: by the next survey they may be of the
		// revision, and gone from their names.
		ours, all := map[string]string{}, []map[string]string{l.Files, lc.changes}
		for _, sent := range l.proposals() {
			all = append(all, sent.Changes)
		}
		for _, files := range all {
			for p, sum := range files {
				if sum != absent && ours[p] == absent {
					ours[p] = sum
				}
			}
		}
		for p := range ours {
			was, known := t.last[p]
			id := t.ids[p].id
			_, conflicting := l.Conflicts[p]
			switch {
			case found[p] == absent && (conflicting || l.speaks(p) || slices.ContainsFunc(levels(p), l.marks)):
				if l.speaks(p) || conflicting && t.wentTo(p, wait, "") != "" { // (it was there already when the user was asked)
					was = sighting{}
				}
				was.decided = true
				t.last[p] = was
			case found[p] == unsafe && was.id == "":
				// Something is at its name, or at that of a directory above it, and whether it is the file nobody
				// can tell: what comes elsewhere from here on may be that (lastAt; 28 (deo)).
				if !known {
					t.last[p] = sighting{look: before.number()}
				}
			case id != "" && found[p] != absent:
				now := sighting{id: id, look: look, agreed: was.agreed}
				if found[p] == ours[p] {
					now.agreed = &sighting{id: id, look: look}
				}
				t.last[p] = now
			}
		}
		maps.DeleteFunc(t.last, func(p string, _ sighting) bool { return ours[p] == absent })
		asked := map[int]bool{}
		for _, s := range t.last {
			asked[s.look] = true
			if s.agreed != nil {
				asked[s.agreed.look] = true
			}
		}
		now := before.next(t.ids, shut, asked)
		now.there = maps.Clone(now.there) // (before stays as it is)
		maps.DeleteFunc(now.there, func(p, sum string) bool {
			_, conflicting := l.Conflicts[p]
			return l.Files[p] != sum || found[p] == unsafe || untold[p] || l.Unplaced[p] || conflicting
		})
		t.last[everyName] = sighting{past: now}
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

// sighting is what the surveys remember of a file of the revision: its identity in the
// last one that found it there, and which survey that was (past tells of every other name then). Without an
// identity none found it there, and look is the last survey before one that could not tell.
type sighting struct {
	id   string
	look int
	// decided: it was in conflict or marked, or below a mark, while nothing was there. The
	// user's word is the last on that: what comes elsewhere since is not this file (cameTo).
	decided bool
	// agreed is that of the last survey that found there what the revision has: the file the
	// other PCs have. It may have gone while another was put at its name.
	agreed *sighting
	// past is what is remembered of no single file (everyName).
	past *past
}

// everyName is where past is remembered: it is no path.
const everyName = "/"

// past is what the surveys before found at every name. All of it is kept of the last one only.
// Of an older one a sighting may be, as long as a file is gone, or other than the revision, and
// nothing goes out: with this PC offline that may be days, and many such files. So of these
// surveys only that is kept which was other at the next one.
type past struct {
	look int                  // the number of the last survey
	ids  map[string]fileStamp // what it found (tree.ids)
	shut []string             // the directories it could not list
	was  map[string][]until   // what the names had before, the oldest first
	// written is the date of the record that this Worker found when it started: when the last survey began that was
	// written down (writtenAt). since is that less the margin: what came later it may not tell of (touched, madeBefore).
	written, since string
	// there are the files of the revision that this record had in their places (ledger.seenThere), less each that became
	// another in the revision since, or of which a survey could not tell: no Worker that starts later would say it of those.
	there map[string]string
	// dated is the date that a survey of this Worker gave the record last, zero for none. reads and last are what
	// writtenAt said of the record then: where it says something else, another wrote it since, or the clock was set back.
	dated, reads, last time.Time
}

// found is written and since, "" where nothing is remembered.
func (h *past) found() (written, since string) {
	if h == nil {
		return "", ""
	}
	return h.written, h.since
}

// outdated says that the record of l, which reads so now and holds all that this survey found, is to be written again for
// its date: another wrote it since a survey dated it, or the survey, which began at began, found what a Worker that starts
// later would ask about by that date, and would not by the new one. That is a file that waits and was touched since, and
// a file of the revision that was made since (put back by a command, or saved as it was): touched, madeBefore. What waits
// and is touched again and again is left until it rests for the margin. So nothing is written where nothing happens, and
// once where something did.
func (t tree) outdated(l ledger, reads, last, began time.Time, margin time.Duration) bool {
	h := t.last[everyName].past
	if !reads.Equal(h.reads) || !last.Equal(h.last) {
		return true
	}
	dated, since := textOf(h.dated, 0), textOf(h.dated, -margin)
	now, rested := textOf(began, 0), textOf(began, -margin)
	waits, born := l.holding(), map[string]string{}
	t.ids = h.ids // (made asks of these)
	for q, is := range h.ids {
		if waits(q) {
			if !before(is.changed, since) && before(is.changed, rested) {
				return true
			}
		} else if l.Files[q] != "" && !before(is.changed, dated) { // (what was not touched since was not made since)
			if made := t.made(q, born); !before(made, dated) && before(made, now) {
				return true
			}
		}
	}
	return false
}

// until says that a name had stamp (none: nothing was there) up to the survey look.
type until struct {
	look  int
	stamp fileStamp
}

// number is that of the last survey, 0 where none is remembered.
func (h *past) number() int {
	if h == nil {
		return 0
	}
	return h.look
}

// at is what the name q had at the survey look, which a sighting is of.
func (h *past) at(q string, look int) fileStamp {
	if h == nil || look == 0 {
		return fileStamp{}
	}
	for _, u := range h.was[q] {
		if look <= u.look {
			return u.stamp
		}
	}
	return h.ids[q]
}

// next is the past with one survey more, which found ids and could not list shut. Of those before
// it tells what they found where asked says that a sighting is of them. h stays as it is: a look
// that fails goes back to it.
func (h *past) next(ids map[string]fileStamp, shut []string, asked map[int]bool) *past {
	out := &past{look: h.number() + 1, ids: ids, shut: shut}
	if out.written, out.since = h.found(); h != nil {
		out.dated, out.reads, out.last, out.there = h.dated, h.reads, h.last, h.there
	}
	looks := slices.Sorted(maps.Keys(asked))
	looks = slices.DeleteFunc(looks, func(n int) bool { return n == 0 || n >= out.look })
	if h == nil || len(looks) == 0 {
		return out
	}
	out.was = map[string][]until{}
	add := func(q string) {
		if out.was[q] != nil {
			return
		}
		all, since := h.was[q], 0
		if h.ids[q] != ids[q] {
			all = append(slices.Clone(all), until{h.look, h.ids[q]})
		}
		for _, u := range all {
			if i, _ := slices.BinarySearch(looks, since+1); i < len(looks) && looks[i] <= u.look {
				out.was[q] = append(out.was[q], u)
			}
			since = u.look
		}
	}
	for q := range h.was {
		add(q)
	}
	for q := range h.ids {
		add(q)
	}
	for q := range ids {
		add(q)
	}
	return out
}

// then is what the name q had when a survey last found p as s says.
func (t tree) then(s sighting, q string) fileStamp { return t.last[everyName].past.at(q, s.look) }

// isAnother says that what is at p is not known to be the file the revision has there, or that
// one changed in place (stays, where it can be asked: born).
func (t tree) isAnother(p string, born map[string]string) bool {
	was := t.last[p].agreed
	return was == nil || was.id != t.ids[p].id || !t.stays(t.then(*was, p), p, born)
}

// beforeReading remembers each directory that the look before could not list as it is before this
// one reads anything: what comes to it later shows at the next look (arrivals.shut). Of one below
// which the record knows a directory nothing is remembered: what comes to that one shows nowhere.
// (Its mode does not say that nobody can enter it: an access list may let them in.)
func (t tree) beforeReading(l *ledger) error {
	if t.last[everyName].past == nil {
		return nil
	}
	for _, d := range t.last[everyName].past.shut {
		way, err := t.onTheWay(d)
		if err == nil && way == there {
			var info fs.FileInfo
			if info, err = t.lstat(d); err == nil && info.IsDir() && !l.knowsBelow(d) {
				t.ids[d+"/"] = stampOf(info)
			}
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, fs.ErrPermission) {
			return fmt.Errorf("configsync: look at %s: %w", d, err)
		}
	}
	return nil
}

// knowsBelow says whether the record has a file, of the revision or held, that is or was in a
// directory below the directory d.
func (l ledger) knowsBelow(d string) bool {
	below := func(p string) bool {
		return slices.ContainsFunc(levels(p), func(at string) bool { return covers(d, at) && strings.Count(at, "/") > strings.Count(d, "/") })
	}
	for p := range l.Files {
		if below(p) {
			return true
		}
	}
	for p := range l.Held {
		if below(p) {
			return true
		}
	}
	return false
}

// lastAt is what is known of when the file was at p that is gone from there. Where no survey saw a file of the
// revision there, it came since the last one: this PC sent it, or it was put there (an application, a command), or
// nobody could look into its directory. Before the first survey after a start there is none (look 0).
func (t tree) lastAt(p string) sighting {
	last, known := t.last[p]
	if past := t.last[everyName].past; !known && past != nil {
		last.look, last.id = past.look, past.ids[p].id
	}
	return last
}

// thereAtStart says that the record which this Worker found when it started had the file of p in its place, and that it
// is the file of now, which has sum.
func (t tree) thereAtStart(p, sum string) bool {
	past := t.last[everyName].past
	return past != nil && sum != absent && past.there[p] == sum
}

// seenThere are the files of the revision of which the record says that they were in their places: it has no reason for
// them, whatever it is, for with each the last survey found something else there, or nothing, or could not tell. They are
// counted so, and not by the reasons that speak against it, for that one more reason is on the safe side. Of a change that
// is on its way, a removal too, the record gives no reason. But it has the number of the files that differed (Drift), of
// the same survey: where that is more than those with a reason, one of the others was not in its place either, nobody can
// say which, and none is said to have been.
func (l ledger) seenThere() map[string]string {
	in, differed := map[string]string{}, l.Drift
	for p, sum := range l.Files {
		if l.Why[p] != "" {
			differed--
		} else if _, conflicting := l.Conflicts[p]; !l.Unplaced[p] && !conflicting {
			in[p] = sum
		}
	}
	if differed > 0 {
		return nil
	}
	return in
}

// wentTo is a name that waits (of wait: held or uncertain, and something is there)
// at which the file is now that the revision has at p and that is gone from there,
// "" for none: one with its identity, which it had not when the file was at p (that
// is a hard link, and p was deleted). In the first look after a start nothing is
// remembered: then it is one that waits since the look before and has the content the
// revision has at p (alike).
func (t tree) wentTo(p string, wait []string, alike string) string {
	last := t.lastAt(p)
	switch {
	case last.id == "" && last.decided:
		return "" // the user said it, and nothing came to p since
	case last.id == "":
		return alike
	}
	for _, was := range []*sighting{&last, last.agreed} {
		for _, q := range wait {
			if id := t.ids[q].id; was != nil && id != "" && id == was.id && t.then(*was, q).id != id {
				return q
			}
		}
	}
	return ""
}

// arrivals are what a survey says once of what came to where it waits, or may have (cameTo).
type arrivals struct {
	// anew are the names that wait of which the record does not know what was there, or knows that it was nothing
	// that waits: one that was held since the last look (another case of a held name, or a command or the
	// application of a revision held it), a marked one, and one that nobody could see and that can be seen now. It
	// is all there is to go by after a start.
	anew []string
	// shut are the directories that nobody can list. Something may have come to one that is
	// another than it was, and to one of which nothing is remembered: in the first two looks that
	// find it so, and where a directory is known below it (beforeReading).
	shut []string
	// names are those of the files this survey looked at, by which file it is; before, all at which one of
	// those before found a file, by which that was (known).
	names, before map[string][]string
	// born is when the file at a name was made, for those that stays asked it of: each once,
	// however many files are gone; touched, the answer of tree.touched, likewise.
	born    map[string]string
	touched map[string]bool
}

// touched says that the file at q may be the one that was at p, moved there since the date of the record that this
// Worker found when it started, less the margin. That is when the last survey began that was written down: what else
// writes the record leaves it (ledger.save). A rename sets the inode change time of what it moves (on every file
// system this was measured on: ADR-037, limit 28), and no program can set that back. Of a directory that is moved it
// sets the directory's own, not that of the files in it; they have the same names below it as before. Other things set
// it too: writing the file, its mode, an extended attribute, a link to it. Then its user is asked once too often. What
// hides a move: a clock that is set back, and whatever else gives the record a later date.
func (t tree) touched(q, p string, asked map[string]bool) bool {
	_, since := t.last[everyName].past.found()
	return slices.ContainsFunc(append(levels(q), q), func(at string) bool {
		if at != q && !strings.HasSuffix(p, q[len(at):]) {
			return false
		}
		if _, known := asked[at]; !known {
			info, err := t.lstat(at)
			asked[at] = err != nil || !before(stampOf(info).changed, since)
		}
		return asked[at]
	})
}

// madeBefore says that the file at p was made before the date of that record: one that was renamed since is.
func (t tree) madeBefore(p string, born map[string]string) bool {
	written, _ := t.last[everyName].past.found()
	return before(t.made(p, born), written)
}

func (t tree) arrivals(l *ledger, found map[string]string, shut []string) arrivals {
	came := arrivals{shut: shut, names: map[string][]string{}, before: map[string][]string{}, born: map[string]string{}, touched: map[string]bool{}}
	for _, p := range slices.Sorted(maps.Keys(found)) {
		unseen := l.Held[p] && RuleOf(l.Why[p]) == whyUnsafe && found[p] != unsafe
		if found[p] != absent && (l.heldAnew(p) || l.emptyWhenMarked(p) || unseen) {
			came.anew = append(came.anew, p)
		}
	}
	for p, s := range t.ids {
		came.names[s.id] = append(came.names[s.id], p)
	}
	return came
}

// cameTo is where the file may be that was at p and is gone from there, "" for nowhere: one of
// wait, the names that wait, or of the directories that nobody can list. Nowhere, where that file is
// known to be at another name than when it was last seen at p. Else it may be each file that waits and
// that the look which last saw p did not see at any other name: one that was saved by a rename since is
// such a file, and one in a directory that nobody could look into. (With no such word the removal would
// go out alone, or with what came as a new file.) Of a file that no look since the start has seen only the record
// tells what came, and the change times; nothing tells, where the look before could not see p. So it is also where
// something is at p: whether that is the file nobody can tell then, and it may be gone before it went out.
func (t tree) cameTo(p string, came arrivals, wait []string) string {
	last := t.lastAt(p)
	then := func(q string) fileStamp { return t.then(last, q) }
	if last.decided || slices.ContainsFunc(came.names[then(p).id], func(q string) bool {
		return then(q).id != then(p).id && t.stays(then(p), q, came.born)
	}) {
		return ""
	}
	for _, q := range wait {
		may := last.look != 0 && t.ids[q].id != "" && !t.known(q, p, last.look, came)
		if last.look == 0 {
			may = slices.Contains(came.anew, q) || RuleOf(t.why[p]) == whyUnsafe || t.touched(q, p, came.touched)
		}
		if q != p && may {
			return q
		}
	}
	for _, d := range came.shut {
		if was := then(d + "/").all; was == "" || was != t.ids[d+"/"].all {
			return d
		}
	}
	return ""
}

// known says that the survey look saw the file that is at q now, at a name other than p.
func (t tree) known(q, p string, look int, came arrivals) bool {
	past := t.last[everyName].past
	if len(came.before) == 0 {
		for name, s := range past.ids {
			came.before[s.id] = append(came.before[s.id], name)
		}
		for name, was := range past.was {
			for _, u := range was {
				came.before[u.stamp.id] = append(came.before[u.stamp.id], name)
			}
		}
	}
	return slices.ContainsFunc(came.before[t.ids[q].id], func(name string) bool {
		return name != p && t.stays(past.at(name, look), q, came.born)
	})
}

// stays says that the file at p is known to be the one that had the stamp was: it has its
// identity, and nobody has written it since, or it had been made already then. (A file system
// gives the number of a file that is gone to another. That one is made after was was read.)
func (t tree) stays(was fileStamp, p string, born map[string]string) bool {
	now := t.ids[p]
	switch {
	case was.id == "" || now.id != was.id:
		return false
	case now.written == was.written:
		return true
	}
	made := t.made(p, born)
	return made != "" && was.changed != "" && !sooner(was.changed, made)
}

// made is when the file was made that this survey found at p, "" where nothing says so, or another file is there by now.
// To ask it is no look of the survey: what that saw stays as it was (sighted).
func (t tree) made(p string, born map[string]string) string {
	if _, asked := born[p]; !asked {
		born[p] = ""
		found := t.ids[p].id
		t.ids = nil
		if o, err := t.entry(p); err == nil && o.ID == found {
			born[p] = o.Born
		}
	}
	return born[p]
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
func fitting(holds map[string]bool, changes map[string]string, needs map[string][]need, isNew func(string) bool) map[string]reason {
	stay := map[string]reason{}
	for {
		left := leftOut(holds, isNew)
		spellings := map[string][]string{} // of the names files are left out for, by what they fold to
		for p, rule := range left {
			if rule != whyCase {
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
					stay[p], holds[p], more = reason(whyCase), true, true
					break
				}
			}
		}
		if !more {
			for p, rule := range left {
				stay[p] = reason(rule)
			}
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

func sameText[T ~string](a, b map[string]T) bool {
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
