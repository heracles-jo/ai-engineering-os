//go:build darwin || linux

package configsync

import (
	"fmt"
	"io/fs"
	"maps"
	"math/rand/v2"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The same class by chance: a directory with a file held from the start and
// two of a revision, whose names change case here while another PC changes,
// removes and adds one of them, and the Worker looks, and starts anew, in
// between. Every content written is another, so what the oracle asks needs no
// model of the Worker: by content alone,
//
//	again:     what the other PC replaced or removed is not published again;
//	unasked:   what the record once held for the user is not published;
//	alone:     no file goes as removed that is here under any case;
//	lost:      nothing the user wrote goes from here;
//	silent:    where the head and the directory differ in the end, the status
//	           names it;
//	too much:  a file no other PC touched never waits for the user.
//
// The twelve run always are of those that failed before the names were looked
// at by one rule; AEOS_R16_N and AEOS_R16_SEED (1) run as many others as asked.
func TestR16HistoriesOfNamesAndCases(t *testing.T) {
	t.Parallel()
	if !caseBlind(t) {
		t.Skip("names one case apart are two files here")
	}
	seeds := []uint64{43, 94, 131, 157, 201, 447, 493, 663, 722, 742, 1141, 1340}
	if n, err := strconv.Atoi(os.Getenv("AEOS_R16_N")); err == nil {
		first, err := strconv.ParseUint(os.Getenv("AEOS_R16_SEED"), 10, 64)
		if err != nil {
			first = 1
		}
		seeds = nil
		for i := range n {
			seeds = append(seeds, first+uint64(i))
		}
	}
	for _, seed := range seeds {
		t.Run(strconv.FormatUint(seed, 10), func(t *testing.T) {
			t.Parallel()
			r16History(t, seed)
		})
	}
}

func r16History(t *testing.T, seed uint64) {
	rnd := rand.New(rand.NewPCG(seed, 16))
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.write("personal/dir/h.md", "h0 of the user\n")
	e.plane.publish(e.personal, map[string]string{"dir/k.md": "k0\n", "dir/v.md": "v0\n", "a.md": "a0\n"})
	e.looks(2)
	var (
		told    []string
		writes  int
		over    = map[string]string{} // content the other PC replaced or removed
		waited  = map[string]bool{"h0 of the user\n": true}
		revs    = map[string]bool{"k0\n": true, "v0\n": true, "a0\n": true}
		touched bool // the other PC did something to v
		seen    = len(e.plane.published)
		head    = map[string]string{"dir/k.md": "k0\n", "dir/v.md": "v0\n", "a.md": "a0\n"}
		failed  bool
	)
	fail := func(rule, format string, args ...any) {
		failed = true
		t.Errorf("%s: %s\nafter %s", rule, fmt.Sprintf(format, args...), strings.Join(told, "; "))
	}
	next := func(what string) string { writes++; return fmt.Sprintf("%s %d\n", what, writes) }
	find := func(files map[string]string, p string) string {
		for q := range files {
			if strings.EqualFold(p, q) {
				return q
			}
		}
		return ""
	}
	here := func() map[string]string {
		out := map[string]string{}
		root := e.path("personal")
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(root, p)
			if strings.HasPrefix(path.Base(rel), ".aeos") && d.IsDir() {
				return fs.SkipDir
			}
			if d.Type().IsRegular() {
				raw, err := os.ReadFile(p)
				if err != nil {
					t.Fatal(err)
				}
				out[filepath.ToSlash(rel)] = string(raw)
			}
			return nil
		})
		return out
	}
	look := func() {
		was := here()
		if err := e.once(); err != nil {
			t.Fatalf("a look: %v\nafter %s", err, strings.Join(told, "; "))
		}
		now := here()
		for p, c := range was {
			if !revs[c] && !slices.Contains(slices.Collect(maps.Values(now)), c) {
				fail("lost", "%s: %q", p, c)
			}
		}
		for ; seen < len(e.plane.published); seen++ {
			sent := e.plane.sentFiles(t, seen)
			if e.plane.published[seen].commit != e.personal.Head.GitCommit {
				continue
			}
			for p, c := range sent {
				if by := over[c]; by != "" {
					fail("again", "%s: %q, which was %s there", p, c, by)
				}
				if waited[c] {
					fail("unasked", "%s: %q", p, c)
				}
				revs[c] = true
			}
			for p := range head {
				if q := find(now, p); find(sent, p) == "" && q != "" {
					fail("alone", "%s goes as removed, and %s is here: %q", p, q, now[q])
				}
			}
			head = sent
		}
		l := e.ledger(e.personal)
		sums := map[string]string{}
		for p, c := range now {
			sums[sha256Hex([]byte(c))] = c
			if l.Held[p] {
				waited[c] = true
			}
		}
		for _, c := range l.Conflicts {
			if now, ok := sums[c.Mine]; ok {
				waited[now] = true
			}
		}
	}
	publish := func(files map[string]string) {
		for _, c := range files {
			revs[c] = true
		}
		e.plane.publish(e.personal, files)
		head = files
	}
	recase := func(p, to string) {
		at := e.path("personal/" + p)
		if err := os.Rename(at, at+".between"); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(at+".between", filepath.Join(filepath.Dir(at), to)); err != nil {
			t.Fatal(err)
		}
	}
	dirHere := func() string {
		for _, n := range names(t, e.path("personal")) {
			if strings.EqualFold(n, "dir") {
				return n
			}
		}
		return ""
	}
	for range 4 + rnd.IntN(7) {
		mine := here()
		v := find(mine, "dir/v.md")
		switch act := rnd.IntN(16); {
		case act < 3:
			dir := dirHere()
			if dir == "" {
				continue
			}
			to := []string{"dir", "Dir", "DIR"}[rnd.IntN(3)]
			recase(dir, to)
			told = append(told, dir+" to "+to)
		case act < 5 && v != "":
			to := []string{"v.md", "V.md"}[rnd.IntN(2)]
			recase(v, to)
			told = append(told, v+" to "+to)
		case act == 5:
			at := v
			if at == "" {
				dir := dirHere()
				if dir == "" {
					dir = "dir"
				}
				at = dir + "/v.md"
			}
			c := next("mine")
			e.write("personal/"+at, c)
			told = append(told, fmt.Sprintf("%s is %q", at, c))
		case act == 6 && v != "":
			e.remove("personal/" + v)
			told = append(told, "rm "+v)
		case act < 9:
			files := maps.Clone(head)
			p := find(files, "dir/v.md")
			if p == "" {
				p = "dir/v.md"
				if k := find(files, "dir/k.md"); k != "" {
					p = path.Dir(k) + "/v.md"
				}
			} else {
				over[files[p]] = "replaced"
			}
			files[p] = next("theirs")
			touched = true
			publish(files)
			told = append(told, fmt.Sprintf("there %s is %q", p, files[p]))
		case act < 11:
			files := maps.Clone(head)
			p := find(files, "dir/v.md")
			if p == "" {
				continue
			}
			over[files[p]] = "removed"
			delete(files, p)
			touched = true
			publish(files)
			told = append(told, "there rm "+p)
		case act == 11:
			files := maps.Clone(head)
			p := find(files, "dir/k.md")
			if p == "" {
				continue
			}
			over[files[p]] = "replaced"
			files[p] = next("theirs")
			publish(files)
			told = append(told, fmt.Sprintf("there %s is %q", p, files[p]))
		case act == 12:
			e.syncer = e.newSyncer()
			told = append(told, "started anew")
		default:
			told = append(told, "look")
			look()
		}
		if failed {
			return
		}
	}
	told = append(told, "5 looks")
	for range 5 {
		look()
	}
	if failed {
		return
	}
	mine, l := here(), e.ledger(e.personal)
	for _, p := range []string{"dir/h.md", "dir/k.md", "dir/v.md", "a.md"} {
		a, b := find(mine, p), find(head, p)
		if a == b && mine[a] == head[b] {
			continue
		}
		said := false
		for _, q := range []string{a, b} {
			_, conflicting := l.Conflicts[q]
			said = said || q != "" && (conflicting || l.Held[q] || l.Why[q] != "")
		}
		if !said {
			fail("silent", "%q is %q here and %q is %q in the head: conflicts %v, held %v, why %v", a, mine[a], b, head[b], l.Conflicts, l.Held, l.Why)
		}
	}
	if !touched {
		if v := find(mine, "dir/v.md"); v != "" && l.Held[v] {
			fail("too much", "%s is held", v)
		}
		if p := find(l.sumsOfConflicts(), "dir/v.md"); p != "" {
			fail("too much", "%s is in conflict", p)
		}
	}
	t.Logf("%s => head %q here %q conflicts %d held %v", strings.Join(told, "; "), head, mine, len(l.Conflicts), slices.Sorted(maps.Keys(l.Held)))
}

func (l ledger) sumsOfConflicts() map[string]string {
	out := map[string]string{}
	for p, c := range l.Conflicts {
		out[p] = c.Mine
	}
	return out
}
