package configrepo

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
	"github.com/heracles-jo/ai-engineering-os/internal/dirlock"
	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
)

const (
	// scanDirPrefix begins the name of every directory a scan is laid out
	// in. The rest is random.
	scanDirPrefix = "aeos-scan-"
	// scanLockFile is the file dirlock keeps in a directory where the
	// directory cannot be locked itself (Windows).
	scanLockFile = "lock"
	// abandonedAfter is how old a record is before it is not of a check in
	// progress: longer than any request lasts. It matters for a record
	// whose layout is not here to be seen: that of another server on the
	// store, which has a temporary directory of its own (a container).
	abandonedAfter = 15 * time.Minute

	// Which directory could not be used, for the operator. An error of a
	// layout says this and never a path: that may be one of the revision's.
	inTemp    = "in the temporary directory (TMPDIR)"
	inRecords = "in scanner/ of the configuration directory (--config-dir), where they are noted first"

	// The two copies of a revision in its layout.
	scanNeutral = "scan-neutral"
	scanPaths   = "scan-paths"
)

// ownLockWait is how long a check waits for its turn to make a layout:
// others make theirs, and a sweep looks at one, in a few steps each. Tests
// shorten it.
var ownLockWait = 30 * time.Second

// leftLockWait is how long a sweep tries the lock of a layout it found, to
// see whether it is in use. Making a layout waits meanwhile. Tests lengthen
// it.
var leftLockWait = 100 * time.Millisecond

var scanDirName = regexp.MustCompile(`^` + scanDirPrefix + `[0-9a-f]{32}$`)

// newScanDirName draws the name of a layout. Whatever the server asks for in
// the temporary directory has such a name: anybody may put something at one
// that is known before.
func newScanDirName() string {
	raw := make([]byte, 16)
	_, _ = rand.Read(raw)
	return scanDirPrefix + hex.EncodeToString(raw)
}

func isScanDir(name string) bool { return scanDirName.MatchString(name) }

// How a layout is written and removed, and a call at each step of its
// life. Tests put their own here, to have the space be full or to act in
// between; nothing else sets them.
var (
	layScanFile   = (*os.Root).WriteFile
	layScanDir    = (*os.Root).MkdirAll
	removeScanDir = os.RemoveAll
	scanStep      = func(step, dir string) {}
)

// scanPlace is where files are written only to be scanned: the self-test's
// and those of each check (ADR-014, the addition of 2026-12-26). It is the
// system's temporary directory, decided once, at the start, so that the
// self-test speaks for every scan that follows.
//
// Each layout is a directory of its own with a random name, for the
// server's user only, removed when the check ends. A server that is killed
// leaves it. So each is told in a record before it is made, a file of its
// name in the store's own directory that says where it is, and locked
// while it is in use: a sweep removes what a record names and nobody
// holds, and nothing else, whoever else uses the temporary directory.
//
// The directory of the records has a lock too. Making a layout holds it
// from the record until the layout is locked, and a sweep holds it while it
// decides about one: so a sweep, of this process or of another server on
// the store, never sees a layout that is made and not locked yet. It would
// take that for one that was left, and once it is gone its name is free for
// anybody: files would be laid out in, and scanned from, a directory that
// somebody else can change.
type scanPlace struct {
	dir     string // absolute, links resolved
	records string
}

// newScanPlace is the place in temp, with its records in the directory
// records. It refuses a directory in which somebody else could move the
// server's away and put another in its place: gitleaks would then look at
// that one, and the revision would be accepted unscanned.
func newScanPlace(temp, records string) (scanPlace, error) {
	dir, err := filepath.Abs(temp)
	if err == nil {
		dir, err = filepath.EvalSymlinks(dir)
	}
	if err != nil {
		return scanPlace{}, fmt.Errorf("configrepo: the temporary directory (TMPDIR) cannot be used: %s", cause(err))
	}
	info, err := os.Stat(dir)
	if err != nil {
		return scanPlace{}, fmt.Errorf("configrepo: the temporary directory (TMPDIR) cannot be used: %s", cause(err))
	}
	if !info.IsDir() {
		return scanPlace{}, errors.New("configrepo: the temporary directory (TMPDIR) is not a directory")
	}
	if !namesAreSafe(info) {
		return scanPlace{}, errors.New("configrepo: others can rename what is in the temporary directory (TMPDIR): it must be the server's user's or root's, and writable by the owner only or sticky")
	}
	p := scanPlace{dir: dir, records: records}
	if err := p.longestFits(); err != nil {
		return scanPlace{}, err
	}
	return p, nil
}

// longestFits refuses a place in which the longest path a revision may have
// would be longer than the system takes. The files are written through the
// open directory, where only the end of the path counts, but gitleaks opens
// them by the whole path, and leaves out without a word what it cannot
// open. The system is asked and not a number: each has its own limit, and
// says so before it looks whether anything is there.
func (p scanPlace) longestFits() error {
	longest := []byte(strings.Repeat("x", configspec.MaxPathBytes))
	for i := configspec.MaxSegment; i < len(longest); i += configspec.MaxSegment + 1 {
		longest[i] = '/'
	}
	_, err := os.Lstat(filepath.Join(p.dir, newScanDirName(), scanPaths, filepath.FromSlash(string(longest))))
	if err == nil || errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return fmt.Errorf("configrepo: the longest path a revision may have cannot be used in the temporary directory (TMPDIR): %s", cause(err))
}

// layout is the directory of one scan, while it is in use.
type layout struct {
	dir    string
	record string
	// held is the directory itself, open: whatever happens to its name,
	// and so that no other directory gets its number meanwhile. The lock is
	// of this, and the name is not opened a second time.
	held   *os.File
	unlock func()
	// root is the same directory, for what is laid out in it: that is
	// written there and not by the name, which a link or a pipe could have
	// by then. A layout that is only to be removed has none.
	root *os.Root
}

// make makes the directory of one layout. Its remove must be called on
// every way out; what that cannot remove a later sweep does.
func (p scanPlace) make(ctx context.Context) (*layout, error) {
	name := newScanDirName()
	dir, record := filepath.Join(p.dir, name), filepath.Join(p.records, name)

	wait, cancel := context.WithTimeout(ctx, ownLockWait)
	defer cancel()
	if err := wait.Err(); err != nil {
		return nil, notLaidOut(ctx, inRecords, err)
	}
	release, err := dirlock.Lock(wait, p.records, scanLockFile)
	if err != nil {
		return nil, notLaidOut(ctx, inRecords, err)
	}
	defer release()
	// The record first: a directory no record tells of would stay.
	if err := keyfile.Create(record, []byte(p.dir+"\n")); err != nil {
		return nil, notLaidOut(ctx, inRecords, err)
	}
	scanStep("recorded", dir)
	// Mkdir takes nothing that is there already, a link included.
	if err := os.Mkdir(dir, 0o700); err != nil {
		_ = os.Remove(record)
		return nil, notLaidOut(ctx, inTemp, err)
	}
	scanStep("made", dir)
	l, err := hold(wait, dir, record)
	if err != nil {
		if removeEmpty(dir) == nil {
			_ = os.Remove(record)
		}
		return nil, notLaidOut(ctx, inTemp, err)
	}
	scanStep("locked", dir)
	if err := l.openRoot(); err != nil {
		l.remove()
		return nil, notLaidOut(ctx, inTemp, err)
	}
	return l, nil
}

// openRoot opens root and sees that it is what is held.
func (l *layout) openRoot() error {
	// With "/." at its end the name of a pipe is refused, not waited for.
	root, err := os.OpenRoot(l.dir + string(filepath.Separator) + ".")
	if err != nil {
		return err
	}
	l.root = root
	inside, err := root.Stat(".")
	if err != nil {
		return err
	}
	held, err := l.held.Stat()
	if err == nil && !os.SameFile(held, inside) {
		err = errNotHeld
	}
	return err
}

// hold opens the directory of a layout, once, and locks what it opened if
// that is the server's. The name may be anybody's by now: a pipe, a link or
// a device is refused and not waited for, and another user's directory is
// not locked. While hold waits for the lock the name can be taken as well:
// what the caller does by name comes after named, intact or openRoot.
func hold(ctx context.Context, dir, record string) (*layout, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	held, err := openDir(dir)
	if err != nil {
		return nil, err
	}
	l := &layout{dir: dir, record: record, held: held}
	if err = l.named(); err == nil {
		l.unlock, err = dirlock.LockOpen(ctx, held, scanLockFile)
	}
	if err != nil {
		_ = held.Close()
		return nil, err
	}
	return l, nil
}

// removeEmpty removes the directory of a layout in which there is nothing
// but the lock's file, where the lock is one, and which is not locked.
// Nothing else goes with it: what is not empty stays, and so does what is
// not a directory of the server's user.
func removeEmpty(dir string) error {
	there, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !there.IsDir() || !isOwn(there) {
		return errNotHeld
	}
	_ = os.Remove(filepath.Join(dir, scanLockFile))
	return os.Remove(dir)
}

// errNotHeld is what intact and remove find when the name of a layout is
// free or another's.
var errNotHeld = errors.New("the directory is not the server's any more")

// write writes a file to be scanned. What cannot be reached by its whole
// path is an error, though it was written: gitleaks, which has only that,
// would leave it out without a word.
func (l *layout) write(name string, data []byte) error {
	if err := layScanFile(l.root, name, data, 0o600); err != nil {
		return scanLayout(inTemp, err)
	}
	if _, err := os.Lstat(filepath.Join(l.dir, name)); err != nil {
		return scanLayout(inTemp, err)
	}
	scanStep("written", l.dir)
	return nil
}

// named says the name of the layout still is that of the directory that is
// held, and that it is the server's user's.
func (l *layout) named() error {
	held, err := l.held.Stat()
	if err != nil {
		return err
	}
	there, err := os.Lstat(l.dir)
	if errors.Is(err, fs.ErrNotExist) {
		return errNotHeld
	}
	if err != nil {
		return err
	}
	if !there.IsDir() || !isOwn(there) || !os.SameFile(held, there) {
		return errNotHeld
	}
	return nil
}

// intact is asked before what a scan of the layout found is used: a scan reads by name, and what it says of another
// directory says nothing about the revision. While the held directory has
// its name nobody but root and the server's user can have given the name to
// another in between (namesAreSafe), and one that was removed does not come
// back.
func (l *layout) intact() error {
	if err := l.named(); err != nil {
		return scanLayout(inTemp, err)
	}
	return nil
}

// remove removes the layout, and then its record, which stays while the
// layout does. The layout is held until it is gone, so that no sweep meets
// it half removed; what cannot be removed is left to a later one. A
// directory that took its name is not touched.
func (l *layout) remove() {
	if l.root != nil {
		_ = l.root.Close()
	}
	err := l.named()
	ours := err == nil
	if ours {
		err = removeScanDir(l.dir)
	}
	l.unlock()
	_ = l.held.Close()
	if ours && err != nil && lockIsAFile {
		// The lock's file was open and could not go. Without the lock
		// nothing else is removed: the file, which the system keeps for
		// whoever has it open now, and then the directory if it is empty.
		err = removeEmpty(l.dir)
	}
	if err == nil || errors.Is(err, errNotHeld) {
		_ = os.Remove(l.record)
	}
}

// sweep removes the layouts that were left: those a record names, that are
// directories of the server's user, and whose lock is free. It goes with
// the process that held it. It ends with ctx, and waits no longer than a
// check does, whatever the number of the records.
func (p scanPlace) sweep(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, ownLockWait)
	defer cancel()
	entries, err := os.ReadDir(p.records)
	if err != nil {
		return
	}
	for _, e := range entries {
		if ctx.Err() != nil {
			return // the next sweep goes on
		}
		// Removed after the lock of the records is free again: checks that
		// make theirs do not wait for it.
		if l := p.left(ctx, e); l != nil {
			l.remove()
		}
	}
}

// left decides about one record. It returns the layout, held, when that was
// left, and removes a record that tells of nothing.
func (p scanPlace) left(ctx context.Context, e fs.DirEntry) *layout {
	half := strings.HasPrefix(e.Name(), "."+scanDirPrefix)
	if !half && !isScanDir(e.Name()) {
		return nil
	}
	release, err := dirlock.Lock(ctx, p.records, scanLockFile)
	if err != nil {
		return nil
	}
	defer release()
	record := filepath.Join(p.records, e.Name())
	info, err := os.Lstat(record)
	if err != nil || !info.Mode().IsRegular() {
		return nil
	}
	old := time.Since(info.ModTime()) > abandonedAfter
	if half {
		// A record that was being written (keyfile.Create).
		if old {
			_ = os.Remove(record)
		}
		return nil
	}
	raw, err := os.ReadFile(record)
	if err != nil {
		return nil
	}
	at := strings.TrimSuffix(string(raw), "\n")
	if !filepath.IsAbs(at) {
		_ = os.Remove(record)
		return nil
	}
	dir := filepath.Join(at, e.Name())
	there, err := os.Lstat(dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		// Gone with a temporary space that was cleared, or in one that
		// another server has for itself.
		if old {
			_ = os.Remove(record)
		}
		return nil
	case err != nil:
		return nil
	case !there.IsDir() || !isOwn(there):
		// Another took the name after the server's was gone.
		_ = os.Remove(record)
		return nil
	}
	try, stop := context.WithTimeout(ctx, leftLockWait)
	defer stop()
	l, err := hold(try, dir, record)
	if err != nil {
		return nil // in use, or the name was taken: the next sweep sees
	}
	return l
}

// scanLayout is the refusal when files cannot be laid out to be scanned:
// the scan could not be done, whatever the reason, a full temporary space
// among them. where is inTemp or inRecords.
func scanLayout(where string, err error) error {
	return fmt.Errorf("%w: the files could not be laid out %s: %s", ErrScanner, where, cause(err))
}

// notLaidOut is scanLayout where there was waiting: a check that is out of
// time says so, as it does when gitleaks is (scan).
func notLaidOut(ctx context.Context, where string, err error) error {
	failed := scanLayout(where, err)
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return telemetry.WithCode(failed, telemetry.CodeScanTimeout)
	}
	return failed
}

// cause is what the system said, without the paths the errors around it
// carry.
func cause(err error) string {
	var number syscall.Errno
	switch {
	case errors.As(err, &number):
		return number.Error()
	case errors.Is(err, context.Canceled):
		return "it was cancelled"
	case errors.Is(err, context.DeadlineExceeded):
		return "its time was up"
	case errors.Is(err, dirlock.ErrBusy):
		return "another process holds its lock"
	case errors.Is(err, keyfile.ErrExists):
		return "the name is taken"
	case errors.Is(err, errNotHeld):
		return errNotHeld.Error()
	case errors.Is(err, io.ErrShortWrite):
		return io.ErrShortWrite.Error()
	}
	return "it is not usable: look at its owner and mode"
}
