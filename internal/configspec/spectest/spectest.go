// Package spectest makes configuration revisions for tests: commits with
// a manifest, the packs that carry them and the Control Plane's signature,
// made with the real git. It also makes what no Control Plane would sign,
// so that a Worker's own checks can be tested.
package spectest

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
	"github.com/heracles-jo/ai-engineering-os/internal/gitexec"
)

// Author writes commits into a repository of its own and signs revisions
// with a key of its own.
type Author struct {
	t   testing.TB
	git gitexec.Git
	dir string
	// filling guards made and owed: what the repository still lacks.
	filling sync.Mutex
	made    bool
	owed    [][]byte
	// Key signs revisions. KeyID names its public half.
	Key   ed25519.PrivateKey
	KeyID string
}

// Entry is one entry of a commit's tree, at any depth. Mode is as git
// writes it ("100644", "100755", "120000", "160000"); empty means a plain
// file.
type Entry struct {
	Path    string
	Mode    string
	Content string
}

// NewAuthor returns an Author with an empty repository and a fresh key. The
// repository is made when it is first used (run).
func NewAuthor(t testing.TB) *Author {
	t.Helper()
	git, err := gitexec.Find()
	if err != nil {
		t.Skip("git is not installed")
	}
	a := &Author{t: t, git: git, dir: filepath.Join(t.TempDir(), "author.git")}
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	a.Key, a.KeyID = key, configspec.KeyID(pub)
	return a
}

// Dir is the Author's repository.
func (a *Author) Dir() string {
	a.t.Helper()
	if err := a.fill(); err != nil {
		a.t.Fatal(err)
	}
	return a.dir
}

// Owe has the Author's repository hold what is in pack from its next use on.
// Until then no git is started for it: most of what a test publishes is made
// of revisions another test made before (Pack), and is asked of nobody again.
func (a *Author) Owe(pack []byte) {
	a.filling.Lock()
	defer a.filling.Unlock()
	a.owed = append(a.owed, pack)
}

// fill makes the repository, and puts into it what it is owed.
func (a *Author) fill() error {
	a.filling.Lock()
	defer a.filling.Unlock()
	ctx := context.Background()
	if !a.made {
		if _, err := a.git.Run(ctx, gitexec.View{}, nil, "init", "--bare", "--quiet", a.dir); err != nil {
			return err
		}
		a.made = true
	}
	for len(a.owed) > 0 {
		if _, err := a.git.Run(ctx, gitexec.View{GitDir: a.dir}, bytes.NewReader(a.owed[0]), "index-pack", "--stdin"); err != nil {
			return err
		}
		a.owed = a.owed[1:]
	}
	return nil
}

// run runs a git command in the Author's repository.
func (a *Author) run(stdin []byte, args ...string) ([]byte, error) {
	if err := a.fill(); err != nil {
		return nil, err
	}
	return a.git.Run(context.Background(), gitexec.View{GitDir: a.dir}, bytes.NewReader(stdin), args...)
}

// Public is the public half of the signing key.
func (a *Author) Public() ed25519.PublicKey { return a.Key.Public().(ed25519.PublicKey) }

// Git runs a git command in the Author's repository and returns what it
// printed.
func (a *Author) Git(stdin []byte, args ...string) string {
	a.t.Helper()
	out, err := a.run(stdin, args...)
	if err != nil {
		a.t.Fatalf("git %s: %v", strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(out))
}

// Commit makes a commit that holds files (path to content) and the
// manifest that describes them, as a client of the Control Plane does. It
// returns the commit and the hash of its manifest.
func (a *Author) Commit(parent string, files map[string]string) (commit string, manifestHash [32]byte) {
	a.t.Helper()
	contents := make(map[string][]byte, len(files))
	entries := make([]Entry, 0, len(files)+1)
	for path, content := range files {
		contents[path] = []byte(content)
		entries = append(entries, Entry{Path: path, Content: content})
	}
	raw, hash := configspec.BuildManifest(contents)
	entries = append(entries, Entry{Path: configspec.ManifestPath, Content: string(raw)})
	return a.CommitEntries(parent, entries), hash
}

// CommitEntries makes a commit of exactly the entries given: no manifest
// is added and nothing is checked.
func (a *Author) CommitEntries(parent string, entries []Entry) string {
	a.t.Helper()
	args := []string{"-c", "user.name=author", "-c", "user.email=author@example.invalid", "commit-tree", "-m", "revision"}
	if parent != "" {
		args = append(args, "-p", parent)
	}
	return a.Git(nil, append(args, a.tree(entries))...)
}

// tree writes the tree of entries and returns its id.
func (a *Author) tree(entries []Entry) string {
	a.t.Helper()
	var lines []string
	below := map[string][]Entry{}
	var names []string
	for _, e := range entries {
		name, rest, deeper := strings.Cut(e.Path, "/")
		if deeper {
			if _, seen := below[name]; !seen {
				names = append(names, name)
			}
			below[name] = append(below[name], Entry{Path: rest, Mode: e.Mode, Content: e.Content})
			continue
		}
		mode, kind := e.Mode, "blob"
		if mode == "" {
			mode = "100644"
		}
		var id string
		if mode == "160000" {
			// A submodule names a commit of another repository.
			kind, id = "commit", strings.Repeat("1", 40)
		} else {
			id = a.Git([]byte(e.Content), "hash-object", "-w", "--stdin")
		}
		lines = append(lines, mode+" "+kind+" "+id+"\t"+name)
	}
	sort.Strings(names)
	for _, name := range names {
		lines = append(lines, "040000 tree "+a.tree(below[name])+"\t"+name)
	}
	return a.Git([]byte(strings.Join(lines, "\n")+"\n"), "mktree", "--missing")
}

// Pack returns what the commit holds as a pack, the way the Control Plane
// makes it for a Worker: the commit, its trees and its files.
func (a *Author) Pack(commit string) []byte {
	a.t.Helper()
	objects, err := a.run(nil, "rev-list", "--objects", "--no-walk", commit)
	if err != nil {
		a.t.Fatal(err)
	}
	pack, err := a.run(objects, "pack-objects", "--stdout", "-q")
	if err != nil {
		a.t.Fatal(err)
	}
	return pack
}

// CommitWithoutAuthor returns a commit of the tree of commit that has no
// author line: an object git calls broken, though it can read the tree.
func (a *Author) CommitWithoutAuthor(commit string) string {
	a.t.Helper()
	tree := a.Git(nil, "rev-parse", commit+"^{tree}")
	return a.Git([]byte("tree "+tree+"\ncommitter author <author@example.invalid> 0 +0000\n\nrevision\n"),
		"hash-object", "-t", "commit", "-w", "--stdin", "--literally")
}

// PackWithout returns the pack of commit with the file at path left out,
// as a pack made for a client that is taken to have it already.
func (a *Author) PackWithout(commit, path string) []byte {
	a.t.Helper()
	objects, err := a.run(nil, "rev-list", "--objects", "--no-walk", commit)
	if err != nil {
		a.t.Fatal(err)
	}
	var kept []byte
	left := false
	for _, line := range bytes.SplitAfter(objects, []byte("\n")) {
		if _, name, _ := bytes.Cut(bytes.TrimSuffix(line, []byte("\n")), []byte(" ")); string(name) == path {
			left = true
			continue
		}
		kept = append(kept, line...)
	}
	if !left {
		a.t.Fatalf("the commit has no %s to leave out", path)
	}
	pack, err := a.run(kept, "pack-objects", "--stdout", "-q")
	if err != nil {
		a.t.Fatal(err)
	}
	return pack
}

// PackWithTag returns the pack of commit with an annotated tag of it
// added: an object no revision has.
func (a *Author) PackWithTag(commit string) []byte {
	a.t.Helper()
	tag := a.Git([]byte("object "+commit+"\ntype commit\ntag v1\ntagger author <author@example.invalid> 0 +0000\n\ntagged\n"), "hash-object", "-t", "tag", "-w", "--stdin")
	objects, err := a.run(nil, "rev-list", "--objects", "--no-walk", commit)
	if err != nil {
		a.t.Fatal(err)
	}
	pack, err := a.run(append(objects, []byte(tag+"\n")...), "pack-objects", "--stdout", "-q")
	if err != nil {
		a.t.Fatal(err)
	}
	return pack
}

// Sign signs r as the Control Plane does.
func (a *Author) Sign(r configspec.Record) []byte { return ed25519.Sign(a.Key, r.Bytes()) }

// ID returns a UUID in the form the API prints, made from n: tests name
// their tenants, scopes and revisions by small numbers.
func ID(kind byte, n int) string {
	raw := make([]byte, 16)
	raw[0], raw[6], raw[8] = kind, 0x70, 0x80
	raw[14], raw[15] = byte(n>>8), byte(n)
	h := hex.EncodeToString(raw)
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}
