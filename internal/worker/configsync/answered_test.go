//go:build darwin || linux

package configsync

import (
	"context"
	"fmt"
	"maps"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"
)

// asked are two PCs with q.md, k.md and z.md, and h.md on this one, which waits. q.md is gone here, and the
// Worker asks about it, for it is at h.md now. late: the removal went out before that, and nothing said yet what
// became of it; landed has it become a revision.
func asked(t *testing.T, late bool) (e, other *env, pass func(looks int), landed func()) {
	t.Helper()
	return askedAt(t, "q.md", late)
}

// askedAt is asked for a file of another name.
func askedAt(t *testing.T, at string, late bool) (e, other *env, pass func(looks int), landed func()) {
	t.Helper()
	e = newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.write("personal/h.md", "WAITS\n")
	e.plane.publish(e.personal, map[string]string{at: "Q\n", "k.md": "K\n", "z.md": "z\n"})
	e.mustOnce()
	other = e.peer()
	other.mustOnce()
	_, tick := e.tried(eightSeconds)
	pass = func(looks int) { tick(time.Duration(looks) * eightSeconds) }
	pass(2)
	e.plane.delay = func([]byte) bool { return late }
	moved := func(from, to string) {
		if err := os.Rename(e.path(from), e.path(to)); err != nil {
			t.Fatal(err)
		}
	}
	if moved("personal/"+at, "gone q.md"); late {
		if pass(4); len(e.plane.delayed) == 0 {
			t.Fatal("the removal was not sent")
		}
	}
	moved("gone q.md", "personal/h.md")
	pass(1)
	e.write("personal/h.md", "WAITS on\n")
	pass(3)
	e.plane.delay = nil
	if l := e.ledger(e.personal); !l.marks(at) || l.Files[at] == "" {
		t.Fatalf("nothing is asked, or the removal went: %s", e.statusLines())
	}
	return e, other, pass, func() {
		t.Helper()
		d := e.plane.delayed[len(e.plane.delayed)-1]
		if p, err := e.plane.Publish(context.Background(), d.scopeID, d.parentID, d.bundle); err != nil || p.Revision == nil {
			t.Fatalf("the removal did not land: %+v, %v", p, err)
		}
	}
}

func (e *env) has(p string) string { return fileHoldsOrNone(e.path("personal"), p) }

// changes has the other PC do so to q.md, and publish it.
func (e *env) changes(text string) {
	e.t.Helper()
	e.looks(1)
	if text == "" {
		e.remove("personal/q.md")
	} else {
		e.write("personal/q.md", text)
	}
	e.looks(3)
}

// heldAsItWas: h.md waits as before, and nothing of it went.
func (e *env) heldAsItWas(other *env) {
	e.t.Helper()
	if !e.ledger(e.personal).Held["h.md"] || e.has("h.md") != "WAITS on\n" || len(e.sentWith("WAITS")) != 0 || other.has("h.md") != "" {
		e.t.Errorf("h.md waits no more: %s, sent at %v", e.statusLines(), e.sentWith("WAITS"))
	}
}

// The Worker asks what became of q.md, and then it is gone from the configuration too: the removal it had sent
// before it asked lands, or another PC removes the file. Nothing is left to ask. A question that stayed kept
// another PC's new q.md from coming, and its --mine removed that one on every PC. What waits by the user's or a
// command's word waits on, and as long as nothing says that the removal landed the question stands.
func TestAQuestionEndsWhenTheFileIsGoneThereToo(t *testing.T) {
	t.Parallel()
	for _, late := range []bool{true, false} {
		for _, starts := range []string{"never", "before", "after"} {
			t.Run(fmt.Sprintf("%s, the Worker starts: %s", map[bool]string{true: "the removal lands", false: "another PC removes it"}[late], starts), func(t *testing.T) {
				t.Parallel()
				e, other, pass, landed := asked(t, late)
				if starts == "before" {
					e.nextSyncer(Unpublished{})
				}
				if pass(5); !e.ledger(e.personal).marks("q.md") || late != (len(e.ledger(e.personal).proposals()) != 0) {
					t.Fatalf("the question ended before anything was known, or the removal is not as it was: %s", e.statusLines())
				}
				if late {
					landed()
				} else {
					other.changes("")
				}
				if starts == "after" {
					e.restart()
				}
				e.looks(3)
				if l := e.ledger(e.personal); len(l.Uncertain)+len(l.Conflicts)+len(l.proposals()) != 0 || l.Files["q.md"] != "" {
					t.Fatalf("still asked, or not gone: %s", e.statusLines())
				}
				e.heldAsItWas(other)

				other.changes("NEW\n")
				e.looks(3)
				if got := e.has("q.md"); got != "NEW\n" || len(e.unsure(e.personal)) != 0 {
					t.Errorf("another PC's new q.md is not put here: %q, %s", got, e.statusLines())
				}
				e.heldAsItWas(other)
				if got := other.has("q.md"); got != "NEW\n" {
					t.Errorf("the other PC has %q", got)
				}
			})
		}
	}
}

// "Nothing is here" is what a look has to see. While something else stands at the name, or its directory cannot be
// listed, the question stands although the configuration has no such file any more, over a start too. It ends once
// a look can say that nothing is there.
func TestAQuestionStandsWhileNoLookCanSayThatNothingIsThere(t *testing.T) {
	t.Parallel()
	mode := func(is os.FileMode) func(e *env, at string) error {
		return func(e *env, at string) error { return os.Chmod(e.path("personal/d"), is) }
	}
	taken := func(e *env, at string) error { return os.Remove(e.path("personal/" + at)) }
	for state, c := range map[string]struct {
		at           string
		stands, ends func(e *env, at string) error
	}{
		"its directory cannot be listed":                  {"d/q.md", mode(0), mode(0o755)},
		"its directory can be entered, and not be listed": {"d/q.md", mode(0o300), mode(0o755)},
		"a directory at the name":                         {"q.md", func(e *env, at string) error { return os.Mkdir(e.path("personal/"+at), 0o755) }, taken},
		"a pipe at the name":                              {"q.md", func(e *env, at string) error { return syscall.Mkfifo(e.path("personal/"+at), 0o600) }, taken},
		"a file that cannot be read": {"q.md", func(e *env, at string) error {
			return os.WriteFile(e.path("personal/"+at), []byte("SHUT\n"), 0)
		}, taken},
		"the name in another case": {"q.md", func(e *env, _ string) error {
			return os.WriteFile(e.path("personal/Q.md"), []byte("CASE\n"), 0o600)
		}, func(e *env, _ string) error { return os.Remove(e.path("personal/Q.md")) }},
	} {
		for _, first := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s, before it is gone there: %v", state, first), func(t *testing.T) {
				t.Parallel()
				if state == "the name in another case" && !insensitive(t) {
					t.Skip("a file of its own on this volume")
				}
				e, other, _, _ := askedAt(t, c.at, false)
				t.Cleanup(func() { _ = os.Chmod(e.path("personal/d"), 0o755) })
				does := func(f func(e *env, at string) error) {
					t.Helper()
					if err := f(e, c.at); err != nil {
						t.Fatal(err)
					}
				}
				if first {
					does(c.stands)
					e.looks(3)
				}
				other.looks(1)
				other.remove("personal/" + c.at)
				other.looks(3)
				if other.has(c.at) != "" || len(other.plane.published) == 0 {
					t.Fatal("the other PC did not remove it")
				}
				if !first {
					does(c.stands) // the next look sees both
				}
				sent := len(e.plane.published)
				for _, starts := range []bool{false, true} {
					if starts {
						e.restart()
					}
					e.looks(3)
					if l := e.ledger(e.personal); !l.marks(c.at) || l.Files[c.at] != "" {
						t.Fatalf("a look ended the question, or it is not gone there (after a start: %v): %s", starts, e.statusLines())
					}
				}
				does(c.ends)
				e.looks(3)
				if l := e.ledger(e.personal); len(l.Uncertain)+len(l.Conflicts) != 0 || len(e.plane.published) != sent {
					t.Errorf("still asked, or something went: %s, %d and %d sent", e.statusLines(), sent, len(e.plane.published))
				}
				e.heldAsItWas(other)
			})
		}
	}
}

// The question is about the file that was here, and the configuration has another by now. The status and the
// answer say so: --mine, given by whoever saw an older status, removes a file its user never saw. Until that
// went, --theirs has that file here and nothing goes.
func TestAQuestionSaysThatTheConfigurationChangedTheFile(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"changed there", "changed there, and once more after the status", "removed there, and made anew"} {
		for _, does := range []string{"mine", "theirs", "mine, and theirs before it went"} {
			t.Run(how+"/"+does, func(t *testing.T) {
				t.Parallel()
				e, other, _, _ := asked(t, false)
				switch how {
				case "changed there, and once more after the status":
					other.changes("NEWER\n")
					e.looks(2)
				case "removed there, and made anew":
					other.changes("")
				}
				other.changes("NEW\n")
				e.looks(2)
				st := e.statusOf(e.personal)
				c, found := listed(st.Conflicts, "q.md")
				if !found || c.Base != sha256Hex([]byte("Q\n")) || c.Mine != "" || c.Theirs != sha256Hex([]byte("NEW\n")) || len(st.Uncertain) != 1 || !st.Uncertain[0].Asked {
					t.Fatalf("the status says %+v, %+v", st.Conflicts, st.Uncertain)
				}
				sent, want := len(e.plane.published), "NEW\n"
				for i, one := range strings.Split(does, ", and ") {
					mine := one == "mine"
					did, err := ResolveIn(context.Background(), e.stateDir, "", "q.md", mine)
					if err != nil || did.Changed != (i == 0) {
						t.Fatalf("%s: %+v, %v", one, did, err)
					}
				}
				if does == "mine" {
					want = ""
				}
				e.looks(4)
				other.looks(3)
				if here, there := e.has("q.md"), other.has("q.md"); here != want || there != want {
					t.Errorf("q.md is %q here and %q there, want %q", here, there, want)
				}
				if want != "" && len(e.plane.published) != sent {
					t.Errorf("sent: %v", e.plane.published[sent:])
				}
				if len(e.unsure(e.personal)) != 0 {
					t.Errorf("still asked: %s", e.statusLines())
				}
				e.heldAsItWas(other)
			})
		}
	}
}

// The user answers before this Worker knows that another PC changed the file: the removal does not take the
// changed one with it. The two are in conflict, as they were without the question.
func TestAnAnswerDoesNotReachAChangeItsWorkerHasNotSeen(t *testing.T) {
	t.Parallel()
	e, other, _, _ := asked(t, false)
	other.changes("NEW\n")
	if did, err := ResolveIn(context.Background(), e.stateDir, "", "q.md", true); err != nil || did.Changed {
		t.Fatalf("%+v, %v", did, err)
	}
	e.looks(4)
	other.looks(3)
	e.conflicting(e.personal, "q.md")
	if got := other.has("q.md"); got != "NEW\n" {
		t.Errorf("the other PC has %q", got)
	}
	// (An ordinary conflict: its status has said what the configuration did, and the answer does not.)
	if did, err := ResolveIn(context.Background(), e.stateDir, "", "q.md", false); err != nil || did.Changed || e.has("q.md") != "NEW\n" {
		t.Errorf("%+v, %v, q.md is %q", did, err, e.has("q.md"))
	}
	e.heldAsItWas(other)
}

// This PC and the configuration have the same file again, though not the one that was asked about: nothing is
// left to ask either. The look that ends the question sends nothing, takes nothing away and lets nothing go.
func TestAQuestionEndsWhenAllHaveTheSameFile(t *testing.T) {
	t.Parallel()
	e, other, _, _ := asked(t, false)
	other.changes("NEW\n")
	e.looks(2)
	e.write("personal/q.md", "NEW\n")
	sent, was := len(e.plane.published), e.files()
	for range 4 {
		if e.looks(1); len(e.unsure(e.personal)) != 0 || len(e.plane.published) != sent || !maps.Equal(e.files(), was) {
			t.Fatalf("%s, %d sent, the directory holds %q", e.statusLines(), len(e.plane.published)-sent, e.files())
		}
	}
	other.looks(2)
	e.heldAsItWas(other)
	other.changes("NEWER\n")
	if e.looks(2); e.has("q.md") != "NEWER\n" {
		t.Errorf("another PC's next change is not put here: %q, %s", e.has("q.md"), e.statusLines())
	}
}

// What waits for a word of its user waits on in the same states: a path that a command left (owner decision 28), and
// a file that is held back.
func TestWhatNeedsAWordIsEndedByNoLook(t *testing.T) {
	t.Parallel()
	for _, state := range []string{"nobody has it", "all have the same"} {
		t.Run(state, func(t *testing.T) {
			t.Parallel()
			e, other, _, _ := asked(t, false)
			l := e.ledger(e.personal)
			if err := e.mark(e.personal, map[string]conflict{"q.md": {Base: l.Files["q.md"], Mine: absent, Theirs: sha256Hex([]byte("T\n"))}}, &l); err != nil {
				t.Fatal(err)
			}
			if state == "nobody has it" {
				other.changes("")
			} else {
				e.write("personal/q.md", "Q\n")
			}
			for _, starts := range []bool{false, true} {
				if starts {
					e.restart()
				}
				if e.looks(3); !e.ledger(e.personal).marks("q.md") {
					t.Fatalf("a look ended it (after a start: %v): %s", starts, e.statusLines())
				}
			}
			e.heldAsItWas(other)
		})
	}
}

// A new file at a name the Worker asks about waits with it (ADR-037 limit 29), over a start too, and the status
// says that a look asks, for the record does not say why any more. The file that was there ends it again.
func TestANewFileAtANameThatIsAskedAboutWaits(t *testing.T) {
	t.Parallel()
	e, other, _, _ := asked(t, false)
	e.write("personal/q.md", "MINE\n")
	sent := len(e.plane.published)
	e.looks(3)
	e.restart()
	e.looks(3)
	st := e.statusOf(e.personal)
	if len(st.Uncertain) != 1 || !st.Uncertain[0].Asked || st.Unsynced["q.md"] != "" || len(e.plane.published) != sent {
		t.Errorf("%+v, not sent %v, %d sent", st.Uncertain, st.Unsynced, len(e.plane.published)-sent)
	}
	e.write("personal/q.md", "Q\n")
	e.looks(3)
	if len(e.unsure(e.personal)) != 0 || len(e.plane.published) != sent {
		t.Errorf("asked although it is as it was: %s", e.statusLines())
	}
	e.heldAsItWas(other)
}

// Another PC removed the file meanwhile: the new one waits all the same, and --mine sends it. Nobody loses a file by
// that, and the answer speaks of none.
func TestANewFileAtANameThatIsAskedAboutGoesByMine(t *testing.T) {
	t.Parallel()
	e, other, _, _ := asked(t, false)
	e.write("personal/q.md", "MINE\n")
	other.changes("")
	if e.looks(3); len(e.unsure(e.personal)) != 1 {
		t.Fatalf("not asked any more: %s", e.statusLines())
	}
	did, err := ResolveIn(context.Background(), e.stateDir, "", "q.md", true)
	if err != nil || did.Changed {
		t.Fatalf("%+v, %v", did, err)
	}
	e.looks(3)
	if other.looks(2); other.has("q.md") != "MINE\n" {
		t.Errorf("the other PC has %q: %s", other.has("q.md"), e.statusLines())
	}
	e.heldAsItWas(other)
}
