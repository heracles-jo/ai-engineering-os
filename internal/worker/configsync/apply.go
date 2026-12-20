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
	for i := 0; i < len(name); i++ {
		if name[i] != '/' {
			continue
		}
		info, err := t.root.Lstat(name[:i])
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
	info, err := t.root.Lstat(name)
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
	f, err := t.root.Open(name)
	if errors.Is(err, fs.ErrPermission) {
		return unsafe, nil
	}
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, io.LimitReader(f, configspec.MaxFileBytes+1)); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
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
func (t tree) plan(applied, target map[string]string, own bool) (outcome, error) {
	out := outcome{kept: map[string]bool{}}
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
	for _, p := range paths {
		now, err := t.look(p)
		if err != nil {
			return outcome{}, fmt.Errorf("configsync: look at %s: %w", p, err)
		}
		want, was := target[p], applied[p]
		switch {
		case own && now == want:
		case own && now == unsafe:
			// Not a file the Worker reads or replaces.
			out.drift++
			out.kept[p] = true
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
// that changed since stops the application. Each file moved is read back.
//
// A file that does not read back as it was staged is still what this put
// there. Its change is then made to say what is there, so that undoing
// takes it back like any other and it is not taken for the user's.
func (t tree) commit(changes []change) (done int, err error) {
	for i, c := range changes {
		if err := t.check("commit", c.Path); err != nil {
			return i, err
		}
		now, err := t.look(c.Path)
		if err != nil {
			return i, fmt.Errorf("configsync: look at %s: %w", c.Path, err)
		}
		if now != c.Before {
			return i, refuse("apply.changed_meanwhile")
		}
		if c.After == "" {
			if err := t.remove(c.Path); err != nil {
				return i, fmt.Errorf("configsync: remove %s: %w", c.Path, err)
			}
			continue
		}
		if dir := path.Dir(c.Path); dir != "." {
			if err := t.root.MkdirAll(dir, 0o755); err != nil {
				return i, fmt.Errorf("configsync: make the directory of %s: %w", c.Path, err)
			}
		}
		if got, err := t.look(staged(i)); err != nil || got != c.After {
			return i, fmt.Errorf("configsync: what was staged for %s is no longer what was sent", c.Path)
		}
		if err := t.root.Rename(staged(i), c.Path); err != nil {
			return i, fmt.Errorf("configsync: put %s in place: %w", c.Path, err)
		}
		// From here the file is changed: it counts as done whether or
		// not it reads back right.
		if err := t.check("readback", c.Path); err != nil {
			return i + 1, err
		}
		if got, err := t.look(c.Path); err != nil || got != c.After {
			if err == nil && got != unsafe {
				changes[i].After = got
			}
			return i + 1, fmt.Errorf("configsync: %s does not read back as it was written", c.Path)
		}
	}
	return len(changes), nil
}

// remove deletes a file and the directories it leaves empty.
func (t tree) remove(name string) error {
	if err := t.root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	for dir := path.Dir(name); dir != "."; dir = path.Dir(dir) {
		if t.root.Remove(dir) != nil {
			break // not empty, or not ours to remove
		}
	}
	return nil
}

// undo puts back what the changes replaced. A change is undone only where
// the directory still holds what the change put there: a file that is
// something else by now is left alone. old returns the content the
// directory held before, by SHA-256.
func (t tree) undo(changes []change, old func(sha256 string) ([]byte, bool)) error {
	var first error
	note := func(err error) {
		if first == nil {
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
		if c.Before == absent {
			if err := t.remove(c.Path); err != nil {
				note(fmt.Errorf("configsync: take %s back: %w", c.Path, err))
			}
			continue
		}
		data, ok := old(c.Before)
		if !ok {
			note(fmt.Errorf("configsync: the content %s held before is gone", c.Path))
			continue
		}
		if err := t.replace(c.Path, data, c.Before); err != nil {
			note(fmt.Errorf("configsync: put %s back: %w", c.Path, err))
		}
	}
	if err := t.root.RemoveAll(tmpDir); err != nil {
		note(fmt.Errorf("configsync: clear the staging directory: %w", err))
	}
	return first
}

// replace writes content at name through the staging directory, so that
// the file is whole whenever it is seen.
func (t tree) replace(name string, content []byte, sum string) error {
	// A link in the place of the staging directory would lead what
	// follows to another directory of the scope: it is removed, the
	// link and not what it names.
	if info, err := t.root.Lstat(tmpDir); err == nil && !info.IsDir() {
		if err := t.root.Remove(tmpDir); err != nil {
			return err
		}
	}
	if err := t.root.MkdirAll(tmpDir, 0o700); err != nil {
		return err
	}
	tmp := tmpDir + "/undo"
	if err := t.root.Remove(tmp); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := t.write(tmp, content); err != nil {
		return err
	}
	if dir := path.Dir(name); dir != "." {
		if err := t.root.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	if err := t.root.Rename(tmp, name); err != nil {
		return err
	}
	if got, err := t.look(name); err != nil || got != sum {
		return errors.New("it does not read back as it was")
	}
	return nil
}

// contextErr reports whether err is the caller giving up, which is no
// fault of the revision or the directory.
func contextErr(ctx context.Context, err error) bool {
	return ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}
