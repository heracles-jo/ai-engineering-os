package configrepo

import (
	"bytes"
	"cmp"
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
)

const byA = " A <a@example.invalid> 1 +0000\n"

// commitOn is a commit of a directory on a parent, "" for none.
func commitOn(tree sentObject, parent string) sentObject {
	if parent != "" {
		parent = "parent " + parent + "\n"
	}
	return sentObject{packCommit, []byte("tree " + idOf(tree) + "\n" + parent + "author" + byA + "committer" + byA + "\nm\n")}
}

// bundleOn is a bundle of a pack whose tip is built on head.
func bundleOn(head string, tip sentObject, pack []byte) []byte {
	return append([]byte("# v2 git bundle\n-"+head+"\n"+idOf(tip)+" refs/heads/main\n\n"), pack...)
}

// ends says how a request ended: "", the rule that refused it, or the class of
// the fault.
func ends(err error) string {
	if v := violationsOf(err); v != nil {
		return "refused: " + v[0].Rule
	}
	if err != nil {
		return "fault: " + telemetry.Class(err)
	}
	return ""
}

const (
	itsFault  = "refused: bundle.invalid"
	gitFailed = "fault: " + telemetry.CodeGitFailed
	unread    = "fault: " + telemetry.CodeStoreUnreadable
)

// rollsBack makes the commit of a rollback, and drops it again.
func (w waitingScope) rollsBack(s *Store) error {
	made, err := s.Restore(context.Background(), testKey, w.head.Commit, w.first.Commit, restoredFirst)
	s.Drop(made)
	return err
}

// uploads sends the other commit.
func (w waitingScope) uploads(s *Store) error {
	_, err := s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(w.other))
	return err
}

// The pack of a rollback is made here. That it is not as it was written is no
// fault of the revision.
func TestAPackThatIsDamagedOnItsWayBackIsNoRefusal(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	s, f := w.copied(t, w.at), filepath.Join(t.TempDir(), "pack")
	asGit(t, s, `case "$*" in *"pack-objects --stdout -q") "$git" "$@" > '`+f+`'; n=$(wc -c < '`+f+`'); head -c $((n-1)) '`+f+`'; printf 'x'; exit 0;; esac`)
	if got := ends(w.rollsBack(s)); got != gitFailed {
		t.Errorf("answered %q", got)
	}
}

// What is read here decides nothing but whose fault a refusal is: it is asked
// when git has refused, and not in any other case. What it does not find fault
// with is not let in.
func TestTheReaderIsAskedOnlyAfterARefusal(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	bad := bundleOf(malformed()["tree: a mode with a zero before"]...)
	upload := func(bundle []byte) func(*Store) error {
		return func(s *Store) error {
			_, err := s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(bundle))
			return err
		}
	}
	for name, c := range map[string]struct {
		does   string // git, when it is given a pack to look at
		do     func(*Store) error
		asked  int
		answer string
	}{
		"a good upload":                       {``, upload(w.other), 0, ""},
		"a good rollback":                     {``, w.rollsBack, 0, ""},
		"a good upload that git refuses":      {`cat >/dev/null; exit 128`, upload(w.other), 1, gitFailed},
		"a good rollback that git refuses":    {`cat >/dev/null; exit 128`, w.rollsBack, 1, gitFailed},
		"a bad upload":                        {``, upload(bad), 1, itsFault},
		"a bad upload, and git is killed":     {`kill -9 $$`, upload(bad), 0, gitFailed},
		"a bad upload, and git ends as other": {`cat >/dev/null; exit 1`, upload(bad), 0, gitFailed},
		"a rollback, and git is killed":       {`kill -9 $$`, w.rollsBack, 0, gitFailed},
		"a rollback, and git ends as other":   {`cat >/dev/null; exit 1`, w.rollsBack, 0, gitFailed},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := w.copied(t, w.at)
			asGit(t, s, `case "$*" in *"index-pack --stdin --fix-thin"*) `+cmp.Or(c.does, ":")+`;; esac`)
			asked := 0
			s.step = func(step, _ string) {
				if step == "fault" {
					asked++
				}
			}
			was := waiting(t, s)
			got := ends(c.do(s))
			if got != c.answer || asked != c.asked {
				t.Errorf("answered %q, and it was asked %d times", got, asked)
			}
			if is := waiting(t, s); got != "" && !slices.Equal(is, was) {
				t.Errorf("%v waits, and before %v", is, was)
			}
		})
	}
	// Nor does it stand in for a git that does not look.
	t.Run("a bad upload that git takes", func(t *testing.T) {
		s := w.copied(t, w.at)
		asGit(t, s, `case "$*" in *"index-pack --stdin --fix-thin"*) exec "$git" index-pack --stdin --fix-thin;; esac`)
		s.step = func(step, _ string) {
			if step == "fault" {
				t.Error("it was asked")
			}
		}
		_ = upload(bad)(s)
	})
}

// A sender may leave out what an older revision has. That the repository lost
// it is not the sender's fault. That it never had it is.
func TestWhatAnOlderRevisionHadIsNotTheSenders(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]string{"it is there": "", "it is lost": unread, "it never was there": itsFault} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx, s, c := context.Background(), newStore(t), newClient(t)
			c.revision(map[string]string{"a.md": "first\n"})
			first := publish(t, s, c, "")
			old := c.git("rev-parse", first.Commit+":a.md")
			c.revision(map[string]string{"a.md": "second\n"})
			head := publish(t, s, c, first.Commit)
			repo := view{gitDir: s.repoDir(testKey)}
			switch name {
			case "it is lost":
				losesObject(t, s, old)
				if err := s.readWhole(ctx, repo, head.Commit); err != nil {
					t.Fatalf("the head is not whole: %v", err)
				}
			case "it never was there":
				old = strings.Repeat("ab", 20)
			}
			entries, err := s.git.run(ctx, repo, nil, "cat-file", "tree", head.Commit)
			if err != nil {
				t.Fatal(err)
			}
			// The manifest does not name it: that is another rule's, and says
			// that git took the pack.
			tree := sentObject{packTree, append(entries, entryOf("100644", "zz.md", old)...)}
			tip := commitOn(tree, head.Commit)
			_, err = s.Receive(ctx, testKey, head.Commit, bytes.NewReader(bundleOn(head.Commit, tip, packIn(bundleOf(tree, tip)))))
			if got := ends(err); got != want && !(want == "" && strings.HasPrefix(got, "refused: manifest.")) {
				t.Errorf("answered %q", got)
			}
		})
	}
}

// The reader needs git too. When the run that would show the fault is killed,
// that is a fault here.
func TestAReaderWithoutItsGitRefusesNothing(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	s := w.copied(t, w.at)
	out, err := s.git.run(context.Background(), view{gitDir: s.repoDir(testKey)}, nil, "ls-tree", "-r", w.head.Commit)
	if err != nil {
		t.Fatal(err)
	}
	blob, there, none := sentObject{packBlob, []byte("x\n")}, strings.Fields(string(out))[2], strings.Repeat("ab", 20)
	onHead := func(tree sentObject, more ...[]byte) []byte {
		tip := commitOn(tree, w.head.Commit)
		more = append(more, plainObject(packTree, tree.raw), plainObject(packCommit, tip.raw))
		return bundleOn(w.head.Commit, tip, packOf(len(more), more...))
	}
	of := func(id string) sentObject { return sentObject{packTree, entryOf("100644", "f.md", id)} }
	madeOf := func(id string) []byte {
		base, _ := hex.DecodeString(id)
		return packObject(packRefDelta, 4, base, []byte{0, 1, 1, 'x'}) // of an empty one
	}
	const kinds, history, reads = "cat-file --batch-check=%(objectname)", "rev-list --objects --quiet", "cat-file --batch"
	lacks, unmade, wrong := onHead(of(none)), onHead(of(idOf(blob)), madeOf(none)), onHead(of(idOf(blob)), madeOf(there))
	for name, c := range map[string]struct {
		bundle []byte
		killed string
		want   string
	}{
		"a file that is nowhere":                             {lacks, "none", itsFault},
		"a file that is nowhere, git is killed":              {lacks, "index-pack --stdin", gitFailed},
		"a file that is nowhere, its kind":                   {lacks, kinds, unread},
		"a file that is nowhere, the history":                {lacks, history, unread},
		"a base that is nowhere":                             {unmade, "none", itsFault},
		"a base that is nowhere, its kind":                   {unmade, kinds, unread},
		"a base that is nowhere, the history":                {unmade, history, unread},
		"a base of the repository, of another size":          {wrong, "none", itsFault},
		"a base of the repository, its kind":                 {wrong, kinds, unread},
		"a base of the repository, of another size, reading": {wrong, reads, unread},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := w.copied(t, w.at)
			asGit(t, s, `case "$*" in *"`+c.killed+`"|*"`+c.killed+` "*) kill -9 $$;; esac`)
			was := looksLike(s.root)
			_, err := s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(c.bundle))
			if got := ends(err); got != c.want {
				t.Errorf("answered %q", got)
			}
			if fmt.Sprint(looksLike(s.root)) != fmt.Sprint(was) {
				t.Error("something is left, or was changed")
			}
		})
	}
}

// Git says less of the kinds than it was asked, or speaks of other objects. The
// pack is good: that git refuses it is this server's fault, whatever the kinds
// are said to be. A stored object beyond the limit is no fault of a sender either.
func TestAnAnswerAboutTheKinds(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	s := w.copied(t, w.at)
	out, err := s.git.run(context.Background(), view{gitDir: s.repoDir(testKey)}, nil, "ls-tree", "-r", w.head.Commit)
	if err != nil {
		t.Fatal(err)
	}
	var entries []byte
	for n, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		entries = append(entries, entryOf("100644", fmt.Sprintf("%02d.md", n), strings.Fields(line)[2])...)
	}
	tree := sentObject{packTree, entries}
	tip := commitOn(tree, w.head.Commit)
	names := bundleOn(w.head.Commit, tip, packIn(bundleOf(tree, tip)))
	for name, c := range map[string]struct{ says, want string }{
		"all of it":     {`"$git" "$@"`, gitFailed},
		"the first":     {`"$git" "$@" | head -n 1`, unread},
		"nothing":       {`cat >/dev/null`, unread},
		"one too many":  {`"$git" "$@"; echo`, unread},
		"another's":     {`"$git" "$@" | sed 's/^......../abababab/'`, unread},
		"no such kind":  {`"$git" "$@" | sed 's/ blob$/ stick/'`, unread},
		"another's end": {`"$git" "$@" | sed 's/ .*$/ missing/; s/^......../abababab/'`, unread},
		"it complains":  {`"$git" "$@" | sed '1s/ .*$/ missing/'; echo x >&2`, unread},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := w.copied(t, w.at)
			asGit(t, s, `case "$*" in *"index-pack --stdin --fix-thin"*) cat >/dev/null; exit 128;; *"cat-file --batch-check=%(objectname) %(objecttype)") `+c.says+`; exit;; esac`)
			_, err := s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(names))
			if got := ends(err); got != c.want {
				t.Errorf("answered %q", got)
			}
		})
	}

	large := sentObject{packBlob, make([]byte, maxObjectBytes+1)}
	if _, err := s.git.run(context.Background(), view{gitDir: s.repoDir(testKey)}, bytes.NewReader(large.raw), "hash-object", "-w", "--stdin"); err != nil {
		t.Fatal(err)
	}
	base, _ := hex.DecodeString(idOf(large))
	blob := sentObject{packBlob, []byte("x")}
	tree = sentObject{packTree, entryOf("100644", "f.md", idOf(blob))}
	tip = commitOn(tree, w.head.Commit)
	of := packOf(3, packObject(packRefDelta, 4, base, []byte{0, 1, 1, 'x'}), plainObject(packTree, tree.raw), plainObject(packCommit, tip.raw))
	if _, err := s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(bundleOn(w.head.Commit, tip, of))); ends(err) != unread {
		t.Errorf("of a stored object beyond the limit: answered %v", err)
	}
}

// A commit with a header that nothing here checks is refused by the check of an
// upload that git takes. It is when git does not take it too.
func TestACommitWithAnotherHeader(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	blob := sentObject{packBlob, []byte("x\n")}
	tree := sentObject{packTree, entryOf("100644", "f.md", idOf(blob))}
	tip := commitOn(tree, w.head.Commit)
	tip.raw = bytes.Replace(tip.raw, []byte("\n\n"), []byte("\nencoding x\n\n"), 1)
	bundle := bundleOn(w.head.Commit, tip, packIn(bundleOf(blob, tree, tip)))
	for name, does := range map[string]string{"git takes it": `exec "$git" "$@"`, "git refuses it": `cat >/dev/null; exit 128`} {
		s := w.copied(t, w.at)
		asItLooks(t, s, does)
		if _, err := s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(bundle)); violationsOf(err) == nil {
			t.Errorf("%s: answered %v", name, err)
		}
	}
}

// What a directory names in another repository is not looked for in this one:
// that it is not here is no fault of the pack.
func TestACommitWithAModuleBesideIt(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	s := w.copied(t, w.at)
	raw, err := s.git.run(context.Background(), view{gitDir: s.repoDir(testKey)}, nil, "cat-file", "tree", w.head.Commit)
	if err != nil {
		t.Fatal(err)
	}
	tree, module := sentObject{packTree, raw}, sentObject{packTree, entryOf("160000", "m", strings.Repeat("ab", 20))}
	tip := commitOn(tree, w.head.Commit)
	bundle := bundleOn(w.head.Commit, tip, packIn(bundleOf(module, tree, tip)))
	for want, does := range map[string]string{"": `exec "$git" "$@"`, gitFailed: `cat >/dev/null; exit 128`} {
		s := w.copied(t, w.at)
		asItLooks(t, s, does)
		if _, err := s.Receive(context.Background(), testKey, w.head.Commit, bytes.NewReader(bundle)); ends(err) != want {
			t.Errorf("answered %v, not %q", err, want)
		}
	}
}

// overAfter is a context that is over when it was asked that often.
type overAfter struct {
	context.Context
	cancel context.CancelFunc
	left   atomic.Int64
}

func (c *overAfter) Err() error {
	if c.left.Add(-1) < 0 {
		c.cancel()
	}
	return c.Context.Err()
}

// Whenever its time ends, the reader says that and nothing else. It asks often
// enough: for every object, and not only when git runs.
func TestAReaderThatIsStoppedSaysNothing(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	s := w.copied(t, w.at)
	repo := view{gitDir: s.repoDir(testKey)}
	var objects []sentObject
	for i := range 40 {
		objects = append(objects, sentObject{packBlob, fmt.Appendf(nil, "%d\n", i)})
	}
	last := sentObject{packTree, entryOf("100644", "f.md", strings.Repeat("ab", 20))} // nowhere: the last thing found
	tip := commitOn(last, w.head.Commit)
	pack := packIn(bundleOf(append(objects, last, tip)...))
	if theirs, err := s.atFault(context.Background(), repo, pack, idOf(tip), w.head.Commit); !theirs || err != nil {
		t.Fatalf("got %v, %v", theirs, err)
	}
	stopped := 0
	for n := int64(0); ; n++ {
		inner, cancel := context.WithCancel(context.Background())
		ctx := &overAfter{Context: inner, cancel: cancel}
		ctx.left.Store(n)
		theirs, err := s.atFault(ctx, repo, pack, idOf(tip), w.head.Commit)
		cancel()
		if err == nil {
			if !theirs || stopped < 3*len(objects) {
				t.Errorf("got %v after %d that were stopped", theirs, stopped)
			}
			return
		}
		stopped++
		if theirs || !errors.Is(err, context.Canceled) || telemetry.Class(err) == telemetry.CodeStoreUnreadable {
			t.Fatalf("stopped at %d: got %v, %v", n, theirs, err)
		}
	}
}

// The largest packs that are read at all, and those that ask for the most, are
// read in the time a check has and in memory that is a few times the limit.
func TestTheWorstPacksAreRead(t *testing.T) {
	if testing.Short() {
		t.Skip("some hundreds of megabytes")
	}
	w := aWaitingScope(t)
	s := w.copied(t, w.at)
	repo := view{gitDir: s.repoDir(testKey)}
	const most = 512 << 20 // sampled: the heap of this process, what waits to be collected included
	read := func(name string, want bool, tip sentObject, pack []byte) {
		t.Helper()
		if rule := inspect(pack); rule != "" || len(pack) > maxBundleBytes {
			t.Fatalf("%s: %d bytes, and it is refused before: %q", name, len(pack), rule)
		}
		runtime.GC()
		var before runtime.MemStats
		runtime.ReadMemStats(&before)
		var peak uint64
		stop, stopped := make(chan struct{}), make(chan struct{})
		go func() {
			defer close(stopped)
			for {
				var is runtime.MemStats
				runtime.ReadMemStats(&is)
				peak = max(peak, is.HeapAlloc)
				select {
				case <-stop:
					return
				case <-time.After(5 * time.Millisecond):
				}
			}
		}()
		ctx, cancel := context.WithTimeout(context.Background(), CheckTimeout)
		defer cancel()
		began := time.Now()
		theirs, err := s.atFault(ctx, repo, pack, idOf(tip), w.head.Commit)
		took := time.Since(began)
		close(stop)
		<-stopped
		more := int64(peak) - int64(before.HeapAlloc)
		t.Logf("%-40s %5.1f MiB sent, %6v, %4d MiB", name, float64(len(pack))/(1<<20), took.Round(time.Millisecond), more>>20)
		if err != nil || theirs != want {
			t.Errorf("%s: got %v, %v", name, theirs, err)
		}
		if more > most {
			t.Errorf("%s: %d MiB", name, more>>20)
		}
	}
	// plain: the first is the directory of the commit.
	plain := func(name string, want bool, objects ...sentObject) {
		t.Helper()
		tip := commitOn(objects[0], w.head.Commit)
		read(name, want, tip, packIn(bundleOf(append(objects, tip)...)))
	}
	dir := func(o sentObject) sentObject { return sentObject{packTree, entryOf("100644", "f.md", idOf(o))} }
	var large, small []sentObject
	for i := range 60 {
		large = append(large, sentObject{packBlob, append(fmt.Append(nil, i), bytes.Repeat([]byte("x"), 1<<20-10)...)})
	}
	plain("60 MiB of files", false, append([]sentObject{dir(large[0])}, large...)...)
	for i := range 49_000 {
		small = append(small, sentObject{packBlob, fmt.Append(nil, i)})
	}
	plain("49,000 files", false, append([]sentObject{dir(small[0])}, small...)...)
	entries := func(id func(int) string, each, many int) (out []sentObject) {
		for n := range many {
			var raw []byte
			for i := range each {
				raw = append(raw, entryOf("100644", fmt.Sprintf("%07d", n*each+i), id(n*each+i))...)
			}
			out = append(out, sentObject{packTree, raw})
		}
		return out
	}
	random := rand.New(rand.NewSource(1))
	plain("names of 440,000 that are nowhere", true, entries(func(int) string {
		var id [20]byte
		_, _ = random.Read(id[:])
		return hex.EncodeToString(id[:])
	}, 11_000, 40)...)
	ids := make([]string, len(small))
	for i, o := range small {
		ids[i] = idOf(o)
	}
	// They are not in the order of a revision's paths, or too many for one.
	plain("1,600,000 names of 100", true, append(entries(func(i int) string { return ids[i%100] }, 20_000, 80), small[:100]...)...)
	plain("a directory of 100,000", true, append(entries(func(int) string { return ids[0] }, 100_000, 1), small[0])...)

	// Deltas: each made of the one before, as many as there may be; and as large
	// as they may be, of an object of the pack.
	chain := func(content func(int) []byte, many int) []byte {
		first := content(0)
		raw := [][]byte{plainObject(packBlob, first)}
		before, back := first, len(raw[0])
		for n := range many {
			next := content(n + 1)
			d := deltaOf(before, next)
			e := packObject(packOfsDelta, len(d), placeOf(back), d)
			raw, before, back = append(raw, e), next, len(e)
		}
		tree := dir(sentObject{packBlob, first})
		raw = append(raw, plainObject(packTree, tree.raw), plainObject(packCommit, commitOn(tree, w.head.Commit).raw))
		return packOf(len(raw), raw...)
	}
	of := func(content []byte) sentObject { return commitOn(dir(sentObject{packBlob, content}), w.head.Commit) }
	number := func(n int) []byte { return fmt.Appendf(nil, "%08d", n) }
	read("a chain of 49,000 deltas", false, of(number(0)), chain(number, 49_000))
	big := func(n int) []byte { return append(make([]byte, maxObjectBytes-8), number(n)...) }
	read("14 deltas that make 4 MiB each", false, of(big(0)), chain(big, 14))
	// Of the repository: each base is read whole, and it is not as large as the
	// delta says.
	base, _ := hex.DecodeString(w.staged.Parent)
	lies := repeat(packObject(packRefDelta, 4, base, []byte{0, 1, 1, 'x'}), 49_000)
	tree := dir(small[0])
	lies = append(lies, plainObject(packTree, tree.raw), plainObject(packCommit, commitOn(tree, w.head.Commit).raw))
	read("49,000 deltas that say another size", true, commitOn(tree, w.head.Commit), packOf(len(lies), lies...))
}

// placeOf is how a delta says how far back its base is.
func placeOf(back int) []byte {
	out := []byte{byte(back & 0x7f)}
	for back >>= 7; back > 0; back >>= 7 {
		back--
		out = append([]byte{0x80 | byte(back&0x7f)}, out...)
	}
	return out
}

// deltaOf copies as much as they have in common at the beginning, and gives the
// rest.
func deltaOf(base, to []byte) []byte {
	d := binary.AppendUvarint(binary.AppendUvarint(nil, uint64(len(base))), uint64(len(to)))
	same := 0
	for same < min(len(base), len(to)) && base[same] == to[same] {
		same++
	}
	for at := 0; at < same; {
		many := min(same-at, 0xffffff)
		d = append(d, 0xff, byte(at), byte(at>>8), byte(at>>16), byte(at>>24), byte(many), byte(many>>8), byte(many>>16))
		at += many
	}
	for rest := range slices.Chunk(to[same:], 127) {
		d = append(append(d, byte(len(rest))), rest...)
	}
	return d
}

// What a delta makes, against what git makes of the same: every form of a copy,
// and what is refused.
func TestADelta(t *testing.T) {
	t.Parallel()
	base := make([]byte, 0x12345)
	for i := range base {
		base[i] = byte(i * i >> 3)
	}
	size := binary.AppendUvarint(nil, uint64(len(base)))
	d := func(makes int, ops ...byte) []byte {
		return append(binary.AppendUvarint(bytes.Clone(size), uint64(makes)), ops...)
	}
	for name, c := range map[string]struct {
		delta []byte
		want  []byte // nil: refused
	}{
		"nothing":                          {d(0), []byte{}},
		"its own bytes":                    {d(3, 3, 'a', 'b', 'c'), []byte("abc")},
		"from the beginning":               {d(5, 0x90, 5), base[:5]},
		"from a place of one byte":         {d(5, 0x91, 7, 5), base[7:12]},
		"from a place of its second byte":  {d(5, 0x92, 7, 5), base[0x700:0x705]},
		"from a place of its third byte":   {d(5, 0x94, 1, 5), base[0x10000:0x10005]},
		"as many as two bytes say":         {d(0x105, 0xb0, 5, 1), base[:0x105]},
		"no number is 65,536":              {d(0x10000, 0x80), base[:0x10000]},
		"65,536 in the third byte":         {d(0x10000, 0xc0, 1), base[:0x10000]},
		"to the last byte":                 {d(1, 0x97, 0x44, 0x23, 1, 1), base[0x12344:]},
		"one after the other":              {d(4, 0x90, 2, 2, 'a', 'b'), append(bytes.Clone(base[:2]), "ab"...)},
		"past the end":                     {d(2, 0x97, 0x44, 0x23, 1, 2), nil},
		"from far behind the end":          {d(1, 0x98, 0xff, 1), nil},
		"the kind that is reserved":        {d(0, 0), nil},
		"fewer than it says":               {d(4, 3, 'a', 'b', 'c'), nil},
		"more than it says, its own":       {d(2, 3, 'a', 'b', 'c'), nil},
		"more than it says, copied":        {d(2, 0x90, 3), nil},
		"its own bytes are not there":      {d(3, 3, 'a'), nil},
		"where from is not there":          {d(3, 0x91), nil},
		"how many is not there":            {d(3, 0x90), nil},
		"of another size":                  {append([]byte{1, 1}, 0x90, 1), nil},
		"it does not say of what size":     {nil, nil},
		"it does not say how much it is":   {size, nil},
		"more than any object may have":    {d(maxObjectBytes+1, append(bytes.Repeat([]byte{0xb0, 0xff, 0xff}, maxObjectBytes/0xffff), 0x90, maxObjectBytes%0xffff+1)...), nil},
		"all that an object may have":      {d(maxObjectBytes, append(bytes.Repeat([]byte{0xb0, 0xff, 0xff}, maxObjectBytes/0xffff), 0x90, maxObjectBytes%0xffff)...), bytes.Repeat(base[:0xffff], maxObjectBytes/0xffff+1)[:maxObjectBytes]},
		"a size that does not end":         {bytes.Repeat([]byte{0xff}, 30), nil},
		"a size with more bits than there": {append(bytes.Repeat([]byte{0xff}, 9), 0x7f, 0), nil},
	} {
		got, ok := applied(base, c.delta)
		if ok != (c.want != nil) || !bytes.Equal(got, c.want) {
			t.Errorf("%s: %v, %d bytes, want %d", name, ok, len(got), len(c.want))
		}
	}
}

// The entries of a pack, and that every way to read it finds the same rule.
func TestReadPack(t *testing.T) {
	t.Parallel()
	blob, empty := []byte("hello\n"), []byte{}
	delta := []byte{6, 2, 0x90, 2}
	pack := packOf(5, plainObject(packBlob, blob), plainObject(packTree, empty), packObject(packOfsDelta, len(delta), placeOf(300), delta),
		packObject(packRefDelta, len(delta), bytes.Repeat([]byte{0xab}, 20), delta), packObject(packOfsDelta, len(delta), bytes.Repeat([]byte{0xff}, 8), delta))
	// The last has a place that does not end: git and this say no.
	if rule, err := configspec.ReadPack(pack, func(configspec.PackEntry) error { return nil }); rule != "bundle.invalid" || err != nil {
		t.Errorf("got %q, %v", rule, err)
	}
	pack = packOf(5, plainObject(packBlob, blob), plainObject(packTree, empty), packObject(packOfsDelta, len(delta), placeOf(300), delta),
		packObject(packRefDelta, len(delta), bytes.Repeat([]byte{0xab}, 20), delta),
		packObject(packOfsDelta, len(delta), append(bytes.Repeat([]byte{0xff}, 9), 0x7f), delta))
	var got []configspec.PackEntry
	if rule, err := configspec.ReadPack(pack, func(e configspec.PackEntry) error { got = append(got, e); return nil }); rule != "" || err != nil || len(got) != 5 {
		t.Fatalf("got %q, %v, %d entries", rule, err, len(got))
	}
	at := int64(12)
	for n, e := range []struct {
		configspec.PackEntry
		length int
	}{
		{configspec.PackEntry{Kind: packBlob, Content: blob}, len(plainObject(packBlob, blob))},
		{configspec.PackEntry{Kind: packTree, Content: empty}, len(plainObject(packTree, empty))},
		{configspec.PackEntry{Kind: packOfsDelta, Back: 300, Content: delta}, len(packObject(packOfsDelta, len(delta), placeOf(300), delta))},
		{configspec.PackEntry{Kind: packRefDelta, Base: strings.Repeat("ab", 20), Content: delta}, len(packObject(packRefDelta, len(delta), make([]byte, 20), delta))},
		{configspec.PackEntry{Kind: packOfsDelta, Back: got[4].Back, Content: delta}, 0},
	} {
		if e.At = at; fmt.Sprint(got[n]) != fmt.Sprint(e.PackEntry) || got[n].Content == nil {
			t.Errorf("entry %d is %+v, want %+v", n, got[n], e.PackEntry)
		}
		at += int64(e.length)
	}
	if got[4].Back <= int64(len(pack)) { // however far it says
		t.Errorf("a place that no number holds is %d back", got[4].Back)
	}
	stop, seen := errors.New("stop"), 0
	if rule, err := configspec.ReadPack(pack, func(configspec.PackEntry) error { seen++; return stop }); rule != "" || err != stop || seen != 1 {
		t.Errorf("got %q, %v after %d", rule, err, seen)
	}
}

// FuzzAPack: no bytes make the reader fail, and what it makes keeps the limits.
func FuzzAPack(f *testing.F) {
	for _, objects := range malformed() {
		f.Add(packIn(bundleOf(objects...)))
	}
	blob, delta := sentObject{packBlob, []byte("hello\n")}, []byte{6, 2, 0x90, 2}
	id, _ := hex.DecodeString(idOf(blob))
	f.Add(packOf(3, plainObject(packBlob, blob.raw), packObject(packRefDelta, len(delta), id, delta), packObject(packOfsDelta, len(delta), placeOf(9), delta)))
	g, err := findGit()
	if err != nil {
		f.Skip(err)
	}
	s, root := &Store{git: g, step: func(string, string) {}}, f.TempDir()
	if _, err := g.run(context.Background(), view{}, nil, "init", "-q", "--bare", root); err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, pack []byte) {
		if len(pack) < 32 {
			return
		}
		body := bytes.Clone(pack[:len(pack)-20]) // with the checksum it has then
		pack = append(body, sha1Sum(body)...)
		if inspect(pack) != "" {
			return
		}
		r := &sent{s, view{gitDir: root}, "", &objects{out: nil, known: map[string][]byte{}}, map[string]object{}}
		if err := r.unpack(context.Background(), pack); err != nil {
			return
		}
		total := 0
		for id, o := range r.held {
			if total += len(o.raw); o.id() != id || len(o.raw) > maxObjectBytes {
				t.Errorf("%s: %d bytes", id, len(o.raw))
			}
			if !isMalformed(o) {
				links(o, func(id, kind string) {
					if !isObjectID(id) {
						t.Errorf("names %q", id)
					}
				})
			}
		}
		if total > maxUnpackedBytes {
			t.Errorf("%d bytes in all", total)
		}
	})
}

// oddPack makes a pack of a few objects on a head, some of them deltas, with at
// most one thing about it that may be odd. what says which.
func oddPack(r *rand.Rand, headTree, head string, headFiles []string) (what int, tip string, pack []byte) {
	what = r.Intn(14)
	odd := func(n int) bool { return what == n }
	mutate := func(raw []byte) []byte {
		raw = bytes.Clone(raw)
		for range 1 + r.Intn(2) {
			if len(raw) == 0 {
				return raw
			}
			switch at := r.Intn(len(raw)); r.Intn(5) {
			case 0:
				raw[at] ^= 1 << r.Intn(8)
			case 1:
				raw = slices.Delete(raw, at, at+1)
			case 2:
				raw = slices.Insert(raw, at, raw[at])
			case 3:
				raw = raw[:at]
			case 4:
				raw[at] = " \x00\n/.<>0+-~:"[r.Intn(12)]
			}
		}
		return raw
	}
	names := []string{"a.md", "b.md", "c", "a", "a.b", ".git", ".gitmodules", ".gitattributes", "GIT~1", ".git ", ".", "..", "", "x\\y", "with space", "\u200c.git", ".g\u200cit", "z"}
	modes := []string{"100644", "100644", "100644", "100644", "100755", "120000", "160000", "100664", "0100644", "644", "100600", "40000", "040000"}
	var objects []sentObject
	add := func(kind int, raw []byte) string {
		o := sentObject{kind, raw}
		if !slices.ContainsFunc(objects, func(x sentObject) bool { return idOf(x) == idOf(o) }) {
			objects = append(objects, o)
		}
		return idOf(o)
	}
	files := slices.Clone(headFiles)
	for n := range 2 + r.Intn(3) {
		files = append(files, add(packBlob, []byte(strings.Repeat(fmt.Sprintf("line %d of %d\n", r.Intn(9), n), 3+r.Intn(30)))))
	}
	directory := func(within string) string {
		type entry struct{ mode, name, id string }
		var es []entry
		for range 1 + r.Intn(4) {
			e := entry{"100644", names[r.Intn(4)], files[r.Intn(len(files))]}
			switch {
			case odd(0):
				e.name = names[r.Intn(len(names))]
			case odd(1):
				e.mode = modes[r.Intn(len(modes))]
			case odd(2) && r.Intn(3) == 0:
				e.id = []string{strings.Repeat("0", 40), strings.Repeat("e", 40), headTree, head}[r.Intn(4)]
			case odd(3) && r.Intn(2) == 0:
				e.mode, e.id = "40000", headTree
			}
			if odd(3) || !slices.ContainsFunc(es, func(x entry) bool { return x.name == e.name }) {
				es = append(es, e)
			}
		}
		if within != "" {
			es = append(es, entry{"40000", "sub", within})
		}
		by := func(e entry) string {
			if e.mode == "40000" {
				return e.name + "/"
			}
			return e.name + "\x00"
		}
		slices.SortStableFunc(es, func(a, b entry) int { return strings.Compare(by(a), by(b)) })
		if odd(4) && len(es) > 1 {
			es[0], es[1] = es[1], es[0]
		}
		var raw []byte
		for _, e := range es {
			raw = append(raw, entryOf(e.mode, e.name, e.id)...)
		}
		if odd(5) {
			raw = mutate(raw)
		}
		return add(packTree, raw)
	}
	root := directory(directory(""))
	commit := []byte("tree " + root + "\nparent " + head + "\nauthor" + byA + "committer" + byA + "\nm\n")
	if odd(6) || odd(7) {
		commit = mutate(commit)
	}
	tip = add(packCommit, commit)
	switch { // another commit, which nothing names
	case odd(8):
		add(packCommit, mutate([]byte("tree "+root+"\nauthor"+byA+"committer"+byA+"\nother\n")))
	case odd(12):
		more := []string{"encoding x\n", "gpgsig a\n b\n", "mergetag x\n", "x\n", " \n"}[r.Intn(5)]
		add(packCommit, []byte("tree "+root+"\nauthor"+byA+"committer"+byA+more+"\nother\n"))
	case odd(9) && len(objects) > 2: // one is not sent
		at := r.Intn(len(objects) - 1)
		objects = slices.Delete(objects, at, at+1)
	}
	r.Shuffle(len(objects), func(i, j int) { objects[i], objects[j] = objects[j], objects[i] })
	if odd(10) {
		objects = append(objects, objects[r.Intn(len(objects))])
	}
	var raw [][]byte
	var at []int
	next := 12
	for n, o := range objects {
		base := -1
		for k := range n {
			if objects[k].kind == o.kind && r.Intn(2) == 0 {
				base = k
			}
		}
		e := plainObject(o.kind, o.raw)
		if base >= 0 {
			d := deltaOf(objects[base].raw, o.raw)
			if odd(11) && r.Intn(2) == 0 {
				d = mutate(d)
			}
			if r.Intn(2) == 0 {
				back := next - at[base]
				if odd(11) && r.Intn(4) == 0 {
					back = max(0, back+r.Intn(5)-2)
				}
				e = packObject(packOfsDelta, len(d), placeOf(back), d)
			} else {
				id, _ := hex.DecodeString(idOf(objects[base]))
				if odd(11) && r.Intn(4) == 0 {
					id[3] ^= 1
				}
				e = packObject(packRefDelta, len(d), id, d)
			}
		}
		raw, at, next = append(raw, e), append(at, next), next+len(e)
	}
	pack = packOf(len(raw), raw...)
	if odd(13) {
		pack = mutate(pack)
	}
	return what, tip, pack
}

// Whatever git refuses, the reader finds the fault, and whatever it finds, git
// refuses or a rule of this store: random packs, the same ones every time.
// AEOS_TEST_PACKS=<seed>,<how many> reads others, and more. A git that knows
// more, or other rules, shows here.
func TestTheReaderAgreesWithGit(t *testing.T) {
	t.Parallel()
	seed, many := int64(1), 300
	if set := os.Getenv("AEOS_TEST_PACKS"); set != "" {
		if _, err := fmt.Sscanf(set, "%d,%d", &seed, &many); err != nil {
			t.Fatalf("AEOS_TEST_PACKS: %v", err)
		}
	}
	w := aWaitingScope(t)
	s := w.copied(t, w.at)
	ctx, repo := context.Background(), view{gitDir: s.repoDir(testKey)}
	out, err := s.git.run(ctx, repo, nil, "ls-tree", "-r", w.head.Commit)
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for line := range strings.Lines(string(out)) {
		files = append(files, strings.Fields(line)[2])
	}
	headTree := s.treeOf(t, repo, w.head.Commit)
	r := rand.New(rand.NewSource(seed))
	count := map[string]int{}
	for n := range many {
		what, tip, pack := oddPack(r, headTree, w.head.Commit, files)
		if inspect(pack) != "" {
			count["refused before git"]++
			continue
		}
		theirs, unknown := s.atFault(ctx, repo, pack, tip, w.head.Commit)
		into := view{gitDir: repo.gitDir, quarantine: t.TempDir()}
		_, err := s.git.run(ctx, into, bytes.NewReader(pack), "index-pack", "--stdin", "--fix-thin", strictObjects)
		var refused *gitError
		git := errors.As(err, &refused) && refused.Refused()
		switch {
		case unknown != nil || err != nil && !git:
			t.Errorf("pack %d (%d): cannot tell: %v, %v", n, what, unknown, err)
		case git && theirs:
			count["refused, and the fault is found"]++
		case git:
			t.Errorf("pack %d (%d): no fault found, and git says %v", n, what, err)
		case !theirs:
			count["taken, and no fault found"]++
		default:
			count["taken, and a rule refuses it"]++
			bundle := append([]byte("# v2 git bundle\n-"+w.head.Commit+"\n"+tip+" refs/heads/main\n\n"), pack...)
			if _, err := s.Receive(ctx, testKey, w.head.Commit, bytes.NewReader(bundle)); violationsOf(err) == nil {
				t.Errorf("pack %d (%d): a fault is found, and the upload ends with %v", n, what, err)
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(count)) {
		t.Log(count[name], name)
	}
	if n := count["refused, and the fault is found"]; n < many/5 {
		t.Errorf("only %d were refused", n)
	}
}

// The same for the numbers a commit may have, where the versions of git differ
// or could.
func TestTheEdgesOfACommit(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	s := w.copied(t, w.at)
	tree := s.treeOf(t, view{gitDir: s.repoDir(testKey)}, w.head.Commit)
	for _, by := range []string{"A <a> 0 +0000", "A <a> 9223372036854775807 +0000", "A <a> 9223372036854775808 +0000", "A <a> 18446744073709551615 +0000",
		"A <a> 00 +0000", "A <a> -1 +0000", "A <a> 1 +9999", "A <a> 1 0000", "A <a> 1 +000", "A <a> 1 +00000", "A <a>  1 +0000", "A <a>\t1 +0000",
		"A <a>1 +0000", "A <a> 1  +0000", " <a> 1 +0000", "<a> 1 +0000", "A <> 1 +0000", "A <a <b> 1 +0000", "A <a>> 1 +0000", "A> <a> 1 +0000", "A <a> 1 +0000 "} {
		tip := sentObject{packCommit, []byte("tree " + tree + "\nparent " + w.head.Commit + "\nauthor " + by + "\ncommitter" + byA + "\nm\n")}
		into := view{gitDir: s.repoDir(testKey), quarantine: t.TempDir()}
		_, err := s.git.run(context.Background(), into, bytes.NewReader(packIn(bundleOf(tip))), "index-pack", "--stdin", "--fix-thin", strictObjects)
		var refused *gitError
		if git := errors.As(err, &refused) && refused.Refused(); git != isMalformed(object{"commit", tip.raw}) {
			t.Errorf("author %q: git says %v", by, err)
		}
	}
}
