//go:build unix

package configrepo

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/dirlock"
)

// What has the name of a record and is none is not waited for: a sweep, a
// start and an upload come to their end, and leave the lock of staging free.
func TestARecordThatIsAPipeIsNotWaitedFor(t *testing.T) {
	w := aWaitingScope(t)
	for name, do := range map[string]func(*Store) error{
		"a sweep": func(s *Store) error { s.sweepAll(); return nil },
		"a publication": func(s *Store) error {
			if err := checkAgain(s, w.staged.Commit); !errors.Is(err, ErrUnknownCommit) {
				return errors.Join(errors.New("it is published"), err)
			}
			return nil
		},
		"another upload": func(s *Store) error {
			_, err := s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(w.other))
			return err
		},
		"the same upload": func(s *Store) error {
			_, err := s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(w.bundle))
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := w.copied(t, w.at)
			record := filepath.Join(s.stagingDir(testKey), w.staged.Commit, stagedFile)
			if err := errors.Join(os.Remove(record), syscall.Mkfifo(record, 0o600)); err != nil {
				t.Fatal(err)
			}
			ended := make(chan error, 1)
			go func() { ended <- do(s) }()
			select {
			case err := <-ended:
				if err != nil {
					t.Error(err)
				}
			case <-time.After(10 * time.Second):
				t.Error("it waits")
				// Somebody writes as often as it is read, so that it ends.
				for wait := true; wait; {
					if f, err := os.OpenFile(record, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
						_ = f.Close()
					}
					select {
					case <-ended:
						wait = false
					case <-time.After(10 * time.Millisecond):
					}
				}
			}
			release, err := dirlock.Try(s.stagingDir(testKey), stagingLock)
			if err != nil {
				t.Fatal(err)
			}
			release()
		})
	}
}

// Nor is a pipe among its objects opened. The next upload puts files there.
func TestAPackThatIsAPipeIsNotWaitedFor(t *testing.T) {
	w := aWaitingScope(t)
	for _, form := range []string{"*.pack", "*.idx"} {
		t.Run(form, func(t *testing.T) {
			s := w.copied(t, w.at)
			files, _ := filepath.Glob(filepath.Join(s.stagedObjects(testKey, w.staged.Commit), "pack", form))
			if len(files) != 1 {
				t.Fatal(files)
			}
			if err := errors.Join(os.Remove(files[0]), syscall.Mkfifo(files[0], 0o600)); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if _, err := s.Receive(ctx, testKey, w.head.Commit, bytes.NewReader(w.bundle)); ctx.Err() != nil || err != nil {
				t.Errorf("answered %v", err)
			}
			if info, err := os.Lstat(files[0]); err == nil && !info.Mode().IsRegular() {
				t.Fatal("the pipe is still there") // whoever opens it now waits
			}
			if inFiles(t, s.stagedObjects(testKey, w.staged.Commit)) != inFiles(t, w.objects()) {
				t.Error("it is not what was sent")
			}
			if err := w.publishes(s); err != nil {
				t.Errorf("published: %v", err)
			}
		})
	}
}
