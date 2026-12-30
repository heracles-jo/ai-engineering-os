package configrepo

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/dirlock"
)

// forms are the ways the objects of a commit that waits can be in (as): how git
// writes them, and how something else can have left them.
var forms = []string{
	"as it is", "loose", "v1 index", "a .keep", "another pack under its name", "read only", "loose, read only",
	"pack, a letter", "pack, half", "pack, empty", "index, a letter", "index, half", "v1 index, damaged", "index of another pack",
	"reverse index, a position", "reverse index, a position there is not", "reverse index, half", "reverse index, empty",
	"reverse index, its header", "reverse index, its checksum",
	"no index", "no pack", "neither", "no pack directory", "no objects", "loose, half", "index under another name", "no objects, read only",
	"all is a file", "objects is a file", "pack is a file", "a directory for a pack",
	"loose, unreadable", "pack unreadable", "index unreadable", "pack directory unreadable", "objects unreadable",
}

// unpacked gives each object of the one pack under dir a file of its own.
func unpacked(t *testing.T, dir string) {
	t.Helper()
	packs, _ := filepath.Glob(filepath.Join(dir, "pack", "*.pack"))
	if len(packs) != 1 {
		t.Fatal(packs)
	}
	raw, err := os.ReadFile(packs[0])
	if err := errors.Join(err, os.RemoveAll(dir), os.MkdirAll(dir, 0o700)); err != nil {
		t.Fatal(err)
	}
	cmd, empty := exec.Command("git", "unpack-objects", "-q"), t.TempDir()
	if out, err := exec.Command("git", "init", "-q", "--bare", empty).CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	cmd.Env = append(os.Environ(), "GIT_DIR="+empty, "GIT_OBJECT_DIRECTORY="+dir)
	cmd.Stdin = bytes.NewReader(raw)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
}

// as gives what waits another form.
func (w waitingScope) as(t *testing.T, s *Store, form string) {
	t.Helper()
	dir := s.stagedObjects(testKey, w.staged.Commit)
	packs := filepath.Join(dir, "pack")
	glob := func(p string) string {
		f, _ := filepath.Glob(filepath.Join(packs, p))
		if len(f) != 1 {
			t.Fatal(p, f)
		}
		return f[0]
	}
	write := func(file string, raw []byte) {
		_ = os.Chmod(file, 0o600)
		if err := os.WriteFile(file, raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	loose := func() string {
		unpacked(t, dir)
		return filepath.Join(dir, w.staged.Commit[:2], w.staged.Commit[2:])
	}
	closed := func(path string) {
		if err := os.Chmod(path, 0); err != nil {
			t.Fatal(err)
		}
		if f, err := os.Open(path); err == nil {
			_ = f.Close()
			anyway(t)
		}
	}
	rev := func(change func(raw []byte) []byte) {
		files, _ := filepath.Glob(filepath.Join(packs, "*.rev"))
		if len(files) != 1 {
			t.Skip("this git writes no reverse index")
		}
		raw, err := os.ReadFile(files[0])
		if err != nil || len(raw) < 20 {
			t.Fatal(len(raw), err)
		}
		write(files[0], change(raw))
	}
	switch form {
	case "as it is":
	case "loose":
		loose()
	case "loose, half":
		f := loose()
		raw, _ := os.ReadFile(f)
		write(f, raw[:len(raw)/2])
	case "loose, unreadable":
		closed(loose())
	case "v1 index", "v1 index, damaged":
		p, i := glob("*.pack"), glob("*.idx")
		_ = os.Chmod(i, 0o600)
		_ = os.Remove(i)
		revs, _ := filepath.Glob(filepath.Join(packs, "*.rev"))
		for _, r := range revs {
			_ = os.Remove(r)
		}
		if out, err := exec.Command("git", "index-pack", "--index-version=1", "-o", i, p).CombinedOutput(); err != nil {
			t.Fatal(err, string(out))
		}
		if form != "v1 index" {
			raw, _ := os.ReadFile(i)
			write(i, raw[:len(raw)/2])
		}
	case "pack, a letter":
		raw, _ := os.ReadFile(glob("*.pack"))
		raw[len(raw)/2] ^= 1
		write(glob("*.pack"), raw)
	case "pack, half":
		raw, _ := os.ReadFile(glob("*.pack"))
		write(glob("*.pack"), raw[:len(raw)/2])
	case "pack, empty":
		write(glob("*.pack"), nil)
	case "index, a letter":
		raw, _ := os.ReadFile(glob("*.idx"))
		raw[8+256*4+3] ^= 1
		write(glob("*.idx"), raw)
	case "index, half":
		raw, _ := os.ReadFile(glob("*.idx"))
		write(glob("*.idx"), raw[:len(raw)/2])
	case "index of another pack":
		at := filepath.Join(t.TempDir(), "x.pack")
		if err := os.WriteFile(at, packIn(bundleOf(sentObject{3, []byte("x\n")})), 0o600); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command("git", "index-pack", "-o", at+".idx", at).CombinedOutput(); err != nil {
			t.Fatal(err, string(out))
		}
		raw, err := os.ReadFile(at + ".idx")
		if err != nil {
			t.Fatal(err)
		}
		write(glob("*.idx"), raw)
	case "no index":
		_ = os.Remove(glob("*.idx"))
	case "no pack":
		_ = os.Remove(glob("*.pack"))
	case "neither":
		_, _ = os.Remove(glob("*.idx")), os.Remove(glob("*.pack"))
	case "no pack directory":
		_ = os.RemoveAll(packs)
	case "no objects":
		_ = os.RemoveAll(dir)
	case "objects is a file":
		_ = os.RemoveAll(dir)
		_ = os.WriteFile(dir, []byte("x"), 0o600)
	case "all is a file":
		_ = os.RemoveAll(filepath.Dir(dir))
		_ = os.WriteFile(filepath.Dir(dir), []byte("x"), 0o600)
	case "reverse index, a position":
		rev(func(raw []byte) []byte { raw[15] ^= 1; return raw })
	case "reverse index, a position there is not":
		rev(func(raw []byte) []byte { raw[12] ^= 0x7f; return raw })
	case "reverse index, half":
		rev(func(raw []byte) []byte { return raw[:len(raw)/2] })
	case "reverse index, empty":
		rev(func([]byte) []byte { return nil })
	case "reverse index, its header":
		rev(func(raw []byte) []byte { raw[0] ^= 1; return raw })
	case "reverse index, its checksum":
		rev(func(raw []byte) []byte { raw[len(raw)-1] ^= 1; return raw })
	case "pack unreadable":
		closed(glob("*.pack"))
	case "index unreadable":
		closed(glob("*.idx"))
	case "pack directory unreadable":
		closed(packs)
	case "objects unreadable":
		closed(dir)
	case "a .keep": // git's own way to say that a pack is to stay
		write(strings.TrimSuffix(glob("*.pack"), ".pack")+".keep", []byte("kept\n"))
	case "another pack under its name": // the same objects in other bytes
		stem, listed := strings.TrimSuffix(glob("*.pack"), ".pack"), strings.NewReader(w.staged.Commit+"\n^"+w.staged.Parent+"\n")
		pack, err := s.git.run(context.Background(), view{gitDir: s.repoDir(testKey), quarantine: dir}, listed,
			"-c", "core.compression=0", "pack-objects", "--revs", "--stdout", "-q", "--no-reuse-object", "--window=0")
		if err != nil {
			t.Fatal(err)
		}
		_, _, _ = os.Remove(stem+".pack"), os.Remove(stem+".idx"), os.Remove(stem+".rev")
		if err := os.WriteFile(stem+".pack", pack, 0o600); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command("git", "index-pack", stem+".pack").CombinedOutput(); err != nil {
			t.Fatal(err, string(out))
		}
	case "pack is a file":
		loose()
		if err := os.WriteFile(packs, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	case "a directory for a pack":
		file := glob("*.pack")
		if err := errors.Join(os.Remove(file), os.Mkdir(file, 0o700), os.WriteFile(filepath.Join(file, "x"), nil, 0o600)); err != nil {
			t.Fatal(err)
		}
	case "loose, read only":
		loose()
		dirs, _ := filepath.Glob(filepath.Join(dir, "??"))
		for _, d := range dirs {
			if err := os.Chmod(d, 0o500); err != nil {
				t.Fatal(err)
			}
		}
	case "index under another name":
		if err := os.Rename(glob("*.idx"), filepath.Join(packs, "pack-"+strings.Repeat("00", 20)+".idx")); err != nil {
			t.Fatal(err)
		}
	case "no objects, read only":
		if err := errors.Join(os.RemoveAll(dir), os.Chmod(filepath.Dir(dir), 0o500)); err != nil {
			t.Fatal(err)
		}
	case "read only":
		if err := errors.Join(os.Chmod(packs, 0o500), os.Chmod(dir, 0o500), os.Chmod(filepath.Dir(dir), 0o500)); err != nil {
			t.Fatal(err)
		}
	default:
		t.Fatal(form)
	}
}

// places are the steps of an upload at which it changes what waits, or is about
// to.
var places = []string{"place", "mend", "synced", "mended", "placed"}

// inFiles is what the files under dir hold, whatever the packs are called.
func inFiles(t *testing.T, dir string) string {
	t.Helper()
	var out []string
	if err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			raw, failed := readFile(path, d)
			out, err = append(out, filepath.Base(filepath.Dir(path))+filepath.Ext(path)+" "+string(raw)), failed
		}
		return err
	}); err != nil {
		t.Error(err)
	}
	slices.Sort(out)
	return strings.Join(out, "\n")
}

// modes is the mode of everything under dir, itself included, and opens it all.
func modes(dir string) map[string]fs.FileMode {
	out := map[string]fs.FileMode{}
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, _ error) error {
		if info, err := os.Lstat(path); err == nil && out[path[len(dir):]] == 0 { // a directory that cannot be read comes twice
			out[path[len(dir):]] = info.Mode()
			if info.IsDir() {
				_ = os.Chmod(path, 0o700)
			} else if info.Mode().IsRegular() {
				_ = os.Chmod(path, info.Mode().Perm()|0o400)
			}
		}
		return nil
	})
	return out
}

// closedAs gives everything under dir the mode it had, what is inside first: in
// a directory that is closed nothing can be reached.
func closedAs(dir string, was map[string]fs.FileMode) {
	for _, name := range slices.Backward(slices.Sorted(maps.Keys(was))) {
		if mode := was[name]; mode.IsDir() || mode.IsRegular() {
			_ = os.Chmod(dir+name, mode.Perm())
		}
	}
}

// photo is a store on a copy of what s has at this moment, modes and all, for
// another server.
func photo(t *testing.T, s *Store) *Store {
	t.Helper()
	root := t.TempDir()
	was := modes(s.root)
	if err := os.CopyFS(root, os.DirFS(s.root)); err != nil {
		t.Error(err)
	}
	closedAs(s.root, was)
	closedAs(root, was)
	t.Cleanup(func() { opened(root) })
	next := newStoreOn(t, root, &fakeScanner{})
	next.now = s.now
	return next
}

// objects is where the objects that wait are, as they were sent.
func (w waitingScope) objects() string {
	return (&Store{root: w.root}).stagedObjects(testKey, w.staged.Commit)
}

// inForm is a store in which the commit waits in a form. held: the repository
// has its objects too.
func (w waitingScope) inForm(t *testing.T, form string, held bool) *Store {
	t.Helper()
	if held {
		root, err := w.promoted()
		if err != nil {
			t.Fatal(err)
		}
		w.root = root
	}
	s := w.copied(t, w.at)
	w.as(t, s, form)
	return s
}

// One upload makes what waits whole, in whatever form it is, whether the
// repository has the objects or not, and whenever it is sent: also when no
// sweep came by after its hour, or its directory has a date that is years
// ahead. What waits then is what was sent, and any server publishes it.
func TestOneUploadMendsEveryForm(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	whole := inFiles(t, w.objects())
	for _, form := range forms {
		for _, held := range []bool{false, true} {
			for _, sent := range []string{"in time", "over, and not swept", "years ahead"} {
				t.Run(fmt.Sprintf("%s, held %v, %s", form, held, sent), func(t *testing.T) {
					t.Parallel()
					s := w.inForm(t, form, held)
					staging, now := s.stagingDir(testKey), w.at.Add(time.Minute)
					since := now
					switch sent {
					case "in time":
						if form != "all is a file" { // that had no record
							since = w.at
						}
					case "over, and not swept":
						now = w.at.Add(2 * time.Hour)
						since = now
						free, err := dirlock.Try(staging, stagingLock)
						if err != nil {
							t.Fatal(err)
						}
						when(t, s, "room", "", func(string) { free() })
					case "years ahead":
						now, since = w.at.Add(1000*time.Hour), w.at.Add(1000*time.Hour)
						at := w.at.AddDate(5, 0, 0)
						if err := os.Chtimes(filepath.Join(staging, w.staged.Commit), at, at); err != nil {
							t.Fatal(err)
						}
					}
					still(s).now = fixedClock(now)
					had := looksLike(s.repoDir(testKey))
					if st, err := w.again(s); err != nil || !st.StagedAt.Equal(since) {
						t.Fatalf("answered %v, %v, want %v", st.StagedAt, err, since)
					}
					if fmt.Sprint(looksLike(s.repoDir(testKey))) != fmt.Sprint(had) {
						t.Error("the repository was changed")
					}
					if inFiles(t, s.stagedObjects(testKey, w.staged.Commit)) != whole {
						t.Error("it is not what was sent")
					}
					if names := waiting(t, s); len(names) != 1 {
						t.Errorf("there is %v", names)
					}
					// A server that did not check it does so before it publishes it.
					scans := &fakeScanner{}
					next := newStoreOn(t, s.root, scans)
					next.now = s.now
					if st, err := next.Staged(testKey, w.staged.Commit); err != nil || next.Checked(testKey, st) {
						t.Errorf("it counts as checked, or does not wait: %v", err)
					}
					calls := scans.calls // those of a start
					if err := w.publishes(next); err != nil || scans.calls == calls {
						t.Errorf("published after %d scans: %v", scans.calls-calls, err)
					}
				})
			}
		}
	}
}

// brought is what an upload brings to what waits: the objects that were checked
// and tried, and what was found.
type brought struct {
	objects string
	modes   map[string]fs.FileMode
	is      map[string]string
	staged  Staged
}

func bringing(t *testing.T, work string, staged Staged) brought {
	t.Helper()
	from := filepath.Join(work, "objects")
	is, err := contents(from)
	b := brought{filepath.Join(t.TempDir(), "objects"), modes(from), is, staged}
	if err := errors.Join(err, os.CopyFS(b.objects, os.DirFS(from))); err != nil {
		t.Error(err)
	}
	closedAs(from, b.modes)
	return b
}

// uploaded is what a whole upload of a bundle brings.
func (w waitingScope) uploaded(t *testing.T, bundle []byte) brought {
	t.Helper()
	s := w.copied(t, w.at)
	var b brought
	still(s).step = func(is, path string) {
		if is == "place" && b.objects == "" {
			b = bringing(t, path, Staged{})
		}
	}
	var err error
	if b.staged, err = s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(bundle)); err != nil || b.objects == "" {
		t.Fatalf("it brings nothing: %v", err)
	}
	return b
}

// comes is an upload from where its content was checked and tried. Up to there it
// is the same every time, whatever waits.
func (b brought) comes(t *testing.T, s *Store) (Staged, error) {
	t.Helper()
	own, err := s.newRoom(testKey)
	if err != nil {
		return Staged{}, err
	}
	defer own.leave()
	to := filepath.Join(own.work, "objects")
	if err := os.CopyFS(to, os.DirFS(b.objects)); err != nil {
		t.Error(err)
	}
	closedAs(to, b.modes)
	return s.goesIn(context.Background(), testKey, own, b.staged, b.is)
}

// Whatever can be published can be at every step of an upload of the same
// commit, whether the process ends there or nothing in staging can be renamed
// from there on, and whatever git does with what waits. What cannot be
// published can be after the next upload.
func TestNothingIsTakenAwayWhileItIsMended(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	whole := inFiles(t, w.objects()) // that this can be published, whatever the form was, TestOneUploadMendsEveryForm shows
	hold := modesHold(t)
	git := w.copied(t, w.at).git.exec.Path
	if runtime.GOOS != "windows" {
		git = standIn(t, w.copied(t, w.at), `case "$GIT_OBJECT_DIRECTORY" in *'/`+w.staged.Commit+`/objects') kill -9 $$;; esac`)
	}
	for _, form := range forms {
		for _, held := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, held %v", form, held), func(t *testing.T) {
				t.Parallel()
				base := w.inForm(t, form, held)
				could := w.publishes(photo(t, base)) == nil
				of := func() *Store {
					s := photo(t, base)
					s.git.exec.Path = git
					return s
				}
				var sent brought
				after := func(s *Store, how string) {
					t.Helper()
					if could {
						if err := w.publishes(s); err != nil {
							t.Errorf("%s: published: %v", how, err)
						}
					}
					if _, err := sent.comes(t, s); err != nil {
						t.Errorf("%s: sent again: %v", how, err)
					} else if _, err := s.Staged(testKey, w.staged.Commit); err != nil || inFiles(t, s.stagedObjects(testKey, w.staged.Commit)) != whole {
						t.Errorf("%s: sent again, and it is not what was sent: %v", how, err)
					}
				}

				s := of()
				var ended []*Store
				var steps []string
				still(s).step = func(is, path string) {
					if len(steps) == 0 && is == "place" {
						sent = bringing(t, path, w.staged)
					}
					if slices.Contains(places, is) {
						ended, steps = append(ended, photo(t, s)), append(steps, is)
					}
				}
				_, _ = w.again(s)
				if len(ended) == 0 {
					t.Error("it came to no step")
				}
				had := modes(base.root)
				closedAs(base.root, had)
				// waits is all there is of what waits: names, modes and bytes. A new
				// pack may have got a name of its own (freeNames).
				waits := func(s *Store) string {
					place := filepath.Join(s.stagingDir(testKey), w.staged.Commit)
					was, out := modes(place), []string{}
					for name, raw := range looksLike(place) {
						is := name
						if _, old := had[place[len(s.root):]+name]; !old && strings.HasPrefix(name, "/objects/pack/pack-") {
							is = "/objects/pack/new" + filepath.Ext(name)
						}
						out = append(out, fmt.Sprintf("%s %v %q", is, was[name], raw))
					}
					closedAs(place, was)
					slices.Sort(out)
					return strings.Join(out, "\n")
				}
				var whenEnded []string
				for n, next := range ended {
					whenEnded = append(whenEnded, waits(next))
					after(next, fmt.Sprintf("the process ends at %d %s", n, steps[n]))
				}

				if !hold { // nothing can be stuck here
					anyway(t)
				}
				same := 0
				for n, step := range steps {
					s, at := of(), 0
					var stuck []string
					blocked := map[string]fs.FileMode{}
					still(s).step = func(is, _ string) {
						if slices.Contains(places, is) {
							if at++; at == n+1 {
								place := filepath.Join(s.stagingDir(testKey), w.staged.Commit)
								for _, dir := range []string{"objects/pack", "objects", "", ".."} {
									dir = filepath.Join(place, dir)
									if info, err := os.Stat(dir); err == nil && info.IsDir() && os.Chmod(dir, 0o500) == nil {
										stuck = append(stuck, dir)
										blocked[dir] = info.Mode().Perm()
									}
								}
							}
						}
					}
					_, err := sent.comes(t, s)
					if at <= n {
						t.Errorf("it did not come to %d %s: %v", n, step, err)
					}
					still(s).step = func(string, string) {}
					for _, dir := range slices.Backward(stuck) { // it can be renamed there again
						if info, err := os.Stat(dir); err == nil && info.Mode().Perm() == 0o500 {
							_ = os.Chmod(dir, blocked[dir])
						}
					}
					next := newStoreOn(t, s.root, &fakeScanner{})
					next.now = s.now
					// The same as when the process ended there, in name, mode and byte:
					// that was published and sent again above.
					if waits(next) == whenEnded[n] {
						same++
						continue
					}
					after(next, fmt.Sprintf("stuck at %d %s, and answered %v", n, step, err))
				}
				t.Logf("%d steps, %d of them leave the same whether the process ends or is stuck", len(steps), same)
			})
		}
	}
}

// A publication and a check read what waits, and at each of their steps the same
// commit is sent again, once in this form and once in another.
func TestItIsMendedWhileItIsPublished(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	for _, form := range []string{"as it is", "loose", "v1 index", "a .keep", "another pack under its name"} {
		for _, step := range []string{"read", "have", "carried"} {
			t.Run(form+", "+step, func(t *testing.T) {
				t.Parallel()
				s := w.inForm(t, form, false)
				other := newStoreOn(t, s.root, &fakeScanner{})
				other.now = s.now
				when(t, s, step, "", func(string) {
					if _, err := w.again(other); err != nil {
						t.Error(err)
					}
				})
				if err := s.Promote(context.Background(), testKey, w.staged); err != nil {
					t.Errorf("published: %v", err)
				}
			})
		}
		t.Run(form+", during its check", func(t *testing.T) {
			t.Parallel()
			s := w.inForm(t, form, false)
			other := newStoreOn(t, s.root, &fakeScanner{})
			other.now = s.now
			watch(s).before = func() {
				if _, err := w.again(other); err != nil {
					t.Error(err)
				}
			}
			if err := w.publishes(s); err != nil {
				t.Errorf("checked and published: %v", err)
			}
		})
	}
}

// How it is mended, step by step, under the lock. Until every new file is there
// all that was there is there, and an index does not come before its pack; that
// they came is written to the disk before anything goes; and what goes is moved,
// not deleted, which would take its time under the lock.
func TestHowItIsMended(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	filesIn := func(dir string) map[string]string {
		out := looksLike(dir)
		for name := range out {
			if info, err := os.Stat(dir + name); err == nil && info.IsDir() {
				delete(out, name)
			}
		}
		return out
	}
	sent := filesIn(w.objects())
	for _, form := range []string{"loose", "loose, read only", "v1 index", "another pack under its name", "a .keep", "no pack directory"} {
		t.Run(form, func(t *testing.T) {
			s := w.inForm(t, form, false)
			staging, objects := s.stagingDir(testKey), s.stagedObjects(testKey, w.staged.Commit)
			was := filesIn(objects)
			var steps []string
			still(s).step = func(step, path string) {
				if !slices.Contains(places, step) {
					return
				}
				if release, err := dirlock.Try(staging, stagingLock); err == nil {
					release()
					t.Errorf("at %s the lock is free", step)
				}
				if step == "mend" && strings.HasPrefix(path, objects) {
					step = "out"
				}
				steps = append(steps, step)
				is, came := filesIn(objects), 0
				for name := range is {
					if _, had := was[name]; had {
						continue
					}
					came++
					if stem, ok := strings.CutSuffix(name, ".idx"); ok && is[stem+".pack"] == "" {
						t.Errorf("at %s an index is without its pack", step)
					}
				}
				if whole := came == len(sent); whole != slices.Contains([]string{"synced", "out", "mended"}, step) {
					t.Errorf("at %s %d of %d came", step, came, len(sent))
				}
				moved := map[string]int{}
				outs, _ := filepath.Glob(filepath.Join(staging, incomingPrefix+"*", "out"))
				for _, out := range outs {
					for _, raw := range filesIn(out) {
						moved[raw]++
					}
				}
				for name, raw := range was {
					if is[name] == raw {
						if step == "mended" {
							t.Errorf("%s is there still", name)
						}
					} else if moved[raw]--; moved[raw] < 0 || !slices.Contains(steps, "synced") {
						t.Errorf("at %s, %s is not there", step, name)
					}
				}
			}
			if _, err := w.again(s); err != nil {
				t.Fatal(err)
			}
			if want := []string{"place", "mend", "synced", "out", "mended"}; len(was) > 0 && !slices.Equal(slices.Compact(slices.Clone(steps)), want) {
				t.Errorf("steps: %v", steps)
			}
			if strings.HasPrefix(form, "loose") || form == "no pack directory" { // no name was taken
				if fmt.Sprint(filesIn(objects)) != fmt.Sprint(sent) {
					t.Error("it has other names than it was sent with")
				}
				steps, was = nil, sent
				if _, err := w.again(s); err != nil || !slices.Equal(steps, []string{"place"}) {
					t.Errorf("once more: %v, %v", steps, err)
				}
			}
		})
	}
}

// One of the new files does not come: then nothing goes.
func TestANewFileDoesNotCome(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	files, _ := filepath.Glob(filepath.Join(w.objects(), "pack", "*"))
	for _, file := range files {
		for _, form := range []string{"loose", "v1 index", "another pack under its name"} {
			t.Run(filepath.Ext(file)+", "+form, func(t *testing.T) {
				s := w.inForm(t, form, false)
				objects := s.stagedObjects(testKey, w.staged.Commit)
				was := looksLike(objects)
				when(t, s, "mend", "", func(from string) {
					if filepath.Ext(from) == filepath.Ext(file) && !strings.HasPrefix(from, objects) {
						if err := os.Remove(from); err != nil {
							t.Error(err)
						}
					}
				})
				if _, err := w.again(s); !errors.Is(err, fs.ErrNotExist) || violationsOf(err) != nil {
					t.Errorf("answered %v, which does not say why", err)
				}
				is := looksLike(objects)
				for name, raw := range was {
					if there, ok := is[name]; !ok || there != raw {
						t.Errorf("%s went", name)
					}
				}
				if err := w.publishes(photo(t, s)); err != nil {
					t.Errorf("published: %v", err)
				}
				still(s).step = func(string, string) {}
				if _, err := w.again(s); err != nil || inFiles(t, objects) != inFiles(t, w.objects()) {
					t.Errorf("sent again: %v", err)
				}
			})
		}
	}
}

// Something there cannot be moved. All the rest goes all the same: however often
// the commit is sent again, that and what came last is all there is, and it can
// be published. Once it can be moved the next upload makes the commit whole.
func TestWhatCannotGoDoesNotAddUp(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	if !modesHold(t) {
		anyway(t)
	}
	whole, sent := inFiles(t, w.objects()), w.uploaded(t, w.bundle)
	for _, name := range []string{"pack/*.pack", "pack/*.idx", "pack/*.rev", "pack/a.keep", "pack/z.keep", "info/packs", "00/" + strings.Repeat("0", 38)} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := w.copied(t, w.at)
			objects := s.stagedObjects(testKey, w.staged.Commit)
			stuck := filepath.Join(objects, name)
			if strings.Contains(name, "*") {
				files, _ := filepath.Glob(stuck)
				if len(files) != 1 {
					t.Skip("this git writes none")
				}
				stuck = files[0]
				name = "pack/b.keep" // so that it is not as it was sent
			}
			more := filepath.Join(objects, name)
			if err := errors.Join(os.MkdirAll(filepath.Dir(more), 0o700), os.WriteFile(more, []byte("x"), 0o600)); err != nil {
				t.Fatal(err)
			}
			many := func(dir string) (n int) {
				_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
					if err == nil && !d.IsDir() {
						n++
					}
					return err
				})
				return n
			}
			moves := stuck // or the directory it is in
			if !strings.HasPrefix(name, "pack/") {
				moves = filepath.Dir(stuck)
			}
			for n := range 3 {
				kept := false
				still(s).step = func(is, path string) {
					if is == "mend" {
						mode := fs.FileMode(0o700)
						if path == moves {
							mode, kept = 0o500, true
						}
						if err := errors.Join(os.Chmod(objects, mode), os.Chmod(filepath.Join(objects, "pack"), mode)); err != nil {
							t.Error(err)
						}
					}
				}
				if _, err := sent.comes(t, s); !errors.Is(err, fs.ErrPermission) || violationsOf(err) != nil || !kept {
					t.Errorf("%d: answered %v", n, err)
				}
				if had := many(objects) - many(w.objects()); had != 1 {
					t.Errorf("%d: %d files more than were sent", n, had)
				}
				if err := w.publishes(photo(t, s)); err != nil {
					t.Errorf("%d: published: %v", n, err)
				}
			}
			still(s).step = func(string, string) {}
			if _, err := w.again(s); err != nil || inFiles(t, objects) != whole {
				t.Errorf("sent again: %v", err)
			}
		})
	}
}

// What waits cannot be published, and something in it cannot be moved. The new
// files stay all the same, so one upload is enough to publish it.
func TestTheNewOnesStayBesideWhatCannotGo(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	for _, form := range forms {
		t.Run(form, func(t *testing.T) {
			t.Parallel()
			s := w.inForm(t, form, false)
			if form == "all is a file" || w.publishes(photo(t, s)) == nil {
				return // it is placed anew and not mended, or can be published
			}
			stuck := filepath.Join(w.placeIn(s), "zz")
			when(t, s, "synced", "", func(string) {
				if err := os.WriteFile(stuck, nil, 0o600); err != nil {
					t.Error(err)
				}
			})
			refused.Store(stuck, true)
			if _, err := w.again(s); !errors.Is(err, fs.ErrPermission) || violationsOf(err) != nil {
				t.Errorf("answered %v", err)
			}
			if err := w.publishes(photo(t, s)); err != nil {
				t.Errorf("published: %v", err)
			}
			still(s).step = func(string, string) {}
			refused.Delete(stuck)
			if _, err := w.again(s); err != nil || inFiles(t, w.placeIn(s)) != inFiles(t, w.objects()) {
				t.Errorf("sent again: %v", err)
			}
		})
	}
}

// Between its check and its trial a file of the revision that is in the
// repository only is damaged: the trial finds that, and nothing waits.
func TestTheTrialReadsTheRevision(t *testing.T) {
	t.Parallel()
	ctx, s, c := context.Background(), newStore(t), newClient(t)
	files := map[string]string{"a.md": "kept, and long enough to be damaged in its middle\n", "b.md": "first\n"}
	c.revision(files)
	first := publish(t, s, c, "")
	files["b.md"] = "second\n"
	c.revision(files)
	watch(s).before = sync.OnceFunc(func() { damagedInItsPack(t, s, c.git("rev-parse", first.Commit+":a.md")) })
	if _, err := s.Receive(ctx, testKey, first.Commit, bytes.NewReader(c.bundle(first.Commit))); ends(err) != unread {
		t.Errorf("answered %v", err)
	}
	if names := waiting(t, s); len(names) != 0 {
		t.Errorf("there is %v", names)
	}
}

// What was checked is what waits in the end. When something else changes it on
// the way the answer is a fault, the commit keeps its name, and the next upload
// makes it whole.
func TestWhatIsMendedIsWhatWasChecked(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	packIn := func(objects string) string {
		packs, _ := filepath.Glob(filepath.Join(objects, "pack", "*.pack"))
		if len(packs) == 0 {
			t.Fatal("no pack")
		}
		return packs[len(packs)-1]
	}
	half := func(file string) {
		if err := errors.Join(os.Chmod(file, 0o600), os.Truncate(file, 40)); err != nil {
			t.Error(err)
		}
	}
	for name, c := range map[string]struct {
		step   string
		do     func(path string)
		stands bool // what waits is as it was
	}{
		"the new one goes before it is placed": {"place", func(work string) { _ = os.RemoveAll(filepath.Join(work, "objects")) }, true},
		"the new one is damaged":               {"place", func(work string) { half(packIn(filepath.Join(work, "objects"))) }, true},
		"its pack goes when it is placed":      {"mended", func(place string) { _ = os.Remove(packIn(filepath.Join(place, "objects"))) }, false},
		"it is damaged when it is placed":      {"mended", func(place string) { half(packIn(filepath.Join(place, "objects"))) }, false},
		"another file comes":                   {"mended", func(place string) { _ = os.WriteFile(filepath.Join(place, "objects", "x"), nil, 0o600) }, false},
	} {
		for _, form := range []string{"loose", "no pack"} {
			t.Run(name+", "+form, func(t *testing.T) {
				s := w.inForm(t, form, false)
				place := filepath.Join(s.stagingDir(testKey), w.staged.Commit)
				was := looksLike(place)
				when(t, s, c.step, "", c.do)
				if _, err := w.again(s); err == nil || violationsOf(err) != nil {
					t.Errorf("answered %v", err)
				}
				if same := fmt.Sprint(looksLike(place)) == fmt.Sprint(was); c.stands && !same || !slices.Equal(waiting(t, s), []string{w.staged.Commit}) {
					t.Errorf("as it was: %v, and there is %v", same, waiting(t, s))
				}
				still(s).step = func(string, string) {}
				if _, err := w.again(s); err != nil {
					t.Errorf("sent again: %v", err)
				}
				if err := w.publishes(s); err != nil {
					t.Errorf("published: %v", err)
				}
			})
		}
	}
}

// Another letter anywhere in a file that waits: the next upload mends it.
func TestADamagedLetterIsMended(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	s, whole := w.copied(t, w.at), inFiles(t, w.objects())
	place := filepath.Join(s.stagingDir(testKey), w.staged.Commit)
	is, err := contents(w.objects())
	if err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(w.objects(), "pack", "*"))
	letters := 0
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		at := []int{len(raw) - 1}
		for n := 0; n < len(raw); n += max(1, len(raw)/20) {
			at = append(at, n)
		}
		for _, n := range at {
			letters++
			other := bytes.Clone(raw)
			other[n] ^= 1 << (n % 8)
			own, err := s.newRoom(testKey)
			if err != nil {
				t.Fatal(err)
			}
			packs := filepath.Join(place, "objects", "pack")
			if err := errors.Join(os.RemoveAll(packs), os.CopyFS(packs, os.DirFS(filepath.Dir(file))), os.Remove(filepath.Join(packs, filepath.Base(file))),
				os.WriteFile(filepath.Join(packs, filepath.Base(file)), other, 0o600), os.CopyFS(filepath.Join(own.work, "objects"), os.DirFS(w.objects()))); err != nil {
				t.Fatal(err)
			}
			if err := s.mend(place, own, is); err != nil || inFiles(t, filepath.Dir(packs)) != whole {
				t.Errorf("%s, %d: %v", filepath.Ext(file), n, err)
			}
			own.leave()
		}
	}
	if letters < 40 {
		t.Errorf("only %d letters", letters)
	}
	if err := w.publishes(s); err != nil {
		t.Error(err)
	}
}

// From the moment an upload waits for the lock of staging it starts no git:
// others wait for the same lock. So nothing about git changes what becomes of a
// commit that was found good.
func TestNoGitRunsUnderTheLock(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	for _, form := range append([]string{"none waits"}, forms...) {
		t.Run(form, func(t *testing.T) {
			t.Parallel()
			s := w.copied(t, w.at)
			if form == "none waits" {
				s.Discard(testKey, w.staged.Commit)
			} else {
				w.as(t, s, form)
			}
			log := filepath.Join(t.TempDir(), "log")
			asGit(t, s, `echo "$*" >> '`+log+`'`)
			before := 0
			when(t, s, "wait", s.stagingDir(testKey), func(string) {
				raw, _ := os.ReadFile(log)
				before = len(raw)
			})
			if _, err := w.again(s); err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(log)
			if err != nil || before == 0 || len(raw) != before {
				t.Errorf("before the lock %d letters, and after that %q, %v", before, raw[before:], err)
			}
		})
	}
}

// Whether the new one can be published is tried by a publication that comes to
// nothing: it changes neither the repository, its refs included, nor what waits,
// and leaves nothing. When it cannot be done nothing is mended either, and what
// could be published can be.
func TestTheTrialLeavesNothing(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	const one = `case "$GIT_OBJECT_DIRECTORY|$*" in */asked"|"*"index-pack --stdin"*) `
	for name, c := range map[string]struct {
		script string
		gone   bool // the time is over
		left   bool // what it wrote cannot be removed
	}{
		"it can":                 {script: ":"},
		"there is no room":       {script: one + `trap '' XFSZ; ulimit -f 0;; esac`},
		"git is killed":          {script: one + "kill -9 $$;; esac"},
		"killed when it is done": {script: one + `"$git" "$@"; kill -9 $$;; esac`},
		"the time is over":       {script: ":", gone: true},
		"it cannot be removed":   {script: one + `"$git" "$@"; x=$?; mkdir "$GIT_OBJECT_DIRECTORY/x"; echo > "$GIT_OBJECT_DIRECTORY/x/y"; chmod 0500 "$GIT_OBJECT_DIRECTORY/x"; exit $x;; esac`, left: true},
	} {
		for _, form := range []string{"loose", "a .keep", "reverse index, its checksum", "no pack"} {
			t.Run(name+", "+form, func(t *testing.T) {
				t.Parallel()
				could := w.publishes(w.inForm(t, form, false)) == nil
				s, work, good := w.inForm(t, form, false), t.TempDir(), name == "it can"
				place, was := filepath.Join(s.stagingDir(testKey), w.staged.Commit), looksLike(s.root)
				waits, repo := looksLike(place), looksLike(s.repoDir(testKey))
				t.Cleanup(func() { opened(work) })
				if err := os.CopyFS(filepath.Join(work, "objects"), os.DirFS(w.objects())); err != nil {
					t.Fatal(err)
				}
				had := looksLike(work)
				asGit(t, s, c.script)
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				if c.gone {
					when(t, s, "have", "", func(string) { cancel() })
				}
				is, err := s.tried(ctx, view{gitDir: s.repoDir(testKey)}, work, w.staged)
				if want, _ := contents(w.objects()); (err == nil) != good || violationsOf(err) != nil || good && !maps.Equal(is, want) {
					t.Errorf("%q, %v", is, err)
				}
				if fmt.Sprint(looksLike(s.root)) != fmt.Sprint(was) {
					t.Error("the store was changed")
				}
				if left := looksLike(work); (fmt.Sprint(left) != fmt.Sprint(had)) != c.left {
					t.Errorf("left: %d names, and there were %d", len(left), len(had))
				}
				if good || c.gone {
					return
				}
				if _, err = w.again(s); err == nil || violationsOf(err) != nil {
					t.Errorf("sent again: %v", err)
				}
				if fmt.Sprint(looksLike(place)) != fmt.Sprint(waits) || fmt.Sprint(looksLike(s.repoDir(testKey))) != fmt.Sprint(repo) {
					t.Error("sent again: what waits, or the repository, was changed")
				}
				if err := w.publishes(newStoreOn(t, s.root, &fakeScanner{})); could && err != nil {
					t.Errorf("published: %v", err)
				}
			})
		}
	}
}

// The repository may have the commit already, from a publication that was given
// up. What was just checked is asked by itself all the same: when it is not one
// whole pack with the commit in it, nothing takes its place.
func TestTheTrialAsksWhatCameByItself(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	// packs are the forms the others do not have: what they start from, and the
	// objects of one pack more.
	packs := map[string]struct{ form, holds string }{
		"an empty pack":                    {"neither", ""},
		"the pack of another commit":       {"neither", w.first.Commit},
		"two packs":                        {"as it is", w.first.Commit},
		"another pack than its index says": {"as it is", w.staged.Commit + "\n" + w.first.Commit},
	}
	for _, held := range []bool{false, true} {
		for _, is := range []string{"as it is", "v1 index", "loose", "pack, half", "pack, a letter", "index, a letter", "index, half", "index of another pack", "no index", "no pack", "neither", "an empty pack", "the pack of another commit", "two packs", "another pack than its index says"} {
			t.Run(fmt.Sprintf("%s, held %v", is, held), func(t *testing.T) {
				t.Parallel()
				form, more := is, false
				if packs[is].form != "" {
					form, more = packs[is].form, true
				}
				s, work := w.inForm(t, form, held), t.TempDir()
				if more {
					cmd := exec.Command("git", "-C", s.repoDir(testKey), "pack-objects", "-q", filepath.Join(w.placeIn(s), "pack", "pack"))
					cmd.Env = append(os.Environ(), "GIT_ALTERNATE_OBJECT_DIRECTORIES="+w.objects())
					if cmd.Stdin = strings.NewReader(packs[is].holds); packs[is].holds != "" {
						cmd.Stdin = strings.NewReader(packs[is].holds + "\n")
					}
					out, err := cmd.CombinedOutput()
					if err != nil {
						t.Fatalf("%v: %s", err, out)
					}
					if is == "another pack than its index says" {
						one := filepath.Join(w.placeIn(s), "pack", "pack-"+strings.TrimSpace(string(out)))
						was, _ := filepath.Glob(filepath.Join(w.objects(), "pack", "*.idx"))
						raw, err := os.ReadFile(was[0])
						if err := errors.Join(err, os.Remove(one+".idx"), os.WriteFile(one+".idx", raw, 0o600)); err != nil {
							t.Fatal(err)
						}
						for _, ext := range []string{".pack", ".idx", ".rev"} {
							_ = os.Remove(filepath.Join(w.placeIn(s), "pack", strings.TrimSuffix(filepath.Base(was[0]), ".idx")+ext))
						}
					}
				}
				if err := os.CopyFS(filepath.Join(work, "objects"), os.DirFS(w.placeIn(s))); err != nil {
					t.Fatal(err)
				}
				_, err := s.tried(context.Background(), view{gitDir: s.repoDir(testKey)}, work, w.staged)
				if (err == nil) != (is == "as it is") || violationsOf(err) != nil {
					t.Errorf("answered %v", err)
				}
			})
		}
	}
}

// The store reads how git writes a pack and its index. A git that writes them in
// another form by itself fails here, and not at the first upload. Of those it can
// be told to write, the store knows some; any other is an error, and no refusal.
func TestTheFormsGitWrites(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	sealed := func(raw []byte) []byte {
		sum := sha1.Sum(raw)
		return append(raw, sum[:]...)
	}
	version, _ := exec.Command("git", "--version").Output()
	for name, c := range map[string]struct {
		knows bool
		args  []string // of git index-pack
		pack  byte     // the version of the pack
	}{
		"by itself":              {true, nil, 2},
		"offsets of 64 bits":     {true, []string{"--index-version=2,0x10"}, 2},
		"with a reverse index":   {true, []string{"--rev-index"}, 2},
		"an index of version 1":  {false, []string{"--index-version=1"}, 2},
		"a pack of version 3":    {false, nil, 3},
		"a pack of version four": {false, nil, 4},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			packs, err := filepath.Glob(filepath.Join(w.objects(), "pack", "*.pack"))
			if err != nil || len(packs) != 1 {
				t.Fatal(packs, err)
			}
			raw, err := os.ReadFile(packs[0])
			pack, index := filepath.Join(dir, "a.pack"), filepath.Join(dir, "a.idx")
			if err := errors.Join(err, os.WriteFile(pack, raw, 0o600)); err != nil {
				t.Fatal(err)
			}
			if out, err := exec.Command("git", append(append([]string{"index-pack"}, c.args...), "-o", index, pack)...).CombinedOutput(); err != nil {
				t.Skipf("this git does not write it: %s", out)
			}
			if c.pack != raw[7] { // the same but for that, and the sums are right
				was, err := os.ReadFile(index)
				raw[7] = c.pack
				raw = sealed(raw[:len(raw)-sha1.Size])
				was = append(was[:len(was)-2*sha1.Size], raw[len(raw)-sha1.Size:]...)
				if err := errors.Join(err, os.Remove(index), os.WriteFile(index, sealed(was), 0o600), os.WriteFile(pack, raw, 0o600)); err != nil {
					t.Fatal(err)
				}
			}
			is, err := contents(dir)
			if err != nil {
				t.Fatal(err)
			}
			if err := onePack(dir, is, w.staged.Commit); (err == nil) != c.knows || violationsOf(err) != nil {
				t.Errorf("%s: %v", bytes.TrimSpace(version), err)
			}
		})
	}
	// And what an upload is, from git to the store.
	is, err := contents(w.objects())
	if err := errors.Join(err, onePack(w.objects(), is, w.staged.Commit)); err != nil {
		t.Errorf("%s: %v", bytes.TrimSpace(version), err)
	}
}

// asItStands is looksLike with the dates of everything, dir itself included. When
// it is the same nobody wrote there, nor gave a mode or a date.
func asItStands(dir string) string {
	out := looksLike(dir)
	for name, raw := range out {
		if info, err := os.Lstat(dir + name); err == nil {
			out[name] = fmt.Sprint(info.ModTime().UnixNano(), changeTime(info).UnixNano(), raw)
		}
	}
	return fmt.Sprint(out)
}

// behinds is what a link in the place of a directory leads to: the directory
// that was there, with a mode, or a file.
var behinds = map[string]func(behind string) error{
	"a directory":            func(string) error { return nil },
	"a directory, read only": func(behind string) error { return os.Chmod(behind, 0o500) },
	"a directory for all":    func(behind string) error { return os.Chmod(behind, 0o755) },
	"a file": func(behind string) error {
		return errors.Join(os.RemoveAll(behind), os.WriteFile(behind, []byte("another's\n"), 0o600))
	},
}

// linked has a link stand in the place of the directory which of the commit that
// waits, and returns the link and what is behind it.
func (w waitingScope) linked(t *testing.T, s *Store, which, to string) (link, behind string) {
	t.Helper()
	link, behind = filepath.Join(s.stagingDir(testKey), w.staged.Commit, which), filepath.Join(t.TempDir(), "behind")
	if which == "objects/pack" {
		_ = os.MkdirAll(link, 0o700) // loose ones have none
	}
	if err := errors.Join(os.Rename(link, behind), os.Symlink(behind, link)); err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { opened(behind) })
	if err := behinds[to](behind); err != nil {
		t.Fatal(err)
	}
	return link, behind
}

// A link in the place of a directory is not followed: what is behind it stays as
// it is, in name, byte, mode and date. Until its hour is over an upload of the
// commit is a fault and changes nothing; then the link goes.
func TestALinkInWhatWaitsIsNotFollowed(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	for _, which := range []string{"", "objects", "objects/pack"} {
		for _, form := range []string{"as it is", "loose", "no pack"} {
			for to := range behinds {
				if to != "a directory" && form != "as it is" {
					continue // what is behind has nothing to do with the form
				}
				for _, sent := range []string{"in time", "over", "over, and not swept"} {
					over := sent != "in time"
					t.Run(fmt.Sprintf("%q, %s, %s, %s", which, form, to, sent), func(t *testing.T) {
						t.Parallel()
						s := w.inForm(t, form, false)
						_, behind := w.linked(t, s, which, to)
						could := w.publishes(newStoreOn(t, s.root, &fakeScanner{})) == nil
						was := asItStands(behind)
						if sent == "over, and not swept" {
							free, err := dirlock.Try(s.stagingDir(testKey), stagingLock)
							if err != nil {
								t.Fatal(err)
							}
							when(t, s, "room", "", func(string) { free() })
						}
						if over {
							still(s).now = fixedClock(w.at.Add(2 * time.Hour))
						}
						if _, err := w.again(s); (err == nil) != over || violationsOf(err) != nil {
							t.Errorf("answered %v", err)
						}
						if asItStands(behind) != was {
							t.Error("what is behind the link was changed")
						}
						if err := w.publishes(s); (err == nil) != (over || could) {
							t.Errorf("published: %v", err)
						}
						if sent == "over" { // and a sweep takes the link only
							s := w.inForm(t, form, false)
							_, behind := w.linked(t, s, which, to)
							was := asItStands(behind)
							still(s).now = fixedClock(w.at.Add(2 * time.Hour))
							s.sweepAll()
							if names := waiting(t, s); len(names) != 0 || asItStands(behind) != was {
								t.Errorf("after a sweep there is %v", names)
							}
						}
					})
				}
			}
		}
	}
}

// Nor when it is to go and does not: not from its place, or, once it is out of
// it, not from the disk.
func TestALinkThatDoesNotGoIsNotFollowed(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	if !modesHold(t) {
		anyway(t)
	}
	for _, which := range []string{"", "objects", "objects/pack"} {
		for to := range behinds {
			t.Run(fmt.Sprintf("%q, %s", which, to), func(t *testing.T) {
				t.Parallel()
				s := w.copied(t, w.at)
				link, behind := w.linked(t, s, which, to)
				was, in := asItStands(behind), filepath.Dir(link)
				free, err := dirlock.Try(s.stagingDir(testKey), stagingLock)
				if err != nil {
					t.Fatal(err)
				}
				when(t, s, "room", "", func(string) { free() }) // no sweep takes it
				step, at := "mend", link
				if which == "" { // the new one has its place then, and the link is removed next
					step, at = "placed", ""
				}
				when(t, s, step, at, func(string) {
					if err := os.Chmod(in, 0o500); err != nil {
						t.Error(err)
					}
				})
				still(s).now = fixedClock(w.at.Add(2 * time.Hour))
				if _, err := w.again(s); (err == nil) != (which == "") || violationsOf(err) != nil {
					t.Errorf("answered %v", err)
				}
				if asItStands(behind) != was {
					t.Error("what is behind the link was changed")
				}
			})
		}
	}
}

// What is behind a link is not read either, to know what is there: not where a
// directory should be, nor where a file should.
func TestContentsReadsThroughNoLink(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	for name, link := range map[string]func(objects string) (path string){
		"objects":      func(objects string) string { return objects },
		"objects/pack": func(objects string) string { return filepath.Join(objects, "pack") },
		"a pack": func(objects string) string {
			packs, _ := filepath.Glob(filepath.Join(objects, "pack", "*.pack"))
			return packs[0]
		},
	} {
		for _, to := range []string{"what was there", "a file", "nothing"} {
			t.Run(name+" is a link to "+to, func(t *testing.T) {
				objects, behind := filepath.Join(t.TempDir(), "objects"), filepath.Join(t.TempDir(), "behind")
				if err := os.CopyFS(objects, os.DirFS(w.objects())); err != nil {
					t.Fatal(err)
				}
				path := link(objects)
				if err := errors.Join(os.Rename(path, behind), os.Symlink(behind, path)); err != nil {
					t.Skip(err)
				}
				if to != "what was there" {
					if err := os.RemoveAll(behind); err != nil {
						t.Fatal(err)
					}
				}
				if to == "a file" {
					if err := os.WriteFile(behind, []byte("another's\n"), 0o600); err != nil {
						t.Fatal(err)
					}
				}
				if is, err := contents(objects); is != nil || !errors.Is(err, errALink) {
					t.Errorf("answered %q, %v", is, err)
				}
			})
		}
	}
}

// A link in the place of a file gives way to the file that was sent, also when it
// leads to the same bytes: what is behind it can go at any time, and stays as it is.
func TestALinkToAPackGivesWay(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	for name, change := range map[string]func(behind string) error{
		"the same bytes": func(string) error { return nil },
		"other bytes":    func(behind string) error { return os.WriteFile(behind, []byte("another's\n"), 0o600) },
		"nothing":        os.Remove,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s, behind := w.copied(t, w.at), filepath.Join(t.TempDir(), "behind")
			objects := s.stagedObjects(testKey, w.staged.Commit)
			packs, _ := filepath.Glob(filepath.Join(objects, "pack", "*.pack"))
			if len(packs) != 1 {
				t.Fatal(packs)
			}
			if err := errors.Join(os.Rename(packs[0], behind), os.Symlink(behind, packs[0])); err != nil {
				t.Skip(err)
			}
			if err := errors.Join(os.Chmod(behind, 0o640), change(behind)); err != nil {
				t.Fatal(err)
			}
			was := asItStands(behind)
			if st, err := w.again(s); err != nil || !st.StagedAt.Equal(w.at) {
				t.Errorf("answered %v, %v", st.StagedAt, err)
			}
			if asItStands(behind) != was {
				t.Error("what is behind the link was changed")
			}
			if inFiles(t, objects) != inFiles(t, w.objects()) {
				t.Error("it is not what was sent")
			}
			packs, _ = filepath.Glob(filepath.Join(objects, "pack", "*"))
			for _, file := range packs {
				if info, err := os.Lstat(file); err != nil || !info.Mode().IsRegular() {
					t.Errorf("%s is no file: %v", filepath.Base(file), err)
				}
			}
			if err := w.publishes(s); err != nil {
				t.Errorf("published: %v", err)
			}
		})
	}
}

// What gets the name is the commit that was sent, whatever the repository has.
func TestWhatIsPlacedIsTheCommit(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	for name, c := range map[string]struct {
		held bool
		do   func(t *testing.T, s *Store)
	}{
		"its objects go while it is placed": {true, func(t *testing.T, s *Store) {
			when(t, s, "place", "", func(work string) {
				if err := os.RemoveAll(filepath.Join(work, "objects")); err != nil {
					t.Error(err)
				}
			})
		}},
		"others are there when it has its name": {true, func(t *testing.T, s *Store) {
			when(t, s, "placed", "", func(staging string) {
				packs, _ := filepath.Glob(filepath.Join(staging, w.staged.Commit, "objects", "pack", "*.pack"))
				if len(packs) != 1 || os.Remove(packs[0]) != nil {
					t.Error(packs)
				}
			})
		}},
		"git packs another": {false, func(t *testing.T, s *Store) {
			asGit(t, s, `case "$*" in *"pack-objects --revs --stdout"*) cat >/dev/null; echo '`+w.head.Commit+`' | "$git" pack-objects --stdout -q; exit;; esac`)
		}},
		"git packs another once it was read": {false, func(t *testing.T, s *Store) {
			asGit(t, s, `case "$*" in *"pack-objects --revs --stdout -q --local"*) cat >/dev/null; echo '`+w.head.Commit+`' | "$git" pack-objects --stdout -q; exit;; esac`)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			s := w.copied(t, w.at)
			if c.held {
				if err := s.Promote(context.Background(), testKey, w.staged); err != nil {
					t.Fatal(err)
				}
			}
			s.Discard(testKey, w.staged.Commit)
			c.do(t, s)
			if st, err := w.again(s); err == nil || violationsOf(err) != nil {
				t.Errorf("answered %+v, %v", st, err)
			}
			if names := waiting(t, s); len(names) != 0 {
				t.Errorf("there is %v", names)
			}
		})
	}
}

// Git looks at what a publication writes: all that it names is there.
func TestAPackThatLacksAFileIsNotPublished(t *testing.T) {
	t.Parallel()
	s, work, ctx := newStore(t), t.TempDir(), context.Background()
	commit := aCommit(t, s, work, 1)
	asGit(t, s, `case "$*" in *"pack-objects --revs --stdout"*) "$git" rev-list --objects --stdin | cut -d' ' -f1 | sed '$d' | "$git" pack-objects --stdout -q; exit;; esac`)
	if err := s.publishes(ctx, testKey, filepath.Join(work, "objects"), Staged{Commit: commit}); err == nil {
		t.Error("published")
	}
	if there, err := s.isCommit(ctx, view{gitDir: s.repoDir(testKey)}, commit); there || err != nil {
		t.Errorf("the repository has it: %v, %v", there, err)
	}
}

// How long the lock of staging is held while what waits is mended, and what a
// publication and its reading of the whole revision take: a measurement, not a
// rule. The revision is about the largest there is.
func TestTheTimeOfMending(t *testing.T) {
	if os.Getenv("AEOS_TEST_TIME") == "" {
		t.Skip("a measurement: set AEOS_TEST_TIME")
	}
	ctx, noise := context.Background(), rand.New(rand.NewPCG(1, 2))
	text := func() string { // it does not get much smaller
		raw := make([]byte, 4000)
		for i := range raw {
			raw[i] = byte(noise.Uint32())
		}
		return hex.EncodeToString(raw)
	}
	files := map[string]string{}
	for i := range 1900 {
		files[fmt.Sprintf("d%02d/f%04d.md", i/40, i)] = text()
	}
	clock := func(do func() error) time.Duration {
		t.Helper()
		began := time.Now()
		if err := do(); err != nil {
			t.Fatal(err)
		}
		return time.Since(began).Round(100 * time.Microsecond)
	}
	for range 3 {
		s, c := newStoreOn(t, t.TempDir(), &fakeScanner{}), newClient(t)
		var w waitingScope
		send := func(head string) time.Duration {
			c.revision(files)
			bundle := bytes.NewReader(c.bundle(head))
			return clock(func() (err error) { w.staged, err = s.Receive(ctx, testKey, head, bundle); return err })
		}
		t.Logf("an upload: %v", send(""))
		objects, whole := s.stagedObjects(testKey, w.staged.Commit), filepath.Join(t.TempDir(), "whole")
		if err := os.CopyFS(whole, os.DirFS(objects)); err != nil {
			t.Fatal(err)
		}
		for _, form := range []string{"as it is", "v1 index", "loose"} {
			w.as(t, s, form)
			own, err := s.newRoom(testKey)
			if err := errors.Join(err, os.CopyFS(filepath.Join(own.work, "objects"), os.DirFS(whole))); err != nil {
				t.Fatal(err)
			}
			is, err := contents(whole)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("under the lock, %s: %v", form, clock(func() error {
				release, err := s.own(ctx, s.stagingDir(testKey))
				if err != nil {
					return err
				}
				defer release()
				final := filepath.Dir(objects)
				return errors.Join(s.mend(final, own, is), s.renew(final, own, &w.staged))
			}))
			own.leave()
		}
		publish := func() time.Duration {
			return clock(func() error { return s.Promote(ctx, testKey, w.staged) })
		}
		t.Logf("the first publication: %v", publish())
		if err := s.SetHead(ctx, testKey, w.staged.Commit); err != nil {
			t.Fatal(err)
		}
		files["d00/f0001.md"] = text()
		send(w.staged.Commit)
		t.Logf("a publication of one changed file: %v", publish())
		t.Logf("reading the revision alone: %v", clock(func() error {
			return s.readWhole(ctx, view{gitDir: s.repoDir(testKey)}, w.staged.Commit)
		}))
	}
}

// How long an upload, the trial in it, and what that asks of the one pack take: a
// measurement, not a rule. The last revision is the largest there is.
func TestTheTimeOfTheTrial(t *testing.T) {
	if os.Getenv("AEOS_TEST_TIME") == "" {
		t.Skip("a measurement: set AEOS_TEST_TIME")
	}
	ctx, noise := context.Background(), rand.New(rand.NewPCG(3, 4))
	clock := func(do func() error) time.Duration {
		t.Helper()
		began := time.Now()
		if err := do(); err != nil {
			t.Fatal(err)
		}
		return time.Since(began).Round(100 * time.Microsecond)
	}
	for _, n := range []int{1, 1000, maxFiles - 1} { // and the manifest
		files := map[string]string{}
		for i := range n {
			raw := make([]byte, 4000)
			for j := range raw {
				raw[j] = byte(noise.Uint32())
			}
			files[fmt.Sprintf("d%02d/f%04d.md", i/40, i)] = hex.EncodeToString(raw)
		}
		for range 3 {
			s, c := newStoreOn(t, t.TempDir(), &fakeScanner{}), newClient(t)
			c.revision(files)
			bundle := bytes.NewReader(c.bundle(""))
			var staged Staged
			whole := clock(func() (err error) { staged, err = s.Receive(ctx, testKey, "", bundle); return err })
			work := t.TempDir()
			if err := os.CopyFS(filepath.Join(work, "objects"), os.DirFS(s.stagedObjects(testKey, staged.Commit))); err != nil {
				t.Fatal(err)
			}
			repo := view{gitDir: s.repoDir(testKey)}
			trial := clock(func() error { _, err := s.tried(ctx, repo, work, staged); return err })
			objects := filepath.Join(work, "objects")
			is, err := contents(objects)
			if err != nil {
				t.Fatal(err)
			}
			pack := clock(func() error { return onePack(objects, is, staged.Commit) })
			index, _ := filepath.Glob(filepath.Join(objects, "pack", "*.idx"))
			git := clock(func() error {
				_, err := s.git.run(ctx, view{gitDir: repo.gitDir, quarantine: objects}, nil, "verify-pack", "-v", index[0])
				return err
			})
			t.Logf("%d files: an upload %v, the trial in it %v, its one pack %v (git verify-pack: %v)", n, whole, trial, pack, git)
		}
	}
}
