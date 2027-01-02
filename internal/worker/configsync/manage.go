package configsync

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/gitexec"
	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
)

// What a person does with the owner's own scope on this PC (ADR-016,
// decisions 2 and 7): add the files that were held, and say which side of
// a conflict stays. None of it asks anything of the Control Plane; the
// Worker publishes what follows from it at its next look.

// ErrOtherDirectory says the personal directory is not the one the
// Worker's record is of: the Worker has not looked at it yet.
var ErrOtherDirectory = errors.New("configsync: the personal directory is not the one the Worker last looked at; run the Worker so that it looks at it, then try again")

// ErrNoOwnScope says no record of the owner's own scope is kept here.
var ErrNoOwnScope = errors.New("configsync: this Worker has not followed its owner's own scope yet (run it with --sync-dir first)")

// ErrNoSharedScope says no record of the shared scope is kept here.
var ErrNoSharedScope = errors.New("configsync: this Worker follows no shared scope: nothing waits there")

// The scopes as a command names them: the directories of the scopes under
// the directory configuration is applied to.
const (
	ScopePersonal = "personal"
	ScopeShared   = "shared"
)

// lockWait is how long a command waits for a Worker that is looking.
const lockWait = 20 * time.Second

// desk is the owner's own scope as a command works with it: its record,
// its directory and its repository, with the lock held.
type desk struct {
	dir    string // of the record
	l      ledger
	t      tree
	r      repo
	closer func()
}

func (d *desk) close() { d.closer() }

// errOtherReading says a relative state directory is read as one directory
// one way and as another the other way.
var errOtherReading = errors.New("configsync: the state directory is read differently from this working directory than its text says (a link is on the way); give it as an absolute path")

// errNoStateDir says the system reads nothing at a relative state
// directory as written. The commands answer it as they do a directory
// with no record: they do not fold the text and look there.
var errNoStateDir = errors.New("configsync: nothing is at the state directory")

// absStateDir returns the state directory for the commands as New keeps
// it: absolute, since git is run from elsewhere and a path relative to
// where the command was run would point nowhere there. An absolute
// directory is returned as given. A relative one is made absolute with
// filepath.Abs, which folds ".." in the text on the logical working
// directory, and that is used only when it names the same directory as
// the two other ways the text is read: by the system as written, and by
// the system once the text is cleaned (filepath.Join cleans it: that is
// how the Worker's enrollment is read from the same argument). From a
// working directory reached through a link, or with a link on the way,
// "../state", "alias/../state" and "../link2/../state" each make some two
// of the three differ: then the command refuses rather than read, lock or
// change any of them. A path the system reads nothing at ("../state" from
// a linked directory with nothing at the link's real parent, "missing/../
// state") is errNoStateDir: joining the text would fold it and name a
// directory the path as written does not reach. Any other failure to read
// the path as written is told as it is; a failure to read it the other
// ways is told as that (unreadable), apart from a directory that differs.
// Every answer but the absolute path is final: no caller goes on with a
// directory that was not compared.
func absStateDir(dir string) (string, error) {
	if filepath.IsAbs(dir) {
		return dir, nil
	}
	given, err := os.Stat(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return "", errNoStateDir
	}
	if err != nil {
		return "", fmt.Errorf("configsync: the state directory: %w", err)
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("configsync: the state directory: %w", err)
	}
	folded, err := os.Stat(abs)
	if err != nil {
		return "", unreadable("as its text folds", err)
	}
	if !os.SameFile(given, folded) {
		return "", errOtherReading
	}
	cleaned, err := os.Stat(filepath.Clean(dir))
	if err != nil {
		return "", unreadable("as its text is cleaned", err)
	}
	if !os.SameFile(given, cleaned) {
		return "", errOtherReading
	}
	return abs, nil
}

// unreadable says the state directory could not be read the given way,
// with what the system said and not the path it said it of: the path is
// the folded or cleaned form of the person's own text, and the refusal
// names the way instead.
func unreadable(how string, err error) error {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		err = pe.Err
	}
	return fmt.Errorf("configsync: the state directory could not be read %s: %w", how, err)
}

// openDesk takes the lock and opens the owner's own scope.
func openDesk(ctx context.Context, stateDir string) (*desk, error) {
	root, unlock, err := lockState(ctx, stateDir)
	if err != nil {
		return nil, err
	}
	d, err := openLocked(ctx, root, "user")
	if err != nil {
		unlock()
		return nil, err
	}
	closer := d.closer
	d.closer = func() { closer(); unlock() }
	return d, nil
}

// lockState takes the lock of the state directory for a command and
// returns the directory of all scopes under it. A Worker that is running
// holds the lock while it looks, which is short: the command waits for it.
// A command takes it once, whatever it then reads and opens under it: the
// lock is of the open file, and a second request of the same process
// would wait for the first until its time ran out (Claude R4-M1).
func lockState(ctx context.Context, stateDir string) (root string, unlock func(), err error) {
	stateDir, err = absStateDir(stateDir)
	if errors.Is(err, errNoStateDir) {
		return "", nil, ErrNoOwnScope
	}
	if err != nil {
		return "", nil, err
	}
	root = filepath.Join(stateDir, ledgerDir)
	if _, err := os.Stat(root); errors.Is(err, fs.ErrNotExist) {
		return "", nil, ErrNoOwnScope
	}
	for until := time.Now().Add(lockWait); ; {
		if unlock, err = lockDir(root); err == nil {
			return root, unlock, nil
		}
		if !errors.Is(err, ErrBusy) || time.Now().After(until) {
			return "", nil, err
		}
		select {
		case <-ctx.Done():
			return "", nil, ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
}

// scopeRecord is the record of one scope under the directory of all
// scopes, with the directory it is in.
type scopeRecord struct {
	dir string
	l   ledger
}

// records reads the record of every scope under root, the directory of all
// scopes, each through the one reader (readLedger). bad joins what is wrong
// with the ones that are not valid: such a record is of a scope and a kind
// that are not known, so it is never "no record" to a caller that has to
// know what every scope says (scopeOf, the status). A directory with no
// record yet is none.
func records(root string) (valid []scopeRecord, bad error, err error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, nil, err
	}
	for _, e := range entries {
		if !e.IsDir() || !uuidText.MatchString(e.Name()) {
			continue
		}
		dir := filepath.Join(root, e.Name())
		l, found, err := readLedger(dir, e.Name())
		switch {
		case err != nil:
			bad = errors.Join(bad, err)
		case found:
			valid = append(valid, scopeRecord{dir: dir, l: l})
		}
	}
	return valid, bad, nil
}

// errTwoRecords says two records under the state directory are of one
// kind of scope: which of them the directory follows is not known.
func errTwoRecords(kind string) error {
	return fmt.Errorf("configsync: two records of the %s scope are kept here, and which of them the directory follows is not known: nothing is changed (docs/runbooks/RECOVERY.md: the record of a scope that is no longer followed is removed)", kindDirs[kind])
}

// recordOf finds the record of the scope of kind ("user": the owner's own;
// "tenant": the shared one) under root, the directory of all scopes: its
// directory and what it says. found is false when there is none. Two
// records of the kind are an error (errTwoRecords). A record that is not
// valid is of a kind that is not known: it is an error when no record of
// kind is found besides it (it may be the one), and is nothing to a caller
// that named the scope and whose record is found.
func recordOf(root, kind string) (dir string, l ledger, found bool, err error) {
	valid, bad, err := records(root)
	if err != nil {
		return "", ledger{}, false, err
	}
	for _, r := range valid {
		if r.l.Kind != kind {
			continue
		}
		if found {
			return "", ledger{}, false, errTwoRecords(kind)
		}
		dir, l, found = r.dir, r.l, true
	}
	if !found {
		return "", ledger{}, false, bad
	}
	return dir, l, true, nil
}

// openLocked opens the scope of kind under root as a command works with
// it. The caller holds the lock (lockState).
func openLocked(ctx context.Context, root, kind string) (*desk, error) {
	var w where
	if found, err := readJSON(filepath.Join(root, whereFile), &w); err != nil {
		return nil, err
	} else if !found || !filepath.IsAbs(w.SyncDir) {
		return nil, ErrNoOwnScope
	}
	dir, l, found, err := recordOf(root, kind)
	if err != nil {
		return nil, err
	}
	if !found {
		// Where the Worker refuses the directory it made no record, and
		// makes none when it runs again: the refusal is the answer.
		if _, err := refusedDir("", kind, "", filepath.Join(w.SyncDir, kindDirs[kind])); err != nil {
			return nil, fmt.Errorf("configsync: %w", err)
		}
		if kind == "tenant" {
			return nil, ErrNoSharedScope
		}
		return nil, ErrNoOwnScope
	}
	// A command changes nothing in a scope the Worker refuses (owner
	// decision 29, item 4), and says that before anything else: beside a
	// record of before or an application that did not end, "run the
	// Worker" would send a person to a Worker that does nothing there.
	// The file system is asked here as the Worker asks it.
	// So it says of a link or a file in the place of the directory (X18-1).
	// The directory is opened once, and the one asked is the one the
	// command then works in (Codex R9-H4). One that is not there is not
	// asked: the command says below what it is.
	target := filepath.Join(w.SyncDir, kindDirs[l.Kind])
	if info, err := os.Lstat(target); err == nil && !info.IsDir() {
		return nil, fmt.Errorf("configsync: %w", notDirectory{target, info.Mode()})
	}
	var opened *os.Root
	if realDir(target) == nil {
		if opened, err = openRoot(target); err != nil {
			return nil, fmt.Errorf("configsync: open %s: %w", target, err)
		}
		if err := refusedRoot(l.ScopeID, l.Kind, dir, target, opened); err != nil {
			opened.Close()
			return nil, err
		}
	}
	// What follows returns the desk or closes the directory.
	var made *desk
	defer func() {
		if made == nil && opened != nil {
			opened.Close()
		}
	}()
	// The journal is judged before the version of the record, as the Worker
	// does: beside one that this Worker does not act on, a record of before
	// stays as it is, and to run the Worker ends nothing.
	j, err := loadJournal(dir)
	if err != nil {
		return nil, err
	}
	switch {
	case l.Version != ledgerVersion && kind == "tenant":
		return nil, errors.New("configsync: the record of the shared scope was written by a Worker of before; run the Worker, which brings it forward, then try again")
	case l.Version != ledgerVersion || (kind == "user" && !l.Surveyed):
		// Written by a Worker of before: the one of now brings it
		// forward at its first look.
		return nil, ErrNoOwnScope
	}
	if j != nil && (j.Version == 1 || j.ended(l)) {
		return nil, errors.New("configsync: the journal of an application that ended, or of a command that was stopped, is left, and nothing of it is undone; run the Worker, which removes it, then try again")
	} else if j != nil {
		return nil, errors.New("configsync: an application did not end; run the Worker so that it is undone, then try again. If this is said after a look too, 'config status' says what it waits for and what ends that")
	}
	if err := realDir(target); err != nil {
		return nil, err
	}
	if opened == nil {
		// It became a directory since it was looked at above.
		return nil, ErrUnasked
	}
	// The mark is the Worker's in the owner's own directory only: in
	// the shared one a file at that name is somebody else's, and is not
	// read.
	if kind == "user" {
		if mark, err := (tree{root: opened}).mark(); err != nil {
			return nil, err
		} else if mark != l.Dir {
			// Not the directory the record is of. The Worker finds out
			// what is in it at its next look.
			return nil, ErrOtherDirectory
		}
	}
	git, err := gitexec.Find()
	if err != nil {
		return nil, err
	}
	git.OutputLimit = maxPackBytes
	warn := slog.Default()
	t := tree{root: opened, modes: map[string]uint32{}, kept: func(n int) {
		warn.Warn("files that were saved while a revision was applied, and could not be put back, are kept in "+asideDir, "scope", l.ScopeID, "files", n)
	}}
	made = &desk{dir: dir, l: l, t: t, r: repo{git: git, dir: filepath.Join(dir, repoDir)}, closer: func() { opened.Close() }}
	return made, nil
}

// ownPath checks a path a person named: of the scope's directory, with
// slashes, as the record has it.
func ownPath(name string) (string, error) {
	name = filepath.ToSlash(name)
	if name == "" || path.IsAbs(name) || path.Clean(name) != name || name == "." || name == ".." || strings.HasPrefix(name, "../") {
		return "", fmt.Errorf("configsync: %q is not a path under the directory of a scope (write it like claude/settings.json)", name)
	}
	return name, nil
}

// Added is what Add did.
type Added struct {
	// Paths are the paths that are held back no more, a directory with a "/" after
	// it.
	Paths []string
	// Own are those of them that were made a file of their own (release).
	Own []string
}

// Add lets the files at paths, which were in the directory before the
// Worker kept a record of it, or came back or were found under a name that
// nobody asked to publish, be published: all of them when all is set. It
// returns the paths it added, a directory with a "/" after it: everything
// that is in it goes.
//
// One of which another name waits too, that is not added with it, is made a file
// of its own (release): what the user says of one path is said of no other.
// One that cannot be looked at, or is uncertain or in conflict too, or below a path that is,
// is not added, nor one beside which another waits that is not added with it, or may, where
// nobody can look (lets): with all the others are, and the error says which are not. Any other
// error is one of a command that added nothing.
func Add(ctx context.Context, stateDir string, paths []string, all bool) (Added, error) {
	d, err := openDesk(ctx, stateDir)
	if err != nil {
		return Added{}, err
	}
	defer d.close()
	return d.add(paths, all)
}

// add is Add at the desk d.
func (d *desk) add(paths []string, all bool) (Added, error) {
	files, _, dirs, _ := d.t.names()
	holds := d.l.holding()
	var added, unshown []string
	if all {
		for _, p := range slices.Sorted(maps.Keys(d.l.Held)) {
			if d.l.heldAnew(p) { // (a command held it since the last look, or a stopped application)
				unshown = append(unshown, p)
				continue
			}
			added = append(added, p)
		}
	}
	for _, name := range paths {
		p, err := ownPath(name)
		if err != nil {
			return Added{}, err
		}
		if _, there := files[p]; !d.l.Held[p] && !(there && holds(p)) {
			if err := d.l.notPut(p); err != nil {
				return Added{}, err
			}
			return Added{}, fmt.Errorf("configsync: %s is not a file that is held back", p)
		}
		added = append(added, p)
		// Of a directory: what is in it, also what no look has seen there yet. Not where
		// a file has that name now: what was held in a directory there waits for it to
		// come back, and nobody named it (Codex R17-H3).
		for _, names := range []map[string]bool{files, d.l.Held} {
			for q := range names {
				if dirs[p] && strings.HasPrefix(q, p+"/") && !d.l.inPlace(q) {
					added = append(added, q)
				}
			}
		}
	}
	sort.Strings(added)
	added = slices.Compact(added)
	var left error
	for _, p := range unshown {
		if !slices.Contains(added, p) { // (one that is named, or is in a directory that is, is)
			left = errors.Join(left, fmt.Errorf("configsync: %s is not added: no look has shown it yet: let the Worker look at it, see 'config status', then try again, or name it", p))
		}
	}
	leave := func(p string, err error) error { // out, where the others are added all the same
		if all {
			left = errors.Join(left, err)
			added, err = slices.DeleteFunc(added, func(q string) bool { return q == p }), nil
		}
		return err
	}
	// That a path is held is one word on it, and that its user is to say which side stays
	// another: this command answers the first only (R18-H2).
	for _, p := range slices.Clone(added) {
		_, conflicting := d.l.Conflicts[p]
		why := ""
		switch {
		case conflicting || d.l.marks(p):
			why = fmt.Sprintf("it also waits for a decision, and that lets go of it too: 'config resolve --mine %s' (what is here goes out), or 'config resolve --theirs %s' (a file that is here is REPLACED by what the configuration has, or taken away if that has none: copy it out of the sync directory first if you may want it)", p, p)
		case d.l.waits(p):
			why = "it is below a path that waits for a decision, or is that path under another spelling: see 'config status', and resolve the path it shows first"
		case d.l.Unplaced[p]:
			as, stays, err := d.hindered(p)
			switch why = stays; {
			case err != nil:
				return Added{}, err
			case why == "" && as == unsafe:
				why = "it " + saysUnfit + ": " + saysMakeIt + ", " + saysAgain
			case why == "":
				why = "a revision has a file by this name, and no look has said what that means for the one here: let the Worker look at it"
			}
		}
		if why != "" {
			if err := leave(p, fmt.Errorf("configsync: %s is not added: %s", p, why)); err != nil {
				return Added{}, err
			}
		}
	}
	var let letting
	var shared map[string]string // by path, what it holds
	who := d.t.whoWaits(&d.l)
	for { // one that is left out may be what let another go: all is asked again (R24-L1)
		var err error
		if let, err = d.lets(added); err != nil {
			return Added{}, err
		}
		against := let.against()
		if len(against) == 0 {
			shared, against = d.shared(added, who)
		}
		if len(against) == 0 {
			break
		}
		for _, p := range slices.Sorted(maps.Keys(against)) {
			if err := leave(p, fmt.Errorf("configsync: %s is not added: %s", p, against[p])); err != nil {
				return Added{}, err
			}
		}
	}
	if len(added) == 0 {
		return Added{}, left
	}
	if err := d.release(shared, func(l *ledger) { let.goes(l, added...) }); err != nil {
		return Added{}, fmt.Errorf("configsync: nothing is added, and what was held back is still: %w", err)
	}
	for i, p := range added {
		if info, err := d.t.lstat(p); err == nil && info.IsDir() {
			added[i] = p + "/"
		}
	}
	return Added{Paths: added, Own: slices.Sorted(maps.Keys(shared))}, left
}

// shared are those of names that have another name which waits and is none of them, with what
// they hold; and against, those of which that cannot be told, with why.
func (d *desk) shared(names []string, who waiting) (holds, against map[string]string) {
	holds, against = map[string]string{}, map[string]string{}
	along := map[string]bool{}
	for _, p := range names {
		along[p] = true
	}
	for _, p := range names {
		_, name, err := d.t.besides(p, along, who)
		if err == nil && name != "" {
			if holds[p], err = d.t.here(p); err == nil && (holds[p] == unsafe || holds[p] == absent) {
				err = errors.New("it cannot be read as a file of this name: " + saysMakeIt + ", " + saysAgain)
			}
		}
		if err != nil {
			against[p] = "whether it is another name of a file that waits cannot be told: " + err.Error()
		}
	}
	return holds, against
}

// letting is what it takes to let go of some names of a record (desk.lets).
type letting struct {
	// goes ends the words at the names it is given. What waits by one may have any other case
	// of it by now, or be in a directory of that name: all else that is there and waits by one
	// of them has a word of its own from then on, in the same save.
	goes func(l *ledger, names ...string)
	// The names with something against it, and what. unseen: what waits by it may be in a
	// directory that cannot be listed, or something is there by another case of it that no
	// look has seen yet: a file of the scope may have got that name, and the look has to see
	// where it went (survey). beside: something waits on by another name of its
	// class, of which a revision holds one. unshown: no look has said yet what is in it.
	unseen, beside, unshown map[string]string
}

// against is all of that, of each name one.
func (l letting) against() map[string]string {
	out := maps.Clone(l.beside)
	maps.Copy(out, l.unshown)
	maps.Copy(out, l.unseen)
	return out
}

// lets is what a command does that ends that something waits by names, and the one place that
// says it (ledger.words).
func (d *desk) lets(names []string) (letting, error) {
	files, _, dirs, shut := d.t.names()
	alias, err := d.t.aliases(d.l)
	out := letting{unseen: map[string]string{}, beside: map[string]string{}, unshown: map[string]string{}}
	out.goes = func(l *ledger, names ...string) {
		l.goesOver(files, dirs, alias)
		for _, p := range names {
			l.settled(p)
		}
	}
	next, again := loadLedger(d.dir, d.l.ScopeID, d.l.Kind) // d.l, and nothing shared with it
	if err = errors.Join(err, again); err != nil {
		return letting{}, err
	}
	out.goes(&next, names...)
	left, anew := next.words(), slices.Sorted(maps.Keys(next.Held))
	// (Also what an earlier command held is new until a look has found it so: 732875.)
	anew = slices.DeleteFunc(anew, func(q string) bool { return d.l.Held[q] && !d.l.heldAnew(q) })
	for _, p := range names {
		for at := range shut {
			if at == "." || covers(at, p) {
				out.unseen[p] = "what waits by this name may be in " + at + ", which cannot be listed: make it a directory that can be, or move it out of the directory, " + saysAgain
			}
		}
		if other := left.over(p); other != "" && !next.inPlace(p) {
			// (What waited is let go of by a look that finds it gone.) Naming both comes last: it lets go of the
			// other file too, and it may be the other one that goes out.
			move := fmt.Sprintf("one of them out of the directory, %s. ('config add %s %s' lets go of both, and of two names that differ in case only one goes out, the first by name, capitals first.)", saysAgain, p, other)
			if _, conflicting := next.Conflicts[other]; conflicting {
				move = p + " out of the directory" // (a conflict waits on when nothing is there; a mark has said so before this)
			}
			out.beside[p] = fmt.Sprintf("%s waits by the same name but for its case, or is the directory it is in, and a revision holds one of them: give %s another name, by which it goes out or can be added, or move %s", other, p, move)
		}
		for _, q := range anew {
			if covers(p, q) && !strings.HasPrefix(q+"/", p+"/") {
				out.unseen[p] = q + " is there too, the same name but for its case, and the Worker has not looked at it yet: let it look, see 'config status', then try again"
			}
			if strings.HasPrefix(q, p+"/") {
				out.unshown[p] = "it can be listed again, and nobody was shown " + q + ", which is in it: let the Worker look at it, or name the directory"
			}
		}
	}
	return out, nil
}

// hindered says why no look finds the path p otherwise than the last one did, and what its user
// does about it: to let the Worker look would end nothing. "" where a look may, or where the
// reason is what stands at p. as is what p holds as a file of that very name (tree.here).
func (d *desk) hindered(p string) (as, why string, err error) {
	now, err := d.t.look(p)
	if err == nil {
		as, err = d.t.here(p)
	}
	if err != nil {
		return "", "", err
	}
	if out := d.l.notPut(p); out != nil && (now == absent || now != as) { // (nothing is at this very name)
		why = strings.TrimPrefix(out.Error(), "configsync: ")
		if as == absent { // (else the volume takes that name and one above p for one)
			why += ". So it does once 'config add " + d.l.keptOut(p) + "' lets that one be sent"
		}
		return as, why, nil
	}
	let, err := d.lets([]string{p})
	if why = let.unseen[p]; why == "" && err == nil && now != unsafe && as == unsafe {
		why, err = d.inOther(p, now)
	}
	return as, why, err
}

// inOther says that a directory p would be in is here under another spelling of its name, and what
// to do about it: "" where none is. now is what look found at p. That directory gets the name: a
// volume that takes the two for one leaves a file in it that is given the name p (walk 820165).
func (d *desk) inOther(p, now string) (string, error) {
	how, err := d.t.spelling().way(p)
	if err != nil || how != aliased {
		return "", err
	}
	why := "a directory it would be in is here under another spelling of its name: give that directory the name it has in this path, or move it out of the directory, " + saysAgain
	if now == absent {
		return "nothing is here, and " + why, nil
	}
	return why + d.hint(p), nil
}

// hint is for whoever moves the file at p away: he is at a removal with --mine.
func (d *desk) hint(p string) string {
	if d.l.Kind != "user" || d.l.Files[p] == absent {
		return ""
	}
	return ". While nothing is here, --mine removes the file for the other PCs too, and --theirs writes what the configuration has"
}

// Resolve is ResolveIn for a path given without its scope.
func Resolve(ctx context.Context, stateDir, name string, mine bool) error {
	_, err := ResolveIn(ctx, stateDir, "", name, mine)
	return err
}

// Resolved is what ResolveIn did.
type Resolved struct {
	// Scope is the scope it was done in.
	Scope string
	// Own says that the file was made one of its own (release).
	Own bool
	// Beside is why the file of --mine is not sent all the same, "" where nothing keeps it:
	// another name of its class waits, and until that ends too this one is held (desk.lets).
	Beside string
	// Changed says that the scope's file at the path, which was uncertain, is another than the
	// one that was here before: whoever chose by an older status did not choose about it.
	Changed bool
}

// ResolveIn ends the conflict at name, or what is uncertain there (ADR-037
// A 2), in the scope named scope (ScopePersonal, ScopeShared), and returns
// the scope it was. With mine, the file stays as it is here: in the
// owner's own scope it is published over what the scope has; in the
// shared one, which is only received, it stays as a file changed here
// (a path that holds no file here, where the scope has one, is refused:
// the next look writes a missing shared file again).
// Without, the file is made what the scope has for it, removed if the
// scope has none: in the owner's own scope that also takes back a change
// of this PC that conflicts with nothing (ADR-016 decision 7). In the
// shared scope only a path that is uncertain there is resolved.
//
// With no scope named ("") the path names it (scopeOf): the one scope in
// which it is in conflict or uncertain; a path that is so in both names
// neither, and nothing is changed. Whichever way the scope is come to, it
// is the only one opened and worked on: what fails there is the command's
// answer, and no other scope is tried instead (Codex R4-H5). The lock of
// the state directory is taken once for all of it.
func ResolveIn(ctx context.Context, stateDir, scope, name string, mine bool) (Resolved, error) {
	p, err := ownPath(name)
	if err != nil {
		return Resolved{}, err
	}
	kind := ""
	for k, dir := range kindDirs {
		if scope == dir {
			kind = k
		}
	}
	if kind == "" && scope != "" {
		return Resolved{}, fmt.Errorf("configsync: %q is no scope: %s", scope, scopeNames())
	}
	root, unlock, err := lockState(ctx, stateDir)
	if err != nil {
		return Resolved{}, err
	}
	defer unlock()
	if kind == "" {
		if kind, err = scopeOf(root, p); err != nil {
			return Resolved{}, err
		}
	}
	d, err := openLocked(ctx, root, kind)
	if err != nil {
		return Resolved{}, err
	}
	defer d.close()
	_, conflicting := d.l.Conflicts[p]
	waits := d.l.marks(p)
	if !waits && d.l.waits(p) {
		return Resolved{}, fmt.Errorf("configsync: %s is below a path that waits for a decision, or is that path under another spelling, and nothing there is published or written before that: see 'config status', and resolve the path it shows", p)
	}
	if kind == "tenant" && !waits {
		return Resolved{}, fmt.Errorf("configsync: %s is not uncertain in the shared directory, and nothing else is resolved there: the shared configuration is only received", p)
	}
	changed := d.l.another(p)
	did, err := d.resolve(ctx, p, mine, conflicting, waits)
	did.Scope, did.Changed = kindDirs[kind], changed
	if err != nil {
		return Resolved{}, err
	}
	return did, nil
}

// scopeOf says which scope a path given without one is of, from what the
// records under root say (the caller holds the lock): the one scope in
// which p is in conflict or uncertain. In both, it names neither: that is
// an error. So is any record that is not valid (what it says of p is not
// known, and neither is which scope it is of), and so are two records of
// one kind: the path names a scope only when every record under root was
// read and each kind has at most one. In neither, it is a path of the
// owner's own scope, the only one in which a path that waits for nothing
// can be worked on (taking back a change of this PC: ADR-016 decision 7).
func scopeOf(root, p string) (string, error) {
	valid, bad, err := records(root)
	if err == nil {
		err = bad
	}
	if err != nil {
		return "", fmt.Errorf("configsync: a record cannot be read, so %s names no scope by itself, and nothing is changed (name the scope, %s, to work in one whose record is read): %w", p, scopeNames(), err)
	}
	seen := map[string]bool{}
	var in []string
	for _, r := range valid {
		if seen[r.l.Kind] {
			return "", errTwoRecords(r.l.Kind)
		}
		seen[r.l.Kind] = true
		if _, conflicting := r.l.Conflicts[p]; conflicting || r.l.waits(p) {
			in = append(in, r.l.Kind)
		}
	}
	sort.Strings(in)
	switch len(in) {
	case 1:
		return in[0], nil
	case 2:
		return "", fmt.Errorf("configsync: %s waits in both the %s and the %s directory: name the scope to resolve it in", p, kindDirs[in[1]], kindDirs[in[0]])
	}
	return "user", nil
}

// What is said where what stands at a path is no file of that name, and what to do about it.
const (
	saysUnfit  = "is a link, a directory, a file that is too large, something that cannot be read, or there under another spelling of its name"
	saysMakeIt = "make it a file that can be read, under this name, or move it out of the directory"
	saysAgain  = "let the Worker look at it, see 'config status', then try again"
)

// asFound is what the path p, which is in conflict or uncertain (waits), holds
// now, where that is what the Worker's last look found there: the user chose by
// what the status showed. Else nothing is resolved, in either scope and for either
// side, and the error says what to do. --theirs would put the configuration's
// file over a save nobody but its user has seen. --mine would publish what the
// status never showed, or the removal of a file that is only out of the way.
// (In the shared directory, which carries no mark of its own, it is also what
// ties the record to the file: another --sync-dir may hold another, Codex
// R5-H7B.)
//
// For --mine of a conflict the file may be there under another case, as the
// survey takes it for the one of the conflict. And that nothing is there, in the
// user's directory, is said of the name in every case, also where the volume has a
// directory above it in another one: a removal in a directory renamed by case is
// decided like any (walk 720419), and where not all can be listed lets refuses it.
func (d *desk) asFound(p string, mine, waits bool) (now string, err error) {
	look, said := d.t.here, d.l.lastFound(p)
	if mine && (!waits || said == absent && d.l.Kind == "user") {
		look = d.t.look
	}
	if now, err = look(p); err != nil {
		return "", err
	}
	if now == said && now != unsafe {
		return now, nil
	}
	if mine && now == unsafe && (said == unsafe || said == absent) {
		// A directory that can be listed is no file of this PC, and what is
		// in it is not what was asked about.
		if info, err := d.t.lstat(p); err == nil && info.IsDir() {
			if names, err := d.t.spelling().list(p); err != nil || names != nil {
				return now, err
			}
		}
	}
	if said == unsafe || now == unsafe {
		as, stays, err := d.hindered(p)
		if err != nil {
			return "", err
		} else if stays != "" {
			return "", fmt.Errorf("configsync: %s is not resolved, and nothing is changed: %s", p, stays)
		} else if as == unsafe {
			now = unsafe // (--mine looks for it under any spelling: what is said is what is at this one)
		}
	}
	why, do := "is not what the Worker found there at its last look (it was saved, made or removed since, or the directory is another than the one the Worker looked at)", "if a program keeps saving it, stop that first; let the Worker look at it"
	hint, back := "", ""
	if now == unsafe {
		why, do = saysUnfit, saysMakeIt+", and "+do
		for _, at := range levels(p) {
			if info, err := d.t.lstat(at); err == nil && info.Mode().IsRegular() { // (731922)
				why, do = "would be in "+at+", which is a file here", "move "+at+" out of the directory; let the Worker look at that"
				if d.l.Kind == "user" {
					back = ". After --mine, and two looks of the Worker, " + at + " can come back"
				}
			}
		}
	}
	if now == unsafe || now == absent {
		hint = d.hint(p)
	}
	return "", fmt.Errorf("configsync: %s %s: nothing is changed; %s, see 'config status', then try again%s%s", p, why, do, hint, back)
}

// resolve is Resolve at the desk d, of the path p, which is in conflict
// (conflicting) or uncertain (waits) there, or neither.
func (d *desk) resolve(ctx context.Context, p string, mine, conflicting, waits bool) (did Resolved, err error) {
	if err := d.t.foundHere(d.l, p, waits); err != nil {
		return Resolved{}, err
	}
	// What the path holds is read once, and that is what is decided on: the
	// writing below finds it there, or changes nothing (Codex R17-H1).
	var now string
	if conflicting || waits {
		now, err = d.asFound(p, mine, waits)
	} else {
		now, err = d.t.here(p)
	}
	if err != nil {
		return Resolved{}, err
	}
	if err := d.l.notPut(p); err != nil && !conflicting && !waits && !d.l.Held[p] && (now == absent || now == unsafe) {
		return Resolved{}, err
	}
	goes := func(l *ledger, _ ...string) { l.settled(p) }
	if d.l.Kind == "user" && (conflicting || waits) {
		let, err := d.lets([]string{p})
		if err != nil {
			return Resolved{}, err
		}
		if why := let.unseen[p]; why != "" {
			return Resolved{}, fmt.Errorf("configsync: %s is not resolved, and nothing is changed: %s", p, why)
		}
		if goes = let.goes; mine && now != absent {
			did.Beside = let.beside[p]
		}
	}
	if mine {
		if !conflicting && !waits {
			if d.l.Held[p] {
				return Resolved{}, fmt.Errorf("configsync: %s is not in conflict, it is held back: 'config add' publishes it", p)
			}
			return Resolved{}, fmt.Errorf("configsync: %s is not in conflict, and nothing is changed: 'config status' says whether what is here is sent, and why not", p)
		}
		if d.l.Kind == "tenant" && d.l.Files[p] != absent {
			// The shared directory is only received: a file of the
			// configuration that is not there is written again at the
			// next look (settle). With no file here there is nothing to
			// leave as it is, and the mark is not ended on a promise the
			// next look breaks (pre-review S5-shared-mine-absent).
			if now == absent {
				return Resolved{}, fmt.Errorf("configsync: %s in the shared directory holds no file here, and the shared configuration has one: a shared file that is not there is written again, so there is no file of this PC to keep; it is left as it is (still uncertain); use --theirs to have the shared configuration's file written", p)
			}
		}
		shared := map[string]string{}
		if d.l.Kind == "user" {
			_, name, err := d.t.besides(p, nil, d.t.whoWaits(&d.l))
			if err != nil {
				return Resolved{}, fmt.Errorf("configsync: %s is not resolved, and nothing is changed: whether it is another name of a file that waits cannot be told: %w", p, err)
			}
			if did.Own = name != "" && did.Beside == ""; did.Own {
				if as, err := d.t.here(p); err != nil {
					return Resolved{}, err
				} else if as == unsafe { // (release makes a file at this very name only)
					if why, err := d.inOther(p, now); err != nil {
						return Resolved{}, err
					} else if why != "" {
						return Resolved{}, fmt.Errorf("configsync: %s is not resolved, and nothing is changed: %s", p, why)
					}
					return Resolved{}, fmt.Errorf("configsync: %s %s: nothing is changed; %s, %s%s", p, saysUnfit, saysMakeIt, saysAgain, d.hint(p))
				}
				shared[p] = now
			}
		}
		let := func(l *ledger) {
			goes(l, p)
			if did.Beside != "" {
				l.hold(p) // the conflict is over, and the file waits with the other
			}
		}
		if err := d.release(shared, let); err != nil {
			return Resolved{}, unresolved(p, err)
		}
		return did, nil
	}
	want, known := d.l.Files[p]
	switch {
	case d.l.holding()(p) && !conflicting && !waits:
		return Resolved{}, fmt.Errorf("configsync: %s is not in conflict, it is held back: 'config add' publishes it", p)
	case !known && !conflicting && !waits:
		return Resolved{}, fmt.Errorf("configsync: the scope has no file at %s, and none is in conflict there", p)
	case now == unsafe:
		return Resolved{}, fmt.Errorf("configsync: %s is a link, a directory, something that cannot be read, or there under another spelling of its name: it is left as it is", p)
	}
	if now != want {
		c := []change{{Path: p, Before: now, After: want}}
		content := func(string) ([]byte, bool) { return nil, false }
		if want != absent {
			data, err := d.theirs(ctx, p)
			if err != nil {
				return Resolved{}, err
			}
			content = func(sum string) ([]byte, bool) { return data, sum == want }
		}
		if err := d.put(c, content); err != nil {
			// Also where the path holds what the scope has by now: whose file that is, and
			// what became of the one that was there, the record says, not what it holds
			// (R21-H1).
			return Resolved{}, unresolved(p, err)
		}
	}
	if conflicting || waits {
		goes(&d.l, p)
		return Resolved{}, d.save(d.l)
	}
	return Resolved{}, nil
}

// save writes l as the record, and says whether that is done: what the record on the disk
// says (as of an application: Codex R5-H4). The names of its directory are flushed after it is
// there, and where only that fails the command has ended what waits: said to have failed, it
// would have changed what is held all the same (owner decision 38). A machine that stops
// before the names are down has the record of before, and what waited waits again.
func (d *desk) save(l ledger) error {
	err := l.save(d.dir)
	if err == nil {
		return nil
	}
	now, unread := loadLedger(d.dir, l.ScopeID, l.Kind)
	is, bad := json.Marshal(now)
	want, worse := json.Marshal(l)
	if errors.Join(unread, bad, worse) != nil || !bytes.Equal(is, want) {
		return err
	}
	return nil
}

// release has let take out of the record what the user let go of. The file at each path
// of files, all of whose words let takes out (undecided), and which holds what files says
// and has another name that still waits, is made
// one of its own with it, with that content and the permission bits it has: the user
// said that this path is to go out, and of no other name of it. That file stays under
// its other names.
//
// Either all of it is done or none. The files are made first and the record says it
// last, as for a revision (tree.apply), and what joins the two is the journal: it has
// ended once the record on the disk lets go of every path of it (journal.ended).
// Whatever fails or stops the command before that, each path is given back the very
// file that was there, here or by the Worker that looks next; and where one cannot be,
// because it is somewhere else by then, that waits by a name of the Worker's (Codex
// R18-H2, nameless). After that nothing is taken back.
func (d *desk) release(files map[string]string, let func(l *ledger)) error {
	next, err := loadLedger(d.dir, d.l.ScopeID, d.l.Kind) // d.l, and nothing shared with it
	if err != nil {
		return err
	}
	let(&next)
	if len(files) == 0 {
		return d.save(next)
	}
	var c []change
	of := map[string]string{}
	for _, p := range slices.Sorted(maps.Keys(files)) {
		if !d.l.undecided(p) { // the journal could not tell whether this ended (journal.ended; R24-M1)
			return fmt.Errorf("configsync: %s is another name of a file that waits, and the Worker has not looked at it yet: let it look, see 'config status', then try again", p)
		}
		if next.undecided(p) {
			return fmt.Errorf("configsync: %s would still wait: the record could not say that this is done", p)
		}
		now, err := d.t.here(p)
		if err != nil {
			return err
		}
		if now != files[p] {
			return fmt.Errorf("configsync: %s was saved meanwhile, or is there under another spelling of its name", p)
		}
		c, of[now] = append(c, change{Path: p, Before: now, After: now}), p
	}
	j := &journal{Version: journalVersion, Kind: "put", FromCommit: d.l.GitCommit, ToCommit: d.l.GitCommit, ToRevision: d.l.RevisionID, Changes: c}
	err = d.t.apply(application{dir: d.dir, l: &d.l, record: func() error { return next.save(d.dir) }, undo: (*placer).undo, content: func(sum string) ([]byte, bool) {
		data, now, err := d.t.read(of[sum])
		return data, err == nil && now == sum
	}}, j)
	if err != nil && j.ended(d.l) {
		return nil // the record has it, as it was read again: what is left the Worker ends
	}
	return err
}

// put makes the changes c, through a journal of its own. (None is left there: the
// desk is not opened beside one, and the lock is held since: openLocked.)
func (d *desk) put(c []change, content func(string) ([]byte, bool)) error {
	j := &journal{Version: journalVersion, Kind: "put", FromCommit: d.l.GitCommit, ToCommit: d.l.GitCommit, ToRevision: d.l.RevisionID, Changes: c}
	pl, log, err := d.t.begun(application{dir: d.dir, l: &d.l}, j)
	if err != nil {
		return err
	}
	// Also when a panic passes through (tree.apply).
	defer pl.close()
	defer log.close()
	err = pl.stage(c, content)
	if err == nil {
		err = pl.commit(c)
	}
	if err == nil {
		err = pl.durable(c)
	}
	if err == nil {
		// The journal goes only where nothing it tells of is left to
		// do (conclude).
		err = d.t.conclude(pl, d.dir, &d.l, nil, false)
	}
	log.close()
	pl.close()
	if err != nil {
		// As every run that keeps a journal: an error ends it, and
		// what it left is taken up from the disk, with the record
		// read again (stopped). A path that ended uncertain is marked
		// there, and is not resolved; a save that has not gone back,
		// or a move that is not judged, keeps the journal for the
		// Worker that runs next. Nothing of the record held before is
		// written after this.
		return d.t.stopped(application{dir: d.dir, l: &d.l}, err)
	}
	return nil
}

// unresolved is what the command says when its writing at p failed (err): what is true
// whatever the failure was, and for a path that waited as for one that did not. The path
// is not resolved (the record's entry of it is ended only after the writing, settled; a
// mark it had, it has). What was at the path is there, or is kept; but what the command's
// journal still tells of, if it stays, the Worker ends when it looks next (the commands
// refuse a journal that is left, and end none), and a --theirs that had put the scope's
// file is ended with that one there.
func unresolved(p string, err error) error {
	return fmt.Errorf("configsync: %s is not resolved: the writing failed before it ended, and 'config status' shows the path as it is now. What was at the path is still there or is kept under %s, unless this was --theirs and the file of the scope is there already; what is left to finish the Worker finishes when it looks next; run the Worker, then try again: %w", p, asideDir, err)
}

// theirs returns what the applied revision has at p. It is read from the
// Worker's repository: a command asks nothing of the Control Plane.
func (d *desk) theirs(ctx context.Context, p string) ([]byte, error) {
	lost := errors.New("configsync: the applied revision is not on this PC whole; run the Worker while it is connected, then try again")
	if have, err := d.r.has(ctx, d.l.GitCommit); err != nil {
		return nil, err
	} else if !have {
		return nil, lost
	}
	files, err := d.r.tree(ctx, d.l.GitCommit)
	if err != nil {
		return nil, err
	}
	blob, ok := files[p]
	if !ok {
		return nil, lost
	}
	contents, err := d.r.blobs(ctx, []string{blob})
	if err != nil {
		return nil, err
	}
	data, ok := contents[blob]
	if !ok || sha256Hex(data) != d.l.Files[p] {
		return nil, lost
	}
	return data, nil
}

// Diff returns how the file at name differs here from what the scope has
// for it, as a unified diff from the scope's to this PC's. It is empty
// when they are the same.
func Diff(ctx context.Context, stateDir, name string) (string, error) {
	d, err := openDesk(ctx, stateDir)
	if err != nil {
		return "", err
	}
	defer d.close()
	p, err := ownPath(name)
	if err != nil {
		return "", err
	}
	want := d.l.Files[p]
	now, err := d.t.here(p)
	if err != nil {
		return "", err
	}
	switch {
	case now == unsafe:
		return "", fmt.Errorf("configsync: %s is a link, a directory, something that cannot be read, or there under another spelling of its name", p)
	case now == want && now == absent:
		return "", fmt.Errorf("configsync: there is no file at %s, here or in the scope", p)
	case now == want:
		return "", nil
	}
	var theirs, here []byte
	if want != absent {
		if theirs, err = d.theirs(ctx, p); err != nil {
			return "", err
		}
	}
	if now != absent {
		if here, _, err = d.t.read(p); err != nil {
			return "", err
		}
	}
	tmp := filepath.Join(d.dir, outgoingDir)
	if err := os.RemoveAll(tmp); err != nil {
		return "", err
	}
	if err := keyfile.MakeDir(tmp); err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	a, b := filepath.Join(tmp, "scope"), filepath.Join(tmp, "here")
	if err := os.WriteFile(a, theirs, 0o600); err != nil {
		return "", err
	}
	if err := os.WriteFile(b, here, 0o600); err != nil {
		return "", err
	}
	// git says "they differ" by ending with 1, which is no failure here.
	ctx, cancel := context.WithTimeout(ctx, gitexec.DefaultTimeout)
	defer cancel()
	cmd := d.r.git.Command(ctx, gitexec.View{}, "diff", "--no-index", "--no-color", "--no-ext-diff", "--", a, b)
	out, err := cmd.Output()
	var exit *exec.ExitError
	if err != nil && !(errors.As(err, &exit) && exit.ExitCode() == 1) {
		return "", fmt.Errorf("configsync: git diff: %w", err)
	}
	// The names git printed are of the two copies: they say nothing. The
	// lines from the first hunk on are the difference.
	_, hunks, found := bytes.Cut(out, []byte("\n@@"))
	if !found {
		return "", errors.New("configsync: git printed no difference for two files that differ")
	}
	left, right := "the scope: "+p, "this PC: "+p
	if want == absent {
		left = "the scope has no such file"
	}
	if now == absent {
		right = "removed on this PC"
	}
	return "--- " + left + "\n+++ " + right + "\n@@" + string(hunks), nil
}
