//go:build darwin || linux

package configsync

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Codex R16-M2: a look that finds nothing to do asks the file system nothing
// and writes nothing (RECOVERY.md). What such a look does with the Worker's
// own files, removing a bundle no proposal waits for and making the
// repository again, is something it does: it asks before, and where the
// answer is no, or none, the files stay as they are.
func TestR20WhatAnIdleLookWritesIsAskedFor(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		// before leaves the state so, and it is as it was left while
		// asLeft says so.
		before func(t *testing.T, dir string)
		asLeft func(dir string) bool
	}{
		{"a bundle nothing waits for", func(t *testing.T, dir string) {
			if err := os.WriteFile(filepath.Join(dir, sentFile), []byte("left\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}, func(dir string) bool {
			_, err := os.Lstat(filepath.Join(dir, sentFile))
			return err == nil
		}},
		{"the repository is gone", func(t *testing.T, dir string) {
			if err := os.Rename(filepath.Join(dir, repoDir), filepath.Join(t.TempDir(), "repo")); err != nil {
				t.Fatal(err)
			}
		}, func(dir string) bool {
			_, err := os.Lstat(filepath.Join(dir, repoDir))
			return err != nil
		}},
	} {
		for what, no := range map[string]error{"no": errNoSwap, "no answer": errors.New("no answer")} {
			t.Run(c.name+", "+what, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				e.plane.publish(e.personal, map[string]string{"m.md": "M\n"})
				e.looks(2)
				dir := e.recordsOf(e.personal)
				asked, back := answersNo(t, e.path("personal"), no)
				e.someLooks(2)
				if *asked != 0 {
					t.Fatalf("a look with nothing to do asked %d times", *asked)
				}
				c.before(t, dir)
				e.someLooks(2)
				if !c.asLeft(dir) || *asked == 0 {
					t.Errorf("as it was left: %v, asked %d times", c.asLeft(dir), *asked)
				}
				back()
				e.restart()
				e.someLooks(2)
				if c.asLeft(dir) {
					t.Error("it is not put right once the file system answers yes")
				}
			})
		}
	}
}

// That the repository cannot be looked at is not that there is none.
func TestR20ARepositoryThatCannotBeLookedAtIsNotGone(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every directory can be entered")
	}
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"m.md": "M\n"})
	e.looks(2)
	at := filepath.Join(e.recordsOf(e.personal), repoDir)
	if err := os.Chmod(at, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(at, 0o700) })
	asked, _ := answersNo(t, e.path("personal"), errNoSwap)
	if err := e.once(); !errors.Is(err, os.ErrPermission) || *asked != 0 {
		t.Errorf("the look says %v, and asked %d times; want that it may not look, before anything is asked or made", err, *asked)
	}
}
