package configrepo

import (
	"bufio"
	"bytes"
	"compress/zlib"
	"context"
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/gitexec"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
)

// What these tests are for was found by reading the store as an attacker
// would: each is a bundle a real git client does not make.

// deflaters are used again: a new one costs more than most objects do.
var deflaters = sync.Pool{New: func() any { return zlib.NewWriter(nil) }}

// packObject is one object as it lies in a pack.
func packObject(kind int, size int, prefix []byte, data []byte) []byte {
	var out bytes.Buffer
	b := byte(kind<<4) | byte(size&0x0f)
	size >>= 4
	for size > 0 {
		out.WriteByte(b | 0x80)
		b = byte(size & 0x7f)
		size >>= 7
	}
	out.WriteByte(b)
	out.Write(prefix)
	z := deflaters.Get().(*zlib.Writer)
	z.Reset(&out)
	_, _ = z.Write(data)
	_ = z.Close()
	deflaters.Put(z)
	return out.Bytes()
}

func plainObject(kind int, data []byte) []byte { return packObject(kind, len(data), nil, data) }

func varint(n int) []byte {
	var out []byte
	for n >= 0x80 {
		out = append(out, byte(n&0x7f)|0x80)
		n >>= 7
	}
	return append(out, byte(n))
}

// growingDelta is a delta against the object base that makes an object of
// times copies of a megabyte of it: two bytes of instruction each.
func growingDelta(base string, baseSize, times int) []byte {
	id, _ := hex.DecodeString(base)
	delta := append(varint(baseSize), varint(times<<20)...)
	for range times {
		delta = append(delta, 0xC0, 0x10) // copy 0x100000 bytes from offset 0
	}
	return packObject(packRefDelta, len(delta), id, delta)
}

// smallDelta is a delta against the object base that makes its first n
// bytes. git must have the whole base to apply it.
func smallDelta(base string, baseSize, n int) []byte {
	id, _ := hex.DecodeString(base)
	delta := append(varint(baseSize), varint(n)...)
	delta = append(delta, 0x90, byte(n)) // copy n bytes from offset 0
	return packObject(packRefDelta, len(delta), id, delta)
}

func objectID(kind string, data []byte) string {
	h := sha1.New()
	_, _ = io.WriteString(h, kind+" "+itoa(len(data))+"\x00")
	_, _ = h.Write(data)
	return hex.EncodeToString(h.Sum(nil))
}

func itoa(n int) string { return strconv.Itoa(n) }

// packOf builds a pack of the given objects.
func packOf(count int, objects ...[]byte) []byte {
	var out bytes.Buffer
	out.WriteString("PACK")
	_ = binary.Write(&out, binary.BigEndian, uint32(2))
	_ = binary.Write(&out, binary.BigEndian, uint32(count))
	for _, o := range objects {
		out.Write(o)
	}
	sum := sha1.Sum(out.Bytes())
	out.Write(sum[:])
	return out.Bytes()
}

// withObjects returns the bundle with more objects in its pack.
func withObjects(t *testing.T, bundle []byte, objects ...[]byte) []byte {
	t.Helper()
	at := bytes.Index(bundle, []byte("\n\nPACK"))
	if at < 0 {
		t.Fatal("no pack in the bundle")
	}
	header, pack := bundle[:at+2], bundle[at+2:]
	count := int(binary.BigEndian.Uint32(pack[8:12]))
	body := pack[12 : len(pack)-20]
	return append(append([]byte{}, header...), packOf(count+len(objects), append([][]byte{body}, objects...)...)...)
}

func inspect(pack []byte) string { return inspectPack(bufio.NewReader(bytes.NewReader(pack))) }

func TestInspectPack(t *testing.T) {
	megabyte := make([]byte, 1<<20)
	blob := plainObject(packBlob, []byte("hello\n"))
	base := objectID("blob", megabyte)
	tag := plainObject(packTag, []byte("object "+base+"\ntype blob\ntag v1\ntagger A <a@example.invalid> 0 +0000\n\nx\n"))

	// A stream that holds more, or less, than the object says it is.
	longer := packObject(packBlob, 3, nil, []byte("hello\n"))
	shorter := packObject(packBlob, 30, nil, []byte("hello\n"))
	aLittleShorter := packObject(packBlob, 30, nil, []byte("twenty-five bytes of text"))
	notADelta := packObject(packRefDelta, 1, make([]byte, 20), []byte{0x85})

	many := make([][]byte, 0, 20)
	for range 20 {
		many = append(many, plainObject(packBlob, make([]byte, maxObjectBytes)))
	}
	sum := func(p []byte) []byte { s := sha1.Sum(p); return append(p, s[:]...) }

	for name, tt := range map[string]struct {
		pack []byte
		want string
	}{
		"a pack of one file":                      {packOf(1, blob), ""},
		"an empty pack":                           {packOf(0), ""},
		"an empty file":                           {packOf(1, plainObject(packBlob, nil)), ""},
		"a delta that makes a megabyte":           {packOf(2, plainObject(packBlob, megabyte), growingDelta(base, 1<<20, 1)), ""},
		"an object at the limit":                  {packOf(1, plainObject(packBlob, make([]byte, maxObjectBytes))), ""},
		"an object over the limit":                {packOf(1, plainObject(packBlob, make([]byte, maxObjectBytes+1))), "bundle.object_too_large"},
		"a delta that makes a gigabyte":           {packOf(2, plainObject(packBlob, megabyte), growingDelta(base, 1<<20, 1024)), "bundle.object_too_large"},
		"a delta against a gigabyte":              {packOf(1, growingDelta(base, 1<<30, 1)), "bundle.object_too_large"},
		"objects that come to too much":           {packOf(len(many), many...), "bundle.unpacked_too_large"},
		"deltas that come to too much":            {packOf(21, append([][]byte{plainObject(packBlob, megabyte)}, repeat(growingDelta(base, 1<<20, 4), 20)...)...), "bundle.unpacked_too_large"},
		"deltas against much of the repository":   {packOf(80, repeat(smallDelta(base, 1<<20, 1), 80)...), "bundle.unpacked_too_large"},
		"more objects than a revision has":        {sum(append([]byte("PACK\x00\x00\x00\x02"), 0x00, 0x01, 0x00, 0x00)), "bundle.unpacked_too_large"},
		"a tag":                                   {packOf(2, blob, tag), "bundle.invalid"},
		"a type git does not have":                {packOf(1, plainObject(5, []byte("x"))), "bundle.invalid"},
		"an object longer than it says":           {packOf(1, longer), "bundle.invalid"},
		"an object shorter than it says":          {packOf(1, shorter), "bundle.invalid"},
		"an object a little shorter than it says": {packOf(1, aLittleShorter), "bundle.invalid"},
		"a delta without its sizes":               {packOf(1, notADelta), "bundle.invalid"},
		"fewer objects than it says":              {packOf(2, blob), "bundle.invalid"},
		"more objects than it says":               {packOf(1, blob, blob), "bundle.invalid"},
		"something after the pack":                {append(packOf(1, blob), "more"...), "bundle.invalid"},
		"a pack cut short":                        {packOf(1, blob)[:20], "bundle.invalid"},
		"another version":                         {append([]byte("PACK\x00\x00\x00\x03"), packOf(1, blob)[8:]...), "bundle.invalid"},
		"not a pack":                              {[]byte("PICK\x00\x00\x00\x02\x00\x00\x00\x00"), "bundle.invalid"},
		"nothing":                                 {nil, "bundle.invalid"},
	} {
		if got := inspect(tt.pack); got != tt.want {
			t.Errorf("%s: %q, want %q", name, got, tt.want)
		}
	}
}

func repeat(object []byte, n int) [][]byte {
	out := make([][]byte, n)
	for i := range out {
		out[i] = object
	}
	return out
}

// The packs git itself makes pass, thin ones too.
func TestInspectPackReadsWhatGitWrites(t *testing.T) {
	c := newClient(t)
	first := c.revision(map[string]string{"a.md": strings.Repeat("a line of text\n", 2000), "b/c.json": "{}\n"})
	c.revision(map[string]string{"a.md": strings.Repeat("a line of text\n", 2000) + "one more\n", "b/c.json": "{}\n"})
	for name, bundle := range map[string][]byte{"whole": c.bundle(""), "thin": c.bundle(first)} {
		at := bytes.Index(bundle, []byte("\n\nPACK"))
		if got := inspect(bundle[at+2:]); got != "" {
			t.Errorf("%s: %q", name, got)
		}
	}
}

// A pack of a kilobyte must not make git build an object of a gigabyte.
// The bundle is a sound one with such objects added, so a store that hands
// it to git unseen accepts it: the commit does not even reach them.
func TestReceiveRefusesAPackThatUnpacksToTooMuch(t *testing.T) {
	t.Parallel()
	megabyte := make([]byte, 1<<20)
	base := objectID("blob", megabyte)
	for name, tt := range map[string]struct {
		extra [][]byte
		want  string
	}{
		"one large object":       {[][]byte{plainObject(packBlob, megabyte), growingDelta(base, 1<<20, 8)}, "bundle.object_too_large"},
		"many, large together":   {append([][]byte{plainObject(packBlob, megabyte)}, repeat(growingDelta(base, 1<<20, 4), 20)...), "bundle.unpacked_too_large"},
		"bytes after the pack":   {nil, "bundle.invalid"},
		"an annotated tag in it": {[][]byte{plainObject(packTag, []byte("object "+base+"\ntype blob\ntag v1\ntagger A <a@example.invalid> 0 +0000\n\nx\n"))}, "bundle.invalid"},
	} {
		t.Run(name, func(t *testing.T) {
			s, c := newStore(t), newClient(t)
			c.revision(basic)
			bundle := withObjects(t, c.bundle(""), tt.extra...)
			if tt.extra == nil {
				bundle = append(c.bundle(""), "trailing"...)
			}
			if len(bundle) > 64<<10 {
				t.Fatalf("the bundle is %d bytes: not the small one this test is about", len(bundle))
			}
			_, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(bundle))
			if got := rules(t, err); len(got) != 1 || got[0] != tt.want {
				t.Fatalf("rules %v, want %s", got, tt.want)
			}
			if left, _ := os.ReadDir(s.stagingDir(testKey)); len(left) != 0 {
				t.Fatalf("%d entries left in staging", len(left))
			}
		})
	}
	// The same objects, small: the store has no quarrel with the form.
	s, c := newStore(t), newClient(t)
	c.revision(basic)
	bundle := withObjects(t, c.bundle(""), plainObject(packBlob, megabyte), growingDelta(base, 1<<20, 2))
	if _, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(bundle)); err != nil {
		t.Fatalf("a pack with a small delta beside the commit: %v", err)
	}
}

// A tag as the tip: git reads it as the commit it names wherever a commit
// is asked for, so the commit would be checked and the tag kept unseen.
func TestReceiveRefusesATagAsTheTip(t *testing.T) {
	s, c := newStore(t), newClient(t)
	commit := c.revision(basic)
	c.git("tag", "-a", "-m", "dir = \"/Users/alice/work\"\ntoken = \""+fakeMarker+"0123456789\"", "v1")
	tag := c.git("rev-parse", "refs/tags/v1")
	path := filepath.Join(t.TempDir(), "tag.bundle")
	c.git("bundle", "create", "--quiet", path, "refs/tags/v1")
	bundle, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(bundle[bytes.IndexByte(bundle, '\n')+1:], []byte(tag+" ")) || tag == commit {
		t.Fatal("the bundle's tip is not the tag: the test proves nothing")
	}
	_, err = s.Receive(context.Background(), testKey, "", bytes.NewReader(bundle))
	if got := rules(t, err); len(got) != 1 || got[0] != "bundle.invalid" {
		t.Fatalf("rules %v", got)
	}
	if _, err := s.Staged(testKey, tag); !errors.Is(err, ErrUnknownCommit) {
		t.Fatalf("the tag waits to be published: %v", err)
	}
}

// isCommit is asked about the object itself. A tag that leads to a commit
// is not one, and neither is a tree. It is asked by a whole object id:
// what git would read as a name of the commit, or as an id cut short, is
// not asked at all.
func TestIsCommit(t *testing.T) {
	s, c := newStore(t), newClient(t)
	commit := c.revision(basic)
	c.git("tag", "-a", "-m", "x", "v1")
	in := view{gitDir: filepath.Join(c.dir, ".git")}
	for name, tt := range map[string]struct {
		id   string
		want bool
	}{
		"a commit":                    {commit, true},
		"a tag of a commit":           {c.git("rev-parse", "refs/tags/v1"), false},
		"a tree":                      {c.git("rev-parse", commit+"^{tree}"), false},
		"a file":                      {c.git("rev-parse", commit+":shared/notes.md"), false},
		"nothing by that id":          {strings.Repeat("0", 39) + "1", false},
		"a name of the commit":        {"HEAD", false},
		"the commit's id cut short":   {commit[:12], false},
		"the commit by its tag":       {"v1^{commit}", false},
		"the commit's id in capitals": {strings.ToUpper(commit), false},
	} {
		if got, err := s.isCommit(context.Background(), in, tt.id); err != nil || got != tt.want {
			t.Errorf("%s: %v, %v; want %v", name, got, err, tt.want)
		}
	}
	if kind := c.git("cat-file", "-t", "HEAD"); kind != "commit" || c.git("cat-file", "-t", commit[:12]) != "commit" {
		t.Fatalf("git does not read HEAD and the short id as the commit (%s): the test proves nothing", kind)
	}
}

// A commit that waits in quarantine is asked for in the quarantine's packs
// too, and the same holds of them: a pack there that cannot be opened is
// not a commit that is not there (the third review's P-4).
func TestIsCommitInAQuarantineThatCannotBeRead(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads what the mode forbids")
	}
	ctx := context.Background()
	s, c := newStore(t), newClient(t)
	commit := c.revision(basic)
	if err := s.ensureRepo(ctx, testKey); err != nil {
		t.Fatal(err)
	}
	pack, err := s.git.run(ctx, view{gitDir: filepath.Join(c.dir, ".git")}, strings.NewReader(commit+"\n"), "pack-objects", "--revs", "--stdout", "-q")
	if err != nil {
		t.Fatal(err)
	}
	q := view{gitDir: s.repoDir(testKey), quarantine: filepath.Join(t.TempDir(), "objects")}
	if err := os.Mkdir(q.quarantine, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := s.git.run(ctx, q, bytes.NewReader(pack), "index-pack", "--stdin"); err != nil {
		t.Fatal(err)
	}
	if ok, err := s.isCommit(ctx, q, commit); err != nil || !ok {
		t.Fatalf("the commit in the quarantine: %v, %v", ok, err)
	}
	if ok, err := s.isCommit(ctx, view{gitDir: q.gitDir}, commit); err != nil || ok {
		t.Fatalf("the commit in the repository, where it is not: %v, %v", ok, err)
	}
	packs, err := filepath.Glob(filepath.Join(q.quarantine, "pack", "*.pack"))
	if err != nil || len(packs) != 1 {
		t.Fatalf("the quarantine's packs: %v, %v", packs, err)
	}
	if err := os.Chmod(packs[0], 0); err != nil {
		t.Fatal(err)
	}
	if ok, err := s.isCommit(ctx, q, commit); ok || telemetry.Class(err) != telemetry.CodeStoreUnreadable {
		t.Errorf("the quarantine's pack may not be opened: %v, %v (the log would say %q, want %q)", ok, err, telemetry.Class(err), telemetry.CodeStoreUnreadable)
	}
	if err := os.Chmod(packs[0], 0o400); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(strings.TrimSuffix(packs[0], ".pack")+".idx", packs[0]+".aside"); err != nil {
		t.Fatal(err)
	}
	if ok, err := s.isCommit(ctx, q, commit); ok || telemetry.Class(err) != telemetry.CodeStoreUnreadable {
		t.Errorf("the quarantine's pack has no index: %v, %v (the log would say %q, want %q)", ok, err, telemetry.Class(err), telemetry.CodeStoreUnreadable)
	}
}

// treeOf writes a tree object from raw entries ("<mode> <name>" and the id
// of what it points at) and returns its id. git's own commands would not
// write these.
func (c *client) treeOf(entries ...[2]string) string {
	c.t.Helper()
	var raw bytes.Buffer
	for _, e := range entries {
		id, err := hex.DecodeString(e[1])
		if err != nil {
			c.t.Fatal(err)
		}
		raw.WriteString(e[0] + "\x00")
		raw.Write(id)
	}
	return c.gitIn(raw.String(), "hash-object", "-t", "tree", "-w", "--stdin", "--literally")
}

// commitOf makes a commit of the tree the main branch points at.
func (c *client) commitOf(tree string) string {
	c.t.Helper()
	commit := c.git("commit-tree", tree, "-m", "settings")
	c.git("update-ref", "refs/heads/main", commit)
	return commit
}

const emptyTree = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"

// A directory with nothing in it has a name no file's path shows. Every
// rule about names would miss it.
func TestReceiveRefusesAnEmptyDirectory(t *testing.T) {
	t.Parallel()
	for name, dir := range map[string]string{
		"an ordinary name":      "empty",
		"a hidden name":         ".ssh",
		"a session directory":   "sessions",
		"a token as the name":   fakeMarker + "0123456789",
		"a path of one machine": "C:\\Users\\alice",
		"a name with a newline": "a\nb",
	} {
		t.Run(name, func(t *testing.T) {
			s, c := newStore(t), newClient(t)
			c.revision(basic)
			c.git("hash-object", "-t", "tree", "-w", "--stdin")
			top := strings.Split(c.git("ls-tree", "main"), "\n")
			var entries [][2]string
			for _, line := range top {
				meta, path, _ := strings.Cut(line, "\t")
				fields := strings.Fields(meta)
				mode := strings.TrimPrefix(fields[0], "0")
				entries = append(entries, [2]string{mode + " " + path, fields[2]})
			}
			entries = append(entries, [2]string{"40000 " + dir, emptyTree})
			// git sorts a tree by name, a directory as if it ended in "/".
			sortTree(entries)
			c.commitOf(c.treeOf(entries...))
			_, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle("")))
			got := rules(t, err)
			if len(got) != 1 || got[0] != "tree.empty" {
				t.Fatalf("rules %v, want tree.empty", got)
			}
		})
	}
	// One inside another: neither leads to a file.
	s, c := newStore(t), newClient(t)
	c.revision(basic)
	c.git("hash-object", "-t", "tree", "-w", "--stdin")
	outer := c.treeOf([2]string{"40000 inner", emptyTree})
	top := c.treeOf([2]string{"40000 outer", outer})
	c.commitOf(top)
	_, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle("")))
	if got := rules(t, err); !contains(got, "tree.empty") {
		t.Fatalf("rules %v", got)
	}
}

func sortTree(entries [][2]string) {
	key := func(e [2]string) string {
		mode, name, _ := strings.Cut(e[0], " ")
		if mode == "40000" {
			return name + "/"
		}
		return name
	}
	for i := 1; i < len(entries); i++ {
		for j := i; j > 0 && key(entries[j]) < key(entries[j-1]); j-- {
			entries[j], entries[j-1] = entries[j-1], entries[j]
		}
	}
}

func contains(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}

// git prints 100664 and its like as 100644. The mode that is stored is the
// one that counts.
func TestReceiveRefusesAFileModeGitWouldTidy(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"100664", "100600", "100640", "100666", "100000", "0100644"} {
		t.Run(mode, func(t *testing.T) {
			s, c := newStore(t), newClient(t)
			c.revision(basic)
			var entries [][2]string
			for _, line := range strings.Split(c.git("ls-tree", "main"), "\n") {
				meta, path, _ := strings.Cut(line, "\t")
				fields := strings.Fields(meta)
				entries = append(entries, [2]string{strings.TrimPrefix(fields[0], "0") + " " + path, fields[2]})
			}
			blob := c.gitIn("x\n", "hash-object", "-w", "--stdin")
			entries = append(entries, [2]string{mode + " odd.md", blob})
			sortTree(entries)
			c.commitOf(c.treeOf(entries...))
			_, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle("")))
			if got := rules(t, err); len(got) != 1 || got[0] != "bundle.invalid" {
				t.Fatalf("rules %v", got)
			}
		})
	}
}

// The test above holds only where git sees the mode that is stored.
// Releases of git up to 2.37.2 do not (measured), and with one of those
// the store would accept such a tree. The store does not open with a git
// older than MinGitVersion (ADR-028), which also keeps out 2.37.3 to
// 2.37.7 and the candidates of 2.38.0, though they have the check. The
// stand-in for git says a version and does nothing else; gitleaks is the
// real one, so that git is all that keeps the store from opening.
func TestOpenRefusesAGitThatIsTooOld(t *testing.T) {
	leaks, err := exec.LookPath("gitleaks")
	if err != nil {
		t.Fatal(err)
	}
	openWith := func(t *testing.T, script string) (*Store, string, error) {
		bin, root := t.TempDir(), t.TempDir()
		if err := os.WriteFile(filepath.Join(bin, "git"), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", bin+string(os.PathListSeparator)+filepath.Dir(leaks))
		store, err := Open(context.Background(), root)
		return store, root, err
	}
	const marker = "SYNTHETIC-MARKER-51c9"
	for name, tt := range map[string]struct{ script, want string }{
		"measured to accept the mode":   {"echo 'git version 2.34.1'", "is git 2.34.1"},
		"the newest measured to accept": {"echo 'git version 2.37.2'", "is git 2.37.2"},
		"with the check, and older":     {"echo 'git version 2.37.7'", "is git 2.37.7"},
		"a candidate of the oldest":     {"echo 'git version 2.38.0.rc0'", "is git 2.38.0 (release candidate)"},
		"a candidate in capitals":       {"echo 'git version 2.38.0.RC1'", "is git 2.38.0 (release candidate)"},
		"a version that is not read":    {"echo 'git version 2.47.GIT'", "said no version that can be read"},
		"a tail with an empty part":     {"echo 'git version 2.38.0..'", "said no version that can be read"},
		"a git that says nothing":       {"exit 0", "said no version that can be read"},
		"a git that fails":              {"echo 'git version 2.47.3'; exit 1", "failed when asked for its version"},
		"a version on the second line":  {"echo 'hint: x'; echo 'git version 2.47.3'", "said no version that can be read"},
		"a git that writes and fails":   {"echo '" + marker + "' >&2; echo '" + marker + "'; exit 1", "failed when asked for its version"},
		"a git that writes no version":  {"echo '" + marker + "' >&2; echo '" + marker + "'", "said no version that can be read"},
		"an old git that writes beside": {"echo 'git version 2.34.1 (" + marker + ")'; echo '" + marker + "' >&2", "is git 2.34.1"},
	} {
		t.Run(name, func(t *testing.T) {
			_, root, err := openWith(t, tt.script)
			if !errors.Is(err, gitexec.ErrVersion) {
				t.Fatalf("got %v, want a refusal of the git", err)
			}
			for _, part := range []string{"git 2.38.0 or newer is required", tt.want, "file mode"} {
				if !strings.Contains(err.Error(), part) {
					t.Errorf("the refusal %q lacks %q", err, part)
				}
			}
			// Nothing the executable wrote is repeated.
			if strings.Contains(err.Error(), marker) {
				t.Errorf("the refusal repeats what git wrote: %q", err)
			}
			// Refused before anything is made under the directory.
			if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
				t.Fatalf("the directory holds %v (%v)", entries, err)
			}
			if err := CheckGit(context.Background()); !errors.Is(err, gitexec.ErrVersion) || strings.Contains(err.Error(), marker) {
				t.Fatalf("CheckGit: %v", err)
			}
		})
	}
	for name, said := range map[string]string{
		"the oldest":  "git version 2.38.0",
		"newer":       "git version 2.47.3",
		"of Apple":    "git version 2.39.5 (Apple Git-154)",
		"for Windows": "git version 2.45.1.windows.1",
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, err := openWith(t, "echo '"+said+"'"); err != nil {
				t.Fatalf("refused: %v", err)
			}
			if err := CheckGit(context.Background()); err != nil {
				t.Fatalf("CheckGit: %v", err)
			}
		})
	}
	// A git that does not answer is given gitVersionTimeout and no
	// longer, whatever a command of the store may take.
	t.Run("a git that does not answer", func(t *testing.T) {
		// What git is given to say its version: ten seconds (ADR-028,
		// decision 2), which is less than a command of the store gets.
		if gitVersionTimeout != 10*time.Second || gitVersionTimeout >= gitTimeout {
			t.Fatalf("git is given %v to say its version, and %v for a command", gitVersionTimeout, gitTimeout)
		}
		given := gitVersionTimeout
		gitVersionTimeout = 300 * time.Millisecond
		t.Cleanup(func() { gitVersionTimeout = given })
		start := time.Now()
		_, root, err := openWith(t, "exec sleep 120")
		if !errors.Is(err, gitexec.ErrVersion) || !strings.Contains(err.Error(), "did not say its version in time") {
			t.Fatalf("got %v", err)
		}
		if took := time.Since(start); took > gitTimeout/2 {
			t.Fatalf("waited %v for a git that was given %v", took, gitVersionTimeout)
		}
		if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
			t.Fatalf("the directory holds %v (%v)", entries, err)
		}
	})
	t.Run("no git", func(t *testing.T) {
		t.Setenv("PATH", filepath.Dir(leaks))
		if _, lookErr := exec.LookPath("git"); lookErr == nil {
			t.Skip("git is beside gitleaks here")
		}
		_, err := Open(context.Background(), t.TempDir())
		if !errors.Is(err, gitexec.ErrNotInstalled) || errors.Is(err, gitexec.ErrVersion) {
			t.Fatalf("got %v", err)
		}
		if err := CheckGit(context.Background()); !errors.Is(err, gitexec.ErrNotInstalled) {
			t.Fatalf("CheckGit: %v", err)
		}
	})
}

// snapshot is every file and directory under root: its kind, its mode,
// when it was last written, and for a file what it holds.
func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		line := info.Mode().String() + " " + info.ModTime().UTC().Format(time.RFC3339Nano)
		if info.Mode().IsRegular() {
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			line += " " + hexSHA256(raw)
		}
		out[rel] = line
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// A store that holds revisions is refused like an empty one, and is left
// exactly as it was: no file of it is written, replaced or removed.
func TestARefusedOpenLeavesTheStoreAsItWas(t *testing.T) {
	leaks, err := exec.LookPath("gitleaks")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	s, err := Open(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	c := newClient(t)
	c.revision(basic)
	first := publish(t, s, c, "")
	c.revision(map[string]string{"shared/AGENTS.md": "# Rules\n\nSecond.\n"})
	// One revision published and one that waits.
	if _, err := s.Receive(context.Background(), testKey, first.Commit, bytes.NewReader(c.bundle(first.Commit))); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, root)
	if len(before) < 20 {
		t.Fatalf("the store holds only %d entries", len(before))
	}
	for name, script := range map[string]string{
		"too old":        "echo 'git version 2.34.1'",
		"no version":     "echo 'git version unknown'",
		"fails":          "exit 1",
		"with the check": "echo 'git version 2.37.3'",
	} {
		t.Run(name, func(t *testing.T) {
			bin := t.TempDir()
			if err := os.WriteFile(filepath.Join(bin, "git"), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", bin+string(os.PathListSeparator)+filepath.Dir(leaks))
			if _, err := Open(context.Background(), root); !errors.Is(err, gitexec.ErrVersion) {
				t.Fatalf("got %v, want a refusal of the git", err)
			}
			after := snapshot(t, root)
			for path, was := range before {
				if is, kept := after[path]; !kept {
					t.Errorf("%s is gone", path)
				} else if is != was {
					t.Errorf("%s was %s and is %s", path, was, is)
				}
			}
			for path := range after {
				if _, was := before[path]; !was {
					t.Errorf("%s was made", path)
				}
			}
		})
	}
}

// The git a store runs is the one that was checked when it opened: its
// path is kept, and PATH is not looked at again. The git that is first in
// PATH afterwards writes down every time it is run.
func TestTheStoreRunsTheGitItChecked(t *testing.T) {
	s, c := newRealStore(t), newClient(t)
	c.revision(basic)
	first := c.bundle("")
	checked := s.git.exec.Path
	bin := t.TempDir()
	record := filepath.Join(bin, "ran")
	other := "#!/bin/sh\necho \"$0 $*\" >> '" + record + "'\necho 'git version 2.34.1'\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(other), 0o755); err != nil {
		t.Fatal(err)
	}
	// The recorder records: a look in PATH finds it and runs it.
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if err := CheckGit(context.Background()); !errors.Is(err, gitexec.ErrVersion) {
		t.Fatalf("the other git was not found first: %v", err)
	}
	ran, err := os.ReadFile(record)
	if err != nil || !strings.Contains(string(ran), " version") {
		t.Fatalf("the other git did not record that it ran: %q, %v", ran, err)
	}
	if err := os.Remove(record); err != nil {
		t.Fatal(err)
	}
	// The store goes on with the git it checked: a revision is
	// received, published and read.
	staged, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(first))
	if err != nil {
		t.Fatalf("Receive: %v", err)
	}
	if err := s.Promote(context.Background(), testKey, staged); err != nil {
		t.Fatalf("Promote: %v", err)
	}
	if err := s.SetHead(context.Background(), testKey, staged.Commit); err != nil {
		t.Fatalf("SetHead: %v", err)
	}
	if !inRepo(t, s, staged.Commit) {
		t.Fatal("the revision is not in the repository")
	}
	if s.git.exec.Path != checked || !filepath.IsAbs(checked) {
		t.Fatalf("the store's git was %s and is %s", checked, s.git.exec.Path)
	}
	if ran, err := os.ReadFile(record); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the git that is first in PATH now was run: %q (%v)", ran, err)
	}
}

// What waits is the revision: not what else the bundle held, and not what
// git copied from the repository to complete a thin pack.
func TestWhatWaitsIsNoLargerThanTheRevision(t *testing.T) {
	t.Parallel()
	s, c := newStore(t), newClient(t)
	big := strings.Repeat("0123456789abcdef0123456789abcde\n", 28_000) // 896 KiB
	for i := range 8 {
		// Each revision replaces the large file, so the repository comes
		// to hold eight of them.
		c.write(map[string]string{"big.md": strings.Replace(big, "0123", itoa(1000+i), 4000), "n.md": itoa(i) + "\n"})
		c.commit("settings")
		if i == 0 {
			publish(t, s, c, "")
		} else {
			publish(t, s, c, c.git("rev-parse", "HEAD~1"))
		}
	}
	head := c.git("rev-parse", "HEAD")
	var bases [][]byte
	for i := range 8 {
		id := c.git("rev-parse", "HEAD~"+itoa(i)+":big.md")
		size, err := strconv.Atoi(c.git("cat-file", "-s", id))
		if err != nil {
			t.Fatal(err)
		}
		bases = append(bases, smallDelta(id, size, i+1))
	}
	c.write(map[string]string{"big.md": strings.Replace(big, "0123", "1007", 4000), "n.md": "last\n"})
	commit := c.commit("settings")
	bundle := withObjects(t, c.bundle(head), bases...)
	if len(bundle) > 16<<10 {
		t.Fatalf("the bundle is %d bytes: not the small one this test is about", len(bundle))
	}
	if _, err := s.Receive(context.Background(), testKey, head, bytes.NewReader(bundle)); err != nil {
		t.Fatal(err)
	}
	var kept int64
	_ = filepath.Walk(filepath.Join(s.stagingDir(testKey), commit), func(_ string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			kept += info.Size()
		}
		return nil
	})
	if kept > 64<<10 {
		t.Fatalf("%d bytes wait for a revision that changed one line", kept)
	}
	if err := s.Promote(context.Background(), testKey, mustStaged(t, s, commit)); err != nil {
		t.Fatal(err)
	}
}

func mustStaged(t *testing.T, s *Store, commit string) Staged {
	t.Helper()
	st, err := s.Staged(testKey, commit)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

// writtenAt gives the record of a waiting commit the date of the store's
// clock. A test that sets that clock has two: the file system uses the
// machine's, and what waits goes by the latest date it has.
func writtenAt(t *testing.T, s *Store, commit string) {
	t.Helper()
	record := filepath.Join(s.stagingDir(testKey), commit, stagedFile)
	if err := os.Chtimes(record, s.now(), s.now()); err != nil {
		t.Fatal(err)
	}
}

// Only so many commits of a scope wait at once, and a scope nobody uploads
// to again is still cleared.
func TestStagingIsBounded(t *testing.T) {
	t.Parallel()
	s := newStore(t)
	at := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	// The store counts the time to the next sweep from when it was opened,
	// and newStore opened it by the machine's clock. This test runs by its
	// own: without this, it failed from the moment the machine's clock came
	// within sweepEvery of the "two days on" below (2026-12-22 08:50 UTC).
	s.mu.Lock()
	s.lastSweep = at
	defer s.sweeping.Wait()
	s.mu.Unlock()
	ctx := context.Background()
	var commits []string
	for i := range maxStaged + 3 {
		still(s).now = fixedClock(at.Add(time.Duration(i) * time.Second))
		c := newClient(t)
		c.write(basic)
		commit := c.commit("settings " + itoa(i))
		if _, err := s.Receive(ctx, testKey, "", bytes.NewReader(c.bundle(""))); err != nil {
			t.Fatal(err)
		}
		commits = append(commits, commit)
		writtenAt(t, s, commit)
	}
	for i, commit := range commits {
		_, err := s.Staged(testKey, commit)
		if waits, should := err == nil, i >= 3; waits != should {
			t.Errorf("commit %d of %d waits: %v, want %v", i, len(commits), waits, should)
		}
	}
	if left, _ := os.ReadDir(s.stagingDir(testKey)); len(left) != maxStaged {
		t.Fatalf("%d entries in staging, want %d", len(left), maxStaged)
	}

	// Two days on, an upload to another scope. What waited here is past
	// its time and is removed, though nobody came back to this scope.
	still(s).now = fixedClock(at.Add(48 * time.Hour))
	other := RepoKey{TenantID: testKey.TenantID, ScopeID: testKey.TenantID}
	c := newClient(t)
	c.revision(basic)
	if _, err := s.Receive(ctx, other, "", bytes.NewReader(c.bundle(""))); err != nil {
		t.Fatal(err)
	}
	if left, _ := os.ReadDir(s.stagingDir(testKey)); len(left) != 0 {
		t.Fatalf("%d entries of the first scope are still there after two days", len(left))
	}
}

// slowly hands out its bytes and then keeps the reader waiting before it
// says that was all, as a connection may.
type slowly struct {
	r    io.Reader
	wait time.Duration
}

func (s *slowly) Read(p []byte) (int, error) {
	n, err := s.r.Read(p)
	if err == io.EOF {
		time.Sleep(s.wait)
	}
	return n, err
}

// How the bundle arrives is no part of what git is given time for.
func TestReceiveOfAnUploadThatLingers(t *testing.T) {
	t.Parallel()
	s, c := newStore(t), newClient(t)
	c.revision(basic)
	bundle := &slowly{r: bytes.NewReader(c.bundle("")), wait: 2500 * time.Millisecond}
	if _, err := s.Receive(context.Background(), testKey, "", bundle); err != nil {
		t.Fatalf("a whole bundle whose sender was slow to finish: %v", err)
	}
}

// Only so many uploads are checked at once; one that cannot start waits,
// and gives up when its request does.
func TestReceiveWaitsItsTurn(t *testing.T) {
	s, c := newStore(t), newClient(t)
	c.revision(basic)
	for range maxChecks {
		s.checks <- struct{}{}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if _, err := s.Receive(ctx, testKey, "", bytes.NewReader(c.bundle(""))); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("with every place taken: %v", err)
	}
	if left, _ := os.ReadDir(s.stagingDir(testKey)); len(left) != 0 {
		t.Fatalf("%d entries left in staging", len(left))
	}
	// Nor does it wait for ever when its request goes on.
	still(s).turnWait = 100 * time.Millisecond
	if _, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle(""))); !errors.Is(err, ErrBusy) {
		t.Fatalf("with every place taken and the wait over: %v", err)
	}
	<-s.checks
	if _, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle(""))); err != nil {
		t.Fatalf("with a place free: %v", err)
	}
	if len(s.checks) != maxChecks-1 {
		t.Fatalf("%d places taken after the upload, want %d", len(s.checks), maxChecks-1)
	}
}

// A commit object git would have to hold whole is refused by its size,
// with a rule, however large.
func TestReceiveRefusesACommitThatIsTooLarge(t *testing.T) {
	for name, tt := range map[string]struct {
		size int
		want string
	}{
		"over the limit for a commit":  {maxCommitBytes + 1, "commit.too_large"},
		"over the limit for an object": {maxObjectBytes + 1, "bundle.object_too_large"},
	} {
		t.Run(name, func(t *testing.T) {
			s, c := newStore(t), newClient(t)
			c.write(basic)
			c.git("add", "-A", "--force")
			message := filepath.Join(t.TempDir(), "message")
			if err := os.WriteFile(message, bytes.Repeat([]byte("word "), tt.size/5+1), 0o600); err != nil {
				t.Fatal(err)
			}
			c.git("commit", "--quiet", "-F", message)
			_, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle("")))
			if got := rules(t, err); len(got) != 1 || got[0] != tt.want {
				t.Fatalf("rules %v, want %s", got, tt.want)
			}
		})
	}
}

func TestDevicePaths(t *testing.T) {
	for line, want := range map[string]bool{
		// A home directory by its full name, wherever it stands.
		`dir = /Users/alice/work`:      true,
		`"cwd": "/home/bob"`:           true,
		"`/Users/alice/work`":          true,
		`-I/Users/alice/include`:       true,
		`cd /Users/alice; ls`:          true,
		`(see /Users/alice)`:           true,
		`/Users/alice, /tmp`:           true,
		`/mnt/c/Users/alice/x`:         true,
		`/export/home/bob/x`:           true,
		`@/home/bob/x`:                 true,
		`/Users/josé/x`:                true,
		`PATH=/usr/bin:/home/bob/bin`:  true,
		`file:///Users/alice/notes.md`: true,
		`file:///home/bob/notes.md`:    true,
		`C:\Users\carol\x`:             true,
		`c:\users\carol\x`:             true,
		`C:/Users/carol/x`:             true,
		`"C:\\Users\\carol\\x"`:        true,
		`--config=/home/bob/.config/x`: true,
		// The same on every machine, or no path of a machine at all.
		`dir = ~/work`:                     false,
		`dir = $HOME/work`:                 false,
		`/Users/<name>/work`:               false,
		`/home/$USER/work`:                 false,
		`/home/${USER}/work`:               false,
		`C:\Users\%USERNAME%\x`:            false,
		`https://example.com/home/news`:    false,
		`https://api.example.com/Users/42`: false,
		`see docs/home/intro.md`:           false,
		`src/Users/model.go`:               false,
		`GET /users/alice/repos`:           false,
		`/usr/local/bin`:                   false,
		`/home/`:                           false,
		`the home directory`:               false,
	} {
		if got := hasDevicePath([]byte(line)); got != want {
			t.Errorf("%q: %v, want %v", line, got, want)
		}
	}
}

// A manifest is signed by its hash, so it must read the same to every
// program. What two readers could take differently is refused.
func TestManifestReadsOneWay(t *testing.T) {
	entry := `{"path":"a.md","sha256":"` + strings.Repeat("a", 64) + `","type":"file","mode":"0644"}`
	for name, tt := range map[string]struct {
		raw string
		ok  bool
	}{
		"as it should be":           {`{"schemaVersion":1,"policyVersion":"1","entries":[` + entry + `]}`, true},
		"no files":                  {`{"schemaVersion":1,"policyVersion":"1","entries":[]}`, true},
		"what BuildManifest writes": {"", true},
		"entries twice":             {`{"schemaVersion":1,"policyVersion":"1","entries":[],"entries":[` + entry + `]}`, false},
		"schemaVersion twice":       {`{"schemaVersion":99,"schemaVersion":1,"policyVersion":"1","entries":[]}`, false},
		"a path twice in an entry":  {`{"schemaVersion":1,"policyVersion":"1","entries":[{"path":"evil.sh","path":"a.md","sha256":"` + strings.Repeat("a", 64) + `","type":"file","mode":"0644"}]}`, false},
		"a name in capitals":        {`{"schemaVersion":1,"policyVersion":"1","ENTRIES":[]}`, false},
		"a name in mixed case":      {`{"schemaVersion":1,"policyVersion":"1","entries":[{"path":"a.md","sha256":"` + strings.Repeat("a", 64) + `","type":"file","mOdE":"0644"}]}`, false},
		"entries that are null":     {`{"schemaVersion":1,"policyVersion":"1","entries":null}`, false},
		"no entries":                {`{"schemaVersion":1,"policyVersion":"1"}`, false},
		"an object inside an entry": {`{"schemaVersion":1,"policyVersion":"1","entries":[{"path":{"path":"a.md"}}]}`, false},
		"null":                      {`null`, false},
		"an array":                  {`[]`, false},
		"two manifests":             {`{"schemaVersion":1,"policyVersion":"1","entries":[]}{"schemaVersion":1,"policyVersion":"1","entries":[]}`, false},
	} {
		raw := []byte(tt.raw)
		if name == "what BuildManifest writes" {
			raw, _ = BuildManifest(map[string][]byte{"a.md": []byte("x\n"), "b/c.json": []byte("{}\n")})
		}
		if _, ok := parseManifest(raw); ok != tt.ok {
			t.Errorf("%s: read %v, want %v", name, ok, tt.ok)
		}
	}
}
