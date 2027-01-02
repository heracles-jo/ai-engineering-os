//go:build darwin || linux

package configsync

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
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
//   - One that says it failed has changed nothing that waits, and no file is another one for it;
//     and one that was stopped has done all of it, or nothing once the Worker has looked.
//   - Nothing of a revision is put in a directory that waits, whatever its case.
//   - No name is both said to wait and to be the revision's file in place.
//   - What waits is shown. What a revision has is here, or its name is shown.
//   - No text is lost, and no file goes from the other PCs because it was moved to where
//     it waits.
//   - Commands that there are bring the user out of whatever came of it.
//
// They go on a volume that tells cases apart and on one that does not: there a file has the
// name that a list of its directory gives.
type step29 struct {
	do   string
	a, b string
	n    int
}

// (Zeros at the end of n are not in it: 805970 is shown as 80597.)
func (s step29) String() string {
	return strings.TrimRight(fmt.Sprintf("%s %s %s %d", s.do, s.a, s.b, s.n), " 0")
}

var (
	names29 = [][]string{{"h.md", "H.md"}, {"d/h.md", "D/h.md", "d/H.md", "D/H.md"}, {"k.md", "K.md"}, {"d/k.md", "D/k.md", "d/K.md"}, {"m/s.md", "M/s.md", "m/S.md"}}
	all29   = slices.Concat(names29...)
	// what waits from the start, and what its user writes over a file of the revision
	texts29 = []string{"S1!", "S2!", "E1!", "E2!", "S3!"}
	dirs29  = []string{"d", "D", "m", "M"}
	// names below one that waits, or that may: a directory that nobody listed yet, or one that
	// is made where a file waits
	below29 = []string{"m/q.md", "M/q.md", "d/q.md", "h.md/q.md", "H.md/q.md", "k.md/q.md", "K.md/q.md"}
	into29  = map[string][]string{"S1!": {"h.md/s.md", "H.md/s.md"}, "S2!": {"d/h.md/s.md", "d/H.md/s.md"}, "S3!": {"m/s.md/s.md", "m/S.md/s.md"}}
	how29   = []string{"fails", "stops", "cannot write"}
)

// scene29 are steps that belong together, for what no walk of single steps comes to: what a
// review found, and its neighbours. Any of them may be left out, and others come between.
func scene29(r *rand.Rand) (out []step29) {
	of := func(from ...string) string { return from[r.IntN(len(from))] }
	is := func(do, a, b string, n int) { out = append(out, step29{do, a, b, n}) }
	looks := func(n int) {
		for range n {
			is("look", "", "", 0)
		}
	}
	saved := func(text string) {
		if k := r.IntN(4); k < 2 {
			is("save", text, []string{"in place", "by rename"}[k], 0)
		}
	}
	how := func() (string, int) {
		if r.IntN(3) == 0 {
			return "", r.IntN(60)
		}
		return of(how29...), 100*(1+r.IntN(90)) + r.IntN(60)
	}
	switch r.IntN(6) {
	case 0: // moved below a name that waits, when that can be listed again or is a directory since
		if d := of("m", "m", "d", "h.md"); strings.HasSuffix(d, ".md") {
			is("mv", "S1!", of("H.md", "h.md/s.md"), 0)
			is("mv", "Q!", of("h.md/q.md", "H.md/q.md"), 0)
		} else {
			if r.IntN(3) == 0 {
				is("mv", "Q!", d+"/q.md", 0)
				looks(1)
			}
			is("chmod", d, "", 0o755)
			is("mv", "Q!", of(d+"/q.md", d+"/q.md", strings.ToUpper(d)+"/q.md", "m/s.md"), 0)
		}
		saved("Q!")
		if r.IntN(3) == 0 {
			is("restart", "", "", 0)
		}
		looks(2)
	case 1: // resolved, and moved before a look
		if r.IntN(3) == 0 {
			is("peer", "q none", "", r.IntN(1<<20))
			looks(2)
			is("put", "q.md", "Q!", 0)
		} else {
			is("save", "Q!", of("in place", "by rename"), 0)
			if r.IntN(2) == 0 {
				is("peer", "q none", "", r.IntN(1<<20))
				looks(2)
			}
		}
		is("peer", "q other", "", r.IntN(1<<20))
		looks(2)
		if h, n := how(); r.IntN(4) == 0 {
			is("mine", "q.md", h, n)
		} else {
			is("mine", "q.md", "", 0)
		}
		is("mv", "Q!", of("h.md", "h.md", "H.md", "d/h.md", "m/s.md", "m/q.md", "h.md/q.md"), 0)
		saved("Q!")
		looks(2)
	case 2: // a second name of what waits, where no look has seen it, and a command that names it
		text := of(texts29...)
		at := of("m/l.md", "d/l.md", "H.md", "h.md", "d/H.md", "K.md", "m/S.md")
		if r.IntN(3) == 0 {
			is("chmod", of("m", "d"), "", 0o300)
			looks(1)
		}
		is("ln", text, at, 0)
		if r.IntN(3) == 0 {
			looks(1)
		}
		is("chmod", of("m", "m", "d"), "", 0o755)
		if d, _, below := strings.Cut(at, "/"); below && r.IntN(4) > 0 {
			h, n := how()
			is("add", d, h, n)
		} else {
			h, n := how()
			is("add", of("class", "class", "all"), h, n)
		}
		looks(2)
	case 3: // in conflict with a file of another PC, and moved into a directory of its name
		g := []string{"S1!", "S2!", "S3!"}[r.IntN(3)]
		n := r.IntN(1 << 20)
		is("peer", "", "", n)
		looks(2)
		is("mv", g, of(into29[g]...), 0)
		if r.IntN(2) == 0 {
			looks(1)
		}
		h, k := how()
		is(of("mine", "mine", "theirs", "add"), "conflict", h, k)
		if r.IntN(2) == 0 {
			looks(1)
		}
		is("peer", "none", "", n)
		looks(3)
	case 4: // two names of one class, and one of them cannot be read
		g := names29[r.IntN(2)]
		is("put", of(g...), "new", 0)
		is("ln", of(texts29...), of(g...), 0)
		looks(r.IntN(3))
		is("dark", of(g...), "", 0)
		h, n := how()
		is("add", of("all", "all", "class"), h, n)
		looks(2)
	default: // a file that cannot be read, moved and named
		text := of("Q!", "Q!", "S1!", "S2!", "E1!")
		is("dark", text, "", 0)
		if text == "Q!" {
			is("mv", text, of("h.md", "H.md", "d/h.md", "m/q.md", "h.md/q.md"), 0)
		} else {
			is("mv", text, of(names29[slices.Index(texts29, text)]...), 0)
		}
		looks(1 + r.IntN(2))
		if r.IntN(2) == 0 {
			is("light", "", "", 0)
		}
		looks(1)
	}
	return out
}

func steps29(r *rand.Rand) []step29 {
	var out []step29
	is := func(do, a, b string, n int) { out = append(out, step29{do, a, b, n}) }
	of := func(from []string) string { return from[r.IntN(len(from))] }
	how := func(pick int) (string, int) { // a command may fail, or stop, at one of its steps
		if r.IntN(3) > 0 {
			return "", pick
		}
		return of(how29), 100*(1+r.IntN(90)) + pick
	}
	content := func() string { return of([]string{"new", "new", "bin", "bin", "same1", "same2"}) }
	is("start", of([]string{"m", "", ""}), "", 0)
	if r.IntN(2) == 0 { // a removal that meets an edit
		is("edit", "", "", r.IntN(2))
		is("peer", "", "without k", r.IntN(1<<20))
		is("look", "", "", 0)
	}
	for range 14 + r.IntN(16) {
		if r.IntN(12) == 0 {
			for _, s := range scene29(r) {
				if r.IntN(10) > 0 {
					out = append(out, s)
				}
				if r.IntN(10) == 0 {
					is("look", "", "", 0)
				}
			}
			continue
		}
		g := r.IntN(len(names29))
		switch k := r.IntN(55); {
		case k < 8: // and what comes after a move: something else at the old name, a command that names it
			is("mv", texts29[g], of(names29[g]), 0)
			if r.IntN(2) == 0 {
				is("fill", of([]string{"file", "file", "directory"}), content(), 0)
			}
			if r.IntN(3) == 0 {
				h, n := how(0)
				is(of([]string{"add", "mine", "theirs"}), "that", h, n)
			}
		case k < 10:
			is("mvdir", of(dirs29), "", 0)
		case k < 12:
			is("mv", "Q!", of(slices.Concat(all29, below29)), 0)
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
			is("save", of(append([]string{"Q!"}, texts29...)), of([]string{"in place", "by rename"}), 0)
		case k < 28:
			is("ln", of(texts29), of([]string{"", "", "m/l.md", "d/l.md", of(all29)}), 0)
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
			h, n := how(0)
			is("add", "all", h, n)
		case k < 48:
			h, n := how(r.IntN(60))
			is("add", of([]string{"", "", "class", "m", "d"}), h, n)
		case k < 49:
			h, n := how(r.IntN(60))
			is("mine", "", h, n)
		case k < 50:
			h, n := how(r.IntN(60))
			is("theirs", "", h, n)
		case k < 51:
			is("dark", of(slices.Concat(texts29, []string{"Q!"}, all29)), "", 0)
		case k < 52:
			is("light", "", "", 0)
		case k < 54:
			if s := []string{"S1!", "S2!", "S3!"}[r.IntN(3)]; r.IntN(2) == 0 {
				is("mv", s, of(into29[s]), 0)
			} else {
				is("peer", of([]string{"q other", "q none"}), of([]string{"", "without k"}), r.IntN(1<<20))
			}
		default:
			is("mine", "conflict", "", r.IntN(60))
		}
	}
	return out
}

// besides29 are the steps of a walk now: those of steps29, and between them what is no file and no
// directory at the name of a directory, which was there or has just got its other case. (They come
// of numbers of their own, so that the walks of failed29 stay what they were.)
func besides29(walk uint64) []step29 {
	steps, r := steps29(rand.New(rand.NewPCG(walk, 23))), rand.New(rand.NewPCG(walk, 25))
	for range r.IntN(4) {
		d, at := dirs29[r.IntN(len(dirs29))], 1+r.IntN(len(steps))
		if r.IntN(3) == 0 {
			steps = slices.Insert(steps, min(at+1+r.IntN(8), len(steps)), step29{do: "clears", a: d})
		}
		steps = slices.Insert(steps, at, step29{do: "mvdir", a: d}, step29{do: "stands", a: d, b: []string{"pipe", "pipe", "link to itself", "link to nothing"}[r.IntN(4)]})
	}
	return steps
}

// copies29 are the steps of a walk of TestWalkOfNamesInEveryCase: those of besides29, and in every third walk a scene besides.
// Q! is moved to where it waits, and while looks come by that may reach nobody, something at its old name keeps them from
// seeing it; a copy is made of it, before or after; and the Worker is started again (R28-M1 in round 28: no walk came to
// that, and the judge took a removal that went with a copy for one that went with the file). The scene comes of numbers
// of its own too: what besides29 gives for a walk, which others name, is what it was.
func copies29(walk uint64) []step29 {
	steps, r := besides29(walk), rand.New(rand.NewPCG(walk, 27))
	if r.IntN(3) > 0 {
		return steps
	}
	var out []step29
	is := func(do, a, b string, n int) {
		if r.IntN(12) > 0 { // any of them may be left out
			out = append(out, step29{do, a, b, n})
		}
	}
	looks := func(n int) {
		for range n {
			is("look", "", "", 0)
		}
	}
	first := r.IntN(3) == 0
	if looks(1); first {
		is("copy", "", "", 0)
	}
	is("mv", "Q!", []string{"h.md", "H.md", "d/h.md", "k.md", "m/s.md"}[r.IntN(5)], 0)
	if r.IntN(3) > 0 {
		is("hides", "", "", []int{0, 0o300}[r.IntN(2)])
	} else {
		is("put", "q.md", "bin", 0)
	}
	if !first {
		is("copy", "", "", 0)
	}
	if r.IntN(3) > 0 {
		is("away", "", "", 0)
	}
	looks(1 + r.IntN(3))
	if r.IntN(2) == 0 {
		is("shows", "", "", 0)
	}
	is("restart", "", "", 0)
	if r.IntN(2) == 0 {
		looks(1)
	}
	is("shows", "", "", 0)
	is("rm", "q.md", "", 0)
	is("back", "", "", 0)
	looks(2)
	return slices.Insert(steps, 1+r.IntN(len(steps)), out...)
}

type walk29 struct {
	*env
	log     []string
	found   []string // what is wrong, each with its kind first
	waits   map[string]bool
	free    map[string]bool
	gone    map[string]bool
	whole   map[string]bool // waits by the name of a directory nobody listed
	n       int
	sent    int
	that    string            // the name something was moved from last
	near    map[string]string // what let go of another case of the name a text had
	links   map[string]string // a second name its user gave a text, that no look has seen beside the first
	linkDir map[string]bool   // and its directory has got another case since
	other   map[string]name29 // aWhollyDifferentName, for the look that runs
	// The name a text was moved to last, where the status showed it waiting by the name it had,
	// and nothing it showed speaks for the new one.
	renamed  map[string]name29
	both     bool              // letBoth, at the last judgement
	answered map[string]bool   // the paths a command has ended, in the last part of the walk
	spoil    func(when string) // in a test of the judge
	told     []string          // the paths of which a command has just said that they go out
	then     map[string]bool   // what waited after that
	rev      map[string]string // what the other PCs have
	safe     map[string]bool   // contents that were in a revision, or that the user gave away
	// Q! : seen in place by the look before, moved from there, and a look has written that
	seen, moved, said  bool
	anew               bool            // Q! was seen in place, and is another file since: saved by a rename
	fresh              bool            // the Worker was started anew, and no look has ended since
	dim                bool            // it was moved into a directory that nobody could list, and no look that wrote its record has come by since
	ended, freed       int             // looks that ended, and how many had when a command was about q.md
	every              bool            // the command that runs is for all that waits
	was                *record29       // the record before the look that runs
	back               bool            // --theirs put q.md there, and no look has ended since
	rest               bool            // it was moved to a name that is as any
	others             map[string]bool // the names, in lower case, that another PC changed since a look ended
	case20             otherCase       // what the revision had then that differs from the new name by case
	plain              bool            // and it could be listed again before one had: it has an ordinary new name
	own                bool            // and what waits is at the name it got there: asked about also where the directory can be listed again
	one                bool            // the volume takes names that differ in case for one
	asked              map[string]bool // ordinary files that wait for a command
	counts             map[string]int
	listed, closed     map[string]bool   // the directories that the last look could list, and those that it could not
	had                map[string]bool   // the names there were then
	before             record29          // the record as the last 'add' found it
	dark               map[uint64]string // what the files hold that cannot be read
	owed               map[string]uint64 // the files with more than one name, and a command was stopped
	copies             map[string]copy29 // those of Q!
	hid                bool              // something that nobody can see into is at q.md
	moved29, started   int               // how often Q! was moved, and the Worker was started
	movedAt, startedAt int               // how many looks had ended when that was last
	// what each survey found, all of it, by its number (remembers)
	whole29 map[int]map[string]fileStamp
	// how long a look may take before the pipes are opened, a step three times that: longer than any takes
	patience time.Duration
}

// remembers holds what the Worker remembers of the older surveys (past) against all that they
// found, name by name: a map for each survey is what it was before, and is too much to keep. Every
// question that asks where a file went or came from is put to it by then.
func (w *walk29) remembers() {
	last := w.syncer.last[w.personal.ID]
	h := last[everyName].past
	if h == nil {
		return
	}
	w.surveyed()
	of := func(p string, s sighting) {
		all, known := w.whole29[s.look]
		if s.look == 0 {
			return
		}
		if !known {
			w.wrong("the memory", "%s was seen by survey %d, and that is not known", p, s.look)
			return
		}
		names := maps.Clone(all)
		maps.Copy(names, h.ids)
		for q := range h.was {
			names[q] = fileStamp{}
		}
		for q := range names {
			if got := h.at(q, s.look); got != all[q] {
				w.wrong("the memory", "%s at survey %d was %+v, and is said to have been %+v (for %s)", q, s.look, all[q], got, p)
			}
		}
	}
	for p, s := range last {
		if of(p, s); s.agreed != nil {
			of(p, *s.agreed)
		}
	}
}

// surveyed keeps what the last survey found. A look may survey twice, and a sighting be of the first (934464).
func (w *walk29) surveyed() {
	h := w.syncer.last[w.personal.ID][everyName].past
	if h.number() == 0 {
		return
	}
	if h.look == 1 {
		w.whole29 = map[int]map[string]fileStamp{} // a start, or another directory
	}
	w.whole29[h.look] = h.ids
}

func (w *walk29) say(f string, a ...any) { w.log = append(w.log, fmt.Sprintf(f, a...)) }
func (w *walk29) wrong(kind, f string, a ...any) {
	line := kind + ": " + fmt.Sprintf(f, a...)
	if !slices.Contains(w.found, line) {
		w.found = append(w.found, line)
		w.say("*** %s", line)
	}
}

// name29 is a name that a text has got (and a second one, too), and as what the walk lets it off
// that the text goes out by it.
type name29 struct{ at, as, too string }

const (
	letBoth = "a name waits, and is the revision's file in place: below the mark of another case of it, which --mine and add --all end" // limit 29, a price of P1-003J
	letCase = "a file that waits for a decision by another case of its name got that name back, as --mine says"                         // limit 42
	letIn   = "a directory got the name it has in the path that waits, as --mine says"                                                  // limit 42
	letTwo  = "a directory and then the file in it got the names they have in the path that waits, as --mine says one after the other"  // limit 42
	letDir  = "a directory on the way was removed while an application was stopped: the scope was set aside, as the runbook says"       // ADR-037, W4
	letBack = "not asked: --theirs put q.md there, and it was moved before a look"                                                      // limit 28 (ha): accepted for a time by owner decision 42, 2
	// Why q.md may go alone (item20). The first five are accepted for a time.
	itemConflict = "q.md goes alone: another PC has another file at the new name"                        // ADR-037, 20 (1)
	itemDir      = "q.md goes alone: a directory of the new name has another case in the revision"       // 20 (2)
	itemDark     = "q.md goes alone: nobody can read it at the new name"                                 // 20 (3)
	itemShut     = "q.md goes alone: nobody can list the directory of the new name"                      // 20 (3)
	itemOther    = "q.md goes alone: the new name is not sent for "                                      // 20, the line of 2026-12-28 that lists the reasons
	itemFile     = "q.md goes alone: another PC's file came whose name differs from the new one by case" // 762280: owner decision 42, 4
	lateDir      = "q.md goes alone: a directory of the new name got another case in the revision since" // 936607
	earlyFile    = "q.md goes alone: the revision had the new name in another case already"
	earlyBoth    = "q.md goes alone: the revision had the new name in another case already, and that file is changed here and there"
	underFile    = "q.md goes alone: a directory of the new name was a file of the revision already, by any case"
	underLate    = "q.md goes alone: a directory of the new name is a file of the revision since, by any case"
	besideOwn    = "q.md goes alone: another new file or directory of this PC has the new name, or that of a directory above it, in another case"
	copyBefore   = "q.md goes with a copy of it that was made before it was moved, and was not sent when the Worker was started"   // ADR-037, (e): owner decision 46, 4
	letFile      = "a file at the name of a directory was moved out, as --mine says, and came back"                                // limit 42
	as38         = "a file that waited has a wholly different name"                                                                // held: decision 38, 2 (1)
	conflict38   = as38 + ", from one in conflict"                                                                                 // ADR-037, 20 (1): what is moved to an empty name goes out by it
	marked38     = as38 + ", from a marked one"                                                                                    // ADR-037, "the boundary of a mark"
	intoScope    = as38 + ", that of a file of the revision: an edit of it"                                                        // ADR-037, what TestWhatWaitsOnAWalk leaves out
	linkDir      = "not asked: as above, and the directory has got another case since"                                             // 707327: owner decision 46, 7
	asLink       = "not asked: a file that waited has only its second name, and another is at the first"                           // limit 41: accepted for a time by the amendment to decision 39
	asBelow      = "not asked: a file that waited where nobody could look is in the directory made at the name by which it waited" // limit 41: accepted for a time by the amendment to decision 39
	asTwo        = "not asked: a file that waited has a second name and a new one, and no look saw either"                         // limit 41: accepted for a time by the amendment to decision 39
)

// open29 are the let-offs that no decision of the owner covered until decision 46 of 2027-01-01, each by the number it has in
// the table of that decision. It accepts them for a time: in the isolated environment of decision 39 alone, in the words of the
// table alone, until P2. They are limits still, and no walk that has one is counted as a pass: it says so, and is passed over
// (limited). The judge sees the rest of it all the same.
var open29 = append([]string{letBoth, letCase, letIn, letTwo, letFile, linkDir, copyBefore}, openItem20...)

// by46 is the number in the table of owner decision 46.
func by46(what string) int {
	switch {
	case slices.Contains(openItem20, what):
		return 5
	case what == linkDir:
		return 7
	case what == copyBefore:
		return 4
	}
	return 6
}

// openItem20 are those why q.md may go alone. Each is one state, told by what makes it that; any other is a fault (item20).
var openItem20 = []string{lateDir, earlyFile, earlyBoth, underFile, underLate, besideOwn}

func (w *walk29) limited(t *testing.T) {
	if open := slices.DeleteFunc(slices.Clone(open29), func(what string) bool { return w.counts[what] == 0 }); len(open) > 0 {
		for i, what := range open {
			open[i] = fmt.Sprintf("%d, %s", by46(what), what)
		}
		t.Skipf("A LIMIT, accepted for a time by owner decision 46, and no pass: %s", strings.Join(open, "; "))
	}
}

// aWhollyDifferentName is the one exception: a text that waits is at no name of its class any
// more, but at one that no look has seen beside it. The Worker takes a file that is gone from
// its name and is there by a wholly different one for a removal and a new file (ADR-016,
// decision 2, lines 21 and 22), and so it goes out, by that name and in that look; no word of
// the record and nothing the Worker saw tells the two apart. After it the text is what the
// status says of it, as any other. ADR-037, limit 41, says which of it owner decision 38 accepts
// for a time, and which nobody does: each has a name (name29.as). What waited by a name that the
// status showed, and was renamed, is the first. The name is the one it has when the look comes
// by, also where its directory has got another case since (707327).
func (w *walk29) aWhollyDifferentName() (names map[string]name29) {
	names = map[string]name29{}
	for text, name := range w.links {
		if slices.Equal(w.at(text), []string{name}) && !w.speaksOf(name) {
			names[text] = name29{at: name, as: asLink}
			if w.linkDir[text] {
				names[text] = name29{at: name, as: linkDir}
			}
		}
	}
	for text, name := range w.renamed {
		// Its user's change of a file of the scope, which went out from there (780614); also when another PC
		// has removed that file since, and this PC has still to follow (906625).
		at := slices.DeleteFunc(w.at(text), func(p string) bool {
			return strings.HasPrefix(text, "E") && p != name.at && w.inPlace(p) && (strings.Contains(w.rev[p], text) || w.agreed(p))
		})
		if slices.Equal(at, []string{name.at}) && !w.speaksOf(name.at) {
			names[text] = name
		}
		if too := w.links[text]; too != "" && strings.HasPrefix(name.as, as38) && slices.Equal(w.at(text), slices.Sorted(slices.Values([]string{name.at, too}))) && !w.speaksOf(name.at) && !w.speaksOf(too) {
			names[text] = name29{name.at, asTwo, too} // (1619)
		}
	}
	return names
}

// speaksOf says that something waits by p, or by another case of it, or by a directory above in
// any case, but for one of that very name that a look has listed: what comes there later is
// as any new file. That it was listed is a rule (RuleOf), whatever else the reason says (R27-M2).
func (w *walk29) speaksOf(p string) bool {
	waits, _ := w.shown()
	why, rec := w.statusOf(w.personal).Unsynced, w.record()
	for q := range waits {
		for _, at := range upTo(p) {
			if strings.EqualFold(q, at) && !w.bothChanged(q) && (q != at || at == p || rec.Uncertain[q] != nil || RuleOf(why[q]) != whyCase) {
				return true
			}
		}
	}
	return false
}

type record29 struct {
	Held      map[string]bool            `json:"held"`
	Files     map[string]string          `json:"files"`
	Unplaced  map[string]bool            `json:"unplaced"`
	Conflicts map[string]json.RawMessage `json:"conflicts"`
	Uncertain map[string]json.RawMessage `json:"uncertain"`
	Why       map[string]string          `json:"why"`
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

// agreed: the file at p is as the revision that this PC follows has it.
func (w *walk29) agreed(p string) bool {
	content, here := w.disk()[p]
	return here && w.record().Files[p] == sha256Hex([]byte(content))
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
	var shut []string // the outer before the inner
	was := map[string]fs.FileMode{}
	_ = filepath.WalkDir(w.path("personal"), func(p string, e fs.DirEntry, err error) error { // (it is told of a directory before that is read)
		if err != nil || !e.IsDir() {
			return nil
		}
		if info, err := os.Lstat(p); err == nil && info.Mode().Perm()&0o700 != 0o700 { // (the Worker's own directories are not touched)
			shut, was[p] = append(shut, p), info.Mode().Perm()
			_ = os.Chmod(p, 0o755)
		}
		return nil
	})
	do()
	for _, p := range slices.Backward(shut) {
		_ = os.Chmod(p, was[p])
	}
}

func (w *walk29) disk() (out map[string]string) {
	w.open(func() { out = w.below("") })
	return out
}

// below are the files in the directory d and what they hold, also those that cannot be read.
func (w *walk29) below(d string) map[string]string {
	out, in := map[string]string{}, w.path("personal")
	if err := filepath.WalkDir(filepath.Join(in, d), func(p string, e fs.DirEntry, err error) error {
		if err != nil || !e.Type().IsRegular() {
			return err
		}
		raw, err := read29(p)
		if errors.Is(err, fs.ErrPermission) {
			raw, err = []byte(w.dark[inode29(p)]), nil
		}
		out[strings.TrimPrefix(p, in+"/")] = string(raw)
		return err
	}); err != nil {
		w.t.Fatal(err)
	}
	return out
}

// conflictSince says that the very file at p has another name that did not wait when the last command had ended and is in
// conflict now: another PC published something at that name, and no look had seen it. While a name of a file waits "nothing
// of that file goes out. What waits is what is held, in conflict, uncertain" (ADR-037, rule A; owner decision 36, item 17:
// "다른 이름이 기다리는 동안 그 파일의 어떤 것도 나가지 않는다"). By which file it is: a copy is another one (938358).
func (w *walk29) conflictSince(p string, rec record29) (is bool) {
	w.open(func() {
		id := inode29(w.path("personal/" + p))
		for q := range rec.Conflicts {
			is = is || id != 0 && q != p && !w.then[q] && inode29(w.path("personal/"+q)) == id
		}
	})
	return is
}

// inode29 says which file is at the path, 0 for none.
func inode29(path string) uint64 {
	info, err := os.Lstat(path)
	if err != nil {
		return 0
	}
	st, _ := info.Sys().(*syscall.Stat_t)
	return st.Ino
}

func (w *walk29) isDark(p string) bool {
	info, err := os.Lstat(w.path("personal/" + p))
	return err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o400 == 0
}

// linked are the names of the files that have more than one, with the file.
func (w *walk29) linked() map[string]uint64 {
	out, n := map[string]uint64{}, map[uint64]int{}
	on := w.disk()
	w.open(func() {
		for p := range on {
			if !own29(p) {
				out[p] = inode29(w.path("personal/" + p))
				n[out[p]]++
			}
		}
	})
	maps.DeleteFunc(out, func(_ string, id uint64) bool { return n[id] < 2 })
	return out
}

// split says that a name of linked is another file by now, though it waits as before.
func (w *walk29) split(linked map[string]uint64, but string) {
	rec := w.record()
	w.open(func() {
		for p, id := range linked {
			if now := inode29(w.path("personal/" + p)); p != but && now != 0 && now != id && (rec.Held[p] || rec.Conflicts[p] != nil || rec.Uncertain[p] != nil) {
				w.wrong("split", "%s waits, and is no more the file it was, which had another name", p)
			}
		}
	})
}

// as is the name in names that is p, on a volume that takes two cases for one; else p.
func (w *walk29) as(p string, names map[string]string) string {
	if _, is := names[p]; is || !w.one {
		return p
	}
	for q := range names {
		if strings.EqualFold(p, q) {
			return q
		}
	}
	return p
}

func own29(p string) bool { return strings.HasPrefix(p, ".aeos") }

// copy29 is a copy of Q!: after how many of its moves and of the starts it was made, and whether the other PCs have it.
type copy29 struct {
	moves, starts int
	sent          bool
}

// at is where the text is; a copy of it is not it.
func (w *walk29) at(text string) (out []string) {
	for p, holds := range w.disk() {
		if _, copied := w.copies[p]; copied && text == "Q!" {
			continue
		}
		if strings.Contains(holds, text) && !own29(p) {
			out = append(out, p)
		}
	}
	slices.Sort(out)
	return out
}

func (w *walk29) shut(p string) bool { // nobody can list the directory p is in
	return slices.ContainsFunc(upTo(p)[1:], func(d string) bool {
		info, err := os.Lstat(w.path("personal/" + d))
		return err == nil && info.IsDir() && info.Mode().Perm()&0o400 == 0
	})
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
		if named[p] = true; RuleOf(why) == whyHeld {
			waits[p] = true
		}
	}
	return waits, named
}

// upTo are p and the directories it is in.
func upTo(p string) []string {
	out := []string{p}
	for d := filepath.Dir(p); d != filepath.Dir(d); d = filepath.Dir(d) { // (up to "." or "/")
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
				if strings.Contains(c, text) && w.waits[text] && !w.free[text] && w.other[text].at != p && w.other[text].too != p && w.rev[p] != c { // (what the revision had at that very name is no new sending)
					w.wrong("published"+w.near[text], "%s at %s", text, p)
				}
			}
		}
		for p, c := range files {
			if is := w.record(); w.was != nil && c != w.rev[p] && (w.was.Held[p] && is.Held[p] || w.was.Conflicts[p] != nil && string(w.was.Conflicts[p]) == string(is.Conflicts[p])) {
				w.wrong("published what waits", "%s, which the record held before the look and holds after it: %q", p, c)
			}
		}
		_, still := files["q.md"] // another file that its user put there: an ordinary save, and no removal
		at := w.at("Q!")
		goes, before := false, false // it went with the removal; a copy did that was there before it was moved, and not sent at a start since
		for p, c := range files {
			if is, copied := w.copies[p]; copied {
				before = before || !is.sent && is.moves < w.moved29 && is.starts < w.started
				is.sent = true
				w.copies[p] = is
			} else {
				goes = goes || strings.Contains(c, "Q!")
			}
		}
		if alone := !still && !w.free["Q!"] && !w.gone["Q!"] && !goes && strings.Contains(w.rev["q.md"], "Q!"); alone && len(at) > 0 {
			switch as := w.item20(at); {
			case as == itemConflict || as == itemDark || as != "" && !w.moved && (!w.plain || as == itemDir || as == itemFile || slices.Contains(openItem20, as)):
				w.counts[as]++
			case w.moved && before && w.movedAt >= w.startedAt: // (a look between the move and the start tells of it: rule 10 of ADR-037. report28_walk_test.go is stricter)
				w.counts[copyBefore]++
			case w.moved:
				w.wrong("removed", "q.md went from the other PCs, and is at %v", at)
			case w.back:
				w.counts[letBack]++
			default:
				w.wrong("removed", "q.md went from the other PCs, and nothing keeps %v from them (%q)", at, as)
			}
		}
		w.rev = files
	}
	w.sent = len(w.plane.published)
	rec, before := w.record(), w.both
	w.both = false
	for p, held := range rec.Held {
		_, conflicting := rec.Conflicts[p]
		_, marked := rec.Uncertain[p]
		dir := false // then that is what waits there, and the revision's file is gone
		w.open(func() {
			info, err := os.Lstat(w.path("personal/" + p))
			dir = err == nil && info.IsDir()
		})
		if held && rec.Files[p] != "" && !rec.Unplaced[p] && !conflicting && !marked && !dir {
			if slices.ContainsFunc(slices.Collect(maps.Keys(rec.Uncertain)), func(q string) bool { return strings.EqualFold(p, q) && !w.answered[q] }) {
				if w.both = true; !before { // (730172: the end of the walk gives the commands)
					w.counts[letBoth]++
				}
			} else {
				w.wrong("both", "%s waits, and is the revision's file in place", p)
			}
		}
		if held && !named[p] {
			w.wrong("not shown", "%s waits", p)
		}
	}
	if ended {
		for _, p := range w.told {
			if _, conflicting := rec.Conflicts[p]; rec.Held[p] && !conflicting {
				if slices.ContainsFunc(inOrder(waits), func(q string) bool {
					return q != p && !w.then[q] && !rec.Held[q] && slices.ContainsFunc(upTo(p), func(at string) bool { return strings.EqualFold(at, q) })
				}) {
					w.counts["not asked: another name of its class is to be decided since the command"]++
					continue
				}
				if w.conflictSince(p, rec) {
					w.counts["not asked: another name of that very file is in conflict since the command"]++
					continue
				}
				w.wrong("not told", "%s is held, and the command said that it goes out", p)
			}
		}
		if w.told = nil; w.owed != nil {
			w.split(w.owed, "")
			w.owed = nil
		}
		for text, name := range w.other {
			w.waits[text] = false
			w.counts[name.as]++
			delete(w.renamed, text)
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
			if both := strings.HasPrefix(text, "E") && w.bothChanged(p) && !rec.Held[p] && rec.Uncertain[p] == nil; both {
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
			if !w.shut(name) && slices.ContainsFunc(w.at(text), func(p string) bool { return p != name && !w.shut(p) }) {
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
			if _, any := on[w.as(p, on)]; !any && named[p] && !w.shut(p) && !w.asked["the other PC's "+p] {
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
	record := w.record()
	w.was = &record
	records := filepath.Join(w.stateDir, "config", w.personal.ID)
	with := func(planted func(string, string) error) func(string, string) error {
		return func(step, p string) error {
			if w.surveyed(); planted != nil {
				return planted(step, p)
			}
			return nil
		}
	}
	w.syncer.fault, w.syncer.observe = with(w.syncer.fault), with(w.syncer.observe)
	if how != "" {
		at := func(string, string) error {
			w.surveyed()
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
	if at := w.at("Q!"); w.dim && len(at) > 0 && !w.shut(at[0]) {
		w.moved, w.said = w.moved && w.own && (w.seen || w.anew), false // it can be listed again
		w.plain = !w.moved
	}
	dim := w.dim
	w.dim = false
	inQ := strings.Contains(before["q.md"], "Q!")
	ended, stopped := false, true
	defer w.remembers()
	if w.waitedFor(w.patience, func() {
		w.stoppable(func() {
			err := w.once()
			if ended, stopped = err == nil && !hit, false; err != nil {
				w.say("  (%v)", strings.ReplaceAll(err.Error(), w.syncDir, ""))
			}
		})
	}) {
		w.wrong("a look hangs", "until the pipe is opened")
	}
	_ = os.Chmod(records, 0o700)
	w.syncer.fault, w.syncer.observe = nil, nil
	ended = ended && !w.journalLeft(w.personal)
	now := w.record()
	if dim && !ended && now.Uncertain["q.md"] == nil && MovedTo(now.Why["q.md"]) == "" {
		w.dim = true // it wrote no word of the file: as if it had not come by (936607)
	}
	w.say("look %s %d, to its end %v: held %v conflicts %v uncertain %v unplaced %v files %v status %v", how, n, ended, now.Held, inOrder(keys(now.Conflicts)), inOrder(keys(now.Uncertain)), inOrder(now.Unplaced), inOrder(keys(now.Files)), w.statusOf(w.personal).Unsynced)
	// Nothing of a revision is put in a directory that waits as a whole, before the record
	// says of each file in it that it waits: also where the look stopped in between.
	after := w.disk()
	for _, text := range texts29 {
		if !w.waits[text] || w.free[text] || !w.whole[text] {
			continue
		}
		for _, at := range w.at(text) {
			if now.Held[at] || now.Conflicts[at] != nil || now.Uncertain[at] != nil || !strings.EqualFold(filepath.Dir(at), "m") {
				continue // (a second name of it is elsewhere, and says nothing of that directory)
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
		w.starts()
	} else if ended {
		w.fresh, w.back, w.others, w.ended = false, false, nil, w.ended+1
		w.seen, w.anew = inQ && strings.Contains(after["q.md"], "Q!") && w.inPlace("q.md"), false
		w.listed, w.closed, w.had = map[string]bool{}, map[string]bool{}, map[string]bool{}
		for p := range after {
			w.had[p] = !w.shut(p)
		}
		w.open(func() {
			_ = filepath.WalkDir(w.path("personal"), func(p string, e fs.DirEntry, err error) error {
				if d, below := strings.CutPrefix(p, w.path("personal")+"/"); err == nil && e.IsDir() && below {
					w.listed[d] = true
				}
				return nil
			})
		})
		w.said = w.moved
		maps.DeleteFunc(w.listed, func(d string, _ bool) bool {
			if w.shut(d + "/x") {
				w.closed[d] = true
			}
			return w.closed[d]
		})
	}
	w.judge(ended)
}

const (
	cameDir29 = "--mine, and a directory has come to the name: it lets go of nothing in there"
)

// starts: it is another Worker now, which remembers nothing. It has the record, whose date is that of the last survey that
// was written down, and the inode change times tell what was moved since. So it asks as the other one would have, whatever
// wrote the record in between (934601).
func (w *walk29) starts() {
	w.seen, w.anew, w.fresh = false, false, true
}

// moves says what the next look can know of Q!, which was moved to the name b, where there was
// something (any) or not, and which nobody can see where it is shut.
//
// It comes where it waits only for another case of the name, or for one of a directory; or at
// a name that was empty when a look last said what is there; or below one that waits and that no
// look has listed yet as a directory: the record says so, and no removal goes alone, whatever
// becomes of the file, and whoever looks. In a directory that nobody can list nobody sees it, and
// whoever looks while that is so says it. At any other name that waits only a Worker can tell that
// has seen the file at its old name (own): whatever waits there and is a file that its last look did not see
// may be it, however it was saved. So can another Worker that looks for the first time (starts).
func (w *walk29) moves(b string, any, shut bool) {
	w.plain, w.rest = false, false
	w.case20 = otherCase29(w.rev, b)
	waits, _ := w.shown()
	why, rec := w.statusOf(w.personal).Unsynced, w.record()
	maps.DeleteFunc(waits, func(q string, _ bool) bool { // a command let go of it since the last look: an ordinary name
		return !rec.Held[q] && rec.Uncertain[q] == nil && rec.Conflicts[q] == nil
	})
	own := waits[b] || rec.Held[b] // also one that nobody could look at
	known, marked := false, false
	for _, at := range upTo(b) {
		known = known || !any && rec.emptyWhenMarked(at)
		for q := range waits {
			if !own && q != at && strings.EqualFold(q, at) && !w.bothChanged(q) {
				known = true
			}
		}
		if at != b && rec.Uncertain[at] != nil {
			marked = true
		} else if at != b && (rec.Held[at] || rec.Conflicts[at] != nil && !w.bothChanged(at)) && RuleOf(why[at]) != whyCase {
			known = true
		}
	}
	switch own = (own || marked) && !w.inPlace(b); {
	case known:
		w.moved, w.said = true, true
	case shut && (w.seen || w.anew || w.fresh):
		w.moved, w.said, w.dim, w.own = true, true, true, own
	case own && !w.back:
		w.moved, w.said = true, false
	default:
		w.rest = !own && !shut
	}
}

// speaks says whether the record has a word for the name p, in any case.
func (r record29) speaks(p string) bool {
	is := func(q string) bool { return strings.EqualFold(p, q) }
	return slices.ContainsFunc(slices.Collect(maps.Keys(r.Held)), is) || slices.ContainsFunc(slices.Collect(maps.Keys(r.Conflicts)), is) || slices.ContainsFunc(slices.Collect(maps.Keys(r.Uncertain)), is)
}

func (w *walk29) lets(paths []string, all bool, named map[string]bool) {
	w.t.Helper()
	held := w.record().Held
	below := func(p, at string, is func(d string) bool) bool { // one of the directories between the two is so
		return slices.ContainsFunc(upTo(at)[1:], func(d string) bool { return strings.HasPrefix(d, p+"/") && is(d) })
	}
	for _, text := range append([]string{"Q!"}, texts29...) {
		for _, at := range w.at(text) {
			for _, p := range paths {
				p = strings.TrimSuffix(p, "/")
				if at != p && slices.ContainsFunc(upTo(at), func(d string) bool { return d != p && strings.EqualFold(d, p) }) {
					w.near[text] = "-after a command for another case of its name"
				}
				switch {
				case at == p && (!all || named[p]):
					w.free[text] = true
				case w.one && !all && strings.EqualFold(at, p): // the volume takes the two for one, and that is the file at p
					w.free[text] = true
				case strings.HasPrefix(at, p+"/") && !all && !w.shut(at):
					w.free[text] = true
				case all && below(p, at, func(d string) bool { return w.closed[d] && held[d] }): // that directory waits by its own name, and still does
				case all && strings.HasPrefix(at, p+"/") && w.listed[p] && !below(p, at, func(d string) bool { return w.closed[d] }) && (!w.had[at] || text == "Q!" && !w.before.speaks(at)):
					// It goes out by itself: it is new in a directory that a look has listed (a second name:
					// 873975, 880527). In one below that, which the look could not list, it may have been.
					// And so does q.md, renamed into it, that a look saw there and gave no word (216).
					w.counts["not asked: it is new in a directory that was listed"]++
				case all && !w.free[text] && !named[at] && (at == p || strings.HasPrefix(at, p+"/")):
					w.wrong("unshown", "add --all let go of %s, and %s is there, which nothing showed", p, at)
				}
			}
		}
	}
}

// command does what a command does, at a desk of its own, and fails, stops or can write no
// record from its step n on (how; n above 100, for the first steps). It says what that came to.
func (w *walk29) command(how string, n int, do func(d *desk) error) error {
	d, err := openDesk(context.Background(), w.stateDir)
	if err != nil {
		return err
	}
	d.close()
	records, calls := filepath.Join(w.stateDir, "config", w.personal.ID), 0
	_, err = w.commanded(func(string, string) error {
		if calls++; how == "" || calls != n/100 {
			return nil
		}
		switch how {
		case "stops":
			panic(crash{})
		case "fails":
			return errors.New("the disk said no")
		}
		return os.Chmod(records, 0o500)
	}, do)
	_ = os.Chmod(records, 0o700)
	return err
}

const stopped29s = "stopped" // what env.commanded says of a command that was stopped

// after says what is wrong with what a command left that was told names, and let go of the
// paths, or failed (err). was and linked are the record and the files of before.
func (w *walk29) after(names, paths []string, err error, was record29, linked map[string]uint64, theirs string) (let []string) {
	rec := w.record()
	if err == nil {
		for _, p := range paths {
			if p = strings.TrimSuffix(p, "/"); rec.Held[p] {
				w.wrong("said done", "%s, and the record says that it is held", p)
			}
		}
		return paths
	}
	same := func(a, b map[string]json.RawMessage) bool {
		return slices.Equal(slices.Sorted(maps.Keys(a)), slices.Sorted(maps.Keys(b)))
	}
	same2 := maps.Equal(was.Held, rec.Held) && same(was.Conflicts, rec.Conflicts) && same(was.Uncertain, rec.Uncertain)
	if stopped := err.Error() == stopped29s; stopped || w.journalLeft(w.personal) {
		if w.owed = linked; !same2 && stopped { // all of it was done
			for _, p := range names {
				if was.Held[p] && !rec.Held[p] || was.Conflicts[p] != nil && rec.Conflicts[p] == nil || was.Uncertain[p] != nil && rec.Uncertain[p] == nil {
					let = append(let, p)
				}
			}
			for _, p := range names {
				if waited := was.Held[p] || was.Conflicts[p] != nil || was.Uncertain[p] != nil; waited && !w.every && len(let) > 0 && !slices.Contains(let, p) {
					w.wrong("half done", "the command stopped, and let go of %q of %q", let, names)
				}
			}
			return let
		}
	} else {
		w.split(linked, theirs)
	}
	if !w.every && len(paths) > 0 {
		w.wrong("failed", "the command names %v as done, and failed: %v", paths, err) // (only --all does a part)
	}
	if !same2 && paths == nil {
		w.wrong("failed", "the command failed, and what waits is another: held %v and %v, conflicts %v and %v, uncertain %v and %v", inOrder(was.Held), inOrder(rec.Held), inOrder(keys(was.Conflicts)), inOrder(keys(rec.Conflicts)), inOrder(keys(was.Uncertain)), inOrder(keys(rec.Uncertain)))
	}
	return paths
}

// step does one of the steps. One that hangs is said, whatever hangs in it; and neither a look nor
// a command moves or takes away what is no file and no directory: that is its user's.
func (w *walk29) step(s step29) {
	w.t.Helper()
	was := w.standing()
	if w.waitedFor(3*w.patience, func() { w.does(s); w.spoils("a step") }) {
		w.wrong("a step hangs", "%v, until the pipe is opened", s)
	}
	if now := w.standing(); slices.Contains([]string{"look", "restart", "add", "mine", "theirs"}, s.do) && !maps.Equal(was, now) {
		w.wrong("what stands there", "%v before %v, and %v after it", was, s, now)
	}
}

// waitedFor does something, and says whether it had not ended after so long: then the pipes at the
// names of directories are opened until it does, so that the walk goes on and has a name.
func (w *walk29) waitedFor(long time.Duration, do func()) (hung bool) {
	over, gone := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(gone)
		for late := time.After(long); ; late = time.After(time.Second) {
			select {
			case <-over:
				return
			case <-late:
				hung = true
				for _, d := range dirs29 {
					letGo(w.path("personal/" + d))
				}
			}
		}
	}()
	defer func() {
		close(over)
		if <-gone; hung { // what hangs once does it again in this walk, and that is said already
			w.patience = time.Second
		}
	}()
	do()
	return
}

// standing is what is no file and no directory, by its name: a pipe or a link, and which one.
func (w *walk29) standing() map[string]string {
	out := map[string]string{}
	names, _ := os.ReadDir(w.path("personal"))
	for _, e := range names {
		if !e.IsDir() && !e.Type().IsRegular() {
			out[e.Name()] = fmt.Sprintf("%s %d", e.Type(), inode29(w.path("personal/"+e.Name())))
		}
	}
	return out
}

// read29 reads a file, and nothing that is none: what reads a pipe waits for one who writes, and
// the walk with it (810013). A pipe holds nothing that somebody put there, as a directory does not.
func read29(at string) ([]byte, error) {
	f, err := os.OpenFile(at, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	if info, err := f.Stat(); err != nil || !info.Mode().IsRegular() {
		return nil, errors.Join(err, errors.New("it is no file: "+at))
	}
	return io.ReadAll(f)
}

func (w *walk29) does(s step29) {
	w.t.Helper()
	if s.do != "look" || s.a != "" {
		w.told, w.owed = nil, nil
	}
	in := func(p string) string { return w.path("personal/" + p) }
	holds := func(p string) (string, bool) {
		b, err := read29(in(p))
		if errors.Is(err, fs.ErrPermission) {
			b, err = []byte(w.dark[inode29(in(p))]), nil
		}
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
		hidden, unseen := w.shut(at[0]), w.shut(s.b)
		w.open(func() {
			if info, err := os.Lstat(in(s.b)); err == nil && info.IsDir() {
				return
			}
			from, under := at[0], filepath.Dir(s.b)
			if s.a == "Q!" && from != "q.md" {
				return
			}
			// (The volume may take the two for one: then it only gets another case.)
			itself := w.one && strings.EqualFold(from, s.b)
			was, any := holds(s.b)
			if any && !itself && (ofUser29(was) && s.a != "Q!" || w.inPlace(w.as(s.b, w.disk()))) {
				return
			}
			if from == under || w.one && strings.EqualFold(from, under) { // into a directory of its own name
				if os.Rename(in(from), w.path("x")) != nil {
					return
				}
				if err := errors.Join(os.Mkdir(in(under), 0o755), os.Rename(w.path("x"), in(s.b))); err != nil {
					w.t.Fatal(err)
				}
			} else {
				_ = os.MkdirAll(in(under), 0o755)
				if os.Rename(in(from), in(s.b)) != nil {
					return
				}
			}
			if to := w.at(s.a); !slices.Contains(to, s.b) && len(to) > 0 { // it has the name there was
				s.b = to[0]
			}
			w.say("mv %s %s", from, s.b)
			if s.a == "Q!" {
				w.moved29++
				w.movedAt = w.ended
			}
			w.that = from
			before := w.renamed[s.a]
			if delete(w.renamed, s.a); s.a != "Q!" {
				waits, _ := w.shown()
				held := w.record().Held
				switch {
				case w.speaksOf(s.b):
				case strings.HasPrefix(before.as, as38) && before.at == from:
					w.renamed[s.a] = name29{at: s.b, as: before.as}
				case strings.EqualFold(from, s.b):
				case waits[from], held[from]: // (the status has another word for one that cannot be read: 837720; renamed again before a look: 762643)
					as, rec := as38, w.record()
					if !held[from] && rec.Conflicts[from] != nil {
						as = conflict38
					} else if !held[from] {
						as = marked38
					}
					w.renamed[s.a] = name29{at: s.b, as: as}
				case hidden && slices.ContainsFunc(upTo(s.b)[1:], func(d string) bool { return held[d] && d != from && strings.EqualFold(d, from) }):
					w.renamed[s.a] = name29{at: s.b, as: asBelow} // (706180)
				}
			}
			if s.a == "Q!" {
				for _, text := range texts29 { // its user gives that one away
					w.gone[text] = w.gone[text] || strings.Contains(was, text)
					w.safe[was] = true
				}
				if w.ended > w.freed {
					w.free["Q!"] = false // what its user said was of the move before
				}
				w.moves(s.b, any, unseen)
			}
			if rec := w.record(); !itself && w.inPlace(s.b) && rec.Uncertain[s.b] == nil && (rec.Conflicts[s.b] == nil || w.bothChanged(s.b)) { // of the revision: an edit of that file
				w.free[s.a] = true
				w.counts[intoScope]++
			}
		})
	case "mvdir":
		to := strings.ToUpper(s.a)
		if to == s.a {
			to = strings.ToLower(s.a)
		}
		if _, err := os.Lstat(in(to)); err == nil && !w.one {
			return
		}
		for p := range w.disk() { // a name of the revision is an edit
			if rest, below := strings.CutPrefix(p, s.a+"/"); below && w.inPlace(to+"/"+rest) {
				return
			}
		}
		if os.Rename(in(s.a), in(to)) == nil {
			w.say("mv %s %s", s.a, to)
			for text, name := range w.links { // the names have that case too
				if rest, below := strings.CutPrefix(name, s.a+"/"); below {
					w.links[text], w.linkDir[text] = to+"/"+rest, true
				}
			}
			for text, name := range w.renamed {
				if rest, below := strings.CutPrefix(name.at, s.a+"/"); below {
					w.renamed[text] = name29{at: to + "/" + rest, as: name.as}
				}
			}
		}
	case "put":
		w.n++
		text := map[string]string{"new": fmt.Sprintf("new%d\n", w.n), "bin": "\x00bin\n", "same1": "same1\n", "same2": "same2\n", "Q!": fmt.Sprintf("Q! own %d\n", w.n)}[s.b]
		if s.b == "Q!" && len(w.at("Q!")) > 0 {
			return
		}
		w.open(func() {
			if _, err := os.Lstat(in(s.a)); err == nil {
				return
			}
			if os.MkdirAll(filepath.Dir(in(s.a)), 0o755) == nil && os.WriteFile(in(s.a), []byte(text), 0o644) == nil {
				w.say("write %q to %s", text, s.a)
				if s.b == "Q!" { // an edit of that file
					w.moved, w.free["Q!"], w.gone["Q!"] = false, false, false
				}
			}
		})
	case "dark": // nobody can read it any more
		w.open(func() {
			at := w.at(s.a)
			if strings.HasSuffix(s.a, ".md") {
				at = []string{s.a}
			}
			for _, p := range at {
				if c, any := holds(p); any && !w.isDark(p) {
					w.dark[inode29(in(p))] = c
					w.say("chmod 0 %s: %v", p, os.Chmod(in(p), 0))
				}
			}
		})
	case "light":
		w.light()
	case "mkdir":
		w.open(func() {
			if _, err := os.Lstat(in(s.a)); err == nil || os.MkdirAll(in(s.a), 0o755) != nil {
				return
			}
			w.say("mkdir %s", s.a)
			if s.b != "" {
				w.n++
				_ = os.WriteFile(in(s.a+"/x.md"), fmt.Appendf(nil, "new%d\n", w.n), 0o644)
				w.say("write new%d to %s/x.md", w.n, s.a)
			}
		})
	case "rm":
		w.open(func() {
			if info, err := os.Lstat(in(s.a)); err == nil && info.IsDir() {
				for _, c := range w.below(s.a) {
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
	case "stands": // what is no file and no directory, at the name of a directory
		if _, err := os.Lstat(in(s.a)); err == nil {
			return
		}
		put := func(at string) error { return os.Symlink(s.a, at) }
		switch s.b {
		case "pipe":
			put = func(at string) error { return syscall.Mkfifo(at, 0o600) }
		case "link to nothing":
			put = func(at string) error { return os.Symlink("nothing", at) }
		}
		if put(in(s.a)) == nil {
			w.counts["a "+s.b+" at the name of a directory"]++
			w.say("a %s at %s", s.b, s.a)
		}
	case "clears":
		w.clears(s.a)
	case "chmod":
		if info, err := os.Lstat(in(s.a)); err == nil && info.IsDir() && os.Chmod(in(s.a), fs.FileMode(s.n)) == nil {
			w.say("chmod %o %s", s.n, s.a)
		}
	case "edit": // what its user has over a file of the revision
		text, p := texts29[2+s.n], []string{"k.md", "d/k.md"}[s.n]
		w.open(func() {
			if was, any := holds(p); any && !w.isDark(p) && !ofUser29(was) && len(w.at(text)) == 0 && !w.gone[text] && w.inPlace(p) {
				w.n++
				_ = os.WriteFile(in(p), fmt.Appendf(nil, "%s %d\n", text, w.n), 0o644)
				w.say("edit %s: %s", p, text)
			}
		})
	case "save":
		at := w.at(s.a)
		if len(at) != 1 || w.isDark(at[0]) && s.b == "in place" {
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
			if s.a == "Q!" && s.b != "in place" { // not the file a look saw
				w.anew, w.seen = w.anew || w.seen, false // until a look sees this one in place
			}
		})
	case "ln":
		at, to := w.at(s.a), s.b
		if to == "" {
			to = "l" + strings.ToLower(s.a[:2]) + ".md"
		}
		if len(at) != 1 || w.inPlace(to) {
			return
		}
		w.open(func() {
			_ = os.MkdirAll(filepath.Dir(in(to)), 0o755)
			if os.Link(in(at[0]), in(to)) == nil {
				w.links[s.a], w.linkDir[s.a] = to, false
				w.say("ln %s %s", at[0], to)
			}
		})
	case "peer":
		r := rand.New(rand.NewPCG(uint64(s.n), 7))
		w.n++
		files := map[string]string{"z.md": fmt.Sprintf("z%d\n", w.n)}
		if r.IntN(6) > 0 && s.a != "q none" || s.a == "q other" {
			files["q.md"] = "Q!\n"
		}
		if s.a == "q other" {
			files["q.md"] = fmt.Sprintf("Q! peer%d\n", w.n)
		}
		for i, g := range names29 {
			if r.IntN(2) == 0 || i == 4 && s.b != "with x" || s.a == "none" {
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
		if w.others == nil {
			w.others = map[string]bool{}
		}
		for _, of := range []map[string]string{files, w.rev} {
			for p := range of {
				if files[p] != w.rev[p] {
					w.others[strings.ToLower(p)] = true
				}
			}
		}
		w.rev = files
		for _, c := range files {
			w.safe[c] = true
		}
		w.say("revision %q", files)
	case "look":
		w.look(s.a, s.n)
	case "copy": // of the file that the revision has
		if c := w.rev["q.md"]; strings.Contains(c, "Q!") {
			w.n++
			p := fmt.Sprintf("copy%d.md", w.n)
			aStep() // (the record gives it a time, and so does what comes after)
			if w.copies == nil {
				w.copies = map[string]copy29{}
			}
			w.copies[p] = copy29{moves: w.moved29, starts: w.started}
			w.write("personal/"+p, c)
			aStep()
			w.say("write %q to %s", c, p)
		}
	case "hides": // what nobody can see into is at the old name
		if os.Mkdir(in("q.md"), fs.FileMode(s.n)) == nil {
			w.hid = true
			w.say("mkdir -m %o q.md", s.n)
		}
	case "shows":
		w.shows()
	case "away", "back": // the Control Plane
		if w.plane.publishErr = nil; s.do == "away" {
			w.plane.publishErr = errors.New("nobody is there")
		}
		w.say("the Control Plane is %s", s.do)
	case "restart":
		w.started++
		w.startedAt = w.ended
		w.restart()
		w.say("restart")
		w.starts()
	case "add":
		waits, named := w.shown()
		var names []string
		if s.a != "all" {
			p := pickOf(waits, s.n%100)
			if s.n%100 >= 45 {
				p = all29[s.n%100%len(all29)]
			}
			if s.a == "that" {
				p = w.that
			} else if s.a == "m" || s.a == "d" {
				p = s.a
			}
			if p == "" {
				return
			}
			if names = []string{p}; s.a == "class" { // all that is there by that name, in any case
				for q := range w.disk() {
					if q != p && strings.EqualFold(p, q) {
						names = append(names, q)
					}
				}
				slices.Sort(names)
			}
		}
		was, linked, asked := w.record(), w.linked(), names
		if names == nil {
			asked = inOrder(was.Held)
		}
		for q := range was.Held {
			if slices.ContainsFunc(names, func(p string) bool { return strings.HasPrefix(q, p+"/") }) {
				asked = append(asked, q)
			}
		}
		var a Added
		var err error
		if s.b == "" {
			a, err = Add(context.Background(), w.stateDir, names, names == nil)
		} else {
			err = w.command(s.b, s.n, func(d *desk) (err error) { a, err = d.add(names, names == nil); return err })
		}
		w.say("add %v %s %d: %v, %v", names, s.b, s.n/100, a.Paths, err)
		w.every = names == nil
		let := w.after(asked, a.Paths, err, was, linked, "")
		w.every, w.before = false, was
		w.lets(let, names == nil, named)
		for _, p := range let {
			if p = strings.TrimSuffix(p, "/"); !w.touchedByOthers(p) {
				w.told = append(w.told, p)
			}
		}
		w.then, _ = w.shown()
		w.judge(false)
	case "mine", "theirs":
		waits, _ := w.shown()
		p := pickOf(waits, s.n%100)
		if s.a == "that" {
			p = w.that
		} else if s.a == "conflict" { // something that is to be decided, and not only held
			rec := w.record()
			p = pickOf(keys(maps.Collect(func(yield func(string, json.RawMessage) bool) {
				for _, of := range []map[string]json.RawMessage{rec.Conflicts, rec.Uncertain} {
					for q, c := range of {
						if !yield(q, c) {
							return
						}
					}
				}
			})), s.n%100)
		} else if s.a != "" {
			p = s.a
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
		gives, any := holds(p)
		if any && s.do == "theirs" {
			w.safe[gives] = true
		}
		was, linked, theirs, file := w.record(), w.linked(), "", inode29(in(p))
		if s.do == "theirs" {
			theirs = p
		}
		// A directory came to a name in conflict at which nothing was: --mine says of the file that
		// is gone, and of nothing in there. The name stays while the directory does (ADR-037, "The
		// contract of ADR-016 decision 7": path.case_conflict), and what is below waits as before.
		info, err := os.Lstat(in(p))
		came := err == nil && info.IsDir() && was.Conflicts[p] != nil
		var did Resolved
		if err = nil; s.b == "" {
			did, err = ResolveIn(context.Background(), w.stateDir, ScopePersonal, p, s.do == "mine")
		} else {
			err = w.command(s.b, s.n, func(d *desk) (err error) {
				_, conflicting := d.l.Conflicts[p]
				waits := d.l.marks(p)
				if !waits && d.l.waits(p) {
					return errors.New("it is below a path that waits for a decision") // as ResolveIn has it
				}
				did, err = d.resolve(context.Background(), p, s.do == "mine", conflicting, waits)
				return err
			})
		}
		w.say("resolve --%s %s %s %d: %v, beside %q", s.do, p, s.b, s.n/100, err, did.Beside)
		done := err == nil || len(w.after([]string{p}, nil, err, was, linked, theirs)) > 0
		if done && s.do == "mine" {
			if beside := did.Beside != "" || err != nil && w.record().Held[p]; !beside && came {
				w.counts[cameDir29]++
			} else if !beside {
				w.lets([]string{p}, false, nil)
				if !w.touchedByOthers(p) { // what another PC removed in the meantime is held
					w.told = []string{p}
				}
			} else if waits, _ := w.shown(); !waits[p] {
				w.wrong("not told", "%s waits, as --mine says, and the status does not show it", p)
			}
		}
		if done && p == "q.md" {
			// What is there goes out: said of the file, and not of that it is gone.
			keeps := s.do == "mine" && any && strings.Contains(gives, "Q!")
			w.back, w.freed = s.do == "theirs", w.ended
			if w.free["Q!"] = !keeps; keeps {
				w.moved, w.said = false, false
				w.seen = w.seen && inode29(in(p)) == file // the command may have put another
			}
		}
		w.then, _ = w.shown()
		w.judge(false)
	}
}

// touchedByOthers says that another PC changed something by the name p in any case, above it or below, and no look has
// ended since.
func (w *walk29) touchedByOthers(p string) bool {
	p = strings.ToLower(p)
	for q := range w.others {
		if p == q || strings.HasPrefix(p, q+"/") || strings.HasPrefix(q, p+"/") {
			return true
		}
	}
	return false
}

// item20 says why Q!, which is at the names at, did not go with the removal of q.md: a reason of ADR-037, "what waits for
// approval", 20 (owner decision 36, 2-2) or of owner decision 42, 4, each of them accepted for a time, or one that nobody
// has accepted. "": nothing says it.
func (w *walk29) item20(at []string) string {
	rec, why, as := w.record(), w.statusOf(w.personal).Unsynced, ""
	for _, p := range at {
		switch {
		case rec.Conflicts[p] != nil:
			return itemConflict
		case w.isDark(p) && !w.speaksOf(p) && !rec.Held[p]:
			return itemDark
		case w.shut(p) && !w.speaksOf(p):
			as = itemShut
		case RuleOf(why[p]) == whyCase:
			switch is := otherCase29(w.rev, p); {
			case is.dir && w.case20.dir:
				as = itemDir
			case is.dir:
				as = lateDir
			case is.file != "" && w.bothChanged(is.file):
				as = earlyBoth
			case is.file != "" && w.case20.file == "":
				as = itemFile
			case is.file != "":
				as = earlyFile
			case is.under && w.case20.under:
				as = underFile
			case is.under:
				as = underLate
			case w.besideOwn(p):
				as = besideOwn
			}
		// (Of a name whose own file of before may be elsewhere too, no decision speaks: that is not let off.)
		case why[p] != "" && as == "" && why[p] != whyHeld && MovedTo(why[p]) == "" && rec.Uncertain[p] == nil:
			as = itemOther + why[p]
		}
	}
	return as
}

// otherCase is what the files of a revision have that differs from a name by case: a directory that it would be in, a file
// beside it, and a file at the name of a directory that it is in (under, by any case).
type otherCase struct {
	dir, under bool
	file       string
}

func otherCase29(names map[string]string, p string) (is otherCase) {
	for q := range names {
		if q != p && strings.EqualFold(q, p) && filepath.Dir(q) == filepath.Dir(p) {
			is.file = q
		}
		for _, d := range upTo(p)[1:] {
			is.under = is.under || strings.EqualFold(d, q)
			for _, e := range upTo(q)[1:] {
				is.dir = is.dir || d != e && strings.EqualFold(d, e)
			}
		}
	}
	return is
}

// besideOwn says that something of this PC that the revision does not have is there by another case of p, or of a
// directory p is in.
func (w *walk29) besideOwn(p string) bool {
	return slices.ContainsFunc(append(slices.Collect(maps.Keys(w.disk())), w.dirsHere()...), func(q string) bool {
		return w.rev[q] == "" && slices.ContainsFunc(upTo(p), func(d string) bool { return d != q && strings.EqualFold(d, q) })
	})
}

// lostWay says that a directory a file of the record is in is not there: it cannot be given
// back (its names in other cases were tried before).
func (w *walk29) lostWay() bool {
	for p := range w.record().Uncertain {
		if d := filepath.Dir(p); d != "." && !slices.ContainsFunc(append(w.dirsHere(), "."), func(is string) bool { return is == d || w.one && strings.EqualFold(is, d) }) {
			return true
		}
	}
	return false
}

func (w *walk29) dirsHere() (out []string) {
	root := w.path("personal")
	_ = filepath.WalkDir(root, func(at string, e fs.DirEntry, err error) error {
		if err == nil && e.IsDir() {
			rel, _ := filepath.Rel(root, at)
			out = append(out, rel)
		}
		return nil
	})
	return out
}

func (w *walk29) light() {
	w.open(func() {
		for p := range w.below("") {
			if w.isDark(p) {
				w.say("chmod 644 %s: %v", p, os.Chmod(w.path("personal/"+p), 0o644))
			}
		}
	})
}

// swap: what is at a is at b, and what was there is at a.
func (w *walk29) swap(a, b string) {
	a, b, by := w.path("personal/"+a), w.path("personal/"+b), w.path("x")
	first, second := os.Rename(a, by), os.Rename(b, a)
	if first == nil {
		second = errors.Join(second, os.Rename(by, b))
	}
	w.say("%s and %s have each other's names: %v, %v", a, b, first, second)
}

// gives has a directory get its other name, or the two each other's.
func (w *walk29) gives(d string) {
	if !w.one {
		w.swap(d, strings.ToUpper(d))
		return
	}
	names, _ := os.ReadDir(w.path("personal"))
	for _, e := range names {
		if to := map[string]string{d: strings.ToUpper(d), strings.ToUpper(d): d}[e.Name()]; to != "" {
			w.say("%s is %s: %v", e.Name(), to, os.Rename(w.path("personal/"+e.Name()), w.path("personal/"+to)))
		}
	}
}

// clears takes away what is no file and no directory at the name d.
func (w *walk29) clears(d string) {
	if info, err := os.Lstat(w.path("personal/" + d)); err == nil && !info.IsDir() && !info.Mode().IsRegular() {
		w.say("%s at %s is taken away: %v", info.Mode().Type(), d, os.Remove(w.path("personal/"+d)))
	}
}

// ends opens everything, lets the Worker look, and takes away what kept a text from going
// out; then its user answers whatever the status asks.
// shows takes away the directory that hides put at q.md.
func (w *walk29) shows() {
	if info, err := os.Lstat(w.path("personal/q.md")); err == nil && info.IsDir() && w.hid && os.Chmod(w.path("personal/q.md"), 0o755) == nil {
		w.hid = false
		w.say("rmdir q.md: %v", os.Remove(w.path("personal/q.md")))
	}
}

func (w *walk29) ends() {
	w.t.Helper()
	w.shows()
	w.plane.publishErr = nil
	for _, d := range dirs29 {
		w.clears(d)
		_ = os.Chmod(w.path("personal/"+d), 0o755)
	}
	w.light()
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
			w.gives(d)
		}
		for range 6 {
			w.look("", 0)
		}
		if w.journalLeft(w.personal) {
			for _, d := range give {
				w.gives(d)
			}
		} else {
			w.counts["a directory was given its name back"]++
		}
	}
	if w.journalLeft(w.personal) && w.lostWay() {
		w.setsAside()
		return
	}
	if w.both {
		w.answers()
		w.look("", 0)
	}
	_, named := w.shown()
	on, lower := w.disk(), map[string]bool{}
	for p := range named {
		lower[strings.ToLower(p)] = true
	}
	for p, want := range w.rev { // what keeps it out is shown, or it is itself
		if on[w.as(p, on)] != want && p != "q.md" && !slices.ContainsFunc(upTo(p), func(d string) bool { return lower[strings.ToLower(d)] }) {
			w.wrong("not here", "%s of the revision, and nothing says so", p)
		}
	}
	for p, c := range w.disk() {
		if !own29(p) && !ofUser29(c) && p != "z.md" {
			_ = os.Remove(w.path("personal/" + p))
			w.say("rm %s", p)
		}
	}
	for _, p := range slices.Concat([]string{"m/s.md", "m/S.md"}, all29) {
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
	said := ""
	for range 5 {
		if waits, _ := w.shown(); len(waits) == 0 {
			break
		}
		said = w.answers()
		w.look("", 0)
		w.look("", 0)
	}
	// Of two names that a revision cannot both hold, and of one at which another PC has a file
	// and something else than a file is here, the commands say: move it out of the directory.
	if waits, _ := w.shown(); len(waits) > 0 {
		w.counts["moved out by hand, as the commands say"]++
		for i, p := range inOrder(waits) {
			if saysMove(said, p) {
				w.say("%s is moved out: %v", p, os.Rename(w.path("personal/"+p), w.path(fmt.Sprintf("out%d", i))))
			}
		}
		for range 4 {
			w.look("", 0)
		}
	}
	if waits, _ := w.shown(); len(waits) > 0 {
		w.wrong("no way out", "%v", inOrder(waits))
	}
}

// answers gives the commands that end what the status shows, and returns what add --all said.
func (w *walk29) answers() string {
	st := w.statusOf(w.personal)
	ask := map[string]bool{} // one that is marked is with the conflicts, too
	for _, c := range st.Conflicts {
		ask[c.Path] = true
	}
	for _, c := range st.Uncertain {
		ask[c.Path] = true
	}
	for _, p := range inOrder(ask) {
		err := Resolve(context.Background(), w.stateDir, p, true)
		w.say("resolve --mine %s: %v", p, err)
		if w.answered[p] = err == nil; err == nil {
			w.letGo(p)
		} else {
			if _, at, is := strings.Cut(err.Error(), p+" would be in "); is {
				at, _, _ = strings.Cut(at, ", which is a file here")
				w.takesOut(p, at)
			} else if strings.Contains(err.Error(), "a directory it would be in is here under another spelling of its name: give that directory the name it has in this path") {
				w.respells(p, w.as(p, w.disk()), true)
			} else if at := w.as(p, w.disk()); at != p && strings.Contains(err.Error(), saysCase29) {
				w.respells(p, at, false)
			}
		}
	}
	a, err := Add(context.Background(), w.stateDir, nil, true)
	w.say("add --all: %v, %v", a.Paths, err)
	for _, text := range append([]string{"Q!"}, texts29...) {
		w.free[text] = true
	}
	w.spoils("answered")
	return fmt.Sprint(err)
}

// takesOut does what --mine of p said, for a file stands at the name of a directory p would be
// in (731922): that file, at, is out of the directory while p is decided, and comes back. Then p
// waits no more, and the file is what it was.
func (w *walk29) takesOut(p, at string) {
	w.counts[letFile]++
	in, out := w.path("personal/"+at), w.path("out of the way")
	was, err := read29(in)
	must23(w.t, errors.Join(err, os.Rename(in, out)))
	w.say("%s is moved out", at)
	w.look("", 0)
	w.say("resolve --mine %s: %v", p, Resolve(context.Background(), w.stateDir, p, true))
	w.look("", 0)
	w.look("", 0)
	w.spoils("moved out")
	err = os.Rename(out, in)
	w.say("%s comes back: %v", at, err)
	if now, bad := read29(in); err != nil || bad != nil || string(now) != string(was) {
		w.wrong("moved out", "%s was %q, and is %q: %v, %v", at, was, now, err, bad)
	}
	w.look("", 0)
	if rec := w.record(); rec.Uncertain[p] != nil || rec.Conflicts[p] != nil {
		w.wrong("no way out", "%s waits after what its command said was done", p)
	}
}

// letGo: --mine of p was done, and what is at p may go out.
func (w *walk29) letGo(p string) {
	holds := w.disk()[w.as(p, w.disk())]
	for _, text := range append([]string{"Q!"}, texts29...) {
		w.free[text] = w.free[text] || strings.Contains(holds, text)
	}
}

// saysCase29 is what --mine says where a file is there under another case of its name.
const saysCase29 = "or there under another spelling of its name: nothing is changed; make it a file that can be read, under this name"

// respells does what --mine of p said, for the file is there as at, another case of p: it gets
// the name p (780874, 781291, 781690), or the directories do that it is in and nothing else, where
// that was said (in: 820165, 820924; nothing need be in them). The Worker looks, and p is decided.
// Then p waits no more, and what was there is what it was. Where the directories have their names,
// and --mine says next that the file has another case too, that is done as well, and p goes out
// (213582046985284). It is asked only where the walk said "no way out" before: one that passed
// takes the steps that it took. The same answer again, a third one and any other are no way out.
func (w *walk29) respells(p, at string, in bool) {
	was, none := read29(w.path("personal/" + at))
	if in {
		w.counts[letIn]++
		for _, d := range levels(p) {
			names, err := os.ReadDir(w.path("personal/" + filepath.Dir(d)))
			must23(w.t, err)
			for _, e := range names {
				if is := filepath.Join(filepath.Dir(d), e.Name()); is != d && strings.EqualFold(is, d) {
					w.say("%s is %s: %v", is, d, os.Rename(w.path("personal/"+is), w.path("personal/"+d)))
				}
			}
		}
	} else {
		w.counts[letCase]++
		must23(w.t, errors.Join(none, os.Rename(w.path("personal/"+at), w.path("personal/"+p))))
		w.say("%s is %s", at, p)
	}
	w.spoils("has its name")
	w.look("", 0)
	err := Resolve(context.Background(), w.stateDir, p, true)
	if w.say("resolve --mine %s: %v", p, err); err == nil {
		w.letGo(p)
	}
	w.look("", 0)
	w.look("", 0)
	w.spoils("respelled")
	if now, err := read29(w.path("personal/" + p)); (err == nil) != (none == nil) || string(now) != string(was) {
		w.wrong("respelled", "%s was %q, and is %q: %v", p, was, now, err)
	}
	if rec := w.record(); rec.Uncertain[p] != nil || rec.Conflicts[p] != nil {
		if at := w.as(p, w.disk()); in && at != p && err != nil && strings.Contains(err.Error(), saysCase29) {
			w.counts[letTwo]++
			if w.respells(p, at, false); w.rev[p] != string(was) {
				w.wrong("respelled", "%s was %q, and the others have %q", p, was, w.rev[p])
			}
			return
		}
		w.wrong("no way out", "%s waits after what its command said was done", p)
	}
}

// setsAside does what the runbook says where a directory that the Worker worked in cannot be
// given back (RECOVERY, "scope를 옆으로 옮기고 새로 받는다", 1 to 3): the scope has the head
// then, nothing waits, and nothing was sent. What its user had is in what was set aside.
func (w *walk29) setsAside() {
	w.counts[letDir]++
	sent := len(w.plane.published)
	must23(w.t, errors.Join(os.Rename(w.path("personal"), w.path("personal, aside")), os.Rename(filepath.Join(w.stateDir, "config", w.personal.ID), w.path("state, aside"))))
	w.say("the scope is set aside")
	w.restart()
	for range 4 {
		if err := w.once(); err != nil {
			w.say("  (%v)", err)
		}
	}
	w.spoils("set aside")
	if _, err := os.Lstat(w.path("personal")); err != nil {
		w.wrong("not here", "nothing of the revision, after its directory was set aside: %v", err)
		return
	}
	on := w.disk()
	for p, want := range w.rev {
		if on[p] != want {
			w.wrong("set aside", "%s is %q here, and %q in the revision", p, on[p], want)
		}
	}
	if waits, _ := w.shown(); len(waits) > 0 || w.journalLeft(w.personal) || len(w.plane.published) != sent {
		w.wrong("set aside", "%v wait, the journal is left %v, sent %d", inOrder(waits), w.journalLeft(w.personal), len(w.plane.published)-sent)
	}
}

// spoils is where a test makes the Worker one that does not do what it says (TestTheWalksEnd…).
func (w *walk29) spoils(when string) {
	if w.spoil != nil {
		w.spoil(when)
	}
}

// saysMove says that 'add --all' left p out and told its user to move something out of the
// directory (said): no look and no command ends that.
func saysMove(said, p string) bool {
	return slices.ContainsFunc(strings.Split(said, "\n"), func(line string) bool {
		return strings.HasPrefix(line, "configsync: "+p+" is not added: ") && strings.Contains(line, "move ")
	})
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
	w = &walk29{env: newEnv(t), waits: map[string]bool{"S1!": true, "S2!": true}, free: map[string]bool{}, gone: map[string]bool{}, near: map[string]string{}, links: map[string]string{}, linkDir: map[string]bool{}, renamed: map[string]name29{}, safe: map[string]bool{"Q!\n": true, "k\n": true, "dk\n": true, "z\n": true}, whole: map[string]bool{}, asked: map[string]bool{}, answered: map[string]bool{}, counts: map[string]int{}, dark: map[uint64]string{}, one: insensitive(t), patience: time.Minute}
	w.plane.scopes = []*Scope{w.personal}
	t.Cleanup(func() {
		for _, d := range append([]string{"q.md"}, dirs29...) {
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
	mayListAll(t)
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
			steps := copies29(walk)
			w := run29(t, steps)
			for _, k := range slices.Sorted(maps.Keys(w.counts)) {
				t.Logf("COUNT %s: %d", k, w.counts[k])
			}
			if len(w.found) == 0 {
				w.limited(t)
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
