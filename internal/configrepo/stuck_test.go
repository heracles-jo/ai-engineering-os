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

	"github.com/heracles-jo/ai-engineering-os/internal/dirlock"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// refused holds the paths no store renames or links in this test process.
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
	link = func(from, to string) error {
		if _, no := refused.Load(from); no {
			return &os.LinkError{Op: "link", Old: from, New: to, Err: syscall.ENOTSUP}
		}
		return os.Link(from, to)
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
			var stuck, waits []string
			for n := range c.stuck {
				dir := putWaiting(t, staging, strings.Repeat(fmt.Sprint(n), 40), w.at.Add(-c.age), c.policy)
				refused.Store(dir, true)
				stuck = append(stuck, filepath.Base(dir))
			}
			for n := range c.others {
				waits = append(waits, filepath.Base(putWaiting(t, staging, strings.Repeat("a", 39)+fmt.Sprint(n), w.at.Add(time.Duration(n-20)*time.Second), PolicyVersion)))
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

// putWaiting has a commit wait in staging since then, with a record and nothing
// else, and gives its directory.
func putWaiting(t *testing.T, staging, commit string, since time.Time, policy string) string {
	t.Helper()
	raw, _ := json.Marshal(Staged{Commit: commit, PolicyVersion: policy, StagedAt: since})
	dir := filepath.Join(staging, commit)
	if err := errors.Join(os.MkdirAll(dir, 0o700), os.WriteFile(filepath.Join(dir, stagedFile), raw, 0o600),
		os.Chtimes(filepath.Join(dir, stagedFile), since, since), os.Chtimes(dir, since, since)); err != nil {
		t.Fatal(err)
	}
	return dir
}

// inTurn has n commits wait in staging, each a second younger than the one
// before. gone says how many went. None may have gone while an older one is there.
func inTurn(t *testing.T, s *Store, n int, at time.Time) (names []string, gone func() int) {
	t.Helper()
	staging := s.stagingDir(testKey)
	for i := range n {
		names = append(names, fmt.Sprintf("%039d%x", 0, i))
		putWaiting(t, staging, names[i], at.Add(time.Duration(i-60)*time.Second), PolicyVersion)
	}
	return names, func() int { t.Helper(); return wentFrom(t, s, names) }
}

func wentFrom(t *testing.T, s *Store, names []string) (n int) {
	t.Helper()
	there := waiting(t, s)
	for i, name := range names {
		if slices.Contains(there, name) {
			continue
		}
		if n++; n != i+1 {
			t.Errorf("%d of them went, and an older one is there", i)
		}
	}
	return n
}

// waits says whether a publication would take what stands under a commit's name,
// and howMany do.
func (s *Store) waits(commit string) bool {
	there, err := s.look(s.stagingDir(testKey), commit)
	return err == nil && there.waits && there.record.PolicyVersion == PolicyVersion
}

func howMany(t *testing.T, s *Store) (n int) {
	t.Helper()
	for _, name := range waiting(t, s) {
		if isObjectID(name) && s.waits(name) {
			n++
		}
	}
	return n
}

// Eight wait. Beside them is what is of no use and cannot be moved, and that is
// sent again: one after the other, or two at once to two servers. At most eight
// wait then too, no younger one goes for an older, and an upload that fails
// costs nobody a place.
func TestAtMostEightWaitWhateverIsSentAgain(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	sent := map[string][]byte{w.staged.Commit: w.bundle, w.otherCommit: w.other}
	for _, use := range []string{"over", "of another policy", "damaged"} {
		for _, stuck := range []int{1, 2, 8} {
			for _, oldest := range []bool{false, true} {
				for _, order := range []string{"in turn", "at once, this one first", "at once, the other first"} {
					t.Run(fmt.Sprintf("%d %s, the oldest that waits too %v, %s", stuck, use, oldest, order), func(t *testing.T) {
						t.Parallel()
						s := w.copied(t, w.at)
						staging := s.stagingDir(testKey)
						names, gone := inTurn(t, s, maxStaged, w.at)
						useless := []string{w.staged.Commit, w.otherCommit}
						for n := range 6 {
							useless = append(useless, strings.Repeat(fmt.Sprint(n+2), 40))
						}
						var refuse []string
						for _, commit := range useless[:stuck] {
							var dir string
							switch use {
							case "over":
								dir = putWaiting(t, staging, commit, w.at.Add(-2*StagingTTL), PolicyVersion)
							case "of another policy":
								dir = putWaiting(t, staging, commit, w.at, "0")
							default:
								dir = putWaiting(t, staging, commit, w.at, PolicyVersion)
								if err := os.WriteFile(filepath.Join(dir, stagedFile), []byte("{"), 0o600); err != nil {
									t.Fatal(err)
								}
							}
							refuse = append(refuse, dir)
						}
						if stuck == 1 {
							if err := os.RemoveAll(filepath.Join(staging, w.otherCommit)); err != nil {
								t.Fatal(err)
							}
						}
						if oldest {
							refuse = append(refuse, filepath.Join(staging, names[0]))
						}
						for _, path := range refuse {
							refused.Store(path, true)
						}
						stays := oldest // the oldest, which cannot go
						right := func(when string) {
							t.Helper()
							n := howMany(t, s)
							if n > maxStaged {
								t.Errorf("%s %d wait", when, n)
							}
							if went := gone(); stays && went > 0 {
								t.Errorf("%s %d went, and the oldest cannot go", when, went)
							} else if n < maxStaged {
								t.Errorf("%s only %d wait", when, n)
							}
						}
						other := newStoreOn(t, s.root, &fakeScanner{})
						other.now = s.now
						send := func(s *Store, commit string) error {
							_, err := s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(sent[commit]))
							return err
						}
						var errs [2]error
						if order != "in turn" {
							// The second asks for the lock when the first has it, or, when the
							// first places nothing, when that has ended.
							first, second := s, other
							if order == "at once, the other first" {
								first, second = other, s
							}
							in, ended := make(chan struct{}), make(chan struct{})
							began := sync.OnceFunc(func() { close(in) })
							still(first).step = func(is, _ string) {
								if is == "place" {
									began()
								}
							}
							still(second).step = func(is, _ string) {
								if is == "wait" {
									select {
									case <-in:
									case <-ended:
									}
								}
							}
							var both sync.WaitGroup
							for n, on := range []*Store{s, other} {
								both.Go(func() {
									errs[n] = send(on, useless[n])
									if on == first {
										close(ended)
									}
								})
							}
							both.Wait()
							still(first).step, still(second).step = func(string, string) {}, func(string, string) {}
						} else {
							for n, on := range []*Store{s, other} {
								errs[n] = send(on, useless[n])
								right(fmt.Sprintf("after %d", n+1))
							}
						}
						right("then")
						for n, err := range errs {
							if err == nil != s.waits(useless[n]) || err != nil && (violationsOf(err) != nil || errors.Is(err, ErrBusy)) {
								t.Errorf("%d waits %v, answered %v", n+1, s.waits(useless[n]), err)
							}
						}
						s.sweepAll()
						right("after a sweep")
						// All of it can be moved again.
						for _, path := range refuse {
							refused.Delete(path)
						}
						s.sweepAll()
						for n := range errs {
							if err := send(s, useless[n]); err != nil || !s.waits(useless[n]) {
								t.Errorf("at the end %d: %v", n+1, err)
							}
						}
						stays = false
						right("at the end")
						if went := gone(); went != 2 {
							t.Errorf("at the end %d of the eight went for two", went)
						}
					})
				}
			}
		}
	}
}

// More than eight wait, and one of those that have to go cannot be moved: no
// younger one goes for it, in a sweep or for one that comes.
func TestNoYoungerOneGoesForAnOlder(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	for _, c := range []struct{ wait, stuck, goes int }{{9, 0, 0}, {10, 0, 0}, {10, 1, 1}, {12, 0, 0}, {12, 2, 2}, {12, 11, 4}} {
		t.Run(fmt.Sprintf("%d wait, number %d cannot go", c.wait, c.stuck+1), func(t *testing.T) {
			t.Parallel()
			s := w.copied(t, w.at)
			staging := s.stagingDir(testKey)
			if err := os.RemoveAll(filepath.Join(staging, w.staged.Commit)); err != nil {
				t.Fatal(err)
			}
			names, gone := inTurn(t, s, c.wait, w.at)
			stuck := filepath.Join(staging, names[c.stuck])
			refused.Store(stuck, true)
			s.sweepAll()
			if went := gone(); went != c.goes {
				t.Errorf("%d went", went)
			}
			fails := c.wait-c.goes > maxStaged
			if err := w.uploads(s); (err != nil) != fails || violationsOf(err) != nil {
				t.Errorf("one that comes is answered %v", err)
			} else if !fails {
				c.goes++
			}
			if went := gone(); went != c.goes {
				t.Errorf("for one that comes %d went", went)
			}
			refused.Delete(stuck)
			if err := w.uploads(s); err != nil {
				t.Errorf("when it can go: %v", err)
			}
			if went := gone(); went != c.wait-maxStaged+1 {
				t.Errorf("when it can go %d went", went)
			}
		})
	}
}

// noUse are the ways in which what stands under a commit's name is of no use at
// the time now.
var noUse = map[string]func(dir string, staged Staged, now time.Time) error{
	"over": func(string, Staged, time.Time) error { return nil },
	"over by a second": func(dir string, staged Staged, now time.Time) error {
		staged.StagedAt = now.Add(-StagingTTL - time.Second)
		return writeRecord(dir, staged)
	},
	"of another policy": func(dir string, staged Staged, now time.Time) error {
		staged.StagedAt, staged.PolicyVersion = now, "0"
		return writeRecord(dir, staged)
	},
	"damaged": func(dir string, _ Staged, now time.Time) error {
		record := filepath.Join(dir, stagedFile)
		return errors.Join(os.WriteFile(record, []byte("{"), 0o600), os.Chtimes(record, now, now), os.Chtimes(dir, now, now))
	},
}

// What is of no use is made whole where it stands, and waits anew, in one upload:
// whatever it is, whether the sweep before the upload found the lock taken,
// whatever date its directory has, and whether it can be moved or not.
func TestWhatIsOfNoUseIsRenewedInOneUpload(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	whole := inFiles(t, w.objects())
	for _, form := range []string{"as it is", "index of another pack"} {
		for use, spoil := range noUse {
			for _, held := range []bool{false, true} {
				for _, ahead := range []bool{false, true} {
					for _, stuck := range []bool{false, true} {
						t.Run(fmt.Sprintf("%s, %s, the lock is held %v, a date ahead %v, stuck %v", form, use, held, ahead, stuck), func(t *testing.T) {
							t.Parallel()
							s := w.inForm(t, form, false)
							staging, now := s.stagingDir(testKey), w.at.Add(2*StagingTTL)
							place := filepath.Join(staging, w.staged.Commit)
							s.now = fixedClock(now)
							if err := errors.Join(os.Chmod(place, 0o700), spoil(place, w.staged, now)); err != nil {
								t.Fatal(err)
							}
							if at := now.AddDate(5, 0, 0); ahead {
								if err := os.Chtimes(place, at, at); err != nil {
									t.Fatal(err)
								}
							}
							if err := w.publishes(photo(t, s)); err == nil {
								t.Error("it is published")
							}
							if stuck {
								refused.Store(place, true)
							}
							if held {
								free, err := dirlock.Try(staging, stagingLock)
								if err != nil {
									t.Fatal(err)
								}
								when(t, s, "room", "", func(string) { free() })
							}
							staged, err := w.again(s)
							if err != nil || !staged.StagedAt.Equal(now) || inFiles(t, w.placeIn(s)) != whole {
								t.Errorf("sent again: %v, since %s", err, staged.StagedAt)
							}
							if names := waiting(t, s); slices.ContainsFunc(names, func(name string) bool { return !isObjectID(name) }) {
								t.Errorf("there is %v", names)
							}
							next := newStoreOn(t, s.root, &fakeScanner{})
							next.now = s.now
							if err := w.publishes(next); err != nil {
								t.Errorf("published: %v", err)
							}
						})
					}
				}
			}
		}
	}
}

// Eight wait, and one that is of no use is sent again. It gets its objects, then a
// record of now, and then the oldest goes. When that fails at a point it is as it
// was, record and date, none of the others went, and by another clock it can be
// published if it could be before. When the process ends there, there are nine at
// most, and the next start takes the oldest only. Either way it is there after one
// more upload. Another commit may be sent to another server at the same time.
func TestARenewalThatDoesNotEndWell(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	const noRecord, noRoom, noWayBack, lost = "before the record", "the oldest cannot go", "nor the old record come back", "before the oldest goes"
	for _, c := range []struct {
		was   string
		clock time.Duration // how wrong the server's is while it has the lock
	}{
		{"over", 0}, {"of another policy", 0}, {"damaged", 0}, {"without a record", 0},
		{"good", -2 * time.Hour}, {"good", 2 * StagingTTL}, {"damaged", -2 * time.Hour}, {"damaged", 2 * StagingTTL},
	} {
		for _, point := range []string{noRecord, lost, noRoom, noWayBack} {
			for _, both := range []bool{false, true} {
				for _, links := range []bool{true, false} {
					if point == noWayBack && (c.clock != 0 || c.was == "without a record") || !links && (both || c.was == "without a record") {
						continue // by a wrong clock the oldest is of no use, and keeps nobody out
					}
					t.Run(fmt.Sprintf("%s, a clock wrong by %s, %s, another at once %v, links %v", c.was, c.clock, point, both, links), func(t *testing.T) {
						t.Parallel()
						s := w.copied(t, w.at)
						staging := s.stagingDir(testKey)
						names, gone := inTurn(t, s, maxStaged, w.at)
						place := filepath.Join(staging, w.staged.Commit)
						record, oldest := filepath.Join(place, stagedFile), filepath.Join(staging, names[0])
						long := w.at.Add(-2 * StagingTTL)
						var err error
						switch c.was {
						case "over":
							putWaiting(t, staging, w.staged.Commit, long, PolicyVersion)
						case "of another policy":
							putWaiting(t, staging, w.staged.Commit, w.at, "0")
						case "damaged":
							err = errors.Join(os.WriteFile(record, []byte("{"), 0o600), os.Chtimes(record, long, long))
						case "without a record":
							err = os.Remove(record)
						}
						if err != nil {
							t.Fatal(err)
						}
						if !links {
							refused.Store(record, true)
						}
						if point == noRoom || point == noWayBack {
							refused.Store(oldest, true)
						}
						looks := func() string {
							info, err := os.Lstat(record)
							if err != nil {
								return "none"
							}
							raw, _ := os.ReadFile(record)
							return fmt.Sprint(info.Mode(), info.ModTime(), string(raw))
						}
						was, had := looks(), howMany(t, s)

						// No sweep takes it before, and a start is one: what has no use goes first when nine are there.
						free, err := dirlock.Try(staging, stagingLock)
						if err != nil {
							t.Fatal(err)
						}
						other := newStoreOn(t, s.root, &fakeScanner{})
						other.now = s.now
						waits, answered := make(chan struct{}), make(chan error, 1)
						other.step = func(is, _ string) {
							if is == "wait" {
								other.sweeping.Wait()
								close(waits)
							}
						}
						var ended *Store
						ends := func() {
							if ended == nil {
								ended = photo(t, s)
								ended.now = fixedClock(w.at)
							}
						}
						places := 0
						still(s).step = func(is, path string) {
							switch is {
							case "room":
								free()
							case "wait":
								s.now = fixedClock(w.at.Add(c.clock))
							case "place":
								if places++; places == 1 && both {
									go func() { answered <- w.uploads(other) }()
									<-waits
								}
								if place := filepath.Join(path, stagedFile); point == noRecord {
									if _, err := os.Lstat(place); err == nil {
										ends()
										_ = os.Remove(place)
									}
								}
							case "placed":
								if point == lost {
									ends()
									_ = os.Remove(record)
								}
							case "back":
								if point == noRoom || point == noWayBack {
									ends()
								}
								if point == noWayBack {
									refused.Store(filepath.Join(path, "was"), true)
								}
							}
						}
						_, err = w.again(s)
						still(s).step, s.now = func(string, string) {}, fixedClock(w.at)
						accepted := point == noRoom && c.clock != 0
						if (err == nil) != accepted || violationsOf(err) != nil || errors.Is(err, ErrBusy) {
							t.Errorf("answered %v", err)
						}
						most := max(had, maxStaged)
						if both {
							err := <-answered
							if fails := point == noRoom || point == noWayBack; (err != nil) != fails || violationsOf(err) != nil || errors.Is(err, ErrBusy) {
								t.Errorf("the other is answered %v", err)
							} else if !fails {
								most = maxStaged
								if went := gone(); went != 1+had-maxStaged {
									t.Errorf("for the other %d went", went)
								}
							} else if went := gone(); went != 0 {
								t.Errorf("for nobody %d went", went)
							}
						} else if went := gone(); went != 0 {
							t.Errorf("for nobody %d went", went)
						}
						if point == noWayBack {
							most = maxStaged + 1
							if !s.waits(w.staged.Commit) {
								t.Error("it does not wait")
							}
						} else if is := looks(); is != was && !accepted && !(both && c.was != "good" && is == "none") { // what is of no use goes for the other
							t.Errorf("its record was %s and is %s", was, is)
						}
						if n := howMany(t, s); n < maxStaged || n > most {
							t.Errorf("%d wait", n)
						}
						could := c.was == "good" && !accepted && !both
						if could {
							if err := w.publishes(photo(t, s)); err != nil {
								t.Errorf("published: %v", err)
							}
						}

						refused.Delete(oldest)
						refused.Delete(record)
						for name, s := range map[string]*Store{"after an error": s, "after the process ended": ended} {
							if s == nil {
								if !accepted {
									t.Error("it never came to that")
								}
								continue
							}
							before := howMany(t, s)
							went := wentFrom(t, s, names)
							s.sweepAll()
							if n := howMany(t, s); before > maxStaged+1 || n != maxStaged || wentFrom(t, s, names) != went+before-maxStaged {
								t.Errorf("%s %d wait, after a sweep %d, and %d went", name, before, n, wentFrom(t, s, names)-went)
							}
							if _, err := w.again(s); err != nil {
								t.Errorf("%s it is answered %v", name, err)
							}
							if n := howMany(t, s); n != maxStaged || !s.waits(w.staged.Commit) {
								t.Errorf("%s, and sent again, %d wait", name, n)
							}
							if err := w.publishes(s); err != nil {
								t.Errorf("%s: %v", name, err)
							}
						}
					})
				}
			}
		}
	}
}

// What a sweep takes away is gone, also when its directories cannot be written to
// or read. Nothing behind a link in it is touched.
func TestASweepRemovesWhatIsClosed(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	for _, form := range []string{"as it is", "read only", "loose, read only", "no objects, read only", "pack directory unreadable", "objects unreadable"} {
		t.Run(form, func(t *testing.T) {
			t.Parallel()
			// Links lead to a directory elsewhere, and to one beside staging.
			s, outside := w.inForm(t, form, false), t.TempDir()
			staging := s.stagingDir(testKey)
			beside := filepath.Join(filepath.Dir(staging), "beside")
			// In every directory: what is closed keeps its links until it is opened.
			var links func(dir, up string)
			links = func(dir, up string) {
				info, err := os.Lstat(dir)
				if err := errors.Join(err, os.Chmod(dir, 0o700), os.Symlink(outside, filepath.Join(dir, "link")), os.Symlink(up+"beside", filepath.Join(dir, "near"))); err != nil {
					t.Fatal(err)
				}
				entries, err := os.ReadDir(dir)
				for _, e := range entries {
					if e.IsDir() {
						links(filepath.Join(dir, e.Name()), "../"+up)
					}
				}
				if err := errors.Join(err, os.Chmod(dir, info.Mode())); err != nil {
					t.Fatal(err)
				}
			}
			links(filepath.Join(staging, w.staged.Commit), "../../")
			if err := errors.Join(os.Mkdir(beside, 0o500), os.Chmod(outside, 0o500)); err != nil {
				t.Fatal(err)
			}
			s.now = fixedClock(w.at.Add(2 * StagingTTL))
			s.sweep(s.stagingDir(testKey))
			if names := waiting(t, s); len(names) > 0 {
				t.Errorf("there is %v", names)
			}
			for _, dir := range []string{outside, beside} {
				if info, err := os.Lstat(dir); err != nil || info.Mode().Perm() != 0o500 {
					t.Errorf("%s is %v, %v", dir, info, err)
				}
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
		if said := strings.Count(log.String(), "have to go and are still there"); said != want {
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

// What the log counts is what has to go and is still there, of any kind: not what
// somebody has, and not what went.
func TestASweepCountsWhatIsStillThere(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	// request is the directory of one that began long ago.
	request := func(t *testing.T, s *Store) string {
		t.Helper()
		dir := filepath.Join(s.stagingDir(testKey), incomingPrefix+"request")
		long := w.at.Add(-2 * unfinished)
		if err := errors.Join(os.Mkdir(dir, 0o700), os.WriteFile(filepath.Join(dir, "file"), nil, 0o600), os.Chtimes(dir, long, long)); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	// closed is dir when nobody can list it.
	closed := func(t *testing.T, s *Store, dir string) {
		t.Helper()
		if err := os.Chmod(dir, 0o300); err != nil {
			t.Fatal(err)
		}
		if _, err := os.ReadDir(dir); err == nil {
			anyway(t)
		}
		t.Cleanup(func() {
			dirs, _ := filepath.Glob(filepath.Join(s.stagingDir(testKey), incomingPrefix+"*"))
			for _, dir := range dirs {
				_ = os.Chmod(dir, 0o700)
			}
		})
	}
	for name, c := range map[string]struct {
		want int
		make func(t *testing.T, s *Store) (stuck string)
	}{
		"nothing": {0, func(*testing.T, *Store) string { return "" }},
		"a commit that is over": {1, func(_ *testing.T, s *Store) string {
			s.now = fixedClock(w.at.Add(2 * StagingTTL))
			return filepath.Join(s.stagingDir(testKey), w.staged.Commit)
		}},
		"a request nobody has":                         {0, func(t *testing.T, s *Store) string { request(t, s); return "" }},
		"a request nobody has, and it cannot be moved": {1, request},
		"a request that goes on": {0, func(t *testing.T, s *Store) string {
			dir := request(t, s)
			free, err := dirlock.Try(dir, stagingLock)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(free)
			long := w.at.Add(-2 * unfinished)
			if err := os.Chtimes(dir, long, long); err != nil {
				t.Fatal(err)
			}
			return dir
		}},
		"a request nobody has, and it cannot be read": {1, func(t *testing.T, s *Store) string {
			closed(t, s, request(t, s))
			return ""
		}},
		"a commit that is over, and it cannot be read": {0, func(t *testing.T, s *Store) string {
			s.now = fixedClock(w.at.Add(2 * StagingTTL))
			closed(t, s, filepath.Join(s.stagingDir(testKey), w.staged.Commit))
			return ""
		}},
		"three beyond the limit, the second cannot be moved": {2, func(t *testing.T, s *Store) string {
			names, _ := inTurn(t, s, maxStaged+2, w.at) // and the one that waits
			return filepath.Join(s.stagingDir(testKey), names[1])
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := w.copied(t, w.at)
			if stuck := c.make(t, s); stuck != "" {
				refused.Store(stuck, true)
			}
			for range 2 {
				s.sweepAll()
				if got := s.stuck[filepath.Base(s.stagingDir(testKey))]; got != c.want {
					t.Errorf("%d are counted, there is %v", got, waiting(t, s))
				}
			}
		})
	}
}
