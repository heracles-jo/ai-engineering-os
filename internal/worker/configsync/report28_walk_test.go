//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// copyWalk walks one file of the scope about, with copies of it, things that keep a look from seeing its name, looks that
// reach nobody, and starts. What it holds the Worker to is not said in the Worker's words: the file is followed by its
// number on the disk, and the others may lose its name only with the file itself under the name it has now, or where the
// user put the file nowhere at all. What owner decision 46 accepts in its item 4 is let off by its own words: a copy
// that was made before the file was moved to where it is, and that was not sent when the Worker was started again. The Worker
// does better than that, and is held to it as well (rule 10 of ADR-037): no look since the start may have seen the file at
// its name, and none since it was there last may have been unable to tell what is there; nor may one before the start have
// found it gone. And the copy was there before the file left its name for the last time.
type copyWalk struct {
	*row23
	p      string // the file's name in the revision
	file   uint64 // its number
	n      int
	moves  int             // how often it was moved
	copies map[string]int  // the copies, and how many moves had been made by then
	starts int             // how many starts there were
	made   map[string]int  // the starts there had been by then
	home   map[string]bool // whether the file has left its name since
	log    []string
	off    func() error
	let    int
	saw    bool // a look since the last start saw the file at its name, and nothing hid it
	hid    bool // the last look could not tell what is at its name
	told   bool // a look since then found it gone from there
	must   bool // the Worker has to ask, whatever copies there are
}

func (w *copyWalk) say(f string, a ...any) { w.log = append(w.log, fmt.Sprintf(f, a...)) }

// at is where the file is now, "" for nowhere; whatever nobody can list is opened to look.
func (w *copyWalk) at() (at string) {
	modes := map[string]os.FileMode{}
	for _, d := range []string{"d", "s", "q.md"} {
		if info, err := os.Lstat(w.path("personal/" + d)); err == nil && info.IsDir() {
			modes[d] = info.Mode().Perm()
			must23(w.t, os.Chmod(w.path("personal/"+d), 0o755))
		}
	}
	must23(w.t, filepath.WalkDir(w.path("personal"), func(name string, e os.DirEntry, err error) error {
		if err == nil && e.Type().IsRegular() && inode29(name) == w.file {
			at = strings.TrimPrefix(name, w.path("personal")+"/")
		}
		return err
	}))
	for d, m := range modes {
		must23(w.t, os.Chmod(w.path("personal/"+d), m))
	}
	return at
}

// look is one look, and what the others have after it.
func (w *copyWalk) look() (over bool) {
	sent := len(w.plane.published)
	err := w.once()
	w.sees()
	l := w.ledger(w.personal)
	w.say("look: %v; why %q, uncertain %v", err != nil, l.Why, inOrder(keys(l.Uncertain)))
	for i := sent; i < len(w.plane.published); i++ {
		files := w.plane.sentFiles(w.t, i)
		w.say("  sent %v", inOrder(keys(files)))
		if files[w.p] != "" {
			for c := range w.copies {
				if files[c] != "" {
					delete(w.copies, c) // (the others have it: no new file any more)
				}
			}
			continue
		}
		if at := w.at(); at != "" && files[at] == "" {
			for c, moves := range w.copies {
				if files[c] != "" && moves < w.moves && w.home[c] && w.made[c] < w.starts && !w.saw && !w.must {
					w.let++
					return true
				}
			}
			w.t.Errorf("the others lost %s, and the file is at %s\n%s", w.p, at, strings.Join(w.log, "\n"))
		}
		return true
	}
	return false
}

// sees is what the look that has just been could know of the file.
func (w *copyWalk) sees() {
	waits := func(at string) bool { // or is where nobody can list
		info, err := os.Stat(w.path("personal/s"))
		must23(w.t, err)
		return strings.HasSuffix(at, "h.md") || at == "s/f.md" && info.Mode().Perm()&0o400 == 0
	}
	w.hid = w.off != nil
	switch at := w.at(); {
	case w.hid:
		w.must = true
	case at == w.p:
		w.saw, w.must, w.told = true, false, false
	default:
		w.told, w.must = true, w.must || w.saw && waits(at)
	}
}

func (w *copyWalk) move(to string) {
	from := w.at()
	if info, err := os.Lstat(w.path("personal/" + filepath.Dir(to))); from == "" || from == to || err != nil || !info.IsDir() {
		return
	}
	err := os.Rename(w.path("personal/"+from), w.path("personal/"+to)) // (not where nobody can enter)
	if w.say("mv %s %s: %v", from, to, err != nil); err == nil {
		w.moves++
		if from == w.p {
			for c := range w.copies {
				w.home[c] = true
			}
		}
	}
}

func (w *copyWalk) step(r *rand.Rand, ways []shutAway) (over bool) {
	switch k := r.IntN(30); {
	case k < 4:
		w.move([]string{"h.md", "w/h.md", "s/f.md"}[r.IntN(3)])
	case k < 6:
		w.n++
		w.move(fmt.Sprintf("n%d.md", w.n))
	case k < 7:
		if _, err := os.Lstat(w.path("personal/" + w.p)); err != nil && w.off == nil {
			w.move(w.p)
		}
	case k < 11:
		w.n++
		name := fmt.Sprintf("c%d.md", w.n)
		aStep()
		w.wr(name, "Q\n")
		aStep()
		w.copies[name], w.made[name], w.home[name] = w.moves, w.starts, false
		w.say("cp %s", name)
	case k < 14:
		if h := ways[r.IntN(len(ways))]; w.off == nil {
			if _, err := os.Lstat(w.path("personal/" + w.p)); err == nil && !strings.HasPrefix(h.name, "its directory can") {
				break // it is there: only its directory can be shut
			}
			if err := h.put(w.row23); err == nil {
				w.off = func() error { return h.away(w.row23) }
				w.say("%s", h.name)
			}
		}
	case k < 17:
		w.puts()
	case k < 18: // the directory that nobody can list is another, or can be
		m := []os.FileMode{0o300, 0o755}[r.IntN(2)]
		must23(w.t, os.Chmod(w.path("personal/s"), m))
		w.say("chmod %o s", m)
	case k < 19: // what waits is saved
		if at := []string{"h.md", "w/h.md"}[r.IntN(2)]; w.at() != at {
			w.wr(at, fmt.Sprintf("WAITS %d\n", w.n))
			w.say("save %s", at)
		}
	case k < 21:
		w.plane.publishErr = errors.New("nobody is there")
		w.say("the Control Plane is away")
	case k < 22:
		w.plane.publishErr = nil
		w.say("the Control Plane is there")
	case k < 25:
		w.starts++
		w.saw, w.must = false, w.told || w.hid
		w.restart()
		w.real()
		w.say("start")
	default:
		return w.look()
	}
	return false
}

// puts has what is at the old name gone.
func (w *copyWalk) puts() {
	if w.off != nil {
		must23(w.t, w.off())
		w.off = nil
		w.say("it is put right")
	}
}

// Steps of one file, its copies and what hides its name; AEOS_WALK and AEOS_WALKS as for TestWalkOfNamesInEveryCase.
func TestReport28WalkOfAFileAndItsCopies(t *testing.T) {
	t.Parallel()
	mayListAll(t)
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
			r := rand.New(rand.NewPCG(walk, 28))
			w := &copyWalk{saw: true, row23: &row23{env: newEnv(t)}, p: []string{"q.md", "d/q.md"}[r.IntN(2)], copies: map[string]int{}, made: map[string]int{}, home: map[string]bool{}}
			w.plane.scopes = []*Scope{w.personal}
			w.real()
			w.wr("h.md", "WAITS\n")
			w.wr("w/h.md", "WAITS TOO\n")
			w.mkdir("s")
			if r.IntN(2) == 0 {
				must23(t, os.Chmod(w.path("personal/s"), 0o300))
			}
			t.Cleanup(func() {
				for _, d := range []string{"d", "s", "q.md"} {
					_ = os.Chmod(w.path("personal/"+d), 0o755)
				}
			})
			w.peer(w.p, "Q\n")
			w.looks(3)
			w.file = inode29(w.path("personal/" + w.p))
			ways := slices.DeleteFunc(shutAways(t), func(h shutAway) bool { return h.p != w.p || h.name == "nothing" })
			for range 12 + r.IntN(14) {
				if w.step(r, ways) {
					break
				}
			}
			if !w.removes(w.p) {
				w.puts()
				w.plane.publishErr = nil
				w.say("the end")
				for range 6 {
					if w.look() {
						break
					}
				}
			}
			if w.let > 0 {
				t.Skip("A LIMIT, accepted for a time by owner decision 46, 4 (a copy made before the move, and not sent at a start), and no pass")
			}
		})
	}
}
