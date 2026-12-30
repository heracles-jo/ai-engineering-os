package configrepo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// everyFile is the files under dir, with what is in them.
func everyFile(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := os.ReadFile(path)
		out[path] = string(raw)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// leftWaiting has one process check files and let them wait, and opens the
// store for the next.
func leftWaiting(t *testing.T, files map[string]string) (Staged, *client, *Store, *watched) {
	t.Helper()
	before, c := newStore(t), newClient(t)
	// It does not find what the next one does.
	before.scanner = &without{not: func(_ string, f finding) bool { return f.Rule == "fake-token" }}
	c.revision(files)
	staged, err := before.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle("")))
	if err != nil {
		t.Fatal(err)
	}
	if !before.Checked(testKey, staged) {
		t.Error("the process that checked it does not know")
	}
	s := newStoreOn(t, before.root, &fakeScanner{})
	if s.Checked(testKey, staged) {
		t.Error("the next process says it checked it")
	}
	return staged, c, s, watch(s)
}

func TestAWaitingCommitIsCheckedAgain(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	t.Run("and passes once", func(t *testing.T) {
		staged, _, s, seen := leftWaiting(t, basic)
		there := everyFile(t, s.stagingDir(testKey))
		for range 2 {
			if err := checkAgain(s, staged.Commit); err != nil || !s.Checked(testKey, staged) {
				t.Fatalf("got %v", err)
			}
		}
		if !slices.Equal(seen.looks, []string{scanNeutral, scanNamed}) {
			t.Errorf("looked at %v", seen.looks)
		}
		if now := everyFile(t, s.stagingDir(testKey)); fmt.Sprint(now) != fmt.Sprint(there) {
			t.Error("what waits was changed")
		}
		// In another scope the same commit is another one.
		other := RepoKey{TenantID: testKey.TenantID, ScopeID: tenant.ID{9}}
		if s.Checked(other, staged) {
			t.Error("another scope's counts")
		}
		// Nor is it the one that was checked when its record says otherwise.
		changed := staged
		changed.ManifestHash = strings.Repeat("0", 64)
		if s.Checked(testKey, changed) {
			t.Error("another record counts")
		}
	})
	t.Run("and breaks a rule", func(t *testing.T) {
		staged, _, s, _ := leftWaiting(t, map[string]string{"a.md": "token: " + fakeToken() + "\n"})
		there := everyFile(t, s.stagingDir(testKey))
		if err := checkAgain(s, staged.Commit); !slices.Equal(says(err), []string{"secret.fake-token a.md:1"}) || s.Checked(testKey, staged) {
			t.Fatalf("got %v", err)
		}
		if now := everyFile(t, s.stagingDir(testKey)); fmt.Sprint(now) != fmt.Sprint(there) {
			t.Error("what waits was changed")
		}
	})
	t.Run("built on a head", func(t *testing.T) {
		before, c := newStore(t), newClient(t)
		c.revision(basic)
		first := publish(t, before, c, "")
		c.revision(map[string]string{"b.md": "b\n"})
		staged, err := before.Receive(ctx, testKey, first.Commit, bytes.NewReader(c.bundle(first.Commit)))
		if err != nil {
			t.Fatal(err)
		}
		s := newStoreOn(t, before.root, &fakeScanner{})
		if err := checkAgain(s, staged.Commit); err != nil || !s.Checked(testKey, staged) {
			t.Errorf("got %v", err)
		}
	})
}

// The check that cannot be done is no answer: not that it passed, and not
// that it broke a rule. The commit waits.
func TestAWaitingCommitThatCannotBeChecked(t *testing.T) {
	for name, c := range map[string]struct {
		breaks func(t *testing.T, s *Store, dir string)
		is     func(error) bool
		waits  bool
	}{
		"a file is not scanned to its end": {func(_ *testing.T, s *Store, _ string) {
			s.scanner = &without{not: func(string, finding) bool { return true }}
		}, func(err error) bool { return telemetry.Class(err) == telemetry.CodeScanFailed }, true},
		"there is no room for the copies": {func(t *testing.T, s *Store, _ string) {
			scansIn(s, scanPlace{dir: filepath.Join(t.TempDir(), "none"), records: s.scans.records})
		}, func(err error) bool { return telemetry.Class(err) == telemetry.CodeScanFailed }, true},
		"no turn": {func(_ *testing.T, s *Store, _ string) {
			s.turnWait = time.Millisecond
			for range maxChecks {
				s.checks <- struct{}{}
			}
		}, func(err error) bool { return errors.Is(err, ErrBusy) }, true},
		"its objects are gone": {func(t *testing.T, _ *Store, dir string) {
			if err := os.RemoveAll(filepath.Join(dir, "objects", "pack")); err != nil {
				t.Fatal(err)
			}
		}, func(err error) bool { return telemetry.Class(err) == telemetry.CodeStoreUnreadable }, true},
		"its record says another manifest": {func(t *testing.T, _ *Store, dir string) {
			file := filepath.Join(dir, stagedFile)
			raw, err := os.ReadFile(file)
			var st Staged
			if err := errors.Join(err, json.Unmarshal(raw, &st)); err != nil {
				t.Fatal(err)
			}
			st.ManifestHash = strings.Repeat("0", 64)
			raw, _ = json.Marshal(st)
			if err := os.WriteFile(file, raw, 0o600); err != nil {
				t.Fatal(err)
			}
		}, func(err error) bool { return strings.Contains(err.Error(), "its record") }, true},
		"its record says another parent": {func(t *testing.T, _ *Store, dir string) {
			st, err := readRecord(filepath.Dir(dir), filepath.Base(dir))
			st.Parent = strings.Repeat("ab", 20)
			if err := errors.Join(err, writeRecord(dir, st)); err != nil {
				t.Fatal(err)
			}
		}, func(err error) bool { return strings.Contains(err.Error(), "its record") }, true},
		"it is gone": {func(t *testing.T, _ *Store, dir string) {
			if err := os.RemoveAll(dir); err != nil {
				t.Fatal(err)
			}
		}, func(err error) bool { return errors.Is(err, ErrUnknownCommit) }, false},
		"it goes before it is read": {func(t *testing.T, s *Store, dir string) {
			s.now = func() time.Time {
				if len(s.checks) > 0 { // it has its place, and its record was read
					_ = os.RemoveAll(dir)
				}
				return time.Now()
			}
		}, func(err error) bool { return errors.Is(err, ErrUnknownCommit) }, false},
	} {
		t.Run(name, func(t *testing.T) {
			staged, _, s, _ := leftWaiting(t, basic)
			c.breaks(t, s, filepath.Join(s.stagingDir(testKey), staged.Commit))
			err := checkAgain(s, staged.Commit)
			if err == nil || !c.is(err) || violationsOf(err) != nil {
				t.Errorf("got %v", err)
			}
			if s.Checked(testKey, staged) {
				t.Error("it counts as checked")
			}
			if _, err := s.Staged(testKey, staged.Commit); (err == nil) != c.waits {
				t.Errorf("it waits: %v", err)
			}
		})
	}
	t.Run("it goes while it is refused", func(t *testing.T) {
		staged, _, s, _ := leftWaiting(t, basic)
		w := &watched{scanner: &saysAll{}, before: func() { s.Discard(testKey, staged.Commit) }}
		s.scanner = w
		if err := checkAgain(s, staged.Commit); violationsOf(err) == nil {
			t.Errorf("got %v", err)
		}
	})
	t.Run("it goes while it is checked", func(t *testing.T) {
		staged, _, s, seen := leftWaiting(t, basic)
		seen.before = func() { s.Discard(testKey, staged.Commit) }
		// All of it was read before: that it is gone the publication sees.
		if err := checkAgain(s, staged.Commit); err != nil {
			t.Errorf("got %v", err)
		}
		if _, err := s.Staged(testKey, staged.Commit); !errors.Is(err, ErrUnknownCommit) {
			t.Errorf("got %v", err)
		}
	})
}

// The same bundle sent to the next process is checked by that one. What
// waited goes on waiting, and is now Checked.
func TestTheSameCommitSentToTheNextProcess(t *testing.T) {
	t.Parallel()
	staged, c, s, seen := leftWaiting(t, basic)
	later := s.now().Add(time.Minute)
	s.now = func() time.Time { return later }
	again, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle("")))
	if err != nil || again != staged || !s.Checked(testKey, again) {
		t.Errorf("got %+v, %v", again, err)
	}
	if !slices.Equal(seen.looks, []string{scanNeutral, scanNamed}) {
		t.Errorf("looked at %v", seen.looks)
	}
	// What this one refuses is not Checked for having been sent.
	staged, c, s, _ = leftWaiting(t, map[string]string{"a.md": fakeToken() + "\n"})
	if _, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle(""))); violationsOf(err) == nil || s.Checked(testKey, staged) {
		t.Errorf("got %v", err)
	}
}

// The store remembers no more than it may, and nothing for longer than a
// commit waits. What it forgot is checked once more.
func TestWhatWasCheckedIsNotKeptForever(t *testing.T) {
	t.Parallel()
	s := newStore(t)
	at := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return at }
	st := func(n int) Staged {
		return Staged{Commit: fmt.Sprintf("%040x", n), ManifestHash: "m", PolicyVersion: PolicyVersion}
	}
	for n := range maxChecked + 1 {
		at = at.Add(time.Millisecond)
		s.remember(testKey, st(n))
	}
	if len(s.checked) != maxChecked || s.Checked(testKey, st(0)) || !s.Checked(testKey, st(1)) || !s.Checked(testKey, st(maxChecked)) {
		t.Errorf("%d are kept", len(s.checked))
	}
	at = at.Add(StagingTTL)
	s.remember(testKey, st(0))
	if len(s.checked) != 1 || !s.Checked(testKey, st(0)) {
		t.Errorf("%d are kept after their time", len(s.checked))
	}
}

// When its time is over what was checked is not kept to be asked for either,
// though nothing was remembered since.
func TestACheckIsOverWithItsTime(t *testing.T) {
	t.Parallel()
	s := newStore(t)
	at := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return at }
	st := Staged{Commit: strings.Repeat("1", 40), ManifestHash: "m", PolicyVersion: PolicyVersion}
	s.remember(testKey, st)
	if at = at.Add(StagingTTL - 1); !s.Checked(testKey, st) {
		t.Error("it was over before its time")
	}
	if at = at.Add(1); s.Checked(testKey, st) {
		t.Error("it counts after its time")
	}
}

// unreadableRecord makes the record of a waiting commit one that cannot be read,
// and returns what makes it as it was. The directory's time stays.
func unreadableRecord(t *testing.T, s *Store, k RepoKey, commit string) (again func()) {
	t.Helper()
	file := filepath.Join(s.stagingDir(k), commit, stagedFile)
	if err := os.Chmod(file, 0); err != nil {
		t.Fatal(err)
	}
	again = func() { _ = os.Chmod(file, 0o600) }
	t.Cleanup(again)
	if _, err := os.ReadFile(file); err == nil {
		anyway(t)
	}
	return again
}

// waits has the store s check a new commit and let it wait.
func waits(t *testing.T, s *Store, text string) (Staged, *client) {
	t.Helper()
	c := newClient(t)
	c.revision(map[string]string{"a.md": text})
	staged, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle("")))
	if err != nil {
		t.Fatal(err)
	}
	return staged, c
}

// What waits is removed when its time is over, and not because it cannot be
// read, or not be understood, just then: neither when the store is opened
// nor by a sweep.
func TestWhatWaitsIsKeptWhenItsRecordCannotBeRead(t *testing.T) {
	t.Parallel()
	is := func(t *testing.T, s *Store, commit string, there bool) {
		t.Helper()
		if _, err := os.Lstat(filepath.Join(s.stagingDir(testKey), commit)); (err == nil) != there {
			t.Errorf("it is there: %v, want %v", err == nil, there)
		}
	}
	// aged sets the times of its directory and of the file in it back.
	aged := func(t *testing.T, s *Store, commit string, by time.Duration) {
		t.Helper()
		at, dir := time.Now().Add(-by), filepath.Join(s.stagingDir(testKey), commit)
		if err := os.Chtimes(filepath.Join(dir, stagedFile), at, at); err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
		if err := os.Chtimes(dir, at, at); err != nil {
			t.Fatal(err)
		}
	}
	write := func(text string) func(*testing.T, *Store, string) func() {
		return func(t *testing.T, s *Store, commit string) func() {
			file := filepath.Join(s.stagingDir(testKey), commit, stagedFile)
			was, err := os.ReadFile(file)
			if err := errors.Join(err, os.WriteFile(file, []byte(text), 0o600)); err != nil {
				t.Fatal(err)
			}
			return func() { _ = os.WriteFile(file, was, 0o600) }
		}
	}
	for name, c := range map[string]struct {
		breaks func(*testing.T, *Store, string) func()
		is     func(error) bool
	}{
		"unreadable": {func(t *testing.T, s *Store, commit string) func() { return unreadableRecord(t, s, testKey, commit) },
			func(err error) bool {
				return telemetry.Class(err) == telemetry.CodeStoreUnreadable && !errors.Is(err, ErrUnknownCommit)
			}},
		"cut short":        {write(`{"commit":`), func(err error) bool { return errors.Is(err, ErrUnknownCommit) }},
		"of another":       {write(`{"commit":"` + strings.Repeat("1", 40) + `","stagedAt":"` + time.Now().UTC().Add(-2*StagingTTL).Format(time.RFC3339) + `"}`), func(err error) bool { return errors.Is(err, ErrUnknownCommit) }},
		"without a record": {gone, func(err error) bool { return errors.Is(err, ErrUnknownCommit) }},
	} {
		t.Run(name, func(t *testing.T) {
			s := newStore(t)
			staged, _ := waits(t, s, "a\n")
			again := c.breaks(t, s, staged.Commit)

			s = newStoreOn(t, s.root, &fakeScanner{}) // sweeps all
			is(t, s, staged.Commit, true)
			waits(t, s, "b\n") // sweeps the scope
			is(t, s, staged.Commit, true)
			if _, err := s.Staged(testKey, staged.Commit); err == nil || !c.is(err) {
				t.Errorf("got %v", err)
			}
			if err := checkAgain(s, staged.Commit); err == nil || !c.is(err) {
				t.Errorf("checked again: %v", err)
			}
			again()
			if got, err := s.Staged(testKey, staged.Commit); err != nil || got != staged {
				t.Errorf("when it can be read again: %+v, %v", got, err)
			}

			// Its time is the latest it has.
			c.breaks(t, s, staged.Commit)
			aged(t, s, staged.Commit, StagingTTL-time.Minute)
			s.sweep(s.stagingDir(testKey))
			is(t, s, staged.Commit, true)
			aged(t, s, staged.Commit, StagingTTL+time.Minute)
			if name == "unreadable" {
				// These dates may have come with a copy: what counts is
				// when it was last changed here, whatever the clock says.
				for _, by := range []time.Duration{0, -2 * StagingTTL, StagingTTL - time.Minute} {
					still(s).now = func() time.Time { return time.Now().Add(by) }
					s.sweep(s.stagingDir(testKey))
					is(t, s, staged.Commit, true)
				}
				still(s).now = func() time.Time { return time.Now().Add(StagingTTL) }
			}
			s.sweep(s.stagingDir(testKey))
			is(t, s, staged.Commit, false)
		})
	}
	t.Run("and one that is over goes by its own time", func(t *testing.T) {
		s := newStore(t)
		staged, _ := waits(t, s, "a\n")
		// A second more: the date in the record has no parts of one.
		still(s).now = func() time.Time { return staged.ExpiresAt().Add(time.Second) }
		s.sweep(s.stagingDir(testKey))
		is(t, s, staged.Commit, false)
	})
}

// The same commit sent again is what its check says now, and not what a
// record of other rules says of it.
func TestTheSameCommitSentAgainIsWhatItsCheckSays(t *testing.T) {
	t.Parallel()
	s := newStore(t)
	staged, c := waits(t, s, "a\n")
	old := staged
	old.PolicyVersion = "0"
	raw, err := json.Marshal(old)
	if err := errors.Join(err, os.WriteFile(filepath.Join(s.stagingDir(testKey), staged.Commit, stagedFile), raw, 0o600)); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle(""))); err != nil || got.PolicyVersion != PolicyVersion {
		t.Errorf("got %+v, %v", got, err)
	}
	if got, err := s.Staged(testKey, staged.Commit); err != nil || got.PolicyVersion != PolicyVersion || !s.Checked(testKey, got) {
		t.Errorf("it waits as %+v, %v", got, err)
	}
}

// gone removes the record, and returns what puts it back.
func gone(t *testing.T, s *Store, commit string) func() {
	t.Helper()
	file := filepath.Join(s.stagingDir(testKey), commit, stagedFile)
	was, err := os.ReadFile(file)
	if err := errors.Join(err, os.Remove(file)); err != nil {
		t.Fatal(err)
	}
	return func() { _ = os.WriteFile(file, was, 0o600) }
}

func checkAgain(s *Store, commit string) error {
	_, err := s.CheckAgain(context.Background(), testKey, commit)
	return err
}

// Eight wait at most, and one that cannot be read is one of them: the oldest
// goes, whatever can be read of it. So there are no more than eight when it
// can be read again.
func TestOneThatCannotBeReadIsOneOfTheEight(t *testing.T) {
	t.Parallel()
	s := newStore(t)
	var all []Staged
	began := time.Now()
	for n := range maxStaged + 2 {
		at := began.Add(time.Duration(n) * time.Second)
		still(s).now = func() time.Time { return at }
		st, _ := waits(t, s, fmt.Sprintf("%d\n", n))
		if err := os.Chtimes(filepath.Join(s.stagingDir(testKey), st.Commit), at, at); err != nil {
			t.Fatal(err)
		}
		all = append(all, st)
		if n == 0 || n == 3 {
			unreadableRecord(t, s, testKey, st.Commit)
		}
		if left := waiting(t, s); len(left) > maxStaged {
			t.Errorf("after %d uploads %d wait", n+1, len(left))
		}
	}
	_ = os.Chmod(filepath.Join(s.stagingDir(testKey), all[3].Commit, stagedFile), 0o600)
	for n, st := range all {
		if _, err := s.Staged(testKey, st.Commit); (err == nil) != (n > 1) {
			t.Errorf("%d waits: %v", n, err)
		}
	}
}

// A check at a publication has what an earlier one could not clear away
// cleared, as an upload has.
func TestACheckAtAPublicationSweepsWhenItIsDue(t *testing.T) {
	staged, _, s, _ := leftWaiting(t, basic)
	old := time.Now().Add(-2 * StagingTTL)
	left := filepath.Join(s.root, "staging", "t", "s", incomingPrefix+"1")
	if err := errors.Join(os.MkdirAll(left, 0o700), os.Chtimes(left, old, old)); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	s.lastSweep = old
	s.mu.Unlock()
	defer s.sweeping.Wait()
	if err := checkAgain(s, staged.Commit); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(left); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("it is still there: %v", err)
	}
}
