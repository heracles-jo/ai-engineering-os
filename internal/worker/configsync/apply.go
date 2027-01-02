package configsync

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
)

// tmpDir is where new content waits inside the directory of a scope until
// it is moved into place. It is the one name there that is the platform's
// and no file of a revision: a revision cannot hold a hidden name.
const tmpDir = ".aeos-tmp"

// What a file of the directory is found to be.
const (
	// absent: nothing is there.
	absent = ""
	// unsafe: something is there that the Worker does not read or
	// replace: a link, a directory where a file belongs, a file too
	// large to be one of a revision, or a path through a link.
	unsafe = "unsafe"
)

// tree is the directory of one scope. Every operation goes through root,
// which the operating system keeps inside the directory: no link and no
// ".." leads out of it.
type tree struct {
	root *os.Root
	// fault, when set, is asked before each step that changes the
	// directory. Tests make an application fail with it.
	fault func(step, path string) error
	// flushed, when set, is told each time the log of a journal is put on
	// the disk. Tests count by it.
	flushed func()
	// wrote, when set, is given each path of the directory before it is
	// changed (the staging directory aside): Run tells by it what a look
	// did itself.
	wrote map[string]bool
	// kept, when set, is told how many files a clean-up of the staging
	// directory kept (clean).
	kept func(n int)
	// sp, when set, is the spelling of the survey t is of: what it listed is
	// not listed again (spellings).
	sp *spelling
	// keeping, when set, is told each name in the kept directory an entry
	// is about to be kept as, before anything is moved there: the ending
	// records it, and flushes those names before the journal goes
	// (conclude).
	keeping func(p string) error
	// saw, when set, is told everything the tree sees at a path of the scope,
	// by whatever looks at one or reads it (sighted, readOpen): the SHA-256 of
	// a file that was read, there for one that was only looked at, both with
	// the stamp of the file; absent; a directory; or unsafe, which is also
	// said where the look or the reading failed. The ages of changes rest on
	// it (Syncer.saw), so what is made of the look, or that something fails
	// after it, makes no difference to them (Codex R9-M3).
	saw func(t tree, p, found string, stamp fileStamp)
	// listed, when set, is told what a walk found in the directory dir as it
	// lists it, before it comes to any of the names: what the list says of a
	// path is told like that even where the walk ends before it (Syncer.listed).
	listed func(t tree, dir string, entries []fs.DirEntry, err error)
	// ids, in a survey, are the stamps of the files it looked at, by name: which file each is.
	ids map[string]fileStamp
	// unseen is what the first walk of the scope listed and could not see
	// (walk), for the survey of the same look.
	unseen map[string]bool
	// last, when set, is what the surveys before remember of each file of the
	// revision (wentTo), and what this one adds to it.
	last map[string]sighting
	// why is what the look before said of the files that are not sent (survey).
	why map[string]reason
	// observe, when set, is asked before the tree looks at the name p of the
	// scope (lstat) or once more at a file it holds open (stat), call saying
	// which. Tests make a look fail with it: a failed look is no answer, and
	// what is done after one is told by it.
	observe func(call, p string) error
	// modes, where it is not nil, are the permission bits of the directories
	// of the scope the Worker removed in this look: one that is made again,
	// because the application is undone, has them again (makeWay).
	modes map[string]uint32
	// unsynced leaves out the flush to the disk of what is written into
	// the staging directory: only for tests of the order of the steps,
	// which do not stop the machine.
	unsynced bool
	// way, when set, is the proof every operation at a path under way.dir
	// makes of the directories it goes through, at the time it is made
	// (through; ADR-037 W2).
	way *way
}

// The time of making (ADR-037 W1, Codex R9-H3; stored: proposed, waits
// for the owner). A file system can give the identity of an object that
// was removed to the next one made (ext4 gives the inode number again), so
// the identity alone does not say that a directory or a file is the one a
// journal was written of. The journal says beside each identity when the
// object was made, as the file system tells it (born), and the two are
// compared by equality: no clock is asked, and nothing is said of before
// and after. who is the one comparison. A scope whose file system tells no
// time is refused before anything is done there (tree.probe, errNoBirth;
// proposed), and what lacks it on another is not taken for the Worker's.
var errReborn = errors.New("the directory there was made at another time than the one the application names (it is another directory under the same identity, or a program set that time), or nothing says when it was made")

// errUntold: of the two of errReborn, that nothing says when it was made.
var errUntold = errors.New("nothing says when it was made")

// bornText is a time of making as the journal has it: seconds and
// nanoseconds, "" for none.
func bornText(sec, nsec int64) string { return fmt.Sprintf("%d.%09d", sec, nsec) }

// whose is what the Worker can say of a file or a directory it finds
// beside one it recorded. That asking failed is none of them: it is an
// error of the reading (errBirthUnasked), and nothing is compared.
type whose int

const (
	// another object: another identity, or other content. At a path it is
	// the user's; in the staging directory it is kept.
	another whose = iota
	// unsure: the identity recorded, and nobody may read what it holds; or
	// the identity and the content, and another time of making, or none. The system gives an identity again, so it may be
	// one made anew; and a program can set the time of the Worker's own
	// (on macOS, touch with an earlier time does). It is nobody's: a file
	// stays at its path, which is marked, or is kept; a directory, and
	// what is under it, waits.
	unsure
	// itself: the object recorded. The Worker may move it, take it back
	// and delete it, where it is one of its own.
	itself
)

// who says whether now is the object recorded as was (a directory's has no
// Sum). It is the one place where a time of making is compared with a
// recorded one; every caller says what it does in each of the three cases.
func who(was, now object) whose {
	switch {
	case now.ID == "" || now.ID != was.ID:
		return another
	case now.unread || was.unread:
		return unsure
	case now.Sum != was.Sum:
		return another
	case was.Born == "" || was.Born != now.Born:
		return unsure
	}
	return itself
}

// bornOther, in tests, names the directories of scopes whose file system
// is taken to tell other times of making than it does (a func(string)
// string: none, as ext4 with inodes of 128 bytes; a func(string) (string,
// error) where asking may fail). Empty outside tests.
var bornOther sync.Map

// told is the time of making born as the scope's file system tells it (in
// tests, as the test says it does): "" where it has none, errBirthUnasked
// where asking failed (err).
func (t tree) told(born string, err error) (string, error) {
	if as, other := bornOther.Load(rootName(t.root)); other && err == nil {
		if asks, ok := as.(func(string) (string, error)); ok {
			born, err = asks(born)
		} else {
			born = as.(func(string) string)(born)
		}
	}
	if err != nil {
		return "", fmt.Errorf("%w: %w", errBirthUnasked, err)
	}
	return born, nil
}

// way is how the directories on the way to the paths of one directory of
// the scope are proven (ADR-037 W1, W2). Each level is opened from the
// handle of the one above, following no link, and what that handle is on
// is judged by at; where the system gives no directory handles, by name,
// right before the operation (W6).
type way struct {
	// dir is the directory the paths are in.
	dir string
	// at judges level, the k-th on the way: the directory there has the
	// identity id, or nothing is there (there false). nil: it is the one
	// the Worker knows. fs.ErrNotExist: it is missing, and the Worker may
	// make it. errUnproven: it is not the one the Worker knows, or is
	// missing and the Worker did not remove it. Any other error stops
	// the operation as it is (placer.level). born is when the directory
	// there was made, "" for not known.
	at func(k int, level, id string, there bool, born string) error
}

// errUnproven: a directory on the way to a path is not the one the Worker
// knows, or is no directory now, or is gone and the Worker did not remove
// it. Nothing is done through it and nothing is concluded from what is
// read through it (ADR-037 W2, W4). It is an errUnsafePath.
var errUnproven = fmt.Errorf("%w, or not the one the Worker knows", errUnsafePath)

// through returns t whose operations at the paths of w.dir are made
// through the directories w proves, or not at all (errUnproven); nil for
// no proof (the top of the scope).
func (t tree) through(w *way) tree {
	t.way = w
	return t
}

// proves returns the way that judges the levels of dir, nil where t has
// none for it: dir is the way's directory, or one above it.
func (t tree) proves(dir string) *way {
	if t.way == nil || (dir != t.way.dir && !strings.HasPrefix(t.way.dir, dir+"/")) {
		return nil
	}
	return t.way
}

// flush makes what was written to f last on the disk (fsync), unless t
// is unsynced.
func (t tree) flush(f *os.File) error {
	if t.unsynced || !synced(rootName(t.root)) {
		return nil
	}
	return f.Sync()
}

// flushThese is flushAll, unless a test left the drive out for the directory
// of t (unsyncedDirs).
func (t tree) flushThese(files []*os.File) error {
	if !synced(rootName(t.root)) {
		return nil
	}
	return t.flushAll(files)
}

func (t tree) writes(name string) {
	if t.wrote != nil {
		t.wrote[name] = true
	}
}

func (t tree) check(step, path string) error {
	if t.fault == nil {
		return nil
	}
	return t.fault(step, path)
}

// lstat is what stands at the name p of the scope, a link not followed. It
// and entry are the ways the tree looks at a name without opening it.
func (t tree) lstat(p string) (info fs.FileInfo, err error) {
	if t.observe != nil {
		err = t.observe("lstat", p)
	}
	if err == nil {
		info, err = t.root.Lstat(p)
	}
	t.sighted(p, sightOf(info), err)
	return info, err
}

// stat is what the file f, open, of the path p is now.
func (t tree) stat(p string, f *os.File) (info fs.FileInfo, err error) {
	if t.observe != nil {
		err = t.observe("stat", p)
	}
	if err == nil {
		info, err = f.Stat()
	}
	t.sighted(p, sightOf(info), err)
	return info, err
}

// rootName is the name that root was opened by (openRoot).
func rootName(root *os.Root) string { return path.Clean(filepath.ToSlash(root.Name())) }

// scopeFS is the directory of a scope for fs.WalkDir, which only lists (tree.list).
type scopeFS struct{ tree }

func (f scopeFS) Open(name string) (fs.File, error) {
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
}
func (f scopeFS) Stat(name string) (fs.FileInfo, error)      { return f.root.Lstat(name) }
func (f scopeFS) ReadDir(name string) ([]fs.DirEntry, error) { return f.list(name) }

// open opens the file at the path p to read it, whatever that is by now (readOpen).
func (t tree) open(p string) (*os.File, error) {
	f, err := t.root.OpenFile(p, os.O_RDONLY|noWait, 0)
	if err != nil {
		t.sighted(p, sight{}, err)
	}
	return f, err
}

// sight is what a look saw at a path: there, with the stamp of the file, a
// directory, or unsafe.
type sight struct {
	found string
	stamp fileStamp
}

// sightOf is the sight of what info tells of, none for a look that failed.
func sightOf(info fs.FileInfo) sight {
	switch {
	case info == nil:
		return sight{}
	case info.IsDir():
		return sight{found: directory}
	case !info.Mode().IsRegular():
		return sight{found: unsafe}
	}
	return sight{there, stampOf(info)}
}

// sighted tells saw what a look at the path p came to, before anybody makes
// anything of it. Every look ends in it (lstat, stat, open, and entry and
// openFile, which go by the handle of a directory), and there is no other way
// to look at a path (TestR21WhatIsLookedAtIsTold): so nobody who looks can
// forget to say that the file was another, or gone.
func (t tree) sighted(p string, s sight, err error) {
	if t.ids != nil && err == nil && s.stamp.id != "" {
		t.ids[p] = s.stamp
	}
	switch {
	case t.saw == nil:
	case errors.Is(err, fs.ErrNotExist):
		t.saw(t, p, absent, fileStamp{})
	case err != nil:
		t.saw(t, p, unsafe, fileStamp{})
	default:
		t.saw(t, p, s.found, s.stamp)
	}
}

// look returns what is at path: absent, unsafe, or the SHA-256 of a
// regular file. A link anywhere on the way is unsafe, whether or not it
// stays inside the directory: the Worker writes plain files in plain
// directories and reads nothing else as its own. What the Worker is not
// allowed to read is unsafe too: somebody made it so, and one such file
// does not stop the rest of the directory from being followed.
func (t tree) look(name string) (string, error) {
	sum, _, err := t.measure(name)
	return sum, err
}

// measure is look, with the size of what was read when it is a file.
func (t tree) measure(name string) (string, int64, error) {
	found, err := t.glimpse(name)
	if err != nil || found != there {
		return found, 0, err
	}
	f, err := t.open(name)
	switch {
	case errors.Is(err, fs.ErrPermission):
		return unsafe, 0, nil
	case errors.Is(err, fs.ErrNotExist):
		return absent, 0, nil // since it was looked at
	case err != nil:
		return "", 0, err
	}
	defer f.Close()
	r, err := t.readOpen(name, f, io.Discard)
	return r.sum, r.size, err
}

// reading is what readOpen read of a file: what it held (unsafe for what is
// no regular file, or more than a file of a revision may be), and its stamps
// before and after.
type reading struct {
	sum           string
	size          int64
	before, after fileStamp
}

// readOpen reads f to its end, opened at the path p of the scope ("" for a
// file of the staging directory), into w. It is the one way a file of the
// scope is read, and tells what was read (saw), whatever becomes of it.
// Where it fails, what the file holds is not known, which no change is: that
// is told (Codex R9-M3 in round 15). A file written while it was read is told
// by its two stamps (stat), and one written since it was looked at by those
// looks (Codex R9-M3 in round 16).
func (t tree) readOpen(p string, f *os.File, w io.Writer) (r reading, err error) {
	if p == "" {
		t.observe = nil
	}
	r.sum = unsafe
	defer func() {
		found := r.sum
		if err != nil {
			r.sum, found = "", unsafe
		}
		if t.saw != nil {
			t.saw(t, p, found, r.before)
		}
	}()
	info, err := t.stat(p, f)
	if err != nil || !info.Mode().IsRegular() {
		return r, err
	}
	r.before = stampOf(info)
	h := sha256.New()
	if r.size, err = io.Copy(io.MultiWriter(h, w), io.LimitReader(f, configspec.MaxFileBytes+1)); err != nil {
		return r, err
	}
	if info, err = t.stat(p, f); err != nil {
		return r, err
	}
	if r.after = stampOf(info); r.size <= configspec.MaxFileBytes {
		r.sum = hex.EncodeToString(h.Sum(nil))
	}
	return r, nil
}

// there is, of glimpse and onTheWay, that nothing yet says it is absent or
// unsafe; directory, of sighted, that one stands there, which is no file.
const (
	there     = "there"
	directory = "directory"
)

// onTheWay is whether every directory on the way to name is one: there, or
// what name is because one is not (absent, unsafe).
func (t tree) onTheWay(name string) (string, error) {
	for i := 0; i < len(name); i++ {
		if name[i] != '/' {
			continue
		}
		info, err := t.lstat(name[:i])
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return absent, nil
		case errors.Is(err, fs.ErrPermission):
			return unsafe, nil
		case err != nil:
			return "", err
		case !info.IsDir():
			return unsafe, nil
		}
	}
	return there, nil
}

// glimpse is what is at name before anything is opened: absent, unsafe, or a
// file to be read (there).
func (t tree) glimpse(name string) (string, error) {
	if way, err := t.onTheWay(name); err != nil || way != there {
		return way, err
	}
	info, err := t.lstat(name)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return absent, nil
	case errors.Is(err, fs.ErrPermission):
		return unsafe, nil
	case err != nil:
		return "", err
	case !info.Mode().IsRegular() || info.Size() > configspec.MaxFileBytes:
		return unsafe, nil
	}
	return there, nil
}

// spelling tells whether a path is in the directory under the very name
// it is asked by. On a file system that takes "Foo" for "foo", look finds
// a file under either name; the Worker's record is of one of them, and a
// revision may rename one to the other. A directory is listed once.
type spelling struct {
	t    tree
	dirs map[string]map[string]bool // by directory, the names in it; nil for one that cannot be listed
}

// How a path that look found is spelled in the directory.
const (
	spelled  = iota // under this name
	aliased         // under another: what look found is not this path
	unlisted        // a directory on the way cannot be listed: unknown
)

// spellings is the spelling of the survey t is of, or a new one.
func (t tree) spellings() *spelling {
	if t.sp != nil {
		return t.sp
	}
	return t.spelling()
}

func (t tree) spelling() *spelling { return &spelling{t: t, dirs: map[string]map[string]bool{}} }

func (s *spelling) of(name string) (int, error) {
	dir := "."
	for _, seg := range strings.Split(name, "/") {
		names, err := s.list(dir)
		switch {
		case err != nil:
			return 0, err
		case names == nil:
			return unlisted, nil
		case !names[seg]:
			return aliased, nil
		}
		dir = path.Join(dir, seg)
	}
	return spelled, nil
}

// way tells how the directories on the way to name are spelled, for a
// name look found nothing at: aliased when one of them is there under
// another spelling. A file written at name would lie in that one, and be
// no file of this path.
func (s *spelling) way(name string) (int, error) {
	dir, segs := ".", strings.Split(name, "/")
	for _, seg := range segs[:len(segs)-1] {
		names, err := s.list(dir)
		switch {
		case err != nil:
			return 0, err
		case names == nil:
			return unlisted, nil
		case !names[seg]:
			// Not there, or there under another name.
			_, err := s.t.lstat(path.Join(dir, seg))
			switch {
			case err == nil:
				return aliased, nil
			case errors.Is(err, fs.ErrNotExist), errors.Is(err, syscall.ENOTDIR):
				return spelled, nil
			case errors.Is(err, fs.ErrPermission):
				return unlisted, nil
			default:
				return 0, fmt.Errorf("configsync: look at %s: %w", path.Join(dir, seg), err)
			}
		}
		dir = path.Join(dir, seg)
	}
	return spelled, nil
}

// at tells how the name is spelled that look found now at: a file (of), or
// nothing (way).
func (s *spelling) at(name, now string) (int, error) {
	if now == absent {
		return s.way(name)
	}
	return s.of(name)
}

// fit takes what look found at name, a file or nothing, for unsafe when
// it is not at name itself: a file under another spelling of name, or
// nothing at all under a directory of another spelling.
func (s *spelling) fit(name, now string) (string, error) {
	if now == unsafe {
		return unsafe, nil
	}
	how, err := s.at(name, now)
	if err != nil {
		return "", err
	}
	if how != spelled {
		return unsafe, nil
	}
	return now, nil
}

// hides says whether what look calls unsafe at name may hide a file: one the
// Worker may not read or that is larger than it reads, or whatever else keeps
// it from seeing what is there, a link or a file, at the name or above it.
// Where nothing is, or a directory at the name itself, there is no file.
func (t tree) hides(name string) (bool, error) {
	way, err := t.onTheWay(name)
	if err != nil {
		return false, fmt.Errorf("configsync: look at %s: %w", name, err)
	}
	if way != there {
		return way == unsafe, nil
	}
	info, err := t.lstat(name)
	switch {
	case err == nil:
		return !info.IsDir(), nil
	case errors.Is(err, fs.ErrPermission):
		return true, nil
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	}
	return false, fmt.Errorf("configsync: look at %s: %w", name, err)
}

// here is look for a path that is to be read as, or written at, name
// itself (see fit).
func (t tree) here(name string) (string, error) {
	now, err := t.look(name)
	if err != nil {
		return "", fmt.Errorf("configsync: look at %s: %w", name, err)
	}
	return t.spelling().fit(name, now)
}

func (s *spelling) list(dir string) (map[string]bool, error) {
	if names, done := s.dirs[dir]; done {
		return names, nil
	}
	var names map[string]bool
	entries, err := s.t.list(dir)
	switch {
	case errors.Is(err, fs.ErrPermission), errors.Is(err, errUnsafePath):
		// Nobody can list it, or something else is there, also a link, wherever that leads. How
		// a name below it is spelled nobody can say then, and not that it is here in another case.
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, syscall.ENOTDIR):
		// Gone since it was looked at: nothing is spelled in it.
		names = map[string]bool{}
	case err != nil:
		return nil, fmt.Errorf("configsync: list %s: %w", dir, err)
	default:
		names = make(map[string]bool, len(entries))
		for _, e := range entries {
			names[e.Name()] = true
		}
	}
	s.dirs[dir] = names
	return names, nil
}

// both is a file that was changed in the directory and in the revision to
// follow, in different ways: now is what the directory holds, was what
// the applied revision has, want what the new one has. respelled says its
// name is spelled otherwise here: nothing is written at path (see plan).
type both struct {
	path, now, was, want string
	respelled            bool
}

// outcome is what comparing the directory with two revisions finds.
type outcome struct {
	// changes are what to do to the directory.
	changes []change
	// drift is how many files are left alone though the revision has
	// something else for them.
	drift int
	// both are the files changed here and in the revision to follow.
	// Only the owner's own scope has any (see plan).
	both []both
	// kept are the files changed here that the revision to follow does
	// not change: they stay, and in the owner's own scope they are what
	// is published next.
	kept map[string]bool
	// blocked are the files of the revision to follow that could not be
	// put in place, in the owner's own scope: something that is no file
	// of this path is there. They are not in the directory, and that is
	// not because somebody removed them.
	blocked map[string]bool
	// stray are the files that are in the directory where applied had
	// a file, and target has none: not the platform's any more, and not
	// made from anything of it as far as the Worker can tell, because
	// applied never put its file there, or because what is there could not
	// be seen. They are held.
	stray map[string]bool
}

// plan compares the directory with the revision it follows (applied) and
// the revision it is to follow (target), each a map of path to SHA-256.
//
// For the shared scope (ADR-015, decision 5) the directory only receives:
//
//   - a file of target that is not there is written;
//   - a file that is as applied left it is replaced, or removed when
//     target no longer has it;
//   - anything else is not the platform's to touch, and counts as drift.
//
// For the owner's own scope (own; ADR-016, decision 6) what was changed
// here is a change to publish, a file that is gone included, so each path
// is judged three ways:
//
//   - the directory is as applied left it: it takes what target has;
//   - target has what applied had: what the directory holds stays;
//   - the directory already holds what target has: nothing to do;
//   - otherwise both changed it, and the caller merges or records a
//     conflict.
//
// unplaced are the files of applied that were never put in the directory
// (see ledger.Unplaced): nothing there was made from what applied has.
//
// Where the file system takes names that differ in case for one, a file
// that was put here and has another case now, by its own name or that of a
// directory above it, is here: it was renamed, which is a change made here
// (respelled). It holds what it holds; it is never "as applied left it", and
// nothing is written, or removed, through another spelling of its name. So
// a revision that changes or removes it meets a change of this PC, and one
// that leaves it as it was, or has what it holds, does not. Nothing is here
// only where the name leads to nothing, in any case.
//
// A file no revision put here is not the file of the path: something else is
// in its place, as a link would be. So it is with a path that a file of
// applied lies on the way of, when a revision makes a file a directory, a
// directory a file, or renames a file to another spelling: the old file goes
// with this application, the new one is blocked, and the look that follows
// writes it (ledger.Unplaced). A file is not written under a directory of
// another spelling either: it would be found under that name, and be
// missing under its own.
//
// A path that waits for the user (waits: ledger.waits, a marked path and
// what is below it) is not changed whatever it holds (ADR-037 A 2). It is
// left out of the plan, and the rest of the revision goes on (Codex round
// 10, R10-M1: only the marked path itself was left out, and a file of a
// revision below it stopped the whole application at the Syncer's guard,
// look after look). A file the revision has below a marked path (marks
// says which path is marked itself) is one that was not put in the
// directory, like any the plan blocks: once the user resolved the mark,
// the look that follows writes it where nothing is, and finds a conflict
// where something else is (ledger.Unplaced). Without that it would be
// taken for a file the user removed.
//
// So is a file for a name by which something of the user's waits, in any case, and one below
// such a name (holds: ledger.holding), but for one that was put here before. The Worker puts
// nothing there and says nothing of what is there: whose that is, the look that follows finds
// out (survey), and it takes the file that is there for the revision's, or for one in conflict
// with it, or puts the revision's there once nothing waits by that name.
func (t tree) plan(applied, target map[string]string, own bool, unplaced map[string]bool, waits, marks, holds func(p string) bool) (outcome, error) {
	out := outcome{kept: map[string]bool{}, blocked: map[string]bool{}, stray: map[string]bool{}}
	paths := make([]string, 0, len(target)+len(applied))
	for p := range target {
		paths = append(paths, p)
	}
	for p := range applied {
		if _, also := target[p]; !also {
			paths = append(paths, p)
		}
	}
	sort.Strings(paths)
	sp := t.spelling()
	t.sp = sp // for the ages (saw)
	for _, p := range paths {
		want, was := target[p], applied[p]
		now, err := t.look(p)
		if err != nil {
			return outcome{}, fmt.Errorf("configsync: look at %s: %w", p, err)
		}
		// Whether the revision was to put a file here (ADR-016, decisions 6
		// and 11): it has another content than the one before had, or
		// that one was never put here. A path it leaves as it was stays
		// what it is, a file that was put here, whatever stands in its
		// place now or keeps the Worker from reading it: when that is gone,
		// no file there is one the user removed, and another content one
		// they changed (Codex R14-H4 and the sweep of round 14).
		puts := want != absent && (want != was || unplaced[p])
		if waits(p) {
			if now != want {
				out.drift++
				if own && puts && !marks(p) {
					out.blocked[p] = true
				}
			}
			out.kept[p] = true
			continue
		}
		respelled := false
		if now != absent || want != absent {
			if err := t.check("spell", p); err != nil {
				return outcome{}, err
			}
			how := spelled
			if now != unsafe {
				if how, err = sp.at(p, now); err != nil {
					return outcome{}, err
				}
			}
			switch {
			case how == spelled:
			case how == aliased && own && was != absent && !unplaced[p]:
				respelled = now != absent
			default:
				// Another file is here, or a file to write would lie in
				// another directory; or the spelling is not known, where a
				// directory cannot be listed.
				now = unsafe
			}
		}
		if own && (was == absent || unplaced[p]) && holds(p) {
			now = unsafe
		}
		if unplaced[p] && now != unsafe && now != was {
			// What is here is not what applied had, changed or
			// removed: applied never had its file here.
			was = absent
			if now != absent && want == absent {
				out.stray[p] = true
			}
		}
		switch {
		case own && now == want:
			if now == absent && applied[p] != absent {
				// Removed there, and gone from its name here: it may be here
				// under another case, where the file system tells the two
				// apart. The look that follows finds out (survey).
				out.stray[p] = true
			}
		case own && now == unsafe:
			// Not a file the Worker reads or replaces.
			out.drift++
			out.kept[p] = true
			switch {
			case puts:
				out.blocked[p] = true
			case want == absent && was != absent:
				// The revision removes a file, and nobody can say what is
				// here. What comes to light later may be that file: it is
				// not new then (stray).
				hidden, err := t.hides(p)
				if err != nil {
					return outcome{}, err
				}
				if hidden {
					out.stray[p] = true
				}
			}
		case own && now == was && !respelled:
			out.changes = append(out.changes, change{Path: p, Before: now, After: want})
		case own && want == was:
			out.kept[p] = true
		case own:
			out.both = append(out.both, both{path: p, now: now, was: was, want: want, respelled: respelled})
		case want == "":
			// No longer in the revision. It goes if it is as the
			// platform left it; otherwise it is the user's now.
			if now == was && now != absent {
				out.changes = append(out.changes, change{Path: p, Before: now})
			}
		case now == want:
		case now == absent || (now == was && was != ""):
			out.changes = append(out.changes, change{Path: p, Before: now, After: want})
		default:
			out.drift++
		}
	}
	return out, nil
}

// write creates a file with content and waits until it is on disk.
func (t tree) write(name string, content []byte) error {
	f, err := t.root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(content)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return err
}

// How a file is moved (rename): replacing nothing (noReplace), or
// exchanging the two names in one step (exchange). The Worker makes no
// rename that replaces.
type renameHow int

const (
	noReplace renameHow = iota
	exchange
)

var (
	// errNoSwap: the system or the file system does not exchange two
	// files in one step, or rename without replacing. The Worker has no
	// other way to move a file (owner decision 29, item 4): a scope on
	// such a file system is refused before anything is done there
	// (tree.probe), and a move that meets it later is not made.
	errNoSwap = errors.New("configsync: the file system exchanges no files")
	// errNoBirth: the file system does not say when a file was made. The
	// Worker cannot tell its own from what somebody made anew under the
	// same identity then: the scope is refused as well (tree.probe), and a
	// revision that meets it later is, by the rule this is. Nothing
	// without a time is recorded as what the Worker knows a thing by
	// (tree.bind, tree.newObject, tree.emptyDirAt, placer.looked,
	// placer.prepare).
	errNoBirth = refuse("apply.no_birth_time")
	// errBirthUnasked: asking when a file was made failed. That is no
	// answer, not that there is none: the operation fails, nothing is
	// concluded or remembered of it, and the next look asks again (Codex
	// R13-M2).
	errBirthUnasked = errors.New("configsync: when a file was made could not be asked of the file system")
	// errUnsafePath: a directory on the way is a link or a file now.
	errUnsafePath = errors.New("configsync: a directory on the way is no directory now")
)

// probeFaults, in tests, holds for a directory of a scope what asking its
// file system returns (a func() error), before anything is made there: the
// Worker and the commands ask the same question (tree.probe), each through
// a tree of its own. In the Worker it is empty.
var probeFaults sync.Map

// probeFault is what a test makes the question to the file system of the
// tree's directory return, nil in the Worker.
func (t tree) probeFault() error {
	if f, ok := probeFaults.Load(rootName(t.root)); ok {
		return f.(func() error)()
	}
	return nil
}

// probeSteps, in tests, holds for a directory of a scope a func(step
// string) error that is asked inside the question to its file system
// (tree.probe), where probeFaults is asked before it: at "write", before a
// file of the question is written (an error is what the writing answers), at
// "look a", "look b" and "look c", before what is at that name is looked at
// (an error is what the looking answers), at "exchange",
// right before the two names are exchanged (an error returned there is
// what the exchange answers), at "exchanged", right after the file system
// said it did, and at "checked", after the last check of
// the answer and before the question's own files are removed. In the
// Worker it is empty.
var probeSteps sync.Map

// probeStep asks the test's seam of the tree's directory at step, nil in
// the Worker.
func (t tree) probeStep(step string) error {
	if f, ok := probeSteps.Load(rootName(t.root)); ok {
		return f.(func(string) error)(step)
	}
	return nil
}

// ownName says whether name, at the top of the directory of a scope, is
// the Worker's own and no part of the scope: the look, the glance and the
// counts leave it out.
func ownName(name string) bool {
	return name == tmpDir || name == asideDir || name == markFile || strings.HasPrefix(name, probePrefix)
}

// probePrefix begins the name of the directory the question to the file
// system is asked in (tree.probe), in the staging directory or at the top of
// the directory of a scope: the rest is of the instant. It is gone when the question is
// answered; one that is left (a stop in that instant, or something put
// into it) is no part of the scope and is never used again.
const probePrefix = ".aeos-probe-"

// asideDir, in the directory of a scope, is where a file the Worker took
// out of its place and could not put back, or could not tell to be its
// own, is kept (ADR-037 A 5): nothing a user saved is removed by a
// clean-up. Like tmpDir it is the platform's, and no file of a revision.
const asideDir = ".aeos-kept"

// contextErr reports whether err is the caller giving up, which is no
// fault of the revision or the directory.
func contextErr(ctx context.Context, err error) bool {
	return ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

// syncEach syncs each of files (fsync), up to n at a time.
func syncEach(files []*os.File, n int) error {
	errs := make(chan error, len(files))
	slots := make(chan struct{}, max(n, 1))
	for _, f := range files {
		slots <- struct{}{}
		go func() {
			defer func() { <-slots }()
			errs <- f.Sync()
		}()
	}
	var first error
	for range files {
		first = errors.Join(first, <-errs)
	}
	return first
}
