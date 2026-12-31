package configrepo

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
)

// tempPlace gives the test a temporary directory of its own, as the server
// would be given one, and returns it as the system names it.
func tempPlace(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	dir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", dir)
	return dir
}

// listed lists a directory. None there is none in it.
func listed(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	out := []string{}
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out
}

// nothingLeft fails when a check left anything of what it laid out, or of
// what it noted about it.
func nothingLeft(t *testing.T, s *Store, temp string) {
	t.Helper()
	if left := listed(t, temp); len(left) != 0 {
		t.Errorf("left in the temporary directory: %v", left)
	}
	if left := listed(t, filepath.Join(s.root, "scanner")); len(left) != 0 {
		t.Errorf("left beside the scanner's files: %v", left)
	}
}

// What is written only to be scanned goes to a directory of its own in the
// temporary directory, and never beside the repositories: the self-test of
// the start and both passes of a check, an upload's and a rollback's
// alike. Nobody but the server's user can read it.
func TestTheScanIsLaidOutInAPrivateTemporaryDirectory(t *testing.T) {
	temp := tempPlace(t)
	var scanned []string
	inner := &fakeScanner{}
	scan := scannerFunc(func(dir string) ([]finding, error) {
		real, err := filepath.EvalSymlinks(dir)
		if err != nil {
			t.Error(err)
			return nil, err
		}
		rel, err := filepath.Rel(temp, real)
		if err != nil || strings.HasPrefix(rel, "..") {
			t.Errorf("scanned %s, which is not in the temporary directory", dir)
			return inner.scan(context.Background(), dir, "")
		}
		own, _, _ := strings.Cut(rel, string(filepath.Separator))
		scanned = append(scanned, own)
		err = filepath.WalkDir(filepath.Join(temp, own), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			want := fs.FileMode(0o600)
			if d.IsDir() {
				want = 0o700
			}
			if info.Mode().Perm() != want || info.Mode()&fs.ModeSymlink != 0 {
				t.Errorf("%s has the mode %v", path, info.Mode())
			}
			return nil
		})
		if err != nil {
			t.Error(err)
		}
		return inner.scan(context.Background(), dir, "")
	})
	s, c := newStoreWith(t, scan), newClient(t)
	if len(scanned) != 2 || scanned[0] != scanned[1] {
		t.Fatalf("the self-test scanned in %v", scanned)
	}
	nothingLeft(t, s, temp)
	c.revision(map[string]string{"a/b/c.txt": "one\n", "d.txt": "two\n"})
	first := publish(t, s, c, "")
	c.revision(basic)
	second := publish(t, s, c, first.Commit)
	if _, err := s.Restore(context.Background(), testKey, second.Commit, first.Commit, "back"); err != nil {
		t.Fatal(err)
	}
	nothingLeft(t, s, temp)
	// Two passes each: the self-test, two uploads, a rollback.
	if len(scanned) != 8 {
		t.Fatalf("scanned in %v", scanned)
	}
	// Each has a name of its own, that nobody can know before.
	own := slices.Clone(scanned)
	slices.Sort(own)
	if own = slices.Compact(own); len(own) != 4 {
		t.Fatalf("four layouts were in %v", own)
	}
	for _, name := range own {
		if !isScanDir(name) {
			t.Errorf("the name %q is not of the server's form", name)
		}
	}
}

// Whatever way a check ends, what it laid out is removed.
func TestTheScanLeavesNothingOnEveryWayOut(t *testing.T) {
	stopped := errors.New("stopped here")
	for name, tt := range map[string]struct {
		files map[string]string
		scan  func(cancel context.CancelFunc) error
		ends  func(err error) bool
	}{
		"accepted":                   {basic, nil, func(err error) bool { return err == nil }},
		"a secret":                   {map[string]string{"a.txt": fakeMarker + "x\n"}, nil, isRejected},
		"a rule of the content":      {map[string]string{"a.txt": "/Users/someone/x\n"}, nil, isRejected},
		"a manifest that says other": {map[string]string{"a.txt": "a\n", ManifestPath: "{}"}, nil, isRejected},
		"the scan fails":             {basic, func(context.CancelFunc) error { return ErrScanner }, func(err error) bool { return errors.Is(err, ErrScanner) }},
		"the request is cancelled": {basic, func(cancel context.CancelFunc) error { cancel(); return context.Canceled },
			func(err error) bool { return errors.Is(err, context.Canceled) }},
		"the time is over": {basic, func(context.CancelFunc) error { return context.DeadlineExceeded },
			func(err error) bool { return errors.Is(err, context.DeadlineExceeded) }},
		"the scanner panics": {basic, func(context.CancelFunc) error { panic(stopped) }, func(err error) bool { return errors.Is(err, stopped) }},
	} {
		t.Run(name, func(t *testing.T) {
			temp := tempPlace(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			inner, opened, seen := &fakeScanner{}, false, 0
			s, c := newStoreWith(t, scannerFunc(func(dir string) ([]finding, error) {
				if opened {
					seen++
					if len(listed(t, temp)) != 1 {
						t.Errorf("while a check runs the temporary directory holds %v", listed(t, temp))
					}
					if tt.scan != nil {
						if err := tt.scan(cancel); err != nil {
							return nil, err
						}
					}
				}
				return inner.scan(ctx, dir, "")
			})), newClient(t)
			opened = true
			c.revision(tt.files)
			raw := c.bundle("")
			err := func() (err error) {
				defer func() {
					if p, ok := recover().(error); ok {
						err = p
					}
				}()
				_, err = s.Receive(ctx, testKey, "", bytes.NewReader(raw))
				return err
			}()
			if !tt.ends(err) {
				t.Fatalf("ended with %v", err)
			}
			if seen == 0 {
				t.Fatal("nothing was scanned")
			}
			nothingLeft(t, s, temp)
		})
	}
}

func isRejected(err error) bool {
	var refused *RejectedError
	return errors.As(err, &refused)
}

// A temporary space that is full, or cannot be written to, refuses the
// upload as a scan that could not be done does (503, scan.failed), whichever
// file does not fit: nothing is accepted unscanned, and nothing is said to
// be wrong with the content.
func TestAFullTemporarySpaceRefuses(t *testing.T) {
	temp := tempPlace(t)
	inner := &fakeScanner{}
	s, c := newStoreWith(t, inner), newClient(t)
	commit := c.revision(basic)
	raw := c.bundle("")
	defer func() { layScanFile = (*os.Root).WriteFile }()
	refused := func(t *testing.T, scans int) {
		t.Helper()
		calls := inner.calls
		_, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(raw))
		if !errors.Is(err, ErrScanner) || isRejected(err) || telemetry.Class(err) != telemetry.CodeScanFailed {
			t.Fatalf("got %v (%s), want ErrScanner", err, telemetry.Class(err))
		}
		if strings.Contains(err.Error(), "settings.json") || strings.Contains(err.Error(), temp) {
			t.Fatalf("the error names the file: %v", err)
		}
		if inner.calls != calls+scans {
			t.Fatal("a layout that is not whole was scanned")
		}
		if _, err := s.Staged(testKey, commit); !errors.Is(err, ErrUnknownCommit) {
			t.Fatalf("the commit waits although it was not scanned: %v", err)
		}
		if left := listed(t, s.stagingDir(testKey)); len(left) != 0 {
			t.Fatalf("left in staging: %v", left)
		}
	}
	// The rules, the three files (two and the manifest) and the commit under
	// neutral names, which are scanned then, and the three files under
	// their own.
	const neutral = 1 + 3 + 1
	const writes = neutral + 3
	for at := range writes {
		// Nothing fits any more; or this file does not and the smaller ones
		// after it do.
		for _, last := range []int{writes, at + 1} {
			n := 0
			layScanFile = func(root *os.Root, name string, data []byte, mode fs.FileMode) error {
				if n++; n > at && n <= last {
					// What a full disk leaves: the beginning.
					_ = root.WriteFile(name, data[:len(data)/2], mode)
					return &fs.PathError{Op: "write", Path: name, Err: syscall.ENOSPC}
				}
				return root.WriteFile(name, data, mode)
			}
			refused(t, at/neutral)
			layScanFile = (*os.Root).WriteFile
			nothingLeft(t, s, temp)
		}
	}
	// A directory does not fit (no inode is left): the one of the neutral
	// names, then each file's own.
	defer func() { layScanDir = (*os.Root).MkdirAll }()
	for at := range 1 + 3 {
		n, after := 0, 0
		layScanDir = func(root *os.Root, name string, mode fs.FileMode) error {
			if n++; n > at {
				return &fs.PathError{Op: "mkdir", Path: name, Err: syscall.ENOSPC}
			}
			return root.MkdirAll(name, mode)
		}
		layScanFile = func(root *os.Root, name string, data []byte, mode fs.FileMode) error {
			if n > at {
				after++
			}
			return root.WriteFile(name, data, mode)
		}
		refused(t, min(at, 1))
		layScanDir, layScanFile = (*os.Root).MkdirAll, (*os.Root).WriteFile
		if n <= at || after != 0 {
			t.Fatalf("directory %d: %d were made, and %d files written after the one that failed", at, n, after)
		}
		nothingLeft(t, s, temp)
	}
	// The directory itself cannot be made.
	if os.Geteuid() != 0 {
		if err := os.Chmod(temp, 0o500); err != nil {
			t.Fatal(err)
		}
		refused(t, 0)
		if err := os.Chmod(temp, 0o700); err != nil {
			t.Fatal(err)
		}
		nothingLeft(t, s, temp)
	}
	// With room again the same upload is accepted.
	if _, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(raw)); err != nil {
		t.Fatal(err)
	}
}

// The same on a temporary space that is really full. Run where TMPDIR is a
// file system smaller than the revision (AEOS_TEST_SMALL_TMP=1): the
// evidence of P1-003J has the command.
func TestAReallyFullTemporarySpaceRefuses(t *testing.T) {
	if os.Getenv("AEOS_TEST_SMALL_TMP") == "" {
		t.Skip("needs a TMPDIR smaller than 2 MiB: set AEOS_TEST_SMALL_TMP")
	}
	small := os.TempDir()
	t.Setenv("TMPDIR", os.Getenv("AEOS_TEST_LARGE_TMP"))
	s, c := newRealStore(t), newClient(t)
	place, err := newScanPlace(small, filepath.Join(s.root, "scanner"))
	if err != nil {
		t.Fatal(err)
	}
	scansIn(s, place)
	files := map[string]string{}
	for i := range 8 {
		files["f"+string(rune('a'+i))+".txt"] = strings.Repeat("x y z\n", 80<<10)
	}
	c.revision(files)
	_, err = s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle("")))
	if !errors.Is(err, ErrScanner) || telemetry.Class(err) != telemetry.CodeScanFailed {
		t.Fatalf("got %v", err)
	}
	t.Log(err)
	nothingLeftOf(t, small)
	c = newClient(t)
	c.revision(basic)
	if _, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle(""))); err != nil {
		t.Fatalf("a revision that fits: %v", err)
	}
	nothingLeftOf(t, small)
}

func nothingLeftOf(t *testing.T, temp string) {
	t.Helper()
	for _, name := range listed(t, temp) {
		if isScanDir(name) {
			t.Errorf("left in the temporary directory: %s", name)
		}
	}
}

// killedInAScan runs a server of its own on root (this test binary), has
// it check raw, and kills it when the files are laid out. It returns the
// directory they are in.
func killedInAScan(t *testing.T, root string, raw []byte) string {
	t.Helper()
	bundle := filepath.Join(t.TempDir(), "bundle")
	if err := os.WriteFile(bundle, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestHelperServerInAScan$")
	cmd.Env = append(os.Environ(), "AEOS_TEST_SCAN_ROOT="+root, "AEOS_TEST_SCAN_BUNDLE="+bundle)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(out).ReadString('\n')
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	dir, ok := strings.CutPrefix(strings.TrimSpace(line), "scanning ")
	if err != nil || !ok {
		t.Fatalf("the server said %q, %v", line, err)
	}
	return filepath.Dir(dir)
}

func TestHelperServerInAScan(t *testing.T) {
	root := os.Getenv("AEOS_TEST_SCAN_ROOT")
	if root == "" {
		t.Skip("run by the tests of what a killed server leaves")
	}
	g, err := findGit()
	if err != nil {
		t.Fatal(err)
	}
	inner, opened := &fakeScanner{}, false
	s, err := open(context.Background(), root, g, scannerFunc(func(dir string) ([]finding, error) {
		if opened {
			_, _ = os.Stdout.WriteString("scanning " + dir + "\n")
			time.Sleep(time.Minute)
		}
		return inner.scan(context.Background(), dir, "")
	}))
	if err != nil {
		t.Fatal(err)
	}
	opened = true
	raw, err := os.ReadFile(os.Getenv("AEOS_TEST_SCAN_BUNDLE"))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = s.Receive(context.Background(), testKey, "", bytes.NewReader(raw))
}

// A server that was killed in a scan leaves the files. The next start on
// the same store removes them, also when it is given another temporary
// directory, and before the self-test needs the room.
func TestAStartRemovesWhatAKilledServerLaidOut(t *testing.T) {
	temp := tempPlace(t)
	root := t.TempDir()
	if err := prepareRoot(root); err != nil {
		t.Fatal(err)
	}
	c := newClient(t)
	c.revision(basic)
	dir := killedInAScan(t, root, c.bundle(""))
	if got, err := filepath.EvalSymlinks(filepath.Dir(dir)); err != nil || got != temp {
		t.Fatalf("the killed server laid its files out in %s", dir)
	}
	if left := listed(t, temp); len(left) != 1 || len(listed(t, dir)) == 0 {
		t.Fatalf("the killed server left %v", left)
	}
	tempPlace(t) // another
	g, err := findGit()
	if err != nil {
		t.Fatal(err)
	}
	inner := &fakeScanner{}
	s, err := open(context.Background(), root, g, scannerFunc(func(d string) ([]finding, error) {
		if left := listed(t, temp); len(left) != 0 {
			t.Errorf("still there when the self-test runs: %v", left)
		}
		return inner.scan(context.Background(), d, "")
	}))
	if err != nil {
		t.Fatal(err)
	}
	nothingLeft(t, s, temp)
}

// A start removes nothing the server did not make, and nothing a server
// that still runs is scanning.
func TestAStartTouchesNothingElse(t *testing.T) {
	temp := tempPlace(t)
	first := newStore(t)
	l, err := first.scans.make(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	live := l.dir
	keep := filepath.Join(live, "being-scanned")
	mustWrite(t, keep, "x")

	// Of the form, but in no record: of another server.
	other := filepath.Join(temp, scanDirPrefix+strings.Repeat("a", 32))
	// Named by a record, and not a directory of the server's: a link.
	elsewhere := t.TempDir()
	mustWrite(t, filepath.Join(elsewhere, "precious"), "x")
	link := scanDirPrefix + strings.Repeat("b", 32)
	if err := os.Symlink(elsewhere, filepath.Join(temp, link)); err != nil {
		t.Fatal(err)
	}
	// A file where a record says a directory was.
	file := scanDirPrefix + strings.Repeat("c", 32)
	mustWrite(t, filepath.Join(temp, file), "x")
	mine := filepath.Join(temp, "mine")
	// Where a record that is not absolute would lead from here.
	t.Chdir(t.TempDir())
	relative := scanDirPrefix + strings.Repeat("d", 32)
	here, err := filepath.Abs(filepath.Join("relative", relative))
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{other, mine, here} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		mustWrite(t, filepath.Join(dir, "x"), "x")
	}
	records := filepath.Join(first.root, "scanner")
	mustWrite(t, filepath.Join(records, link), temp+"\n")
	mustWrite(t, filepath.Join(records, file), temp+"\n")
	// Records that say what no server wrote.
	mustWrite(t, filepath.Join(records, "mine"), temp+"\n")
	mustWrite(t, filepath.Join(records, relative), "relative\n")
	mustWrite(t, filepath.Join(records, scanDirPrefix+strings.Repeat("e", 32)), "")

	if _, err := open(context.Background(), first.root, first.git, &fakeScanner{}); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{keep, filepath.Join(other, "x"), filepath.Join(mine, "x"), filepath.Join(here, "x"), filepath.Join(elsewhere, "precious"),
		filepath.Join(temp, link), filepath.Join(temp, file), filepath.Join(records, "mine"), filepath.Join(records, filepath.Base(live))} {
		if _, err := os.Lstat(path); err != nil {
			t.Errorf("a start removed what was not its own: %v", err)
		}
	}
	// What a record tells of was another's: the record is of no use.
	for _, name := range []string{link, file} {
		if _, err := os.Lstat(filepath.Join(records, name)); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("the record of what is not a layout stays: %v", err)
		}
	}
	l.remove()
	if _, err := os.Lstat(live); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the layout stays after its removal: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(records, filepath.Base(live))); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("its record stays: %v", err)
	}
}

// What another server on the same store left is removed while this one
// runs too, with staging, and not only by a start.
func TestTheSweepRemovesAnAbandonedLayout(t *testing.T) {
	temp := tempPlace(t)
	s, c := newStore(t), newClient(t)
	c.revision(basic)
	killedInAScan(t, s.root, c.bundle(""))
	if left := listed(t, temp); len(left) != 1 {
		t.Fatalf("the killed server left %v", left)
	}
	// The upload that is due brings the sweep and does not wait for it.
	abandoned, release := listed(t, temp)[0], make(chan bool)
	removeScanDir = func(dir string) error {
		if filepath.Base(dir) == abandoned {
			<-release
		}
		return os.RemoveAll(dir)
	}
	s.lastSweep = s.now().Add(-sweepEvery)
	raw, done := c.bundle(""), make(chan error, 1)
	go func() {
		_, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(raw))
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(20 * time.Second):
		t.Error("an upload waits for the sweep")
	}
	if left := listed(t, temp); !slices.Equal(left, []string{abandoned}) {
		t.Errorf("while the sweep removes the layout the temporary directory holds %v", left)
	}
	close(release)
	s.sweeping.Wait()
	removeScanDir = os.RemoveAll
	nothingLeft(t, s, temp)
}

// A record stays as long as what it tells of may be there: while the
// layout could not be removed, and while a check may be about to make it.
func TestARecordStaysAsLongAsItMayBeNeeded(t *testing.T) {
	temp := tempPlace(t)
	s := newStore(t)
	records := filepath.Join(s.root, "scanner")
	// A request lasts seven minutes at the most (answerTimeout of the
	// control plane): a record of ten may be one's that another server is
	// ending.
	young, old := scanDirPrefix+strings.Repeat("1", 32), scanDirPrefix+strings.Repeat("2", 32)
	long := time.Now().Add(-abandonedAfter - time.Minute)
	for _, name := range []string{young, old, "." + young + ".123", "." + old + ".123"} {
		mustWrite(t, filepath.Join(records, name), temp+"\n")
		at := time.Now().Add(-10 * time.Minute)
		if strings.Contains(name, old) {
			at = long
		}
		if err := os.Chtimes(filepath.Join(records, name), at, at); err != nil {
			t.Fatal(err)
		}
	}
	s.scans.sweep(context.Background())
	if left := listed(t, records); !slices.Equal(left, []string{"." + young + ".123", young}) {
		t.Fatalf("the records left are %v", left)
	}
	for _, name := range listed(t, records) {
		if err := os.Remove(filepath.Join(records, name)); err != nil {
			t.Fatal(err)
		}
	}
	if os.Geteuid() == 0 {
		return // nothing is unremovable to root
	}
	l, err := s.scans.make(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	stuck := filepath.Join(l.dir, "stuck")
	if err := os.Mkdir(stuck, 0o700); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(stuck, "x"), "x")
	if err := os.Chmod(stuck, 0o500); err != nil {
		t.Fatal(err)
	}
	l.remove()
	if left := listed(t, records); len(left) != 1 {
		t.Errorf("a layout that could not be removed has the records %v", left)
	}
	if err := os.Chmod(stuck, 0o700); err != nil {
		t.Fatal(err)
	}
	s.scans.sweep(context.Background())
	nothingLeft(t, s, temp)
}

// A temporary directory given through a link is the one it led to at the
// start, wherever the link leads later.
func TestALinkToTheTemporaryDirectoryIsReadOnce(t *testing.T) {
	temp, link := tempPlace(t), filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(temp, link); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", link)
	s := newStore(t)
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), link); err != nil {
		t.Fatal(err)
	}
	l, err := s.scans.make(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer l.remove()
	if filepath.Dir(l.dir) != temp {
		t.Fatalf("laid out in %s", l.dir)
	}
}

func mustWrite(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

// Where somebody else could put another directory in the place of the
// server's, clean files could be scanned instead of the revision's: the
// store does not open there.
func TestOpenRefusesATemporaryDirectoryOthersCanChange(t *testing.T) {
	for name, tt := range map[string]struct {
		mode  fs.FileMode
		opens bool
	}{
		"the owner's alone":           {0o700, true},
		"readable by all":             {0o755, true},
		"open to all, sticky":         {0o777 | fs.ModeSticky, true},
		"open to all":                 {0o777, false},
		"open to the group":           {0o770, false},
		"open to others and no group": {0o702, false},
	} {
		t.Run(name, func(t *testing.T) {
			temp := tempPlace(t)
			if err := os.Chmod(temp, tt.mode); err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			if err := prepareRoot(root); err != nil {
				t.Fatal(err)
			}
			g, err := findGit()
			if err != nil {
				t.Fatal(err)
			}
			_, err = open(context.Background(), root, g, &fakeScanner{})
			if (err == nil) != tt.opens {
				t.Fatalf("open: %v", err)
			}
		})
	}
	t.Run("not there", func(t *testing.T) {
		t.Setenv("TMPDIR", filepath.Join(tempPlace(t), "missing"))
		root := t.TempDir()
		if err := prepareRoot(root); err != nil {
			t.Fatal(err)
		}
		if _, err := open(context.Background(), root, git{}, &fakeScanner{}); err == nil {
			t.Fatal("the store opened without a temporary directory")
		}
	})
}

// What the self-test found counts only if it was found in the place itself,
// as in a check.
func TestTheSelfTestLooksAtItsPlaceAgain(t *testing.T) {
	tempPlace(t)
	root := t.TempDir()
	if err := prepareRoot(root); err != nil {
		t.Fatal(err)
	}
	g, err := findGit()
	if err != nil {
		t.Fatal(err)
	}
	inner, scans := &fakeScanner{}, 0
	_, err = open(context.Background(), root, g, scannerFunc(func(dir string) ([]finding, error) {
		found, err := inner.scan(context.Background(), dir, "")
		if scans++; scans == 2 {
			own := filepath.Dir(dir)
			if err := os.RemoveAll(own); err != nil {
				t.Error(err)
			}
			if err := os.Mkdir(own, 0o700); err != nil {
				t.Error(err)
			}
		}
		return found, err
	}))
	if scans != 2 || !errors.Is(err, ErrScanner) {
		t.Errorf("after %d scans the store opened with %v", scans, err)
	}
}

// The place is decided once, at the start, and made absolute: gitleaks is
// run from a directory of its own, and the self-test spoke for this place.
func TestTheTemporaryDirectoryIsDecidedAtTheStart(t *testing.T) {
	temp := tempPlace(t)
	t.Chdir(filepath.Dir(temp))
	t.Setenv("TMPDIR", filepath.Base(temp))
	inner := &fakeScanner{}
	var scanned []string
	s, c := newStoreWith(t, scannerFunc(func(dir string) ([]finding, error) {
		scanned = append(scanned, dir)
		if real, err := filepath.EvalSymlinks(dir); err != nil || !filepath.IsAbs(dir) || !strings.HasPrefix(real, temp+string(filepath.Separator)) {
			t.Errorf("scanned %s, %v", dir, err)
		}
		return inner.scan(context.Background(), dir, "")
	})), newClient(t)
	tempPlace(t) // another, too late
	c.revision(basic)
	if _, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle(""))); err != nil {
		t.Fatal(err)
	}
	if len(scanned) != 4 {
		t.Errorf("scanned %v", scanned)
	}
	nothingLeft(t, s, temp)
}

// gitleaks skips files by their path (node_modules/ and others): a temporary
// directory under such a name would switch the scan off. The self-test
// runs in the same place, so the store does not open.
func TestTheSelfTestSpeaksForThePlaceOfTheScan(t *testing.T) {
	temp := filepath.Join(tempPlace(t), "node_modules")
	if err := os.Mkdir(temp, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", temp)
	if _, err := Open(context.Background(), t.TempDir()); err == nil || !strings.Contains(err.Error(), "did not come to the end of every test file") {
		t.Fatalf("the store opened where gitleaks looks at nothing: %v", err)
	}
}
