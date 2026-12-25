package configsync

import (
	"bytes"
	"errors"
	"os"
	"testing"
)

// The receiving side of errStateReread (the engine's signal that the
// recovery ran from the disk): at each place follow enters the engine, a
// look that meets it writes nothing of the record it held from before and
// reports nothing from it, and Once says so. The signal is given here
// through the test seam (Syncer.fault), at a step after which the engine
// itself writes no record. At that moment the seam writes a record of its
// own, standing for what the recovery left on the disk; it must be on the
// disk as it was when the look ends. (Merged with the engine that gives
// the signal: the seam's error stops the run there, and the recovery
// cannot read that record again, so the engine's own answer is
// apply.not_undone, under which nothing is reported from the record
// held. Where the recovery reads the record again, the look's report is
// of that record: TestR4CodexM2AParentMovedAwayDuringARemovalIsNotApplied.)
func TestR6S8ALookThatMustReReadWritesNothingItHeld(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		scope func(e *env) *Scope
		// before makes the next look enter the engine where the case
		// says, after the two scopes follow one revision each.
		before func(e *env)
		step   string
	}{
		"advance, the shared scope": {func(e *env) *Scope { return e.shared }, func(e *env) {
			e.plane.publish(e.shared, map[string]string{"a.md": "A2\n", "b.md": "b1\n"})
		}, "recorded"},
		"advance, the owner's scope": {func(e *env) *Scope { return e.personal }, func(e *env) {
			e.plane.publish(e.personal, map[string]string{"a.md": "A2\n", "b.md": "b1\n"})
		}, "recorded"},
		"place, files never put in the directory": {func(e *env) *Scope { return e.personal }, func(e *env) {
			if err := os.RemoveAll(e.path("personal")); err != nil {
				e.t.Fatal(err)
			}
		}, "stage"},
		"settle, a shared file that went missing": {func(e *env) *Scope { return e.shared }, func(e *env) {
			e.remove("shared/a.md")
		}, "stage"},
		"publish, the revision the changes became": {func(e *env) *Scope { return e.personal }, func(e *env) {
			e.write("personal/b.md", "b2\n")
			e.mustOnce() // found; published at the next look
		}, "recorded"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := r5Both(t)
			sc := c.scope(e)
			c.before(e)
			reports := len(e.plane.reports)
			var recovered []byte
			e.syncer.fault = func(step, _ string) error {
				if step != c.step || recovered != nil {
					return nil
				}
				recovered = []byte(`{"standsFor":"what the recovery left"}`)
				if err := os.WriteFile(e.recordFile(sc), recovered, 0o600); err != nil {
					e.t.Fatal(err)
				}
				return errStateReread
			}
			err := e.once()
			e.syncer.fault = nil
			if recovered == nil {
				t.Fatalf("the look did not come to %q: the test does not come to what it asks about", c.step)
			}
			if got := e.rawRecord(sc); !bytes.Equal(got, recovered) {
				t.Fatalf("the record was written after the signal (the look answered %v):\n%.200s", err, got)
			}
			if !errors.Is(err, errStateReread) {
				t.Fatalf("the look answered %v", err)
			}
			for _, r := range e.plane.reports[reports:] {
				if r.ScopeID == sc.ID {
					t.Fatalf("a report was sent from the record held before: %+v", r)
				}
			}
		})
	}
}
