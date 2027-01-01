package configrepo

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"testing/fstest"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/dirlock"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/testprogram"
)

// waitingScope is a store with three revisions of a scope and one commit
// that waits on the last. A rollback to the first at the second at makes the
// very same commit, and a client uploaded it.
type waitingScope struct {
	root        string
	at          time.Time
	first, head Staged
	staged      Staged
	bundle      []byte // of the commit that waits
	other       []byte // of another on the same head
	otherCommit string
	promoted    func() (string, error) // a copy of root whose repository has the objects of staged, made once
}

const restoredFirst = "configuration restored to revision 1"

// revisionsMade is what history makes, made once: every test of a commit that
// waits begins with it, and changes a copy of its own.
var revisionsMade struct {
	sync.Mutex
	store, client fs.FS
	first, third  Staged
}

// threeRevisions is a copy of a store with three revisions, and of the client
// that sent them.
func threeRevisions(t *testing.T) (root string, c *client, first, third Staged) {
	t.Helper()
	made := &revisionsMade
	made.Lock()
	defer made.Unlock()
	if made.client == nil {
		s, c := newStore(t), newClient(t)
		first, _, third := history(t, s, c)
		s.sweeping.Wait()
		made.first, made.third, made.store, made.client = first, third, inMemory(t, s.root), inMemory(t, c.dir)
	}
	root, c = t.TempDir(), &client{t: t, dir: t.TempDir()}
	if err := errors.Join(os.CopyFS(root, made.store), os.CopyFS(c.dir, made.client)); err != nil {
		t.Fatal(err)
	}
	return root, c, made.first, made.third
}

// inMemory is what is under dir now.
func inMemory(t *testing.T, dir string) fs.FS {
	t.Helper()
	out := fstest.MapFS{}
	if err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == dir {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		file := &fstest.MapFile{Mode: info.Mode()}
		if !d.IsDir() {
			file.Data, err = os.ReadFile(path)
		}
		if !strings.HasSuffix(path, ".sample") { // of git's hooks, which nothing here runs
			out[filepath.ToSlash(path[len(dir)+1:])] = file
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return out
}

func aWaitingScope(t *testing.T) waitingScope {
	t.Helper()
	root, c, first, third := threeRevisions(t)
	s := newStoreOn(t, root, &fakeScanner{})
	w := waitingScope{root: s.root, at: time.Now().UTC().Truncate(time.Second), first: first, head: third}
	s.now = fixedClock(w.at)

	w.otherCommit = c.revision(map[string]string{"other.md": "other\n"})
	w.other = c.bundle(third.Commit)
	c.restores(s.treeOf(t, view{gitDir: s.repoDir(testKey)}, first.Commit), third.Commit, restoredFirst, w.at)
	w.bundle = c.bundle(third.Commit)
	var err error
	if w.staged, err = s.Receive(context.Background(), testKey, third.Commit, bytes.NewReader(w.bundle)); err != nil {
		t.Fatal(err)
	}
	of := w
	w.promoted = sync.OnceValues(func() (string, error) {
		s := of.copied(t, of.at)
		return s.root, s.Promote(context.Background(), testKey, of.staged)
	})
	return w
}

// restores makes the client's branch the commit a rollback makes at the
// second at: the tree of an earlier revision on the head.
func (c *client) restores(tree, head, message string, at time.Time) string {
	c.t.Helper()
	raw := fmt.Sprintf("tree %s\nparent %s\nauthor %s %d +0000\ncommitter %s %d +0000\n\n%s\n",
		tree, head, restorer, at.Unix(), restorer, at.Unix(), message)
	commit := c.gitIn(raw, "hash-object", "-t", "commit", "-w", "--stdin")
	c.git("update-ref", "refs/heads/main", commit)
	return commit
}

// copied opens a store on a copy of it, whose clock says at.
func (w waitingScope) copied(t *testing.T, at time.Time) *Store {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(w.root)); err != nil {
		t.Fatal(err)
	}
	// What the store makes is its user's alone. A copy has other modes.
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, _ error) error {
		if d != nil && d.IsDir() {
			_ = os.Chmod(path, 0o700)
		} else if d != nil && d.Name() == stagedFile {
			_ = os.Chmod(path, 0o600)
		}
		return nil
	})
	t.Cleanup(func() { opened(root) })
	s := newStoreOn(t, root, &fakeScanner{})
	s.now = fixedClock(at)
	return s
}

// when has do called whenever the store comes to a step, at a path unless it
// is "". The test fails if the store never came there: then what it was to
// show was not shown.
func when(t *testing.T, s *Store, step, at string, do func(path string)) {
	t.Helper()
	var came atomic.Bool
	was := s.step
	still(s).step = func(is, path string) {
		was(is, path)
		if is == step && (at == "" || at == path) {
			came.Store(true)
			do(path)
		}
	}
	t.Cleanup(func() {
		if !came.Load() && !t.Skipped() {
			t.Errorf("the store never came to %q", step)
		}
	})
}

// anyway is for what this user should not be able to do, and can: to read a
// file, or to rename one.
// Where CI runs, that is a failure: its log does not show a skip, and the test
// would look as if it had passed. Windows has no such files.
func anyway(t *testing.T) {
	t.Helper()
	if os.Getenv("CI") != "" && runtime.GOOS != "windows" {
		t.Fatal("this user does it anyway")
	}
	t.Skip("this user, or this system, does it anyway")
}

// modesHold reports whether a mode a directory gets later keeps this user from
// renaming something into it. It does not for root, on Windows, and, though the
// one it is made with does, where a directory of the host is mounted into a
// container.
func modesHold(t *testing.T) bool {
	t.Helper()
	dir := t.TempDir()
	from, to := filepath.Join(dir, "from"), filepath.Join(dir, "to")
	if err := errors.Join(os.WriteFile(from, nil, 0o600), os.Mkdir(to, 0o700), os.Chmod(to, 0o500)); err != nil {
		t.Fatal(err)
	}
	return os.Rename(from, filepath.Join(to, "x")) != nil
}

// opened gives this user every file and directory under dir back.
func opened(dir string) {
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, _ error) error {
		if d != nil && d.IsDir() {
			_ = os.Chmod(path, 0o700)
		} else if d != nil && d.Type().IsRegular() {
			_ = os.Chmod(path, 0o600)
		}
		return nil
	})
}

// readFile reads a file, and not a pipe: that would wait for who writes to it.
func readFile(path string, d fs.DirEntry) ([]byte, error) {
	if d.Type()&(fs.ModeNamedPipe|fs.ModeSocket|fs.ModeDevice) != 0 {
		return nil, errors.New("it is no file: " + d.Type().String())
	}
	return os.ReadFile(path)
}

// looksLike is every name under dir, its mode, and what this user can see of it.
func looksLike(dir string) map[string]string {
	out := bytesUnder(dir)
	for name, raw := range out {
		if info, err := os.Lstat(dir + name); err == nil {
			out[name] = info.Mode().String() + " " + raw
		}
	}
	return out
}

// bytesUnder is looksLike without the modes, for where the test itself gives
// others.
func bytesUnder(dir string) map[string]string {
	out := map[string]string{}
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, _ error) error {
		if d == nil {
			return nil
		}
		raw, err := readFile(path, d)
		if !d.IsDir() && err != nil {
			raw = []byte("cannot be read")
		}
		out[strings.TrimPrefix(path, dir)] = string(raw)
		return nil
	})
	return out
}

// rollsBackInVain has a rollback make its commit and then come to nothing.
func rollsBackInVain(t *testing.T, s *Store, w waitingScope) {
	t.Helper()
	made, err := s.Restore(context.Background(), testKey, w.head.Commit, w.first.Commit, restoredFirst)
	if err != nil {
		t.Fatal(err)
	}
	if made.Commit != w.staged.Commit {
		t.Fatalf("the rollback made %s, and %s waits", made.Commit, w.staged.Commit)
	}
	s.Drop(made)
}

// The ways a commit can wait, times what can happen to it. For each there is
// one end (ADR-014, "정한 것" 6): it stays as it is, it is gone, its objects are
// whole again and its hour goes on (mended), or the same commit waits anew and
// can be published, for a whole hour (fresh).
func TestWhatBecomesOfAWaitingCommit(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	const stays, goes, fresh, mended = "stays", "goes", "fresh", "mended"
	const unknown, unreadable, fails, refused = "unknown", "unreadable", "fails", "refused"
	at := w.at
	// A file's change time is the machine's: it is after at, and before now.
	now := at.Add(30 * time.Minute)
	old, ahead := at.Add(-2*time.Hour), at.Add(24*time.Hour)
	nothing := func(*testing.T, string) {}

	rewrite := func(t *testing.T, dir string, raw []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, stagedFile), raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	record := func(t *testing.T, dir string, change func(map[string]any)) {
		t.Helper()
		file := filepath.Join(dir, stagedFile)
		raw, err := os.ReadFile(file)
		fields := map[string]any{}
		if err := errors.Join(err, json.Unmarshal(raw, &fields)); err != nil {
			t.Fatal(err)
		}
		change(fields)
		raw, err = json.Marshal(fields)
		if err := errors.Join(err, os.WriteFile(file, raw, 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	stagedAt := func(at time.Time) func(*testing.T, string) {
		return func(t *testing.T, dir string) {
			record(t, dir, func(r map[string]any) { r["stagedAt"] = at })
		}
	}
	pack := func(t *testing.T, dir string) string {
		t.Helper()
		packs, _ := filepath.Glob(filepath.Join(dir, "objects", "pack", "*.pack"))
		if len(packs) != 1 {
			t.Fatalf("packs: %v", packs)
		}
		return packs[0]
	}
	closed := func(t *testing.T, file string) {
		t.Helper()
		if err := os.Chmod(file, 0); err != nil {
			t.Fatal(err)
		}
		if _, err := os.ReadFile(file); err == nil {
			anyway(t)
		}
	}
	without := func(name string) func(*testing.T, string) {
		return func(t *testing.T, dir string) {
			if err := os.RemoveAll(filepath.Join(dir, name)); err != nil {
				t.Fatal(err)
			}
		}
	}

	// What is done to it, and the time its directory and the file of its
	// record get (file: another one for the file); then one end for each
	// thing that can happen, and what a publication is answered. Nothing is
	// removed before an hour after the latest time it has.
	states := []struct {
		name string
		do   func(*testing.T, string)
		time time.Time
		file time.Duration

		sweep, later, again, ninth, rollback string
		publication                          string
	}{
		{"good", nothing, at, 0, stays, goes, stays, goes, stays, ""},
		{"over", stagedAt(old), old, 0, goes, goes, fresh, goes, goes, unknown},
		{"a record that is over, written now", stagedAt(old), at, 0, stays, goes, fresh, goes, stays, unknown},
		// A copy of the store gives its directories the time of the copy, or,
		// with some tools, an old one. When both are old they do not agree
		// with the record: it has to be sent again, and is kept for its hour.
		{"copied, with new dates", nothing, now, 0, stays, goes, stays, goes, stays, ""},
		{"copied, with an old date of the directory", nothing, old, 2 * time.Hour, stays, goes, stays, goes, stays, ""},
		{"copied, with old dates", nothing, time.Unix(0, 0), 0, stays, goes, fresh, goes, stays, unknown},
		{"damaged record", func(t *testing.T, dir string) { rewrite(t, dir, []byte(`{"commit":`)) }, at, 0, stays, goes, fresh, goes, stays, unknown},
		{"a record that is no file", func(t *testing.T, dir string) {
			file := filepath.Join(dir, stagedFile)
			if err := errors.Join(os.Remove(file), os.Mkdir(file, 0o700)); err != nil {
				t.Fatal(err)
			}
		}, at, 0, stays, goes, fresh, goes, stays, unknown},
		{"a record without an end", func(t *testing.T, dir string) {
			raw, err := os.ReadFile(filepath.Join(dir, stagedFile))
			if err != nil {
				t.Fatal(err)
			}
			rewrite(t, dir, append(bytes.Repeat([]byte(" "), 1<<20), raw...))
		}, at, 0, stays, goes, fresh, goes, stays, unknown},
		{"no record", without(stagedFile), at, 0, stays, goes, fresh, goes, stays, unknown},
		{"unreadable record", func(t *testing.T, dir string) { closed(t, filepath.Join(dir, stagedFile)) }, at, 0,
			stays, goes, fresh, goes, stays, unreadable},
		{"unreadable record, with an old date of the directory", func(t *testing.T, dir string) { closed(t, filepath.Join(dir, stagedFile)) }, old, 2 * time.Hour,
			stays, goes, fresh, goes, stays, unreadable},
		// A copy brought these dates along, and came here just now.
		{"unreadable record, with old dates", func(t *testing.T, dir string) { closed(t, filepath.Join(dir, stagedFile)) }, old, 0,
			stays, goes, fresh, goes, stays, unreadable},
		// The clock was wrong for a moment. When it was changed is known.
		{"unreadable record, with dates far ahead", func(t *testing.T, dir string) { closed(t, filepath.Join(dir, stagedFile)) }, now.AddDate(30, 0, 0), 0,
			stays, goes, fresh, stays, stays, unreadable},
		// A publication does not use the count, and the answer has the one
		// that was found now.
		{"a count that cannot be", func(t *testing.T, dir string) {
			record(t, dir, func(r map[string]any) { r["files"] = -1 })
		}, at, 0, stays, goes, stays, goes, stays, ""},
		{"another count", func(t *testing.T, dir string) {
			record(t, dir, func(r map[string]any) { r["files"] = w.staged.Files + 1 })
		}, at, 0, stays, goes, stays, goes, stays, ""},
		{"another outcome", func(t *testing.T, dir string) {
			record(t, dir, func(r map[string]any) { r["policyVersion"] = "0" })
		}, at, 0, stays, goes, fresh, goes, stays, fails},
		{"no objects", without("objects"), at, 0, stays, goes, mended, goes, stays, unreadable},
		{"damaged objects", func(t *testing.T, dir string) {
			file := pack(t, dir)
			raw, err := os.ReadFile(file)
			if err := errors.Join(err, os.Chmod(file, 0o600), os.WriteFile(file, raw[:len(raw)/2], 0o600)); err != nil {
				t.Fatal(err)
			}
		}, at, 0, stays, goes, mended, goes, stays, unreadable},
		{"a pack without its index", func(t *testing.T, dir string) {
			if err := os.Remove(strings.TrimSuffix(pack(t, dir), ".pack") + ".idx"); err != nil {
				t.Fatal(err)
			}
		}, at, 0, stays, goes, mended, goes, stays, unreadable},
		// Good, and in another form than they come in.
		{"loose objects", func(t *testing.T, dir string) { unpacked(t, filepath.Join(dir, "objects")) }, at, 0, stays, goes, mended, goes, stays, ""},
		{"unreadable objects", func(t *testing.T, dir string) { closed(t, pack(t, dir)) }, at, 0,
			stays, goes, mended, goes, stays, unreadable},
		{"no date", func(t *testing.T, dir string) {
			record(t, dir, func(r map[string]any) { delete(r, "stagedAt") })
		}, at, 0, stays, goes, fresh, goes, stays, unknown},
		{"a date ahead", stagedAt(ahead), at, 0, stays, stays, fresh, goes, stays, unknown},
		{"every date ahead", stagedAt(ahead), ahead, 0, stays, stays, fresh, goes, stays, unknown},
		// By less than a minute: nothing changes, and it waits that much
		// longer.
		{"a date just ahead", stagedAt(now.Add(30 * time.Second)), now.Add(30 * time.Second), 0, stays, stays, stays, stays, stays, ""},
	}

	answer := func(t *testing.T, err error, want string) {
		t.Helper()
		got := ""
		switch {
		case errors.Is(err, ErrUnknownCommit):
			got = unknown
		case violationsOf(err) != nil: // the content's fault, which nothing here is
			got = refused
		case telemetry.Class(err) == telemetry.CodeStoreUnreadable:
			got = unreadable
		case err != nil:
			got = fails
		}
		if got != want {
			t.Errorf("answered %q (%v), want %q", got, err, want)
		}
	}
	// What is uploaded is one of two commits, and each time its content is
	// checked alike. So two events of each state are whole uploads, one of either
	// commit, and the others begin where what was checked goes in.
	same, other := w.uploaded(t, w.bundle), w.uploaded(t, w.other)
	wholly := []string{"the same commit again", "a ninth upload"}
	var uploads sync.Map // the stores of these events
	send := func(t *testing.T, s *Store, bundle []byte) (Staged, error) {
		t.Helper()
		if _, whole := uploads.Load(s); whole {
			return s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(bundle))
		}
		if &bundle[0] == &w.bundle[0] {
			return same.comes(t, s)
		}
		return other.comes(t, s)
	}
	// frozen lets nothing under dir be removed or added.
	frozen := func(t *testing.T, dir string) {
		t.Helper()
		var dirs []string
		_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, _ error) error {
			if d != nil && d.IsDir() {
				dirs = append(dirs, path)
			}
			return nil
		})
		for _, d := range dirs {
			if err := os.Chmod(d, 0o500); err != nil {
				t.Fatal(err)
			}
		}
	}

	for _, state := range states {
		// told is what the sender of the same commit is told: that it waits,
		// and since when.
		told := func(t *testing.T, s *Store, got Staged, err error, end string) string {
			t.Helper()
			answer(t, err, "")
			if (end == fresh) != got.StagedAt.Equal(s.now()) {
				t.Errorf("it waits since %v", got.StagedAt)
			}
			if err == nil && !s.Checked(testKey, got) {
				t.Error("it is not checked")
			}
			if err == nil && (got.Files != w.staged.Files || !s.now().Before(got.ExpiresAt())) {
				t.Errorf("answered %+v", got)
			}
			return end
		}
		again := func(t *testing.T, s *Store) string {
			t.Helper()
			got, err := send(t, s, w.bundle)
			return told(t, s, got, err, state.again)
		}
		// kept: the same commit sent again leaves what waits as it is. There is
		// no moment then at which it is placed or mended.
		kept := state.again == stays
		// whole: the commit has its place, and what is not good of it is
		// written there. One that is over is swept before it is looked at.
		whole := state.name != "over"
		// clock: the clock is set, by so much, when the same commit is about
		// to get its place, and put right after the answer. Nothing that does
		// not wait is answered to be waiting. What was there is there.
		clock := func(by time.Duration) func(*testing.T, *Store, string) string {
			return func(t *testing.T, s *Store, _ string) string {
				if kept {
					return again(t, s)
				}
				when(t, s, "place", "", func(string) { still(s).now = fixedClock(now.Add(by)) })
				got, err := send(t, s, w.bundle)
				if whole { // it waits by the clock there is
					return told(t, s, got, err, fresh)
				}
				still(s).now = fixedClock(now)
				answer(t, err, fails)
				return state.sweep // there is one before it
			}
		}
		// wrong: the clock is wrong while the same commit gets its place, and
		// right when that is looked at. By a wrong clock nothing waits, and a
		// new one is placed. What was there comes back.
		wrong := func(by time.Duration) func(*testing.T, *Store, string) string {
			return func(t *testing.T, s *Store, _ string) string {
				when(t, s, "wait", "", func(string) { still(s).now = fixedClock(now.Add(by)) })
				if state.name == "a record that is over, written now" && by < 0 {
					// By that clock it is not over, and stays.
					_, err := send(t, s, w.bundle)
					still(s).now = fixedClock(now)
					answer(t, err, "")
					return stays
				}
				when(t, s, "placed", "", func(string) { still(s).now = fixedClock(now) })
				got, err := send(t, s, w.bundle)
				if whole { // written once more, by the right one
					return told(t, s, got, err, fresh)
				}
				answer(t, err, fails)
				return state.sweep
			}
		}
		// others lets n more wait, each a second later than the one before,
		// from a time on.
		others := func(t *testing.T, staging string, n int, from time.Time) {
			t.Helper()
			for n := range n {
				commit := strings.Repeat(fmt.Sprint(n), 40)
				at := from.Add(time.Duration(n+1) * time.Second)
				raw, _ := json.Marshal(Staged{Commit: commit, PolicyVersion: PolicyVersion, StagedAt: at})
				there := filepath.Join(staging, commit)
				if err := errors.Join(os.Mkdir(there, 0o700), os.WriteFile(filepath.Join(there, stagedFile), raw, 0o600), os.Chtimes(there, at, at)); err != nil {
					t.Fatal(err)
				}
			}
		}
		// commits is what has the name of one in staging.
		commits := func(t *testing.T, s *Store) []string {
			t.Helper()
			return slices.DeleteFunc(waiting(t, s), func(name string) bool { return !isObjectID(name) })
		}
		// ninth: seven others wait, and one more is sent while the store is
		// at step and done is done to staging. One that fails takes nothing.
		ninth := func(step string, done func(t *testing.T, s *Store, staging, path string), want, end string) func(*testing.T, *Store, string) string {
			return func(t *testing.T, s *Store, dir string) string {
				staging := filepath.Dir(dir)
				others(t, staging, maxStaged-1, now)
				if step != "" {
					at := ""
					if step == "list" { // not the sweep before it
						at = filepath.Join(staging, w.otherCommit)
					}
					when(t, s, step, at, func(path string) { done(t, s, staging, path) })
				}
				st, err := send(t, s, w.other)
				still(s).step, s.now = func(string, string) {}, fixedClock(now)
				_ = os.Chmod(staging, 0o700)
				answer(t, err, want)
				names, all := commits(t, s), maxStaged
				if want != "" && end == goes {
					all-- // it was over, and the new one did not come
				}
				if len(names) != all || (want == "") != strings.Contains(fmt.Sprint(names), cmp.Or(st.Commit, w.otherCommit)) {
					t.Errorf("waiting: %v", names)
				}
				return end
			}
		}
		// ends: the process ends when the store is at step: whatever it does
		// after that it does not do to staging. The next one starts at once,
		// and again when all that requests leave is old.
		ends := func(step string, bundle []byte, more int, left int, end string) func(*testing.T, *Store, string) string {
			return func(t *testing.T, s *Store, dir string) string {
				staging := filepath.Dir(dir)
				others(t, staging, more, now)
				ended := filepath.Join(s.root, "ended") // where no sweep looks
				when(t, s, step, "", func(string) {
					if err := os.Rename(staging, ended); err != nil {
						t.Fatal(err)
					}
				})
				_, _ = send(t, s, bundle)
				still(s).step = func(string, string) {}
				next := newStoreOn(t, s.root, &fakeScanner{}) // it looks by its own clock, below
				if err := os.Rename(ended, staging); err != nil {
					t.Fatal(err)
				}
				for _, at := range []time.Time{now, now.Add(20 * time.Minute)} {
					next.now = fixedClock(at)
					next.sweepAll()
					if names := commits(t, next); len(names) != left {
						t.Errorf("waiting: %v", names)
					}
				}
				return end
			}
		}
		// placing: the same commit again, and the process ends at step.
		placing := func(step string, left int, end string) func(*testing.T, *Store, string) string {
			if kept || step == "mended" && state.again != mended || step == "placed" && state.again == mended {
				return func(t *testing.T, s *Store, _ string) string { return again(t, s) }
			}
			return ends(step, w.bundle, maxStaged-1, left, end)
		}
		// eighth: the same commit again, and seven others wait, from a time on.
		eighth := func(from time.Time) func(*testing.T, *Store, string) string {
			return func(t *testing.T, s *Store, dir string) string {
				others(t, filepath.Dir(dir), maxStaged-1, from)
				got, err := send(t, s, w.bundle)
				if names := commits(t, s); len(names) != maxStaged {
					t.Errorf("waiting: %v", names)
				}
				return told(t, s, got, err, state.again)
			}
		}
		// Nothing is taken away before the new one has its place.
		there := map[string]int{stays: maxStaged, goes: maxStaged - 1}
		unlisted := func(t *testing.T, _ *Store, staging, _ string) {
			t.Helper()
			if err := os.Chmod(staging, 0o300); err != nil {
				t.Fatal(err)
			}
			if _, err := os.ReadDir(staging); err == nil {
				t.Skip("this user, or this system, lists it anyway")
			}
		}
		lost := func(_ *testing.T, _ *Store, _, path string) { _ = os.RemoveAll(path) }
		set := func(by time.Duration) func(*testing.T, *Store, string, string) {
			return func(_ *testing.T, s *Store, _, _ string) { still(s).now = fixedClock(now.Add(by)) }
		}
		for _, event := range []struct {
			name string
			do   func(t *testing.T, s *Store, dir string) (end string)
		}{
			{"a sweep", func(_ *testing.T, s *Store, _ string) string {
				s.sweepAll()
				return state.sweep
			}},
			{"a start", func(t *testing.T, s *Store, _ string) string {
				newStoreOn(t, s.root, &fakeScanner{})
				return state.sweep
			}},
			{"an hour later", func(_ *testing.T, s *Store, _ string) string {
				s.now = fixedClock(now.Add(StagingTTL))
				s.sweepAll()
				return state.later
			}},
			{"an hour later, and its files cannot be removed", func(t *testing.T, s *Store, dir string) string {
				frozen(t, dir)
				s.now = fixedClock(now.Add(StagingTTL))
				s.sweepAll()
				return state.later
			}},
			{"an hour later, and it is asked for before a sweep", func(t *testing.T, s *Store, _ string) string {
				s.now = fixedClock(now.Add(StagingTTL))
				want := unknown // whatever cannot be read of it: its time is over
				if state.name == "a date just ahead" {
					want = ""
				}
				_, err := s.Staged(testKey, w.staged.Commit)
				answer(t, err, want)
				return stays
			}},
			{"the same commit again", func(t *testing.T, s *Store, _ string) string { return again(t, s) }},
			{"the same commit again, and its files cannot be changed", func(t *testing.T, s *Store, dir string) string {
				frozen(t, dir)
				return again(t, s)
			}},
			{"the same commit again, and nothing can be renamed", func(t *testing.T, s *Store, dir string) string {
				if kept || whole && state.again == fresh { // nothing in staging is
					return again(t, s)
				}
				if state.again == mended {
					when(t, s, "mend", "", func(string) { frozen(t, dir) })
					was := looksLike(dir)
					_, err := send(t, s, w.bundle)
					answer(t, err, fails)
					// It may have got the directories it lacked, with nothing in them.
					for _, name := range slices.Backward(slices.Sorted(maps.Keys(looksLike(dir)))) {
						if _, had := was[name]; !had {
							if err := errors.Join(os.Chmod(filepath.Dir(dir+name), 0o700), syscall.Rmdir(dir+name)); err != nil {
								t.Error(err)
							}
						}
					}
					return stays
				}
				staging := filepath.Dir(dir)
				when(t, s, "place", "", func(string) { _ = os.Chmod(staging, 0o500) })
				_, err := send(t, s, w.bundle)
				answer(t, err, fails)
				_ = os.Chmod(staging, 0o700)
				return state.sweep
			}},
			{"the same commit again, and the new one is lost", func(t *testing.T, s *Store, _ string) string {
				if kept {
					return again(t, s)
				}
				when(t, s, "place", "", func(path string) { // under the lock, so that no sweep sees it half done
					if release, err := dirlock.Try(s.stagingDir(testKey), stagingLock); err == nil {
						release()
						t.Error("the lock is free")
					}
					_ = os.RemoveAll(path)
				})
				_, err := send(t, s, w.bundle)
				answer(t, err, fails)
				return state.sweep // there is one before it
			}},
			// Nobody asks git what waits there, so what git does then, or
			// whether there is one, makes no difference.
			{"the same commit again, and no git can be started once it is checked", func(t *testing.T, s *Store, _ string) string {
				was, log := s.git.exec.Path, filepath.Join(t.TempDir(), "log")
				when(t, s, "wait", "", func(string) {
					asGit(t, s, `case "$*" in version) ;; *) echo "$*" >> '`+log+`'; exit 1;; esac`)
				})
				got, err := send(t, s, w.bundle)
				still(s).git.exec.Path = was
				if asked, _ := os.ReadFile(log); len(asked) != 0 {
					t.Errorf("git was asked: %s", asked)
				}
				return told(t, s, got, err, state.again)
			}},
			{"the same commit again, and its hour ends meanwhile", clock(StagingTTL + time.Minute)},
			{"the same commit again, and the clock is set back meanwhile", clock(-time.Hour)},
			{"the same commit again, and seven others came later", eighth(at)},
			{"the same commit again, and seven others came before", eighth(at.Add(-time.Minute))},
			{"the same commit again, and the clock is wrong meanwhile, and behind", wrong(-2 * time.Hour)},
			{"the same commit again, and the clock is wrong meanwhile, and ahead", wrong(StagingTTL + time.Minute)},
			{"the same commit again, and the process ends before it is placed", placing("place", there[state.sweep], state.sweep)},
			{"the same commit again, and the process ends when its objects are whole", placing("mended", maxStaged, state.again)},
			{"the same commit again, and the process ends when it is placed", placing("placed", maxStaged, fresh)},
			{"a ninth upload, and the process ends before it is placed", ends("place", w.other, maxStaged-1, there[state.sweep], state.sweep)},
			{"a ninth upload, and the process ends when it is placed", ends("placed", w.other, maxStaged-1, maxStaged, state.ninth)},
			{"nine wait, and a start", func(t *testing.T, s *Store, dir string) string {
				others(t, filepath.Dir(dir), maxStaged, now)
				s.sweepAll()
				if names := commits(t, s); len(names) != maxStaged {
					t.Errorf("waiting: %v", names)
				}
				return state.ninth
			}},
			{"nine wait, and a start that cannot list them", func(t *testing.T, s *Store, dir string) string {
				staging := filepath.Dir(dir)
				others(t, staging, maxStaged, now)
				when(t, s, "list", staging, func(string) { unlisted(t, s, staging, "") })
				s.sweepAll()
				s.step = func(string, string) {}
				_ = os.Chmod(staging, 0o700)
				if n := len(commits(t, s)); n != there[state.sweep]+1 {
					t.Errorf("%d wait", n)
				}
				return state.sweep
			}},
			{"a ninth upload", ninth("", nil, "", state.ninth)},
			{"a ninth upload, and seven others came before", func(t *testing.T, s *Store, dir string) string {
				others(t, filepath.Dir(dir), maxStaged-1, at.Add(-time.Minute))
				_, err := send(t, s, w.other)
				answer(t, err, "")
				if names := commits(t, s); len(names) != maxStaged {
					t.Errorf("waiting: %v", names)
				}
				if state.publication == unknown || state.name == "another outcome" {
					return goes // it can never be published, and they can
				}
				if state.publication == unreadable && state.time.Equal(old) {
					return goes // nothing but the directory's date is known
				}
				return stays // the oldest of them goes
			}},
			{"a ninth upload, and staging cannot be listed", ninth("list", unlisted, fails, state.sweep)},
			{"a ninth upload, and staging cannot be listed when it is placed", ninth("place", unlisted, "", state.ninth)},
			{"a ninth upload, and it is lost", ninth("place", lost, fails, state.sweep)},
			{"a ninth upload, and the clock is set forward meanwhile", ninth("place", set(2*StagingTTL), fails, state.sweep)},
			{"a ninth upload, and the clock is set back meanwhile", ninth("place", set(-time.Hour), fails, state.sweep)},
			{"a publication", func(t *testing.T, s *Store, _ string) string {
				st, err := s.CheckAgain(context.Background(), testKey, w.staged.Commit)
				answer(t, err, state.publication)
				if err == nil {
					answer(t, s.Promote(context.Background(), testKey, st), "")
				}
				return state.sweep // one is due by now
			}},
			{"a publication, and the same commit again", func(t *testing.T, s *Store, _ string) string {
				st, err := s.CheckAgain(context.Background(), testKey, w.staged.Commit)
				answer(t, err, state.publication)
				if err == nil {
					answer(t, s.Promote(context.Background(), testKey, st), "")
				}
				got, err := send(t, s, w.bundle)
				return told(t, s, got, err, state.again)
			}},
			{"a publication, and the same commit again, and the new one is lost", func(t *testing.T, s *Store, _ string) string {
				if kept {
					return again(t, s)
				}
				_ = checkAgain(s, w.staged.Commit)
				when(t, s, "place", "", func(path string) { _ = os.RemoveAll(path) })
				_, err := send(t, s, w.bundle)
				answer(t, err, fails)
				return state.sweep
			}},
			{"a sweep, and a publication a day later", func(t *testing.T, s *Store, _ string) string {
				s.sweepAll()
				s.now = fixedClock(at.Add(24*time.Hour + 10*time.Second))
				_, err := s.CheckAgain(context.Background(), testKey, w.staged.Commit)
				if state.name == "every date ahead" {
					// Its dates agree and are there now: it waits its hour,
					// and was checked again.
					answer(t, err, "")
					return stays
				}
				answer(t, err, unknown)
				if state.later == stays && state.name == "a date ahead" {
					return stays // of no use, and removed an hour after that date
				}
				return goes
			}},
			{"a rollback that makes the same commit and fails", func(t *testing.T, s *Store, _ string) string {
				s.now = fixedClock(at)
				rollsBackInVain(t, s, w)
				return state.rollback
			}},
		} {
			t.Run(state.name+"/"+event.name, func(t *testing.T) {
				t.Parallel() // each has a store of its own
				s := w.copied(t, now)
				dir := filepath.Join(s.stagingDir(testKey), w.staged.Commit)
				state.do(t, dir)
				file, at := filepath.Join(dir, stagedFile), state.time.Add(state.file)
				if err := os.Chtimes(file, at, at); err != nil && !errors.Is(err, fs.ErrNotExist) {
					t.Fatal(err)
				}
				if err := os.Chtimes(dir, state.time, state.time); err != nil {
					t.Fatal(err)
				}
				was := bytesUnder(dir)
				// Under mu nothing waits for the directory's lock.
				s.step = func(step, _ string) {
					if step == "wait" {
						if !s.mu.TryLock() {
							t.Error("the lock is waited for under mu")
							return
						}
						s.mu.Unlock()
					}
				}

				if slices.Contains(wholly, event.name) {
					uploads.Store(s, true)
				}
				end := event.do(t, s, dir)
				is := bytesUnder(dir)
				switch end {
				case stays:
					if fmt.Sprint(is) != fmt.Sprint(was) {
						t.Errorf("it did not stay as it was: %d names, now %d", len(was), len(is))
					}
				case goes:
					if len(is) != 0 {
						t.Errorf("left under its name: %d names", len(is))
					}
				case fresh, mended:
					// Another process can publish it.
					next := newStoreOn(t, s.root, &fakeScanner{})
					next.now = s.now
					st, err := next.CheckAgain(context.Background(), testKey, w.staged.Commit)
					if err != nil || end == fresh && !st.StagedAt.Equal(s.now()) || end == mended && !st.StagedAt.Equal(w.at) {
						t.Fatalf("it waits as %+v, %v", st, err)
					}
					if err := next.Promote(context.Background(), testKey, st); err != nil {
						t.Error(err)
					}
				}
				// What could not be removed is not a commit that waits, and
				// goes when it can.
				opened(filepath.Dir(dir))
				still(s).now = fixedClock(s.now().Add(30 * time.Minute))
				s.sweepAll()
				for _, name := range waiting(t, s) {
					if strings.HasPrefix(name, incomingPrefix) {
						t.Errorf("%s is left", name)
					}
				}
			})
		}
	}
}

// An upload that was answered waits, whatever a sweep had decided before it:
// one of the same process, or of another on the same store.
func TestASweepTakesOnlyWhatItLookedAt(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	for _, name := range []string{"one process", "two"} {
		t.Run(name, func(t *testing.T) {
			later := w.at.Add(StagingTTL + time.Minute)
			sweeps := w.copied(t, w.at)
			takes := sweeps
			if name == "two" {
				takes = newStoreOn(t, sweeps.root, &fakeScanner{})
			}
			sweeps.now, takes.now = fixedClock(later), fixedClock(later)
			// The upload was received and checked, and is about to wait.
			tmp, err := os.MkdirTemp(sweeps.stagingDir(testKey), incomingPrefix)
			if err := errors.Join(err, os.CopyFS(filepath.Join(tmp, "objects"),
				os.DirFS(filepath.Join(sweeps.stagingDir(testKey), w.staged.Commit, "objects"))), os.Chtimes(tmp, later, later)); err != nil {
				t.Fatal(err)
			}
			answered, held := make(chan error, 1), make(chan struct{})
			var once sync.Once
			var decided atomic.Bool
			step := func(step, _ string) {
				switch step {
				case "over":
					// The sweep has decided. The upload goes on until it is
					// answered, or until it has to wait for the sweep.
					decided.Store(true)
					go func() {
						_, err := takes.wait(context.Background(), testKey, &room{tmp, func() {}}, w.staged)
						answered <- err
						once.Do(func() { close(held) })
					}()
					<-held
				case "wait":
					// It has to wait only when the lock is not free.
					release, err := dirlock.Try(sweeps.stagingDir(testKey), stagingLock)
					if err == nil {
						release()
					} else if decided.Load() {
						once.Do(func() { close(held) })
					}
				}
			}
			sweeps.step, takes.step = step, step
			sweeps.sweepAll()
			select {
			case <-held:
			default:
				t.Fatal("nothing was over")
			}
			if err := <-answered; err != nil {
				t.Fatal(err)
			}
			st, err := takes.Staged(testKey, w.staged.Commit)
			if err != nil || !st.StagedAt.Equal(later) {
				t.Fatalf("it waits as %+v, %v", st, err)
			}
			if err := takes.Promote(context.Background(), testKey, st); err != nil {
				t.Error(err)
			}
		})
	}
}

// A clock that is set back does not end the sweeps until it has caught up.
func TestASweepIsDueWhenTheClockWasSetBack(t *testing.T) {
	s := newStore(t)
	at := time.Now()
	s.now = fixedClock(at)
	s.lastSweep = at
	at = at.Add(-24 * time.Hour)
	s.now = fixedClock(at)
	s.sweepDue()
	s.sweeping.Wait()
	if !s.lastSweep.Equal(at) {
		t.Errorf("last swept at %v, and it is %v", s.lastSweep, at)
	}
}

// Somebody has the lock of the scope's staging directory. A sweep and a
// start pass it by, a publication and a rollback do not need it, and an
// upload is told to come again when its own time is over. What waits stays.
func TestTheLockOfStagingIsHeld(t *testing.T) {
	w := aWaitingScope(t)
	defer func(was time.Duration) { discardWait = was }(discardWait)
	discardWait = time.Millisecond
	ctx := context.Background()
	for name, do := range map[string]func(*testing.T, *Store){
		"a sweep": func(_ *testing.T, s *Store) {
			s.now = fixedClock(w.at.Add(2 * StagingTTL))
			s.sweepAll()
		},
		"a start": func(t *testing.T, s *Store) { newStoreOn(t, s.root, &fakeScanner{}) },
		"an upload": func(t *testing.T, s *Store) {
			ctx, cancel := context.WithCancel(ctx)
			defer cancel()
			s.step = func(step, _ string) {
				if step == "wait" {
					cancel()
				}
			}
			if _, err := s.Receive(ctx, testKey, w.head.Commit, bytes.NewReader(w.other)); !errors.Is(err, ErrBusy) {
				t.Errorf("answered %v", err)
			}
		},
		"a publication": func(t *testing.T, s *Store) {
			st, err := s.CheckAgain(ctx, testKey, w.staged.Commit)
			if err := errors.Join(err, s.Promote(ctx, testKey, st)); err != nil {
				t.Error(err)
			}
			s.Discard(testKey, st.Commit)
		},
		"a rollback": func(t *testing.T, s *Store) {
			made, err := s.Restore(ctx, testKey, w.head.Commit, w.first.Commit, restoredFirst)
			if err := errors.Join(err, s.PromoteRestored(ctx, testKey, made)); err != nil {
				t.Error(err)
			}
			s.Drop(made)
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := w.copied(t, w.at)
			release, err := dirlock.Try(s.stagingDir(testKey), stagingLock)
			if err != nil {
				t.Fatal(err)
			}
			defer release()
			dir := filepath.Join(s.stagingDir(testKey), w.staged.Commit)
			was := looksLike(dir)
			do(t, s)
			if fmt.Sprint(looksLike(dir)) != fmt.Sprint(was) {
				t.Error("it did not stay as it was")
			}
			if got := waiting(t, s); len(got) != 1 {
				t.Errorf("staging holds %v", got)
			}
		})
	}
}

// A lock that cannot be taken at all is a fault of the server, not a reason
// to go on without: nothing gets a place, and what waits stays.
func TestTheLockOfStagingCannotBeTaken(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	s := w.copied(t, w.at)
	staging := s.stagingDir(testKey)
	s.step = func(step, _ string) {
		if step == "wait" {
			_ = os.Chmod(staging, 0o300)
			if d, err := os.Open(staging); err == nil {
				_ = d.Close()
				t.Skip("this user, or this system, opens it anyway")
			}
		}
	}
	_, err := s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(w.other))
	if err == nil || errors.Is(err, ErrBusy) || len(violationsOf(err)) != 0 {
		t.Errorf("answered %v", err)
	}
	still(s).now = fixedClock(w.at.Add(2 * StagingTTL))
	s.sweepAll()
	opened(staging)
	for _, name := range waiting(t, s) {
		if name != w.staged.Commit && !strings.HasPrefix(name, incomingPrefix) {
			t.Errorf("%s waits", name)
		}
	}
	if _, err := os.Stat(filepath.Join(staging, w.staged.Commit, stagedFile)); err != nil {
		t.Error(err)
	}
}

// A publication takes no lock, and what it publishes may be taken away
// meanwhile, for a ninth upload or for its time. Then the commit gets into
// the repository whole, or nothing does. That is a fault here and no refusal: a
// Worker tries again at its interval. Who asks after that is told to upload it.
func TestAWaitingCommitIsTakenAwayDuringItsPublication(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	for _, c := range []struct {
		at, want string
	}{
		{"read", gitFailed}, // before git has read it
		{"have", ""},        // after
	} {
		t.Run(c.at, func(t *testing.T) {
			s := w.copied(t, w.at)
			before := stored(t, s)
			when(t, s, c.at, "", func(string) { s.Discard(testKey, w.staged.Commit) })
			if err := s.Promote(context.Background(), testKey, w.staged); ends(err) != c.want || errors.Is(err, ErrUnknownCommit) {
				t.Fatalf("got %v", err)
			}
			if _, err := s.Staged(testKey, w.staged.Commit); !errors.Is(err, ErrUnknownCommit) {
				t.Errorf("asked again: %v", err)
			}
			after := stored(t, s)
			if c.want != "" && len(after) != len(before) {
				t.Errorf("the repository held %d objects and holds %d", len(before), len(after))
			}
			if c.want == "" && after[w.staged.Commit] != 1 {
				t.Error("the repository does not hold the commit")
			}
			if out, err := s.git.run(context.Background(), view{gitDir: s.repoDir(testKey)}, nil, "fsck", "--strict", "--no-dangling"); err != nil {
				t.Errorf("git fsck: %v %s", err, out)
			}
		})
	}
}

// The same while it is checked again, whatever the check comes to.
func TestAWaitingCommitIsTakenAwayDuringItsCheck(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	s := w.copied(t, w.at)
	fails := errors.New("the scanner is gone")
	s.scanner = scannerFunc(func(string) ([]finding, error) { return nil, fails })
	if err := checkAgain(s, w.staged.Commit); !errors.Is(err, fails) {
		t.Fatalf("while it waits: %v", err)
	}
	still(s).scanner = scannerFunc(func(string) ([]finding, error) {
		s.Discard(testKey, w.staged.Commit)
		return nil, fails
	})
	if err := checkAgain(s, w.staged.Commit); !errors.Is(err, fails) || errors.Is(err, ErrUnknownCommit) {
		t.Errorf("taken away: %v", err)
	}
	if err := checkAgain(s, w.staged.Commit); !errors.Is(err, ErrUnknownCommit) {
		t.Errorf("asked again: %v", err)
	}
}

// A record is that of the commit whose name its directory has. A directory
// that somebody copied under another name says nothing about that one.
func TestTheRecordOfAnotherCommitSaysNothing(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	s := w.copied(t, w.at)
	other := strings.Repeat("0", len(w.staged.Commit))
	staging := s.stagingDir(testKey)
	if err := os.CopyFS(filepath.Join(staging, other), os.DirFS(filepath.Join(staging, w.staged.Commit))); err != nil {
		t.Fatal(err)
	}
	if st, err := s.Staged(testKey, other); !errors.Is(err, ErrUnknownCommit) {
		t.Errorf("it waits as %+v (%v)", st, err)
	}
	if _, err := s.Staged(testKey, w.staged.Commit); err != nil {
		t.Errorf("the one it was copied from: %v", err)
	}
}

// What could not be removed is removed by the next sweep that can, however
// new it is.
func TestWhatCouldNotBeRemovedIsTriedAgain(t *testing.T) {
	t.Parallel()
	s := newStore(t)
	staging := s.stagingDir(testKey)
	left := filepath.Join(staging, incomingPrefix+"left")
	if err := errors.Join(os.MkdirAll(filepath.Join(left, "objects"), 0o700), os.Chmod(left, 0o500)); err != nil {
		t.Fatal(err)
	}
	remove(left)
	if _, err := os.Lstat(left); err != nil {
		t.Skip("this user, or this system, removes it anyway")
	}
	opened(staging)
	s.sweep(staging)
	if _, err := os.Lstat(left); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("it is still there: %v", err)
	}
}

// What was put aside and is no directory is no request's. It goes when it is old,
// and of a link the link alone: what is behind it is not even asked for its lock.
func TestWhatIsLeftAndIsNoDirectoryGoes(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		link bool
		make func(t *testing.T, path string) error
	}{
		"a file":            {false, func(_ *testing.T, path string) error { return os.WriteFile(path, nil, 0o600) }},
		"a link to a file":  {true, func(_ *testing.T, path string) error { return os.WriteFile(path, nil, 0o600) }},
		"a link to nothing": {true, func(*testing.T, string) error { return nil }},
		"a link to a directory somebody has locked": {true, func(t *testing.T, path string) error {
			if err := os.Mkdir(path, 0o755); err != nil {
				return err
			}
			free, err := dirlock.Try(path, stagingLock)
			if err == nil {
				t.Cleanup(free)
			}
			return err
		}},
	} {
		t.Run(name, func(t *testing.T) {
			s := newStore(t)
			staging := s.stagingDir(testKey)
			left := filepath.Join(staging, incomingPrefix+"left")
			path := left
			if c.link {
				path = filepath.Join(t.TempDir(), "behind")
			}
			if err := errors.Join(os.MkdirAll(staging, 0o700), c.make(t, path)); err != nil {
				t.Fatal(err)
			}
			if c.link {
				if err := os.Symlink(path, left); err != nil {
					t.Skip(err)
				}
			}
			was := asItStands(path)
			s.sweep(staging)
			if _, err := os.Lstat(left); err != nil {
				t.Errorf("it is new, and is not there: %v", err)
			}
			s.now = fixedClock(time.Now().Add(time.Hour))
			s.sweep(staging)
			if names, _ := filepath.Glob(filepath.Join(staging, incomingPrefix+"*")); len(names) != 0 {
				t.Errorf("there is %v", names)
			}
			if c.link && asItStands(path) != was {
				t.Error("what is behind the link was changed")
			}
		})
	}
}

// The directory of a request is there as long as the request, whatever the
// clock of who sweeps says: a computer that slept, or one that was set, has
// an hour pass in a moment. What a dead server left goes when it is old.
func TestARequestKeepsItsDirectory(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := aWaitingScope(t)
	sweeps := func(t *testing.T, s *Store, by time.Duration) {
		t.Helper()
		other := newStoreOn(t, s.root, &fakeScanner{})
		other.now = fixedClock(time.Now().Add(by))
		other.sweepAll()
	}
	t.Run("an upload", func(t *testing.T) {
		s := w.copied(t, w.at)
		seen := watch(s)
		seen.before = func() { sweeps(t, s, time.Hour) }
		st, err := s.Receive(ctx, testKey, w.head.Commit, bytes.NewReader(w.other))
		if err := errors.Join(err, s.Promote(ctx, testKey, st)); err != nil || len(seen.looks) == 0 {
			t.Errorf("got %v", err)
		}
	})
	t.Run("a rollback", func(t *testing.T) {
		s := w.copied(t, w.at)
		made, err := s.Restore(ctx, testKey, w.head.Commit, w.first.Commit, restoredFirst)
		if err != nil {
			t.Fatal(err)
		}
		defer s.Drop(made)
		sweeps(t, s, time.Hour)
		if err := s.PromoteRestored(ctx, testKey, made); err != nil {
			t.Errorf("got %v", err)
		}
	})
	t.Run("a dead server", func(t *testing.T) {
		s := w.copied(t, w.at)
		// Its date may be ahead of the clock as well.
		for _, c := range []struct {
			by    time.Duration
			there bool
		}{{unfinished - time.Minute, true}, {unfinished + time.Minute, false}, {time.Minute - unfinished, true}, {-time.Minute - unfinished, false}} {
			left, err := os.MkdirTemp(s.stagingDir(testKey), incomingPrefix)
			if err != nil {
				t.Fatal(err)
			}
			sweeps(t, s, c.by)
			if _, err := os.Stat(left); (err == nil) != c.there {
				t.Errorf("after %v: %v", c.by, err)
			}
			if err := os.RemoveAll(left); err != nil {
				t.Fatal(err)
			}
		}
		// Whether somebody has its lock cannot be asked: that is not a no. One
		// that may be written to could be renamed on every system.
		for _, mode := range []os.FileMode{0, 0o300} {
			left, err := os.MkdirTemp(s.stagingDir(testKey), incomingPrefix)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(left, mode); err != nil {
				t.Fatal(err)
			}
			if _, err := os.ReadDir(left); err == nil {
				anyway(t)
			}
			sweeps(t, s, time.Hour)
			if _, err := os.Lstat(left); err != nil {
				t.Errorf("%v: its lock could not be asked for: %v", mode, err)
			}
		}
	})
}

// A git that does not end by itself says nothing of what was sent, whichever
// of its runs it is: the request fails, and nobody is told that the content
// was refused. The next one is served.
func TestAGitThatIsKilledRefusesNothing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := aWaitingScope(t)
	for name, do := range map[string]func(*Store) error{
		"an upload": func(s *Store) error {
			_, err := s.Receive(ctx, testKey, w.head.Commit, bytes.NewReader(w.other))
			return err
		},
		"a rollback": func(s *Store) error {
			made, err := s.Restore(ctx, testKey, w.head.Commit, w.first.Commit, restoredFirst)
			s.Drop(made)
			return err
		},
		"a check of what waits": func(s *Store) error {
			_, err := s.CheckAgain(ctx, testKey, w.staged.Commit)
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			git := newStore(t).git.exec.Path
			runs := 0
			for ; ; runs++ {
				s := w.copied(t, w.at)
				// The run after as many as runs is killed, the others are git's.
				dir := t.TempDir()
				path, count := filepath.Join(dir, "git"), filepath.Join(dir, "count")
				script := fmt.Sprintf("#!/bin/sh\necho >> '%s'\n[ $(wc -l < '%s') -eq %d ] && kill -9 $$\nexec '%s' \"$@\"\n", count, count, runs+1, git)
				testprogram.Write(t, path, script)
				s.git.exec.Path = path
				if err := exec.Command(path, "version").Run(); err == nil && runs == 0 {
					t.Skip("this system runs no script")
				}
				_ = os.Remove(count)
				was := waiting(t, s)
				err := do(s)
				if err == nil {
					break
				}
				var refused *RejectedError
				if errors.As(err, &refused) || errors.Is(err, ErrUnknownCommit) {
					t.Errorf("run %d is killed: %v", runs+1, err)
				}
				if class := telemetry.Class(err); class != "git.failed" && class != telemetry.CodeStoreUnreadable {
					t.Errorf("run %d is killed: the log says %s of %v", runs+1, class, err)
				}
				if is := waiting(t, s); !slices.Equal(is, was) {
					t.Errorf("run %d is killed: %v waits, and before %v", runs+1, is, was)
				}
			}
			if runs == 0 {
				t.Error("git did not run")
			}
		})
	}
}

// Nor does one that cannot be started. The pack was not taken either.
func TestAGitThatDoesNotStartRefusesNothing(t *testing.T) {
	t.Parallel()
	s := newStore(t)
	s.git.exec.Path = filepath.Join(t.TempDir(), "not here")
	err := s.take(context.Background(), view{gitDir: t.TempDir(), quarantine: filepath.Join(t.TempDir(), "objects")}, bytes.NewReader(nil), func() (bool, error) {
		t.Error("whose fault it is was asked")
		return true, nil
	})
	if err == nil || violationsOf(err) != nil {
		t.Errorf("got %v", err)
	}
}

// An upload whose time ends before it asks for the lock did not find it
// held, and the log does not say so. One that waited for it in vain did.
func TestALockThatIsFreeIsNotCalledHeld(t *testing.T) {
	s := aWaitingScope(t).copied(t, time.Now())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.own(ctx, s.stagingDir(testKey)); !errors.Is(err, ErrBusy) || errors.Is(err, errStagingHeld) {
		t.Errorf("got %v", err)
	}
	release, err := dirlock.Try(s.stagingDir(testKey), stagingLock)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	ctx, cancel = context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if _, err := s.own(ctx, s.stagingDir(testKey)); !errors.Is(err, ErrBusy) || !errors.Is(err, errStagingHeld) {
		t.Errorf("held: got %v", err)
	}
}

type noDatabase struct{ tenant.Beginner }

// What a sweep sets aside for the limit is said once, with the scope and the
// number: at the start, or by the next upload.
func TestWhatIsSetAsideForTheLimitIsLogged(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	s := w.copied(t, w.at)
	more := func(from, to int) {
		t.Helper()
		for n := from; n < to; n++ {
			commit := strings.Repeat(fmt.Sprintf("%x", n), 40)
			raw, _ := json.Marshal(Staged{Commit: commit, StagedAt: w.at})
			dir := filepath.Join(s.stagingDir(testKey), commit)
			if err := errors.Join(os.Mkdir(dir, 0o700), os.WriteFile(filepath.Join(dir, stagedFile), raw, 0o600)); err != nil {
				t.Fatal(err)
			}
		}
	}
	var log bytes.Buffer
	said := func(when string, count int) {
		t.Helper()
		got := log.String()
		log.Reset()
		if count == 0 {
			if got != "" {
				t.Errorf("%s the log says %q", when, got)
			}
			return
		}
		scope := tenant.FormatID(testKey.ScopeID)
		if strings.Count(got, "\n") != 1 || !strings.Contains(got, fmt.Sprint(scope)) || !strings.Contains(got, fmt.Sprintf("count=%d", count)) {
			t.Errorf("%s the log says %q", when, got)
		}
	}
	start := func() *Service {
		t.Helper()
		svc, err := NewService(noDatabase{}, nil, newStoreOn(t, s.root, &fakeScanner{}), &Signer{}, slog.New(slog.NewTextHandler(&log, nil)))
		if err != nil {
			t.Fatal(err)
		}
		return svc
	}
	more(0, maxStaged+1)
	start()
	said("at a start", 2)
	svc := start()
	said("at the next", 0)

	upload := func() {
		t.Helper()
		if _, err := svc.receive(context.Background(), tenant.Scope{TenantID: testKey.TenantID}, testKey.ScopeID, w.head.Commit, bytes.NewReader(w.bundle)); err != nil {
			t.Fatal(err)
		}
	}
	more(maxStaged+2, maxStaged+5)
	upload()
	said("after an upload", 3)
	upload()
	said("after another", 0)
}
