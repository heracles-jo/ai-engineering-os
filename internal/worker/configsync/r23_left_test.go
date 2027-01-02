//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A Worker, or 'config status', that is stopped in the question to the file
// system leaves the question's directory, and the next application keeps it: the status
// says what it looks like, and not that it is a file of the user's. It goes by the
// names: a directory of that name with any other name in it is the user's, and one
// of whose files somebody wrote into is said to look like that, too. Nobody
// deletes any of it (owner decision 29, item 1).
func TestR23WhatAStoppedQuestionLeftIsSaidToBeThat(t *testing.T) {
	t.Parallel()
	// stopped has the question be stopped at its step n, as a real stop is:
	// nothing is cleaned up after it.
	stopped := func(e *env, n int, do func()) (stopped bool) {
		dir, i := e.path("personal"), 0
		probeSteps.Store(dir, func(string) error {
			if i++; i == n {
				panic(crash{})
			} else if i > n {
				return errors.New("stopped")
			}
			return nil
		})
		defer probeSteps.Delete(dir)
		defer func() {
			if r := recover(); r != nil {
				if _, ok := r.(crash); !ok {
					panic(r)
				}
				stopped = true
			}
		}()
		do()
		return false
	}
	for _, state := range []string{"nothing", "a journal", "twice in a row", "the status asks", "a note in it", "somebody wrote into it"} {
		t.Run(state, func(t *testing.T) {
			t.Parallel()
			steps := 0
			for n := 1; ; n++ {
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				e.plane.publish(e.personal, map[string]string{"k.md": "K\n"})
				e.looks(2)
				if state == "a journal" {
					e.plane.publish(e.personal, map[string]string{"k.md": "K2\n"})
					if !e.crashAt("after", "k.md") {
						t.Fatal("not stopped")
					}
				}
				look := func() { e.restart(); _ = e.once() }
				if state == "the status asks" {
					look = func() {
						scopes, _ := ReadStatus(e.stateDir)
						_, _ = AskFileSystems(context.Background(), e.stateDir, scopes)
					}
				}
				if !stopped(e, n, look) {
					break
				}
				steps++
				want := 1
				if state == "twice in a row" && stopped(e, n, look) {
					want = 2
				}
				left := func(in string) []string {
					got, _ := filepath.Glob(filepath.Join(e.path("personal"), in, probePrefix+"*"))
					return got
				}
				if got := left(tmpDir); len(got) != want {
					t.Fatalf("step %d: left %v, want %d", n, got, want)
				} else if state == "a note in it" {
					e.write(strings.TrimPrefix(got[0], e.syncDir+"/")+"/note.md", "mine\n")
				} else if state == "somebody wrote into it" {
					e.write(strings.TrimPrefix(got[0], e.syncDir+"/")+"/a", "mine\n")
				}
				e.plane.publish(e.personal, map[string]string{"k.md": "K3\n"})
				e.restart()
				e.looks(2)
				e.holds("personal/k.md", "K3\n")
				items, taken := e.saysOf(e.personal)
				if state == "a note in it" {
					// (Each file in it is said, the note among them.)
					note := slices.ContainsFunc(items, func(k KeptItem) bool { return strings.HasSuffix(k.Path, "/note.md") && fileHolds(t, k.At) == "mine\n" })
					if len(taken.Asked) != 0 || !note || slices.ContainsFunc(items, func(k KeptItem) bool { return !strings.Contains(k.At, probePrefix) }) {
						t.Errorf("step %d: the status says %+v, %+v", n, items, taken)
					}
					continue
				}
				// (Where the clock of the file system ticks slowly, a file that was written
				// and taken back within one tick looks as if somebody had written it
				// since: writtenSince says so of itself. Claude L18-6.)
				items = slices.DeleteFunc(items, func(k KeptItem) bool { return k.Late && k.Path == "k.md" })
				if len(items) != 0 || len(taken.Asked) != want || !slices.Equal(taken.Asked, slices.Concat(left(asideDir+"/*"), left(asideDir+"/*/"+tmpDir))) {
					t.Errorf("step %d: the status says %+v, %+v", n, items, taken)
				}
				for _, at := range taken.Asked {
					if _, err := os.Lstat(at); err != nil {
						t.Error(err)
					} else if state == "somebody wrote into it" && fileHolds(t, at+"/a") != "mine\n" {
						t.Errorf("step %d: what was written into %s is gone", n, at)
					}
				}
			}
			if steps < 5 {
				t.Errorf("%d steps: the test does not run what it names", steps)
			}
		})
	}
}
