package gitexec

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Locate returns dir absolute, as the operating system reads it from the
// working directory: every link on the way to it is followed, so that ".."
// after a link leads where the system goes and not where a cleaning of the
// text would (a working directory reached through a link, and a path that
// starts with ".."). The last element is kept as written: whether the
// directory itself is a link is for the caller to judge, as it did before.
// What is not there yet has no link in it and is kept as written too.
//
// A command runs in a directory of its own (Command): a path handed to
// git, or one git's paths are made from, is made absolute with this first.
// Then whoever runs git and whoever reads the same directory with the
// standard library mean the same directory.
func Locate(dir string) (string, error) {
	if dir == "" {
		return "", errors.New("gitexec: no directory")
	}
	full := dir
	if !filepath.IsAbs(dir) {
		wd, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("gitexec: the working directory: %w", err)
		}
		if filepath.VolumeName(dir) != "" || os.IsPathSeparator(dir[0]) {
			// Relative to a drive, or to the root of the current one
			// (Windows): the standard library knows how those are read.
			if full, err = filepath.Abs(dir); err != nil {
				return "", fmt.Errorf("gitexec: %s: %w", dir, err)
			}
		} else {
			// Not Join, which would clean ".." before the links are read.
			full = wd + string(filepath.Separator) + dir
		}
	}
	parent, name := split(full)
	if name == "" {
		// The root of a volume: there is nothing on the way to it.
		return filepath.Clean(full), nil
	}
	// The links of the part of the way that is there are read; the rest is
	// as written.
	rest := ""
	for p := parent; ; {
		resolved, err := filepath.EvalSymlinks(p)
		if err == nil {
			return filepath.Join(resolved, rest, name), nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("gitexec: %s: %w", dir, err)
		}
		up, element := split(p)
		if element == "" {
			return "", fmt.Errorf("gitexec: %s: %w", dir, err)
		}
		p, rest = up, filepath.Join(element, rest)
	}
}

// split cuts the last element off p without cleaning what is left: the
// parent keeps its text, so that a link in it is still read as one.
func split(p string) (parent, name string) {
	vol := filepath.VolumeName(p)
	for len(p) > len(vol)+1 && os.IsPathSeparator(p[len(p)-1]) {
		p = p[:len(p)-1]
	}
	i := len(p)
	for i > len(vol) && !os.IsPathSeparator(p[i-1]) {
		i--
	}
	parent, name = p[:i], p[i:]
	// The root keeps its separator; anything else loses the one that
	// ended it.
	for len(parent) > len(vol)+1 && os.IsPathSeparator(parent[len(parent)-1]) {
		parent = parent[:len(parent)-1]
	}
	return parent, name
}
