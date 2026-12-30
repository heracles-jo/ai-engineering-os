package configrepo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// refused holds the paths no store renames in this test process.
var refused sync.Map

// Every store of these tests renames by the strictest rule there is, on every
// system: macOS 15 renames a directory only for who may write to it, also within
// its parent. Linux and macOS 26.5 ask for that only when it gets another parent.
func init() {
	rename = func(from, to string) error {
		_, no := refused.Load(from)
		if info, err := os.Lstat(from); no || err == nil && info.IsDir() && info.Mode().Perm()&0o200 == 0 {
			return &os.LinkError{Op: "rename", Old: from, New: to, Err: syscall.EACCES}
		}
		return os.Rename(from, to)
	}
}

// What cannot be moved out of staging keeps nobody out for good. What can never
// be published stays beside the eight that wait, however many of its kind there
// are. One that waits, and is the oldest, has its place until its hour is over:
// the next upload fails until then, and nothing else is forgotten for it.
func TestWhatCannotBeMovedKeepsNobodyOut(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	const minute = time.Minute
	for name, c := range map[string]struct {
		stuck  int
		age    time.Duration
		policy string
		// others is how many wait beside them, all younger.
		others int
		// fails: the next upload does. left is how many names there are then.
		fails bool
		left  int
	}{
		"one that is over, and room":            {1, 2 * StagingTTL, PolicyVersion, 6, false, 8},
		"one that is over, and none":            {1, 2 * StagingTTL, PolicyVersion, 7, false, 9},
		"one that is over, and eight wait":      {1, 2 * StagingTTL, PolicyVersion, 8, false, 9},
		"eight that are over":                   {8, 2 * StagingTTL, PolicyVersion, 0, false, 9},
		"eight that are over, and eight wait":   {8, 2 * StagingTTL, PolicyVersion, 8, false, 16},
		"one of another policy, and none":       {1, minute, "0", 7, false, 9},
		"the oldest that waits, and room":       {1, minute, PolicyVersion, 6, false, 8},
		"the oldest that waits, and none":       {1, minute, PolicyVersion, 7, true, 8},
		"the oldest that waits, and nine there": {1, minute, PolicyVersion, 8, true, 9},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := newStoreOn(t, w.copied(t, w.at).root, &fakeScanner{})
			s.now = fixedClock(w.at)
			staging := s.stagingDir(testKey)
			if err := os.RemoveAll(filepath.Join(staging, w.staged.Commit)); err != nil {
				t.Fatal(err)
			}
			put := func(commit string, at time.Time, policy string) string {
				raw, _ := json.Marshal(Staged{Commit: commit, PolicyVersion: policy, StagedAt: at})
				dir := filepath.Join(staging, commit)
				if err := errors.Join(os.Mkdir(dir, 0o700), os.WriteFile(filepath.Join(dir, stagedFile), raw, 0o600),
					os.Chtimes(filepath.Join(dir, stagedFile), at, at), os.Chtimes(dir, at, at)); err != nil {
					t.Fatal(err)
				}
				return dir
			}
			var stuck, waits []string
			for n := range c.stuck {
				dir := put(strings.Repeat(fmt.Sprint(n), 40), w.at.Add(-c.age), c.policy)
				refused.Store(dir, true)
				stuck = append(stuck, filepath.Base(dir))
			}
			for n := range c.others {
				waits = append(waits, filepath.Base(put(strings.Repeat("a", 39)+fmt.Sprint(n), w.at.Add(time.Duration(n-20)*time.Second), PolicyVersion)))
			}
			// Asked for, it is what it was: over, of another policy, or waiting.
			_, err := s.Staged(testKey, stuck[0])
			if over := c.age > StagingTTL; errors.Is(err, ErrUnknownCommit) != over || !over && err != nil {
				t.Errorf("the stuck one is answered %v", err)
			}
			_, err = s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(w.other))
			if (err != nil) != c.fails || violationsOf(err) != nil || errors.Is(err, ErrBusy) {
				t.Errorf("answered %v", err)
			}
			names := slices.DeleteFunc(waiting(t, s), func(name string) bool { return !isObjectID(name) })
			if len(names) != c.left || slices.Contains(names, w.otherCommit) == c.fails {
				t.Errorf("there are %v", names)
			}
			// Nothing that waits is forgotten but the oldest, and only for the ninth.
			for n, name := range waits {
				if gone := !slices.Contains(names, name); gone != (n == 0 && c.others == maxStaged && !c.fails) {
					t.Errorf("%s: gone %v", name, gone)
				}
			}
			// The hour of all of them passes: whoever comes then gets in.
			s.now = fixedClock(w.at.Add(StagingTTL + minute))
			if _, err := s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(w.other)); err != nil {
				t.Errorf("an hour later: %v", err)
			}
			// And they go when they can be moved again.
			for _, name := range stuck {
				refused.Delete(filepath.Join(staging, name))
			}
			s.sweepAll()
			if names := waiting(t, s); len(names) != 1 || names[0] != w.otherCommit {
				t.Errorf("left at the end: %v", names)
			}
		})
	}
}

// What is over and cannot be moved does not keep the same commit out either: it
// is made whole where it stands, and has a new hour.
func TestWhatIsOverAndStuckIsMendedInItsPlace(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	for _, form := range []string{"as it is", "loose", "no pack"} {
		t.Run(form, func(t *testing.T) {
			t.Parallel()
			s := w.inForm(t, form, false)
			at := w.at.Add(2 * StagingTTL)
			s.now = fixedClock(at)
			refused.Store(filepath.Join(s.stagingDir(testKey), w.staged.Commit), true)
			if err := w.publishes(photo(t, s)); !errors.Is(err, ErrUnknownCommit) {
				t.Errorf("over, it is published: %v", err)
			}
			staged, err := w.again(s)
			if err != nil || !staged.StagedAt.Equal(at.Truncate(time.Second)) {
				t.Errorf("sent again: %v, since %s", err, staged.StagedAt)
			}
			next := newStoreOn(t, s.root, &fakeScanner{})
			next.now = s.now
			if err := w.publishes(next); err != nil {
				t.Errorf("published: %v", err)
			}
		})
	}
}

// The mode a directory was made with comes back only to the store's own, as far
// as it was and to nothing behind a link.
func TestOnlyItsOwnIsMadeWritable(t *testing.T) {
	t.Parallel()
	staging, outside := t.TempDir(), filepath.Join(t.TempDir(), "outside")
	id, request := strings.Repeat("a", 40), incomingPrefix+"request"
	type row struct {
		name        string
		mode, after os.FileMode
		uid         int
	}
	rows := []row{
		{id, 0o500, 0o700, -1},
		{request, 0o555, 0o700, -1},
		{strings.Repeat("b", 40), 0o750, 0o750, -1},
		{"notes", 0o500, 0o500, -1},
	}
	if os.Geteuid() == 0 { // only root can make one that is another user's
		rows = append(rows, row{strings.Repeat("c", 40), 0o500, 0o500, 1})
	}
	for _, r := range rows {
		dir := filepath.Join(staging, r.name)
		if err := errors.Join(os.Mkdir(dir, 0o700), os.Chmod(dir, r.mode), os.Lchown(dir, r.uid, -1)); err != nil {
			t.Fatal(err)
		}
		at := dir
		if dirs, err := aside(staging, r.name); len(dirs) == 1 {
			at = dirs[0]
		} else if r.after&0o200 != 0 {
			t.Errorf("%s stays: %v", r.name, err)
		}
		if info, err := os.Lstat(at); err != nil || info.Mode().Perm() != r.after {
			t.Errorf("%s of %v is now %v, %v", r.name, r.mode, info, err)
		}
	}
	link := filepath.Join(staging, strings.Repeat("d", 40))
	if err := errors.Join(os.Mkdir(outside, 0o500), os.Symlink(outside, link)); err != nil {
		t.Fatal(err)
	}
	if dirs, err := aside(staging, filepath.Base(link)); len(dirs) != 1 {
		t.Errorf("the link stays: %v", err)
	}
	if info, err := os.Lstat(outside); err != nil || info.Mode().Perm() != 0o500 {
		t.Errorf("what is behind the link is now %v, %v", info, err)
	}
}

// What a sweep could not move away is in the log once for each sweep, however
// many upload meanwhile, and no more when it could.
func TestASweepTellsWhatIsStuck(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	s := newStoreOn(t, w.copied(t, w.at).root, &fakeScanner{})
	var log bytes.Buffer
	service := &Service{store: s, log: slog.New(slog.NewTextHandler(&log, nil))}
	stuck := filepath.Join(s.stagingDir(testKey), w.staged.Commit)
	refused.Store(stuck, true)
	upload := func(at time.Time) {
		t.Helper()
		s.now = fixedClock(at)
		if _, err := service.receive(context.Background(), tenant.Scope{TenantID: testKey.TenantID}, testKey.ScopeID, w.head.Commit, bytes.NewReader(w.other)); err != nil {
			t.Fatal(err)
		}
	}
	at := w.at.Add(StagingTTL + time.Minute)
	for n, want := range []int{1, 1, 1, 2, 2, 2, 2} {
		if n == 5 { // it can be moved again
			refused.Delete(stuck)
		}
		upload(at.Add(time.Duration(n) * sweepEvery / 3))
		if said := strings.Count(log.String(), "could not be moved away"); said != want {
			t.Errorf("after upload %d it was said %d times, not %d: %s", n+1, said, want, log.String())
		}
	}
	if !strings.Contains(log.String(), "scope="+filepath.Base(s.stagingDir(testKey))+" count=1") {
		t.Errorf("said: %s", log.String())
	}
	if _, err := os.Lstat(stuck); err == nil {
		t.Error("it is still there")
	}
}
