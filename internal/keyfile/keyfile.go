// Package keyfile reads and writes files that hold a private key: files
// only their owner can read, in a directory only the owner can write to.
// It is ssh's rule for ~/.ssh. A key file that others can read may have
// been copied, and one in a directory others can write to can be replaced,
// so both are refused instead of used.
//
// The check is on permission bits. It does not look at who owns the file.
package keyfile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ErrExists is returned by Create when the file is already there.
var ErrExists = errors.New("keyfile: the file already exists")

// CheckDir refuses a directory that group or others can write to.
func CheckDir(dir string) error {
	info, err := os.Stat(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("keyfile: the directory %s does not exist", dir)
		}
		return fmt.Errorf("keyfile: read directory: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("keyfile: %s is not a directory", dir)
	}
	if info.Mode().Perm()&0o022 != 0 {
		return fmt.Errorf("keyfile: the directory %s is writable by others (mode %04o)", dir, info.Mode().Perm())
	}
	return nil
}

// MakeDir creates dir, and its parents, for the owner only, and checks it.
// A directory that exists keeps its mode and must pass CheckDir.
func MakeDir(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("keyfile: create directory: %w", err)
	}
	return CheckDir(dir)
}

// Read returns the content of the key file at path. It refuses a file that
// is not a regular file (a symbolic link too), a file anyone but its owner
// can read or write, and a file in a directory others can write to. A file
// that is not there is os.ErrNotExist.
func Read(path string) ([]byte, error) {
	if err := CheckDir(filepath.Dir(path)); err != nil {
		return nil, err
	}
	name := filepath.Base(path)
	info, err := os.Lstat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("keyfile: %s: %w", name, os.ErrNotExist)
		}
		return nil, fmt.Errorf("keyfile: read %s: %w", name, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("keyfile: %s must be a regular file", name)
	}
	if info.Mode().Perm()&0o077 != 0 {
		return nil, fmt.Errorf("keyfile: %s is readable by others (mode %04o); it must be 0600", name, info.Mode().Perm())
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("keyfile: read %s: %w", name, err)
	}
	return raw, nil
}

// Create writes content to a new file at path, readable by its owner only.
// The file appears complete or not at all. If path exists, also when two
// calls run at once, it is left alone and the error is ErrExists.
func Create(path string, content []byte) error { return write(path, content, false) }

// Replace is Create for a file that may exist: it takes the place of the
// file at path in one step.
func Replace(path string, content []byte) error { return write(path, content, true) }

func write(path string, content []byte, replace bool) error {
	dir, name := filepath.Dir(path), filepath.Base(path)
	if err := CheckDir(dir); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+name+".*")
	if err != nil {
		return fmt.Errorf("keyfile: write %s: %w", name, err)
	}
	defer os.Remove(tmp.Name()) // a no-op once it is renamed
	// CreateTemp makes the file 0600; say so, whatever the umask.
	err = tmp.Chmod(0o600)
	if err == nil {
		_, err = tmp.Write(content)
	}
	if err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("keyfile: write %s: %w", name, err)
	}
	if replace {
		if err := os.Rename(tmp.Name(), path); err != nil {
			return fmt.Errorf("keyfile: write %s: %w", name, err)
		}
		return nil
	}
	// A link fails if the name exists, where a rename would replace it.
	if err := os.Link(tmp.Name(), path); errors.Is(err, os.ErrExist) {
		return ErrExists
	} else if err != nil {
		return fmt.Errorf("keyfile: write %s: %w", name, err)
	}
	return nil
}
