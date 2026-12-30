package configrepo

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
)

// sentObject is an object as it is sent, whatever git thinks of it.
type sentObject struct {
	kind int
	raw  []byte
}

// idOf is the id git gives it.
func idOf(o sentObject) string {
	kind := map[int]string{1: "commit", 2: "tree", 3: "blob"}[o.kind]
	return hex.EncodeToString(sha1Sum(append(fmt.Appendf(nil, "%s %d\x00", kind, len(o.raw)), o.raw...)))
}

func sha1Sum(b []byte) []byte { s := sha1.Sum(b); return s[:] }

// bundleOf is a bundle of these objects as they are; the last is the tip.
func bundleOf(objects ...sentObject) []byte {
	var raw [][]byte
	for _, o := range objects {
		raw = append(raw, plainObject(o.kind, o.raw))
	}
	return append([]byte("# v2 git bundle\n"+idOf(objects[len(objects)-1])+" refs/heads/main\n\n"), packOf(len(raw), raw...)...)
}

// entryOf is an entry of a directory.
func entryOf(mode, name, id string) []byte {
	b, _ := hex.DecodeString(id)
	return append(append([]byte(mode+" "+name), 0), b...)
}

// malformed is every kind of object that git's own checks can find fault with.
func malformed() map[string][]sentObject {
	const who = " A <a@example.invalid> 1 +0000\n"
	out := map[string][]sentObject{}
	blob := sentObject{3, []byte("x\n")}
	good := sentObject{2, entryOf("100644", "f", idOf(blob))}
	id, none := idOf(blob), strings.Repeat("0", 40)
	commit := func(name, raw string) { out["commit: "+name] = []sentObject{blob, good, {1, []byte(raw)}} }
	tree := func(name string, raw []byte, more ...sentObject) {
		tr := sentObject{2, raw}
		objects := append(append([]sentObject{blob, good}, more...), tr, sentObject{1, []byte("tree " + idOf(tr) + "\nauthor" + who + "committer" + who + "\nm\n")})
		out["tree: "+name] = objects
	}
	tid := idOf(good)
	rest := "author" + who + "committer" + who + "\nm\n"
	commit("empty", "")
	commit("a tree and no more", "tree "+tid)
	commit("a tree and its line", "tree "+tid+"\n")
	commit("no tree", rest)
	commit("half a tree", "tree "+tid[:20]+"\n"+rest)
	commit("a tree of large letters", "tree "+strings.ToUpper(tid)+"\n"+rest)
	commit("a tree that is a file", "tree "+id+"\n"+rest)
	commit("a tree of zeros", "tree "+none+"\n"+rest)
	commit("a tree that is not there", "tree "+strings.Repeat("a", 40)+"\n"+rest)
	commit("half a parent", "tree "+tid+"\nparent "+tid[:10]+"\n"+rest)
	commit("a parent that is a tree", "tree "+tid+"\nparent "+tid+"\n"+rest)
	commit("a parent that is not there", "tree "+tid+"\nparent "+strings.Repeat("b", 40)+"\n"+rest)
	commit("no author", "tree "+tid+"\ncommitter"+who+"\nm\n")
	commit("two authors", "tree "+tid+"\nauthor"+who+rest)
	commit("no committer", "tree "+tid+"\nauthor"+who+"\nm\n")
	commit("no address", "tree "+tid+"\nauthor A 1 +0000\ncommitter"+who+"\nm\n")
	commit("no name", "tree "+tid+"\nauthor <a@example.invalid> 1 +0000\ncommitter"+who+"\nm\n")
	commit("no date", "tree "+tid+"\nauthor A <a@example.invalid>\ncommitter"+who+"\nm\n")
	commit("a date of letters", "tree "+tid+"\nauthor A <a@example.invalid> x +0000\ncommitter"+who+"\nm\n")
	commit("a date too large", "tree "+tid+"\nauthor A <a@example.invalid> 99999999999999999999 +0000\ncommitter"+who+"\nm\n")
	commit("a date with a zero before", "tree "+tid+"\nauthor A <a@example.invalid> 01 +0000\ncommitter"+who+"\nm\n")
	commit("no zone", "tree "+tid+"\nauthor A <a@example.invalid> 1\ncommitter"+who+"\nm\n")
	commit("a NUL", "tree "+tid+"\n"+rest+"\x00x\n")
	commit("a NUL in the header", "tree "+tid+"\nauthor A\x00 <a@example.invalid> 1 +0000\ncommitter"+who+"\nm\n")
	commit("no message", "tree "+tid+"\nauthor"+who+"committer"+who)
	tree("what is no tree", []byte("garbage"))
	tree("too short", []byte("100644 f\x00abc"))
	tree("no mode", append([]byte("f\x00"), sha1Sum(nil)...))
	tree("a mode of letters", entryOf("10x644", "f", id))
	tree("a mode with a zero before", entryOf("0100644", "f", id))
	tree("a mode git does not have", entryOf("100600", "f", id))
	tree("an empty mode", entryOf("", "f", id))
	tree("an empty name", entryOf("100644", "", id))
	tree("a dot", entryOf("40000", ".", tid))
	tree("two dots", entryOf("40000", "..", tid))
	tree(".git", entryOf("40000", ".git", tid))
	tree(".GIT", entryOf("40000", ".GIT", tid))
	tree("a slash", entryOf("100644", "a/b", id))
	tree("a line break", entryOf("100644", "a\nerror: b", id))
	tree("an id of zeros", entryOf("100644", "f", none))
	// No commit names these: only a look at the object itself finds the fault.
	for name, raw := range map[string][]byte{
		"an id of zeros for another repository":   entryOf("160000", "m", none),
		"the name of git's own directory":         entryOf("40000", ".GIT", tid),
		"a directory before a file it follows":    append(entryOf("40000", "a", tid), entryOf("100644", "a.b", id)...),
		"a file and a directory of the same name": append(append(entryOf("100644", "a", id), entryOf("100644", "a.b", id)...), entryOf("40000", "a", tid)...),
		"two directories of the same name":        append(entryOf("40000", "a", tid), entryOf("40000", "a", tid)...),
	} {
		out["tree: "+name] = []sentObject{blob, {2, raw}, good, {1, []byte("tree " + tid + "\n" + rest)}}
	}
	tree("a file that is not there", entryOf("100644", "f", strings.Repeat("c", 40)))
	tree("a file that is a directory", entryOf("100644", "f", tid))
	tree("a directory that is a file", entryOf("40000", "f", id))
	tree("the same name twice", append(entryOf("100644", "f", id), entryOf("100644", "f", id)...))
	tree("not in order", append(entryOf("100644", "g", id), entryOf("100644", "f", id)...))
	for name, raw := range map[string]string{
		"an address above": "[submodule \"../x\"]\n\turl = x\n", "a url like an option": "[submodule \"x\"]\n\turl = -u\n\tpath = x\n",
		"a url with a line break": "[submodule \"x\"]\n\turl = \"https://x/%0ahost=y\"\n\tpath = x\n", "a command": "[submodule \"x\"]\n\tupdate = !x\n\turl = x\n", "no configuration": "[[[\n",
	} {
		m := sentObject{3, []byte(raw)}
		tree(".gitmodules, "+name, entryOf("100644", ".gitmodules", idOf(m)), m)
	}
	m := sentObject{3, []byte("../../x")}
	tree(".gitmodules that is a link", entryOf("120000", ".gitmodules", idOf(m)), m)
	tree(".gitattributes that is a link", entryOf("120000", ".gitattributes", idOf(m)), m)
	a := sentObject{3, bytes.Repeat([]byte("x"), 3000)}
	tree(".gitattributes with a long line", entryOf("100644", ".gitattributes", idOf(a)), a)
	tree(".gitignore that is a link, and a bad mode", append(entryOf("120000", ".gitignore", idOf(m)), entryOf("100600", "f", id)...), m)
	return out
}

// packIn is the pack of a bundle.
func packIn(bundle []byte) []byte { return bundle[bytes.Index(bundle, []byte("\n\n"))+2:] }

// Git finds fault with an object in many words, and which they are is another
// matter with each version. Whatever it says, the object is the sender's.
func TestAMalformedObjectIsRefused(t *testing.T) {
	t.Parallel()
	for name, objects := range malformed() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := newStore(t)
			if _, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(bundleOf(objects...))); violationsOf(err) == nil {
				t.Errorf("answered %v", err)
			}
		})
	}
}

// So is an object that names what is not sent or is of another kind, and a pack
// that is not whole or not as it was written.
func TestAPackThatDoesNotHoldTogetherIsRefused(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	const who = " A <a@example.invalid> 1 +0000\n"
	blob := sentObject{3, []byte("x\n")}
	of := func(tree string) sentObject {
		return sentObject{1, []byte("tree " + tree + "\nauthor" + who + "committer" + who + "\nm\n")}
	}
	entry := func(mode, name, id string) sentObject { return sentObject{2, entryOf(mode, name, id)} }
	good := entry("100644", "f", idOf(blob))
	commit := of(idOf(good))
	file, link, dir := entry("100644", "f", idOf(commit)), entry("160000", "f", idOf(commit)), entry("40000", "d", idOf(blob))
	mode := entry("10x644", "f", idOf(blob))
	pack := func(o ...sentObject) []byte { return packIn(bundleOf(o...)) }
	other := func(p []byte) []byte { p[len(p)-1] ^= 1; return p }
	half := func(p []byte) []byte { return p[:len(p)-30] }
	delta := func(base string, d []byte) []byte {
		return packOf(2, packObject(7, len(d), entryOf("", "", base)[2:], d), plainObject(1, commit.raw))
	}
	for name, c := range map[string]struct {
		tip  sentObject
		pack []byte
	}{
		"a commit as a file":             {of(idOf(file)), pack(blob, good, commit, file, of(idOf(file)))},
		"a commit as a file, sent first": {commit, pack(file, of(idOf(file)), blob, good, commit)},
		"a commit as a submodule":        {of(idOf(link)), pack(blob, good, commit, link, of(idOf(link)))},
		"a file as a directory":          {of(idOf(dir)), pack(blob, dir, of(idOf(dir)))},
		"a commit as the directory":      {of(idOf(commit)), pack(blob, good, commit, of(idOf(commit)))},
		"a file that is not sent":        {commit, pack(good, commit)},
		"an object twice":                {commit, pack(blob, blob, good, commit)},
		"another checksum":               {commit, other(pack(blob, good, commit))},
		"a delta to what is not there":   {commit, delta(strings.Repeat("d", 40), []byte{2, 2, 0x90, 2})},
		"a delta that does not apply":    {commit, delta(w.staged.Commit, []byte{2, 2, 0x90, 9})},
		"a delta to another size":        {commit, packOf(2, plainObject(3, blob.raw), packObject(6, 4, []byte{0x0b}, []byte{9, 2, 0x90, 2}))},
		"a delta to before the pack":     {commit, packOf(2, plainObject(3, blob.raw), packObject(6, 4, []byte{0x7f}, []byte{2, 2, 0x90, 2}))},
		"a delta to itself":              {commit, packOf(1, packObject(6, 4, []byte{0x00}, []byte{2, 2, 0x90, 2}))},
		"a bad mode, another checksum":   {of(idOf(mode)), other(pack(blob, mode, of(idOf(mode))))},
		"a bad mode, half of it":         {of(idOf(mode)), half(pack(blob, mode, of(idOf(mode))))},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := w.copied(t, w.at)
			bundle := append([]byte("# v2 git bundle\n-"+w.head.Commit+"\n"+idOf(c.tip)+" refs/heads/main\n\n"), c.pack...)
			if _, err := s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(bundle)); violationsOf(err) == nil {
				t.Errorf("answered %v", err)
			}
		})
	}
	t.Run("a letter is another", func(t *testing.T) {
		s := w.copied(t, w.at)
		at := len(w.other) - len(packIn(w.other))
		for i := at; i < len(w.other); i += max(1, (len(w.other)-at)/100) {
			raw := bytes.Clone(w.other)
			raw[i] ^= 1 << (i % 8)
			if _, err := s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(raw)); violationsOf(err) == nil {
				t.Errorf("the one at %d: answered %v", i, err)
			}
		}
	})
}

// asItLooks has git do something else when it is given what was sent.
func asItLooks(t *testing.T, s *Store, do string) {
	t.Helper()
	asGit(t, s, `case "$*" in *"index-pack --stdin --fix-thin"*) `+do+`;; esac`)
}

// What fails here says nothing of what was sent. When git says no, for whatever
// reason, what was sent is read here: a fault that is found in it is the
// sender's, and without one the failure is this server's. Nothing of it is left.
func TestAFaultHereIsNotTheSenders(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	const (
		words    = `cat >/dev/null; echo 'error: object abababababababababababababababababababab: badTree: x' >&2; `
		noMemory = `cat >/dev/null; echo 'fatal: Out of memory, malloc failed (tried to allocate 100 bytes)' >&2; exit 128`
		noRoom   = `trap '' XFSZ; ulimit -f 0`
	)
	damaged := bytes.Clone(w.other)
	damaged[len(damaged)-1] ^= 1
	sent := map[string][]byte{"good": w.other, "malformed": bundleOf(malformed()["tree: a mode of letters"]...), "damaged": damaged}
	for name, c := range map[string]struct{ do, want string }{
		"good, and it is killed":                      {`kill -9 $$`, gitFailed},
		"good, and it is killed after its words":      {words + `kill -9 $$`, gitFailed},
		"good, and it has no memory":                  {noMemory, gitFailed},
		"good, and it has no room":                    {noRoom, gitFailed},
		"good, and it says what it says of a bad one": {words + `exit 128`, gitFailed},
		"good, and it ends as git does not":           {words + `exit 1`, gitFailed},
		"malformed, and it is killed":                 {`kill -9 $$`, gitFailed},
		"malformed, and it is killed after its words": {words + `kill -9 $$`, gitFailed},
		"malformed, and it has no memory":             {noMemory, itsFault},
		"malformed, and it has no room":               {noRoom, itsFault},
		"damaged, and it is killed":                   {`kill -9 $$`, gitFailed},
		"damaged, and it is killed after its words":   {`cat >/dev/null; echo 'fatal: pack is corrupted (SHA1 mismatch)' >&2; kill -9 $$`, gitFailed},
		"damaged, and it has no memory":               {noMemory, itsFault},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := w.copied(t, w.at)
			was := looksLike(s.root)
			asItLooks(t, s, c.do)
			what, _, _ := strings.Cut(name, ",")
			_, err := s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(sent[what]))
			if got := ends(err); got != c.want {
				t.Errorf("answered %q", got)
			}
			if fmt.Sprint(looksLike(s.root)) != fmt.Sprint(was) {
				t.Error("something is left, or was changed")
			}
		})
	}
}

// Git is given what was sent once, is told to look, and has the limit of what is
// sent. Of what it refuses nothing is anywhere, however the request ends.
func TestWhatIsRefusedIsNowhere(t *testing.T) {
	w := aWaitingScope(t)
	bad := bundleOf(malformed()["tree: a mode of letters"]...)
	for name, c := range map[string]struct{ script, want string }{
		"it is refused":                   {``, itsFault},
		"it is killed":                    {`case "$*" in *"index-pack --stdin"*) kill -9 $$;; esac`, gitFailed},
		"the time is over":                {`case "$*" in *"index-pack --stdin"*) touch "$log.now"; exec sleep 60;; esac`, "fault: cancelled"},
		"the time is over as it is read":  {`case "$*" in *"cat-file --batch-check=%(objectname) %(objecttype)") touch "$log.now"; exec sleep 60;; esac`, "fault: cancelled"},
		"the reader's git does not start": {`case "$*" in *"cat-file --batch"*) [ -e "$log" ] && kill -9 $$;; esac`, itsFault},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := w.copied(t, w.at)
			was := looksLike(s.root)
			log := filepath.Join(t.TempDir(), "log")
			asGit(t, s, `log='`+log+`'; case "$*" in *"index-pack --stdin"*) echo "$*|"$(cd "$GIT_OBJECT_DIRECTORY/.." && find . -name '*.pack' -o -name '*.idx') >> "$log";; esac; `+cmp.Or(c.script, ":"))
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if strings.HasPrefix(c.want, "fault: cancelled") {
				go func() {
					for ctx.Err() == nil {
						if _, err := os.Stat(log + ".now"); err == nil {
							cancel()
						}
						time.Sleep(10 * time.Millisecond)
					}
				}()
			}
			sent := bad
			if name == "the time is over as it is read" { // it asks git for what the pack does not have
				tree := sentObject{packTree, entryOf("100644", "f.md", strings.Repeat("ab", 20))}
				sent = bundleOn(w.head.Commit, commitOn(tree, w.head.Commit), packIn(bundleOf(tree, commitOn(tree, w.head.Commit))))
			}
			_, err := s.Receive(ctx, testKey, w.head.Commit, bytes.NewReader(sent))
			if got := ends(err); got != c.want {
				t.Errorf("answered %q", got)
			}
			raw, _ := os.ReadFile(log)
			line, more, _ := strings.Cut(string(raw), "\n")
			asked, there, _ := strings.Cut(line, "|")
			if more != "" || there != "" || !strings.Contains(asked, strictObjects) || !strings.Contains(asked, fmt.Sprint("--max-input-size=", maxBundleBytes)) {
				t.Errorf("git was asked %s", raw)
			}
			if fmt.Sprint(looksLike(s.root)) != fmt.Sprint(was) {
				t.Error("something is left, or was changed")
			}
		})
	}
}

// Whatever git says, how much of it, and however it ends: a good pack is not
// refused.
func TestAnAnswerThatIsNotWholeRefusesNothing(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	const known, other = `echo 'fatal: pack has bad object at offset 12: inflate returned -5' >&2; `, `echo 'fatal: write error: No space left on device' >&2; `
	for name, script := range map[string]string{
		"it says so and ends":             known + `exit 128`,
		"it says so and is killed":        known + `kill -9 $$`,
		"it says so and is told to end":   known + `kill -15 $$`,
		"it says so and ends another way": known + `exit 1`,
		"the rest is more than is kept":   `printf 'fatal: pack has bad object at offset 12: ' >&2; head -c 5000 /dev/zero | tr '\0' x >&2; echo >&2; ` + other + `exit 128`,
		"what it started says the rest":   `(sleep 2; ` + other + `) & ` + known + `exit 128`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := w.copied(t, w.at)
			asItLooks(t, s, `cat >/dev/null; `+script)
			if got := ends(w.uploads(s)); got != gitFailed {
				t.Errorf("answered %q", got)
			}
		})
	}
}

// The repository lost what its head holds, and says nothing of it. An upload
// that leaves that out, as it may, is not at fault.
func TestWhatTheRepositoryLostIsNotTheSenders(t *testing.T) {
	t.Parallel()
	long := ""
	for i := range 400 {
		long += hex.EncodeToString(sha1Sum([]byte{byte(i), byte(i >> 8)})) + "\n"
	}
	for name, c := range map[string]struct{ first, second map[string]string }{
		"a file that stays":   {map[string]string{"a.md": "kept\n", "b.md": "first\n"}, map[string]string{"a.md": "kept\n", "b.md": "second\n"}},
		"the base of a delta": {map[string]string{"a.md": long}, map[string]string{"a.md": long + "more\n"}},
	} {
		t.Run(name, func(t *testing.T) {
			ctx, s, client := context.Background(), newStore(t), newClient(t)
			first := client.revision(c.first)
			st, err := s.Receive(ctx, testKey, "", bytes.NewReader(client.bundle("")))
			if err := errors.Join(err, s.Promote(ctx, testKey, st)); err != nil {
				t.Fatal(err)
			}
			lost := client.git("rev-parse", first+":a.md")
			client.revision(c.second)
			losesObject(t, s, lost)
			if _, err := s.Receive(ctx, testKey, first, bytes.NewReader(client.bundle(first))); telemetry.Class(err) != telemetry.CodeStoreUnreadable || violationsOf(err) != nil {
				t.Errorf("answered %v", err)
			}
		})
	}
}
