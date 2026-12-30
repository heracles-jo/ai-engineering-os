package configrepo

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/dirlock"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
)

// packed is a commit that waits, and its objects a second time, packed in
// another way.
type packed struct {
	files  map[string]string
	staged Staged
	root   string
	other  string // a directory like that of the commit
}

func packedTwice(t *testing.T, files int) packed {
	t.Helper()
	w := packed{files: map[string]string{}}
	for n := range files {
		raw := make([]byte, 30_000)
		_, _ = rand.Read(raw)
		w.files[fmt.Sprintf("f%03d.md", n)] = base64.StdEncoding.EncodeToString(raw) + "\n"
	}
	ctx, s, c := context.Background(), newStore(t), newClient(t)
	c.revision(w.files)
	var err error
	if w.staged, err = s.Receive(ctx, testKey, "", bytes.NewReader(c.bundle(""))); err != nil {
		t.Fatal(err)
	}
	w.root, w.other = s.root, t.TempDir()
	objects := filepath.Join(w.other, "objects")
	pack, err := s.git.run(ctx, view{gitDir: filepath.Join(c.dir, ".git")}, strings.NewReader(w.staged.Commit+"\n"),
		"-c", "pack.compression=1", "pack-objects", "--revs", "--stdout", "-q", "--window=0")
	if err := errors.Join(err, os.Mkdir(objects, 0o700)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.git.run(ctx, view{gitDir: s.repoDir(testKey), quarantine: objects}, bytes.NewReader(pack), "index-pack", "--stdin", strictObjects); err != nil {
		t.Fatal(err)
	}
	return w
}

// place is where the commit waits in a store at root.
func (w packed) place(root string) string {
	return filepath.Join((&Store{root: root}).stagingDir(testKey), w.staged.Commit)
}

// published publishes it from the store s, as a process that did not check it
// or as one that did, into a repository that holds nothing, and reads every
// file back.
func (w packed) published(t *testing.T, s *Store, checked bool) error {
	t.Helper()
	ctx, repo := context.Background(), view{gitDir: s.repoDir(testKey)}
	if err := errors.Join(os.RemoveAll(repo.gitDir), s.SetHead(ctx, testKey, "")); err != nil {
		t.Fatal(err)
	}
	s.checked = map[scopedCommit]outcome{}
	if checked {
		s.remember(testKey, w.staged)
	}
	st, err := s.Staged(testKey, w.staged.Commit)
	if err == nil && !s.Checked(testKey, st) {
		st, err = s.CheckAgain(ctx, testKey, w.staged.Commit)
	}
	if err == nil {
		err = s.Promote(ctx, testKey, st)
	}
	if err != nil {
		if violationsOf(err) != nil {
			t.Errorf("a fault here is answered as the sender's: %v", err)
		}
		return err
	}
	for name, text := range w.files {
		got, err := s.git.run(ctx, repo, nil, "cat-file", "blob", w.staged.Commit+":"+name)
		if err != nil || string(got) != text {
			t.Fatalf("%s was published as something else, %v", name, err)
		}
	}
	if out, err := s.git.run(ctx, repo, nil, "fsck", "--full", "--strict"); err != nil {
		t.Errorf("git fsck: %v %s", err, out)
	}
	return nil
}

// sent sends the same commit again, packed as in from, to a store that
// checked it.
func (w packed) sent(t *testing.T, s *Store, from string) (Staged, error) {
	t.Helper()
	work := filepath.Join(t.TempDir(), "work")
	if err := os.CopyFS(filepath.Join(work, "objects"), os.DirFS(filepath.Join(from, "objects"))); err != nil {
		t.Fatal(err)
	}
	return s.wait(context.Background(), testKey, &room{work: work, free: func() {}}, w.staged)
}

// Whether what waits can be published or not, however it is packed and whatever
// lies beside it: the next upload of the commit makes it the copy that was sent,
// and its hour goes on.
func TestAFailedPublicationAndTheSameCommitAgain(t *testing.T) {
	t.Parallel()
	w := packedTwice(t, 3)
	nothing := func(string) error { return nil }
	without := func(pattern string) func(string) error {
		return func(dir string) error {
			files, _ := filepath.Glob(filepath.Join(dir, pattern))
			if len(files) != 1 {
				return fmt.Errorf("%s: %v", pattern, files)
			}
			return os.Remove(files[0])
		}
	}
	for name, c := range map[string]struct {
		do    func(packs string) error
		whole bool
	}{
		"whole, and packed in another way": {nothing, true},
		"a strange index beside them": {func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "pack-"+strings.Repeat("ab", 20)+".idx"), []byte("x"), 0o600)
		}, true},
		"a strange pack beside them": {func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "pack-"+strings.Repeat("ab", 20)+".pack"), []byte("x"), 0o600)
		}, true},
		"a pack without its index":  {without("*.idx"), false},
		"an index without its pack": {without("*.pack"), false},
		"no packs":                  {os.RemoveAll, false},
		"a pack cut in half": {func(dir string) error {
			files, _ := filepath.Glob(filepath.Join(dir, "*.pack"))
			raw, err := os.ReadFile(files[0])
			return errors.Join(err, os.Chmod(files[0], 0o600), os.WriteFile(files[0], raw[:len(raw)/2], 0o600))
		}, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := newStoreOn(t, t.TempDir(), &fakeScanner{})
			place := w.place(s.root)
			packs := filepath.Join(place, "objects", "pack")
			if err := errors.Join(os.CopyFS(place, os.DirFS(w.place(w.root))), os.RemoveAll(packs),
				os.CopyFS(packs, os.DirFS(filepath.Join(w.other, "objects", "pack"))), c.do(packs)); err != nil {
				t.Fatal(err)
			}
			was := looksLike(place)
			err := w.published(t, s, true)
			if (err == nil) != c.whole || errors.Is(err, ErrUnknownCommit) {
				t.Fatalf("published: %v", err)
			}
			if fmt.Sprint(looksLike(place)) != fmt.Sprint(was) {
				t.Error("the publication changed what waits")
			}

			later := w.staged.StagedAt.Add(time.Minute)
			still(s).now = fixedClock(later)
			got, err := w.sent(t, s, w.place(w.root))
			if err != nil || !got.StagedAt.Equal(w.staged.StagedAt) {
				t.Errorf("sent again: %+v, %v", got, err)
			}
			if names := waiting(t, s); len(names) != 1 {
				t.Errorf("what was there is left: %v", names)
			}
			if inFiles(t, filepath.Join(place, "objects")) != inFiles(t, filepath.Join(w.place(w.root), "objects")) {
				t.Error("it is not the copy that was sent")
			}
			if err := w.published(t, s, false); err != nil {
				t.Errorf("published after that: %v", err)
			}
		})
	}
}

// into publishes a commit into a new repository, which holds nothing.
func into(t *testing.T, s *Store, objects string, st Staged) error {
	t.Helper()
	repo := view{gitDir: filepath.Join(t.TempDir(), "x.git")}
	if _, err := s.git.run(context.Background(), view{}, nil, "init", "--bare", "--quiet", repo.gitDir); err != nil {
		t.Fatal(err)
	}
	return s.carry(context.Background(), view{gitDir: repo.gitDir, quarantine: objects}, repo, st, "--local")
}

// aCommit puts a commit of its own into work/objects, and returns its id.
func aCommit(t *testing.T, s *Store, work string, n int) string {
	t.Helper()
	const who = " A <a@example.invalid> 1 +0000\n"
	blob := sentObject{3, []byte("x\n")}
	tree := sentObject{2, entryOf("100644", "f", idOf(blob))}
	commit := sentObject{1, []byte("tree " + idOf(tree) + "\nauthor" + who + "committer" + who + fmt.Sprintf("\n%d\n", n))}
	objects := filepath.Join(work, "objects")
	if err := os.MkdirAll(objects, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := s.ensureRepo(context.Background(), testKey); err != nil {
		t.Fatal(err)
	}
	if _, err := s.git.run(context.Background(), view{gitDir: s.repoDir(testKey), quarantine: objects}, bytes.NewReader(packIn(bundleOf(blob, tree, commit))), "index-pack", "--stdin"); err != nil {
		t.Fatal(err)
	}
	return idOf(commit)
}

// A publication takes no lock, and reads while the same commit is sent again
// and again, each time packed in another way than the time before. The commit has
// its place all the while, a good record is not touched, and what waits in the
// end is one of the two. While a record is damaged nobody knows the commit;
// nothing else comes of it.
func TestTheSameCommitAgainWhileItIsPublished(t *testing.T) {
	t.Parallel()
	for name, damaged := range map[string]bool{"its record is good": false, "its record is damaged each time": true} {
		t.Run(name, func(t *testing.T) {
			w := packedTwice(t, 8)
			s, place := newStoreOn(t, w.root, &fakeScanner{}), w.place(w.root)
			objects := filepath.Join(place, "objects")
			record, err := os.ReadFile(filepath.Join(place, stagedFile))
			if err != nil {
				t.Fatal(err)
			}
			first := filepath.Join(t.TempDir(), "first")
			if err := os.CopyFS(first, os.DirFS(place)); err != nil {
				t.Fatal(err)
			}
			mends := 0
			s.step = func(step, _ string) {
				if step == "mended" {
					mends++
				}
				if _, err := os.Stat(objects); err != nil {
					t.Errorf("at %s: %v", step, err)
				}
			}
			var sent atomic.Int32
			stop, ended := make(chan struct{}), make(chan int)
			go func() {
				n := 0
				defer func() { ended <- n }()
				for ; ; n++ {
					select {
					case <-stop:
						return
					default:
					}
					if damaged {
						if err := os.WriteFile(filepath.Join(place, stagedFile), []byte("{"), 0o600); err != nil {
							t.Error(err)
						}
					}
					if _, err := w.sent(t, s, []string{w.other, first}[n%2]); err != nil {
						t.Error(err)
						return
					}
					sent.Add(1)
				}
			}()
			publishes := newStoreOn(t, w.root, &fakeScanner{})
			for n := 0; n < 12 || sent.Load() < 24 && n < 400 && !t.Failed(); n++ {
				if err := into(t, publishes, objects, w.staged); err != nil {
					t.Error(err)
				}
			}
			close(stop)
			if n := <-ended; n < 24 || mends != n {
				t.Errorf("it was sent %d times, and mended %d times", n, mends)
			}
			if err := w.published(t, publishes, false); err != nil {
				t.Error(err)
			}
			if is := inFiles(t, objects); is != inFiles(t, filepath.Join(first, "objects")) && is != inFiles(t, filepath.Join(w.other, "objects")) {
				t.Error("what waits is neither of the two")
			}
			if is, err := os.ReadFile(filepath.Join(place, stagedFile)); err != nil || !damaged && !bytes.Equal(is, record) {
				t.Errorf("the record was changed: %v", err)
			}
		})
	}
}

// A check or a publication that fails changes nothing of what waits, for
// whatever reason it did, and neither does the next upload of the commit.
func TestAFailureTakesNothingAway(t *testing.T) {
	w := aWaitingScope(t)
	ctx, commit := context.Background(), w.staged.Commit
	for name, do := range map[string]func(t *testing.T, s *Store, dir string) error{
		"no git can be started for a publication": func(_ *testing.T, s *Store, _ string) error {
			was := s.git.exec.Path
			s.git.exec.Path = filepath.Join(w.root, "not here")
			defer func() { s.git.exec.Path = was }()
			s.remember(testKey, w.staged)
			err := s.Promote(ctx, testKey, w.staged)
			if !s.Checked(testKey, w.staged) {
				t.Error("it has to be checked again")
			}
			return err
		},
		"its objects were away during a check": func(t *testing.T, s *Store, dir string) error {
			away := filepath.Join(t.TempDir(), "objects")
			if err := os.Rename(filepath.Join(dir, "objects"), away); err != nil {
				t.Fatal(err)
			}
			defer func() { _ = os.Rename(away, filepath.Join(dir, "objects")) }()
			return checkAgain(s, commit)
		},
		"the time of a publication is over": func(t *testing.T, s *Store, _ string) error {
			ctx, cancel := context.WithCancel(ctx)
			when(t, s, "read", "", func(string) { cancel() })
			return s.Promote(ctx, testKey, w.staged)
		},
		"the time of a check is over before git reads": func(_ *testing.T, s *Store, _ string) error {
			ctx, cancel := context.WithCancel(ctx)
			defer cancel()
			s.now = func() time.Time {
				if len(s.checks) > 0 { // it has its turn, and looks at the record
					cancel()
				}
				return w.at
			}
			_, err := s.CheckAgain(ctx, testKey, commit)
			return err
		},
		"the time of a check is over during the scan": func(_ *testing.T, s *Store, _ string) error {
			ctx, cancel := context.WithCancel(ctx)
			watch(s).before = cancel
			_, err := s.CheckAgain(ctx, testKey, commit)
			return err
		},
		"no turn": func(_ *testing.T, s *Store, _ string) error {
			was := s.turnWait
			s.turnWait = time.Millisecond
			for range maxChecks {
				s.checks <- struct{}{}
			}
			defer func() {
				still(s).turnWait = was
				for range maxChecks {
					<-s.checks
				}
			}()
			return checkAgain(s, commit)
		},
		"the scanner fails": func(_ *testing.T, s *Store, _ string) error {
			s.scanner = scannerFunc(func(string) ([]finding, error) { return nil, ErrScanner })
			return checkAgain(s, commit)
		},
		"there is no room for the copies": func(t *testing.T, s *Store, _ string) error {
			defer scansIn(s, scanPlace{dir: filepath.Join(t.TempDir(), "none"), records: s.scans.records})()
			return checkAgain(s, commit)
		},
		"the scan refuses it": func(_ *testing.T, s *Store, _ string) error {
			s.scanner = &saysAll{}
			return checkAgain(s, commit)
		},
		"the lock is held": func(t *testing.T, s *Store, _ string) error {
			release, err := dirlock.Try(s.stagingDir(testKey), stagingLock)
			if err != nil {
				t.Fatal(err)
			}
			defer release()
			ctx, cancel := context.WithCancel(ctx)
			when(t, s, "wait", "", func(string) { time.AfterFunc(20*time.Millisecond, cancel) })
			_, err = s.Receive(ctx, testKey, w.head.Commit, bytes.NewReader(w.bundle))
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := w.copied(t, w.at)
			dir := filepath.Join(s.stagingDir(testKey), commit)
			was := looksLike(dir)
			if err := do(t, s, dir); err == nil {
				t.Fatal("it did not fail")
			}
			if fmt.Sprint(looksLike(dir)) != fmt.Sprint(was) {
				t.Error("what waits was changed")
			}
			still(s).scanner, s.step = &fakeScanner{}, func(string, string) {}
			s.now = fixedClock(w.at.Add(time.Minute))
			got, err := s.Receive(ctx, testKey, w.head.Commit, bytes.NewReader(w.bundle))
			if err != nil || !got.StagedAt.Equal(w.staged.StagedAt) || fmt.Sprint(looksLike(dir)) != fmt.Sprint(was) {
				t.Errorf("sent again: %+v, %v", got, err)
			}
		})
	}
}

// saysAll is a scanner that finds something in every file.
type saysAll struct{ fakeScanner }

func (s *saysAll) scan(ctx context.Context, dir, rules string) ([]finding, error) {
	all, err := s.fakeScanner.scan(ctx, dir, rules)
	for _, f := range all { // the last line of each
		all = append(all, finding{Rule: "fake-token", File: f.File, Line: 1})
	}
	return all, err
}

// A record that says something else than was found now is replaced, and nothing
// that says something else is answered or kept in its place.
func TestARecordOfAnotherFinding(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	other := w.staged
	other.ManifestHash = strings.Repeat("ab", 32)
	for name, at := range map[string]string{"it is replaced": "", "what is to be placed says it too": "place", "what was placed says it": "placed"} {
		t.Run(name, func(t *testing.T) {
			s := w.copied(t, w.at)
			dir := filepath.Join(s.stagingDir(testKey), w.staged.Commit)
			if err := writeRecord(dir, other); err != nil {
				t.Fatal(err)
			}
			was := looksLike(dir)
			if at != "" {
				when(t, s, at, "", func(path string) {
					if at == "placed" {
						path = dir
					}
					if err := writeRecord(path, other); err != nil {
						t.Error(err)
					}
				})
			}
			got, err := s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(w.bundle))
			if at == "" {
				if err != nil || got.ManifestHash != w.staged.ManifestHash || !s.Checked(testKey, got) {
					t.Errorf("answered %+v, %v", got, err)
				}
				if st, err := s.Staged(testKey, w.staged.Commit); err != nil || st.ManifestHash != got.ManifestHash {
					t.Errorf("it waits as %+v, %v", st, err)
				}
				return
			}
			if err == nil || violationsOf(err) != nil || errors.Is(err, ErrUnknownCommit) {
				t.Errorf("answered %+v, %v", got, err)
			}
			if fmt.Sprint(looksLike(dir)) != fmt.Sprint(was) {
				t.Error("the old one did not come back")
			}
			if s.Checked(testKey, other) {
				t.Error("it counts as checked")
			}
		})
	}
}

// loses takes a file from the objects that wait.
func (w waitingScope) loses(t *testing.T, s *Store, pattern string) {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(s.stagedObjects(testKey, w.staged.Commit), "pack", pattern))
	if len(files) != 1 || os.Remove(files[0]) != nil {
		t.Fatalf("%s: %v", pattern, files)
	}
}

func (w waitingScope) again(s *Store) (Staged, error) {
	return s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(w.bundle))
}

// publishes checks it as a process that knows nothing of it, and publishes it.
func (w waitingScope) publishes(s *Store) error {
	st, err := s.CheckAgain(context.Background(), testKey, w.staged.Commit)
	if err == nil {
		err = s.Promote(context.Background(), testKey, st)
	}
	return err
}

// failsOnce has a publication fail, as no git can be started for a moment.
func (w waitingScope) failsOnce(t *testing.T, s *Store) {
	t.Helper()
	was := s.git.exec.Path
	s.git.exec.Path = filepath.Join(w.root, "not here")
	if err := s.Promote(context.Background(), testKey, w.staged); err == nil {
		t.Fatal("it did not fail")
	}
	s.git.exec.Path = was
}

// What can be published is there whenever the process ends while the commit is
// sent again, and whatever happened to that one before.
func TestAGoodOneOutlivesACrash(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	for _, step := range []string{"place", "mend", "mended", "placed"} {
		for name, before := range map[string]func(t *testing.T, s *Store){
			"a publication failed": func(t *testing.T, s *Store) { w.failsOnce(t, s) },
			"the clock is wrong":   func(_ *testing.T, s *Store) { s.now = fixedClock(w.at.Add(-2 * time.Hour)) },
			"its record is gone": func(t *testing.T, s *Store) {
				if err := os.Remove(filepath.Join(s.stagingDir(testKey), w.staged.Commit, stagedFile)); err != nil {
					t.Fatal(err)
				}
			},
		} {
			t.Run(name+", and the process ends at "+step, func(t *testing.T) {
				t.Parallel()
				s := w.copied(t, w.at)
				staging, ended, came := s.stagingDir(testKey), filepath.Join(s.root, "ended"), false
				w.as(t, s, "loose") // so that there is something to mend
				before(t, s)
				s.step = func(is, _ string) {
					if is == step && !came { // from here on nothing it does is done
						came = true
						if err := os.Rename(staging, ended); err != nil {
							t.Error(err)
						}
					}
				}
				_, _ = w.again(s)
				if came {
					if err := os.Rename(ended, staging); err != nil {
						t.Fatal(err)
					}
				} else if step != "placed" || name != "a publication failed" { // the record was good
					t.Errorf("it never came to %s", step)
				}
				next := newStoreOn(t, s.root, &fakeScanner{})
				next.now = fixedClock(w.at)
				next.sweepAll()
				is := photo(t, next)
				if err := is.publishes(context.Background(), testKey, is.stagedObjects(testKey, w.staged.Commit), w.staged); err != nil {
					t.Errorf("its objects are not whole: %v", err)
				}
				if _, err := w.again(next); err != nil {
					t.Error(err)
				}
				if err := w.publishes(next); err != nil {
					t.Error(err)
				}
			})
		}
	}
}

// Another server on the same store saw no publication fail. It finds out all
// the same that what waits is of no use.
func TestTheNextUploadMendsItWhereverItGoes(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	a := w.copied(t, w.at)
	b := newStoreOn(t, a.root, &fakeScanner{})
	b.now = a.now
	w.loses(t, a, "*.pack")
	if err := w.publishes(a); err == nil {
		t.Fatal("published")
	}
	if _, err := w.again(b); err != nil {
		t.Fatal(err)
	}
	if err := w.publishes(a); err != nil {
		t.Error(err)
	}
}

// What is placed has to have its objects there. When it does not, nobody is
// told that it waits, and what was there is as it was.
func TestWhatIsPlacedHasItsObjects(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	for name, lose := range map[string]func(pack string) error{
		"no packs": func(pack string) error { return os.RemoveAll(filepath.Dir(pack)) },
		"half a pack": func(pack string) error {
			raw, err := os.ReadFile(pack)
			return errors.Join(err, os.Chmod(pack, 0o600), os.WriteFile(pack, raw[:len(raw)/2], 0o600))
		},
	} {
		for was, before := range map[string]func(*Store){"none was there": nil, "one of no use was there": func(s *Store) { w.loses(t, s, "*.idx") }} {
			t.Run(name+", "+was, func(t *testing.T) {
				s, bundle, commit := w.copied(t, w.at), w.other, w.otherCommit
				if before != nil {
					before(s)
					bundle, commit = w.bundle, w.staged.Commit
				}
				dir := filepath.Join(s.stagingDir(testKey), commit)
				had := looksLike(dir)
				when(t, s, "place", "", func(work string) {
					packs, _ := filepath.Glob(filepath.Join(work, "objects", "pack", "*.pack"))
					if len(packs) != 1 || lose(packs[0]) != nil {
						t.Error(packs)
					}
				})
				st, err := s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(bundle))
				if err == nil || violationsOf(err) != nil {
					t.Errorf("answered %+v, %v", st, err)
				}
				if fmt.Sprint(looksLike(dir)) != fmt.Sprint(had) {
					t.Error("it is not as it was")
				}
			})
		}
	}
}

// The objects are whole, and the new record does not come. What was there in
// its place is there, a directory too.
func TestARecordThatDoesNotComeChangesNothing(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	for name, change := range map[string]func(record string) error{
		"none was there": os.Remove,
		"a damaged one":  func(record string) error { return os.WriteFile(record, []byte("{"), 0o600) },
		"a directory": func(record string) error {
			return errors.Join(os.Remove(record), os.Mkdir(record, 0o700), os.WriteFile(filepath.Join(record, "x"), []byte("x"), 0o600))
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := w.copied(t, w.at)
			dir := filepath.Join(s.stagingDir(testKey), w.staged.Commit)
			if err := change(filepath.Join(dir, stagedFile)); err != nil {
				t.Fatal(err)
			}
			was, lost := looksLike(dir), 0
			s.step = func(step, work string) {
				if step == "place" && os.Remove(filepath.Join(work, stagedFile)) == nil {
					lost++
				}
			}
			_, err := s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(w.bundle))
			if err == nil || violationsOf(err) != nil || lost != 1 {
				t.Errorf("answered %v, and %d were lost", err, lost)
			}
			if fmt.Sprint(looksLike(dir)) != fmt.Sprint(was) {
				t.Error("it is not as it was")
			}
		})
	}
}

// A publication failed here, its hour is over, and another server got it anew:
// this one leaves that alone.
func TestANewerOneIsNotReplaced(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	a := w.copied(t, w.at)
	w.failsOnce(t, a)
	b := newStoreOn(t, a.root, &fakeScanner{})
	b.now = fixedClock(w.at.Add(StagingTTL + time.Minute))
	b.sweepAll()
	newer, err := w.again(b)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(a.stagingDir(testKey), newer.Commit)
	was := looksLike(dir)
	a.now = fixedClock(w.at.Add(StagingTTL + 10*time.Minute))
	if got, err := w.again(a); err != nil || !got.StagedAt.Equal(newer.StagedAt) || fmt.Sprint(looksLike(dir)) != fmt.Sprint(was) {
		t.Errorf("answered %v, %v, want %v", got.StagedAt, err, newer.StagedAt)
	}
}

// What is answered is what was found, whatever number the record has.
func TestTheAnswerIsWhatWasFound(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	for name, at := range map[string]time.Time{"it is placed": w.at.Add(StagingTTL + time.Minute), "it stays": w.at} {
		t.Run(name, func(t *testing.T) {
			s := w.copied(t, at)
			dir := filepath.Join(s.stagingDir(testKey), w.staged.Commit)
			other := w.staged
			other.Files, other.StagedAt = 9999, at
			if at.Equal(w.at) {
				if err := writeRecord(dir, other); err != nil {
					t.Fatal(err)
				}
			} else {
				when(t, s, "placed", "", func(string) {
					if err := writeRecord(dir, other); err != nil {
						t.Error(err)
					}
				})
			}
			if got, err := w.again(s); err != nil || got.Files != w.staged.Files {
				t.Errorf("answered %d files, %v", got.Files, err)
			}
		})
	}
}

// Two servers may list different objects for the same commit: with a bitmap
// index in the repository git leaves out what the history holds. What waits is
// of use then, and so is what the next upload makes of it.
func TestAnotherListOfTheSameCommit(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, c := newStore(t), newClient(t)
	_, _, head := history(t, s, c)
	repo := view{gitDir: s.repoDir(testKey)}
	c.restores(s.treeOf(t, repo, c.git("rev-parse", "main~2")), head.Commit, restoredFirst, time.Now())
	bundle := c.bundle(head.Commit)
	if _, err := s.git.run(ctx, repo, nil, "gc", "-q"); err != nil {
		t.Fatal(err)
	}
	st, err := s.Receive(ctx, testKey, head.Commit, bytes.NewReader(bundle))
	if err != nil {
		t.Fatal(err)
	}
	maps, _ := filepath.Glob(filepath.Join(repo.gitDir, "objects", "pack", "*.bitmap"))
	if len(maps) != 1 || os.Remove(maps[0]) != nil {
		t.Fatalf("bitmaps: %v", maps)
	}
	dir := filepath.Join(s.stagingDir(testKey), st.Commit)
	was := looksLike(dir)
	if err := photo(t, s).Promote(ctx, testKey, st); err != nil {
		t.Errorf("the first: %v", err)
	}
	got, err := s.Receive(ctx, testKey, head.Commit, bytes.NewReader(bundle))
	if err != nil || !got.StagedAt.Equal(st.StagedAt) || fmt.Sprint(looksLike(dir)) == fmt.Sprint(was) {
		t.Errorf("sent again: %+v, %v", got, err)
	}
	if err := errors.Join(checkAgain(s, st.Commit), s.Promote(ctx, testKey, st)); err != nil {
		t.Error(err)
	}
}

// Whether the new one can be published is what git is asked, and not whether what
// waits can. So it does not matter what git says of that; when it says nothing of
// the new one, what waits stays as it is.
func TestAQuestionWithoutAnAnswer(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	const waits, new = `/WAITS/objects`, `/incoming-*/objects`
	for name, c := range map[string]struct {
		of, answer string // which copy git is asked about, and what it does then
		form       string // of what waits
		other      bool   // another commit is sent, of which none waits
		class      string // in the log; "": the upload is accepted
	}{
		"it is whole, and git fails":               {of: waits, form: "loose", answer: `exit 128`},
		"it is whole, and git is killed":           {of: waits, form: "loose", answer: `kill -9 $$`},
		"it is whole, and git says nothing":        {of: waits, form: "loose", answer: `cat >/dev/null; exit 0`},
		"it is whole, and half an answer":          {of: waits, form: "loose", answer: `"$git" "$@" | head -c 100; exit 0`},
		"it is whole, and git packs another":       {of: waits, form: "loose", answer: `cat >/dev/null; echo '` + w.head.Commit + `' | "$git" pack-objects --stdout -q; exit`},
		"it is damaged, and git fails":             {of: waits, answer: `exit 128`, form: "no pack"},
		"it is damaged, and git is killed":         {of: waits, answer: `kill -9 $$`, form: "no pack"},
		"it is the one that is sent, byte by byte": {of: waits, answer: `exit 128`, form: "as it is"},
		"none waits, and nothing is asked of one":  {of: waits, answer: `exit 128`, other: true},
		"of the new one":                           {of: new, answer: `exit 128`, class: telemetry.CodeGitFailed},
		"of the new one, and the old is loose":     {of: new, answer: `exit 128`, form: "loose", class: telemetry.CodeGitFailed},
		"of the new one, and the old is damaged":   {of: new, answer: `exit 128`, form: "no pack", class: telemetry.CodeGitFailed},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := w.copied(t, w.at)
			if c.form != "" {
				w.as(t, s, c.form)
			}
			dir, asked := filepath.Join(s.stagingDir(testKey), w.staged.Commit), filepath.Join(t.TempDir(), "asked")
			was, before := looksLike(dir), waiting(t, s)
			asGit(t, s, `case "$GIT_OBJECT_DIRECTORY|$*" in *`+strings.Replace(c.of, "WAITS", w.staged.Commit, 1)+`"|"*"pack-objects --revs --stdout -q --local"*) echo >> '`+asked+`'; `+c.answer+`;; esac`)
			bundle := w.bundle
			if c.other {
				bundle = w.other
			}
			_, err := s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(bundle))
			if class := telemetry.Class(err); violationsOf(err) != nil || (err == nil) != (c.class == "") || err != nil && class != c.class {
				t.Errorf("answered %v, and the log says %q", err, class)
			}
			if _, none := os.Stat(asked); (none == nil) != (c.of == new) {
				t.Errorf("whether git was asked: %v", none)
			}
			if err != nil && !slices.Equal(waiting(t, s), before) || (err != nil || c.other || c.form == "as it is") && fmt.Sprint(looksLike(dir)) != fmt.Sprint(was) {
				t.Error("what waits was changed")
			}
			if err == nil {
				still(s).git.exec.Path = newStore(t).git.exec.Path
				if err := w.publishes(s); err != nil {
					t.Errorf("published: %v", err)
				}
			}
		})
	}
}

// Nothing in staging can be renamed from the moment on at which what waits is
// about to be mended. The commit has its place still, and is sent again.
func TestNothingCanBeRenamed(t *testing.T) {
	t.Parallel()
	if !modesHold(t) {
		anyway(t)
	}
	w := aWaitingScope(t)
	for _, form := range []string{"no pack", "loose"} {
		s := w.inForm(t, form, false)
		staging := s.stagingDir(testKey)
		when(t, s, "mend", "", func(string) {
			for _, dir := range []string{staging, filepath.Join(staging, w.staged.Commit), s.stagedObjects(testKey, w.staged.Commit), filepath.Join(s.stagedObjects(testKey, w.staged.Commit), "pack")} {
				if err := os.Chmod(dir, 0o500); err != nil && !errors.Is(err, fs.ErrNotExist) { // no pack directory yet
					t.Error(err)
				}
			}
		})
		if _, err := w.again(s); err == nil || violationsOf(err) != nil || errors.Is(err, ErrBusy) {
			t.Errorf("%s: answered %v", form, err)
		}
		opened(staging)
		still(s).step = func(string, string) {}
		if _, err := s.Staged(testKey, w.staged.Commit); err != nil {
			t.Errorf("%s: it does not wait: %v", form, err)
		}
		if err := w.publishes(photo(t, s)); (err == nil) != (form == "loose") {
			t.Errorf("%s: published: %v", form, err)
		}
		if _, err := w.again(s); err != nil {
			t.Errorf("%s: sent again: %v", form, err)
		}
		if err := w.publishes(s); err != nil {
			t.Errorf("%s: sent again and published: %v", form, err)
		}
		still(s).now = fixedClock(w.at.Add(30 * time.Minute))
		s.sweepAll()
		if left := waiting(t, s); len(left) != 1 {
			t.Errorf("%s: left: %v", form, left)
		}
	}
}

// Uploads that all fail to make room, and fail to take back what they placed,
// do not add up: there are never two more than may wait.
func TestFailuresDoNotAddUp(t *testing.T) {
	t.Parallel()
	for name, mended := range map[string]bool{"it can be renamed again between them": true, "it cannot": false} {
		t.Run(name, func(t *testing.T) {
			s := newStore(t)
			t.Cleanup(func() { opened(s.root) })
			staging := s.stagingDir(testKey)
			if err := os.MkdirAll(staging, 0o700); err != nil {
				t.Fatal(err)
			}
			send := func(n int) error {
				work := filepath.Join(t.TempDir(), "work")
				_, err := s.wait(context.Background(), testKey, &room{work: work, free: func() {}}, Staged{Commit: aCommit(t, s, work, n), PolicyVersion: PolicyVersion})
				return err
			}
			commits := func() (n int) {
				for _, name := range waiting(t, s) {
					if isObjectID(name) {
						n++
					}
				}
				return n
			}
			for n := range maxStaged {
				if err := send(n); err != nil {
					t.Fatal(err)
				}
			}
			still(s).step = func(step, _ string) {
				if step == "placed" {
					_ = os.Chmod(staging, 0o500)
				}
			}
			for n := range 3 {
				if err := send(maxStaged + n); err == nil {
					t.Error("it is said to wait")
				}
				if n := commits(); n > maxStaged+1 {
					t.Errorf("%d wait", n)
				}
				if mended {
					_ = os.Chmod(staging, 0o700)
				}
			}
			_ = os.Chmod(staging, 0o700)
			still(s).step = func(string, string) {}
			if err := send(maxStaged + 3); err != nil {
				t.Error(err)
			}
			if n := commits(); n != maxStaged {
				t.Errorf("%d wait after one that went well", n)
			}
		})
	}
}

// Nine are there already, and the one that has to go first cannot be renamed:
// no other is placed beside them, not for a moment, nor does one that is over
// begin to wait again.
func TestNothingIsPlacedBesideWhatDoesNotGo(t *testing.T) {
	for name, over := range map[string]bool{"a new one": false, "one that is over": true} {
		t.Run(name, func(t *testing.T) {
			s := newStore(t)
			staging := s.stagingDir(testKey)
			at := time.Now().UTC().Truncate(time.Second)
			wait := func(commit string, since time.Time) {
				dir := filepath.Join(staging, commit)
				if err := errors.Join(os.MkdirAll(dir, 0o700), writeRecord(dir, Staged{Commit: commit, PolicyVersion: PolicyVersion, StagedAt: since})); err != nil {
					t.Fatal(err)
				}
			}
			for n := range maxStaged + 1 {
				wait(strings.Repeat(fmt.Sprint(n), 40), at.Add(time.Duration(n)*time.Second))
			}
			refused.Store(filepath.Join(staging, strings.Repeat("0", 40)), true)
			s.now = fixedClock(at.Add(time.Minute))
			work := filepath.Join(t.TempDir(), "work")
			other := aCommit(t, s, work, 1)
			if over {
				wait(other, at.Add(-2*StagingTTL))
			}
			were := waiting(t, s)
			still(s).step = func(step, _ string) {
				if step == "place" {
					t.Error("one more has a place")
				}
			}
			if st, err := s.wait(context.Background(), testKey, &room{work: work, free: func() {}}, Staged{Commit: other, PolicyVersion: PolicyVersion}); err == nil {
				t.Errorf("it waits as %+v", st)
			}
			if names := waiting(t, s); !slices.Equal(names, were) {
				t.Errorf("there are %v, and were %v", names, were)
			}
			if there, err := s.look(staging, other); err != nil || there.waits {
				t.Errorf("it waits: %+v, %v", there, err)
			}
		})
	}
}

// A sweep has the lock of a directory that nobody seems to use, and cannot
// rename it. Whoever has the lock after that keeps the directory.
func TestARoomIsNotTakenWithoutItsLock(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a directory in which a lock is held cannot be renamed there")
	}
	s := newStore(t)
	staging := s.stagingDir(testKey)
	work := filepath.Join(staging, incomingPrefix+"request")
	old := time.Now().Add(-time.Hour)
	if err := errors.Join(os.MkdirAll(work, 0o700), os.Chtimes(work, old, old), os.Chmod(staging, 0o500)); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(staging, "x"), 0o700); err == nil {
		anyway(t)
	}
	when(t, s, "left", work, func(string) {
		release, err := dirlock.Try(work, stagingLock)
		if err := errors.Join(err, os.Chmod(staging, 0o700)); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(release)
	})
	s.sweep(staging)
	if _, err := os.Lstat(work); err != nil {
		t.Errorf("it was taken away: %v", err)
	}
}

// When what has to go for the limit does not go, there are not nine: the new
// one goes again, and the sender is told. When that cannot be done either,
// nine wait until the next sweep.
func TestTheOldestDoesNotGo(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	for name, c := range map[string]struct {
		stop func(staging string) error
		left int
	}{
		"and the new one does": {func(staging string) error {
			return os.Rename(filepath.Join(staging, w.staged.Commit), filepath.Join(staging, "elsewhere"))
		}, maxStaged - 1},
		"nor does the new one": {func(staging string) error { return os.Chmod(staging, 0o500) }, maxStaged + 1},
	} {
		t.Run(name, func(t *testing.T) {
			s := w.copied(t, w.at)
			staging := s.stagingDir(testKey)
			for n := range maxStaged - 1 {
				st := Staged{Commit: strings.Repeat(fmt.Sprint(n), 40), PolicyVersion: PolicyVersion, StagedAt: w.at.Add(time.Duration(n+1) * time.Second)}
				dir := filepath.Join(staging, st.Commit)
				if err := errors.Join(os.Mkdir(dir, 0o700), writeRecord(dir, st)); err != nil {
					t.Fatal(err)
				}
			}
			commits := func() (n int) {
				for _, name := range waiting(t, s) {
					if isObjectID(name) {
						n++
					}
				}
				return n
			}
			oldest := filepath.Join(staging, w.staged.Commit)
			was := looksLike(oldest)
			when(t, s, "placed", "", func(string) {
				if err := c.stop(staging); err != nil {
					t.Error(err)
				}
			})
			_, err := s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(w.other))
			if err := os.Chmod(staging, 0o700); err != nil {
				t.Fatal(err)
			}
			if err == nil || violationsOf(err) != nil || errors.Is(err, ErrBusy) {
				t.Errorf("answered %v", err)
			}
			if n := commits(); n != c.left {
				t.Errorf("%d wait", n)
			}
			if c.left > maxStaged && fmt.Sprint(looksLike(oldest)) != fmt.Sprint(was) {
				t.Error("the oldest is not as it was")
			}
			s.sweepAll()
			if n := commits(); n > maxStaged {
				t.Errorf("%d wait after a sweep", n)
			}
		})
	}
}

// At the limit one of another policy version goes first, however young it is:
// no publication takes it.
func TestAnotherPolicyVersionGoesFirst(t *testing.T) {
	s := newStore(t)
	staging := s.stagingDir(testKey)
	at := time.Now().UTC().Truncate(time.Second)
	s.now = fixedClock(at.Add(time.Minute))
	for n := range maxStaged + 1 {
		st := Staged{Commit: strings.Repeat(fmt.Sprint(n), 40), PolicyVersion: PolicyVersion, StagedAt: at.Add(time.Duration(n) * time.Second)}
		if n == maxStaged {
			st.PolicyVersion = "0"
		}
		dir := filepath.Join(staging, st.Commit)
		if err := errors.Join(os.MkdirAll(dir, 0o700), writeRecord(dir, st)); err != nil {
			t.Fatal(err)
		}
	}
	s.sweep(staging)
	for n := range maxStaged + 1 {
		_, err := os.Lstat(filepath.Join(staging, strings.Repeat(fmt.Sprint(n), 40)))
		if (n == maxStaged) != errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%d: %v", n, err)
		}
	}
}

// A sweep may have the lock of a request's new directory between its making
// and its locking, and leave it under another name. The request that has the
// lock then has nothing under the name it goes by, and is told so.
func TestARoomThatHasAnotherNameIsNotGiven(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("a directory in which a lock is held cannot be renamed there")
	}
	s := newStore(t)
	when(t, s, "room", "", func(path string) {
		if _, err := aside(filepath.Dir(path), filepath.Base(path)); err != nil {
			t.Error(err)
		}
	})
	if own, err := s.newRoom(testKey); err == nil {
		own.leave()
		t.Error("it was given")
	}
}

// Two servers on one store, and the clock of one is ahead: a directory that
// was made just now is old for its sweep. Whoever was given one keeps it.
func TestARoomThatIsGivenStays(t *testing.T) {
	s := newStore(t)
	ahead := newStoreOn(t, s.root, &fakeScanner{})
	ahead.now = func() time.Time { return time.Now().Add(time.Hour) }
	staging := s.stagingDir(testKey)
	if err := os.MkdirAll(staging, 0o700); err != nil {
		t.Fatal(err)
	}
	stop, ended := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(ended)
		for {
			select {
			case <-stop:
				return
			default:
				ahead.sweep(staging)
			}
		}
	}()
	given := 0
	for until := time.Now().Add(time.Second); time.Now().Before(until); {
		own, err := s.newRoom(testKey)
		if err != nil {
			continue // the sweep was first: the request fails, and is sent again
		}
		given++
		time.Sleep(200 * time.Microsecond)
		if _, err := os.Lstat(own.work); err != nil {
			t.Errorf("the room was taken away after %d: %v", given, err)
			break
		}
		own.leave()
	}
	close(stop)
	<-ended
	if given == 0 {
		t.Error("nobody was given one")
	}
}
