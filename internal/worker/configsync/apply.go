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
	// held (noLinksHere).
	unheld func()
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
	if err := t.root.RemoveAll(tmpDir); err != nil {
		return fmt.Errorf("configsync: clear the staging directory: %w", err)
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
		if err := t.write(name, data); err != nil {
			return fmt.Errorf("configsync: stage %s: %w", c.Path, err)
		}
		if got, err := t.look(name); err != nil || got != c.After {
			return fmt.Errorf("configsync: %s was not staged as it was sent", c.Path)
		}
	}
	return nil
}

func staged(i int) string { return tmpDir + "/" + strconv.Itoa(i) }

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

// commitOne makes the i-th change c of an application: it looks at the
// file again first, and at what was staged for it, and refuses
// (apply.changed_meanwhile) when the file is not what c says it was
// before; it reads the file back after it moved it. moved says whether
// the file was changed (then it counts as done, whatever err says).
//
// Nothing that is saved meanwhile is destroyed (ADR-037 A): the file that
// was there is held while the new one is put in its place (placeOver), a
// new file is put where none is without replacing one that came meanwhile
// (placeNew), and a file that goes is moved aside first (takeAway). What
// was saved meanwhile is put back, or left where it is, and the change
// is refused as changed meanwhile. A file that does not read back as it
// was staged was saved after it was put there: what was staged was read
// back right before it was moved, and a rename does not change content.
// It is left as it is, and so is it when the application is undone.
func (t tree) commitOne(i int, c *change) (moved bool, err error) {
	if err := t.check("commit", c.Path); err != nil {
		return false, err
	}
	if c.After != "" {
		if dir := path.Dir(c.Path); dir != "." {
			if err := t.root.MkdirAll(dir, 0o755); err != nil {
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
	hold := tmpDir + "/held-" + strconv.Itoa(i)
	switch {
	case c.After == "":
		if moved, err = t.takeAway(c.Path, c.Before, hold); err != nil {
			return moved, err
		}
		return true, nil
	case c.Before == absent:
		moved, err = t.placeNew(staged(i), c.Path)
	default:
		moved, err = t.placeOver(staged(i), c.Path, c.Before, c.After, hold)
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
		return true, refuse("apply.changed_meanwhile")
	}
	return true, nil
}

// link makes newname a hard link to the file at oldname. The fault seam
// is asked first with path, the path of the directory the link is for.
func (t tree) link(oldname, newname, path string) error {
	if err := t.check("link", path); err != nil {
		return err
	}
	return t.root.Link(oldname, newname)
}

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
	_ = t.root.Remove(probe)
	perr := t.link(own, probe, probe)
	if perr == nil {
		_ = t.root.Remove(probe)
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

// placeOver puts the file src at name, where a file that holds expect
// was a moment ago, and after is what src holds. The file that is there
// is held at hold (a hard link) while src is moved over it; if it holds
// something else then, a save landed in it meanwhile, or replaced it: it
// is put back, unless name was saved again since (then that stays, and
// the earlier save, held, is let go: ADR-037 limit 3), and the change is
// refused as changed meanwhile.
func (t tree) placeOver(src, name, expect, after, hold string) (moved bool, err error) {
	held := true
	if err := t.root.Remove(hold); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	if err := t.link(name, hold, name); err != nil {
		switch {
		case errors.Is(err, fs.ErrNotExist):
			// Gone since it was looked at: removed meanwhile.
			return false, refuse("apply.changed_meanwhile")
		case t.noLinksHere(err, src):
			held = false
			t.placedUnheld()
		default:
			return false, fmt.Errorf("configsync: hold %s while it is replaced: %w", name, err)
		}
	}
	if err := t.root.Rename(src, name); err != nil {
		if held {
			_ = t.root.Remove(hold)
		}
		return false, fmt.Errorf("configsync: put %s in place: %w", name, err)
	}
	if !held {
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
		_ = t.root.Remove(hold)
		return true, nil
	}
	if now, err := t.look(name); err != nil || now != after {
		// Saved again since it was put there: the latest save stays.
		_ = t.root.Remove(hold)
		return true, refuse("apply.changed_meanwhile")
	}
	if err := t.root.Rename(hold, name); err != nil {
		return true, fmt.Errorf("configsync: put back what was saved at %s: %w", name, err)
	}
	return false, refuse("apply.changed_meanwhile")
}

// placeNew puts the file src at name, where nothing was a moment ago: as a
// hard link, which replaces nothing. A file made there meanwhile stays, and
// the change is refused as changed meanwhile.
func (t tree) placeNew(src, name string) (moved bool, err error) {
	err = t.link(src, name, name)
	switch {
	case err == nil:
		_ = t.root.Remove(src)
		return true, nil
	case errors.Is(err, fs.ErrExist):
		return false, refuse("apply.changed_meanwhile")
	case !t.noLinksHere(err, src):
		return false, fmt.Errorf("configsync: put %s in place: %w", name, err)
	}
	t.placedUnheld()
	if err := t.root.Rename(src, name); err != nil {
		return false, fmt.Errorf("configsync: put %s in place: %w", name, err)
	}
	return true, nil
}

// takeAway removes the file at name, which held expect a moment ago, and
// the directories it leaves empty. It is moved aside to hold first; if it
// holds something else then, a save landed in it meanwhile, or replaced
// it: it is put back where nothing came since, and the removal is refused
// as changed meanwhile. moved says whether the file is gone.
func (t tree) takeAway(name, expect, hold string) (moved bool, err error) {
	t.writes(name)
	if err := t.root.Rename(name, hold); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			// Removed meanwhile: what this would do is done.
			t.removeEmpty(name)
			return true, nil
		}
		return false, err
	}
	if err := t.check("held", name); err != nil {
		return true, err
	}
	was, err := t.look(hold)
	if err != nil {
		return true, fmt.Errorf("configsync: look at what %s held: %w", name, err)
	}
	if was == expect {
		_ = t.root.Remove(hold)
		t.removeEmpty(name)
		return true, nil
	}
	// Put back as a link, which replaces nothing; where no link can be
	// made, by a rename where nothing is.
	err = t.link(hold, name, name)
	if err != nil && !errors.Is(err, fs.ErrExist) {
		if now, lookErr := t.look(name); lookErr == nil && now == absent {
			err = t.root.Rename(hold, name)
		}
	}
	switch {
	case err == nil:
	case errors.Is(err, fs.ErrExist):
		// Another file was made there since: it stays, and the earlier
		// save is let go (ADR-037 limit 3).
	default:
		return true, fmt.Errorf("configsync: put back what was saved at %s: %w", name, err)
	}
	_ = t.root.Remove(hold)
	return false, refuse("apply.changed_meanwhile")
}

// removeEmpty removes the directories on the way to name that are empty.
func (t tree) removeEmpty(name string) {
	for dir := path.Dir(name); dir != "."; dir = path.Dir(dir) {
		if t.root.Remove(dir) != nil {
			break // not empty, or not ours to remove
		}
	}
}

// remove deletes a file and the directories it leaves empty.
func (t tree) remove(name string) error {
	t.writes(name)
	if err := t.root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	t.removeEmpty(name)
	return nil
}

// undo puts back what the changes replaced. A change is undone only where
// the directory still holds what the change put there: a file that is
// something else by now is left alone, and so is one that is saved while
// it is put back (ADR-037 A). old returns the content the directory held
// before, by SHA-256.
func (t tree) undo(changes []change, old func(sha256 string) ([]byte, bool)) error {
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
		if now != c.After || now == c.Before {
			continue
		}
		if err := t.check("place", c.Path); err != nil {
			note(err)
			continue
		}
		if c.Before == absent {
			if err := t.makeRoom(); err != nil {
				note(fmt.Errorf("configsync: take %s back: %w", c.Path, err))
				continue
			}
			if _, err := t.takeAway(c.Path, c.After, tmpDir+"/held-undo"); err != nil {
				note(fmt.Errorf("configsync: take %s back: %w", c.Path, err))
			}
			continue
		}
		data, ok := old(c.Before)
		if !ok {
			note(fmt.Errorf("configsync: the content %s held before is gone", c.Path))
			continue
		}
		if err := t.replace(c.Path, data, c.Before, c.After); err != nil {
			note(fmt.Errorf("configsync: put %s back: %w", c.Path, err))
		}
	}
	if err := t.root.RemoveAll(tmpDir); err != nil {
		note(fmt.Errorf("configsync: clear the staging directory: %w", err))
	}
	return first
}

// makeRoom makes the staging directory, where a file is written or held
// on its way. A link in its place would lead what follows to another
// directory of the scope: it is removed, the link and not what it names.
func (t tree) makeRoom() error {
	if info, err := t.root.Lstat(tmpDir); err == nil && !info.IsDir() {
		if err := t.root.Remove(tmpDir); err != nil {
			return err
		}
	}
	return t.root.MkdirAll(tmpDir, 0o700)
}

// replace writes content (sum) at name, which holds expect (absent: no
// file), through the staging directory, so that the file is whole
// whenever it is seen, and nothing saved there meanwhile is destroyed
// (placeOver, placeNew): that stays.
func (t tree) replace(name string, content []byte, sum, expect string) error {
	if err := t.makeRoom(); err != nil {
		return err
	}
	tmp := tmpDir + "/undo"
	if err := t.root.Remove(tmp); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := t.write(tmp, content); err != nil {
		return err
	}
	t.writes(name)
	if dir := path.Dir(name); dir != "." {
		if err := t.root.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	place := func() (bool, error) { return t.placeOver(tmp, name, expect, sum, tmpDir+"/held-undo") }
	if expect == absent {
		place = func() (bool, error) { return t.placeNew(tmp, name) }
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

// contextErr reports whether err is the caller giving up, which is no
// fault of the revision or the directory.
func contextErr(ctx context.Context, err error) bool {
	return ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}
