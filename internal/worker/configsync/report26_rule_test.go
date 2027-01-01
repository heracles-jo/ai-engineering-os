//go:build darwin || linux

package configsync

import (
	"os"
	"testing"
)

// Round 26, M26-1: a file is kept back by a rule, and the status says by which, also where it says that the file that
// was at the name before may be at one that waits. What waits is saved while the Worker is off, so the look after the
// start cannot say that the file of before is not there. Then the file is put right, or taken away.
func TestReport26TheRuleThatKeepsAFileBackIsShown(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	refuses := func(r *row23, rule string) {
		r.plane.answer = &Published{Violations: []Violation{{Path: "q.md", Rule: rule}}}
		r.looks(3)
		r.plane.answer = nil
	}
	for _, c := range []struct {
		name, rule string
		put        func(r *row23)
	}{
		{"it is no text", "content.not_text", func(r *row23) { saveByRename(r.t, r.path("personal/q.md"), "\x00bin\n") }},
		{"it names a path of this device", "content.device_path", func(r *row23) { saveByRename(r.t, r.path("personal/q.md"), "see /Users/alice/notes\n") }},
		{"the Control Plane would not take it", "content.secret", func(r *row23) { saveByRename(r.t, r.path("personal/q.md"), "Q 2\n"); refuses(r, "content.secret") }},
		{"nobody can read it", whyUnsafe, func(r *row23) { saveByRename(r.t, r.path("personal/q.md"), "Q 2\n"); r.sh("q.md", 0) }},
		{"it is a link", whyUnsafe, func(r *row23) { r.rm("q.md"); must23(r.t, os.Symlink("h.md", r.path("personal/q.md"))) }},
	} {
		for _, touched := range []bool{false, true} {
			for _, then := range []string{"put right", "taken away"} {
				name := c.name + "; what waits is untouched; " + then
				if touched {
					name = c.name + "; what waits is saved while the Worker is off; " + then
				}
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					r := &row23{env: newEnv(t)}
					r.plane.scopes = []*Scope{r.personal}
					r.wr("h.md", "WAITS\n")
					r.peer("q.md", "Q\n")
					r.looks(3)
					aStep()
					// Of a name whose file no look could read nothing says that the file of before is not elsewhere.
					moved := touched || c.rule == whyUnsafe
					c.put(r)
					r.looks(2)
					says := func(when string, moved bool) {
						t.Helper()
						why := r.statusOf(r.personal).Unsynced["q.md"]
						if RuleOf(why) != c.rule || (MovedTo(why) == "h.md") != moved {
							t.Errorf("%s: the status says %q of q.md, not the rule %s (the file of before may be elsewhere: %v); %s", when, why, c.rule, moved, r.statusLines())
						}
					}
					says("before the stop", false)
					aStep()
					if touched {
						saveByRename(t, r.path("personal/h.md"), "WAITS 2\n")
					}
					r.restart()
					r.looks(1)
					says("after the first look", moved)
					r.looks(3)
					says("after more looks", moved)
					r.restart()
					r.looks(2)
					says("after a second start", moved)
					if got := r.filesOf(r.personal)["q.md"]; got != "Q\n" || r.asks("q.md") {
						t.Fatalf("the others have %q, and it is asked about: %v", got, r.asks("q.md"))
					}
					r.rm("q.md")
					want := ""
					if then == "put right" {
						r.wr("q.md", "Q 3\n")
						want = "Q 3\n"
					} else if moved {
						want = "Q\n" // the word of the file of before is still there: nobody but the user says it is gone
					}
					r.looks(5)
					if got := r.filesOf(r.personal)["q.md"]; got != want || r.asks("q.md") != (moved && then != "put right") || len(r.errs) > 0 {
						t.Errorf("%s: the others have %q, not %q; it is asked about: %v; %q; %s", then, got, want, r.asks("q.md"), r.errs, r.statusLines())
					}
					if why := r.statusOf(r.personal).Unsynced["q.md"]; RuleOf(why) != "" {
						t.Errorf("%s, and the status still says %q of it", then, why)
					}
				})
			}
		}
	}
}

// What the status says of a file is the rule, or where the file of before may be, or both; and each is read out of it.
func TestReport26WhatTheReasonSays(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ rule, at, why string }{
		{"", "", ""},
		{"content.secret", "", "content.secret"},
		{whyHeld, "", "held"},
		{"", "h.md", "file.moved:h.md"},
		{"content.secret", "h.md", "content.secret file.moved:h.md"},
		{whyUnsafe, "a b/file.moved:x ", "file.unsafe file.moved:a b/file.moved:x "},
		{"", "a file.moved:x", "file.moved:a file.moved:x"},
	} {
		if why := because(c.rule, c.at); why != c.why || RuleOf(why) != c.rule || MovedTo(why) != c.at {
			t.Errorf("%q and %q are %q, which says %q and %q", c.rule, c.at, why, RuleOf(why), MovedTo(why))
		}
	}
}
