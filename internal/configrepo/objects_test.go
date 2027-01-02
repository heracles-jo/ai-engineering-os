package configrepo

import (
	"bytes"
	"compress/zlib"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
	"github.com/heracles-jo/ai-engineering-os/internal/testprogram"
)

// asGit puts a script in the place of the git of s. $git is the real one.
func asGit(t *testing.T, s *Store, script string) {
	t.Helper()
	still(s).git.exec.Path = standIn(t, s, script)
}

// standIn is the git of s with that script before it. A system may look at every
// new program when it is first run: many stores with one script share it.
func standIn(t *testing.T, s *Store, script string) string {
	t.Helper()
	stub := filepath.Join(t.TempDir(), "git")
	testprogram.Write(t, stub, "#!/bin/sh\ngit='"+s.git.exec.Path+"'\n"+script+"\nexec \"$git\" \"$@\"\n")
	if err := exec.Command(stub, "version").Run(); err != nil {
		t.Skip("this system runs no script")
	}
	return stub
}

// readOne asks for an object of the repository as the check does.
func readOne(s *Store, kind, id string) error {
	objects, err := s.objects(context.Background(), view{gitDir: s.repoDir(testKey)})
	if err != nil {
		return err
	}
	defer objects.end()
	_, err = objects.read(kind, id, maxFileBytes)
	return err
}

// An answer of git about an object is one when it is the object. No other
// refuses what was sent, or accepts it: not for an upload, and not for what
// waits, which stays as it is.
func TestAnAnswerThatIsNotTheObjectRefusesNothing(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	for _, kind := range []string{"commit", "tree", "blob"} {
		for name, edit := range map[string]string{ // of the answer; then git ends
			"nothing":                      `cat >/dev/null`,
			"it fails":                     `cat >/dev/null; exit 128`,
			"half of a line":               `head -c 30`,
			"half of it":                   `head -c 60`,
			"the first line only":          `head -n 1`,
			"without the end of the line":  `head -n 1 | tr -d '\n'`,
			"what is no answer":            `cat >/dev/null; echo hello`,
			"other letters":                `tr npsuvwxyz NPSUVWXYZ`, // none of them is in the first line
			"another object":               `sed '1s/^......../00000000/'`,
			"it does not say which object": `sed '1s/^[0-9a-f]* //'`,
			"another length":               `sed '1s/ KIND / KIND 1/'`,
			"more than any limit":          `sed '1s/ KIND .*/ KIND 99999999/'`,
			"more, and as many bytes":      `sed -n '1s/ KIND .*/ KIND 3000000/p'; head -c 3000000 /dev/zero; echo`,
			"less than nothing":            `sed '1s/ KIND .*/ KIND -5/'`,
			"a kind there is none":         `sed '1s/ KIND / blub /'`,
			"another kind":                 `sed '1s/ KIND / tag /'`,
			"another kind, and no more":    `head -n 1 | sed 's/ KIND / tag /'`,
			"it is missing":                `sed '1s/ KIND .*/ missing/'`,
			"it is missing, and no more":   `head -n 1 | sed 's/ KIND .*/ missing/'`,
			"missing, and something wrong": `sed '1s/ KIND .*/ missing/'; echo damaged >&2`,
		} {
			t.Run("a "+kind+": "+name, func(t *testing.T) {
				t.Parallel()
				s := w.copied(t, w.at)
				was := waiting(t, s)
				asGit(t, s, strings.ReplaceAll(`for a in "$@"; do
	[ "$a" = --batch ] && while read -r id; do
		if [ "$("$git" cat-file -t "$id")" = KIND ]; then
			echo "$id" | "$git" "$@" | { `+edit+`; }
			exit
		fi
		echo "$id" | "$git" "$@"
	done && exit
done`, "KIND", kind))
				if _, err := s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(w.other)); telemetry.Class(err) != telemetry.CodeStoreUnreadable || violationsOf(err) != nil {
					t.Errorf("an upload: %v %+v", err, violationsOf(err))
				}
				if err := checkAgain(s, w.staged.Commit); err == nil || violationsOf(err) != nil || errors.Is(err, ErrUnknownCommit) {
					t.Errorf("a check of what waits: %v", err)
				}
				if is := waiting(t, s); fmt.Sprint(is) != fmt.Sprint(was) {
					t.Errorf("%v waits, and before %v", is, was)
				}
			})
		}
	}
}

// A git that is stopped, since the time is over or nobody waits, is no fault of
// the store.
func TestAReadThatIsStopped(t *testing.T) {
	t.Parallel()
	s := aWaitingScope(t).copied(t, time.Now())
	asGit(t, s, `for a in "$@"; do [ "$a" = --batch ] && exec sleep 60; done`)
	ctx, cancel := context.WithCancel(context.Background())
	objects, err := s.objects(ctx, view{gitDir: s.repoDir(testKey)})
	if err != nil {
		t.Fatal(err)
	}
	defer objects.end()
	cancel()
	if _, err := objects.read("commit", strings.Repeat("ab", 20), maxCommitBytes); !errors.Is(err, context.Canceled) || telemetry.Class(err) == telemetry.CodeStoreUnreadable {
		t.Errorf("got %v", err)
	}
}

// What cannot be opened is said to be that, though git calls it a fault of its
// own.
func TestAPublicationOfWhatCannotBeOpened(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	s := w.copied(t, w.at)
	packs, _ := filepath.Glob(filepath.Join(s.stagedObjects(testKey, w.staged.Commit), "pack", "*.pack"))
	if len(packs) != 1 || os.Chmod(packs[0], 0) != nil {
		t.Fatalf("%d packs", len(packs))
	}
	if _, err := os.ReadFile(packs[0]); err == nil {
		anyway(t)
	}
	if err := s.Promote(context.Background(), testKey, w.staged); telemetry.Class(err) != telemetry.CodeStoreUnreadable {
		t.Errorf("got %v", err)
	}
	// The check before a publication says it too: s has not checked it.
	if err := checkAgain(s, w.staged.Commit); telemetry.Class(err) != telemetry.CodeStoreUnreadable || s.Checked(testKey, w.staged) {
		t.Errorf("checked again: %v", err)
	}
	// Also when something else ends that check: another upload mends the commit,
	// and does nothing for a scanner.
	fails := errors.New("the scanner is gone")
	still(s).scanner = scannerFunc(func(string) ([]finding, error) { return nil, errors.Join(fails, os.Chmod(packs[0], 0)) })
	if err := os.Chmod(packs[0], 0o600); err != nil {
		t.Fatal(err)
	}
	if err := checkAgain(s, w.staged.Commit); telemetry.Class(err) != telemetry.CodeStoreUnreadable || errors.Is(err, fails) {
		t.Errorf("checked again as the scanner fails: %v", err)
	}
	// Not when the call was given up or its time is over: that is why it ended.
	for _, ended := range []error{context.Canceled, context.DeadlineExceeded, telemetry.WithCode(ErrScanner, telemetry.CodeScanTimeout)} {
		still(s).scanner = scannerFunc(func(string) ([]finding, error) { return nil, errors.Join(ended, os.Chmod(packs[0], 0)) })
		if err := os.Chmod(packs[0], 0o600); err != nil {
			t.Fatal(err)
		}
		if err := checkAgain(s, w.staged.Commit); !errors.Is(err, ended) || telemetry.Class(err) == telemetry.CodeStoreUnreadable {
			t.Errorf("checked again until %v: %v", ended, err)
		}
	}
	given, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.Promote(given, testKey, w.staged); !errors.Is(err, context.Canceled) || telemetry.Class(err) == telemetry.CodeStoreUnreadable {
		t.Errorf("given up: %v", err)
	}
}

// Git index-pack refuses a good pack. Whatever it says, that it says of a bad one
// too, the pack is not refused, and the log has the cause and nothing of what git
// said. It is the same for a rollback.
func TestAPackIsNotRefusedInAnyWords(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	id := strings.Repeat("ab", 20)
	for _, said := range []string{
		"fatal: pack is corrupted (SHA1 mismatch)",
		"fatal: pack has 2 unresolved deltas",
		"fatal: pack has bad object at offset 12: inflate returned -5",
		"fatal: failed to apply delta",
		"error: object " + id + ": badFilemode: contains bad file modes\nfatal: fsck error in packed object",
		"fatal: did not receive expected object " + id,
		"error: bogus commit object " + id,
		"error: object " + id + ": a sentence of another git",
		"",
		"fatal: a sentence of another git about /srv/aeos/notes.md",
		"fatal: write error: No space left on device",
		"fatal: Out of memory, malloc failed (tried to allocate 100 bytes)",
		"fatal: pack is corrupted (SHA1 mismatch)\nfatal: a sentence of another git",
		"fatal: a sentence of another git: fatal: pack is corrupted (SHA1 mismatch)",
		"error: unable to open " + id[:39] + ": Permission denied\nfatal: cannot read it",
		"error: unable to read " + id + ": Input/output error\nfatal: cannot read it",
		"error: object " + id + ": badTree: x\nfatal: write error: No space left on device",
		"error: object " + id + ": badTree: x\n" + strings.Repeat("x", 5000) + "\nfatal: write error: No space left on device",
		"error: object " + id + ": badTree: x\nfatal: Out of memory, malloc failed (tried to allocate 100 bytes)",
	} {
		for how, do := range map[string]func(*Store) error{"an upload": w.uploads, "a rollback": w.rollsBack} {
			t.Run(how+": "+said[:min(len(said), 200)], func(t *testing.T) {
				t.Parallel()
				s := w.copied(t, w.at)
				words := filepath.Join(t.TempDir(), "words")
				if err := os.WriteFile(words, []byte(said), 0o600); err != nil {
					t.Fatal(err)
				}
				was := looksLike(s.root)
				asItLooks(t, s, `cat >/dev/null; cat '`+words+`' >&2; exit 128`)
				if got := ends(do(s)); got != gitFailed {
					t.Errorf("answered %q", got)
				}
				if fmt.Sprint(looksLike(s.root)) != fmt.Sprint(was) {
					t.Error("something is left, or was changed")
				}
			})
		}
	}
	// What the pack leaves out, as it may, is in a pack of the repository that
	// has no index.
	t.Run("in a repository that cannot be read", func(t *testing.T) {
		t.Parallel()
		s := w.copied(t, w.at)
		tip := sentObject{packCommit, []byte("tree " + s.treeOf(t, view{gitDir: s.repoDir(testKey)}, w.first.Commit) + "\nparent " + w.head.Commit + "\nauthor" + byA + "committer" + byA + "\nm\n")}
		packs, _ := filepath.Glob(filepath.Join(s.repoDir(testKey), "objects", "pack", "*.idx"))
		away := 0
		for _, index := range packs {
			raw, err := os.ReadFile(index)
			if err != nil {
				t.Fatal(err)
			}
			if out, err := s.git.run(context.Background(), view{}, bytes.NewReader(raw), "show-index", "--object-format=sha1"); err != nil {
				t.Fatal(err)
			} else if strings.Contains(string(out), w.first.Commit) {
				away++
				if err := os.Rename(index, index+".away"); err != nil {
					t.Fatal(err)
				}
			}
		}
		if away != 1 {
			t.Fatalf("%d of %d packs have the first revision", away, len(packs))
		}
		asItLooks(t, s, `cat >/dev/null; echo 'fatal: did not receive expected object `+id+`' >&2; exit 128`)
		if _, err := s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(bundleOn(w.head.Commit, tip, packIn(bundleOf(tip))))); ends(err) != unread {
			t.Errorf("answered %v", err)
		}
	})
}

// raw writes an object as it is given, whatever git thinks of it, and says its
// id. No git is started: some of the tests need thousands.
func (c *client) raw(kind string, content []byte) string {
	c.t.Helper()
	whole := append(fmt.Appendf(nil, "%s %d\x00", kind, len(content)), content...)
	sum := sha1.Sum(whole)
	id := hex.EncodeToString(sum[:])
	dir := filepath.Join(c.dir, ".git", "objects", id[:2])
	var packed bytes.Buffer
	z := zlib.NewWriter(&packed)
	_, err := z.Write(whole)
	if err = errors.Join(err, z.Close(), os.MkdirAll(dir, 0o755), os.WriteFile(filepath.Join(dir, id[2:]), packed.Bytes(), 0o600)); err != nil {
		c.t.Fatal(err)
	}
	return id
}

// tree is raw for a directory of these entries, each a mode, a name and an id.
func (c *client) tree(entries ...[3]string) string {
	c.t.Helper()
	var raw bytes.Buffer
	for _, e := range entries {
		id, err := hex.DecodeString(e[2])
		if err != nil {
			c.t.Fatal(err)
		}
		fmt.Fprintf(&raw, "%s %s\x00%s", e[0], e[1], id)
	}
	return c.raw("tree", raw.Bytes())
}

// packed is a bundle of a first commit with that tree, and of the objects ids.
func (c *client) packed(tree string, ids ...string) []byte {
	c.t.Helper()
	commit := c.raw("commit", []byte("tree "+tree+"\nauthor A <a@example.invalid> 1 +0000\ncommitter A <a@example.invalid> 1 +0000\n\nsettings\n"))
	prefix := filepath.Join(c.t.TempDir(), "p")
	pack, err := os.ReadFile(prefix + "-" + c.gitIn(strings.Join(append(ids, tree, commit), "\n")+"\n", "pack-objects", "-q", prefix) + ".pack")
	if err != nil {
		c.t.Fatal(err)
	}
	return append([]byte("# v2 git bundle\n"+commit+" refs/heads/main\n\n"), pack...)
}

// A small pack can say much: a name may stand for the same object as another,
// and a directory for one within itself. It is refused for what it is, and not
// read to its end.
func TestASmallPackThatSaysMuch(t *testing.T) {
	t.Parallel()
	const file, dir = "100644", "40000"
	many := func(mode, id string, n int) (out [][3]string) {
		for i := range n {
			out = append(out, [3]string{mode, fmt.Sprintf("n%05d", i), id})
		}
		return out
	}
	for name, c := range map[string]struct {
		make func(c *client) (tree string, ids []string)
		want string
	}{
		"directories in directories, forty of the same in each": {func(c *client) (string, []string) {
			ids := []string{c.raw("blob", []byte("x\n"))}
			tree := c.tree(many(file, ids[0], 40)...)
			for range maxDepth - 2 {
				ids = append(ids, tree)
				tree = c.tree(many(dir, tree, 40)...)
			}
			return tree, ids
		}, "[tree.too_many_files]"},
		"the same, and no file at the end": {func(c *client) (string, []string) {
			ids := []string{c.tree()}
			tree := ids[0]
			for range 3 { // without the limit this ends too, with another answer
				tree = c.tree(many(dir, tree, 40)...)
				ids = append(ids, tree)
			}
			return tree, ids
		}, "[tree.too_many_files]"},
		"one directory in another, thousands deep": {func(c *client) (string, []string) {
			ids := []string{c.raw("blob", []byte("x\n"))}
			tree := c.tree(many(file, ids[0], 1)...)
			for range 2500 {
				ids = append(ids, tree)
				tree = c.tree(many(dir, tree, 1)...)
			}
			return tree, ids
		}, "[manifest.missing path.depth]"},
		"a long name in a directory that is there often": {func(c *client) (string, []string) {
			ids := []string{c.raw("blob", []byte("x\n"))}
			ids = append(ids, c.tree([3]string{file, strings.Repeat("n", 4000), ids[0]}))
			return c.tree(many(dir, ids[1], 1000)...), ids
		}, "[tree.too_many_files]"},
		"as many files as there may be": {func(c *client) (string, []string) {
			ids := []string{c.raw("blob", []byte("x\n"))}
			return c.tree(many(file, ids[0], maxFiles+1)...), ids
		}, "[manifest.missing]"},
		"one file more": {func(c *client) (string, []string) {
			ids := []string{c.raw("blob", []byte("x\n"))}
			return c.tree(many(file, ids[0], maxFiles+2)...), ids
		}, "[tree.too_many_files]"},
		"a directory with a name that is too long": {func(c *client) (string, []string) {
			ids := []string{c.raw("blob", []byte("x\n"))}
			ids = append(ids, c.tree(many(file, ids[0], 3)...))
			return c.tree([3]string{dir, strings.Repeat("n", 4000), ids[1]}), ids
		}, "[manifest.missing path.length]"},
		"a file that is there often": {func(c *client) (string, []string) {
			ids := []string{c.raw("blob", bytes.Repeat([]byte("line\n"), maxFileBytes/5))}
			return c.tree(many(file, ids[0], maxFiles)...), ids
		}, "[tree.too_large]"},
		"a file that is too large, and there often": {func(c *client) (string, []string) {
			ids := []string{c.raw("blob", bytes.Repeat([]byte("line\n"), maxFileBytes/5+1))}
			return c.tree(many(file, ids[0], maxFiles)...), ids
		}, "[file.too_large]"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s, client := newStore(t), newClient(t)
			tree, ids := c.make(client)
			bundle := client.packed(tree, ids...)
			_, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(bundle))
			if got := rules(t, err); fmt.Sprint(got) != c.want {
				t.Errorf("a pack of %d bytes: rules %v, want %s", len(bundle), got, c.want)
			}
		})
	}
}

// The largest directories the rules for paths allow are read to their end:
// maxPathBytes in maxDepth names, for every file.
func TestTheLargestDirectoriesAreRead(t *testing.T) {
	t.Parallel()
	s, c := newStore(t), newClient(t)
	name := strings.Repeat("n", (maxPathBytes+1)/maxDepth-1)
	tree := c.tree([3]string{"100644", name + "n", c.raw("blob", []byte("x\n"))})
	for range maxDepth - 2 {
		tree = c.tree([3]string{"40000", name, tree})
	}
	var top [][3]string
	for i := range maxFiles + 1 {
		top = append(top, [3]string{"40000", fmt.Sprintf("%0*d", len(name), i), tree})
	}
	objects, err := s.objects(context.Background(), view{gitDir: filepath.Join(c.dir, ".git")})
	if err != nil {
		t.Fatal(err)
	}
	defer objects.end()
	var v violations
	files, err := objects.files(c.tree(top...), &v)
	if err != nil || v.err() != nil || len(files) != maxFiles+1 || len(files[0].path) != maxPathBytes {
		t.Errorf("%d files, %v, %+v", len(files), err, v.list)
	}
}

// A directory with a file mode that git tidies is in the repository, from an
// older git. An upload that leaves that directory as it is, is taken.
func TestADirectoryOfAnOlderGitStays(t *testing.T) {
	t.Parallel()
	s, c := newStore(t), newClient(t)
	files := map[string]string{"notes.md": "# Notes\n", "sub/odd.md": "x\n"}
	odd := oddRevision(c, files, "sub/odd.md")
	sub := c.git("rev-parse", odd+":sub")
	undo := olderGit(t, s)
	publish(t, s, c, "")
	undo()
	files["notes.md"] += "\nmore\n"
	c.revision(files)
	var entries [][2]string
	for _, line := range strings.Split(c.git("ls-tree", "main"), "\n") {
		meta, path, _ := strings.Cut(line, "\t")
		fields := strings.Fields(meta)
		if path == "sub" {
			fields[2] = sub
		}
		entries = append(entries, [2]string{strings.TrimPrefix(fields[0], "0") + " " + path, fields[2]})
	}
	commit := c.git("commit-tree", c.treeOf(entries...), "-p", odd, "-m", "settings")
	c.git("update-ref", "refs/heads/main", commit)
	if _, err := s.Receive(context.Background(), testKey, odd, bytes.NewReader(c.bundle(odd))); err != nil {
		t.Errorf("answered %v %+v", err, violationsOf(err))
	}
}
