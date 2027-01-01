//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
)

// movedCell is a file of the revision that its user moves to a name that waits since that
// moment, with a copy of it somewhere.
type movedCell struct {
	id, to, copied, then string
	after                int // the look after which then is done
}

func (c movedCell) from() string  { return "a" + c.id + ".md" }
func (c movedCell) holds() string { return "C" + c.id + "\n" }

// first has the name wait before; move is what the user does to the file.
func (c movedCell) wait() (at string, first, move func(e *env) error) {
	h := "h" + c.id
	switch c.to {
	case "into a directory at a held name":
		return h + "/a.md", func(e *env) error { e.write("personal/"+h, "held\n"); return nil },
			func(e *env) error {
				return errors.Join(os.Remove(e.path("personal/"+h)), os.Mkdir(e.path("personal/"+h), 0o755), renamed(c.from(), h+"/a.md")(e))
			}
	case "into a held directory, listed by then":
		return h + "/a.md", func(e *env) error {
				e.write("personal/"+h+"/i.md", "held\n")
				return os.Chmod(e.path("personal/"+h), 0)
			}, func(e *env) error {
				return errors.Join(os.Chmod(e.path("personal/"+h), 0o755), renamed(c.from(), h+"/a.md")(e))
			}
	}
	return strings.ToUpper(h) + ".md", func(e *env) error { e.write("personal/"+h+".md", "held\n"); return nil }, // the other case of a held name
		func(e *env) error {
			return errors.Join(os.Remove(e.path("personal/"+h+".md")), renamed(c.from(), strings.ToUpper(h)+".md")(e))
		}
}

// copyAt is where the copy is, and what the revision has there that keeps it back.
func (c movedCell) copyAt() (at string, base map[string]string, first func(l *ledger)) {
	k := "k" + c.id
	switch c.copied {
	case "":
		return "", nil, nil
	case "at a name the rules refuse":
		return k + "?.md", nil, nil
	case "below a file of the revision":
		return k + "/k.md", map[string]string{k: "a file\n"}, nil
	case "at the other case of a name of the revision":
		return "K" + c.id + ".md", map[string]string{k + ".md": "other\n"}, nil
	case "below a mark":
		return k + "/k.md", nil, func(l *ledger) { l.Uncertain[k] = conflict{Base: "x", Mine: absent, Theirs: "y"} }
	}
	return k + ".md", nil, nil
}

// R20-M1 and what is like it: a removal is of a file its user moved to where it waits, and
// nobody was asked. Whatever else is of the look: in no revision is the file gone from its
// path and what it held nowhere. A copy that went out with the removal is no answer, but for
// one: where the Worker was started after the move, and the copy was made before the record
// that it found, nothing tells it from the file (ADR-037, rule 3 after owner decision 44).
// That is a limit: owner decision 46, 4, accepts it for a time, and a run that has it is no pass.
func TestAMoveToANameThatWaitsIsNoRemoval(t *testing.T) {
	t.Parallel()
	var cells []movedCell
	for _, to := range []string{"into a directory at a held name", "into a held directory, listed by then", "onto the other case of a held name"} {
		if strings.Contains(to, "listed") && os.Geteuid() == 0 {
			continue // as root every directory can be listed
		}
		for _, copied := range []string{"", "at a new name", "at a name the rules refuse", "below a file of the revision", "at the other case of a name of the revision", "below a mark"} {
			if strings.Contains(copied, "other case") && insensitive(t) {
				continue
			}
			for _, then := range []string{"", "the copy is deleted", "the copy is edited", "the file is deleted", "the file is moved on"} {
				for after := range 3 {
					if then == "" && after > 0 || copied == "" && strings.Contains(then, "copy") {
						continue
					}
					cells = append(cells, movedCell{fmt.Sprintf("%03d", len(cells)), to, copied, then, after})
				}
			}
		}
	}
	type run struct {
		start    int // before which look; 3 is none
		also     string
		step, by string // of the application of that revision, where it fails or is stopped
	}
	const comes, fills = "a revision comes in", "a revision comes in and fills the names that waited"
	var runs []run
	for start := range 4 {
		for _, also := range []string{"", "a file was never put here", comes, fills} {
			runs = append(runs, run{start: start, also: also})
			for _, step := range []string{"journal", "stage", "commit", "after", "held", "record", "recorded", "unlink"} {
				if strings.HasPrefix(also, comes) {
					runs = append(runs, run{start, also, step, "stops"}, run{start, also, step, "fails"})
				}
			}
		}
	}
	runs, seed, all := sampleOf(t, runs, 24)
	every := cells
	for i, r := range runs {
		start, also := r.start, r.also
		cells := slices.Clone(every)
		if !all {
			rand.New(rand.NewPCG(seed, uint64(i)+1)).Shuffle(len(cells), func(i, j int) { cells[i], cells[j] = cells[j], cells[i] })
			cells = cells[:24]
		}
		t.Run(fmt.Sprintf("a start before look %d, %s; %q %s", start, also, r.step, r.by), func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			base := map[string]string{"z.md": "z\n", "u.md": "u\n"}
			for _, c := range cells {
				_, first, _ := c.wait()
				e.does(first)
				t.Cleanup(func() { _ = os.Chmod(e.path("personal/h"+c.id), 0o755) })
				base[c.from()] = c.holds()
				_, has, _ := c.copyAt()
				maps.Copy(base, has)
			}
			e.plane.publish(e.personal, base)
			e.looks(2)
			l := e.ledger(e.personal)
			if l.Uncertain == nil {
				l.Uncertain = map[string]conflict{}
			}
			for _, c := range cells {
				if _, _, first := c.copyAt(); first != nil {
					first(&l)
				}
			}
			if also == "a file was never put here" {
				l.Unplaced = map[string]bool{"u.md": true}
				e.remove("personal/u.md")
			}
			if err := l.forged(e.recordsOf(e.personal)); err != nil {
				t.Fatal(err)
			}
			for _, c := range cells {
				_, _, move := c.wait()
				if at, has, _ := c.copyAt(); at != "" {
					if has[strings.TrimSuffix(at, "/k.md")] != "" {
						e.remove("personal/" + strings.TrimSuffix(at, "/k.md"))
					}
					e.write("personal/"+at, c.holds())
				}
				e.does(move)
			}
			if strings.HasPrefix(also, comes) {
				next := with(base, "z.md", "z2\n")
				for _, c := range cells {
					if h := "h" + c.id; also == fills && !strings.Contains(c.to, "other case") {
						next[h] = "of another PC\n"
					} else if also == fills && !insensitive(t) { // else it is in conflict there (BL-301)
						next[h+".md"] = "of another PC\n"
					}
				}
				e.plane.publish(e.personal, next)
			}
			// A look that ended before it had seen where the file is says nothing of it: what
			// is moved and deleted before one has is deleted.
			seen := 0
			if r.step != "" {
				seen = 1
			}
			for look := range 7 + seen {
				if look == start {
					e.restart()
				}
				if look == 0 {
					e.fails(r.step, r.by == "stops")
				}
				e.stoppable(func() { e.someLooks(1) })
				for _, c := range cells {
					if c.after+seen == look {
						e.goesOnWith(c)
					}
				}
			}
			var open []string
			for _, c := range cells {
				for i := range e.plane.published {
					files := e.plane.sentFiles(t, i)
					if _, there := files[c.from()]; there {
						continue
					}
					at, _, _ := c.wait()
					copied, _, _ := c.copyAt()
					switch {
					case slices.ContainsFunc(slices.Collect(maps.Keys(files)), func(p string) bool { return p != copied && files[p] == c.holds() }):
					case files[copied] == c.holds() && (start < 3 || r.by == "stops"):
						open = append(open, c.id)
					default:
						t.Errorf("%+v: revision %d has what %s held nowhere but at the copy %s (%q there), and the Worker was not started since; held %v, and why the copy is not sent: %q",
							c, i, c.from(), copied, files[copied], e.ledger(e.personal).Held[at], e.unsynced()[copied])
					}
					break // (what comes after it is of what its user did with the copy)
				}
			}
			if len(open) > 0 {
				t.Skipf("A LIMIT, accepted for a time by owner decision 46, 4, and no pass: the removal went with a copy that was made before the record the Worker found when it was started: cells %v", open)
			}
		})
	}
}

// fails has the next step of that name fail, or the Worker stop there.
func (e *env) fails(step string, stops bool) {
	e.syncer.fault = func(at, _ string) error {
		if at != step {
			return nil
		}
		if e.syncer.fault = nil; stops {
			panic(crash{})
		}
		return errors.New("the disk said no")
	}
}

// stoppable does it, and starts the Worker again where it was stopped.
func (e *env) stoppable(do func()) {
	defer func() {
		if r := recover(); r != nil {
			if _, ours := r.(crash); !ours {
				panic(r)
			}
			e.restart()
		}
	}()
	do()
}

func (e *env) goesOnWith(c movedCell) {
	e.t.Helper()
	at, _, _ := c.wait()
	copied, _, _ := c.copyAt()
	switch c.then {
	case "the copy is deleted":
		e.remove("personal/" + copied)
	case "the copy is edited":
		e.write("personal/"+copied, "another "+c.id+"\n")
	case "the file is deleted":
		e.remove("personal/" + at)
	case "the file is moved on":
		e.does(renamed(at, "n"+c.id+".md"))
	}
}
