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
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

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
	// wrote, when set, is given each path of the directory before it is
	// changed (the staging directory aside): Run tells by it what a look
	// did itself.
	wrote map[string]bool
	// unheld, when set, is called when a file is placed with nothing
	// held (noLinksHere); unswapped, when one is placed without an
	// exchange (errNoSwap).
	unheld, unswapped func()
	// kept, when set, is told how many files a clean-up of the staging
	// directory kept (clean).
	kept func(n int)
	// mine, when set, is the files of the staging directory the Worker
	// wrote and that hold nothing else since: a file it staged or wrote
	// to put back, until it is exchanged with what stood in its place,
	// or may hold what somebody saved (clean). A Worker that starts
	// again knows none.
	mine map[string]bool
}

// own says that the file name of the staging directory is one the Worker
// wrote (mine), or that it may hold something else now.
func (t tree) own(name string, ours bool) {
	if t.mine == nil {
		return
	}
	if ours {
		t.mine[name] = true
	} else {
		delete(t.mine, name)
	}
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
	for i := 0; i < len(name); i++ {
		if name[i] != '/' {
			continue
		}
		info, err := t.root.Lstat(name[:i])
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return absent, 0, nil
		case errors.Is(err, fs.ErrPermission):
			return unsafe, 0, nil
		case err != nil:
			return "", 0, err
		case !info.IsDir():
			return unsafe, 0, nil
		}
	}
	info, err := t.root.Lstat(name)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return absent, 0, nil
	case errors.Is(err, fs.ErrPermission):
		return unsafe, 0, nil
	case err != nil:
		return "", 0, err
	case !info.Mode().IsRegular() || info.Size() > configspec.MaxFileBytes:
		return unsafe, 0, nil
	}
	f, err := t.root.Open(name)
	if errors.Is(err, fs.ErrPermission) {
		return unsafe, 0, nil
	}
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	size, err := io.Copy(h, io.LimitReader(f, configspec.MaxFileBytes+1))
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), size, nil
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
			_, err := s.t.root.Lstat(path.Join(dir, seg))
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

// fit takes what look found at name, a file or nothing, for unsafe when
// it is not at name itself: a file under another spelling of name, or
// nothing at all under a directory of another spelling.
func (s *spelling) fit(name, now string) (string, error) {
	var (
		how int
		err error
	)
	switch now {
	case unsafe:
		return unsafe, nil
	case absent:
		how, err = s.way(name)
	default:
		how, err = s.of(name)
	}
	if err != nil {
		return "", err
	}
	if how != spelled {
		return unsafe, nil
	}
	return now, nil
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
	entries, err := fs.ReadDir(s.t.root.FS(), dir)
	switch {
	case errors.Is(err, fs.ErrPermission):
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
// the applied revision has, want what the new one has.
type both struct{ path, now, was, want string }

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
	// a file it never put there, and target has none: not the
	// platform's, and not made from anything of it. They are held.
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
// A file that is in the directory under another spelling of its name is
// not the file of this path: something else is in its place, as a link
// would be. So it is with a path that a file of applied lies on the way
// of, when a revision makes a file a directory, a directory a file, or
// renames a file to another spelling: the old file goes with this
// application, the new one is blocked, and the look that follows writes
// it (ledger.Unplaced). A file is not written under a directory of
// another spelling either: it would be found under that name, and be
// missing under its own.
func (t tree) plan(applied, target map[string]string, own bool, unplaced map[string]bool) (outcome, error) {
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
	for _, p := range paths {
		want, was := target[p], applied[p]
		now, err := t.look(p)
		if err != nil {
			return outcome{}, fmt.Errorf("configsync: look at %s: %w", p, err)
		}
		respelled := false
		if now != absent || want != absent {
			// A file under another spelling is another file, and a
			// file to write is not written under another directory.
			read := now
			if err := t.check("spell", p); err != nil {
				return outcome{}, err
			}
			if now, err = sp.fit(p, now); err != nil {
				return outcome{}, err
			}
			if read != absent && read != unsafe && now == unsafe {
				// Here under another spelling, known as such: not a
				// directory that cannot be listed, where the spelling
				// is not known.
				how, err := sp.of(p)
				if err != nil {
					return outcome{}, err
				}
				respelled = how == aliased
			}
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
		case own && now == unsafe:
			// Not a file the Worker reads or replaces.
			out.drift++
			out.kept[p] = true
			// A file it put here, that the revision leaves as it is and
			// that is here under another spelling, was renamed here: the
			// look that follows finds the rename. Not blocked, which
			// would take it for a file never put here.
			if want != absent && !(respelled && want == was && !unplaced[p]) {
				out.blocked[p] = true
			}
		case own && now == was:
			out.changes = append(out.changes, change{Path: p, Before: now, After: want})
		case own && want == was:
			out.kept[p] = true
		case own:
			out.both = append(out.both, both{path: p, now: now, was: was, want: want})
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

// stage writes the new content of every change under tmpDir and reads it
// back. Nothing of the revision is in place yet.
func (t tree) stage(changes []change, content func(sha256 string) ([]byte, bool)) error {
	if err := t.clean(knownOf(changes)); err != nil {
		return err
	}
	if err := t.root.Mkdir(tmpDir, 0o700); err != nil {
		return fmt.Errorf("configsync: make the staging directory: %w", err)
	}
	for i, c := range changes {
		if c.After == "" {
			continue
		}
		if err := t.check("stage", c.Path); err != nil {
			return err
		}
		data, ok := content(c.After)
		if !ok {
			return fmt.Errorf("configsync: no content for %s", c.Path)
		}
		name := staged(i)
		t.own(name, true)
		if err := t.write(name, data); err != nil {
			return fmt.Errorf("configsync: stage %s: %w", c.Path, err)
		}
		if got, err := t.look(name); err != nil || got != c.After {
			return fmt.Errorf("configsync: %s was not staged as it was sent", c.Path)
		}
	}
	return nil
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

// commit moves every staged file into place and removes what is to go,
// in order, and returns how many changes it made before it stopped. Each
// file is looked at again first, and so is what was staged for it: one
// that changed since stops the application (commitOne).
func (t tree) commit(changes []change) (done int, err error) {
	for i := range changes {
		if moved, err := t.commitOne(i, &changes[i]); err != nil {
			if moved {
				return i + 1, err
			}
			return i, err
		}
	}
	return len(changes), nil
}

// How a file is moved (rename): replacing what is at the other name
// (plain), replacing nothing (noReplace), or exchanging the two names in
// one step (exchange).
type renameHow int

const (
	plain renameHow = iota
	noReplace
	exchange
)

var (
	// errNoSwap: the system or the file system does not exchange two
	// files in one step, or rename without replacing (ADR-037 A 5): the
	// Worker places with a hold and a check instead.
	errNoSwap = errors.New("configsync: the file system exchanges no files")
	// errUnsafePath: a directory on the way is a link or a file now.
	errUnsafePath = errors.New("configsync: a directory on the way is no directory now")
)

// rename moves from to to, both paths of the scope, as how says
// (renameOS). A test makes the system one without an exchange with the
// fault seam: errNoSwap at the step "rename".
func (t tree) rename(from, to string, how renameHow) error {
	if how != plain && t.fault != nil && errors.Is(t.fault("rename", to), errNoSwap) {
		return errNoSwap
	}
	return t.renameOS(from, to, how)
}

// asideDir, in the directory of a scope, is where a file the Worker took
// out of its place and could not put back, or could not tell to be its
// own, is kept (ADR-037 A 3): nothing a user saved is removed by a
// clean-up. Like tmpDir it is the platform's, and no file of a revision.
const asideDir = ".aeos-kept"

// commitOne makes the i-th change c of an application: it looks at the
// file again first, and at what was staged for it, and refuses
// (apply.changed_meanwhile) when the file is not what c says it was
// before; it reads the file back after it moved it. moved says whether
// the file was changed (then it counts as done, whatever err says).
//
// Nothing that is saved meanwhile is destroyed (ADR-037 A): a file is
// replaced by exchanging it with the staged file in one step (placeOver),
// a new file is put where none is without replacing one that came
// meanwhile (placeNew), and a file that goes is moved aside first
// (takeAway). What was taken out is examined; what was saved meanwhile is
// put back, or kept, and the change is refused as changed meanwhile. What
// was taken out stays in the staging directory until the application
// ends or is undone: the undoing puts it back from there.
func (t tree) commitOne(i int, c *change) (moved bool, err error) {
	if err := t.check("commit", c.Path); err != nil {
		return false, err
	}
	if c.After != "" {
		if dir := path.Dir(c.Path); dir != "." {
			if err := t.makeDirs(dir); errors.Is(err, errUnsafePath) {
				return false, refuse("apply.changed_meanwhile")
			} else if err != nil {
				return false, fmt.Errorf("configsync: make the directory of %s: %w", c.Path, err)
			}
		}
		if got, err := t.look(staged(i)); err != nil || got != c.After {
			return false, fmt.Errorf("configsync: what was staged for %s is no longer what was sent", c.Path)
		}
	}
	now, err := t.look(c.Path)
	if err != nil {
		return false, fmt.Errorf("configsync: look at %s: %w", c.Path, err)
	}
	if now != c.Before {
		return false, refuse("apply.changed_meanwhile")
	}
	t.writes(c.Path)
	if err := t.check("place", c.Path); err != nil {
		return false, err
	}
	switch {
	case c.After == "":
		moved, err = t.takeAway(c.Path, c.Before, held(i))
		c.taken = moved
		return moved, err
	case c.Before == absent:
		moved, err = t.placeNew(staged(i), c.Path, c.After)
	default:
		moved, err = t.placeOver(staged(i), c.Path, c.Before, c.After, held(i))
	}
	if err != nil {
		return moved, err
	}
	// From here the file is changed: it counts as done whether or not
	// it reads back right.
	if err := t.check("readback", c.Path); err != nil {
		return true, err
	}
	got, err := t.look(c.Path)
	if err != nil {
		return true, fmt.Errorf("configsync: %s does not read back: %w", c.Path, err)
	}
	if got != c.After {
		// Saved after it was placed: what the Worker placed was its own,
		// read through the very file it placed (placeOver, placeNew).
		return true, refuse("apply.changed_meanwhile")
	}
	return true, nil
}

func staged(i int) string { return tmpDir + "/" + strconv.Itoa(i) }

// held is where what stood at the path of the i-th change is held when it
// is taken out (a removal; a replacement where nothing is exchanged).
func held(i int) string { return tmpDir + "/held-" + strconv.Itoa(i) }

// noLinksHere says whether err, which making a hard link returned, says
// that this file system makes none (FAT, exFAT, some network file
// systems): not supported, or across devices; or refused, when a link to
// own, a file the Worker made in the staging directory, is refused too.
// A refusal for this one file only (one the Worker's user does not own,
// where the system protects such links), a limit of links, or an error
// of the disk is not: the application is refused then, and tried again
// at its time, rather than made with nothing held.
func (t tree) noLinksHere(err error, own string) bool {
	switch {
	case errors.Is(err, errors.ErrUnsupported), errors.Is(err, syscall.EXDEV):
		return true
	case !errors.Is(err, fs.ErrPermission) || own == "":
		return false
	}
	probe := tmpDir + "/probe"
	t.own(probe, true)
	perr := t.link(own, probe, probe)
	if perr == nil {
		_ = t.removeFile(probe)
		return false
	}
	return errors.Is(perr, fs.ErrPermission) || errors.Is(perr, errors.ErrUnsupported)
}

// placedUnheld says that a file is placed with nothing held: the file
// system makes no hard links (ADR-037 A 7).
func (t tree) placedUnheld() {
	if t.unheld != nil {
		t.unheld()
	}
}

// placedUnswapped says that a file is placed without an exchange: the
// system or the file system has none (ADR-037 A 5).
func (t tree) placedUnswapped() {
	if t.unswapped != nil {
		t.unswapped()
	}
}

// ownStaged opens the file staged at src, which the Worker wrote, and
// reads it: it is the file the Worker is to place only if it holds after.
// It is kept open: what was placed is read again through it (sameAs).
func (t tree) ownStaged(src, after string) (*os.File, string, error) {
	f, err := t.openFile(src)
	if err != nil {
		return nil, "", fmt.Errorf("configsync: what was staged is not there: %w", err)
	}
	id, err := identityOf(f)
	if err == nil && !sameAs(f, after) {
		err = errors.New("configsync: what was staged is no longer what was sent")
	}
	if err != nil {
		f.Close()
		return nil, "", err
	}
	return f, id, nil
}

// sameAs says whether the file f holds sum (its SHA-256), read from its
// start; a file larger than one of a revision may be holds none.
func sameAs(f *os.File, sum string) bool {
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return false
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, configspec.MaxFileBytes+1))
	return err == nil && n <= configspec.MaxFileBytes && hex.EncodeToString(h.Sum(nil)) == sum
}

// placeOver puts the file src at name, where a file that holds expect
// was a moment ago, and after is what src holds. The two are exchanged in
// one step: what stood at name at that instant is at src after it, whole,
// and is examined there. One that holds something else is a save that
// landed before the exchange: it is exchanged back (swapBack), and the
// change is refused as changed meanwhile. What was placed is read again
// through the file the Worker staged: if it is not after, what was
// staged was changed before it was placed, and it is taken back too (an
// error of the staging directory, not a save). Where nothing is
// exchanged (errNoSwap), placeHeld.
func (t tree) placeOver(src, name, expect, after, hold string) (moved bool, err error) {
	ours, id, err := t.ownStaged(src, after)
	if err != nil {
		return false, err
	}
	defer ours.Close()
	if err := t.check("swap", name); err != nil {
		return false, err
	}
	err = t.rename(src, name, exchange)
	switch {
	case errors.Is(err, errNoSwap):
		t.placedUnswapped()
		return t.placeHeld(src, name, expect, after, hold)
	case errors.Is(err, errUnsafePath):
		return false, refuse("apply.changed_meanwhile")
	case errors.Is(err, fs.ErrNotExist):
		if _, gone := t.identity(src); gone != nil {
			return false, fmt.Errorf("configsync: the staging directory of %s is gone: %w", name, gone)
		}
		// Removed meanwhile: that stays.
		return false, refuse("apply.changed_meanwhile")
	case err != nil:
		return false, fmt.Errorf("configsync: put %s in place: %w", name, err)
	}
	// What stood at name is at src now.
	t.own(src, false)
	if err := t.check("held", name); err != nil {
		return true, err
	}
	if !sameAs(ours, after) {
		// Whatever it holds, it was not verified: it goes.
		if _, err := t.swapBack(id, src, name, ""); err != nil {
			return true, err
		}
		return false, fmt.Errorf("configsync: what was staged for %s changed before it was placed", name)
	}
	was, err := t.look(src)
	if err != nil {
		// It stays where it is, unexamined: the undoing puts it back.
		return true, fmt.Errorf("configsync: look at what stood at %s: %w", name, err)
	}
	if was == expect {
		return true, nil
	}
	back, err := t.swapBack(id, src, name, after)
	if err != nil {
		return true, err
	}
	return !back, refuse("apply.changed_meanwhile")
}

// swapBack exchanges the file at name, which is id (the Worker's), with
// the one at src, which stood there before, and says whether that is
// where it stands again. One that is not the Worker's by then (saved
// again since) is not exchanged; and when what came out is not the
// Worker's file, or, with want, no longer holds want (written in place
// since), it is exchanged back once more: the newer save stands, and the
// earlier one stays at src, to be kept (clean). Nothing is replaced: an
// exchange removes nothing.
func (t tree) swapBack(id, src, name, want string) (bool, error) {
	if now, err := t.identity(name); err != nil || now != id {
		return false, nil
	}
	if err := t.rename(src, name, exchange); err != nil {
		return false, fmt.Errorf("configsync: put back what stood at %s: %w", name, err)
	}
	if out, err := t.identity(src); err == nil && out == id {
		if sum, err := t.look(src); want == "" || (err == nil && sum == want) {
			return true, nil
		}
	}
	if err := t.rename(src, name, exchange); err != nil {
		return false, fmt.Errorf("configsync: put back what was saved at %s: %w", name, err)
	}
	return false, nil
}

// placeHeld is placeOver where nothing is exchanged (ADR-037 A 5): the
// file that is there is held at hold (a hard link) while src is moved
// over it; if it holds something else then, a save landed in it
// meanwhile: it is put back, unless name was saved again since (then that
// stays, and the earlier save stays held, to be kept), and the change is
// refused as changed meanwhile. A rename save made between the hold and
// the rename is replaced: the window owner decision 27 accepted for
// these systems.
func (t tree) placeHeld(src, name, expect, after, hold string) (moved bool, err error) {
	isHeld := true
	if err := t.link(name, hold, name); err != nil {
		switch {
		case errors.Is(err, fs.ErrNotExist):
			// Gone since it was looked at: removed meanwhile.
			return false, refuse("apply.changed_meanwhile")
		case t.noLinksHere(err, src):
			isHeld = false
			t.placedUnheld()
		default:
			return false, fmt.Errorf("configsync: hold %s while it is replaced: %w", name, err)
		}
	}
	if err := t.rename(src, name, plain); err != nil {
		// What is held is what stands at name: the same file.
		return false, fmt.Errorf("configsync: put %s in place: %w", name, err)
	}
	if !isHeld {
		return true, nil
	}
	if err := t.check("held", name); err != nil {
		return true, err
	}
	was, err := t.look(hold)
	if err != nil {
		return true, fmt.Errorf("configsync: look at what %s held: %w", name, err)
	}
	if was == expect {
		return true, nil
	}
	now, err := t.look(name)
	if err != nil {
		return true, fmt.Errorf("configsync: look at %s: %w", name, err)
	}
	if now != after {
		// Saved again since it was put there: the latest save stays,
		// and the earlier one, held, is kept.
		return true, refuse("apply.changed_meanwhile")
	}
	if err := t.rename(hold, name, plain); err != nil {
		return true, fmt.Errorf("configsync: put back what was saved at %s: %w", name, err)
	}
	return false, refuse("apply.changed_meanwhile")
}

// placeNew puts the file src at name, where nothing was a moment ago,
// replacing nothing: a file made there meanwhile stays, and the change is
// refused as changed meanwhile. What was placed is read again through the
// file the Worker staged; if it is not after, it is taken back (takeBack).
// Where no rename replaces nothing, as a hard link.
func (t tree) placeNew(src, name, after string) (moved bool, err error) {
	ours, id, err := t.ownStaged(src, after)
	if err != nil {
		return false, err
	}
	defer ours.Close()
	if err := t.check("swap", name); err != nil {
		return false, err
	}
	err = t.rename(src, name, noReplace)
	if errors.Is(err, errNoSwap) {
		err = t.link(src, name, name)
		switch {
		case err == nil:
			_ = t.removeFile(src)
		case errors.Is(err, fs.ErrExist):
		case !t.noLinksHere(err, src):
		default:
			t.placedUnheld()
			err = t.rename(src, name, plain)
		}
	}
	switch {
	case errors.Is(err, fs.ErrExist):
		return false, refuse("apply.changed_meanwhile")
	case errors.Is(err, errUnsafePath):
		return false, refuse("apply.changed_meanwhile")
	case err != nil:
		return false, fmt.Errorf("configsync: put %s in place: %w", name, err)
	}
	if err := t.check("held", name); err != nil {
		return true, err
	}
	if !sameAs(ours, after) {
		t.own(src, false)
		if !t.takeBack(id, name, src) {
			return true, fmt.Errorf("configsync: what was staged for %s changed before it was placed, and %s was saved since", name, name)
		}
		return false, fmt.Errorf("configsync: what was staged for %s changed before it was placed", name)
	}
	return true, nil
}

// takeBack moves the file at name, which is id (the Worker's), to to,
// where nothing is, and says whether it did. One that is not the Worker's
// by the time it is moved (saved there since) is moved back, or, where a
// file came at name meanwhile, stays at to, to be kept.
func (t tree) takeBack(id, name, to string) bool {
	if now, err := t.identity(name); err != nil || now != id {
		return false
	}
	if err := t.moveAside(name, to); err != nil {
		return false
	}
	if out, err := t.identity(to); err == nil && out == id {
		return true
	}
	_ = t.putBack(to, name)
	return false
}

// moveAside moves the file at name to to, where nothing is, replacing
// nothing where the system can say so.
func (t tree) moveAside(name, to string) error {
	err := t.rename(name, to, noReplace)
	if errors.Is(err, errNoSwap) {
		err = t.rename(name, to, plain)
	}
	return err
}

// putBack moves the file at from back to name, replacing nothing: where
// something is at name by now, it stays, and so does the file at from.
// Where no rename replaces nothing, by a hard link and the removal of the
// file at from.
func (t tree) putBack(from, name string) error {
	err := t.rename(from, name, noReplace)
	if !errors.Is(err, errNoSwap) {
		return err
	}
	err = t.link(from, name, name)
	switch {
	case err == nil:
		return t.removeFile(from)
	case errors.Is(err, fs.ErrExist):
		return err
	case !t.noLinksHere(err, from):
		return err
	}
	if _, err := t.identity(name); !errors.Is(err, fs.ErrNotExist) {
		return fs.ErrExist
	}
	return t.rename(from, name, plain)
}

// takeAway removes the file at name, which held expect a moment ago, and
// the directories it leaves empty. It is moved aside to hold in one step
// first, replacing nothing, and examined there. A file that holds
// something else is a save that landed in it meanwhile: it is put back
// where nothing came since (else it stays held, to be kept), and the
// removal is refused as changed meanwhile. A file that is gone already
// was removed by somebody else: the removal is not the Worker's, and an
// undoing does not make the file again. moved says whether the Worker
// took the file away.
func (t tree) takeAway(name, expect, hold string) (moved bool, err error) {
	t.writes(name)
	if err := t.moveAside(name, hold); err != nil {
		switch {
		case errors.Is(err, errUnsafePath):
			return false, refuse("apply.changed_meanwhile")
		case !errors.Is(err, fs.ErrNotExist):
			return false, err
		}
		// Either name is gone, or the staging directory is: a file that
		// is still there is not removed.
		if _, err := t.identity(name); !errors.Is(err, fs.ErrNotExist) {
			if err == nil {
				err = errors.New("the staging directory is gone")
			}
			return false, fmt.Errorf("configsync: take %s away: %w", name, err)
		}
		t.removeEmpty(name)
		return false, nil
	}
	if err := t.check("held", name); err != nil {
		return true, err
	}
	was, err := t.look(hold)
	if err != nil {
		return true, fmt.Errorf("configsync: look at what %s held: %w", name, err)
	}
	if was == expect {
		t.removeEmpty(name)
		return true, nil
	}
	if err := t.putBack(hold, name); err != nil && !errors.Is(err, fs.ErrExist) {
		return true, fmt.Errorf("configsync: put back what was saved at %s: %w", name, err)
	}
	return false, refuse("apply.changed_meanwhile")
}

// removeEmpty removes the directories on the way to name that are empty:
// only directories (removeDir), never a file that stands where one was.
func (t tree) removeEmpty(name string) {
	for dir := path.Dir(name); dir != "."; dir = path.Dir(dir) {
		if t.removeDir(dir) != nil {
			break // not empty, no directory, or not ours to remove
		}
	}
}

// remove deletes a file and the directories it leaves empty.
func (t tree) remove(name string) error {
	t.writes(name)
	if err := t.removeFile(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	t.removeEmpty(name)
	return nil
}

// undo puts back what the changes replaced, from what was taken out of
// its place and is still in the staging directory where there is that:
// what stood there, whole, whatever it held (a save made meanwhile
// included). A removal the Worker did not make (somebody else removed the
// file first) is not undone: nothing of it is in the staging directory,
// and a file is not made again from the revision. Each file is put
// back only where the directory holds what the Worker put there, or
// nothing: a file that is something else by now is left alone, and so is
// one that is saved while it is put back (ADR-037 A). old returns the
// content a file held before, by SHA-256, for a replacement of which
// nothing is left in the staging directory, where the file holds what
// the Worker put there. What is left there
// at the end is removed when it is content the Worker can tell (known,
// and what the changes hold), and kept otherwise (clean).
func (t tree) undo(changes []change, known map[string]bool, old func(sha256 string) ([]byte, bool)) error {
	var first error
	note := func(err error) {
		if first == nil && ruleOf(err) != "apply.changed_meanwhile" {
			first = err
		}
	}
	for i := len(changes) - 1; i >= 0; i-- {
		c := changes[i]
		now, err := t.look(c.Path)
		if err != nil {
			note(fmt.Errorf("configsync: look at %s: %w", c.Path, err))
			continue
		}
		if err := t.check("place", c.Path); err != nil {
			note(err)
			continue
		}
		if err := t.undoOne(i, c, now, old); err != nil {
			note(fmt.Errorf("configsync: put %s back: %w", c.Path, err))
		}
	}
	for sum := range knownOf(changes) {
		known[sum] = true
	}
	if err := t.clean(known); err != nil {
		note(err)
	}
	return first
}

// undoOne undoes the i-th change c, the file at its path holding now.
func (t tree) undoOne(i int, c change, now string, old func(string) ([]byte, bool)) error {
	// What was taken out of the place: held (a removal, a replacement
	// with a hold), or exchanged into the staged file's place.
	out := ""
	if _, err := t.identity(held(i)); err == nil {
		out = held(i)
	} else if c.After != "" && c.Before != absent {
		if sum, err := t.look(staged(i)); err == nil && sum != absent && sum != unsafe && sum != c.After {
			out = staged(i)
		}
	}
	switch {
	case out != "" && now == absent:
		// The directories it was in went with it, if it left them empty.
		if err := t.makeDirs(path.Dir(c.Path)); err != nil {
			return err
		}
		return t.putBack(out, c.Path)
	case out != "" && now == c.After && out == staged(i):
		_, err := t.swapBackAt(out, c.Path, c.After)
		return err
	case out != "" && now == c.After:
		return t.overWith(out, c.Path, c.After, i)
	case out != "":
		// Saved since: that stays, and what was taken out is kept.
		return nil
	case c.After == absent && (!c.taken || now != absent):
		// A removal with nothing held was not the Worker's.
		return nil
	case c.After == absent:
		data, ok := old(c.Before)
		if !ok {
			return errors.New("the content it held before is gone")
		}
		return t.replace(c.Path, data, c.Before, absent, i)
	case now != c.After || now == c.Before:
		return nil
	case c.Before == absent:
		// What the Worker placed where nothing was, as it placed it.
		if err := t.makeRoom(); err != nil {
			return err
		}
		_, err := t.takeAway(c.Path, c.After, tmpDir+"/held-undo-"+strconv.Itoa(i))
		return err
	}
	data, ok := old(c.Before)
	if !ok {
		return errors.New("the content it held before is gone")
	}
	return t.replace(c.Path, data, c.Before, c.After, i)
}

// swapBackAt exchanges what was taken out, at out, with the Worker's file
// at name, which holds want, as swapBack does, the Worker's file told by
// its identity now.
func (t tree) swapBackAt(out, name, want string) (bool, error) {
	id, err := t.identity(name)
	if err != nil {
		return false, nil
	}
	return t.swapBack(id, out, name, want)
}

// overWith puts the file at out back at name, which holds the Worker's
// after: by an exchange where there is one (what was at name goes to
// out), else by a hold of name and a rename (placeHeld).
func (t tree) overWith(out, name, after string, i int) error {
	back, err := t.swapBackAt(out, name, after)
	switch {
	case back, err == nil:
		// Put back; or saved since, and that stays (out is kept).
		return nil
	case !errors.Is(err, errNoSwap):
		return err
	}
	sum, err := t.look(out)
	if err != nil {
		return err
	}
	_, err = t.placeHeld(out, name, after, sum, tmpDir+"/held-undo-"+strconv.Itoa(i))
	return err
}

// makeRoom makes the staging directory, where a file is written or held
// on its way. A link in its place would lead what follows to another
// directory of the scope: it is removed, the link and not what it names.
func (t tree) makeRoom() error {
	if info, err := t.root.Lstat(tmpDir); err == nil && !info.IsDir() {
		if info.Mode()&fs.ModeSymlink == 0 {
			return errors.New("configsync: something that is no directory is where the staging directory goes")
		}
		if err := t.removeFile(tmpDir); err != nil {
			return err
		}
	}
	if err := t.root.Mkdir(tmpDir, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	return nil
}

// replace writes content (sum) at name, which holds expect (absent: no
// file), through the staging directory, so that the file is whole
// whenever it is seen, and nothing saved there meanwhile is destroyed
// (placeOver, placeNew): that stays. i names its files there.
func (t tree) replace(name string, content []byte, sum, expect string, i int) error {
	if err := t.makeRoom(); err != nil {
		return err
	}
	tmp := tmpDir + "/undo-" + strconv.Itoa(i)
	t.own(tmp, true)
	if err := t.write(tmp, content); err != nil {
		return err
	}
	t.writes(name)
	if dir := path.Dir(name); dir != "." {
		if err := t.makeDirs(dir); err != nil {
			return err
		}
	}
	place := func() (bool, error) {
		return t.placeOver(tmp, name, expect, sum, tmpDir+"/held-undo-"+strconv.Itoa(i))
	}
	if expect == absent {
		place = func() (bool, error) { return t.placeNew(tmp, name, sum) }
	}
	if _, err := place(); err != nil {
		return err
	}
	got, err := t.look(name)
	if err != nil {
		return fmt.Errorf("it does not read back: %w", err)
	}
	if got != sum {
		// Saved since it was put back: that stays.
		return refuse("apply.changed_meanwhile")
	}
	return nil
}

// knownOf returns the contents the changes are about, by SHA-256: what
// the Worker can tell (it has them, or the revisions do).
func knownOf(changes []change) map[string]bool {
	known := map[string]bool{}
	for _, c := range changes {
		for _, sum := range []string{c.Before, c.After} {
			if sum != absent && sum != unsafe {
				known[sum] = true
			}
		}
	}
	return known
}

// clean empties the staging directory (ADR-037 A 3): a file there that
// holds content the Worker can tell (known: what the changes put, or
// what they replaced), or that the Worker wrote and that holds nothing
// else (mine), is removed; anything else (a file that stood in
// the place of one and was saved meanwhile, something the Worker cannot
// read, a directory) was not the Worker's to remove, and is moved to the
// kept directory, under a name of its own, and said (tree.kept). Then the
// staging directory itself goes, if it is empty.
func (t tree) clean(known map[string]bool) error {
	switch info, err := t.root.Lstat(tmpDir); {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil:
		return fmt.Errorf("configsync: look at the staging directory: %w", err)
	case info.Mode()&fs.ModeSymlink != 0:
		// A link in its place: the link goes, not what it names.
		return t.removeFile(tmpDir)
	case !info.IsDir():
		if err := t.setAside(tmpDir, tmpDir); err != nil {
			return err
		}
		if t.kept != nil {
			t.kept(1)
		}
		return nil
	}
	entries, err := fs.ReadDir(t.root.FS(), tmpDir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("configsync: list the staging directory: %w", err)
	}
	kept := 0
	var first error
	for _, e := range entries {
		name := tmpDir + "/" + e.Name()
		if e.Type().IsRegular() {
			if sum, err := t.look(name); err == nil && (known[sum] || t.mine[name]) {
				if err := t.removeFile(name); err != nil && first == nil {
					first = err
				}
				continue
			}
		}
		if err := t.setAside(name, e.Name()); err != nil {
			if first == nil {
				first = err
			}
			continue
		}
		kept++
	}
	if kept > 0 && t.kept != nil {
		t.kept(kept)
	}
	if err := t.removeDir(tmpDir); err != nil && !errors.Is(err, fs.ErrNotExist) && first == nil {
		first = fmt.Errorf("configsync: clear the staging directory: %w", err)
	}
	return first
}

// setAside moves the entry name of the staging directory to the kept
// directory, as base under a name no other has.
func (t tree) setAside(name, base string) error {
	if err := t.root.Mkdir(asideDir, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("configsync: make the directory of kept files: %w", err)
	}
	for n := 0; ; n++ {
		to := asideDir + "/" + strconv.FormatInt(time.Now().UnixNano(), 10) + "-" + strconv.Itoa(n) + "-" + base
		err := t.rename(name, to, noReplace)
		if errors.Is(err, errNoSwap) {
			if _, there := t.identity(to); !errors.Is(there, fs.ErrNotExist) {
				continue
			}
			err = t.rename(name, to, plain)
		}
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return fmt.Errorf("configsync: keep what was left in the staging directory: %w", err)
		}
		return nil
	}
}

// contextErr reports whether err is the caller giving up, which is no
// fault of the revision or the directory.
func contextErr(ctx context.Context, err error) bool {
	return ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}
