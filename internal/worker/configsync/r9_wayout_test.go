//go:build darwin || linux

package configsync

import (
	"testing"
	"time"
)

// stampedAhead has the file system of the scope's directory say, of that
// directory and of every one in it, that it was made a day from now: as of
// directories made while the clock was ahead, or before the clock was set
// back.
func (e *env) stampedAhead(kind string) {
	e.t.Helper()
	name, ahead := e.path(kind), bornText(time.Now().Add(24*time.Hour).Unix(), 5)
	bornOther.Store(name, func(string) string { return ahead })
	e.t.Cleanup(func() { bornOther.Delete(name) })
}

// No clock is asked: a directory stamped as made later than now is applied
// to, and an application that a stop cut short in it is undone by the next
// start, in both scopes, with nobody asked and nothing marked. (Builds that
// compared the stamp with the time of the journal refused the first, or
// waited for a person after the second.)
func TestR9ADirectoryStampedLaterThanNowIsAsAnyOther(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			sc := e.shared
			if kind == "personal" {
				sc = e.personal
			}
			e.plane.scopes = []*Scope{sc}
			first := map[string]string{"a.md": "A\n", "d/b.md": "b\n"}
			e.plane.publish(sc, first)
			e.looks(2)
			e.stampedAhead(kind)
			e.plane.publish(sc, map[string]string{"a.md": "A2\n", "d/b.md": "b2\n", "d/c.md": "c\n"})
			if !e.crashAt("record", "") || !e.journalLeft(sc) {
				t.Fatal("the Worker did not stop with a journal: the test does not run what it names")
			}
			e.plane.publish(sc, first)
			e.restart()
			e.someLooks(3)
			if st := e.asked(sc); st.Waiting != "" || len(st.Uncertain) != 0 || e.journalLeft(sc) {
				t.Errorf("the status after the stop: %+v, journal left %v", st, e.journalLeft(sc))
			}
			e.holds(kind+"/a.md", "A\n")
			e.holds(kind+"/d/b.md", "b\n")
			e.plane.publish(sc, map[string]string{"a.md": "A3\n", "d/b.md": "b3\n"})
			e.someLooks(2)
			if r := e.last(sc); r.Failed || r.Reason != "" {
				t.Fatalf("the report: %+v; want the revision applied", r)
			}
			e.holds(kind+"/a.md", "A3\n")
			e.holds(kind+"/d/b.md", "b3\n")
		})
	}
}
