//go:build unix

package configrepo

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
)

// longestPath is a path of a revision of as many bytes as it may have.
func longestPath(t *testing.T, end string) string {
	t.Helper()
	path := []byte(strings.Repeat("p", 400))
	for i := 100; i < len(path); i += 101 {
		path[i] = '/'
	}
	at := string(path[:len(path)-len(end)]) + end
	if rule := checkPath(at); rule != "" || checkPath(at+"x") == "" {
		t.Fatalf("not the longest path a revision may have: %q", rule)
	}
	return at
}

// longDir makes a directory in base whose own path has size bytes.
func longDir(t *testing.T, base string, size int) string {
	t.Helper()
	dir := base
	for len(dir) < size {
		n := min(size-len(dir)-1, 200)
		if size-len(dir)-1-n == 1 {
			n-- // no room would be left for a name after this
		}
		dir += "/" + strings.Repeat("d", n)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil || len(dir) != size {
		t.Fatalf("a directory of %d bytes: %d, %v", size, len(dir), err)
	}
	return dir
}

// gitleaks opens a file by its whole path and says nothing when it cannot.
// So the secret here, which only a rule about the file's name finds, is
// found in the longest path wherever the store opens, and the store does
// not open where that path does not fit (the finding L11 of the review of
// dc13cda: it was accepted). Nor does a check depend on the start having
// looked.
func TestAFileGitleaksCannotOpenIsNotAccepted(t *testing.T) {
	// The longest path this system takes.
	limit := 0
	for !errors.Is(statLong(limit+1), syscall.ENAMETOOLONG) {
		limit++
	}
	path := longestPath(t, ".yaml")
	c := newClient(t)
	commit := c.revision(map[string]string{path: "apiVersion: v1\nkind: Secret\nmetadata:\n  name: x\ndata:\n  x: cGxhaW53b3Jkcw==\n"})
	raw := c.bundle("")
	const rule = "secret.kubernetes-secret-yaml"
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fits := limit - len("/"+scanDirPrefix) - 32 - len("/scan-paths/"+path)
	t.Logf("a path may have %d bytes, and the temporary directory %d", limit, fits)
	// Given through a link, as the short name of a long place.
	link := func(name string, to string) string {
		at := filepath.Join(base, name)
		mustLink(t, to, at)
		return at
	}

	t.Run("where it fits", func(t *testing.T) {
		t.Setenv("TMPDIR", link("fits", longDir(t, base, fits)))
		s, err := Open(context.Background(), t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		_, err = s.Receive(context.Background(), testKey, "", bytes.NewReader(raw))
		if got := violationsOf(err); len(got) != 1 || got[0].Rule != rule || got[0].Path != path {
			t.Errorf("got %v (%+v), want %s", err, got, rule)
		}
	})
	for _, more := range []int{1, 30} {
		long := longDir(t, base, fits+more)
		t.Run("where it does not", func(t *testing.T) {
			root := t.TempDir()
			t.Setenv("TMPDIR", link("long", long))
			defer func() { _ = os.Remove(filepath.Join(base, "long")) }()
			_, err := Open(context.Background(), root)
			if err == nil {
				t.Fatal("the store opened")
			}
			if said := err.Error(); !strings.Contains(said, "TMPDIR") || !strings.Contains(said, "too long") || strings.Contains(said, "ddd") || strings.Contains(said, "ppp") {
				t.Errorf("said: %.300s", said)
			}
		})
		t.Run("when the start did not look", func(t *testing.T) {
			s := newRealStore(t)
			s.scans.dir = long
			_, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(raw))
			if !errors.Is(err, ErrScanner) || telemetry.Class(err) != telemetry.CodeScanFailed || strings.Contains(err.Error(), "ppp") {
				t.Errorf("got %v, want ErrScanner", err)
			}
			if _, err := s.Staged(testKey, commit); !errors.Is(err, ErrUnknownCommit) {
				t.Errorf("the commit waits: %v", err)
			}
			if left := listed(t, long); len(left) != 0 {
				t.Errorf("left: %v", left)
			}
		})
	}
}

// statLong looks at a path of size bytes, which leads nowhere.
func statLong(size int) error {
	_, err := os.Lstat("/" + strings.Repeat("n/", size/2+1)[:size-1])
	return err
}
