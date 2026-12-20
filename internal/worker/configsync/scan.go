package configsync

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"sort"
	"strings"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
)

// maxScanned is how many entries of a directory the Worker looks at. A
// revision holds at most configspec.MaxFiles files; a directory with many
// times that is not one the Worker can follow changes in.
const maxScanned = 8 * configspec.MaxFiles

// scan returns what look finds of everything under the directory, by
// path. Directories are walked and a link is not followed: it is listed
// as unsafe, and so is a directory deeper than a path may be. The staging
// directory is the platform's and is left out.
func (t tree) scan() (map[string]string, error) {
	found := map[string]string{}
	var walk func(dir string, depth int) error
	walk = func(dir string, depth int) error {
		entries, err := fs.ReadDir(t.root.FS(), dir)
		if errors.Is(err, fs.ErrPermission) {
			if dir != "." {
				found[dir] = unsafe
			}
			return nil
		}
		if err != nil {
			return fmt.Errorf("configsync: list %s: %w", dir, err)
		}
		for _, e := range entries {
			name := e.Name()
			if dir != "." {
				name = dir + "/" + name
			} else if name == tmpDir {
				continue
			}
			if len(found) >= maxScanned {
				return errors.New("configsync: the directory holds more files than changes can be followed in")
			}
			switch {
			case e.Type()&fs.ModeSymlink != 0:
				found[name] = unsafe
			case e.IsDir():
				if depth >= configspec.MaxDepth {
					found[name] = unsafe
					continue
				}
				if err := walk(name, depth+1); err != nil {
					return err
				}
			default:
				sum, err := t.look(name)
				if err != nil {
					return fmt.Errorf("configsync: look at %s: %w", name, err)
				}
				if sum != absent {
					found[name] = sum
				}
			}
		}
		return nil
	}
	if err := walk(".", 1); err != nil {
		return nil, err
	}
	return found, nil
}

// read returns the content of the file at name and its SHA-256. The
// caller looked at it first: a file is never larger than one of a revision
// may be when it is read here.
func (t tree) read(name string) ([]byte, string, error) {
	f, err := t.root.Open(name)
	if err != nil {
		return nil, "", err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, configspec.MaxFileBytes+1))
	if err != nil {
		return nil, "", err
	}
	sum := sha256.Sum256(data)
	return data, hex.EncodeToString(sum[:]), nil
}

// Why a file of the directory is not sent, where no rule of a revision
// names it.
const (
	// whyHeld: it was here before the Worker kept a record of the
	// directory, and its owner has not added it.
	whyHeld = "held"
	// whyUnsafe: a link, something that cannot be read, a file larger
	// than one of a revision may be.
	whyUnsafe = "file.unsafe"
	// whyMoving: it changed while it was read. The next look reads it
	// again.
	whyMoving = "file.changing"
)

// local is what the directory of the owner's own scope holds that the
// revision it follows does not (ADR-016, decisions 1 to 3).
type local struct {
	// changes are what to publish, by path: the SHA-256 of the content
	// the file has now, "" for a file that is gone.
	changes map[string]string
	// content is the content of the changed files that are there, by
	// path, as it was read once.
	content map[string][]byte
	// unsynced are the files that are not sent, by path, with why.
	unsynced map[string]string
	// drift is how many files of the revision differ in the directory.
	drift int
	// moving says a file changed while it was read: nothing is published
	// at this look.
	moving bool
}

// survey compares the directory with the revision l follows and returns
// what is to be published and what is not sent. It brings what l says of
// conflicts and held files up to what the directory holds now; changed
// reports whether l is another than before.
func (t tree) survey(l *ledger) (lc local, changed bool, err error) {
	found, err := t.scan()
	if err != nil {
		return local{}, false, err
	}
	lc = local{changes: map[string]string{}, content: map[string][]byte{}, unsynced: map[string]string{}}
	// A path the walk did not come by is looked at by itself: "not
	// listed" is not "gone". Under a directory that cannot be read, or
	// that is a link now, a file is unsafe and not a file that was
	// removed.
	for _, known := range []map[string]bool{keys(l.Files), l.Held, keys(l.Conflicts), keys(l.RefusedFiles)} {
		for p := range known {
			if _, listed := found[p]; listed {
				continue
			}
			now, err := t.look(p)
			if err != nil {
				return local{}, false, fmt.Errorf("configsync: look at %s: %w", p, err)
			}
			if now != absent {
				found[p] = now
			}
		}
	}

	// A held file that is gone is no longer held; a conflict is over when
	// the file is what the revision has for it.
	for p := range l.Held {
		if found[p] == absent {
			delete(l.Held, p)
			changed = true
		}
	}
	for p, c := range l.Conflicts {
		now := found[p]
		switch {
		case now == l.Files[p]:
			delete(l.Conflicts, p)
			changed = true
		case now != unsafe && now != c.Mine:
			c.Mine = now
			l.Conflicts[p] = c
			changed = true
		}
	}
	for p, r := range l.RefusedFiles {
		if found[p] != r.SHA256 {
			delete(l.RefusedFiles, p)
			changed = true
		}
	}

	paths := make([]string, 0, len(found)+len(l.Files))
	for p := range found {
		paths = append(paths, p)
	}
	for p := range l.Files {
		if _, there := found[p]; !there {
			paths = append(paths, p)
		}
	}
	sort.Strings(paths)

	// What a revision of these changes would hold, to check the rules
	// about a revision as a whole.
	holds := make(map[string]bool, len(l.Files))
	for p := range l.Files {
		holds[p] = true
	}
	for _, p := range paths {
		now, was := found[p], l.Files[p]
		if now == was {
			continue
		}
		if was != "" {
			lc.drift++
		}
		if _, conflicting := l.Conflicts[p]; conflicting {
			continue
		}
		switch {
		case now == unsafe:
			lc.unsynced[p] = whyUnsafe
			continue
		case now == absent:
			lc.changes[p] = ""
			delete(holds, p)
			continue
		case was == "" && l.Held[p]:
			lc.unsynced[p] = whyHeld
			continue
		}
		// A file that is new or was changed. Its path first: a file of
		// the revision has a path the rules allow, a new one may not.
		// The directory of the manifest is the platform's in a revision.
		if was == "" {
			rule := configspec.CheckPath(p)
			if rule == "" && strings.HasPrefix(p, ".aeos/") {
				rule = "path.reserved"
			}
			if rule != "" {
				lc.unsynced[p] = rule
				continue
			}
		}
		// Read once, and what is read is what is sent. (Tests change the
		// file between the look and the read.)
		if err := t.check("read", p); err != nil {
			return local{}, false, err
		}
		data, sum, err := t.read(p)
		if err != nil || sum != now {
			lc.unsynced[p] = whyMoving
			lc.moving = true
			continue
		}
		if broken := configspec.CheckContent(data); len(broken) > 0 {
			lc.unsynced[p] = broken[0].Rule
			continue
		}
		if r, refused := l.RefusedFiles[p]; refused && r.SHA256 == now {
			lc.unsynced[p] = r.Rule
			continue
		}
		lc.changes[p], lc.content[p] = now, data
		holds[p] = true
	}

	// The rules about a revision as a whole. A new file that would break
	// one is left out; the files of the revision stay.
	names := make([]string, 0, len(holds))
	for p := range holds {
		names = append(names, p)
	}
	sort.Strings(names)
	drop := func(p, why string) {
		if _, added := lc.changes[p]; added && l.Files[p] == "" {
			delete(lc.changes, p)
			delete(lc.content, p)
			delete(holds, p)
			lc.unsynced[p] = why
		}
	}
	for _, p := range configspec.CaseConflicts(append([]string(nil), names...)) {
		drop(p, "path.case_conflict")
	}
	if len(holds) > configspec.MaxFiles {
		over := len(holds) - configspec.MaxFiles
		for i := len(names) - 1; i >= 0 && over > 0; i-- {
			if _, added := lc.changes[names[i]]; added && l.Files[names[i]] == "" {
				drop(names[i], "tree.too_many_files")
				over--
			}
		}
	}

	if l.Drift != lc.drift || l.Pending != len(lc.changes) || l.Unsynced != len(lc.unsynced) || !sameText(l.Why, lc.unsynced) {
		l.Drift, l.Pending, l.Unsynced, l.Why = lc.drift, len(lc.changes), len(lc.unsynced), lc.unsynced
		changed = true
	}
	return lc, changed, nil
}

func sameText(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			return false
		}
	}
	return true
}

// statementOf is the SHA-256 of a set of changes and the commit they are
// made on: what a proposal to the Control Plane is, whatever the time.
func statementOf(base string, changes map[string]string) string {
	paths := make([]string, 0, len(changes))
	for p := range changes {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	sum := sha256.New()
	fmt.Fprintf(sum, "base:%s\n", base)
	for _, p := range paths {
		fmt.Fprintf(sum, "%d:%s %s\n", len(p), p, changes[p])
	}
	return hex.EncodeToString(sum.Sum(nil))
}

func keys[V any](m map[string]V) map[string]bool {
	out := make(map[string]bool, len(m))
	for k := range m {
		out[k] = true
	}
	return out
}
