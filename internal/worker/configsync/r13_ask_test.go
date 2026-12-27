//go:build darwin || linux

package configsync

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// When a thing was made is asked in many places, and has three answers that
// are not a time: the file system has none, asking failed, and another time
// than the one recorded. "None" is never written down as what a thing of the
// Worker's is known by (Codex R13-M3): a journal, a file or a directory with
// none beside its identity could never be shown to be the Worker's again.

// The file system tells the time of the scope's directory while it is asked
// whether the Worker can sync there, and none when the journal is begun. No
// journal is begun then, and nothing is moved: a stop right before the
// revision was recorded left a journal no recovery would take up, for good.
func TestR13NoJournalIsBegunWhereNothingSaysWhenTheDirectoryWasMade(t *testing.T) {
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
			e.plane.publish(sc, map[string]string{"k.md": "K\n"})
			e.looks(2)
			e.plane.publish(sc, map[string]string{"k.md": "K\n", "n.md": "N\n"})
			e.restart()
			dir := e.path(kind)
			root, err := bornNamed(dir)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { bornOther.Delete(dir); probeSteps.Delete(dir) })
			asked := false
			probeSteps.Store(dir, func(step string) error {
				if step == "checked" {
					bornOther.Store(dir, func(b string) string {
						if b == root {
							asked = true
							return ""
						}
						return b
					})
				}
				return nil
			})
			stopped := e.stopAt(func(step, _ string) error {
				switch step {
				case "stage":
					bornOther.Delete(dir)
				case "record":
					panic(crash{})
				}
				return nil
			})
			bornOther.Delete(dir)
			probeSteps.Delete(dir)
			if !asked {
				t.Fatal("the directory was not asked again: the test does not run what it names")
			}
			if stopped || e.journalLeft(sc) {
				t.Errorf("a journal was begun (stopped %v, left %v)", stopped, e.journalLeft(sc))
			}
			if r := e.last(sc); !stopped && (!r.Failed || r.Reason != "apply.no_birth_time") {
				t.Errorf("the report: %+v; want failed, apply.no_birth_time", r)
			}
			// Told again, the revision goes in.
			e.restart()
			e.syncer.fault = nil
			e.someLooks(4)
			e.holds(kind+"/n.md", "N\n")
			if e.journalLeft(sc) || len(e.unsure(sc)) != 0 || len(e.plane.published) != 0 {
				t.Errorf("journal left %v, marked %v, %d publications", e.journalLeft(sc), e.unsure(sc), len(e.plane.published))
			}
		})
	}
}

// What the Worker makes and nothing says the time of is not written down as
// its own: a directory on the way to a path, a file staged, a file written
// again by an undoing.
func TestR13WhatIsMadeWithNoTimeIsNotRecordedAsTheWorkers(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	bornOther.Store(dir, func(string) string { return "" })
	t.Cleanup(func() { bornOther.Delete(dir) })
	tr := tree{root: root, unsynced: true}
	d, err := tr.makeStaging()
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256([]byte("A\n"))
	sum := hex.EncodeToString(digest[:])
	changes := []change{{Path: "a.md", Before: absent, After: sum}}
	log := &memLog{}
	pl := &placer{t: tr, d: d, j: &journal{Changes: changes, Steps: map[string]*step{}}, log: log, last: map[string]string{}}
	defer pl.close()
	if err := pl.stage(changes, func(string) ([]byte, bool) { return []byte("A\n"), true }); !errors.Is(err, errNoBirth) {
		t.Errorf("staged: %v", err)
	}
	st := &step{}
	if h, err := pl.make("a.md", st, []byte("A\n"), sum); !errors.Is(err, errNoBirth) || h != nil {
		t.Errorf("written again: %v", err)
	}
	if len(st.Own) != 0 || pl.j.Steps["a.md"] != nil && len(pl.j.Steps["a.md"].Own) != 0 {
		t.Errorf("recorded as the Worker's: %+v, %+v", st.Own, pl.j.Steps["a.md"])
	}
	if err := pl.makeWay("d/x.md", nil, false); !errors.Is(err, errNoBirth) {
		t.Errorf("the directory: %v", err)
	}
	for _, e := range pl.j.Dirs {
		if e.kind() == dirMade {
			t.Errorf("recorded as made: %+v", e)
		}
	}
}

// unanswered has the file system of the scope's directory give an error
// when it is asked when a thing was made, while on says so.
func (e *env) unanswered(kind string, on func(born string) bool) {
	e.t.Helper()
	dir := e.path(kind)
	bornOther.Store(dir, func(born string) (string, error) {
		if on(born) {
			return "", &fs.PathError{Op: "statx", Path: dir, Err: errors.New("operation not permitted")}
		}
		return born, nil
	})
	e.t.Cleanup(func() { bornOther.Delete(dir) })
}

// Asking when a thing was made fails (Codex R13-M2): that is no answer, and
// not that the file system has none. The look fails and says so; nothing is
// concluded, nothing is remembered, and the next look asks again. Before,
// the scope was refused as on a file system without times, until the Worker
// was started again, and the status said nothing of it.
func TestR13WhereAskingWhenThingsWereMadeFailsTheNextLookAsksAgain(t *testing.T) {
	t.Parallel()
	first := map[string]string{"a.md": "A\n", "b.md": "B\n", "d/c.md": "C\n", "g/h.md": "H\n"}
	next := map[string]string{"a.md": "A2\n", "d/c.md": "C2\n", "e/n.md": "N\n"}
	for _, kind := range []string{"personal", "shared"} {
		// from, at: the step from which on it fails, to the end of the
		// look. "": from the question of the look on.
		for _, c := range []struct{ name, from, at string }{
			{"the question", "", ""},
			{"the journal", "checked", ""},
			{"the first file staged", "stage", "a.md"},
			{"the first change judged", "commit", "a.md"},
			{"a change in a directory judged", "commit", "d/c.md"},
			{"after a move", "after", "a.md"},
			{"after the last move", "record", ""},
			{"after the revision was recorded", "recorded", ""},
		} {
			t.Run(kind+", "+c.name, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				sc := e.shared
				if kind == "personal" {
					sc = e.personal
				}
				e.plane.scopes = []*Scope{sc}
				e.plane.publish(sc, first)
				e.looks(2)
				e.plane.publish(sc, next)
				e.restart()
				sink := &logSink{}
				e.syncer.log = slog.New(sink)
				fails, asked := c.from == "", 0
				e.unanswered(kind, func(string) bool {
					if fails {
						asked++
					}
					return fails
				})
				probeSteps.Store(e.path(kind), func(step string) error {
					fails = fails || c.from == step
					return nil
				})
				t.Cleanup(func() { probeSteps.Delete(e.path(kind)) })
				e.syncer.fault = func(step, p string) error {
					fails = fails || c.from == step && p == c.at
					return nil
				}
				err := e.once()
				if asked == 0 {
					t.Fatal("nothing was asked: the test does not run what it names")
				}
				if c.from == "" && err == nil {
					t.Error("the look did not fail")
				}
				if got := sink.refusals(); len(got) != 0 {
					t.Errorf("said as a refusal: %q", got)
				}
				causes := map[string]bool{}
				for _, r := range sink.recs {
					r.Attrs(func(a slog.Attr) bool {
						if a.Key == "cause" {
							causes[a.Value.String()] = true
						}
						if strings.Contains(a.Value.String(), e.path(kind)) {
							t.Errorf("a path is in the log: %s", a)
						}
						return true
					})
				}
				if len(causes) != 1 || !causes[CauseBirthUnasked] {
					t.Errorf("the log names the causes %v, want %s", causes, CauseBirthUnasked)
				}
				fails = true
				if st := e.asked(sc); !st.Unasked || !st.UnaskedTime || st.Unsupported != nil {
					t.Errorf("the status: unasked %v, refused %+v", st.Unasked, st.Unsupported)
				}
				_, derr := ResolveIn(t.Context(), e.stateDir, kind, "a.md", true)
				if derr == nil || !strings.Contains(derr.Error(), "when a file was made could not be asked") {
					t.Errorf("a command says: %v", derr)
				}

				// It answers again: the revision goes in, without a start.
				bornOther.Delete(e.path(kind))
				e.syncer.fault = nil
				e.someLooks(4)
				for p, want := range next {
					e.holds(kind+"/"+p, want)
				}
				for _, p := range []string{"b.md", "g/h.md"} {
					if got := fileHoldsOrNone(e.path(kind), p); got != "" {
						t.Errorf("%s is still there: %q", p, got)
					}
				}
				if e.journalLeft(sc) || len(e.unsure(sc)) != 0 || len(e.plane.published) != 0 {
					t.Errorf("journal left %v, marked %v, %d publications", e.journalLeft(sc), e.unsure(sc), len(e.plane.published))
				}
				// (A file made for the staging, empty, of which it could not
				// be asked what it is, is kept as anything not known is.)
				got := e.keptOf(kind)
				if c.from == "stage" && len(got) == 1 && got[0].content == "" {
					got = nil
				}
				if len(got) != 0 {
					t.Errorf("kept %+v", got)
				}
			})
		}
	}
}

// What two readings say of one another (who).
func TestR13WhoAnswersOneOfThree(t *testing.T) {
	t.Parallel()
	was := object{ID: "1:2", Sum: "aa", Born: "5.000000000"}
	for _, c := range []struct {
		name     string
		was, now object
		want     whose
	}{
		{"the one recorded", was, object{ID: "1:2", Sum: "aa", Born: "5.000000000", Name: "elsewhere"}, itself},
		{"another identity", was, object{ID: "1:3", Sum: "aa", Born: "5.000000000"}, another},
		{"other content", was, object{ID: "1:2", Sum: "bb", Born: "5.000000000"}, another},
		{"another time", was, object{ID: "1:2", Sum: "aa", Born: "5.000000001"}, unsure},
		{"no time now", was, object{ID: "1:2", Sum: "aa"}, unsure},
		{"no time recorded", object{ID: "1:2", Sum: "aa"}, was, unsure},
		{"no time at all", object{ID: "1:2", Sum: "aa"}, object{ID: "1:2", Sum: "aa"}, unsure},
		{"nothing there", was, object{}, another},
		{"nothing recorded, nothing there", object{}, object{}, another},
	} {
		if got := who(c.was, c.now); got != c.want {
			t.Errorf("%s: %d, want %d", c.name, got, c.want)
		}
	}
	if got := (&pin{o: was}).who(nil); got != another {
		t.Errorf("beside no record: %d", got)
	}
}

// The last look at a path before a move (still) asks which file is there
// and when it was made. Where the look fails, or the time cannot be asked
// for, nothing is moved. (Until round 14 it did not ask the time: Codex
// R14-M1.)
func TestR13TheLastLookBeforeAMove(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.md"), []byte("A\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	tr := tree{root: root, unsynced: true}
	o, err := tr.entry("a.md")
	if err != nil || o.ID == "" || o.Born == "" {
		t.Fatal(o, err)
	}
	read := &pin{o: o}
	if err := still(tr, "a.md", read); err != nil {
		t.Errorf("the file that was read: %v", err)
	}
	bornOther.Store(dir, func(string) (string, error) { return "", errors.New("the time was not told") })
	t.Cleanup(func() { bornOther.Delete(dir) })
	if _, err := tr.entry("a.md"); !errors.Is(err, errBirthUnasked) {
		t.Fatalf("the test does not run what it names: %v", err)
	}
	if err := still(tr, "a.md", read); !errors.Is(err, errBirthUnasked) {
		t.Errorf("the time not told: %v", err)
	}
	if err := still(tr, "gone.md", read); err != nil {
		t.Errorf("nothing there: %v", err)
	}
	// A name no file system takes: the look fails.
	if err := still(tr, strings.Repeat("a", 300), read); err == nil || errors.Is(err, errOther) {
		t.Errorf("a look that failed: %v", err)
	}
	// Codex R15-M1: so does one at the file held open (its stamp).
	bornOther.Delete(dir)
	held, err := tr.pin("a.md")
	if err != nil {
		t.Fatal(err)
	}
	defer held.close()
	if err := still(tr, "a.md", held); err != nil {
		t.Errorf("the file held: %v", err)
	}
	tr.observe = func(call, _ string) error {
		if call == "stat" {
			return syscall.EIO
		}
		return nil
	}
	if err := still(tr, "a.md", held); !errors.Is(err, syscall.EIO) {
		t.Errorf("a look at the file held that failed: %v", err)
	}
}

// A file that went away between the two system calls of one question is
// gone. That is no failure to ask when it was made.
func TestR13WhatWentAwayWhileItWasAskedIsGone(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.md"), []byte("A\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	bornOther.Store(dir, func(string) (string, error) { return "", syscall.ENOENT })
	t.Cleanup(func() { bornOther.Delete(dir) })
	if _, err := (tree{root: root, unsynced: true}).entry("a.md"); !errors.Is(err, fs.ErrNotExist) || errors.Is(err, errBirthUnasked) {
		t.Errorf("%v", err)
	}
}

// The file to be taken out goes away right before the move, and asking of
// the directory it was in fails: for the move (0), or for the question
// after it whether the file is gone (1). It fails that once, so that the
// recovery, which asks too, says nothing of it. Either way what failed is
// the asking. (The questions after those are of the directories the revision
// emptied; one that fails there leaves the directory.)
func TestR13WhereAskingFailsAfterAFileWentAway(t *testing.T) {
	t.Parallel()
	for n := range 2 {
		e := newEnv(t)
		e.plane.scopes = []*Scope{e.personal}
		e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "d/c.md": "C\n", "d/k.md": "K\n"})
		e.looks(2)
		e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "d/k.md": "K\n"})
		e.restart()
		sink := &logSink{}
		e.syncer.log = slog.New(sink)
		away, asked := false, 0
		e.unanswered("personal", func(string) bool {
			if away {
				asked++
			}
			return asked == n+1
		})
		e.syncer.fault = func(step, p string) error {
			if step == "rename" && p == "d/c.md" && !away {
				e.remove("personal/d/c.md")
				away = true
			}
			return nil
		}
		_ = e.once()
		if !away {
			t.Fatal("the move was not come to: the test does not run what it names")
		}
		causes := map[string]bool{}
		for _, r := range sink.recs {
			r.Attrs(func(a slog.Attr) bool {
				if a.Key == "cause" {
					causes[a.Value.String()] = true
				}
				return true
			})
		}
		if len(causes) != 1 || !causes[CauseBirthUnasked] {
			t.Errorf("question %d failed; the log names the causes %v", n, causes)
		}
		bornOther.Delete(e.path("personal"))
		e.syncer.fault = nil
		e.someLooks(4)
		if e.journalLeft(e.personal) || len(e.keptOf("personal")) != 0 {
			t.Errorf("question %d failed: journal left %v, kept %v", n, e.journalLeft(e.personal), e.keptOf("personal"))
		}
		e.nothingPublished()
	}
}
