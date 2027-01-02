//go:build !unix

package configsync

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"strings"
)

// Where the system gives the Worker no directory handles (Windows), the
// scope is changed through its os.Root, as before: a directory on the way
// that becomes a link inside the scope between the look and the change is
// followed, and nothing is exchanged (errNoSwap). The Worker moves a file
// in no other way, so every scope is refused here before anything is done
// in it (probe; owner decision 29, item 4): what follows is what the
// package needs to build, and nothing of it moves a file.

// noWait, list and openRoot: see dirfd_unix.go. To open a name waits for nobody here.
const noWait = 0

func (t tree) list(dir string) ([]fs.DirEntry, error) { return fs.ReadDir(t.root.FS(), dir) }

func openRoot(dir string) (*os.Root, error) { return os.OpenRoot(dir) }

// pathErr leaves the error as it is: the os.Root follows a link inside
// the scope, so no error here says that a directory on the way is one.
func pathErr(err error) error { return err }

func (t tree) renameOS(string, string, renameHow) error { return errNoSwap }

// probe: this system has no exchange (errNoSwap).
func (t tree) probe() error {
	if err := t.probeFault(); err != nil {
		return err
	}
	return errNoSwap
}

func (t tree) removeDir(name string) error {
	info, err := t.lstat(name)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return &os.PathError{Op: "remove", Path: name, Err: errUnsafePath}
	}
	return t.root.Remove(name)
}

// reach proves the way to the directory dir of the scope (through): by
// name here, level by level, right before the operation it is for. The
// system gives no handle to do the operation by, so a directory changed
// between this proof and the operation is not seen (ADR-037 W6).
func (t tree) reach(dir string) error {
	if dir == "." || dir == "" {
		return nil
	}
	w := t.proves(dir)
	level := ""
	for k, name := range strings.Split(dir, "/") {
		level = path.Join(level, name)
		id, err := t.dirID(level)
		switch {
		case w == nil:
			if err != nil {
				return err
			}
		case errors.Is(err, fs.ErrNotExist):
			if err := w.at(k, level, "", false, ""); err != nil {
				return err
			}
			return fs.ErrNotExist
		case errors.Is(err, errUnsafePath):
			return errUnproven
		case err != nil:
			return err
		default:
			if err := w.at(k, level, id, true, ""); err != nil {
				return err
			}
		}
	}
	return nil
}

// proven proves the way to the path p, where t has one to prove.
func (t tree) proven(p string) error {
	if t.way == nil {
		return nil
	}
	return t.reach(path.Dir(p))
}

// makeLevel makes the directory level of the scope where nothing has the
// name: intent before (with no identity: the directory is made at its
// name here, and has none before), outcome after, with the identity read
// by name after the making (W6).
func (t tree) makeLevel(level string, perm uint32, intent func() error, outcome func(id, born string, made bool) error) error {
	if err := t.reach(path.Dir(level)); err != nil {
		return err
	}
	if err := intent(); err != nil {
		return err
	}
	err := t.check("mkdir", level)
	if err == nil {
		err = t.root.Mkdir(level, fs.FileMode(perm))
	}
	id := ""
	if err == nil {
		// What has the name is another's when it cannot be read as a
		// directory: judged as any found there.
		if id, err = t.dirID(level); err != nil {
			err = fs.ErrExist
		}
	}
	if oerr := outcome(id, "", err == nil); oerr != nil {
		return oerr
	}
	return err
}

// errStays is what the intent of removeLevel returns for a directory that
// is to stay.
var errStays = errors.New("configsync: the directory stays")

// removeLevel removes the directory level of the scope when it is empty
// and the one t proves, and says whether it did: by name here, after the
// proof and intent, the name read once more right before (W6). outcome is
// told what came of it; errUnproven where the name does not lead to the
// directory that was looked at.
func (t tree) removeLevel(level string, intent func(id, born string) error, outcome func(id, born string, removed bool) error) (bool, error) {
	if err := t.reach(level); err != nil {
		return false, err
	}
	id, err := t.dirID(level)
	if err != nil {
		return false, err
	}
	if entries, err := t.list(level); err != nil || len(entries) > 0 {
		return false, err
	}
	named := func() bool {
		now, err := t.dirID(level)
		return err == nil && now == id
	}
	if err := intent(id, ""); err != nil {
		return false, err
	}
	if named() {
		if err = t.root.Remove(level); err == nil {
			return true, outcome(id, "", true)
		}
	}
	if err := outcome(id, "", false); err != nil {
		return false, err
	}
	if !named() {
		return false, errUnproven
	}
	return false, nil
}

func (t tree) makeDirs(dir string) error {
	if dir == "." || dir == "" {
		return nil
	}
	return t.root.MkdirAll(dir, 0o700)
}

func (t tree) identity(name string) (string, error) {
	if err := t.proven(name); err != nil {
		return "", err
	}
	info, err := t.lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return "", fs.ErrNotExist
	}
	if err != nil {
		return "", err
	}
	return path.Base(name) + ":" + info.ModTime().String() + ":" + info.Mode().String(), nil
}

func (t tree) openFile(name string) (*os.File, error) {
	if err := t.proven(name); err != nil {
		return nil, err
	}
	return t.open(name)
}

// entry is which object is at name of the scope, as identity says it.
func (t tree) entry(name string) (object, error) {
	id, err := t.identity(name)
	if err != nil {
		return object{ID: id}, err
	}
	info, err := t.lstat(name)
	return object{ID: id, plain: err == nil && info.Mode().IsRegular()}, err
}

// object is entry: when it was made is asked by nobody here.
func (t tree) object(name string, _ bool) (object, error) { return t.entry(name) }

// entryOf is entry of a name of the staging directory d.
func (t tree) entryOf(d *staging, name string) (object, error) {
	id, plain, err := d.identity(name)
	return object{ID: id, plain: plain}, err
}

// selfBorn: no birth time is read on this system.
func (t tree) selfBorn() (string, error) { return "", nil }

// objectOf says which file f is, as identityOf does.
func (t tree) objectOf(f *os.File) (object, error) {
	id, err := identityOf(f)
	return object{ID: id}, err
}

// self is the identity of the scope's directory itself (dirIdentity: on
// Windows the volume serial number and the file index), "" where the
// system gives none: a journal then is not bound to a directory. It is
// read through the root the Worker holds (Open(".")), never by the root's
// name, which can lead to another directory by now.
func (t tree) self() (string, error) {
	f, err := t.root.Open(".")
	if err != nil {
		return "", err
	}
	defer f.Close()
	return dirIdentity(f)
}

func identityOf(f *os.File) (string, error) {
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	return info.Name() + ":" + info.ModTime().String() + ":" + info.Mode().String(), nil
}

// staging, where the system gives no directory handles, is the staging
// directory opened as an os.Root: a link put in its place inside the
// scope is followed (the limit accepted for these systems).
type staging struct {
	r  *os.Root
	id string
}

func (t tree) makeStaging() (*staging, error) {
	if err := t.root.Mkdir(tmpDir, 0o700); err != nil {
		return nil, err
	}
	return t.openStaging()
}

func (t tree) openStaging() (*staging, error) {
	info, err := t.root.Lstat(tmpDir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errUnsafePath
	}
	r, err := t.root.OpenRoot(tmpDir)
	if err != nil {
		return nil, err
	}
	return &staging{r: r, id: tmpDir + ":" + info.ModTime().String()}, nil
}

func (d *staging) close() { d.r.Close() }

func (d *staging) create(name string, perm uint32) (*os.File, error) {
	return d.r.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_EXCL, fs.FileMode(perm))
}

func (d *staging) open(name string) (*os.File, error) { return d.r.Open(name) }

func (d *staging) identity(name string) (string, bool, error) {
	info, err := d.r.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return "", false, fs.ErrNotExist
	}
	if err != nil {
		return "", false, err
	}
	return name + ":" + info.ModTime().String() + ":" + info.Mode().String(), info.Mode().IsRegular(), nil
}

func (d *staging) unlink(name string) error {
	info, err := d.r.Lstat(name)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return &os.PathError{Op: "remove", Path: name, Err: errUnsafePath}
	}
	return d.r.Remove(name)
}

func (d *staging) names() ([]string, error) {
	entries, err := fs.ReadDir(d.r.FS(), ".")
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out, nil
}

func (t tree) move(*staging, string, string, renameHow) error { return errNoSwap }

func (t tree) take(*staging, string, string) error { return errNoSwap }

func (t tree) removeStaging() error { return t.removeDir(tmpDir) }

func (t tree) moveToKept(d *staging, name, p string) error {
	return t.move(d, name, p, noReplace)
}

func (t tree) moveIn(*staging, string, string) error { return errNoSwap }

// namesOf is not asked here.
func namesOf(fs.FileInfo) uint64 { return 1 }

// flushDirs: the names of a directory are not synced by themselves here.
func (t tree) flushDirs([]string) error { return nil }

// flushAll makes what was written to files durable, one by one.
func (t tree) flushAll(files []*os.File) error { return syncEach(files, 1) }

// dirID is the identity of the directory at name of the scope where the
// system gives one that stays while the directory exists (Windows: its
// volume and file index), else "": fs.ErrNotExist where nothing is, and
// errUnsafePath where something that is no directory is (ownDirs).
func (t tree) dirID(name string) (string, error) {
	info, err := t.lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return "", fs.ErrNotExist
	}
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errUnsafePath
	}
	// Read from a handle opened through the root, as self is; the handle
	// must be on the directory looked at (not a link put there since).
	f, err := t.root.Open(name)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if now, err := f.Stat(); err != nil || !os.SameFile(info, now) {
		return "", errUnsafePath
	}
	return dirIdentity(f)
}
