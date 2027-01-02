//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"testing"
)

// Round 27, L27-1: a file of the scope is moved over one that waits, and a copy of it is made then. The record has a word of
// the move from the first look on, and that stands over a start: no copy takes it back, however many looks there were, and
// whatever stands at the old name meanwhile. One --mine says that the removal was meant.
func TestReport27ACopyTakesNoWordBack(t *testing.T) {
	t.Parallel()
	for name, put := range map[string]string{"nothing": "", "a file that is no text": "\x00\x01", "a file that names a path of this device": "see /Users/alice/notes\n"} {
		for _, looks := range []int{1, 2, 4} {
			for _, offline := range []bool{false, true} {
				for _, when := range []string{"before the start", "after the first look"} {
					t.Run(fmt.Sprintf("%s is at the old name; %d looks; the Control Plane is away: %v; gone %s", name, looks, offline, when), func(t *testing.T) {
						t.Parallel()
						r := &row23{env: newEnv(t)}
						r.plane.scopes = []*Scope{r.personal}
						r.real()
						r.wr("h.md", "WAITS\n")
						r.peer("q.md", "Q\n")
						r.looks(3)
						aStep()
						r.mv("q.md", "h.md")
						if put != "" {
							r.wr("q.md", put)
						}
						aStep()
						r.wr("x.md", "Q\n")
						aStep()
						if offline {
							r.plane.publishErr = errors.New("nobody is there")
						}
						for range looks {
							_ = r.once()
						}
						if put != "" && when == "before the start" {
							r.rm("q.md")
						}
						r.restart()
						r.real()
						if when == "after the first look" {
							_ = r.once()
							if put != "" {
								r.rm("q.md")
							}
						}
						r.plane.publishErr = nil
						r.someLooks(8)
						if r.removes("q.md") || !r.asks("q.md") {
							t.Fatalf("q.md is removed at the others: %v; asked about: %v; %s", r.removes("q.md"), r.asks("q.md"), r.statusLines())
						}
						if asked := len(r.ledger(r.personal).Uncertain); asked != 1 {
							t.Errorf("%d questions; %s", asked, r.statusLines())
						}
						r.cmd("mine", "q.md")
						r.looks(4)
						if got := r.filesOf(r.personal); !r.removes("q.md") || got["x.md"] != "Q\n" || got["h.md"] != "" || len(r.ledger(r.personal).Uncertain) > 0 || len(r.errs) > 0 {
							t.Errorf("after --mine the others have %q; %q; %s", got, r.errs, r.statusLines())
						}
					})
				}
			}
		}
	}
}

// What that costs (limit 29 of ADR-037): files that got another name while the Worker was off, beside one that waits and was
// touched then too, are asked about where the Worker is stopped again before it could send them. The record of its first look
// says of each where it may be, as it does of one that was moved there, and nothing in it tells the two apart. Each is one
// question, which one --mine ends. Once they went out before the stop nobody is asked. Here nobody is either where what
// waits was left alone; where somebody is, and where nothing waits at all, is in TestReport28WhatItCosts (L28-1).
func TestReport27WhatItCostsThatTheWordStands(t *testing.T) {
	t.Parallel()
	each := []string{"d/0.md", "d/1.md", "d/2.md"}
	const sent, alone = "they went out before the second start", "what waits was left alone"
	for _, c := range []struct {
		name string
		asks int
		do   func(r *row23)
	}{
		{"one is renamed", 1, func(r *row23) { r.mv("d/0.md", "n.md") }},
		{"its directory is renamed", len(each), func(r *row23) { r.mv("d", "e") }},
		{"one is copied", 0, func(r *row23) { r.wr("n.md", "d/0.md\n") }},
		{"one is saved", 0, func(r *row23) { saveByRename(r.t, r.path("personal/d/0.md"), "2\n") }},
	} {
		for _, how := range []string{"", sent, alone} {
			t.Run(c.name+"; "+how, func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				r.wr("h.md", "WAITS\n")
				var files []string
				for _, p := range each {
					files = append(files, p, p+"\n")
				}
				r.peer(files...)
				r.looks(3)
				aStep()
				if how != alone {
					saveByRename(t, r.path("personal/h.md"), "WAITS 2\n")
				}
				c.do(r)
				aStep()
				r.restart()
				if how != sent {
					r.plane.publishErr = errors.New("nobody is there")
				}
				r.someLooks(3)
				r.plane.publishErr = nil
				r.restart()
				r.someLooks(6)
				want := 0
				if how == "" {
					want = c.asks
				}
				asked := slices.Sorted(maps.Keys(r.ledger(r.personal).Uncertain))
				if len(asked) != want {
					t.Errorf("asked about %q, not %d; %s", asked, want, r.statusLines())
				}
				for _, p := range asked {
					r.cmd("mine", p)
				}
				r.looks(4)
				here := maps.Clone(filesBelow(t, r.path("personal")))
				maps.DeleteFunc(here, func(p, _ string) bool { return p == "h.md" || p == markFile })
				if got := r.filesOf(r.personal); !maps.Equal(here, got) || len(r.ledger(r.personal).Uncertain) > 0 || len(r.errs) > 0 || r.sentWith("WAITS") != nil {
					t.Errorf("here is %q, and the others have %q; %q; %s", here, got, r.errs, r.statusLines())
				}
			})
		}
	}
}

// The same where the copy was made before the move, and had not gone out: (e) of ADR-037, 4 of the table of owner decision 46.
// Once a look saw the move its word stands here too. What is left of (e) is that none did: there the removal goes with the
// copy, which is no pass.
func TestReport27ACopyMadeBeforeTheMove(t *testing.T) {
	t.Parallel()
	for _, looks := range []int{0, 1, 2} {
		t.Run(fmt.Sprintf("%d looks between the move and the start", looks), func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			r.real()
			r.wr("h.md", "WAITS\n")
			r.peer("q.md", "Q\n")
			r.looks(3)
			r.plane.publishErr = errors.New("nobody is there")
			r.wr("x.md", "Q\n")
			aStep()
			r.someLooks(2)
			aStep()
			r.mv("q.md", "h.md")
			r.someLooks(looks)
			r.restart()
			r.real()
			r.plane.publishErr = nil
			r.someLooks(6)
			if here := filesBelow(t, r.path("personal")); here["h.md"] != "Q\n" || here["x.md"] != "Q\n" || !r.ledger(r.personal).Held["h.md"] {
				t.Errorf("here is %q; %s", here, r.statusLines())
			}
			switch gone := r.removes("q.md"); {
			case gone && looks == 0 && r.filesOf(r.personal)["x.md"] == "Q\n":
				t.Skip("A LIMIT, accepted for a time by owner decision 46, 4, and no pass: the removal went with a copy that was made before the move, and no look had seen the move")
			case gone || !r.asks("q.md"):
				t.Errorf("q.md is removed at the others: %v; asked about: %v; %s", gone, r.asks("q.md"), r.statusLines())
			}
		})
	}
}
