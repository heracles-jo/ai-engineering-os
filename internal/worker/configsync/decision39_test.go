//go:build darwin || linux

package configsync

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Rows 2, 3 and 5 of the table that owner decision 39 answers are accepted for a time where what the
// user has is here, whole, a change of it that was not published too, and can be brought back to
// the others. This shows it, with the commands the runbook names. Row 3 is asked about since owner decision 44:
// the others keep the file until its user says so.
func TestDecision39WhatIsAcceptedIsHereAndComesBack(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		apart bool // a volume that tells cases apart
		do    func(r *row23)
		gone  string // the removal that goes out
		at    string // where its content is
		has   string
		sent  bool // it went out with it (row 5: not asked)
		asks  bool // nothing goes out until its user says so
		back  func(r *row23)
	}{
		{"row 2: copied over a waiting name with a change, and removed", false, func(r *row23) {
			r.wr("h.md", "HELD\n")
			r.peer("q.md", "Q\n")
			r.looks(3)
			r.wr("q.md", "Q\nmine\n")
			r.wr("h.md", "Q\nmine\n")
			r.rm("q.md")
		}, "q.md", "h.md", "Q\nmine\n", false, false, func(r *row23) { r.cmd("add", "h.md") }},
		{"row 3: moved below a marked directory and changed while the Worker is off", false, func(r *row23) {
			r.wr("u/x.md", "HELD\n")
			r.peer("q.md", "Q\n")
			r.looks(2)
			l := r.ledger(r.personal)
			must23(r.t, r.mark(r.personal, map[string]conflict{"u": {}}, &l))
			r.looks(2)
			r.mv("q.md", "u/q.md")
			r.wr("u/q.md", "Q\nmine\n")
			r.restart()
		}, "q.md", "u/q.md", "Q\nmine\n", false, true, func(r *row23) { r.cmd("mine", "u"); r.cmd("mine", "q.md") }},
		{"row 5: both changed it, A.md, --theirs, removed on this PC", true, func(r *row23) {
			r.peer("a.md", "BASE\n")
			r.looks(3)
			r.wr("a.md", "MINE\n")
			r.peer("a.md", "THEIRS\n")
			r.looks(2)
			r.mv("a.md", "A.md")
			r.looks(2)
			r.cmd("theirs", "a.md")
			r.looks(3)
			r.rm("a.md")
		}, "a.md", "A.md", "MINE\n", true, false, func(*row23) {}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if c.apart {
				caseCounts(t)
			}
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			c.do(r)
			r.someLooks(6)
			if sent := r.sentOf(); r.removes(c.gone) == c.asks || r.asks(c.gone) != c.asks || (sent[c.at] == c.has) != c.sent {
				t.Fatalf("the limit is not as it was accepted: sent %v; %s", sent, r.statusLines())
			}
			if here := filesBelow(t, r.path("personal"))[c.at]; here != c.has {
				t.Errorf("here it holds %q", here)
			}
			c.back(r)
			r.someLooks(4)
			if sent := r.sentOf(); sent[c.at] != c.has || !r.removes(c.gone) || len(r.errs) > 0 || filesBelow(t, r.path("personal"))[c.at] != c.has {
				t.Errorf("it did not come back: sent %v; %q; %s", sent, r.errs, r.statusLines())
			}
		})
	}
}

// Row 13, which is within item 13 of owner decision 36 (walk 760865): the user removes the directory
// of a file while an application of the Worker, or its recovery, is stopped. At every place it can
// stop: with no act of the user it ends by itself; with that act it ends by itself or the scope
// waits, says so, publishes nothing and leaves the user's files, and the runbook ends it step by step
// (RECOVERY.md, "Something waits, and no command ends it").
func TestDecision39TheScopeThatWaits(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, scene := range []struct {
		name, dir, gone string
		mine            int // files of the user that wait
	}{
		{"nothing of the user waits", "m", "m/x.md", 0},
		{"two files of the user wait", "M/s.md", "M/s.md/x.md", 2},
	} {
		for _, removes := range []bool{false, true} {
			name := scene.name + map[bool]string{false: ", only stopped", true: ", its directory is removed"}[removes]
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				stops, waits := map[bool]int{}, map[bool]int{} // at the steps, and (true) at the calls that only read
				for n := 1; ; n++ {
					var w *walk29
					if scene.mine == 0 {
						r := &row23{env: newEnv(t)}
						r.plane.scopes = []*Scope{r.personal}
						r.peer("m/x.md", "X\n", "z.md", "z1\n")
						r.looks(3)
						r.peer("z.md", "z2\n")
						w = &walk29{env: r.env, rev: map[string]string{"z.md": "z2\n"}}
					} else {
						w = start29(t, false)
						for _, s := range []step29{{"start", "", "", 0}, {"mkdir", "M/s.md", "new", 0}, {"look", "", "", 0}, {"look", "", "", 0}} {
							w.step(s)
						}
						// (The file is sent by then, else the next revision removes nothing: a look in which
						// no git was heard, on a machine that is busy, sends nothing and ends no walk.)
						for n := 0; w.sentOf()[scene.gone] == "" && n < 5; n++ {
							w.step(step29{"look", "", "", 0})
						}
						if w.sentOf()[scene.gone] == "" {
							t.Fatalf("stop %d: %s was not sent: %s", n, scene.gone, w.statusLines())
						}
						w.step(step29{"peer", "q none", "without k", 461084})
					}
					calls, at, reads := 0, "", false
					stop := func(read bool) func(step, p string) error {
						return func(step, p string) error {
							if calls++; calls == n {
								at, reads = step+" "+p, read
								panic(crash{})
							}
							return nil
						}
					}
					w.syncer.fault, w.syncer.observe = stop(false), stop(true)
					var ended error
					w.stoppable(func() { ended = w.once() })
					if at == "" {
						must23(t, ended) // (else it has fewer steps than the test takes it to have)
						break
					}
					if stops[reads]++; removes {
						must23(t, os.RemoveAll(w.path("personal/"+scene.dir)))
					}
					sent := len(w.plane.published)
					starts := func() {
						w.syncer = w.newSyncer()
						for range 8 {
							_ = w.once()
						}
					}
					applied := func() bool {
						here := filesBelow(t, w.path("personal"))
						_, still := here[scene.gone]
						return here["z.md"] == w.rev["z.md"] && !still && !w.journalLeft(w.personal)
					}
					mine := func(at string) (n int) {
						for _, text := range filesBelow(t, at) {
							if strings.HasPrefix(text, "S") {
								n++
							}
						}
						return n
					}
					if starts(); applied() {
						if got := mine(w.path("personal")); got != scene.mine {
							t.Errorf("stop %d, %s: %d files of the user are here", n, at, got)
						}
						continue
					}
					if waits[reads]++; !removes {
						t.Fatalf("stop %d, %s: it does not end by itself: %s", n, at, w.statusLines())
					}
					st := w.env.asked(w.personal)
					if !strings.Contains(st.Waiting, "waits at "+scene.gone+":") || !strings.Contains(st.Waiting, "removed") || !strings.Contains(st.Waiting, "RECOVERY.md") || len(w.plane.published) != sent {
						t.Errorf("stop %d, %s: the status says %q; %d were sent", n, at, st.Waiting, len(w.plane.published)-sent)
					}
					// The runbook, 1 to 3: both aside, the Worker started, what the revision has is here.
					aside, state := filepath.Join(t.TempDir(), "aside"), filepath.Join(t.TempDir(), "state")
					must23(t, os.Rename(w.path("personal"), aside))
					must23(t, os.Rename(filepath.Join(w.stateDir, "config", w.personal.ID), state))
					if got := mine(aside); got != scene.mine {
						t.Errorf("stop %d, %s: %d files of the user are aside", n, at, got)
					}
					starts()
					if st = w.env.asked(w.personal); !applied() || st.Waiting != "" || len(st.Uncertain)+len(st.Conflicts)+len(st.Unsynced) > 0 || len(w.plane.published) != sent {
						t.Errorf("stop %d, %s: the runbook does not end it: %s", n, at, w.statusLines())
						continue
					}
					// 4: what the user keeps is copied from there, and goes out as a change of this PC.
					must23(t, filepath.WalkDir(aside, func(at string, e fs.DirEntry, err error) error {
						if err != nil || e.IsDir() {
							return err
						}
						if raw, err := os.ReadFile(at); err == nil && strings.HasPrefix(string(raw), "S") {
							rel, _ := filepath.Rel(aside, at)
							w.write("personal/"+rel, string(raw))
						}
						return nil
					}))
					for range 8 {
						_ = w.once()
					}
					if st = w.env.asked(w.personal); mine(w.path("personal")) != scene.mine || st.Waiting != "" || len(st.Uncertain)+len(st.Conflicts)+len(st.Unsynced) > 0 || (len(w.plane.published) > sent) != (scene.mine > 0) {
						t.Errorf("stop %d, %s: copied back, and it does not go on: %s", n, at, w.statusLines())
					}
				}
				t.Logf("%d stops, of which %d waited for the user; with those at a read %d and %d", stops[false], waits[false], stops[false]+stops[true], waits[false]+waits[true])
				if stops[false] < 30 || stops[true] < 30 || (waits[false] > 0) != removes || (waits[true] > 0) != removes {
					t.Errorf("%v stops, %v waited", stops, waits)
				}
			})
		}
	}
}
