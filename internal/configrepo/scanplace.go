package configrepo

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/dirlock"
	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
)

const (
	// scanDirPrefix begins the name of every directory a scan is laid out
	// in. The rest is random.
	scanDirPrefix = "aeos-scan-"
	// scanLockFile is the file dirlock keeps in the directory where a
	// directory cannot be locked itself (Windows).
	scanLockFile = "lock"
	// ownLockWait and leftLockWait are how long the lock of a layout is
	// tried: of a new one, which nobody else wants, for as long as a busy
	// machine may need to run the few steps; of one that was found, only
	// to see that it is held, and so in use.
	ownLockWait  = 10 * time.Second
	leftLockWait = 100 * time.Millisecond
	// abandonedAfter is how old something is before it is not of a check
	// in progress: longer than any request lasts.
	abandonedAfter = 15 * time.Minute
)

var scanDirName = regexp.MustCompile(`^` + scanDirPrefix + `[0-9a-f]{32}$`)

func isScanDir(name string) bool { return scanDirName.MatchString(name) }

// layScanFile writes one file of a layout. Tests put their own here, to
// have the space be full; nothing else sets it.
var layScanFile = os.WriteFile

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
		return scanPlace{}, fmt.Errorf("configrepo: the temporary directory (TMPDIR): %w", err)
	}
	info, err := os.Stat(dir)
	if err != nil {
		return scanPlace{}, fmt.Errorf("configrepo: the temporary directory (TMPDIR): %w", err)
	}
	if !info.IsDir() {
		return scanPlace{}, errors.New("configrepo: the temporary directory (TMPDIR) is not a directory")
	}
	if !namesAreSafe(info) {
		return scanPlace{}, errors.New("configrepo: others can rename what is in the temporary directory (TMPDIR): it must be the server's user's or root's, and writable by the owner only or sticky")
	}
	return scanPlace{dir: dir, records: records}, nil
}

// make makes the directory of one layout. remove removes it, and must be
// called on every way out; what it cannot remove a later sweep does.
func (p scanPlace) make() (dir string, remove func(), err error) {
	raw := make([]byte, 16)
	_, _ = rand.Read(raw)
	name := scanDirPrefix + hex.EncodeToString(raw)
	dir, record := filepath.Join(p.dir, name), filepath.Join(p.records, name)
	// The record first: a directory no record tells of would stay.
	if err := keyfile.Create(record, []byte(p.dir+"\n")); err != nil {
		return "", nil, scanLayout(err)
	}
	// Mkdir takes nothing that is there already, a link included.
	if err := os.Mkdir(dir, 0o700); err != nil {
		_ = os.Remove(record)
		return "", nil, scanLayout(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), ownLockWait)
	defer cancel()
	unlock, err := dirlock.Lock(ctx, dir, scanLockFile)
	if err != nil {
		p.forget(dir, record)
		return "", nil, scanLayout(err)
	}
	return dir, func() {
		_ = os.RemoveAll(dir) // held, so that no sweep meets it half removed
		unlock()
		p.forget(dir, record) // where the lock was a file in it
	}, nil
}

// forget removes a layout and then its record, which stays while the
// layout does.
func (p scanPlace) forget(dir, record string) {
	if os.RemoveAll(dir) == nil {
		_ = os.Remove(record)
	}
}

// sweep removes the layouts that were left: those a record names, that are
// directories of the server's user, and whose lock is free. It goes with
// the process that held it.
func (p scanPlace) sweep() {
	entries, err := os.ReadDir(p.records)
	if err != nil {
		return
	}
	for _, e := range entries {
		record := filepath.Join(p.records, e.Name())
		info, err := e.Info()
		if err != nil {
			continue
		}
		old := time.Since(info.ModTime()) > abandonedAfter
		if !isScanDir(e.Name()) {
			// A record that was being written (keyfile.Create).
			if old && strings.HasPrefix(e.Name(), "."+scanDirPrefix) {
				_ = os.Remove(record)
			}
			continue
		}
		raw, err := os.ReadFile(record)
		if err != nil {
			continue
		}
		at := strings.TrimSuffix(string(raw), "\n")
		if !filepath.IsAbs(at) {
			_ = os.Remove(record)
			continue
		}
		dir := filepath.Join(at, e.Name())
		there, err := os.Lstat(dir)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			// Gone with a temporary space that was cleared, or about to be
			// made by a check that has just begun.
			if old {
				_ = os.Remove(record)
			}
			continue
		case err != nil:
			continue
		case !there.IsDir() || !isOwn(there):
			// Another took the name after the server's was gone.
			_ = os.Remove(record)
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), leftLockWait)
		unlock, err := dirlock.Lock(ctx, dir, scanLockFile)
		cancel()
		if err != nil {
			continue // in use
		}
		_ = os.RemoveAll(dir)
		unlock()
		p.forget(dir, record)
	}
}

// scanLayout is the refusal when files cannot be laid out to be scanned:
// the scan could not be done, whatever the reason, a full temporary space
// among them. It repeats what the system said and not the path, which may
// be one of the revision's.
func scanLayout(err error) error {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		err = pe.Err
	}
	return fmt.Errorf("%w: the files could not be laid out (%v)", ErrScanner, err)
}
