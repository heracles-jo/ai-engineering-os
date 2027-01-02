//go:build darwin || linux

package configsync

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// The random search of the walks ends where the owner's instruction of 2026-12-30 has it end
// (context/audits/2026-12-30_OWNER_INSTRUCTION_CONVERGENCE.md), and this was written down before the last runs were made:
//
//   - the last walks are Linux 800001 to 812000 and macOS 820001 to 822000 of
//     TestWalkOfNamesInEveryCase, on the commit that is to be merged, and all pass (once 810013
//     stood still in the walk's own read of a pipe, and nothing was said of what was there: the
//     walks were changed, and all of these run again, and once those that were kept for a fault,
//     Linux 830001 to 842000 and macOS 850001 to 852000);
//   - a walk that fails because it asks the wrong thing: the walks are corrected, with a test of
//     the fault next to what they leave out then (TestWhatTheWalksLeaveOut…), its number goes into
//     failed29, and the same walks run again;
//   - a walk that finds a fault: it is corrected, its number goes into failed29, the same walks run
//     again, and once those kept for it: Linux 860001 to 872000, macOS 890001 to 892000. If one of
//     these finds another, the structure is looked at anew, and no further condition is added (820165
//     and 820924 did, of the sentence of a refusal: the owner's walks and both kept ranges ran again on
//     what corrected it. Of those 850823, 841903, 865460 and 866927 found a removal that went alone. The
//     structure was looked at anew: one question took the place of the rules that were there
//     (tree.cameTo). On that the owner's walks run again, both kept ranges, and Linux 900001 to 912000
//     and macOS 920001 to 922000. Linux 930001 to 942000 and macOS 950001 to 952000 were
//     kept, and ran as the last: 936607 of them asked the wrong thing, so both run again);
//   - no others are run for this change. What has passed runs again only where a change reaches it.

// Of whom a walk that failed says something. (The five of the instruction, and what was no commit.)
const (
	regression = "a fault this change made, corrected"
	alsoMain   = "a fault that main has too, corrected"
	misjudged  = "the walks asked the wrong thing"
	accepted   = "a limit in the words of an owner decision (38, 39 or 42), most of which name no walk"
	newLimit   = "a limit that owner decision 46 accepted for a time: the walk has it, and is no pass (open29)"
	closed     = "a limit then, and closed by a rule since"
	candidate  = "a fault of a draft that was never pushed, corrected"
	reviewed   = "a fault of the reviewed code, corrected; main was asked of the findings, not of the walk"
)

// failed29 are the walks that failed in the review rounds 22 to 24, on what was the present code
// of this change then, or on the code the reviewers had. Every one runs, on both systems, always.
// Two are left out: of what 72c3912e failed, with the walks of round 23, only the first hundred are
// here (541 of 3,000 fail there with the last of them); and a trial of round 22, whose steps are not in
// this package, became the tests TestReport22….
var failed29 = []struct {
	steps string // which made them: they were changed twice, and a number is nothing without
	walks []uint64
	what  string
	is    []string
}{
	{"22", []uint64{2738, 2814, 3078, 3094, 3290, 3768, 3910, 8354}, "Linux, draft: what waits goes out by another case of its name (2738: by a second name)", []string{candidate}},
	{"22", []uint64{200950849649550, 200950849649714}, "Linux, 3d43de80 to 9759d0e2, and not e586a0bb: the status names a file of the revision that is not put a look late (TestWhatIsNotPutIsShownAtOnce). Found at random", []string{regression}},

	{"23 early", []uint64{22, 24, 33, 35, 38, 41, 60, 63, 67, 75, 80, 82, 84, 95, 99}, "Linux, 72c3912e: the findings of review 23", []string{reviewed}},
	{"23 early", []uint64{679}, "Linux, draft: a stopped look, and then the directory is renamed: nothing says that the revision's file is not here", []string{candidate}},
	{"23 early", []uint64{751, 6145, 9184}, "Linux, draft: 'add --all' lets go of a directory with what no look has shown in it", []string{candidate}},
	{"23 early", []uint64{10567, 11139, 12562, 13023, 13724, 15192, 15376, 15431, 15466, 15880, 16246, 16954, 18225, 18389, 18475, 18809, 18960, 19812, 19855, 20689}, "Linux, draft: a second name that its user gave to what waits goes out", []string{misjudged, accepted}},
	{"23 early", []uint64{12563, 19400, 20550, 20579}, "Linux, draft: what waits is not here, and no command ends it", []string{candidate}},
	{"23", []uint64{30920}, "Linux, draft: --mine says that a file goes out which another word still holds", []string{candidate}},
	{"23", []uint64{30712, 30895, 32451, 50648, 52170}, "Linux, drafts: q.md is moved to another case of what waits, and its removal goes alone", []string{candidate}},
	{"23", []uint64{32898}, "Linux, draft: the user's change of a file of the revision, over which another PC's removal came, goes out", []string{candidate}},
	{"23", []uint64{60935}, "Linux, 7fb3e25e: a file where a stopped application made a directory: the scope waits until it is taken away", []string{misjudged, accepted}},
	{"23", []uint64{70073}, "Linux, 7fb3e25e: a marked name that the status does not name and no command ends", []string{regression}},
	{"23", []uint64{80729}, "Linux, 7fb3e25e: a directory where the revision has a file is shown as what it is", []string{misjudged}},
	{"23", []uint64{80762, 101019}, "Linux, 3efc8833 and 7fb3e25e: q.md is moved to another case of what waits and saved by a rename: its removal goes alone", []string{regression}},
	{"23", []uint64{106325, 108170}, "Linux, 3efc8833: q.md is moved over what waits where no look could read it, and saved by a rename", []string{misjudged, closed}},
	{"23", []uint64{108999}, "Linux, 3efc8833: a second name that --theirs gave back to the revision's file does not wait", []string{misjudged, accepted}},
	{"23", []uint64{409369}, "Linux, 3fa99d9a: q.md is moved over what waits by another case, with no look in between", []string{misjudged, closed}},

	{"24", []uint64{1524}, "Linux, b0c4ed92: R24-M1", []string{regression}},
	{"24", []uint64{196, 234, 269, 700, 742, 767, 795, 803, 931, 1146, 1454, 1709, 1826, 2057, 2145, 2472, 2528, 2577, 2717, 2811, 2849, 3050, 3126, 3243, 3440, 3512, 3519, 3674, 3677}, "Linux, b0c4ed92: M24-1", []string{regression}},
	{"24", []uint64{34, 337, 367, 864, 908, 1162, 1164, 1495, 1575, 2040, 2042, 2257, 3061, 3605, 3693, 3999}, "Linux, b0c4ed92: M24-2", []string{regression}},
	{"24", []uint64{119, 422, 816, 945, 1204, 1823, 1873, 2003, 2130, 2567, 2672, 2766, 2963, 3052, 3254, 3270, 3337, 3703, 3879, 3949}, "Linux, b0c4ed92: R24-L1", []string{regression}},
	{"24", []uint64{3358, 3508}, "Linux, b0c4ed92: a second name of what waits that no look could read goes out", []string{regression}},
	{"24", []uint64{46, 59, 71, 108, 440, 551}, "macOS, b0c4ed92: the same as M24-1 and M24-2", []string{regression}},
	{"24", []uint64{105, 694, 183, 192, 260, 315, 649, 1145}, "macOS and Linux, b0c4ed92: a command for another case of a name, and what waits by it", []string{misjudged}},
	{"24", []uint64{216}, "macOS, b0c4ed92: 'add --all' and a new file in a directory that was shown", []string{misjudged}},
	{"24", []uint64{1778}, "Linux, draft: another case of the name is to be decided anew after the command", []string{misjudged}},
	{"24", []uint64{255, 571, 616, 785, 1403, 1444, 1529, 1834, 1948, 2189, 2211, 2336, 2531, 2581, 2603, 3612, 3698, 3891}, "Linux, draft: a new file put at q.md goes out, and that is no removal", []string{misjudged}},
	{"24", []uint64{5256}, "Linux, draft: what waits is renamed to a wholly different name", []string{misjudged, accepted}},
	{"24", []uint64{1619}, "Linux, draft: a second name, and the first is renamed before a look", []string{misjudged, accepted}},
	{"24", []uint64{184186038454288}, "macOS, draft: another case of what waits is taken for its second name, and no command ends it", []string{candidate}},
	{"24", []uint64{705599}, "Linux, 06e4036b: a removal that was decided is asked about again", []string{regression}},
	{"24", []uint64{705797}, "Linux, 06e4036b: --mine of a name at which a directory is now", []string{misjudged}},
	{"24", []uint64{706180}, "Linux, 06e4036b: moved out of a directory that nobody can list, below a name of its class", []string{accepted}},
	{"24", []uint64{707327}, "Linux, 06e4036b: a second name, another file at the first, and the directory in another case", []string{misjudged, newLimit}},
	{"24", []uint64{720419}, "macOS, 06e4036b: a removal is asked about, and --mine of it refused", []string{regression}},
	{"24", []uint64{720481, 720848, 720901, 721524, 721860}, "macOS, 06e4036b: a change that is here in another case is asked about as a removal, and no command ends it", []string{regression}},
	{"24", []uint64{730172}, "Linux, c20f26b7: what the revision has too is held, and one command more ends it", []string{newLimit}},
	{"24", []uint64{731922}, "Linux, c20f26b7: the refusal names what does not end it, and what does is there", []string{alsoMain, newLimit}},
	{"24", []uint64{732875}, "Linux, c20f26b7: the hold of a command before is taken for what a look has seen, and a removal goes alone", []string{regression}},
	{"24", []uint64{760865}, "Linux, 26c6e9b1: a directory above a stopped application was removed: the scope waits, and the runbook ends it", []string{misjudged, accepted}},
	{"24", []uint64{762643}, "Linux, 26c6e9b1: what waited below a decided name is renamed to a wholly different name", []string{misjudged, accepted}},
	{"24", []uint64{780874}, "macOS, 26c6e9b1: a refusal that says which name to give the file first", []string{misjudged, closed}},
	{"24", []uint64{781291, 781690}, "macOS, 26c6e9b1: the same, and the refusal stands", []string{misjudged, newLimit}},
	{"24", []uint64{145866592843621}, "macOS, a draft of another for the removals of owner decision 39, not this one: asked about a file that is here by another case and cannot be read, and no command ends it", []string{candidate}},

	{"25", []uint64{780614}, "Linux, b0c4ed92 and each build since: a second name of a file of the scope waited and is renamed to a wholly different name", []string{misjudged, accepted}},
	{"25", []uint64{906625}, "Linux, b0c4ed92 and each build since: the same, and another PC removes the first name as it is renamed", []string{misjudged, accepted}},
	{"25", []uint64{873975}, "Linux, b0c4ed92 and each build since: a new second name in a directory that a look has listed, and 'add --all'", []string{misjudged}},
	{"25", []uint64{880527}, "macOS, b0c4ed92 and each build since: the same", []string{misjudged}},
	{"25", []uint64{810013}, "Linux, 20c558c4: the walk itself read a name at which a pipe was, and waited for one who writes", []string{misjudged}},
	{"25", []uint64{820165, 820924}, "macOS, 801dfeaa: a refusal that says to give a file its name where its directory has another", []string{candidate}},
	{"25", []uint64{850823}, "macOS, 27bba67f and each build of this pull request: over a name that waits in a directory that could be listed again, and saved there by a rename", []string{regression}},
	{"25", []uint64{841903, 865460}, "Linux, 27bba67f and b0c4ed92: the same, and no look had seen the directory shut", []string{regression}},
	{"25", []uint64{866927}, "Linux, 27bba67f, b0c4ed92 and main: the same, and as a look came by its directory was elsewhere and a pipe stood there", []string{alsoMain}},
	{"25", []uint64{837720}, "Linux, 27bba67f and main: what waits and cannot be read is renamed to a wholly different name", []string{misjudged, accepted}},
	{"25", []uint64{762280}, "macOS, a draft after 02c7279c: q.md is moved to a name that a command let go of, and that another PC has in another case: main does the same", []string{misjudged, accepted}},
	{"25", []uint64{213582046985284}, "macOS, 559fb34d: a file that waits and its directory both have another case, and --mine says the one and then the other. main takes --mine at once", []string{misjudged, newLimit}},
	{"25", []uint64{936607}, "Linux, 3d43de80, and bd1012dc, 27bba67f, 523717eb: q.md is moved into a directory that nobody can list, a look cannot write its record, the directory is opened, and another PC has it in another case. The same without the first two, and main does the same: item 20 (2) of owner decision 36, which names the state and no moment", []string{misjudged, newLimit}},
	{"25", []uint64{934464}, "Linux, 78d5339f: the walk did not keep what the first of two surveys of a look had found, and a sighting was of that", []string{misjudged}},
	{"25", []uint64{934601}, "Linux, 78d5339f, and d2b959a0 and main: Q! is moved onto a name that waits, a look is killed before it writes, a command writes the record more than the margin later, and the next Worker takes the file for older than it", []string{alsoMain}},
	{"25", []uint64{951850}, "macOS, d9e072af: q.md is moved over what waits, another file comes to its name, and the Worker is started anew: its removal goes alone", []string{reviewed}},
	{"25", []uint64{930096}, "Linux, d9e072af and main: q.md is moved below a name that is a file of the revision in another case, and its removal goes alone", []string{misjudged, newLimit}},
	{"25", []uint64{938358}, "Linux, d34278e9, and b2a42e91 does the same: 'add --all' lets go of both names of a file, and another PC has published one of them that no look has seen", []string{misjudged}},
}

// The steps of failed29, all of them. A walk is what its steps are: if what makes them
// changes, a number is another walk, and the old way of making them has to stay (steps23).
const stepsOfFailed29 = "91f5c8b7f1d5de501a0d9cc8173fc081dd62c4052f98df59cd002de805d0aed5"

func TestTheWalksThatFailedPass(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	sum, seen := sha256.New(), map[string]bool{}
	for _, f := range failed29 {
		if f.what == "" || len(f.is) == 0 {
			t.Errorf("%v: what it was, and of whom it says something?", f.walks)
		}
		for _, walk := range f.walks {
			name := fmt.Sprintf("%s, %d", f.steps, walk)
			if seen[name] {
				t.Errorf("%s is there twice", name)
			}
			seen[name] = true
			if f.steps == "22" {
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					caseCounts(t)
					walk28(t, walk)
				})
				continue
			}
			var steps []step29
			switch r := rand.New(rand.NewPCG(walk, 23)); f.steps {
			case "24":
				steps = steps29(r)
			case "25":
				steps = besides29(walk)
			default:
				steps = steps23(r, f.steps == "23 early")
			}
			fmt.Fprintf(sum, "%s: %q\n", name, steps)
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				w := run29(t, slices.Clone(steps))
				for _, k := range slices.Sorted(maps.Keys(w.counts)) {
					t.Logf("COUNT %s: %d", k, w.counts[k])
				}
				if found := w.found; len(found) > 0 {
					t.Errorf("%s (%s)\n%s", f.what, strings.Join(f.is, "; "), strings.Join(found, "\n"))
				}
				w.limited(t)
			})
		}
	}
	if got := fmt.Sprintf("%x", sum.Sum(nil)); got != stepsOfFailed29 {
		t.Errorf("the steps of these walks are others than they were: %s", got)
	}
}

// steps23 are the steps of a walk as round 23 made them, and early its first day.
func steps23(r *rand.Rand, early bool) []step29 {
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
			if !early && r.IntN(3) == 0 {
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
