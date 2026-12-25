//go:build unix

package configsync

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

// handles: the directory of a scope is changed through directory handles
// opened one name at a time without following a link (ADR-037 A 7). A
// directory on the way that was replaced by a link or a file since it was
// looked at stops the operation (errUnsafePath): it does not lead it to
// another directory, inside the scope or out of it.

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
				if err := w.at(k, level, "", false); err != nil {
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
			if err := w.at(k, level, idOf(&st), true); err != nil {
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

// makeLevel makes the directory level of the scope, where nothing has the
// name, under the directory above it as t proves it (ADR-037 W5, "한
// 단계의 기록 규약"). The directory is made in the staging directory first
// and held open there; intent is given its identity, and has the making
// on the disk before the directory gets a name in the scope; then it is
// moved to its name, replacing nothing; then outcome is told whether the
// name has the directory held. So the identity the journal tells is of
// the very directory the Worker made, not of what a name leads to after
// the making (Codex R5-M2 in the eighth review), and a directory somebody
// made at the name in that instant is not replaced: the error is
// fs.ErrExist then, and the Worker's own, which never had the name, is
// removed where it was made.
//
// What is moved is the directory held: where its name in the staging
// directory has another object right before the move (it was exchanged
// there), nothing is moved; that object stays where it is, is kept as
// what is not known when the journal ends, and the level is looked at
// again (fs.ErrExist). And the directory is told as made only where the
// name of the level has the directory held after the move. Where it has
// another, by then, nothing is moved back by name: that one is somebody's
// directory at the level (the user's, put there in that instant, or what
// was exchanged in the staging directory between the look and the move),
// and it is judged as any directory found there (fs.ErrExist).
//
// A stop between the intent and the outcome is concluded by the next
// operation at the level, from what the name holds (placer.settle). A
// stop before the intent leaves an empty directory in the staging
// directory that the journal does not tell of. Where the system has no
// rename that replaces nothing, the directory is moved by a plain rename:
// an empty directory made at the name in that instant is replaced (as the
// Worker's moves of files are there, ADR-037 A 8).
func (t tree) makeLevel(d *staging, name, level string, intent func(id string) error, outcome func(id string, made bool) error) error {
	parent, err := t.dirAt(path.Dir(level))
	if err != nil {
		return err
	}
	defer unix.Close(parent)
	if err := unix.Mkdirat(d.fd, name, 0o755); err != nil {
		return &os.PathError{Op: "mkdir", Path: tmpDir + "/" + name, Err: err}
	}
	fd, err := unix.Openat(d.fd, name, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return pathErr(err)
	}
	defer unix.Close(fd)
	var st unix.Stat_t
	if err := unix.Fstat(fd, &st); err != nil {
		return err
	}
	id, base := idOf(&st), path.Base(level)
	holds := func(dir int, at string) bool {
		var got unix.Stat_t
		return unix.Fstatat(dir, at, &got, unix.AT_SYMLINK_NOFOLLOW) == nil && idOf(&got) == id
	}
	// unmake removes the Worker's own directory where it was made, when
	// its name there still has it: it never had a name in the scope.
	unmake := func() {
		if holds(d.fd, name) {
			_ = d.rmdir(name)
		}
	}
	if err := intent(id); err != nil {
		unmake()
		return err
	}
	// The seam, between the intent and the name.
	err = t.check("mkdir", level)
	switch {
	case err != nil:
		unmake()
	case !holds(d.fd, name):
		err = fs.ErrExist
	default:
		err = renameAt(d.fd, name, parent, base, noReplace)
		if errors.Is(err, errNoSwap) {
			err = renameAt(d.fd, name, parent, base, plain)
		}
		switch {
		case err != nil:
			unmake()
		case !holds(parent, base):
			err = fs.ErrExist
		}
	}
	if oerr := outcome(id, err == nil); oerr != nil {
		return oerr
	}
	if errors.Is(err, fs.ErrExist) || errors.Is(err, unix.ENOTEMPTY) || errors.Is(err, errUnsafePath) {
		return fs.ErrExist
	}
	return err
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
// a directory by its handle. That is asked of the owner, with Q-B
// (ADR-037 "열린 질문"); it is not an accepted limit.
//
// errUnproven where the name does not lead to the directory held, before
// the removal or after one that failed: it was moved away, or another
// has the name. The Worker did not remove it then, and says so (outcome).
func (t tree) removeLevel(level string, intent func(id string) error, outcome func(id string, removed bool) error) (bool, error) {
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
	if err := intent(id); err != nil {
		return false, err
	}
	if named() {
		if err = unix.Unlinkat(parent, base, unix.AT_REMOVEDIR); err == nil {
			return true, outcome(id, true)
		}
	}
	if err := outcome(id, false); err != nil {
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
	if how != plain {
		if err := t.check("rename", to); err != nil {
			return err
		}
	}
	return renameAt(fromDir, path.Base(from), toDir, path.Base(to), how)
}

// makeDirAlone makes the directory name of the scope, whose directory is
// there: fs.ErrExist where anything has the name.
func (t tree) makeDirAlone(name string) error {
	dir, err := t.dirAt(path.Dir(name))
	if err != nil {
		return err
	}
	defer unix.Close(dir)
	if err := unix.Mkdirat(dir, path.Base(name), 0o755); err != nil {
		return &os.PathError{Op: "mkdir", Path: name, Err: err}
	}
	return nil
}

// link makes to a hard link to the file from, both paths of the scope; it
// replaces nothing. The fault seam is asked first with at, the path the
// link is for.
func (t tree) link(from, to, at string) error {
	if err := t.check("link", at); err != nil {
		return err
	}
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
	err = unix.Linkat(fromDir, path.Base(from), toDir, path.Base(to), 0)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, unix.ENOTSUP), errors.Is(err, unix.EOPNOTSUPP), errors.Is(err, unix.ENOSYS):
		return &os.LinkError{Op: "link", Old: from, New: to, Err: errors.ErrUnsupported}
	}
	return &os.LinkError{Op: "link", Old: from, New: to, Err: err}
}

// removeFile removes the file name of the scope: never a directory.
func (t tree) removeFile(name string) error {
	dir, err := t.dirAt(path.Dir(name))
	if err != nil {
		return err
	}
	defer unix.Close(dir)
	if err := unix.Unlinkat(dir, path.Base(name), 0); err != nil {
		return &os.PathError{Op: "remove", Path: name, Err: err}
	}
	return nil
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
// are not there. One that is there as a link or a file is errUnsafePath.
func (t tree) makeDirs(dir string) error {
	_, err := t.madeDirs(dir)
	return err
}

// madeDirs is makeDirs, and says whether it made dir itself (the last
// directory of the way).
func (t tree) madeDirs(dir string) (made bool, err error) {
	if dir == "." || dir == "" {
		return false, nil
	}
	fd, err := t.dirAt(".")
	if err != nil {
		return false, err
	}
	for _, name := range strings.Split(dir, "/") {
		err := unix.Mkdirat(fd, name, 0o755)
		if err != nil && !errors.Is(err, unix.EEXIST) {
			unix.Close(fd)
			return false, pathErr(err)
		}
		made = err == nil
		next, err := unix.Openat(fd, name, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
		unix.Close(fd)
		if err != nil {
			return false, pathErr(err)
		}
		fd = next
	}
	unix.Close(fd)
	return made, nil
}

// identity says which file is at name of the scope (its device and inode),
// not following a link: "" and fs.ErrNotExist where nothing is.
func (t tree) identity(name string) (string, error) {
	dir, err := t.dirAt(path.Dir(name))
	if err != nil {
		return "", err
	}
	defer unix.Close(dir)
	var st unix.Stat_t
	if err := unix.Fstatat(dir, path.Base(name), &st, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		if errors.Is(err, unix.ENOENT) {
			return "", fs.ErrNotExist
		}
		return "", pathErr(err)
	}
	return strconv.FormatUint(uint64(st.Dev), 10) + ":" + strconv.FormatUint(uint64(st.Ino), 10), nil
}

// self is the identity of the scope's directory itself, from the handle
// the tree holds (device and inode): what a journal is bound to, and what
// a recovery compares before it takes the journal up (ADR-037 A 6).
func (t tree) self() (string, error) { return t.identity(".") }

// openFile opens the file name of the scope to read, not following a
// link at it or on its way.
func (t tree) openFile(name string) (*os.File, error) {
	dir, err := t.dirAt(path.Dir(name))
	if err != nil {
		return nil, err
	}
	defer unix.Close(dir)
	fd, err := unix.Openat(dir, path.Base(name), unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_NONBLOCK, 0)
	if err != nil {
		return nil, pathErr(&os.PathError{Op: "open", Path: name, Err: err})
	}
	return os.NewFile(uintptr(fd), name), nil
}

// identityOf says which file f is, as identity does.
func identityOf(f *os.File) (string, error) {
	var st unix.Stat_t
	if err := unix.Fstat(int(f.Fd()), &st); err != nil {
		return "", err
	}
	return strconv.FormatUint(uint64(st.Dev), 10) + ":" + strconv.FormatUint(uint64(st.Ino), 10), nil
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

func idOf(st *unix.Stat_t) string {
	return strconv.FormatUint(uint64(st.Dev), 10) + ":" + strconv.FormatUint(uint64(st.Ino), 10)
}

func (d *staging) close() { unix.Close(d.fd) }

// create makes the file name, replacing nothing and following no link,
// to read and write.
func (d *staging) create(name string) (*os.File, error) {
	fd, err := unix.Openat(d.fd, name, unix.O_RDWR|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0o644)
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

// rmdir removes the entry name when it is an empty directory.
func (d *staging) rmdir(name string) error {
	if err := unix.Unlinkat(d.fd, name, unix.AT_REMOVEDIR); err != nil {
		return &os.PathError{Op: "remove", Path: name, Err: err}
	}
	return nil
}

// link makes to another name of the object at from, replacing nothing.
func (d *staging) link(from, to string) error {
	err := unix.Linkat(d.fd, from, d.fd, to, 0)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, unix.ENOTSUP), errors.Is(err, unix.EOPNOTSUPP), errors.Is(err, unix.ENOSYS), errors.Is(err, unix.EXDEV):
		return &os.LinkError{Op: "link", Old: from, New: to, Err: errors.ErrUnsupported}
	}
	return &os.LinkError{Op: "link", Old: from, New: to, Err: err}
}

// names lists the entries of the directory, in the order of their names:
// what is done with them one after the other (clean) is done in the same
// order in every run and on every system, whatever order the file system
// gives them in. (The names of directories on their way in or out hold
// the time: in the file system's order, two recoveries of the same stop
// went through the same entries in different orders.)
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

// move moves name of the staging directory to p of the scope (out
// false: in), or p to name (out true), as how says.
func (t tree) move(d *staging, name, p string, how renameHow, out bool) error {
	if how != plain {
		// The seam, right before a move that exchanges or must replace
		// nothing: errNoSwap for a system that has none, or any failure
		// of the move.
		if err := t.check("rename", p); err != nil {
			return err
		}
	}
	dir, err := t.dirAt(path.Dir(p))
	if err != nil {
		return err
	}
	defer unix.Close(dir)
	if out {
		return renameAt(dir, path.Base(p), d.fd, name, how)
	}
	return renameAt(d.fd, name, dir, path.Base(p), how)
}

// linkIn makes p of the scope a link to the file name of the staging
// directory, replacing nothing.
func (t tree) linkIn(d *staging, name, p string) error {
	if err := t.check("link", p); err != nil {
		return err
	}
	dir, err := t.dirAt(path.Dir(p))
	if err != nil {
		return err
	}
	defer unix.Close(dir)
	err = unix.Linkat(d.fd, name, dir, path.Base(p), 0)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, unix.ENOTSUP), errors.Is(err, unix.EOPNOTSUPP), errors.Is(err, unix.ENOSYS), errors.Is(err, unix.EXDEV):
		return &os.LinkError{Op: "link", Old: name, New: p, Err: errors.ErrUnsupported}
	}
	return &os.LinkError{Op: "link", Old: name, New: p, Err: pathErr(err)}
}

// linkOut makes name of the staging directory a link to the file p of
// the scope, replacing nothing.
func (t tree) linkOut(d *staging, p, name string) error {
	if err := t.check("link", p); err != nil {
		return err
	}
	dir, err := t.dirAt(path.Dir(p))
	if err != nil {
		return err
	}
	defer unix.Close(dir)
	err = unix.Linkat(dir, path.Base(p), d.fd, name, 0)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, unix.ENOTSUP), errors.Is(err, unix.EOPNOTSUPP), errors.Is(err, unix.ENOSYS), errors.Is(err, unix.EXDEV):
		return &os.LinkError{Op: "link", Old: p, New: name, Err: errors.ErrUnsupported}
	}
	return &os.LinkError{Op: "link", Old: p, New: name, Err: pathErr(err)}
}

// removeStaging removes the staging directory when it is empty.
func (t tree) removeStaging() error { return t.removeDir(tmpDir) }

// moveToKept moves name of the staging directory to p of the scope,
// replacing nothing (the kept directory: setAside).
func (t tree) moveToKept(d *staging, name, p string) error {
	return t.move(d, name, p, noReplace, false)
}

// moveIn renames from to to, both names of the staging directory,
// replacing nothing. Where no rename says so, by a hard link and the
// removal of from.
func (t tree) moveIn(d *staging, from, to string) error {
	err := t.check("rename", tmpDir+"/"+from)
	if err == nil {
		err = renameAt(d.fd, from, d.fd, to, noReplace)
	}
	if errors.Is(err, errNoSwap) {
		if err := t.check("link", tmpDir+"/"+from); err != nil {
			return err
		}
		if err := d.link(from, to); err != nil {
			return err
		}
		return d.unlink(from)
	}
	return err
}

// createFile makes the file p of the scope, replacing nothing and
// following no link, to write and to read back.
func (t tree) createFile(p string) (*os.File, error) {
	dir, err := t.dirAt(path.Dir(p))
	if err != nil {
		return nil, err
	}
	defer unix.Close(dir)
	fd, err := unix.Openat(dir, path.Base(p), unix.O_RDWR|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0o644)
	if err != nil {
		return nil, pathErr(&os.PathError{Op: "create", Path: p, Err: err})
	}
	return os.NewFile(uintptr(fd), p), nil
}

// flushDirs makes the names in the directories of paths, in every
// directory on the way to them (a directory the Worker made for a file is
// a name in the one above), and in the staging directory, durable: what
// was moved there stays moved after the machine stops. A directory that
// is gone, or is none now, has nothing of the Worker's in it; one that
// cannot be opened for any other reason is an error.
func (t tree) flushDirs(paths []string) error {
	seen := map[string]bool{}
	var dirs []*os.File
	defer func() {
		for _, f := range dirs {
			f.Close()
		}
	}()
	for _, p := range append([]string{tmpDir + "/x"}, paths...) {
		for dir := path.Dir(p); ; dir = path.Dir(dir) {
			if seen[dir] {
				break
			}
			seen[dir] = true
			fd, err := t.dirAt(dir)
			if err == nil {
				// The seam, for tests of the order of the endings.
				if cerr := t.check("flushdir", dir); cerr != nil {
					unix.Close(fd)
					return cerr
				}
			}
			switch {
			case err == nil:
				dirs = append(dirs, os.NewFile(uintptr(fd), dir))
			case errors.Is(err, fs.ErrNotExist), errors.Is(err, errUnsafePath):
			default:
				return fmt.Errorf("configsync: open %s to make its names durable: %w", dir, err)
			}
			if dir == "." {
				break
			}
		}
	}
	return t.flushAll(dirs)
}
