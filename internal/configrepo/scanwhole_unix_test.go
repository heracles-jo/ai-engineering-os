//go:build unix

package configrepo

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"bytes"
	"context"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
)

// A gitleaks that may not open the files it is given says nothing of it and
// ends as if all were clean. That is a scan that failed: nothing is accepted
// but what was scanned whole, and a secret never.
func TestAGitleaksWithTooFewDescriptorsHidesNothing(t *testing.T) {
	t.Parallel()
	s := newRealStore(t)
	g := s.scanner.(*gitleaks)
	real := g.path
	left := 0 // how often gitleaks ended well without a file
	s.scanner = &silent{g, &left}
	files := map[string]string{}
	for i := range 120 {
		files[fmt.Sprintf("d%d/f%d.txt", i%20, i)] = "nothing\n"
	}
	// How many are too few differs between systems, and whether gitleaks
	// says so itself is chance: until it has said nothing at least once.
	for try := 0; try < 2 || left == 0 && try < 60; try++ {
		descriptors := []int{16, 24, 13, 10}[try%4]
		few := filepath.Join(t.TempDir(), "gitleaks")
		if err := os.WriteFile(few, fmt.Appendf(nil, "#!/bin/sh\nulimit -n %d\nexec '%s' \"$@\"\n", descriptors, real), 0o755); err != nil {
			t.Fatal(err)
		}
		g.path = few
		// Another commit each time: one that was scanned whole may wait.
		files["d0/f0.txt"] = fmt.Sprintf("try %d\n", try)
		commit, err := receive(t, s, files)
		t.Logf("%d descriptors: %v", descriptors, err)
		if err != nil {
			if telemetry.Class(err) != telemetry.CodeScanFailed {
				t.Errorf("%d descriptors: got %v", descriptors, err)
			}
			if _, err := s.Staged(testKey, commit); !errors.Is(err, ErrUnknownCommit) {
				t.Errorf("%d descriptors: the commit waits: %v", descriptors, err)
			}
		}
		for path, secret := range map[string]string{
			"secret.txt": "token = \"" + fakeToken() + "\"\n",
			// Found by its name only, and in a directory gitleaks passes over.
			"node_modules/secret.yaml": k8sSecret,
		} {
			files[path] = secret
			if _, err := receive(t, s, files); err == nil {
				t.Errorf("%d descriptors: the secret in %s was accepted", descriptors, path)
			}
			delete(files, path)
		}
	}
	if left == 0 {
		t.Error("gitleaks never left a file out")
	}
	g.path = real
	if _, err := receive(t, s, files); err != nil {
		t.Errorf("with as many as it wants: %v", err)
	}
}

// silent counts the scans that ended well without the end of every file.
type silent struct {
	*gitleaks
	left *int
}

func (s *silent) scan(ctx context.Context, dir, rules string) ([]finding, error) {
	found, err := s.gitleaks.scan(ctx, dir, rules)
	files, ends := 0, 0
	_ = filepath.WalkDir(dir, func(_ string, d os.DirEntry, _ error) error {
		if d != nil && d.Type().IsRegular() {
			files++
		}
		return nil
	})
	for _, f := range found {
		if f.Rule == endRule {
			ends++
		}
	}
	if err == nil && ends < files {
		*s.left++
	}
	return found, err
}

// The same without chance: copies that gitleaks may not read. It says
// nothing of them and ends as if all were clean. That the content was read
// under another name does not help the rules that look at the file's own.
func TestAFileGitleaksMayNotReadIsNotAccepted(t *testing.T) {
	t.Parallel()
	if os.Getuid() == 0 {
		t.Skip("root reads every file")
	}
	for name, tt := range map[string]struct{ copies, path, content string }{
		"no copy":                         {"*", "a.txt", "token = \"" + fakeToken() + "\"\n"},
		"no copy that has the name of it": {"*.yaml", "a.yaml", k8sSecret},
		"nor of one it passes over":       {"*.yaml", "node_modules/a.yaml", k8sSecret},
	} {
		t.Run(name, func(t *testing.T) {
			s := newRealStore(t)
			g := s.scanner.(*gitleaks)
			blind := filepath.Join(t.TempDir(), "gitleaks")
			if err := os.WriteFile(blind, fmt.Appendf(nil, "#!/bin/sh\nPATH=/usr/bin:/bin\nfor dir; do :; done\nfind \"$dir\" -type f -name '%s' -exec chmod 000 {} +\nexec '%s' \"$@\"\n", tt.copies, g.path), 0o755); err != nil {
				t.Fatal(err)
			}
			g.path = blind
			if _, err := receive(t, s, map[string]string{tt.path: tt.content}); err == nil {
				t.Error("accepted, with the secret in it")
			} else if !errors.Is(err, ErrScanner) {
				t.Errorf("got %v", err)
			}
		})
	}
}

// When gitleaks cannot be asked what it passes over nothing is taken for
// passed over, and the scan could not be done.
func TestAFailedQuestionFailsTheScan(t *testing.T) {
	t.Parallel()
	s := newRealStore(t)
	g := s.scanner.(*gitleaks)
	real := g.path
	// What it says of files; $dir is the directory it is given.
	passed := func(files ...string) string {
		return "for dir; do :; done; for f in \"" + strings.Join(files, "\" \"") + "\"; do echo \"11:36AM DBG skipping file: global allowlist path=$f\" >&2; done"
	}
	both := []string{"$dir/000000-00-a.svg", "$dir/000001-00.svg"}
	for name, c := range map[string]struct{ instead, says string }{
		"it is as it was":      {passed(both...), ""},
		"it fails":             {"exit 1", "did not finish"},
		"it says nothing":      {"exec '" + real + "' \"$@\" 2>/dev/null", "to their end"},
		"it says it otherwise": {"'" + real + "' \"$@\" 2>&1 >/dev/null | sed 's/skipping/leaving out/' >&2", "to their end"},
		"it is killed":         {passed(both...) + "; kill -9 $$", "did not finish"},
		// It says so of the files, and of one it was not given.
		"another file":      {passed(append(both, "$dir/000002-00.svg")...), "file it was not given"},
		"another directory": {passed(append(both, "$dir/../000001-00.svg")...), "outside what it was given"},
	} {
		t.Run(name, func(t *testing.T) {
			g.path = filepath.Join(t.TempDir(), "gitleaks")
			if err := os.WriteFile(g.path, fmt.Appendf(nil, "#!/bin/sh\nPATH=/usr/bin:/bin\ncase \"$*\" in *\" trace \"*) %s; exit;; esac\nexec '%s' \"$@\"\n", c.instead, real), 0o755); err != nil {
				t.Fatal(err)
			}
			_, err := receive(t, s, map[string]string{"a.svg": "<svg/>\n"})
			if c.says == "" {
				if err != nil {
					t.Errorf("got %v", err)
				}
				return
			}
			if !errors.Is(err, ErrScanner) || telemetry.Class(err) != telemetry.CodeScanFailed || !strings.Contains(err.Error(), c.says) {
				t.Errorf("got %v", err)
			}
		})
	}
}

// gitleaks quotes a path that has a space in it.
func TestAPlaceWithASpace(t *testing.T) {
	place := filepath.Join(tempPlace(t), "a path=b")
	if err := os.Mkdir(place, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", place)
	s := newRealStore(t)
	if _, err := receive(t, s, map[string]string{"a.svg": "<svg/>\n", "b.zip": "b\n"}); err != nil {
		t.Errorf("got %v", err)
	}
}

// stays is the fake scanner in a place where a directory it was given cannot
// be emptied any more.
type stays struct {
	without
	which string
	given []string
}

func (s *stays) passesOver(ctx context.Context, dir, rules string) ([]string, error) {
	names, err := s.without.passesOver(ctx, dir, rules)
	return names, errors.Join(err, s.keep(dir))
}

func (s *stays) scan(ctx context.Context, dir, rules string) ([]finding, error) {
	found, err := s.without.scan(ctx, dir, rules)
	return found, errors.Join(err, s.keep(dir))
}

func (s *stays) keep(dir string) error {
	s.given = append(s.given, filepath.Base(dir))
	if filepath.Base(dir) != s.which {
		return nil
	}
	return os.Chmod(dir, 0o500)
}

// The room of a check is that of one directory (ADR-014). When what was
// scanned cannot be removed nothing is laid out beside it: the scan failed.
func TestWhatCannotBeRemovedFailsTheScan(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root removes it all the same")
	}
	place := tempPlace(t)
	all := []string{scanNeutral, scanNamed, scanAsked, scanEndings}
	for i, which := range all {
		t.Run(which, func(t *testing.T) {
			sc := &stays{which: which}
			// The picture is not scanned under its own name, and gitleaks
			// does not say it passes it over.
			sc.not = func(dir string, f finding) bool { return dir == scanNamed && strings.HasSuffix(f.File, ".svg") }
			sc.looks = func(string) bool { return true }
			s := newStore(t)
			s.scanner = sc
			_, err := receive(t, s, map[string]string{"a.svg": "<svg/>\n"})
			left, _ := filepath.Glob(filepath.Join(place, scanDirPrefix+"*", which))
			if len(left) != 1 {
				t.Fatalf("%d directories stayed", len(left))
			}
			// Once it can be removed the next sweep does it.
			if err := os.Chmod(left[0], 0o700); err != nil {
				t.Fatal(err)
			}
			s.scans.sweep(context.Background())
			nothingLeftOf(t, place)
			if left := listed(t, filepath.Join(s.root, "scanner")); len(left) != 0 {
				t.Errorf("left beside the scanner's files: %v", left)
			}
			if !errors.Is(err, ErrScanner) || telemetry.Class(err) != telemetry.CodeScanFailed || !strings.Contains(err.Error(), inTemp) || strings.Contains(err.Error(), place) {
				t.Errorf("got %v", err)
			}
			if !slices.Equal(sc.given, all[:i+1]) {
				t.Errorf("scanned %v", sc.given)
			}
		})
	}
}

// The same with as many files as a revision may have, again and again: where
// gitleaks mostly has enough, it leaves a file out now and then, and ends as
// if all were clean. Every run is said.
func TestManyFilesWithFewDescriptors(t *testing.T) {
	runs := 0
	if _, err := fmt.Sscan(os.Getenv("AEOS_TEST_DESCRIPTOR_RUNS"), &runs); err != nil {
		t.Skip("takes long: set AEOS_TEST_DESCRIPTOR_RUNS to how often")
	}
	s := newRealStore(t)
	g := s.scanner.(*gitleaks)
	few := filepath.Join(t.TempDir(), "gitleaks")
	if err := os.WriteFile(few, fmt.Appendf(nil, "#!/bin/sh\nulimit -n 24\nexec '%s' \"$@\"\n", g.path), 0o755); err != nil {
		t.Fatal(err)
	}
	g.path = few
	files := map[string]string{}
	for i := range 1999 { // and the manifest
		files[fmt.Sprintf("d%d/f%d.txt", i/20, i)] = "nothing\n"
	}
	c := newClient(t)
	c.revision(files)
	raw := c.bundle("")
	accepted, left, failed := 0, 0, 0
	for i := range runs {
		k := testKey
		k.ScopeID[15] = byte(10 + i)
		_, err := s.Receive(context.Background(), k, "", bytes.NewReader(raw))
		switch e := (*NotScannedError)(nil); {
		case err == nil:
			accepted++
		case errors.As(err, &e):
			left++
			t.Logf("run %d: gitleaks ended well without %d of %d files", i+1, e.Missed, e.Files)
		case errors.Is(err, ErrScanner):
			failed++
		default:
			t.Errorf("run %d: %v", i+1, err)
		}
	}
	t.Logf("24 descriptors, 2,000 files, %d runs: %d accepted, each scanned whole; %d refused because files were left out; %d where gitleaks said itself that it failed", runs, accepted, left, failed)
}

// How long four checks at once take, and how much memory the largest
// gitleaks has: a measurement, not a rule. The shapes are the limits of a
// revision; each is received four times at once, three times over.
func TestTheTimeOfFourChecks(t *testing.T) {
	if os.Getenv("AEOS_TEST_TIME") == "" {
		t.Skip("a measurement: set AEOS_TEST_TIME")
	}
	const n = 1999 // and the manifest
	word := func(i, size int) string {
		return (fmt.Sprintf("%07d\n", i) + strings.Repeat("some words of a line of text, and more\n", size/39+1))[:size]
	}
	small, passed, full, long := map[string]string{}, map[string]string{}, map[string]string{}, map[string]string{}
	for i := range n {
		small[fmt.Sprintf("d%02d/f%d.md", i/20, i)] = word(i, 850)
		passed[fmt.Sprintf("d%02d/f%d.svg", i/20, i)] = word(i, 850)
		full[fmt.Sprintf("d%02d/f%d.md", i/20, i)] = word(i, 8200)
	}
	for i := range 15 {
		long[fmt.Sprintf("f%d.svg", i)] = word(i, 1<<20)
	}
	for _, shape := range []struct {
		name  string
		files map[string]string
	}{
		{"2,000 files of 850 bytes", small}, {"the same with names gitleaks passes over", passed},
		{"2,000 files, 16 MB", full}, {"15 files of 1 MiB with such names", long},
	} {
		s := newRealStore(t)
		c := newClient(t)
		c.revision(shape.files)
		raw := c.bundle("")
		for _, at := range []int{1, maxChecks} {
			var took []string
			for range 3 {
				began := time.Now()
				var wg sync.WaitGroup
				for i := range at {
					wg.Go(func() {
						k := testKey
						k.ScopeID[15] = byte(10 + i)
						if _, err := s.Receive(context.Background(), k, "", bytes.NewReader(raw)); err != nil {
							t.Error(err)
						}
					})
				}
				wg.Wait()
				took = append(took, fmt.Sprintf("%.2f", time.Since(began).Seconds()))
			}
			t.Logf("%s, %d at once: %s s", shape.name, at, strings.Join(took, " "))
		}
		var used syscall.Rusage
		if err := syscall.Getrusage(syscall.RUSAGE_CHILDREN, &used); err != nil {
			t.Fatal(err)
		}
		unit := 1.0 // bytes on macOS, KiB on Linux
		if runtime.GOOS == "linux" {
			unit = 1 << 10
		}
		t.Logf("the largest process so far: %.0f MiB", float64(used.Maxrss)*unit/(1<<20))
	}
}
