//go:build darwin || linux

package configsync

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Walks of random steps over names that differ in case only: files, directories, files
// that are no text, directories nobody can list, looks that stop or fail or cannot write
// their record, other PCs, and the commands (review round 23). The steps are data, so that
// a walk that fails is made shorter.
//
// What is judged is said here in its own words, from the disk, the revisions that were
// published, the status and the bytes of the record, with nothing of the Worker's rules:
//
//   - A text waits from the time the Worker said so of the place it was at (or it was there
//     before the Worker), wherever its user moves it among the names that are equal but for
//     their case. It goes out only after a command that named the place it had then, or
//     after its user put it over a file of the revision; and there is one exception, by its
//     name (aWhollyDifferentName). An edit of a file that the revision has is no such text.
//   - A command that says that a file goes out does not leave it held.
//   - What a command for everything lets go of was shown before.
//   - Nothing of a revision is put in a directory that waits, whatever its case.
//   - No name is both said to wait and to be the revision's file in place.
//   - What waits is shown. What a revision has is here, or its name is shown.
//   - No text is lost, and no file goes from the other PCs because it was moved to where
//     it waits.
//   - Commands that there are bring the user out of whatever came of it.
type step29 struct {
	do   string
	a, b string
	n    int
}

func (s step29) String() string {
	return strings.TrimRight(fmt.Sprintf("%s %s %s %d", s.do, s.a, s.b, s.n), " 0")
}

var (
	names29 = [][]string{{"h.md", "H.md"}, {"d/h.md", "D/h.md", "d/H.md", "D/H.md"}, {"k.md", "K.md"}, {"d/k.md", "D/k.md", "d/K.md"}, {"m/s.md", "M/s.md", "m/S.md"}}
	all29   = slices.Concat(names29...)
	// what waits from the start, and what its user writes over a file of the revision
	texts29 = []string{"S1!", "S2!", "E1!", "E2!", "S3!"}
	dirs29  = []string{"d", "D", "m", "M"}
)

func steps29(r *rand.Rand) []step29 {
	var out []step29
	is := func(do, a, b string, n int) { out = append(out, step29{do, a, b, n}) }
	of := func(from []string) string { return from[r.IntN(len(from))] }
	content := func() string { return of([]string{"new", "new", "bin", "bin", "same1", "same2"}) }
	is("start", of([]string{"m", "", ""}), "", 0)
	if r.IntN(2) == 0 { // a removal that meets an edit
		is("edit", "", "", r.IntN(2))
		is("peer", "", "without k", r.IntN(1<<20))
		is("look", "", "", 0)
	}
	for range 14 + r.IntN(16) {
		g := r.IntN(len(names29))
		switch k := r.IntN(50); {
		case k < 8: // and what comes after a move: something else at the old name, a command that names it
			is("mv", texts29[g], of(names29[g]), 0)
			if r.IntN(2) == 0 {
				is("fill", of([]string{"file", "file", "directory"}), content(), 0)
			}
			if r.IntN(3) == 0 {
				is(of([]string{"add", "mine", "theirs"}), "that", "", 0)
			}
		case k < 10:
			is("mvdir", of(dirs29), "", 0)
		case k < 12:
			is("mv", "Q!", of(all29), 0)
			if r.IntN(3) == 0 {
				is("save", "Q!", "by rename", 0)
			}
		case k < 17:
			is("put", of(all29), content(), 0)
		case k < 19:
			is("mkdir", of(all29), of([]string{"", "new"}), 0)
		case k < 21:
			is("rm", of(all29), "", 0)
		case k < 23:
			is("chmod", of(dirs29), "", []int{0o300, 0, 0o755}[r.IntN(3)])
		case k < 25:
			is("chmod", of(dirs29), "", []int{0o300, 0o300, 0o755}[r.IntN(3)])
		case k < 26:
			is("edit", "", "", r.IntN(2))
		case k < 27:
			is("save", of(texts29), of([]string{"in place", "by rename"}), 0)
		case k < 28:
			is("ln", of(texts29), "", 0)
		case k < 33:
			is("peer", "", of([]string{"", "", "without k", "with x"}), r.IntN(1<<20))
		case k < 40:
			is("look", "", "", 0)
		case k < 41:
			is("look", "stops", "", 1+r.IntN(90))
		case k < 42:
			is("look", "fails", "", 1+r.IntN(90))
		case k < 44:
			is("look", "cannot write", "", 1+r.IntN(60))
		case k < 45:
			is("restart", "", "", 0)
		case k < 46:
			is("add", "all", "", 0)
		case k < 48:
			is("add", "", "", r.IntN(60))
		case k < 49:
			is("mine", "", "", r.IntN(60))
		default:
			is("theirs", "", "", r.IntN(60))
		}
	}
	return out
}

type walk29 struct {
	*env
	log   []string
	found []string // what is wrong, each with its kind first
	waits map[string]bool
	free  map[string]bool
	gone  map[string]bool
	whole map[string]bool // waits by the name of a directory nobody listed
	n     int
	sent  int
	that  string            // the name something was moved from last
	near  map[string]string // what let go of another case of the name a text had
	links map[string]string // a second name its user gave a text, that no look has seen beside the first
	other map[string]string // aWhollyDifferentName, for the look that runs
	told  string            // a path of which --mine has just said that it goes out
	news  bool              // another PC published, and no look has ended since
	rev   map[string]string // what the other PCs have
	safe  map[string]bool   // contents that were in a revision, or that the user gave away
	// Q! : seen in place by the look before, moved from there, and a look has written that
	seen, moved, said bool
	anew              bool            // Q! was seen in place, and is another file since: saved by a rename
	asked             map[string]bool // ordinary files that wait for a command
	counts            map[string]int
}

func (w *walk29) say(f string, a ...any) { w.log = append(w.log, fmt.Sprintf(f, a...)) }
func (w *walk29) wrong(kind, f string, a ...any) {
	line := kind + ": " + fmt.Sprintf(f, a...)
	if !slices.Contains(w.found, line) {
		w.found = append(w.found, line)
		w.say("*** %s", line)
	}
}

// aWhollyDifferentName is the one exception: a text that waits is at no name of its class any
// more, but at one that no look has seen beside it. The Worker takes a file that is gone from
// its name and is there by a wholly different one for a removal and a new file (ADR-016,
// decision 2, lines 21 and 22), and so it goes out, by that name and in that look; no word of
// the record and nothing the Worker saw tells the two apart. After it the text is what the
// status says of it, as any other. (Here only a second name (ln) is of no class.) ADR-037,
// limit 41: owner decision 38 accepts a waiting file that gets such a name, for a time.
func (w *walk29) aWhollyDifferentName() (names map[string]string) {
	names = map[string]string{}
	for text, name := range w.links {
		if slices.Equal(w.at(text), []string{name}) {
			names[text] = name
		}
	}
	return names
}

type record29 struct {
	Held      map[string]bool            `json:"held"`
	Files     map[string]string          `json:"files"`
	Unplaced  map[string]bool            `json:"unplaced"`
	Conflicts map[string]json.RawMessage `json:"conflicts"`
	Uncertain map[string]json.RawMessage `json:"uncertain"`
}

func (r record29) emptyWhenMarked(p string) bool {
	var is struct {
		Mine *string `json:"mine"`
	}
	raw, marked := r.Uncertain[p]
	return marked && json.Unmarshal(raw, &is) == nil && (is.Mine == nil || *is.Mine == "")
}

func (w *walk29) record() (r record29) {
	raw, err := os.ReadFile(filepath.Join(w.stateDir, "config", w.personal.ID, "state.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return r // no look yet
	}
	if err == nil {
		err = json.Unmarshal(raw, &r)
	}
	if err != nil {
		w.t.Fatal(err)
	}
	return r
}

func (w *walk29) inPlace(p string) bool {
	r := w.record()
	return r.Files[p] != "" && !r.Unplaced[p]
}

// bothChanged: p is a file of the scope, and in conflict because it was changed here and
// there. That is no word for its name in another case (ADR-037, review round 23): a file that
// gets such a name waits for the rules of a revision (path.case_conflict), and its removal is
// that of item 20 there.
func (w *walk29) bothChanged(p string) bool {
	r := w.record()
	var c struct {
		Base string `json:"base"`
	}
	raw, conflicting := r.Conflicts[p]
	if conflicting {
		if err := json.Unmarshal(raw, &c); err != nil {
			w.t.Fatal(err)
		}
	}
	return conflicting && r.Files[p] != "" && c.Base != ""
}

func (w *walk29) open(do func()) {
	was := map[string]fs.FileMode{}
	for _, d := range dirs29 {
		if info, err := os.Lstat(w.path("personal/" + d)); err == nil && info.IsDir() && info.Mode().Perm() != 0o755 {
			was[d] = info.Mode().Perm()
			_ = os.Chmod(w.path("personal/"+d), 0o755)
		}
	}
	do()
	for d, m := range was {
		_ = os.Chmod(w.path("personal/"+d), m)
	}
}

func (w *walk29) disk() (out map[string]string) {
	w.open(func() { out = filesBelow(w.t, w.path("personal")) })
	return out
}

func own29(p string) bool { return strings.HasPrefix(p, ".aeos") }

func (w *walk29) at(text string) (out []string) {
	for p, holds := range w.disk() {
		if strings.Contains(holds, text) && !own29(p) {
			out = append(out, p)
		}
	}
	slices.Sort(out)
	return out
}

func (w *walk29) shut(p string) bool { // nobody can list the directory p is in
	for _, d := range dirs29 {
		if strings.HasPrefix(p, d+"/") {
			info, err := os.Lstat(w.path("personal/" + d))
			return err == nil && info.Mode().Perm()&0o400 == 0
		}
	}
	return false
}

func ofUser29(holds string) bool {
	return slices.ContainsFunc(append([]string{"Q!"}, texts29...), func(t string) bool { return strings.Contains(holds, t) })
}

// shown are the names the status gives as waiting for the user, and all it names.
func (w *walk29) shown() (waits, named map[string]bool) {
	waits, named = map[string]bool{}, map[string]bool{}
	st := w.statusOf(w.personal)
	for _, c := range st.Conflicts {
		waits[c.Path], named[c.Path] = true, true
	}
	for _, c := range st.Uncertain {
		waits[c.Path], named[c.Path] = true, true
	}
	for p, why := range st.Unsynced {
		if named[p] = true; why == "held" {
			waits[p] = true
		}
	}
	return waits, named
}

// upTo are p and the directories it is in.
func upTo(p string) []string {
	out := []string{p}
	for d := filepath.Dir(p); d != "."; d = filepath.Dir(d) {
		out = append(out, d)
	}
	return out
}

func (w *walk29) judge(ended bool) {
	w.t.Helper()
	waits, named := w.shown()
	for i := w.sent; i < len(w.plane.published); i++ {
		files := w.plane.sentFiles(w.t, i)
		for _, c := range files {
			w.safe[c] = true
		}
		w.say("  published %q", files)
		for _, text := range texts29 {
			for p, c := range files {
				if strings.Contains(c, text) && w.waits[text] && !w.free[text] && w.other[text] != p && w.rev[p] != c { // (what the revision had at that very name is no new sending)
					w.wrong("published"+w.near[text], "%s at %s", text, p)
				}
			}
		}
		sees := slices.ContainsFunc(w.at("Q!"), func(p string) bool { return !w.shut(p) }) // else it is as if it had gone from here
		if at := w.at("Q!"); len(at) > 0 && w.record().Conflicts[at[0]] != nil {
			sees = false // another PC has a file there: ADR-037, item 20
		}
		if w.moved && sees && !w.free["Q!"] && !w.gone["Q!"] && !slices.ContainsFunc(slices.Collect(maps.Values(files)), func(c string) bool { return strings.Contains(c, "Q!") }) && strings.Contains(w.rev["q.md"], "Q!") {
			w.wrong("removed", "q.md went from the other PCs, and is at %v", w.at("Q!"))
		}
		w.rev = files
	}
	w.sent = len(w.plane.published)
	rec := w.record()
	for p, held := range rec.Held {
		_, conflicting := rec.Conflicts[p]
		_, marked := rec.Uncertain[p]
		dir := false // then that is what waits there, and the revision's file is gone
		w.open(func() {
			info, err := os.Lstat(w.path("personal/" + p))
			dir = err == nil && info.IsDir()
		})
		if held && rec.Files[p] != "" && !rec.Unplaced[p] && !conflicting && !marked && !dir {
			w.wrong("both", "%s waits, and is the revision's file in place", p)
		}
		if held && !named[p] {
			w.wrong("not shown", "%s waits", p)
		}
	}
	if w.told != "" && ended {
		if _, conflicting := rec.Conflicts[w.told]; rec.Held[w.told] && !conflicting {
			w.wrong("not told", "%s is held, and --mine said that it goes out", w.told)
		}
		w.told = ""
	}
	if ended {
		w.news = false
		for text := range w.other {
			w.waits[text] = false
			w.counts["a file that waited has a wholly different name"]++
			delete(w.links, text)
		}
	}
	on := w.disk()
	lower := map[string]bool{}
	for p := range waits {
		lower[strings.ToLower(p)] = true
	}
	for _, text := range append([]string{"Q!"}, texts29...) {
		for _, p := range w.at(text) {
			hit := slices.ContainsFunc(upTo(p), func(d string) bool { return waits[d] })
			// Changed here and there, and the revision has it: a file of the scope in conflict.
			// Renamed by its user, it goes when the old name is resolved, as any that is.
			if both := strings.HasPrefix(text, "E") && w.rev[p] != "" && !rec.Held[p] && rec.Uncertain[p] == nil; both {
				w.waits[text] = w.waits[text] && !ended
			} else if hit && !w.free[text] && text != "Q!" {
				w.waits[text] = true
			}
			if hit && w.whole[text] && waits[p] {
				w.whole[text] = false // listed: it waits by its own name now
			}
			if w.rev[p] == on[p] && !rec.Held[p] {
				continue // the file of the revision, which --theirs put back beside what waits
			}
			if ended && w.waits[text] && !w.free[text] && !w.shut(p) && !slices.ContainsFunc(upTo(p), func(d string) bool { return named[d] || lower[strings.ToLower(d)] }) {
				w.wrong("not shown", "%s is at %s, waits, and nothing says so", text, p)
			}
		}
	}
	if ended {
		for text, name := range w.links {
			if slices.ContainsFunc(w.at(text), func(p string) bool { return p != name && !w.shut(p) }) {
				delete(w.links, text)
			}
		}
		for p, holds := range on {
			if !ofUser29(holds) && strings.Contains(holds, "new") && waits[p] && !w.asked[p] {
				w.asked[p] = true
				w.counts["asked: a new file"]++
			}
		}
		for p := range w.rev {
			if _, any := on[p]; !any && named[p] && !w.shut(p) && !w.asked["the other PC's "+p] {
				w.asked["the other PC's "+p] = true
				w.counts["another PC's file is not put"]++
			}
		}
	}
}

func (w *walk29) look(how string, n int) {
	w.t.Helper()
	w.other = w.aWhollyDifferentName()
	defer func() { w.other = nil }()
	calls, hit := 0, false
	records := filepath.Join(w.stateDir, "config", w.personal.ID)
	if how != "" {
		at := func(string, string) error {
			if calls++; calls != n {
				return nil
			}
			switch hit = true; how {
			case "stops":
				panic(crash{})
			case "fails":
				return errors.New("the disk said no")
			}
			return os.Chmod(records, 0o500)
		}
		w.syncer.fault, w.syncer.observe = at, at
	}
	before := w.disk()
	inQ := strings.Contains(before["q.md"], "Q!")
	ended, stopped := false, true
	w.stoppable(func() {
		err := w.once()
		if ended, stopped = err == nil && !hit, false; err != nil {
			w.say("  (%v)", strings.ReplaceAll(err.Error(), w.syncDir, ""))
		}
	})
	_ = os.Chmod(records, 0o700)
	w.syncer.fault, w.syncer.observe = nil, nil
	ended = ended && !w.journalLeft(w.personal)
	now := w.record()
	w.say("look %s %d, to its end %v: held %v conflicts %v uncertain %v unplaced %v files %v status %v", how, n, ended, now.Held, inOrder(keys(now.Conflicts)), inOrder(keys(now.Uncertain)), inOrder(now.Unplaced), inOrder(keys(now.Files)), w.statusOf(w.personal).Unsynced)
	// Nothing of a revision is put in a directory that waits as a whole, before the record
	// says of each file in it that it waits: also where the look stopped in between.
	after := w.disk()
	for _, text := range texts29 {
		if !w.waits[text] || w.free[text] || !w.whole[text] {
			continue
		}
		for _, at := range w.at(text) {
			if now.Held[at] || now.Conflicts[at] != nil || now.Uncertain[at] != nil {
				continue
			}
			dir := strings.ToLower(filepath.Dir(at))
			for p := range after {
				if _, was := before[p]; !was && !own29(p) && strings.HasPrefix(strings.ToLower(p), dir+"/") {
					kind := "put below"
					if w.shut(p) {
						kind = "put in a shut directory"
					}
					w.wrong(kind, "%s, where %s waits by the name of its directory", p, text)
				}
			}
		}
	}
	left := slices.Collect(maps.Values(after))
	for p, c := range before {
		if len(w.plane.published) == w.sent && !w.safe[c] && !slices.Contains(left, c) {
			w.wrong("lost", "%q of %s", c, p)
		}
	}
	if stopped {
		w.seen, w.anew = false, false // it is another Worker now
		if !w.said {
			w.moved = false
		}
	} else if ended {
		w.seen, w.anew = inQ && strings.Contains(after["q.md"], "Q!") && w.inPlace("q.md"), false
		// (Not of a file that this look could not come by: limit 28 is of what no look saw.)
		w.said = w.moved && (w.said || slices.ContainsFunc(w.at("Q!"), func(p string) bool { return !w.shut(p) }))
	}
	w.judge(ended)
}

func (w *walk29) lets(paths []string, all bool, named map[string]bool) {
	w.t.Helper()
	for _, text := range append([]string{"Q!"}, texts29...) {
		for _, at := range w.at(text) {
			for _, p := range paths {
				p = strings.TrimSuffix(p, "/")
				if at != p && strings.EqualFold(at, p) {
					w.near[text] = "-after a command for another case of its name"
				}
				switch {
				case at == p && (!all || named[p]):
					w.free[text] = true
				case strings.HasPrefix(at, p+"/") && !all && !w.shut(at):
					w.free[text] = true
				case all && !w.free[text] && !named[at] && (at == p || strings.HasPrefix(at, p+"/")):
					w.wrong("unshown", "add --all let go of %s, and %s is there, which nothing showed", p, at)
				}
			}
		}
	}
}

func (w *walk29) step(s step29) {
	w.t.Helper()
	if s.do != "look" || s.a != "" {
		w.told = ""
	}
	in := func(p string) string { return w.path("personal/" + p) }
	holds := func(p string) (string, bool) {
		b, err := os.ReadFile(in(p))
		return string(b), err == nil
	}
	pickOf := func(of map[string]bool, n int) string {
		if len(of) == 0 {
			return ""
		}
		return inOrder(of)[n%len(of)]
	}
	if s.do == "fill" && w.that != "" {
		s = step29{"put", w.that, map[string]string{"file": s.b}[s.a], 0}
		if s.b == "" {
			s.do = "mkdir"
		}
	}
	switch s.do {
	case "mv":
		at := w.at(s.a)
		if len(at) == 0 || slices.Contains(at, s.b) {
			return
		}
		w.open(func() {
			if info, err := os.Lstat(in(s.b)); err == nil && info.IsDir() {
				return
			}
			was, any := holds(s.b)
			if any && (ofUser29(was) && s.a != "Q!" || w.inPlace(s.b)) {
				return
			}
			_ = os.MkdirAll(filepath.Dir(in(s.b)), 0o755)
			from := at[0]
			if s.a == "Q!" && from != "q.md" {
				return
			}
			if os.Rename(in(from), in(s.b)) != nil {
				return
			}
			w.say("mv %s %s", from, s.b)
			w.that = from
			if s.a == "Q!" {
				for _, text := range texts29 { // its user gives that one away
					w.gone[text] = w.gone[text] || strings.Contains(was, text)
					w.safe[was] = true
				}
				waits, _ := w.shown()
				rec := w.record()
				own := waits[s.b] || rec.Held[s.b] // also one that nobody could look at
				// It waits only for another case, or at a name that was empty when a look last said
				// what is there: then no removal goes alone, whatever becomes of the file. Else it
				// is limit 28, which decision 38 accepts, 2 (2).
				if !any && (rec.emptyWhenMarked(s.b) || !own && slices.ContainsFunc(slices.Collect(maps.Keys(waits)), func(p string) bool {
					return strings.EqualFold(p, s.b) && !w.bothChanged(p)
				})) {
					w.moved, w.said = true, true
				} else if w.seen && own && !w.inPlace(s.b) {
					w.moved, w.said = true, false
				} else if w.anew && own && !w.inPlace(s.b) {
					w.counts["not asked: a file saved by a rename, and moved before a look"]++
				}
			}
			if w.inPlace(s.b) && w.record().Uncertain[s.b] == nil { // of the revision: an edit of that file
				w.free[s.a] = true
			}
		})
	case "mvdir":
		to := strings.ToUpper(s.a)
		if to == s.a {
			to = strings.ToLower(s.a)
		}
		if _, err := os.Lstat(in(to)); err == nil {
			return
		}
		for p := range w.disk() { // a name of the revision is an edit
			if rest, below := strings.CutPrefix(p, s.a+"/"); below && w.inPlace(to+"/"+rest) {
				return
			}
		}
		if os.Rename(in(s.a), in(to)) == nil {
			w.say("mv %s %s", s.a, to)
		}
	case "put":
		w.n++
		text := map[string]string{"new": fmt.Sprintf("new%d\n", w.n), "bin": "\x00bin\n", "same1": "same1\n", "same2": "same2\n"}[s.b]
		w.open(func() {
			if _, err := os.Lstat(in(s.a)); err == nil {
				return
			}
			if os.MkdirAll(filepath.Dir(in(s.a)), 0o755) == nil && os.WriteFile(in(s.a), []byte(text), 0o644) == nil {
				w.say("write %q to %s", text, s.a)
				w.moved = w.moved && s.a != "q.md" // an edit of that file
			}
		})
	case "mkdir":
		w.open(func() {
			if _, err := os.Lstat(in(s.a)); err == nil || os.MkdirAll(in(s.a), 0o755) != nil {
				return
			}
			w.say("mkdir %s", s.a)
			w.moved = w.moved && s.a != "q.md"
			if s.b != "" {
				w.n++
				_ = os.WriteFile(in(s.a+"/x.md"), fmt.Appendf(nil, "new%d\n", w.n), 0o644)
				w.say("write new%d to %s/x.md", w.n, s.a)
			}
		})
	case "rm":
		w.open(func() {
			if info, err := os.Lstat(in(s.a)); err == nil && info.IsDir() {
				for _, c := range filesBelow(w.t, in(s.a)) {
					if ofUser29(c) {
						return
					}
				}
				_ = os.RemoveAll(in(s.a))
				w.say("rm -r %s", s.a)
				return
			}
			if was, any := holds(s.a); any && !ofUser29(was) && os.Remove(in(s.a)) == nil {
				w.say("rm %s", s.a)
			}
		})
	case "chmod":
		if info, err := os.Lstat(in(s.a)); err == nil && info.IsDir() && os.Chmod(in(s.a), fs.FileMode(s.n)) == nil {
			w.say("chmod %o %s", s.n, s.a)
		}
	case "edit": // what its user has over a file of the revision
		text, p := texts29[2+s.n], []string{"k.md", "d/k.md"}[s.n]
		w.open(func() {
			if was, any := holds(p); any && !ofUser29(was) && len(w.at(text)) == 0 && !w.gone[text] && w.inPlace(p) {
				w.n++
				_ = os.WriteFile(in(p), fmt.Appendf(nil, "%s %d\n", text, w.n), 0o644)
				w.say("edit %s: %s", p, text)
			}
		})
	case "save":
		at := w.at(s.a)
		if len(at) != 1 {
			return
		}
		w.n++
		w.open(func() {
			text := fmt.Sprintf("%s saved %d\n", s.a, w.n)
			if s.b == "in place" {
				_ = os.WriteFile(in(at[0]), []byte(text), 0o644)
			} else {
				saveByRename(w.t, in(at[0]), text)
			}
			w.say("save %s %s", at[0], s.b)
			if s.a == "Q!" && s.b != "in place" { // ADR-037, limit 28: not the file a look saw
				w.moved = w.moved && w.said
				w.anew, w.seen = w.anew || w.seen, false // until a look sees this one in place
			}
		})
	case "ln":
		at := w.at(s.a)
		if len(at) != 1 {
			return
		}
		w.open(func() {
			if os.Link(in(at[0]), in("l"+strings.ToLower(s.a[:2])+".md")) == nil {
				w.links[s.a] = "l" + strings.ToLower(s.a[:2]) + ".md"
				w.say("ln %s l%s.md", at[0], strings.ToLower(s.a[:2]))
			}
		})
	case "peer":
		w.news = true
		r := rand.New(rand.NewPCG(uint64(s.n), 7))
		w.n++
		files := map[string]string{"z.md": fmt.Sprintf("z%d\n", w.n)}
		if r.IntN(6) > 0 {
			files["q.md"] = "Q!\n"
		}
		for i, g := range names29 {
			if r.IntN(2) == 0 || i == 4 && s.b != "with x" {
				continue
			}
			if (i == 2 || i == 3) && s.b == "without k" {
				continue
			}
			files[g[r.IntN(len(g))]] = []string{fmt.Sprintf("peer%d\n", w.n), "same1\n", "same2\n"}[r.IntN(3)]
		}
		if s.b == "with x" {
			files[[]string{"m", "M"}[r.IntN(2)]+"/x.md"] = fmt.Sprintf("peer%d\n", w.n)
		}
		for d, D := range map[string]string{"d/": "D/", "m/": "M/"} { // one spelling of a directory
			for _, p := range slices.Sorted(maps.Keys(files)) {
				if strings.HasPrefix(p, D) && slices.ContainsFunc(slices.Collect(maps.Keys(files)), func(q string) bool { return strings.HasPrefix(q, d) }) {
					delete(files, p)
				}
			}
		}
		for _, p := range slices.Sorted(maps.Keys(files)) {
			for _, q := range slices.Sorted(maps.Keys(files)) {
				if p < q && strings.EqualFold(p, q) {
					delete(files, q)
				}
			}
		}
		w.plane.publish(w.personal, files)
		w.rev = files
		for _, c := range files {
			w.safe[c] = true
		}
		w.say("revision %q", files)
	case "look":
		w.look(s.a, s.n)
	case "restart":
		w.restart()
		w.say("restart")
		if w.seen, w.anew = false, false; !w.said {
			w.moved = false
		}
	case "add":
		waits, named := w.shown()
		var names []string
		if s.a != "all" {
			p := pickOf(waits, s.n)
			if s.n >= 45 {
				p = all29[s.n%len(all29)]
			}
			if s.a == "that" {
				p = w.that
			}
			if p == "" {
				return
			}
			names = []string{p}
		}
		a, err := Add(context.Background(), w.stateDir, names, names == nil)
		w.say("add %v: %v, %v", names, a.Paths, err)
		w.lets(a.Paths, names == nil, named)
		w.judge(false)
	case "mine", "theirs":
		waits, _ := w.shown()
		p := pickOf(waits, s.n)
		if s.a == "that" {
			p = w.that
		}
		if p == "" {
			return
		}
		at := map[string][]string{}
		for _, text := range append([]string{"Q!"}, texts29...) {
			at[text] = w.at(text)
			if s.do == "theirs" && slices.Contains(at[text], p) {
				return // its user would give it away
			}
		}
		if gives, any := holds(p); any && s.do == "theirs" {
			w.safe[gives] = true
		}
		did, err := ResolveIn(context.Background(), w.stateDir, ScopePersonal, p, s.do == "mine")
		w.say("resolve --%s %s: %v, beside %q", s.do, p, err, did.Beside)
		if err == nil && s.do == "mine" {
			if did.Beside == "" {
				w.lets([]string{p}, false, nil)
				if !w.news { // what another PC removed in the meantime is held
					w.told = p
				}
			} else if waits, _ := w.shown(); !waits[p] {
				w.wrong("not told", "%s waits, as --mine says, and the status does not show it", p)
			}
		}
		if err == nil && p == "q.md" {
			w.free["Q!"] = true
		}
		w.judge(false)
	}
}

// ends opens everything, lets the Worker look, and takes away what kept a text from going
// out; then its user answers whatever the status asks.
// swap: what is at a is at b, and what was there is at a.
func (w *walk29) swap(a, b string) {
	a, b, by := w.path("personal/"+a), w.path("personal/"+b), w.path("x")
	first, second := os.Rename(a, by), os.Rename(b, a)
	if first == nil {
		second = errors.Join(second, os.Rename(by, b))
	}
	w.say("%s and %s have each other's names: %v, %v", a, b, first, second)
}

func (w *walk29) ends() {
	w.t.Helper()
	for _, d := range dirs29 {
		_ = os.Chmod(w.path("personal/"+d), 0o755)
	}
	w.say("everything can be listed")
	for range 4 {
		w.look("", 0)
	}
	// Stopped in the middle, and a file is at the name of a directory since, or a directory has
	// another name: the runbook says to take it away, and to give the name back.
	for p, holds := range w.disk() {
		if !w.journalLeft(w.personal) || own29(p) || !slices.ContainsFunc(slices.Collect(maps.Keys(w.record().Files)), func(q string) bool { return strings.HasPrefix(q, p+"/") }) {
			continue
		}
		w.say("%s is taken away: %v", p, os.Rename(w.path("personal/"+p), w.path(strings.ReplaceAll(p, "/", "_"))))
		for _, text := range texts29 {
			w.gone[text] = w.gone[text] || strings.Contains(holds, text)
		}
		w.counts["a file at a directory's name was taken away"]++
		for range 6 {
			w.look("", 0)
		}
	}
	for _, give := range [][]string{{"d"}, {"m"}, {"d", "m"}} {
		if !w.journalLeft(w.personal) {
			break
		}
		for _, d := range give {
			w.swap(d, strings.ToUpper(d))
		}
		for range 6 {
			w.look("", 0)
		}
		if w.journalLeft(w.personal) {
			for _, d := range give {
				w.swap(d, strings.ToUpper(d))
			}
		} else {
			w.counts["a directory was given its name back"]++
		}
	}
	_, named := w.shown()
	on, lower := w.disk(), map[string]bool{}
	for p := range named {
		lower[strings.ToLower(p)] = true
	}
	for p, want := range w.rev { // what keeps it out is shown, or it is itself
		if on[p] != want && p != "q.md" && !slices.ContainsFunc(upTo(p), func(d string) bool { return lower[strings.ToLower(d)] }) {
			w.wrong("not here", "%s of the revision, and nothing says so", p)
		}
	}
	for p, c := range w.disk() {
		if !own29(p) && !ofUser29(c) && p != "z.md" {
			_ = os.Remove(w.path("personal/" + p))
			w.say("rm %s", p)
		}
	}
	for _, p := range all29 {
		if info, err := os.Lstat(w.path("personal/" + p)); err == nil && info.IsDir() {
			_ = os.Remove(w.path("personal/" + p))
		}
	}
	for range 3 {
		w.look("", 0)
	}
	w.step(step29{do: "peer", b: "without k", n: 3})
	for range 4 {
		w.look("", 0)
	}
	// Whatever waits, its user can end it: what the status shows is answered, and the rest added.
	for range 5 {
		waits, _ := w.shown()
		if len(waits) == 0 {
			break
		}
		st := w.statusOf(w.personal)
		for _, c := range st.Conflicts {
			w.say("resolve --mine %s: %v", c.Path, Resolve(context.Background(), w.stateDir, c.Path, true))
		}
		for _, c := range st.Uncertain {
			w.say("resolve --mine %s: %v", c.Path, Resolve(context.Background(), w.stateDir, c.Path, true))
		}
		a, err := Add(context.Background(), w.stateDir, nil, true)
		w.say("add --all: %v, %v", a.Paths, err)
		for _, text := range append([]string{"Q!"}, texts29...) {
			w.free[text] = true
		}
		w.look("", 0)
		w.look("", 0)
	}
	if waits, _ := w.shown(); len(waits) > 0 {
		w.wrong("no way out", "%v", inOrder(waits))
	}
}

func run29(t *testing.T, steps []step29) (w *walk29) {
	w = start29(t, len(steps) > 0 && steps[0].a == "m")
	for _, s := range steps {
		w.step(s)
	}
	w.ends()
	return w
}

// start29 is a PC with what its user had there before the Worker, and the first revision
// followed; in a directory m that nobody can list, if m says so.
func start29(t *testing.T, m bool) (w *walk29) {
	w = &walk29{env: newEnv(t), waits: map[string]bool{"S1!": true, "S2!": true}, free: map[string]bool{}, gone: map[string]bool{}, near: map[string]string{}, links: map[string]string{}, safe: map[string]bool{"Q!\n": true, "k\n": true, "dk\n": true, "z\n": true}, whole: map[string]bool{}, asked: map[string]bool{}, counts: map[string]int{}}
	w.plane.scopes = []*Scope{w.personal}
	t.Cleanup(func() {
		for _, d := range dirs29 {
			_ = os.Chmod(w.path("personal/"+d), 0o755)
		}
	})
	w.write("personal/h.md", "S1!\n")
	w.write("personal/d/h.md", "S2!\n")
	if m {
		w.write("personal/m/s.md", "S3!\n")
		w.waits["S3!"], w.whole["S3!"] = true, true
		if err := os.Chmod(w.path("personal/m"), 0o300); err != nil {
			t.Fatal(err)
		}
	}
	w.rev = map[string]string{"z.md": "z\n", "q.md": "Q!\n", "k.md": "k\n", "d/k.md": "dk\n"}
	w.plane.publish(w.personal, w.rev)
	w.look("", 0)
	w.look("", 0)
	return w
}

func kind29(line string) string { k, _, _ := strings.Cut(line, ":"); return k }

// AEOS_WALKS is how many, AEOS_WALK the first; with AEOS_SHORT=1 those that fail are made
// shorter, of each kind or of those that begin with AEOS_KIND.
func TestWalkOfNamesInEveryCase(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	from, count, short, only := rand.Uint64()>>16, 24, 0, os.Getenv("AEOS_KIND")
	if v, err := strconv.ParseUint(os.Getenv("AEOS_WALK"), 10, 64); err == nil {
		from = v
	}
	for name, at := range map[string]*int{"AEOS_WALKS": &count, "AEOS_SHORT": &short} {
		if v, err := strconv.Atoi(os.Getenv(name)); err == nil {
			*at = v
		}
	}
	t.Logf("walks %d to %d", from, from+uint64(count)-1)
	for walk := from; walk < from+uint64(count); walk++ {
		t.Run(strconv.FormatUint(walk, 10), func(t *testing.T) {
			t.Parallel()
			steps := steps29(rand.New(rand.NewPCG(walk, 23)))
			w := run29(t, steps)
			for _, k := range slices.Sorted(maps.Keys(w.counts)) {
				t.Logf("COUNT %s: %d", k, w.counts[k])
			}
			if len(w.found) == 0 {
				return
			}
			kinds := map[string]bool{}
			for _, line := range w.found {
				kinds[kind29(line)] = true
			}
			t.Errorf("KINDS %v\n%s", inOrder(kinds), strings.Join(w.found, "\n"))
			if short == 0 {
				return
			}
			for _, kind := range inOrder(kinds) {
				if only != "" && !strings.HasPrefix(kind, only) {
					continue
				}
				got, last := shorter29(t, steps, kind), ""
				t.Run("short", func(t *testing.T) { last = strings.Join(run29(t, got).log, "\n") })
				t.Logf("SHORT %s, %d steps %v\n%s", kind, len(got), got, last)
			}
		})
	}
}

// shorter29 leaves out of steps what is not needed for a failure of that kind.
func shorter29(t *testing.T, steps []step29, kind string) []step29 {
	fails := func(s []step29) (yes bool) {
		t.Run("try", func(t *testing.T) {
			yes = slices.ContainsFunc(run29(t, s).found, func(line string) bool { return kind29(line) == kind })
		})
		return yes
	}
	for size := len(steps) / 2; size > 0; {
		cut := false
		for i := 1; i+size <= len(steps); {
			if less := slices.Concat(steps[:i], steps[i+size:]); fails(less) {
				steps, cut = less, true
			} else {
				i += size
			}
		}
		if !cut {
			size /= 2
		}
	}
	return steps
}
