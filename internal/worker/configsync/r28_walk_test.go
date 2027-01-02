//go:build darwin || linux

package configsync

import (
	"context"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// walker is a scope in which two files wait from the start, h.md (SECRET1) and d/h.md
// (SECRET2), and what the user, another PC, the Worker and its commands do there. It keeps
// where the two are, and whether a command named the place: they go out only then (review
// round 22).
type walker struct {
	*env
	r   *rand.Rand
	log []string
	// allowed: a command let go of the name the file had then, or answered for it.
	// conflicted: the file was in conflict with one of the revision, at its name. The user is
	// shown that, and its rules are others: under another case it is a new file (ADR-037,
	// limit 39), and the path it was moved from is removed (item 20).
	allowed, conflicted map[string]bool
	deleted             string // one of them, by its user
	n                   int
}

var secrets = []string{"SECRET1", "SECRET2"}

func newWalker(t *testing.T, r *rand.Rand, base map[string]string) *walker {
	w := &walker{env: newEnv(t), r: r, allowed: map[string]bool{}, conflicted: map[string]bool{}}
	w.plane.scopes = []*Scope{w.personal}
	w.write("personal/h.md", "SECRET1\n")
	w.write("personal/d/h.md", "SECRET2\n")
	w.plane.publish(w.personal, base)
	w.looks(2)
	t.Cleanup(func() {
		for _, d := range []string{"d", "D"} {
			_ = os.Chmod(w.path("personal/"+d), 0o755)
		}
		if t.Failed() {
			t.Log("\n" + strings.Join(w.log, "\n"))
		}
	})
	return w
}

func (w *walker) say(f string, a ...any) { w.log = append(w.log, fmt.Sprintf(f, a...)) }

// open has every directory listable while do runs.
func (w *walker) open(do func()) {
	modes := map[string]fs.FileMode{}
	for _, d := range []string{"d", "D"} {
		at := w.path("personal/" + d)
		if info, err := os.Lstat(at); err == nil && info.IsDir() && info.Mode().Perm() != 0o755 {
			modes[at] = info.Mode().Perm()
			_ = os.Chmod(at, 0o755)
		}
	}
	do()
	for at, m := range modes {
		_ = os.Chmod(at, m)
	}
}

// at are the names in the scope of what holds the text.
func (w *walker) at(text string) (out []string) {
	w.open(func() {
		for p, holds := range filesBelow(w.t, w.path("personal")) {
			if strings.Contains(holds, text) && !strings.HasPrefix(p, ".aeos") {
				out = append(out, p)
			}
		}
	})
	slices.Sort(out)
	return out
}

func (w *walker) move(from, to string) {
	if l := w.ledger(w.personal); l.Files[to] != "" && !l.Unplaced[to] {
		return // whatever is put at a name of the scope is an edit of that file, and goes out
	}
	w.open(func() {
		if _, err := os.Lstat(w.path("personal/" + to)); err == nil {
			return // what is replaced so is gone by its user's hand
		}
		_ = os.MkdirAll(filepath.Dir(w.path("personal/"+to)), 0o755)
		if err := os.Rename(w.path("personal/"+from), w.path("personal/"+to)); err == nil {
			w.say("mv %s %s", from, to)
		}
	})
}

// look looks once, and stops at the step at (0: nowhere). What the record says then is
// judged: of the revision no file is at a name that is held, and each file that was not
// put in place is shown by the look that came to its end.
func (w *walker) look(at int) {
	w.t.Helper()
	calls, ended := 0, false
	if at > 0 {
		hit := func(string, string) error {
			if calls++; calls == at {
				panic(crash{})
			}
			return nil
		}
		w.syncer.fault, w.syncer.observe = hit, hit
	}
	w.stoppable(func() {
		err := w.once()
		if ended = err == nil; !ended {
			w.say("  (%v)", err)
		}
	})
	w.syncer.fault, w.syncer.observe = nil, nil
	w.judge(ended && !w.journalLeft(w.personal))
}

func (w *walker) judge(ended bool) {
	w.t.Helper()
	l := w.ledger(w.personal)
	w.say("look, to its end %v: held %v conflicts %v uncertain %v unplaced %v files %v why %v published %d", ended, inOrder(l.Held), inOrder(keys(l.Conflicts)), inOrder(l.waiting()), inOrder(l.Unplaced), inOrder(keys(l.Files)), l.Why, len(w.plane.published))
	w.recordIsRight(l, ended)
	for p := range l.Conflicts {
		if _, platform := l.Files[p]; platform {
			for _, text := range append([]string{"Q!"}, secrets...) {
				w.conflicted[text] = w.conflicted[text] || slices.Contains(w.at(text), p)
			}
		}
	}
}

// recordIsRight is what every record of these tests says of names that are held, and of
// files that are not in place.
func (e *env) recordIsRight(l ledger, looked bool) {
	e.t.Helper()
	st := e.statusOf(e.personal)
	shown := func(p string) bool {
		_, conflicting := listed(st.Conflicts, p)
		return conflicting || st.Unsynced[p] != "" || l.waits(p)
	}
	for p := range l.Held {
		_, platform := l.Files[p]
		_, conflicting := l.Conflicts[p]
		if platform && !l.Unplaced[p] && !conflicting && !l.marks(p) {
			e.t.Errorf("%s is held, and the revision's file is in place there", p)
		}
		if !shown(p) {
			e.t.Errorf("%s is held, and the status does not show it", p)
		}
	}
	for p := range l.Unplaced {
		if looked && !shown(p) {
			e.t.Errorf("the file of the revision at %s is not in place, and the status does not say so", p)
		}
	}
}

func inOrder(m map[string]bool) []string {
	out := []string{}
	for p := range m {
		out = append(out, p)
	}
	slices.Sort(out)
	return out
}

// grants has what is at one of paths, or below it, go out from now on.
func (w *walker) grants(paths []string) {
	for _, text := range secrets {
		for _, at := range w.at(text) {
			for _, p := range paths {
				if p = strings.TrimSuffix(p, "/"); at == p || strings.HasPrefix(at, p+"/") {
					w.allowed[text] = true
				}
			}
		}
	}
}

// add is 'config add' of the names, of all for none.
func (w *walker) add(names ...string) {
	w.t.Helper()
	shown := w.statusOf(w.personal).Unsynced
	a, err := Add(context.Background(), w.stateDir, names, names == nil)
	w.say("add %v: %v, %v", names, a.Paths, err)
	w.grants(a.Paths)
	for _, p := range a.Paths {
		if names == nil && shown[strings.TrimSuffix(p, "/")] == "" {
			w.t.Errorf("add --all let go of %s, which the status did not show", p)
		}
	}
	w.recordIsRight(w.ledger(w.personal), false)
}

func (w *walker) resolve(p string, mine bool) {
	if !mine {
		for _, text := range append([]string{"Q!"}, secrets...) {
			if slices.Contains(w.at(text), p) {
				return // its user would give it away
			}
		}
	}
	err := Resolve(context.Background(), w.stateDir, p, mine)
	w.say("resolve %s, mine %v: %v", p, mine, err)
	if err == nil && mine {
		w.grants([]string{p})
	}
	w.recordIsRight(w.ledger(w.personal), false)
}

// ends has everything be seen, and what kept the two files from going out be gone: the
// files of the revision at their names.
func (w *walker) ends() {
	w.t.Helper()
	for _, d := range []string{"d", "D"} {
		_ = os.Chmod(w.path("personal/"+d), 0o755)
	}
	w.say("all can be listed")
	for range 3 {
		w.look(0)
	}
	for _, p := range []string{"h.md", "H.md", "d/h.md", "d/H.md", "D/h.md"} {
		if b, err := os.ReadFile(w.path("personal/" + p)); err == nil && !strings.Contains(string(b), "SECRET") && !strings.Contains(string(b), "Q!") {
			_ = os.Remove(w.path("personal/" + p))
			w.say("rm %s", p)
		}
	}
	for range 5 {
		w.look(0)
	}
	for _, text := range secrets {
		at := w.sentWith(text)
		switch {
		case at == nil || w.allowed[text]:
		case w.conflicted[text]:
			w.t.Logf("%s is published at %v, and was in conflict (ADR-037, limit 39)\n%s", text, at, strings.Join(w.log, "\n"))
		default:
			w.t.Errorf("%s is published at %v, and nobody asked", text, at)
		}
		if at == nil && text != w.deleted && !w.isSomewhere(text) {
			w.t.Errorf("%s is nowhere", text)
		}
	}
}

func (w *walker) isSomewhere(text string) bool {
	for _, holds := range filesBelow(w.t, w.path("personal")) {
		if strings.Contains(holds, text) {
			return true
		}
	}
	return false
}

// step is one of what can happen, by chance.
func (w *walker) step() {
	w.t.Helper()
	r := w.r
	pick := func(of ...string) string { return of[r.IntN(len(of))] }
	secret := func() (text string, cases []string) {
		if r.IntN(3) == 0 {
			return "SECRET1", []string{"h.md", "H.md"}
		}
		return "SECRET2", []string{"d/h.md", "D/h.md", "d/H.md", "D/H.md"}
	}
	switch k := r.IntN(24); {
	case k < 3: // what waits has its name in another case
		text, cases := secret()
		if at := w.at(text); len(at) > 0 {
			w.move(at[0], pick(cases...))
		}
	case k < 5:
		d, m := pick("d", "D"), []fs.FileMode{0o300, 0o755}[r.IntN(2)]
		if err := os.Chmod(w.path("personal/"+d), m); err == nil {
			w.say("chmod %o %s", m, d)
		}
	case k == 5: // a file of the scope is moved, also to where something waited
		if at := w.at("Q!"); len(at) == 1 {
			w.move(at[0], pick("q.md", "h.md", "d/h.md", "n.md"))
		}
	case k == 6:
		of := inOrder(keys(w.ledger(w.personal).Files))
		if len(of) == 0 {
			return
		}
		p := of[r.IntN(len(of))]
		w.open(func() {
			b, err := os.ReadFile(w.path("personal/" + p))
			if err != nil || strings.Contains(string(b), "SECRET") {
				return
			}
			w.n++
			if os.WriteFile(w.path("personal/"+p), fmt.Appendf(b, "edit%d\n", w.n), 0o644) == nil {
				w.say("edit %s", p)
			}
		})
	case k == 7:
		if p := pick("h.md", "d/h.md", "z.md", "H.md"); w.ledger(w.personal).Files[p] != "" {
			w.open(func() {
				if b, err := os.ReadFile(w.path("personal/" + p)); err == nil && !strings.Contains(string(b), "SECRET") && !strings.Contains(string(b), "Q!") {
					_ = os.Remove(w.path("personal/" + p))
					w.say("rm %s", p)
				}
			})
		}
	case k < 11: // the other PC
		w.n++
		files := map[string]string{"z.md": fmt.Sprintf("z%d\n", w.n)}
		if r.IntN(4) > 0 {
			files["q.md"] = "Q!\n"
		}
		if r.IntN(2) == 0 {
			files[pick("h.md", "H.md")] = fmt.Sprintf("peer%d\n", w.n)
		}
		if r.IntN(3) > 0 {
			files[pick("d/h.md", "d/h.md", "d/H.md", "D/h.md")] = fmt.Sprintf("peer%d\n", w.n)
		}
		w.plane.publish(w.personal, files)
		w.say("revision %q", files)
	case k < 16:
		at := 0
		if r.IntN(4) == 0 {
			at = 1 + r.IntN(90)
		}
		w.look(at)
	case k == 16:
		w.restart()
		w.say("restart")
	case k == 17:
		if held := inOrder(w.ledger(w.personal).Held); r.IntN(2) == 0 && len(held) > 0 {
			w.add(held[r.IntN(len(held))])
		} else {
			w.add()
		}
	case k < 20:
		l := w.ledger(w.personal)
		if of := slices.Concat(inOrder(keys(l.Conflicts)), inOrder(l.waiting()), inOrder(l.Held)); len(of) > 0 {
			w.resolve(of[r.IntN(len(of))], r.IntN(2) == 0)
		}
	case k == 20: // what waits is saved, as an editor does
		text, _ := secret()
		// (Saved so before a look found its second name to be one, that is a copy, as with cp:
		// a new file.)
		if at := w.at(text); len(at) == 1 || len(at) > 1 && w.ledger(w.personal).Held["l"+text+".md"] {
			w.n++
			w.open(func() { saveByRename(w.t, w.path("personal/"+at[0]), fmt.Sprintf("%s saved %d\n", text, w.n)) })
			w.say("save %s", at[0])
		}
	case k < 23: // a new file beside it, in another case
		_, cases := secret()
		p := pick(cases...)
		w.open(func() {
			if _, err := os.Lstat(w.path("personal/" + p)); err != nil {
				w.n++
				w.write("personal/"+p, fmt.Sprintf("new%d\n", w.n))
				w.say("new %s", p)
			}
		})
	default:
		text, _ := secret()
		if at := w.at(text); len(at) == 1 {
			w.open(func() {
				if os.Link(w.path("personal/"+at[0]), w.path("personal/l"+text+".md")) == nil {
					w.say("ln %s l%s.md", at[0], text)
				}
			})
		}
	}
}

// Walks of random steps, stops included, over names that differ in case only and
// directories that cannot be listed. AEOS_WALKS is how many, AEOS_WALK the first.
func TestWhatWaitsOnAWalk(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	from, count := rand.Uint64()>>16, 24
	if v, err := strconv.ParseUint(os.Getenv("AEOS_WALK"), 10, 64); err == nil {
		from = v
	}
	if v, err := strconv.Atoi(os.Getenv("AEOS_WALKS")); err == nil {
		count = v
	}
	t.Logf("walks %d to %d", from, from+uint64(count)-1)
	for walk := from; walk < from+uint64(count); walk++ {
		t.Run(strconv.FormatUint(walk, 10), func(t *testing.T) {
			t.Parallel()
			walk28(t, walk)
		})
	}
}

// Walks 200950849649550 and 200950849649714, without the steps they do not need: the look that finds what waits
// at another case of a name, in a directory that nobody could list before, does not put the revision's file there. The
// status names that file at once, and not a look later.
func TestWhatIsNotPutIsShownAtOnce(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	caseCounts(t)
	for _, c := range []struct{ steps, p, by string }{
		{"mv d/h.md D/h.md, shut D, mv D/h.md d/h.md, rev H.md d/h.md q.md, ln d/h.md l.md, look, look, mv d/h.md d/H.md, rev D/h.md q.md, open D, look", "D/h.md", "d/H.md"},
		{"mv d/h.md D/h.md, shut D, ln D/h.md l.md, mv D/h.md d/H.md, rev d/H.md, look, look, mv d/H.md D/h.md, rev d/h.md h.md q.md, open D, look", "d/h.md", "D/h.md"},
	} {
		r := &row23{env: newEnv(t)}
		r.plane.scopes = []*Scope{r.personal}
		r.wr("h.md", "SECRET1\n")
		r.wr("d/h.md", "SECRET2\n")
		r.peer("q.md", "Q\n")
		r.looks(2)
		r.mkdir("D")
		for i, step := range strings.Split(c.steps, ", ") {
			switch f := strings.Fields(step); f[0] {
			case "mv":
				r.mv(f[1], f[2])
			case "ln":
				must23(t, os.Link(r.path("personal/"+f[1]), r.path("personal/"+f[2])))
			case "shut":
				r.sh(f[1], 0o300)
			case "open":
				r.sh(f[1], 0o755)
			case "rev":
				var files []string
				for _, p := range f[1:] {
					files = append(files, p, fmt.Sprintf("PEER%d\n", i))
				}
				r.peer(files...)
			default:
				r.looks(1)
			}
		}
		st := r.statusOf(r.personal)
		if by := st.NotPut[c.p]; by != c.by || st.Unsynced[c.p] != whyUnsafe {
			t.Errorf("%s: %q keeps %s out; %s", c.steps, by, c.p, r.statusLines())
		}
		here := filesBelow(t, r.path("personal"))
		if _, put := here[c.p]; put || r.sentWith("SECRET") != nil {
			t.Errorf("%s: %v; %v", c.steps, here, r.sentWith("SECRET"))
		}
	}
}

// Where a command has said that a name waits, the status says that until a look comes by, though the revision's file of
// that name is not put (walk 1119): it is a file of the user's that waits, not one that nobody can read.
func TestWhatACommandHeldIsShownAsHeld(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	r.wr("h.md", "SECRET1\n")
	r.wr("w.md", "SECRET2\n")
	r.peer("q.md", "Q\n")
	r.looks(2)
	r.peer("q.md", "Q\n", "H.md", "PEER\n")
	r.looks(2)
	r.mv("h.md", "H.md")
	r.cmd("add", "w.md")
	l, st := r.ledger(r.personal), r.statusOf(r.personal)
	if !l.Held["H.md"] || !l.Unplaced["H.md"] || l.Why["H.md"] != "" || st.NotPut["H.md"] != "h.md" {
		t.Fatalf("the test does not run what it names: %s", r.statusLines())
	}
	if why := st.Unsynced["H.md"]; why != whyHeld {
		t.Errorf("H.md is shown as %q; %s", why, r.statusLines())
	}
}

// walk28 is the walk of that number.
func walk28(t *testing.T, walk uint64) {
	r := rand.New(rand.NewPCG(walk, 22))
	w := newWalker(t, r, map[string]string{"z.md": "z\n", "q.md": "Q!\n"})
	if walk%4 == 2 { // what waits is where nobody can look: by chance alone that is rare
		w.move("d/h.md", "D/h.md")
		if err := os.Chmod(w.path("personal/D"), 0o300); err != nil {
			t.Fatal(err)
		}
		w.say("chmod 300 D")
	}
	for range 14 + r.IntN(14) {
		w.step()
	}
	w.ends()
}
