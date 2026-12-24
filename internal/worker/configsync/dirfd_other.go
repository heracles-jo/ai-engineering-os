//go:build !unix

package configsync

import (
	"errors"
	"io/fs"
	"os"
	"path"
)

// Where the system gives the Worker no directory handles (Windows), the
// scope is changed through its os.Root, as before: a directory on the way
// that becomes a link inside the scope between the look and the change is
// followed, and nothing is exchanged (errNoSwap): the limit owner
// decision 27 accepted for the systems without an exchange (ADR-037 A 5).

func (t tree) renameOS(from, to string, how renameHow) error {
	if how != plain {
		return errNoSwap
	}
	return t.root.Rename(from, to)
}

func (t tree) link(from, to, at string) error {
	if err := t.check("link", at); err != nil {
		return err
	}
	return t.root.Link(from, to)
}

func (t tree) removeFile(name string) error {
	info, err := t.root.Lstat(name)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return &os.PathError{Op: "remove", Path: name, Err: errUnsafePath}
	}
	return t.root.Remove(name)
}

func (t tree) removeDir(name string) error {
	info, err := t.root.Lstat(name)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return &os.PathError{Op: "remove", Path: name, Err: errUnsafePath}
	}
	return t.root.Remove(name)
}

func (t tree) makeDirs(dir string) error {
	if dir == "." || dir == "" {
		return nil
	}
	return t.root.MkdirAll(dir, 0o755)
}

func (t tree) identity(name string) (string, error) {
	info, err := t.root.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return "", fs.ErrNotExist
	}
	if err != nil {
		return "", err
	}
	return path.Base(name) + ":" + info.ModTime().String() + ":" + info.Mode().String(), nil
}

func (t tree) openFile(name string) (*os.File, error) { return t.root.Open(name) }

func identityOf(f *os.File) (string, error) {
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	return info.Name() + ":" + info.ModTime().String() + ":" + info.Mode().String(), nil
}
