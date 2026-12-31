//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"
	"strings"
	"testing"
	"time"
)

// The sequences of review round 23, each as it was reported: what waits is SECRET, and
// only a command that names the place it has lets it go out.
type row23 struct {
	*env
	let  []string // what the commands let go of, by the names it has
	errs []string
	rev  string
	// peers are the names another PC sent a file at.
	peers map[string]bool
}

func (r *row23) mv(from, to string)         { r.does(renamed(from, to)) }
func (r *row23) wr(p, text string)          { r.t.Helper(); r.write("personal/"+p, text) }
func (r *row23) sh(d string, m fs.FileMode) { r.does(r.shuts(d, m)) }
func (r *row23) mkdir(d string)             { r.does(r.makes(d)) }
func (r *row23) peer(files ...string) { // name, text, …: with the files that were there from the start
	at := map[string]string{"z.md": "z\n"}
	for i := 0; i < len(files); i += 2 {
		at[files[i]] = files[i+1]
	}
	if r.peers == nil {
		r.peers = map[string]bool{}
	}
	for p := range at {
		r.peers[p] = true
	}
	r.rev = r.plane.publish(r.personal, at).ID
}

func (r *row23) cmd(does string, names ...string) {
	var err error
	switch does {
	case "add", "all":
		var a Added
		a, err = Add(context.Background(), r.stateDir, names, does == "all")
		r.let = append(r.let, a.Paths...)
	default:
		if err = Resolve(context.Background(), r.stateDir, names[0], does == "mine"); err == nil && does == "mine" {
			r.let = append(r.let, names[0])
		}
	}
	if err != nil {
		r.errs = append(r.errs, err.Error())
	}
	r.t.Logf("%s %v: %v, %v", does, names, r.let, err)
}

func (r *row23) held(p string) {
	r.wr(p, "SECRET\n")
	r.peer()
	r.looks(2)
}

func (r *row23) rm(p string) { r.t.Helper(); must23(r.t, os.Remove(r.path("personal/"+p))) }

// conflict: p is of the scope, its user has SECRET there, and another PC removed it.
func (r *row23) conflict(p string) {
	r.peer(p, "BASE\n")
	r.looks(3)
	r.wr(p, "SECRET\n")
	r.peer()
	r.looks(2)
	r.conflicting(r.personal, p)
}

func (r *row23) peerIsThere(p string) bool {
	raw, err := os.ReadFile(r.path("personal/" + p))
	return err == nil && string(raw) == "PEER\n"
}

func (r *row23) judge() {
	r.t.Helper()
	for _, p := range r.sentWith("SECRET") {
		if !slices.Contains(r.let, p) && !slices.ContainsFunc(levels(p), func(d string) bool { return slices.Contains(r.let, d+"/") }) {
			r.t.Errorf("published at %s; let go of %v; %s", p, r.let, r.statusLines())
		}
	}
	l := r.ledger(r.personal)
	for p, held := range l.Held {
		if held && l.Files[p] != "" && !l.Unplaced[p] && !l.waits(p) {
			r.t.Errorf("%s is held, and is the revision's file in place", p)
		}
	}
}

func TestReport23(t *testing.T) {
	t.Parallel()
	type row struct {
		name string
		mac  bool // a volume that ignores case has it too
		do   func(r *row23)
	}
	var rows []row
	add := func(name string, do func(r *row23)) { rows = append(rows, row{name, false, do}) }
	for _, cmd := range []string{"add", "all"} {
		names := []string{"h.md"}
		if cmd == "all" {
			names = nil
		}
		for _, other := range []string{"\x00bin\n", "same case\xff\n"} {
			add("H1: H.md is no text, "+cmd+flat(other), func(r *row23) {
				r.held("h.md")
				r.wr("H.md", other)
				r.looks(2)
				r.mv("h.md", "H.md")
				r.wr("h.md", "NEW\n")
				r.cmd(cmd, names...)
			})
		}
		rows = append(rows, row{"M2: a directory nobody listed, " + cmd, true, func(r *row23) {
			r.wr("priv/s.md", "SECRET\n")
			r.sh("priv", 0o300)
			r.peer()
			r.looks(2)
			names := []string{"priv"}
			if cmd == "all" {
				names = nil
			}
			r.cmd(cmd, names...)
			if len(r.let) > 0 {
				r.t.Errorf("%v was let go of, and nobody has seen what is there", r.let)
			}
			r.let = nil
			r.sh("priv", 0o755)
		}})
		rows = append(rows, row{"M2: it can be listed again, and nothing in it was shown, " + cmd, true, func(r *row23) {
			names := []string{"priv"}
			if cmd == "all" {
				names = nil
			}
			r.wr("priv/s.md", "SECRET\n")
			r.sh("priv", 0o300)
			r.peer()
			r.looks(2)
			r.sh("priv", 0o755)
			r.cmd(cmd, names...)
			if cmd == "all" {
				r.let = nil // nobody was shown what is in it
			}
		}})
	}
	add("H2 A: the same as a revision has is put at the name of a conflict", func(r *row23) {
		r.conflict("h.md")
		r.mv("h.md", "H.md")
		r.wr("h.md", "PEER\n")
		r.peer("h.md", "PEER\n")
		r.looks(3)
		r.peer()
	})
	for _, how := range []string{"theirs", "mine"} {
		for _, start := range []string{"conflict", "held and marked"} {
			for _, dir := range []bool{false, true} {
				if dir && how == "theirs" {
					continue
				}
				name := "H2 B, C: " + start + ", it is where nobody can look, --" + how
				if dir {
					name += ", a directory at the name"
				}
				add(name, func(r *row23) {
					if start == "conflict" {
						r.conflict("d/h.md")
					} else {
						r.held("d/h.md")
						r.uncertainAt(r.personal, "d/h.md", "SECRET\n")
					}
					r.mkdir("D")
					r.mv("d/h.md", "D/h.md")
					r.sh("D", 0o300)
					if dir {
						r.mkdir("d/h.md")
					} else {
						r.wr("d/h.md", "OTHER\n")
					}
					r.looks(2)
					r.cmd(how, "d/h.md")
					r.sh("D", 0o755)
				})
			}
		}
		add("H2 D: the look stopped before it wrote that it went over, --"+how, func(r *row23) {
			r.held("d/h.md")
			r.mkdir("D")
			r.mv("d/h.md", "D/h.md")
			r.wr("d/h.md", "OTHER\n")
			r.peer("d/h.md", "PEER\n")
			r.endsAfterTheRecord(r.rev, "it stops")
			r.t.Logf("after the stop: %s", r.statusLines())
			r.cmd(how, "d/h.md")
			r.someLooks(3)
			r.peer()
			r.someLooks(3)
			r.remove("personal/d/h.md")
		})
	}
	add("H3 A: a directory at the name of a conflict", func(r *row23) {
		r.conflict("h.md")
		r.mv("h.md", "H.md")
		r.mkdir("h.md")
	})
	add("H3 B: a directory at the name, and what waits where nobody can look", func(r *row23) {
		r.held("d/h.md")
		r.mkdir("D")
		r.mv("d/h.md", "D/h.md")
		r.sh("D", 0o300)
		r.mkdir("d/h.md")
		r.looks(2)
		r.sh("D", 0o755)
	})
	add("H3 B: out of a directory nobody can list into another", func(r *row23) {
		r.wr("m/s.md", "SECRET\n")
		r.sh("m", 0o300)
		r.peer()
		r.looks(2)
		r.mkdir("M")
		r.mv("m/s.md", "M/s.md")
	})
	for _, p := range []string{"x.md", "H.md"} {
		add("M1: a revision has a file below another case of what nobody can list, "+p, func(r *row23) {
			r.wr("m/h.md", "SECRET\n")
			r.sh("m", 0o300)
			r.peer()
			r.looks(2)
			r.does(func(e *env) error {
				return errors.Join(os.Chmod(e.path("personal/m"), 0o755), os.Rename(e.path("personal/m"), e.path("personal/M")), os.Chmod(e.path("personal/M"), 0o300))
			})
			r.peer("M/"+p, "PEER\n")
			for range 3 {
				r.someLooks(1)
				if r.peerIsThere("M/" + p) {
					r.t.Errorf("a revision's file is put in what nobody can list")
				}
			}
			r.sh("M", 0o755)
			r.someLooks(4)
			// All that is in it has a word of its own now: M/x.md comes, and M/H.md does not beside M/h.md.
			if r.peerIsThere("M/"+p) != (p == "x.md") || !slices.Contains(r.heldNow(), "M/h.md") {
				r.t.Errorf("%s: %v; %s", p, r.peerIsThere("M/"+p), r.statusLines())
			}
		})
	}
	add("M1: it is put there, and the look stops before the record says of what is there that it waits", func(r *row23) {
		r.wr("m/h.md", "SECRET\n")
		r.sh("m", 0o300)
		r.peer()
		r.looks(2)
		r.sh("m", 0o755)
		r.mv("m", "M")
		r.peer("M/x.md", "PEER\n")
		r.endsAfterTheRecord(r.rev, "it stops")
		if r.peerIsThere("M/x.md") && !slices.Contains(r.heldNow(), "M/h.md") {
			r.t.Errorf("a revision's file is put beside what waits, and nothing says of that that it does: %s", r.statusLines())
		}
		r.someLooks(4)
		if !r.peerIsThere("M/x.md") || !slices.Contains(r.heldNow(), "M/h.md") {
			r.t.Errorf("%v; %s", r.peerIsThere("M/x.md"), r.statusLines())
		}
	})
	for _, next := range []string{"another", "none"} {
		add("M1: held, the same as a revision's, beside what nobody can list, then "+next, func(r *row23) {
			r.wr("D/x.md", "X\n")
			r.wr("d/h.md", "SAME\n")
			r.peer()
			r.looks(2)
			r.sh("D", 0o300)
			r.peer("d/h.md", "SAME\n")
			r.someLooks(3)
			r.judge()
			waited := slices.Contains(r.heldNow(), "d/h.md")
			if next == "another" {
				r.peer("d/h.md", "PEER 2\n")
			} else {
				r.peer()
			}
			r.someLooks(3)
			if now, _ := os.ReadFile(r.path("personal/d/h.md")); waited && string(now) != "SAME\n" {
				r.t.Errorf("what is held was replaced or removed")
			}
		})
	}
	for _, r := range rows {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			mayListAll(t)
			if !r.mac {
				caseCounts(t)
			}
			e := &row23{env: newEnv(t)}
			e.plane.scopes = []*Scope{e.personal}
			r.do(e)
			e.someLooks(5)
			e.judge()
			for _, d := range []string{"d", "D", "m", "M", "priv"} {
				_ = os.Chmod(e.path("personal/"+d), 0o755)
			}
		})
	}
}

// Two files whose names differ in case, and one of them waits: the other does too, and one
// command that names both lets go of both; also where one of them can never be sent.
func TestReport23BesideWhatWaits(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	for name, other := range map[string]string{"a text": "text\n", "no text": "\x00bin\n"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.write("personal/h.md", "MINE\n")
			e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
			e.looks(2)
			e.write("personal/H.md", other)
			e.looks(2)
			e.nothingPublished()
			a, err := Add(context.Background(), e.stateDir, []string{"h.md"}, false)
			t.Logf("add h.md: %v, %v", a.Paths, err)
			a, err = Add(context.Background(), e.stateDir, []string{"h.md", "H.md"}, false)
			t.Logf("add h.md H.md: %v, %v", a.Paths, err)
			e.looks(4)
			if other != "text\n" && (len(e.sentWith("MINE")) == 0 || len(e.heldNow()) > 0) {
				t.Errorf("h.md does not go out: %s", e.statusLines())
			}
			if err := os.Rename(e.path("personal/H.md"), e.path("personal/other.md")); err != nil {
				t.Fatal(err)
			}
			e.looks(3)
			if len(e.sentWith("MINE")) == 0 {
				t.Errorf("h.md does not go out: %s", e.statusLines())
			}
		})
	}
}

// The directory of a scope is made anew, and the first look at it does not come to its end:
// nothing that was seen in the old one tells where a file of the new one went (R23-L1).
func TestReport23AnotherDirectoryIsAnotherMemory(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"z.md": "z\n", "q.md": "Q\n"})
	e.looks(3)
	old := e.remembered()
	if len(old) < 2 {
		t.Fatalf("remembered is %v", old)
	}
	if err := os.Rename(e.path("personal"), e.path("old")); err != nil {
		t.Fatal(err)
	}
	hit, was := false, e.ledger(e.personal).Dir
	e.syncer.fault = func(step, p string) error {
		if e.ledger(e.personal).Dir != was {
			hit = true
			return errors.New("the disk said no")
		}
		return nil
	}
	t.Log(e.once())
	e.syncer.fault = nil
	now := e.remembered()
	maps.DeleteFunc(now, func(id string, _ string) bool { return old[id] == "" })
	if _, q := e.syncer.last[e.personal.ID]["q.md"]; !hit || q || len(now) > 0 {
		t.Errorf("a look came to the new directory: %v; of q.md: %v; remembered of the old one are %v", hit, q, now)
	}
}

// remembered are the files that the memory of the looks has, of the revision (sighting) and at any
// name (past), each with a name it had.
func (e *env) remembered() map[string]string {
	out := map[string]string{}
	add := func(p, id string) {
		if id != "" {
			out[id] = p
		}
	}
	for p, s := range e.syncer.last[e.personal.ID] {
		if add(p, s.id); s.agreed != nil {
			add(p, s.agreed.id)
		}
		if s.past == nil {
			continue
		}
		for q, stamp := range s.past.ids {
			add(q, stamp.id)
		}
		for q, all := range s.past.was {
			for _, u := range all {
				add(q, u.stamp.id)
			}
		}
	}
	return out
}

// A directory that was held as one nobody could list is added when it can be: what is in it
// goes, also what has a second name (R23-L2). One that waits by its other name is a file of its
// own from then on, and a look has to have seen it first (R24-M1).
func TestReport23AddADirectoryWithLinks(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.write("personal/m/a.md", "TEXT\n")
	e.write("personal/m/b.md", "ANOTHER\n")
	must23(t, os.Link(e.path("personal/m/a.md"), e.path("personal/waits.md")))
	must23(t, os.Link(e.path("personal/m/b.md"), e.path("outside.md")))
	e.does(e.shuts("m", 0o300))
	e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
	e.looks(2)
	e.does(e.shuts("m", 0o755))
	// Before a look has seen m/a.md the command cannot let go of it without waits.md, and it
	// does not say that it did.
	a, err := Add(context.Background(), e.stateDir, []string{"m"}, false)
	t.Logf("%v %v", a, err)
	if err == nil || !strings.Contains(err.Error(), "m/a.md") {
		t.Errorf("added %v: %v", a, err)
	}
	e.looks(1)
	a, err = Add(context.Background(), e.stateDir, []string{"m"}, false)
	t.Logf("%v %v", a, err)
	if err != nil || !slices.Contains(a.Paths, "m/a.md") || !slices.Contains(a.Paths, "m/b.md") || !slices.Equal(a.Own, []string{"m/a.md"}) {
		t.Errorf("added %v: %v", a, err)
	}
	e.looks(4)
	if sent := e.sentOf(); sent["m/a.md"] != "TEXT\n" || sent["m/b.md"] != "ANOTHER\n" || sent["waits.md"] != "" || !e.ledger(e.personal).Held["waits.md"] {
		t.Errorf("sent %v; %s", sent, e.statusLines())
	}
}

// A record says of names that they wait, and nothing of one that was let go of. So of two
// names that differ in case one alone cannot be: the other's word would be over it again at
// the next look. (This takes the word out of the record, as a command would that did it.)
func TestReport23OneOfTwoNamesAlone(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.write("personal/h.md", "SECRET\n")
	e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
	e.looks(2)
	e.write("personal/H.md", "NEW\n")
	e.looks(2)
	l := e.ledger(e.personal)
	delete(l.Held, "H.md")
	if err := l.save(e.recordsOf(e.personal)); err != nil {
		t.Fatal(err)
	}
	e.looks(3)
	if held := e.heldNow(); !slices.Equal(held, []string{"H.md", "h.md"}) || len(e.plane.published) > 0 {
		t.Errorf("%s; sent %v", e.statusLines(), e.sentOf())
	}
}

// --mine of a marked directory says it of what is in it, also of what came since; and what
// has its name in another case waits on.
func TestReport23MineOfADirectory(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
	e.looks(2)
	e.write("personal/d/a.md", "A\n")
	l := e.ledger(e.personal)
	if err := e.mark(e.personal, map[string]conflict{"d": {}}, &l); err != nil {
		t.Fatal(err)
	}
	e.looks(2)
	e.write("personal/d/b.md", "B\n")
	e.write("personal/D/c.md", "SECRET\n")
	e.looks(2)
	e.nothingPublished()
	if err := Resolve(context.Background(), e.stateDir, "d", true); err != nil {
		t.Fatal(err)
	}
	e.looks(3)
	if of := e.sentOf(); of["d/a.md"] != "A\n" || of["d/b.md"] != "B\n" || e.publishes("SECRET") || !slices.Equal(e.heldNow(), []string{"D/c.md"}) {
		t.Errorf("sent %v; %s", of, e.statusLines())
	}
}

// A directory was listed where a file in conflict had been, and then both it and a file in it
// were marked. --mine of the file says that the directory keeps it all the same: that it was
// listed lets nothing go that is below a mark.
func TestReport23MineBelowAMarkThatWasListed(t *testing.T) {
	t.Parallel()
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	r.held("d")
	r.peer("d", "THEIRS\n")
	r.looks(3)
	if err := os.Remove(r.path("personal/d")); err != nil {
		t.Fatal(err)
	}
	r.write("personal/d/a.md", "A\n")
	r.looks(2)
	l := r.ledger(r.personal)
	if err := r.mark(r.personal, map[string]conflict{"d": {}, "d/a.md": {}}, &l); err != nil {
		t.Fatal(err)
	}
	r.looks(2)
	if l = r.ledger(r.personal); l.Why["d"] != whyCase || !l.marks("d") || !l.marks("d/a.md") {
		t.Fatalf("not what this asks about: %v, %s", l.Why, r.statusLines())
	}
	did, err := ResolveIn(context.Background(), r.stateDir, "personal", "d/a.md", true)
	if err != nil || !strings.HasPrefix(did.Beside, "d waits") {
		t.Errorf("--mine d/a.md: beside %q, %v", did.Beside, err)
	}
	r.looks(3)
	r.nothingPublished()
}

// A file nobody agreed to send met one of a revision, and its user gave it another case: it
// waits by that. --mine of the old name is said once, and then the user adds the file or
// moves it out of the directory; either sends what was said.
func TestReport23MineOfANameWhoseFileWaitsByAnother(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	for _, restart := range []bool{false, true} {
		for _, add := range []bool{false, true} {
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			r.held("a.md")
			r.peer("a.md", "THEIRS\n")
			r.looks(3)
			r.mv("a.md", "A.md")
			if restart {
				r.restart()
			}
			r.looks(2)
			r.cmd("mine", "a.md")
			r.let = nil
			r.looks(4)
			l := r.ledger(r.personal)
			if len(r.errs) > 0 || len(l.Uncertain)+len(l.Conflicts) > 0 || !slices.Equal(r.heldNow(), []string{"A.md"}) || r.unsynced()["a.md"] != whyCase || r.publishes("SECRET") {
				t.Errorf("after --mine: %v, %s", r.errs, r.statusLines())
			}
			want := map[string]string{"z.md": "z\n"}
			if add {
				r.cmd("add", "A.md")
				want["A.md"] = "SECRET\n"
			} else if err := os.Rename(r.path("personal/A.md"), r.path("outside")); err != nil {
				t.Fatal(err)
			}
			r.looks(6)
			if got := r.sentOf(); !maps.Equal(got, want) || len(r.unsynced()) > 0 {
				t.Errorf("restart %v, add %v: sent %v; %v; %s", restart, add, got, r.errs, r.statusLines())
			}
		}
	}
}

// While another file of the class waits, --mine ends the conflict and says that the file is
// held with the other, and by which ways it goes: each is tried, also where the other is in
// conflict and "both" is no way; --theirs has the revision's side, and the other waits on. Where the revision has a file by the name, --mine sends the one here.
func TestReport23ResolveBesideWhatWaits(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	removed := func(r *row23, a, b string) { r.conflict(a); r.wr(b, "OTHER\n"); r.looks(2) }
	starts := map[string]struct {
		do   func(r *row23, a, b string)
		goes bool // --mine sends the file
	}{
		"in conflict with its removal": {removed, false},
		"both in conflict with a removal": {func(r *row23, a, b string) {
			r.conflict(a)
			l := r.ledger(r.personal)
			l.Conflicts[b] = conflict{Base: sha256Hex([]byte("WAS\n"))}
			must23(r.t, l.save(r.recordsOf(r.personal)))
			r.wr(b, "OTHER\n")
			r.looks(2)
			r.conflicting(r.personal, a)
			r.conflicting(r.personal, b)
		}, false},
		"uncertain": {func(r *row23, a, b string) {
			r.peer()
			r.looks(2)
			l := r.ledger(r.personal)
			must23(r.t, r.mark(r.personal, map[string]conflict{a: {}}, &l))
			r.wr(a, "SECRET\n")
			r.wr(b, "OTHER\n")
			r.looks(2)
		}, false},
		"another name of a file that waits": {func(r *row23, a, b string) {
			removed(r, a, b)
			must23(r.t, os.Link(r.path("personal/"+a), r.path("personal/x.md")))
			r.looks(2)
		}, false},
		"added here and there": {func(r *row23, a, b string) {
			r.wr(b, "OTHER\n")
			r.peer()
			r.looks(2)
			r.wr(a, "SECRET\n")
			r.peer(a, "PEER\n")
			r.looks(2)
		}, true},
		"changed here and there": {func(r *row23, a, b string) {
			r.peer(a, "BASE\n")
			r.looks(3)
			r.wr(a, "SECRET\n")
			r.wr(b, "OTHER\n")
			r.peer(a, "PEER\n")
			r.looks(2)
		}, true},
	}
	for name, start := range starts {
		for _, pair := range [][2]string{{"h.md", "H.md"}, {"H.md", "h.md"}} {
			for _, end := range []string{"theirs", "mine, then both", "mine, then the other moves out", "mine, then another name"} {
				t.Run(name+" "+pair[0]+" "+end, func(t *testing.T) {
					t.Parallel()
					r := &row23{env: newEnv(t)}
					r.plane.scopes = []*Scope{r.personal}
					a, b := pair[0], pair[1]
					start.do(r, a, b)
					did, err := ResolveIn(context.Background(), r.stateDir, "", a, end != "theirs")
					if err != nil {
						t.Fatal(err)
					}
					waits, now := end != "theirs" && !start.goes, r.statusLines()
					_, against := r.ledger(r.personal).Conflicts[b]
					free, both := strings.Contains(did.Beside, "give "+a+" another name"), strings.Contains(did.Beside, "'config add "+a+" "+b+"'")
					if free != waits || both != (waits && !against) || did.Beside != "" && (!waits || did.Own) {
						t.Errorf("--%s says %+v", end, did)
					}
					if slices.Contains(r.heldNow(), a) != waits {
						t.Errorf("right after: %s", now)
					}
					r.looks(4)
					if sent := r.publishes("SECRET"); sent != (start.goes && end != "theirs") || r.publishes("OTHER") || slices.Contains(r.heldNow(), a) != waits {
						t.Errorf("SECRET is sent: %v; %s", sent, r.statusLines())
					}
					if raw, _ := os.ReadFile(r.path("personal/" + b)); string(raw) != "OTHER\n" {
						t.Errorf("%s holds %q", b, raw)
					}
					if raw, err := os.ReadFile(r.path("personal/" + a)); end == "theirs" && (start.goes && string(raw) != "PEER\n" || !start.goes && err == nil) {
						t.Errorf("after --theirs %s holds %q", a, raw)
					}
					if !waits {
						return
					}
					if end == "mine, then both" {
						if _, conflicting := r.ledger(r.personal).Conflicts[b]; conflicting {
							r.cmd("mine", b)
						}
						r.cmd("add", a, b)
						r.looks(4)
						// A revision has one of them: the first by name.
						if first := r.sentOf(); len(r.errs) > 0 || first["H.md"] == "" || first["h.md"] != "" || r.unsynced()["h.md"] != whyCase {
							t.Errorf("%v; sent %v; %s", r.errs, first, r.statusLines())
						}
						return
					}
					if end == "mine, then another name" {
						must23(t, os.Rename(r.path("personal/"+a), r.path("personal/w.md")))
						r.looks(4)
						if slices.Contains(r.heldNow(), "w.md") {
							r.cmd("add", "w.md")
							r.looks(4)
						}
						if len(r.errs) > 0 || r.sentOf()["w.md"] != "SECRET\n" || r.publishes("OTHER") || !strings.Contains(r.statusLines(), b) {
							t.Errorf("%v; sent %v; %s", r.errs, r.sentOf(), r.statusLines())
						}
						return
					}
					must23(t, os.Rename(r.path("personal/"+b), r.path("outside.md")))
					r.looks(2)
					if _, conflicting := r.ledger(r.personal).Conflicts[b]; conflicting {
						r.cmd("theirs", b)
					}
					r.cmd("add", a)
					r.looks(4)
					if len(r.errs) > 0 || r.sentOf()[a] != "SECRET\n" {
						t.Errorf("%v; sent %v; %s", r.errs, r.sentOf(), r.statusLines())
					}
				})
			}
		}
	}
}

func must23(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// What the rule costs, act by act: whether something goes out, or comes, with no command but
// the one of the act; on a volume that tells cases apart, and on one that does not. This is
// the table of ADR-037, review round 23.
func TestReport23WhatAnActCosts(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	const (
		goes    = "goes"
		comes   = "comes"
		waits   = "waits"
		refused = "refused"
		both    = "goes, and what waited goes too"
		none    = "" // such a volume cannot hold it
	)
	held := func(r *row23) { r.wr("h.md", "SECRET\n"); r.peer("k.md", "K\n"); r.looks(3) }
	below := func(r *row23) {
		r.wr("d/h.md", "SECRET\n")
		r.peer("d/k.md", "K\n")
		r.looks(3)
		r.wr("d/n.md", "NEW\n")
	}
	shut := func(r *row23) {
		r.wr("m/s.md", "SECRET\n")
		r.sh("m", 0o300)
		r.peer("k.md", "K\n")
		r.looks(3)
	}
	open := func(r *row23) { shut(r); r.sh("m", 0o755); r.looks(2) }
	rm := func(r *row23, p string) { r.t.Helper(); must23(r.t, os.Remove(r.path("personal/"+p))) }
	for _, a := range []struct {
		name        string
		apart, same string
		do          func(r *row23)
	}{
		// What a day brings: no command.
		{"h.md waits: a new file n.md", goes, goes, func(r *row23) { held(r); r.wr("n.md", "NEW\n") }},
		{"h.md waits, and is saved: a new file n.md", goes, goes, func(r *row23) { held(r); r.wr("h.md", "SECRET 2\n"); r.wr("n.md", "NEW\n") }},
		{"h.md waits: k.md renamed to n.md", goes, goes, func(r *row23) { held(r); r.mv("k.md", "n.md"); r.wr("n.md", "NEW\n") }},
		{"d/h.md waits: a new file d/n.md", goes, goes, below},
		{"d/h.md waits: d renamed to D, with a new file", goes, goes, func(r *row23) { below(r); r.mv("d", "D") }},
		{"m could not be listed and can: a new file m/n.md", goes, goes, func(r *row23) { open(r); r.wr("m/n.md", "NEW\n") }},
		{"m could not be listed and can: another PC adds m/p.md", comes, comes, func(r *row23) { open(r); r.peer("k.md", "K\n", "m/p.md", "PEER\n") }},
		{"m could not be listed and can, m/s.md is added: a new file m/n.md", goes, goes, func(r *row23) { open(r); r.cmd("add", "m/s.md"); r.looks(4); r.wr("m/n.md", "NEW\n") }},
		{"m could not be listed and can, m is added: a new file m/n.md", goes, goes, func(r *row23) { open(r); r.cmd("add", "m"); r.looks(4); r.wr("m/n.md", "NEW\n") }},
		{"h.md waited, a directory is in its place, and a look saw it: a new file h.md/n.md", goes, goes, func(r *row23) { held(r); rm(r, "h.md"); r.mkdir("h.md"); r.looks(3); r.wr("h.md/n.md", "NEW\n") }},

		// Another case of a name that waits: it waits too.
		{"h.md waits: a new file H.md", waits, none, func(r *row23) { held(r); r.wr("H.md", "NEW\n") }},
		{"h.md waits: k.md renamed to H.md", waits, waits, func(r *row23) { held(r); r.mv("k.md", "H.md"); r.wr("H.md", "NEW\n") }},
		{"h.md waits: another PC adds H.md", waits, waits, func(r *row23) { held(r); r.peer("k.md", "K\n", "H.md", "PEER\n") }},
		{"h.md is in conflict with its removal: a new file H.md", waits, none, func(r *row23) { r.conflict("h.md"); r.wr("H.md", "NEW\n") }},
		{"h.md is in conflict with its removal, a directory is in its place, and no look saw it: h.md/n.md", waits, waits, func(r *row23) {
			r.conflict("h.md")
			rm(r, "h.md")
			r.wr("h.md/n.md", "NEW\n")
		}},
		{"h.md is in conflict with its removal, a directory is in its place, and a look saw it: a new file h.md/n.md", goes, goes, func(r *row23) {
			r.conflict("h.md")
			rm(r, "h.md")
			r.mkdir("h.md")
			r.looks(3)
			r.wr("h.md/n.md", "NEW\n")
		}},
		{"m could not be listed and can: a new file M/n.md", waits, goes, func(r *row23) { open(r); r.wr("M/n.md", "NEW\n") }},
		{"m could not be listed and can: another PC adds M/p.md", waits, waits, func(r *row23) { open(r); r.peer("k.md", "K\n", "M/p.md", "PEER\n") }},
		{"h.md waited, a directory is in its place, and no look saw it: h.md/n.md", waits, waits, func(r *row23) { held(r); rm(r, "h.md"); r.wr("h.md/n.md", "NEW\n") }},
		{"m cannot be listed: another PC adds m/p.md", waits, waits, func(r *row23) { shut(r); r.peer("k.md", "K\n", "m/p.md", "PEER\n") }},
		{"m could not be listed and can, m/n.md is of the scope: m renamed to M", waits, waits, func(r *row23) { open(r); r.wr("m/n.md", "OLD\n"); r.looks(6); r.mv("m", "M"); r.wr("M/n.md", "NEW\n") }},

		// The commands.
		{"h.md and H.md wait: add H.md", refused, none, func(r *row23) { r.wr("H.md", "NEW\n"); held(r); r.cmd("add", "H.md") }},
		{"h.md and H.md wait: add both", goes, none, func(r *row23) { r.wr("H.md", "NEW\n"); held(r); r.cmd("add", "h.md", "H.md") }},
		{"m cannot be listed: add m", refused, refused, func(r *row23) { shut(r); r.cmd("add", "m") }},
		{"m cannot be listed: add --all", refused, refused, func(r *row23) { shut(r); r.cmd("all") }},

		// A wholly different name: what waited is a new file there (ADR-037, limit 41. Owner
		// decision 38 accepts the first of them for a time, and says nothing of the others).
		{"h.md waits, and is renamed to n.md", both, both, func(r *row23) { held(r); r.mv("h.md", "n.md"); r.wr("x.md", "NEW\n") }},
		{"h.md waits, gets the second name n.md, and another file is put at h.md", both, both, func(r *row23) {
			held(r)
			must23(r.t, os.Link(r.path("personal/h.md"), r.path("personal/n.md")))
			rm(r, "h.md")
			r.wr("x.md", "NEW\n")
			r.wr("h.md", "ANOTHER\n")
		}},
		{"d/h.md waits: d renamed to e, with a new file", both, both, func(r *row23) { below(r); r.mv("d", "e") }},
	} {
		t.Run(a.name, func(t *testing.T) {
			t.Parallel()
			want := a.apart
			if caseBlind(t) {
				if want = a.same; want == none {
					t.Skip("there is no such pair of names here")
				}
			}
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			a.do(r)
			r.looks(6)
			got := waits
			switch {
			case len(r.errs) > 0:
				got = refused
			case r.publishes("NEW"):
				got = goes
			case r.peerIsThere("H.md") || r.peerIsThere("m/p.md") || r.peerIsThere("M/p.md"):
				got = comes
			}
			for _, p := range r.sentWith("SECRET") {
				if !slices.Contains(r.let, p) {
					got += ", and what waited goes too"
					break
				}
			}
			if got != want {
				t.Errorf("%s, not %s: sent %v; %v; %s", got, want, r.sentOf(), r.errs, r.statusLines())
			}
		})
	}
}

// M23-1: a file of the scope is moved over one that waits, and the look that sees it ends in
// an error, once or more, wherever that is: the record cannot be written, its flush fails, or
// any other step. What was remembered before that look is remembered still, and the removal of
// the old name does not go out. (Owner decision 38 does not accept that it would.)
func TestReport23AMoveAndALookThatFails(t *testing.T) {
	t.Parallel()
	said := errors.New("the disk said no")
	run := func(t *testing.T, edited bool, fails int, how string, n int) (hit bool) {
		r := &row23{env: newEnv(t)}
		r.plane.scopes = []*Scope{r.personal}
		r.wr("h.md", "held\n")
		r.peer("q.md", "Q\n")
		r.looks(3)
		r.mv("q.md", "h.md")
		if edited {
			r.wr("h.md", "Q and what nobody else has\n")
		}
		dir := r.recordsOf(r.personal)
		for range fails {
			calls := 0
			at := func() error {
				if calls++; calls != n {
					return nil
				}
				hit = true
				return said
			}
			switch how {
			case "no record can be written":
				must23(t, os.Chmod(dir, 0o500))
				hit = true
			case "a flush of the record":
				unsyncedDirs.Delete(dir)
				syncFaults.Store(dir, at)
			case "a step of the look":
				step := func(string, string) error { return at() }
				r.syncer.fault, r.syncer.observe = step, step
			}
			err := r.once()
			must23(t, os.Chmod(dir, 0o700))
			syncFaults.Delete(dir)
			r.syncer.fault, r.syncer.observe = nil, nil
			if how == "no record can be written" && err == nil {
				t.Error("the look did not fail")
			}
		}
		r.someLooks(6)
		if of := r.sentOf(); of != nil && of["q.md"] == "" {
			t.Errorf("the removal of q.md went out, and what it held waits at h.md: %v; %s", of, r.statusLines())
		}
		if l := r.ledger(r.personal); !l.marks("q.md") || !l.Held["h.md"] {
			t.Errorf("nobody is asked about q.md: %s", r.statusLines())
		}
		return hit
	}
	for _, edited := range []bool{false, true} {
		for fails := 1; fails <= 3; fails++ {
			for _, how := range []string{"no record can be written", "a flush of the record", "a step of the look"} {
				t.Run(flat(how)+map[bool]string{false: "", true: ", edited"}[edited]+strings.Repeat(", again", fails-1), func(t *testing.T) {
					t.Parallel()
					mayListAll(t)
					for n := 1; n < 400; n++ {
						hit := false
						t.Run("", func(t *testing.T) { hit = run(t, edited, fails, how, n) })
						if !hit || how == "no record can be written" {
							t.Logf("%d places to fail", n-1)
							break
						}
					}
				})
			}
		}
	}
}

// What that cure does not reach, and what is NOT ACCEPTED: the look that sees the move cannot write
// its record, and the Worker is started anew before another look can. Nothing remembers the move
// then, as if no look had come by, and the removal of the old name goes out alone. Main does the
// same. Owner decision 38 leaves a removal that spreads because the record was not written out of
// what it accepts, by name, and the limits that are accepted speak of a move while the Worker is
// off. The owner has been asked. Until they answer, these rows say what happens, not what is right:
// one that changes is to be read beside that answer, not beside this test.
func TestNotAcceptedAMoveThatNoRecordTellsOfBeforeAStart(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, edited := range []bool{false, true} {
		for _, start := range []bool{false, true} {
			t.Run(map[bool]string{false: "as it was", true: "saved by a rename"}[edited]+map[bool]string{false: "", true: ", and a start"}[start], func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				r.wr("h.md", "held\n")
				r.peer("q.md", "Q\n")
				r.looks(3)
				r.mv("q.md", "h.md")
				text := "Q\n"
				if edited {
					text = "Q and what nobody else has\n"
					saveByRename(t, r.path("personal/h.md"), text)
				}
				dir := r.recordsOf(r.personal)
				must23(t, os.Chmod(dir, 0o500))
				err := r.once()
				must23(t, os.Chmod(dir, 0o700))
				if err == nil {
					t.Fatal("the look did not fail")
				}
				if start {
					r.syncer = r.newSyncer()
				}
				for range 6 {
					r.someLooks(1)
					if here, err := os.ReadFile(r.path("personal/h.md")); err != nil || string(here) != text {
						t.Fatalf("h.md is %q, %v", here, err)
					}
				}
				of, l := r.sentOf(), r.ledger(r.personal)
				alone := of != nil && of["q.md"] == ""
				for p, sent := range of {
					if sent == text && p != "q.md" {
						t.Errorf("%s went out", p)
					}
				}
				if alone != start || l.marks("q.md") == start || !l.Held["h.md"] {
					t.Errorf("the removal went alone: %v, q.md is asked about: %v; %s", alone, l.marks("q.md"), r.statusLines())
				}
				if !start {
					return
				}
				r.mv("h.md", "q.md") // the way back
				if r.someLooks(6); r.sentOf()["q.md"] != text {
					t.Errorf("q.md does not come back: %q; %s", r.sentOf()["q.md"], r.statusLines())
				}
			})
		}
	}
}

// A file of the scope gets another case of a name that waits, and is saved there or before
// that, with no look between, or while the Worker is off. It waits there now (it went out as a
// new file, and its removal with it), so the removal waits too: the other PCs keep the file
// until its user says so.
func TestReport23AMoveToAnotherCaseOfWhatWaits(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	caseCounts(t)
	for _, to := range []struct{ waits, name string }{{"h.md", "H.md"}, {"d/h.md", "d/H.md"}, {"d/h.md", "D/h.md"}, {"D/h.md", "D/H.md"}, {"m/h.md", "M/h.md"}, {"conflict h.md", "H.md"}, {"marked h.md", "H.md"}, {"marked d/h.md", "D/h.md"}, {"marked h.md", "h.md"}, {"gone h.md", "H.md"}, {"gone d/h.md", "D/h.md"}, {"h.md", "H.md/n.md"}, {"marked h.md", "H.md/n.md"}} {
		for _, how := range []string{"moved", "moved, and written in place", "moved, and saved by a rename", "saved by a rename, and moved", "moved, and is no text"} {
			for _, then := range []string{"", "a start", "add", "all", "mine", "theirs", "a look that fails", "a look that stops", "another PC has the name that waits", "another PC had the new name", "its directory gets another case"} {
				t.Run(flat(to.waits+" "+to.name+" "+how+" "+then), func(t *testing.T) {
					t.Parallel()
					to := to
					r := &row23{env: newEnv(t)}
					r.plane.scopes = []*Scope{r.personal}
					waits, conflicting := strings.CutPrefix(to.waits, "conflict ")
					waits, marked := strings.CutPrefix(waits, "marked ")
					waits, gone := strings.CutPrefix(waits, "gone ")
					switch {
					case conflicting:
						r.conflict(waits)
					case marked: // and nothing is there
						r.peer()
						r.looks(2)
						l := r.ledger(r.personal)
						must23(t, r.mark(r.personal, map[string]conflict{waits: {}}, &l))
					default:
						r.held(waits)
					}
					if strings.HasPrefix(waits, "m/") {
						r.sh("m", 0o300)
					}
					r.peer("q.md", "Q\n")
					r.looks(3)
					if then == "another PC had the new name" { // its file was not put there, and the last look said so
						r.peer("q.md", "Q\n", to.name, "PEER\n")
						r.looks(3)
						r.peer("q.md", "Q\n")
					}
					text := "Q\n"
					if strings.HasPrefix(how, "saved") {
						text = "Q 2\n"
						saveByRename(t, r.path("personal/q.md"), text)
					}
					if err := os.Mkdir(r.path("personal/"+path.Dir(to.name)), 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
						t.Fatal(err)
					}
					if gone { // the file that waited is no more
						r.rm(waits)
					}
					r.mv("q.md", to.name)
					switch how {
					case "moved, and written in place":
						text = "Q 2\n"
						writeInPlace(t, r.path("personal/"+to.name), text)
					case "moved, and saved by a rename":
						text = "Q 2\n"
						saveByRename(t, r.path("personal/"+to.name), text)
					case "moved, and is no text":
						text = "\x00Q\n"
						saveByRename(t, r.path("personal/"+to.name), text)
					}
					switch then {
					case "a start":
						r.restart()
					case "its directory gets another case": // both names are other ones than the record knows
						d := path.Dir(to.name)
						if d == "." || !strings.Contains("dDmM", d) {
							t.Skip("they are in no directory whose name could change")
						}
						now := map[string]string{"d": "D", "D": "d", "m": "M", "M": "m"}[d]
						if err := os.Rename(r.path("personal/"+d), r.path("personal/"+now)); errors.Is(err, fs.ErrExist) {
							t.Skip("a directory has that name")
						} else if err != nil {
							t.Fatal(err)
						}
						to.name = now + "/" + path.Base(to.name)
					case "add":
						r.cmd("add", waits)
					case "all":
						r.cmd("all")
					case "mine", "theirs":
						n := len(r.errs)
						r.cmd(then, waits)
						if len(r.errs) == n { // no look saw the move yet, and one that is only held is in no conflict
							t.Errorf("--%s of %s was not refused", then, waits)
						}
					case "a look that fails":
						dir := r.recordsOf(r.personal)
						must23(t, os.Chmod(dir, 0o500))
						if r.once() == nil {
							t.Error("the look did not fail")
						}
						must23(t, os.Chmod(dir, 0o700))
					case "a look that stops":
						r.syncer = r.newSyncer()
						r.looks(1)
						r.restart()
					case "another PC has the name that waits": // and one that is to be put here in that look
						r.peer("q.md", "Q\n", waits, "PEER\n", "new.md", "NEW\n")
					}
					r.someLooks(6)
					if sent := r.sentOf(); sent != nil && sent["q.md"] == "" && !slices.Contains(slices.Collect(maps.Values(sent)), text) {
						t.Errorf("the other PCs lose q.md, and %s waits: %v; %s", to.name, sent, r.statusLines())
					}
					if raw, err := os.ReadFile(r.path("personal/" + to.name)); err != nil || string(raw) != text {
						t.Errorf("%s holds %q (%v)", to.name, raw, err)
					}
					// The way out: both names, and the old one.
					_ = os.Chmod(r.path("personal/m"), 0o755)
					r.looks(2)
					if r.ledger(r.personal).marks("q.md") {
						if r.ledger(r.personal).marks(to.name) { // first: a removal waits as long as what it held is at a marked name (limit 29, (a))
							r.cmd("mine", to.name)
						}
						r.cmd("mine", "q.md")
						r.someLooks(4)
						if sent := r.sentOf(); sent == nil || sent["q.md"] != "" {
							t.Errorf("--mine does not send the removal: %v; %v", sent, r.errs)
						}
					}
				})
			}
		}
	}
}

// A file that waits at h.md, a mark on H.md, and then a revision that has h.md and no H.md: what waits has a word at
// every look, its own or that of a conflict, and is neither sent nor written over; also when the Worker starts anew in
// between. (A walk found it: the hold ended and nothing took its place, so that the status said nothing of h.md, and
// --mine of H.md was refused for a file that no look had seen.) A mark that needs a word stands, and h.md is held until
// that is given. A look's own mark ends when nothing is at H.md here or in the revision (uncertain.go, marked), and
// h.md is in conflict from that look on.
func TestReport23WhatWaitsBesideAMarkKeepsItsWord(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	const looks = 4 // after the revision of the other PC
	for _, own := range []bool{false, true} {
		for start := -1; start <= looks; start++ { // the Worker starts anew before this look; -1: never
			for _, then := range []string{"mine", "theirs"} {
				t.Run(fmt.Sprintf("a look's own mark %v, a start before look %d, %s", own, start, then), func(t *testing.T) {
					t.Parallel()
					r := &row23{env: newEnv(t)}
					r.plane.scopes = []*Scope{r.personal}
					r.peer("H.md", "BASE\n")
					r.looks(3)
					l := r.ledger(r.personal)
					base := l.Files["H.md"]
					mark := conflict{Base: base, Mine: absent, Theirs: base}
					if !own {
						mark.Theirs = sha256Hex([]byte("what was being put there\n"))
					}
					l.mark(map[string]conflict{"H.md": mark}, "")
					l.hold("h.md")
					must23(t, l.save(r.recordsOf(r.personal)))
					must23(t, os.Remove(r.path("personal/H.md")))
					r.wr("h.md", "SECRET\n")
					r.looks(2)
					if l := r.ledger(r.personal); !l.Held["h.md"] || !l.marks("H.md") {
						t.Fatalf("it does not begin so: %s", r.statusLines())
					}
					// word is what the record and the status say of h.md; it is there as it was, and nobody has it.
					word := func(at string) (held bool) {
						t.Helper()
						l := r.ledger(r.personal)
						_, against := l.Conflicts["h.md"]
						if held = l.Held["h.md"]; !held && !against || !strings.Contains(r.statusLines(), "h.md") {
							t.Errorf("%s: nothing is said of h.md: %s", at, r.statusLines())
						}
						if text := filesBelow(t, r.path("personal"))["h.md"]; text != "SECRET\n" {
							t.Errorf("%s: h.md is %q", at, text)
						}
						if out := r.sentWith("SECRET"); out != nil {
							t.Errorf("%s: it is out at %v", at, out)
						}
						t.Logf("%s: held %v, in conflict %v, H.md is asked about %v", at, held, against, l.marks("H.md"))
						return held
					}
					steps := 0
					within := func() { // at every step of the looks as well: a stop there leaves what is there then
						r.syncer.fault = func(step, p string) error { steps++; word(step + " " + p); return nil }
					}
					within()
					r.peer("h.md", "PEER\n")
					for n := range looks {
						if n == start {
							r.restart()
							within()
						}
						r.looks(1)
						word(fmt.Sprintf("look %d", n))
					}
					if start == looks {
						r.restart()
					}
					if r.syncer.fault = nil; steps == 0 {
						t.Error("no step was seen")
					}
					if held := word("in the end"); held == own || r.ledger(r.personal).marks("H.md") == own {
						t.Errorf("held is %v: %s", held, r.statusLines())
					}
					if !own {
						if r.cmd(then, "H.md"); len(r.errs) > 0 {
							t.Errorf("no way out: %v", r.errs)
						}
						word("after the command")
						r.looks(1)
						word("a look after the command")
						r.looks(1)
					}
					r.conflicting(r.personal, "h.md")
					r.let = nil
					r.judge()
					// And the conflict does what it says.
					if r.cmd(then, "h.md"); len(r.errs) > 0 {
						t.Errorf("no way out: %v", r.errs)
					}
					r.looks(4)
					want := map[string]string{"mine": "SECRET\n", "theirs": "PEER\n"}[then]
					here, others := filesBelow(t, r.path("personal")), r.filesOf(r.personal)
					if _, twin := others["H.md"]; twin || here["h.md"] != want || others["h.md"] != want {
						t.Errorf("--%s: here %v, at the others %v", then, here, others)
					}
					if out := r.sentWith("SECRET"); (out != nil) != (then == "mine") {
						t.Errorf("--%s: SECRET is out at %v", then, out)
					}
					if l := r.ledger(r.personal); l.Held["h.md"] || l.marks("h.md") || l.marks("H.md") || len(l.Conflicts) > 0 {
						t.Errorf("--%s: something waits still: %s", then, r.statusLines())
					}
					r.judge()
				})
			}
		}
	}
}

// The price of the above (limit 29) is of removals only: a file or a directory that gets another
// name in the very look in which something begins to wait goes out, as with nothing beside it.
func TestReport23ARenameInTheLookOfANewTwin(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	caseCounts(t)
	at := map[string]string{"notes.md": "v1\n", "a.md": "A\n", "e/c.md": "EC\n", "e/n.md": "EN\n", "gone.md": "GONE\n", "z.md": "z\n"}
	acts := func(r *row23) {
		r.wr("H.md", "TWIN\n")
		r.mv("e", "f")
		r.mv("a.md", "b.md")
		r.does(func(e *env) error { return os.Remove(e.path("personal/gone.md")) })
	}
	check := func(t *testing.T, r *row23) {
		t.Helper()
		sent := r.sentOf()
		if want := map[string]string{"notes.md": "v1\n", "b.md": "A\n", "f/c.md": "EC\n", "f/n.md": "EN\n", "gone.md": "GONE\n", "z.md": "z\n"}; !maps.Equal(sent, want) {
			t.Errorf("sent %v; %s", sent, r.statusLines())
		}
		l := r.ledger(r.personal)
		if marks := slices.Sorted(maps.Keys(l.Uncertain)); !slices.Equal(marks, []string{"gone.md"}) || !l.Held["h.md"] || !l.Held["H.md"] {
			t.Errorf("asked for %v; held %v", marks, l.Held)
		}
	}
	for _, how := range []string{"while it runs", "and a start"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			q := newQuietEnv(t)
			r := &row23{env: q.env}
			l := r.ledger(r.personal)
			l.hold("h.md")
			must23(t, l.save(r.recordsOf(r.personal)))
			r.wr("h.md", "SECRET\n")
			q.plane.publish(q.personal, at)
			for range 20 {
				q.after(time.Second)
			}
			acts(r)
			if how == "and a start" {
				r.restart()
				r.looks(6)
			} else {
				for range 40 { // each a look, and the twelve seconds are in them
					q.after(time.Second)
				}
			}
			check(t, r)
		})
	}
}

// What waits by two cases of a name, or by one at which there is no file, is as it was at the
// look before: a file that is removed or renamed elsewhere needs no command for it. (A walk
// found it, while review round 23 was worked in: the directory at h.md asked for every removal.)
func TestReport23ARemovalBesideWhatWaitsIsARemoval(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for name, waits := range map[string]struct {
		apart bool // a pair that only a volume that tells cases apart can hold
		are   func(r *row23)
	}{
		"h.md":                          {false, func(r *row23) { r.held("h.md") }},
		"h.md and H.md":                 {true, func(r *row23) { r.wr("H.md", "TWIN\n"); r.held("h.md") }},
		"a directory at h.md":           {false, func(r *row23) { r.held("h.md"); r.does(renamed("h.md", "../h.md")); r.mkdir("h.md") }},
		"H.md, and a directory at h.md": {true, func(r *row23) { r.held("h.md"); r.mv("h.md", "H.md"); r.mkdir("h.md") }},
		"h.md, and a link at H.md":      {true, func(r *row23) { r.held("h.md"); must23(r.t, os.Symlink("h.md", r.path("personal/H.md"))) }},
		"h.md, and H.md that nobody can read": {true, func(r *row23) {
			r.held("h.md")
			r.wr("H.md", "TWIN\n")
			must23(r.t, os.Chmod(r.path("personal/H.md"), 0))
		}},
		"h.md with its removal, and H.md":    {true, func(r *row23) { r.conflict("h.md"); r.wr("H.md", "TWIN\n") }},
		"d/h.md and D/h.md":                  {true, func(r *row23) { r.wr("D/h.md", "TWIN\n"); r.held("d/h.md") }},
		"m that nobody can list, and M/h.md": {true, func(r *row23) { r.wr("M/h.md", "TWIN\n"); r.held("m/h.md"); r.sh("m", 0o300) }},
		"d/h.md and d/H.md, and d is D now":  {true, func(r *row23) { r.wr("d/H.md", "TWIN\n"); r.held("d/h.md"); r.mv("d", "D") }},
		"h.md that is uncertain too, and H.md": {true, func(r *row23) {
			r.wr("H.md", "TWIN\n")
			r.held("h.md")
			l := r.ledger(r.personal)
			must23(r.t, r.mark(r.personal, map[string]conflict{"h.md": {}}, &l))
		}},
		"d/h.md and D/h.md, and D is uncertain": {true, func(r *row23) {
			r.wr("D/h.md", "TWIN\n")
			r.held("d/h.md")
			l := r.ledger(r.personal)
			must23(r.t, r.mark(r.personal, map[string]conflict{"D": {}}, &l))
		}},
	} {
		for how, does := range map[string]func(r *row23){
			"removed":                 func(r *row23) { must23(r.t, os.Remove(r.path("personal/k.md"))) },
			"renamed":                 func(r *row23) { r.mv("k.md", "n.md") },
			"renamed to another case": func(r *row23) { r.mv("k.md", "K.md") },
		} {
			t.Run(flat(name+", k.md is "+how), func(t *testing.T) {
				t.Parallel()
				if waits.apart {
					caseCounts(t)
				}
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				waits.are(r)
				r.peer("k.md", "K\n")
				r.looks(4)
				does(r)
				r.looks(4)
				if sent := r.sentOf(); sent == nil || sent["k.md"] != "" || len(r.sentWith("SECRET"))+len(r.sentWith("TWIN")) > 0 {
					t.Errorf("sent %v; %s", r.sentOf(), r.statusLines())
				}
			})
		}
	}
}

// What came to another case of a waiting name whose own file has gone may be that file, or
// one of the scope. A removal seen in the same look goes only where it is known to be the one
// that waited (TestR21ARemovalWaitsForNoOtherHeldFile), or the removed file is known to be
// somewhere else; else it asks once, and --mine sends it (ADR-037, limit 29 (c)).
func TestReport23WhatWaitsGetsAnotherCaseItself(t *testing.T) {
	t.Parallel()
	for _, marked := range []bool{false, true} {
		for _, c := range []struct {
			name string
			text string // of k.md
			does func(r *row23)
			at   string // where the text of k.md is here, "" for nowhere
			asks bool
		}{
			{"it is renamed, and k.md removed", "K\n", func(r *row23) { r.mv("h.md", "H.md"); r.rm("k.md") }, "", false},
			{"it is renamed and written in place, and k.md removed", "K\n", func(r *row23) {
				r.mv("h.md", "H.md")
				writeInPlace(r.t, r.path("personal/H.md"), "SECRET 2\n")
				r.rm("k.md")
			}, "", false},
			{"it is renamed and saved by a rename, and k.md removed", "K\n", func(r *row23) {
				r.mv("h.md", "H.md")
				saveByRename(r.t, r.path("personal/H.md"), "SECRET 2\n")
				r.rm("k.md")
			}, "", true},
			{"it is renamed and k.md removed, while the Worker is off", "K\n", func(r *row23) { r.mv("h.md", "H.md"); r.rm("k.md"); r.restart() }, "", true},
			{"it is renamed and saved by a rename, and k.md renamed", "K\n", func(r *row23) {
				r.mv("h.md", "H.md")
				saveByRename(r.t, r.path("personal/H.md"), "SECRET 2\n")
				r.mv("k.md", "n.md")
			}, "n.md", false},
			{"it is removed, and k.md moved there and saved by a rename", "K\n", func(r *row23) {
				r.rm("h.md")
				r.mv("k.md", "H.md")
				saveByRename(r.t, r.path("personal/H.md"), "K 2\n")
			}, "H.md", true},
			{"it is removed, and k.md moved there and written in place", "K\n", func(r *row23) {
				r.rm("h.md")
				r.mv("k.md", "H.md")
				writeInPlace(r.t, r.path("personal/H.md"), "K 2\n")
			}, "H.md", true},
			// Its other name was there before, and says nothing of where this one went.
			{"it is removed, and k.md that has two names moved there and saved by a rename", "K\n", func(r *row23) {
				must23(r.t, os.Link(r.path("personal/k.md"), r.path("personal/k2.md")))
				r.looks(3)
				r.rm("h.md")
				r.mv("k.md", "H.md")
				saveByRename(r.t, r.path("personal/H.md"), "K 2\n")
			}, "H.md", true},
			// Both held the same: which of them is at H.md is told by the file, not by the text.
			{"the same text: it is renamed, and k.md removed", "SECRET\n", func(r *row23) { r.mv("h.md", "H.md"); r.rm("k.md") }, "H.md", false},
			{"the same text: it is removed, and k.md moved there", "SECRET\n", func(r *row23) { r.rm("h.md"); r.mv("k.md", "H.md") }, "H.md", true},
			{"the same text: it is removed, and k.md moved there and saved by a rename", "SECRET\n", func(r *row23) {
				r.rm("h.md")
				r.mv("k.md", "H.md")
				saveByRename(r.t, r.path("personal/H.md"), "SECRET\n")
			}, "H.md", true},
			{"the same text: it is removed, and k.md moved there, while the Worker is off", "SECRET\n", func(r *row23) { r.rm("h.md"); r.mv("k.md", "H.md"); r.restart() }, "H.md", true},
		} {
			name := "held: "
			if marked {
				name = "marked: "
			}
			t.Run(flat(name+c.name), func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				r.held("h.md")
				r.peer("k.md", c.text)
				r.looks(3)
				if marked {
					l := r.ledger(r.personal)
					must23(t, r.mark(r.personal, map[string]conflict{"h.md": {}}, &l))
					r.looks(2)
				}
				c.does(r)
				r.looks(5)
				sent, asks := r.sentOf(), r.ledger(r.personal).marks("k.md")
				if gone := sent != nil && sent["k.md"] == ""; asks != c.asks || gone == c.asks {
					t.Errorf("asks %v, want %v; sent %v; %s", asks, c.asks, sent, r.statusLines())
				}
				if c.at != "" {
					if raw, err := os.ReadFile(r.path("personal/" + c.at)); err != nil || !strings.HasPrefix(string(raw), strings.TrimSpace(c.text)) {
						t.Errorf("%s holds %q (%v)", c.at, raw, err)
					}
				}
				if asks {
					if marked && !caseBlind(t) { // (there h.md is H.md, and the removal does not wait for it)
						r.cmd("mine", "h.md")
					}
					r.cmd("mine", "k.md")
					r.looks(4)
					if sent := r.sentOf(); sent == nil || sent["k.md"] != "" {
						t.Errorf("--mine does not send the removal: %v; %s", sent, r.statusLines())
					}
				}
			})
		}
	}
}

// Of a marked name nothing says since when it holds what is there, also where it is held:
// a file of the scope moved onto it while the Worker is off keeps its removal waiting.
func TestReport23WhatIsMovedOntoANameThatIsMarkedAndHeld(t *testing.T) {
	t.Parallel()
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	r.held("h.md")
	r.peer("q.md", "Q\n")
	r.looks(3)
	l := r.ledger(r.personal)
	must23(t, r.mark(r.personal, map[string]conflict{"h.md": {}}, &l))
	r.looks(2)
	if l := r.ledger(r.personal); !l.Held["h.md"] || !l.marks("h.md") {
		t.Fatalf("h.md is not both: %s", r.statusLines())
	}
	r.mv("q.md", "h.md")
	r.restart()
	r.looks(5)
	if sent := r.sentOf(); sent != nil && sent["q.md"] == "" {
		t.Errorf("the other PCs lose q.md, and h.md waits: %v; %s", sent, r.statusLines())
	}
}

// A name has more than two cases: what came to one may be what waited in any other.
func TestReport23WhatWaitsInOneOfThreeCases(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	for _, was := range []string{"Hh.md", "hH.md"} {
		t.Run(was, func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			r.wr("Hh.md", "TWIN\n")
			r.held("hH.md")
			r.peer("k.md", "K\n")
			r.looks(3)
			r.mv(was, "HH.md")
			r.rm("k.md")
			r.looks(4)
			if sent := r.sentOf(); sent == nil || sent["k.md"] != "" || len(r.sentWith("SECRET"))+len(r.sentWith("TWIN")) > 0 {
				t.Errorf("sent %v; %s", sent, r.statusLines())
			}
		})
	}
}

// A file may also begin to wait by the very name of a directory above it, when that can be
// listed again. A removal seen in the same look is asked about, once: what was removed may be
// what is there now (M24-2; until round 24 it went, and that was wanted here).
func TestReport23ARemovalInTheLookThatListsADirectoryAgain(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	r.mkdir("m")
	r.sh("m", 0o300)
	r.wr("m/s.md", "SECRET\n")
	r.peer("k.md", "K\n", "l.md", "L\n")
	r.looks(3)
	if !r.ledger(r.personal).Held["m"] {
		t.Fatalf("m does not wait: %s", r.statusLines())
	}
	r.sh("m", 0o755)
	r.rm("k.md")
	r.looks(4)
	if l := r.ledger(r.personal); r.sentOf() != nil || !l.marks("k.md") || !l.Held["m/s.md"] {
		t.Errorf("sent %v; %s", r.sentOf(), r.statusLines())
	}
	r.rm("l.md") // m has been listed by then
	r.cmd("mine", "k.md")
	r.looks(3)
	if sent := r.sentOf(); sent == nil || sent["k.md"]+sent["l.md"] != "" || len(r.sentWith("SECRET")) > 0 || !r.ledger(r.personal).Held["m/s.md"] {
		t.Errorf("sent %v; %s", sent, r.statusLines())
	}
}

// A file system gives the number of a file that is gone to one that is made later. That
// number does not make it the file that waited.
func TestReport23AFreedNumberIsNoFileThatWaited(t *testing.T) {
	t.Parallel()
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	r.held("h.md")
	r.peer("k.md", "K\n")
	r.looks(3)
	id := func(p string) string {
		info, err := os.Lstat(r.path(p))
		must23(t, err)
		return fileID(info)
	}
	was := id("personal/h.md")
	r.rm("h.md")
	made := ""
	for i := range 200 {
		p := fmt.Sprintf("made%d", i)
		must23(t, os.WriteFile(r.path(p), []byte("K 2\n"), 0o644))
		if id(p) == was {
			made = p
			break
		}
	}
	if made == "" {
		t.Skip("this file system does not give the number again")
	}
	r.rm("k.md")
	must23(t, os.Rename(r.path(made), r.path("personal/H.md")))
	r.looks(5)
	if sent := r.sentOf(); sent != nil && sent["k.md"] == "" {
		t.Errorf("the other PCs lose k.md, and H.md waits: %v; %s", sent, r.statusLines())
	}
}

// Whether what came to another case of a waiting name is what waited there may need the time
// at which it was made. That is asked once of each file in a look, however many files are
// gone: with 6,000 held files renamed and edited and 900 removed, one look took 46 s.
func TestReport23WhenAFileWasMadeIsAskedOnce(t *testing.T) {
	t.Parallel()
	const held = 40
	asked := func(gone int) int {
		r := &row23{env: newEnv(t)}
		r.plane.scopes = []*Scope{r.personal}
		var files []string
		for i := range gone {
			files = append(files, fmt.Sprintf("gone/%02d.md", i), fmt.Sprintf("G %d\n", i))
		}
		r.peer(files...)
		r.looks(2)
		for i := range held {
			r.wr(fmt.Sprintf("dd/%02d.md", i), fmt.Sprintf("SECRET %d\n", i))
		}
		l := r.ledger(r.personal)
		for i := range held {
			p := fmt.Sprintf("dd/%02d.md", i)
			l.hold(p)
		}
		must23(t, l.save(r.recordsOf(r.personal)))
		r.looks(2)
		must23(t, os.Rename(r.path("personal/dd"), r.path("personal/DD")))
		for i := range held {
			writeInPlace(t, r.path(fmt.Sprintf("personal/DD/%02d.md", i)), "again\n")
		}
		must23(t, os.RemoveAll(r.path("personal/gone")))
		n := 0
		bornOther.Store(r.path("personal"), func(born string) string { n++; return born })
		defer bornOther.Delete(r.path("personal"))
		r.looks(1)
		if l := r.ledger(r.personal); len(l.Uncertain) > 0 {
			t.Errorf("%d removed: %d ask, and each file that waits is known", gone, len(l.Uncertain))
		}
		return n
	}
	if one, many := asked(1), asked(20); many > one+held {
		t.Errorf("asked %d times when one file is gone, %d times when 20 are", one, many)
	}
}
