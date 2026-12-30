//go:build unix

package configsync

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// handles: the directory of a scope is changed through directory handles
// opened one name at a time without following a link (ADR-037 A 7). A
// directory on the way that was replaced by a link or a file since it was
// looked at stops the operation (errUnsafePath): it does not lead it to
// another directory, inside the scope or out of it.

// Whatever has a name may be a pipe by the time it is opened, and to open one waits until somebody
// writes to it, which stops the Worker without a word. So a file is opened with noWait and judged
// by its handle (readOpen), and a directory as one and nothing else (list, openRoot, dirAt).
const noWait = unix.O_NONBLOCK

// list is what is in the directory dir of the scope ("." for the top), by name. No link leads to
// it; where something else has the name, that is errUnsafePath.
func (t tree) list(dir string) ([]fs.DirEntry, error) {
	if !fs.ValidPath(dir) {
		return nil, &fs.PathError{Op: "readdir", Path: dir, Err: fs.ErrInvalid}
	}
	t.way = nil // this looks, and changes nothing
	fd, err := t.dirAt(dir)
	if err != nil {
		return nil, pathErr(err)
	}
	f := os.NewFile(uintptr(fd), path.Join(t.root.Name(), dir))
	defer f.Close()
	entries, err := f.ReadDir(-1)
	slices.SortFunc(entries, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	return entries, err
}

// openRoot is os.OpenRoot of a directory and of nothing else: with a slash at the end the system
// refuses whatever is none, and does not wait for a pipe. The root's name has it too (rootName).
func openRoot(dir string) (*os.Root, error) { return os.OpenRoot(dir + "/") }

// dirAt opens the directory dir of the scope ("." for the top) and
// returns its handle. Where t proves the way to dir (through), each level
// is judged on the handle it was opened by, from the handle of the level
// above: the handle returned is on the directory the Worker knows, and
// whatever is then done by it is done there (ADR-037 W2). This is the one
// place the directories of the scope are opened.
func (t tree) dirAt(dir string) (int, error) {
	top, err := t.root.Open(".")
	if err != nil {
		return -1, err
	}
	fd, err := unix.Dup(int(top.Fd()))
	top.Close()
	if err != nil {
		return -1, err
	}
	unix.CloseOnExec(fd)
	if dir == "." || dir == "" {
		return fd, nil
	}
	w := t.proves(dir)
	level := ""
	for k, name := range strings.Split(dir, "/") {
		level = path.Join(level, name)
		next, err := unix.Openat(fd, name, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
		unix.Close(fd)
		if err != nil {
			err = pathErr(err)
			switch {
			case w == nil:
			case errors.Is(err, unix.ENOENT):
				// Missing: whether the Worker may make it, or somebody
				// else moved it away, the way says.
				if err := w.at(k, level, "", false, ""); err != nil {
					return -1, err
				}
				return -1, fs.ErrNotExist
			case errors.Is(err, errUnsafePath):
				// A link or a file where the directory was.
				return -1, errUnproven
			}
			return -1, err
		}
		if w != nil {
			var st unix.Stat_t
			if err := unix.Fstat(next, &st); err != nil {
				unix.Close(next)
				return -1, err
			}
			born, err := t.born(next, &st)
			if err == nil {
				err = w.at(k, level, idOf(&st), true, born)
			}
			if err != nil {
				unix.Close(next)
				return -1, err
			}
		}
		fd = next
	}
	return fd, nil
}

// reach proves the way to the directory dir of the scope, and does
// nothing else.
func (t tree) reach(dir string) error {
	fd, err := t.dirAt(dir)
	if err != nil {
		return err
	}
	return unix.Close(fd)
}

// makeLevel makes the directory level of the scope, with the permission bits
// perm, where nothing has the name, under the directory above it as t proves it (ADR-037 W5, "한
// 단계의 기록 규약"). The directory is made at its name, on the handle of
// the proven directory above, by a call that replaces nothing and makes
// it empty (mkdirat); intent has the making on the disk before; then the
// name is opened, without following a link, and outcome is told the
// identity of the directory there and that it was made.
//
// So no directory ever stands in the staging directory: one that did had
// its name there before it had its name in the scope, anybody could put a
// file into it in between, and that file entered the scope with it and
// was published (Codex R9-H1). What enters the scope from the staging
// directory is a file the Worker wrote and holds, and nothing else. A
// file found in the new directory was saved at a path of the scope, as
// any file is.
//
// The intent tells no identity (the directory has none before it is
// made). A stop between the intent and the outcome is concluded by the
// next operation at the level (placer.settle): a directory at the name is
// then not known to be the Worker's, is used as any directory found
// there, and is not removed by the Worker; where it was the Worker's, an
// empty directory stays behind. So it does where the outcome could not
// be written (the run does not take the directory away again: whether
// the record reached the log is not known to it, and a directory the
// journal tells as made and the Worker removed without a record would
// leave the level unproven). A directory somebody made at the name in
// that instant is not replaced (fs.ErrExist: the level is looked at
// again). Where the name holds, right after the making, a directory that
// is not empty or no directory, it is another's, put there in that
// instant, and is judged as any found there (fs.ErrExist); an empty one
// put there in that instant is taken for the one made.
func (t tree) makeLevel(level string, perm uint32, intent func() error, outcome func(id, born string, made bool) error) error {
	parent, err := t.dirAt(path.Dir(level))
	if err != nil {
		return err
	}
	defer unix.Close(parent)
	base := path.Base(level)
	if err := intent(); err != nil {
		return err
	}
	// The seam, between the intent and the making.
	err = t.check("mkdir", level)
	if err == nil {
		if err = unix.Mkdirat(parent, base, perm); err != nil {
			err = pathErr(err)
		}
	}
	id, born := "", ""
	if err == nil {
		id, born, err = t.emptyDirAt(parent, base)
	}
	if oerr := outcome(id, born, err == nil); oerr != nil {
		return oerr
	}
	if errors.Is(err, fs.ErrExist) || errors.Is(err, unix.ENOTEMPTY) || errors.Is(err, errUnsafePath) {
		return fs.ErrExist
	}
	return err
}

// emptyDirAt is the identity of the directory base of dir, and when it was
// made, opened without following a link, when it is empty: fs.ErrExist
// where it is not, or is no directory; errNoBirth where nothing says when.
func (t tree) emptyDirAt(dir int, base string) (id, born string, err error) {
	fd, err := unix.Openat(dir, base, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return "", "", fs.ErrExist
	}
	f := os.NewFile(uintptr(fd), base)
	defer f.Close()
	var st unix.Stat_t
	if err := unix.Fstat(fd, &st); err != nil {
		return "", "", err
	}
	if names, err := f.Readdirnames(1); len(names) > 0 {
		return "", "", fs.ErrExist
	} else if err != nil && !errors.Is(err, io.EOF) {
		return "", "", err
	}
	if born, err = t.born(fd, &st); err != nil {
		return "", "", err
	} else if born == "" {
		return "", "", errNoBirth
	}
	return idOf(&st), born, nil
}

// errStays is what the intent of removeLevel returns for a directory that
// is to stay.
var errStays = errors.New("configsync: the directory stays")

// removeLevel removes the directory level of the scope when it is empty
// and is the one t proves: it says whether it did (ADR-037 W5, "한 단계의
// 기록 규약"). The directory is opened through the proven way and held;
// its identity and that it is empty are read on that handle, and its name
// in the proven directory above is checked to lead to it. intent is given
// its identity before anything is done (errStays: it stays), and has the
// removal on the disk; then the name is checked once more and removed by
// a removal of a directory (unlinkat with AT_REMOVEDIR), which removes
// nothing that has an entry; then outcome is told what came of it.
//
// So nothing of the user's leaves its name: a directory a file was put in
// since it was seen empty is not removed (it stays where it is, with the
// file), and no directory is moved anywhere to be looked at. What is not
// closed: a different empty directory put at the name between the last
// check and the removal, two adjacent calls, is removed; no call removes
// a directory by its handle. Owner decision 29, item 9, accepts that and
// no more: an empty directory put there in that instant may be removed; a
// directory with content is never removed and never moved (the table of
// TestD29AUsersDirectoryWithContentIsNeverRemovedOrMoved).
//
// errUnproven where the name does not lead to the directory held, before
// the removal or after one that failed: it was moved away, or another
// has the name. The Worker did not remove it then, and says so (outcome).
func (t tree) removeLevel(level string, intent func(id, born string) error, outcome func(id, born string, removed bool) error) (bool, error) {
	fd, err := t.dirAt(level)
	if err != nil {
		return false, err
	}
	dir := os.NewFile(uintptr(fd), level)
	defer dir.Close()
	var st unix.Stat_t
	if err := unix.Fstat(fd, &st); err != nil {
		return false, err
	}
	id := idOf(&st)
	born, err := t.born(fd, &st)
	if err != nil {
		return false, err
	}
	if names, err := dir.Readdirnames(1); len(names) > 0 {
		return false, nil
	} else if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}
	parent, err := t.dirAt(path.Dir(level))
	if err != nil {
		return false, err
	}
	defer unix.Close(parent)
	base := path.Base(level)
	named := func() bool {
		var got unix.Stat_t
		return unix.Fstatat(parent, base, &got, unix.AT_SYMLINK_NOFOLLOW) == nil && idOf(&got) == id
	}
	if !named() {
		return false, errUnproven
	}
	if err := intent(id, born); err != nil {
		return false, err
	}
	if named() {
		if err = unix.Unlinkat(parent, base, unix.AT_REMOVEDIR); err == nil {
			return true, outcome(id, born, true)
		}
	}
	if err := outcome(id, born, false); err != nil {
		return false, err
	}
	if !named() {
		return false, errUnproven
	}
	// A file was put in it since, or it cannot be removed: it stays.
	return false, nil
}

// pathErr says what an error of a directory on the way is: a link or a
// file where a directory was is errUnsafePath; missing stays missing.
func pathErr(err error) error {
	switch {
	case errors.Is(err, unix.ELOOP), errors.Is(err, unix.ENOTDIR), errors.Is(err, unix.EMLINK):
		// (FreeBSD says EMLINK for a link that O_NOFOLLOW meets.)
		return errUnsafePath
	}
	return err
}

// renameOS moves from to to, both paths of the scope, as how says.
func (t tree) renameOS(from, to string, how renameHow) error {
	fromDir, err := t.dirAt(path.Dir(from))
	if err != nil {
		return err
	}
	defer unix.Close(fromDir)
	toDir, err := t.dirAt(path.Dir(to))
	if err != nil {
		return err
	}
	defer unix.Close(toDir)
	if err := t.check("rename", to); err != nil {
		return err
	}
	return renameAt(fromDir, path.Base(from), toDir, path.Base(to), how)
}

// removeDir removes the directory name of the scope when it is empty:
// never a file, or a link (ADR-037 A 7).
func (t tree) removeDir(name string) error {
	dir, err := t.dirAt(path.Dir(name))
	if err != nil {
		return err
	}
	defer unix.Close(dir)
	if err := unix.Unlinkat(dir, path.Base(name), unix.AT_REMOVEDIR); err != nil {
		return &os.PathError{Op: "remove", Path: name, Err: err}
	}
	return nil
}

// makeDirs makes the directory dir of the scope and those on its way that
// are not there (of the kept directory: setAside, keepAs). One that is there
// as a link or a file is errUnsafePath. Nobody but the Worker's user may pass
// them: what is kept there may come from a directory of which that is true. So
// the kept directory itself is made so where it is found open to others.
func (t tree) makeDirs(dir string) error {
	if dir == "." || dir == "" {
		return nil
	}
	fd, err := t.dirAt(".")
	if err != nil {
		return err
	}
	for _, name := range strings.Split(dir, "/") {
		err := unix.Mkdirat(fd, name, 0o700)
		if err != nil && !errors.Is(err, unix.EEXIST) {
			unix.Close(fd)
			return pathErr(err)
		}
		next, err := unix.Openat(fd, name, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
		unix.Close(fd)
		if err != nil {
			return pathErr(err)
		}
		fd = next
		var st unix.Stat_t
		if name != asideDir {
			continue
		}
		err = unix.Fstat(fd, &st)
		if err == nil && st.Mode&0o077 != 0 {
			err = unix.Fchmod(fd, uint32(st.Mode)&0o700)
		}
		if err != nil {
			unix.Close(fd)
			return fmt.Errorf("configsync: close %s to others: %w", asideDir, err)
		}
	}
	unix.Close(fd)
	return nil
}

// identity says which file is at name of the scope (its device and inode),
// not following a link: "" and fs.ErrNotExist where nothing is.
func (t tree) identity(name string) (string, error) {
	o, err := t.object(name, false)
	return o.ID, err
}

// entry is which object is at name of the scope, as identity says it, and
// when it was made.
func (t tree) entry(name string) (object, error) { return t.object(name, true) }

// object is entry, or identity where it is not asked when what is at name
// was made.
func (t tree) object(name string, ask bool) (o object, err error) {
	dir, err := t.dirAt(path.Dir(name))
	if err != nil {
		t.sighted(name, sight{}, err)
		return object{}, err
	}
	defer unix.Close(dir)
	var st unix.Stat_t
	if err := unix.Fstatat(dir, path.Base(name), &st, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		if errors.Is(err, unix.ENOENT) {
			err = fs.ErrNotExist
		} else {
			err = pathErr(err)
		}
		t.sighted(name, sight{}, err)
		return object{}, err
	}
	t.sighted(name, sightIn(&st), nil)
	o = objectIn(&st)
	if ask {
		o.Born, err = t.told(bornOf(dir, path.Base(name), &st))
		if err = gone(err); errors.Is(err, fs.ErrNotExist) {
			t.sighted(name, sight{}, err) // Linux asks by the name again
		}
	}
	return o, err
}

// objectIn is the object st tells of, but for when it was made.
func objectIn(st *unix.Stat_t) object {
	return object{ID: idOf(st), plain: st.Mode&unix.S_IFMT == unix.S_IFREG, names: uint64(st.Nlink), perm: fs.FileMode(st.Mode & 0o777)}
}

// sightIn is sightOf of what st tells of.
func sightIn(st *unix.Stat_t) sight {
	switch st.Mode & unix.S_IFMT {
	case unix.S_IFDIR:
		return sight{found: directory}
	case unix.S_IFREG:
		stamp := writtenStamp(fmt.Sprintf("%d:%d", st.Dev, st.Ino), st.Size, unix.TimespecToNsec(st.Mtim))
		stamp.changed = bornText(st.Ctim.Unix())
		return sight{there, stamp}
	}
	return sight{found: unsafe}
}

// gone is err, and fs.ErrNotExist where it is that the name asked had
// nothing any more.
func gone(err error) error {
	if errors.Is(err, unix.ENOENT) {
		return fs.ErrNotExist
	}
	return err
}

// entryOf is which object is at name of the staging directory d, as its
// identity says it, and when it was made.
func (t tree) entryOf(d *staging, name string) (object, error) {
	var st unix.Stat_t
	if err := unix.Fstatat(d.fd, name, &st, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		if errors.Is(err, unix.ENOENT) {
			return object{}, fs.ErrNotExist
		}
		return object{}, err
	}
	born, err := t.told(bornOf(d.fd, name, &st))
	o := objectIn(&st)
	o.Born = born
	return o, gone(err)
}

// self is the identity of the scope's directory itself, from the handle
// the tree holds (device and inode): what a journal is bound to, and what
// a recovery compares before it takes the journal up (ADR-037 A 6).
func (t tree) self() (string, error) { return t.identity(".") }

// born is when the object held open as fd, of which st was read, was made
// (bornOf), "" where the file system does not say.
func (t tree) born(fd int, st *unix.Stat_t) (string, error) { return t.told(bornOf(fd, "", st)) }

// selfBorn is when the scope's directory itself was made, read from the
// handle the tree holds.
func (t tree) selfBorn() (string, error) {
	fd, err := t.dirAt(".")
	if err != nil {
		return "", err
	}
	defer unix.Close(fd)
	var st unix.Stat_t
	if err := unix.Fstat(fd, &st); err != nil {
		return "", err
	}
	return t.born(fd, &st)
}

// objectOf says which file f is: its identity (identityOf), and when it was
// made.
func (t tree) objectOf(f *os.File) (object, error) {
	var st unix.Stat_t
	if err := unix.Fstat(int(f.Fd()), &st); err != nil {
		return object{}, err
	}
	born, err := t.born(int(f.Fd()), &st)
	o := objectIn(&st)
	o.Born = born
	return o, err
}

// openFile opens the file name of the scope to read, not following a
// link at it or on its way.
func (t tree) openFile(name string) (*os.File, error) {
	dir, err := t.dirAt(path.Dir(name))
	if err != nil {
		t.sighted(name, sight{}, err)
		return nil, err
	}
	defer unix.Close(dir)
	fd, err := unix.Openat(dir, path.Base(name), unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_NONBLOCK, 0)
	if err != nil {
		err = pathErr(&os.PathError{Op: "open", Path: name, Err: err})
		t.sighted(name, sight{}, err)
		return nil, err
	}
	return os.NewFile(uintptr(fd), name), nil
}

// identityOf says which file f is, as identity does.
func identityOf(f *os.File) (string, error) {
	var st unix.Stat_t
	if err := unix.Fstat(int(f.Fd()), &st); err != nil {
		return "", err
	}
	return idOf(&st), nil
}

// staging is the staging directory of one application, held by a handle
// opened without following a link (ADR-037 A 7): every file the Worker
// writes, measures, exchanges, keeps or removes there is named relative
// to that handle. A link or another directory put in its place since is
// not followed: the handle stays on the directory the Worker made.
type staging struct {
	fd int
	// id is the identity of the directory.
	id string
}

// errDisturbed: something other than the question to the file system changed
// what the question made, while it was asked.
var errDisturbed = errors.New("configsync: the directory of the question to the file system was changed while it was asked")

// probe asks the file system of the scope whether it does what every
// move of the Worker rests on: exchange two names in one step, and rename
// replacing nothing (ADR-037 A 1, 3); and whether it says when a file was
// made, which tells the Worker's objects from others after a stop (W1).
// It has these answers. nil: all of it. errNoSwap: it does one of the
// moves not; the scope is refused then, and nothing is done in it (owner
// decision 29, item 4). errNoBirth: it does not say when the scope's
// directory, or a file made that instant, was made; the scope is refused
// as well (proposed, waits for the owner). Any other error
// is no answer, and no permission: the look fails, a command refuses, and
// each asks again (Codex R9-H4).
//
// It is asked in a directory of the question's own, made alone under a name
// of this instant (probePrefix), with two files made alone in it and held
// open, each with a content of its own that is random: nobody else has a file
// that holds it.
//
// That directory is in the staging directory, beside whatever that holds, and
// nowhere else. An unlink goes by name, so what somebody puts there in the instant
// between the last look at a file of the question and its removal is lost (Codex
// R17-H5). No code closes that; inside the staging directory it falls under what
// the owner excepted (decision 31, boundary 2). Where no staging directory is there
// one is made for the question, and goes with it: under a journal whose own is gone
// that says no more than none does, since a journal knows its own by identity
// (resume). Where it cannot be used the question is not asked, and nothing is done
// in the scope.
//
// Each check looks at all three names. It says yes only where each was seen
// to hold the file it is to hold, as the question wrote it, or to hold
// nothing; and "it does not" only where they were seen as a rename that was
// not made leaves them, or as one that replaced does: FAT32 on macOS says yes
// to an exchange and replaces the one file by the other. Anything else is no
// answer: somebody else's doing in that directory, or a name that could not
// be looked at (Codex R16-M1).
//
// When it is done the question removes what it made and can still tell to be
// that: a file while the name holds the very object held, with what the
// question wrote into it and nothing else; the directory when it is the one
// made, and empty (rmdir removes no other). Anything else stays where it
// is (owner decision 29, items 1 and 2; Codex R9-H5): a directory with
// that prefix is no part of the scope for any look (ownName).
func (t tree) probe() (err error) {
	if err := t.probeFault(); err != nil {
		return err
	}
	top, err := t.dirAt(".")
	if err != nil {
		return err
	}
	defer unix.Close(top)
	in, err := stagingAt(top)
	if errors.Is(err, fs.ErrNotExist) {
		if err = unix.Mkdirat(top, tmpDir, 0o700); err == nil {
			defer func() { _ = t.removeStaging() }() // only when it is empty
			in, err = stagingAt(top)
		}
	}
	name := probePrefix + strconv.Itoa(os.Getpid()) + "-" + strconv.FormatInt(time.Now().UnixNano(), 10)
	if err == nil {
		defer in.close()
		top = in.fd
		err = unix.Mkdirat(top, name, 0o700)
	}
	if err != nil {
		return &noWorkspace{rootName(t.root) + "/" + tmpDir, err}
	}
	fd, err := unix.Openat(top, name, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return &os.PathError{Op: "open", Path: name, Err: err}
	}
	var st unix.Stat_t
	if err := unix.Fstat(fd, &st); err != nil {
		unix.Close(fd)
		return err
	}
	d := &staging{fd: fd, id: idOf(&st)}
	const a, b, c = "a", "b", "c"
	var files [2]*os.File
	texts := [2]string{rand.Text(), rand.Text()}
	// at says which of the two files name holds: gone where nothing is there.
	// It is one of them only as the object held, by the identity its handle
	// has now, and only with what was written into it. Anything else is an
	// error, and so is a name that cannot be looked at: neither is an answer
	// (Codex R16-M1). (On FAT32 a file has another identity once something is
	// written into it, and the handle has it too.)
	const gone = -1
	at := func(name string) (int, error) {
		if err := t.probeStep("look " + name); err != nil {
			return 0, err
		}
		f, err := d.open(name)
		if errors.Is(err, fs.ErrNotExist) {
			return gone, nil
		} else if err != nil {
			return 0, err
		}
		defer f.Close()
		id, err := identityOf(f)
		if err != nil {
			return 0, err
		}
		r, err := t.readOpen("", f, io.Discard)
		if err != nil {
			return 0, err
		}
		for i, h := range files {
			if h == nil {
				continue
			}
			if held, err := identityOf(h); err != nil {
				return 0, err
			} else if held == id && r.sum == sha256Hex([]byte(texts[i])) {
				return i, nil
			}
		}
		return 0, errDisturbed
	}
	defer func() {
		for _, name := range []string{a, b, c} {
			if i, err := at(name); err == nil && i != gone {
				_ = d.unlink(name)
			}
		}
		for _, f := range files {
			if f != nil {
				f.Close()
			}
		}
		d.close()
		var now unix.Stat_t
		if unix.Fstatat(top, name, &now, unix.AT_SYMLINK_NOFOLLOW) == nil && idOf(&now) == d.id {
			// Only when it is empty.
			_ = unix.Unlinkat(top, name, unix.AT_REMOVEDIR)
		}
	}()
	for i, name := range []string{a, b} {
		text := texts[i]
		texts[i] = "" // what it holds so far
		if files[i], err = d.create(name, 0o600); err != nil {
			return err
		}
		if err := t.probeStep("write"); err != nil {
			return err
		}
		n, err := files[i].WriteString(text)
		texts[i] = text[:n]
		if err != nil {
			return err
		}
	}
	// answer says what a rename left at the names a, b and c, each of them
	// seen: yes where that is made, no where it is one of not (what a rename
	// leaves that was not made, or that replaced); else no answer.
	answer := func(made [3]int, not ...[3]int) error {
		var now [3]int
		for k, name := range []string{a, b, c} {
			var err error
			if now[k], err = at(name); err != nil {
				return fmt.Errorf("configsync: look at the question to the file system: %w", err)
			}
		}
		switch {
		case now == made:
			return nil
		case slices.Contains(not, now):
			return errNoSwap
		}
		return errDisturbed
	}
	// An exchange: each name holds the other file after it.
	err = t.probeStep("exchange")
	if err == nil {
		err = renameAt(d.fd, a, d.fd, b, exchange)
	}
	if err == nil {
		err = t.probeStep("exchanged")
	}
	if err == nil {
		err = answer([3]int{1, 0, gone}, [3]int{0, 1, gone}, [3]int{gone, 0, gone})
	}
	if err != nil {
		return err
	}
	// A rename that replaces nothing: refused over a name that is taken,
	// made to one that is free.
	switch err := renameAt(d.fd, a, d.fd, b, noReplace); {
	case errors.Is(err, fs.ErrExist):
	case err == nil:
		// It is no yes, whatever it did: replaced the file at b, or nothing.
		const never = -2
		return answer([3]int{never, never, never}, [3]int{gone, 1, gone}, [3]int{1, 0, gone})
	default:
		return err
	}
	if err := renameAt(d.fd, a, d.fd, c, noReplace); err != nil {
		return err
	}
	if err := answer([3]int{gone, 0, 1}, [3]int{1, 0, gone}); err != nil {
		return err
	}
	// When things are made: asked of the files made here, of which zero
	// is no time, and of the directory every journal here names.
	for _, f := range files {
		if o, err := t.objectOf(f); err != nil {
			return err
		} else if o.Born == "" || o.Born == bornText(0, 0) {
			return errNoBirth
		}
	}
	if born, err := t.selfBorn(); err != nil {
		return err
	} else if born == "" {
		return errNoBirth
	}
	return t.probeStep("checked")
}

// makeStaging makes the staging directory, replacing nothing: one that is
// there is the Worker's only if its identity is ours (openStaging).
func (t tree) makeStaging() (*staging, error) {
	top, err := t.dirAt(".")
	if err != nil {
		return nil, err
	}
	defer unix.Close(top)
	if err := unix.Mkdirat(top, tmpDir, 0o700); err != nil {
		return nil, &os.PathError{Op: "mkdir", Path: tmpDir, Err: err}
	}
	return stagingAt(top)
}

// openStaging opens the staging directory that is there: nil where none
// is; errUnsafePath where a link or a file is in its place.
func (t tree) openStaging() (*staging, error) {
	top, err := t.dirAt(".")
	if err != nil {
		return nil, err
	}
	defer unix.Close(top)
	d, err := stagingAt(top)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return d, err
}

func stagingAt(top int) (*staging, error) {
	fd, err := unix.Openat(top, tmpDir, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		if errors.Is(err, unix.ENOENT) {
			return nil, fs.ErrNotExist
		}
		return nil, pathErr(err)
	}
	var st unix.Stat_t
	if err := unix.Fstat(fd, &st); err != nil {
		unix.Close(fd)
		return nil, err
	}
	return &staging{fd: fd, id: idOf(&st)}, nil
}

// idOf is the identity of the object st was read of: its device and
// inode. Every identity the Worker reads of a scope's directory and of
// what is in it is made here.
func idOf(st *unix.Stat_t) string {
	id := strconv.FormatUint(uint64(st.Dev), 10) + ":" + strconv.FormatUint(uint64(st.Ino), 10)
	if as, ok := identityAs.Load(id); ok {
		return as.(string)
	}
	return id
}

// identityAs, in tests, has an identity the system gives read as another:
// what a file system does that gives the inode number of an object that
// was removed to the next one made (ext4 does; a test cannot make APFS do
// it). It is empty outside tests.
var identityAs sync.Map

func (d *staging) close() { unix.Close(d.fd) }

// namesOf is how many names the file info tells of has.
func namesOf(info fs.FileInfo) uint64 {
	if st, ok := info.Sys().(*syscall.Stat_t); ok && info.Mode().IsRegular() {
		return uint64(st.Nlink)
	}
	return 1
}

// create makes the file name with the permission bits perm, replacing
// nothing and following no link, to read and write.
func (d *staging) create(name string, perm uint32) (*os.File, error) {
	fd, err := unix.Openat(d.fd, name, unix.O_RDWR|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, perm)
	if err != nil {
		return nil, &os.PathError{Op: "create", Path: name, Err: err}
	}
	return os.NewFile(uintptr(fd), name), nil
}

// open opens the file name to read, following no link.
func (d *staging) open(name string) (*os.File, error) {
	fd, err := unix.Openat(d.fd, name, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_NONBLOCK, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: name, Err: err}
	}
	return os.NewFile(uintptr(fd), name), nil
}

// identity is which object is at name (a file, a link, a directory: not
// followed), and whether it is a plain file; fs.ErrNotExist where none
// is.
func (d *staging) identity(name string) (string, bool, error) {
	var st unix.Stat_t
	if err := unix.Fstatat(d.fd, name, &st, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		if errors.Is(err, unix.ENOENT) {
			return "", false, fs.ErrNotExist
		}
		return "", false, err
	}
	return idOf(&st), st.Mode&unix.S_IFMT == unix.S_IFREG, nil
}

// unlink removes the entry name: a file or a link, never a directory.
func (d *staging) unlink(name string) error {
	if err := unix.Unlinkat(d.fd, name, 0); err != nil {
		return &os.PathError{Op: "remove", Path: name, Err: err}
	}
	return nil
}

// names lists the entries of the directory, in the order of their names:
// what is done with them one after the other (clean) is done in the same
// order in every run and on every system, whatever order the file system
// gives them in.
func (d *staging) names() ([]string, error) {
	fd, err := unix.Openat(d.fd, ".", unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(fd), tmpDir)
	defer f.Close()
	names, err := f.Readdirnames(-1)
	slices.Sort(names)
	return names, err
}

// move moves name of the staging directory to p of the scope, as how says.
func (t tree) move(d *staging, name, p string, how renameHow) error {
	// The seam, right before the move: any failure of it.
	if err := t.check("rename", p); err != nil {
		return err
	}
	dir, err := t.dirAt(path.Dir(p))
	if err != nil {
		return err
	}
	defer unix.Close(dir)
	return renameAt(d.fd, name, dir, path.Base(p), how)
}

// take moves what is at p of the scope to name of the staging directory,
// replacing nothing (fs.ErrExist where the name is taken).
func (t tree) take(d *staging, p, name string) error {
	// The seam, right before the move: any failure of it.
	if err := t.check("rename", p); err != nil {
		return err
	}
	dir, err := t.dirAt(path.Dir(p))
	if err != nil {
		return err
	}
	defer unix.Close(dir)
	return renameAt(dir, path.Base(p), d.fd, name, noReplace)
}

// removeStaging removes the staging directory when it is empty.
func (t tree) removeStaging() error { return t.removeDir(tmpDir) }

// moveToKept moves name of the staging directory to p of the scope,
// replacing nothing (the kept directory: setAside).
func (t tree) moveToKept(d *staging, name, p string) error {
	return t.move(d, name, p, noReplace)
}

// moveIn renames from to to, both names of the staging directory,
// replacing nothing.
func (t tree) moveIn(d *staging, from, to string) error {
	if err := t.check("rename", tmpDir+"/"+from); err != nil {
		return err
	}
	return renameAt(d.fd, from, d.fd, to, noReplace)
}

// flushGroup is how many directories flushDirs holds open at a time. The
// directories of an ending are as many as the revision changed files in
// (two thousand at most, and those above them), and a process may hold
// fewer descriptors than that: held open all at once, the ending of an
// application that made six hundred directories failed where the limit
// was lower, and so did its undoing and the recovery after it, each at
// the same place (Codex R9-M2).
const flushGroup = 128

// flushDirs makes the names in the directories of paths, in every
// directory on the way to them (a directory the Worker made for a file is
// a name in the one above), and in the staging directory, durable: what
// was moved there stays moved after the machine stops. A directory that
// is gone, or is none now, has nothing of the Worker's in it; one that
// cannot be opened for any other reason is an error.
//
// The directories are flushed a group at a time (flushAll: on macOS one
// flush of the drive for a group), and a group is closed before the next
// is opened. All of them are flushed before flushDirs returns, which is
// what its callers wait for before the journal goes; the order among
// them carries nothing.
func (t tree) flushDirs(paths []string) error {
	seen := map[string]bool{}
	var names []string
	for _, p := range append([]string{tmpDir + "/x"}, paths...) {
		for dir := path.Dir(p); !seen[dir]; dir = path.Dir(dir) {
			seen[dir] = true
			names = append(names, dir)
			if dir == "." {
				break
			}
		}
	}
	for len(names) > 0 {
		n := min(flushGroup, len(names))
		if err := t.flushGroupOf(names[:n]); err != nil {
			return err
		}
		names = names[n:]
	}
	return nil
}

// flushGroupOf flushes the directories names, held open together.
func (t tree) flushGroupOf(names []string) error {
	dirs := make([]*os.File, 0, len(names))
	defer func() {
		for _, f := range dirs {
			f.Close()
		}
	}()
	for _, dir := range names {
		fd, err := t.dirAt(dir)
		switch {
		case err == nil:
			dirs = append(dirs, os.NewFile(uintptr(fd), dir))
			// The seam, for tests of the order of the endings.
			if err := t.check("flushdir", dir); err != nil {
				return err
			}
		case errors.Is(err, fs.ErrNotExist), errors.Is(err, errUnsafePath):
		default:
			return fmt.Errorf("configsync: open %s to make its names durable: %w", dir, err)
		}
	}
	if err := t.flushThese(dirs); err != nil {
		return err
	}
	// The seam, after the flush of a group.
	return t.check("flushed", names[0])
}
