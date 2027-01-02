//go:build unix

package configrepo

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
	"github.com/heracles-jo/ai-engineering-os/internal/testprogram"
)

// The seventh review's B-M10 (A-L6). An entry of a pack directory that is
// named as a pack or an index and is not a file (a FIFO, a directory, a
// link) is not opened as one: opening a FIFO waits for a writer that does
// not come, and Pack held its place meanwhile. The repository cannot be
// read, and every Pack gives its place back.
func TestAPackEntryThatIsNotAFileIsNotOpened(t *testing.T) {
	ctx := context.Background()
	missing := strings.Repeat("0", 39) + "1"
	for _, kind := range []string{"a FIFO", "a directory", "a link to a FIFO", "a link to a pack git reads"} {
		s := newStore(t)
		if err := s.ensureRepo(ctx, testKey); err != nil {
			t.Fatal(err)
		}
		packs := filepath.Join(s.repoDir(testKey), "objects", "pack")
		if err := os.MkdirAll(packs, 0o700); err != nil {
			t.Fatal(err)
		}
		// A pack without its index: git does not read it, and answers that
		// the commit is missing; what is then asked of the entry is the
		// store's.
		entry := filepath.Join(packs, "pack-"+strings.Repeat("a", 40)+".pack")
		var fifo string
		switch kind {
		case "a FIFO":
			fifo = entry
		case "a link to a FIFO":
			fifo = filepath.Join(t.TempDir(), "fifo")
			if err := os.Symlink(fifo, entry); err != nil {
				t.Fatal(err)
			}
		case "a directory":
			if err := os.Mkdir(entry, 0o700); err != nil {
				t.Fatal(err)
			}
		case "a link to a pack git reads":
			// A pack and its index that git reads and finds whole, the pack
			// by a link: git answers "missing" without a complaint, and only
			// the link is wrong.
			c := newClient(t)
			commit := c.revision(basic)
			pack, err := s.git.run(ctx, view{gitDir: filepath.Join(c.dir, ".git")}, strings.NewReader(commit+"\n"), "pack-objects", "--revs", "--stdout", "-q")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.git.run(ctx, view{gitDir: s.repoDir(testKey)}, bytes.NewReader(pack), "index-pack", "--stdin"); err != nil {
				t.Fatal(err)
			}
			made, err := filepath.Glob(filepath.Join(packs, "*.pack"))
			if err != nil || len(made) != 1 {
				t.Fatalf("the packs: %v, %v", made, err)
			}
			entry = made[0]
			aside := filepath.Join(t.TempDir(), filepath.Base(entry))
			if err := os.Rename(entry, aside); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(aside, entry); err != nil {
				t.Fatal(err)
			}
			if ok, err := s.isCommit(ctx, view{gitDir: s.repoDir(testKey)}, commit); err != nil || !ok {
				t.Fatalf("git does not read the pack by its link (%v, %v): the case proves nothing", ok, err)
			}
		}
		if fifo != "" {
			if err := syscall.Mkfifo(fifo, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		// One more Pack than there are places, at once, and then one more:
		// each ends, and says the repository cannot be read.
		results := make(chan error, maxPacks+2)
		ask := func() {
			deadline, cancel := context.WithTimeout(ctx, 2*time.Minute)
			defer cancel()
			_, err := s.Pack(deadline, testKey, missing)
			results <- err
		}
		check := func(n int) {
			t.Helper()
			timer := time.NewTimer(90 * time.Second)
			defer timer.Stop()
			for i := 0; i < n; i++ {
				select {
				case err := <-results:
					if telemetry.Class(err) != telemetry.CodeStoreUnreadable {
						t.Errorf("%s: Pack: %v (the log would say %q, want %q)", kind, err, telemetry.Class(err), telemetry.CodeStoreUnreadable)
					}
				case <-timer.C:
					release(t, fifo)
					t.Fatalf("%s: %d of %d Pack calls did not end", kind, n-i, n)
				}
			}
		}
		for i := 0; i < maxPacks+1; i++ {
			go ask()
		}
		check(maxPacks + 1)
		go ask()
		check(1)
	}
}

// What the directory listed as a file and is a FIFO by the time it is
// opened (it took the file's place in between) does not hold the open
// either.
func TestOpenableDoesNotWaitOnWhatTookAFilesPlace(t *testing.T) {
	fifo := filepath.Join(t.TempDir(), "pack-x.pack")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- openable(fifo, 0) }() // 0: listed as a file
	select {
	case err := <-done:
		if err == nil {
			t.Error("a FIFO was taken for a file")
		}
	case <-time.After(30 * time.Second):
		release(t, fifo)
		t.Fatal("the open waited on a FIFO")
	}
}

// release opens a FIFO for writing until every open that waits on it has
// gone, so that a test that failed leaves nothing behind it.
func release(t *testing.T, fifo string) {
	t.Helper()
	if fifo == "" {
		return
	}
	for i := 0; i < 100; i++ {
		f, err := os.OpenFile(fifo, os.O_WRONLY|syscall.O_NONBLOCK, 0)
		if err != nil {
			return
		}
		_ = f.Close()
		time.Sleep(10 * time.Millisecond)
	}
}

// The seventh review's B-L12. git that ends well and answers neither a kind
// of object nor that the object is missing (nothing, or a line it does not
// write) has not said that the commit is not there: the repository cannot
// be read. What git does answer still holds.
func TestAnAnswerGitDoesNotGiveIsNotAMissingCommit(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newStore(t)
	if err := s.ensureRepo(ctx, testKey); err != nil {
		t.Fatal(err)
	}
	id := strings.Repeat("0", 39) + "1"
	for answer, want := range map[string]string{
		"":                  telemetry.CodeStoreUnreadable,
		"\n":                telemetry.CodeStoreUnreadable,
		"commit\ncommit\n":  telemetry.CodeStoreUnreadable,
		"something else\n":  telemetry.CodeStoreUnreadable,
		id + " ambiguous\n": telemetry.CodeStoreUnreadable,
		"tree\n":            "",
		"blob\n":            "",
		"tag\n":             "",
		id + " missing\n":   "",
	} {
		real := s.git.exec.Path
		fake := filepath.Join(t.TempDir(), "git")
		script := "#!/bin/sh\ncase \"$*\" in\n*cat-file*) cat >/dev/null; printf '%s' '" + answer + "';;\n*) exec '" + real + "' \"$@\";;\nesac\n"
		testprogram.Write(t, fake, script)
		s.git.exec.Path = fake
		ok, err := s.isCommit(ctx, view{gitDir: s.repoDir(testKey)}, id)
		s.git.exec.Path = real
		if ok || (want == "" && err != nil) || (want != "" && telemetry.Class(err) != want) {
			t.Errorf("git answers %q: %v, %v (the log would say %q, want %q)", answer, ok, err, telemetry.Class(err), want)
		}
	}
}
