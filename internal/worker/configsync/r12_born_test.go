//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A file system that does not say when a file was made (proposed, waits
// for the owner; ADR-037 W1). The Worker could not tell its own files and
// directories from ones made anew under the same identity while it was
// stopped, and the scope is refused, as where the file system exchanges no
// files: nothing is applied, published or removed, and nothing of a journal
// left there is acted on.

// without has the file system of the scope's directory give no birth
// times (bornOther), as ext4 with inodes of 128 bytes does.
func (e *env) without(kind string) {
	e.t.Helper()
	name := e.path(kind)
	bornOther.Store(name, func(string) string { return "" })
	e.t.Cleanup(func() { bornOther.Delete(name) })
}

func TestR12AScopeWhoseFileSystemTellsNoTimesOfMakingIsRefused(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		for _, stopped := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, an application left %v", kind, stopped), func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				sc, other := e.shared, e.personal
				if kind == "personal" {
					sc, other = e.personal, e.shared
				}
				e.plane.publish(sc, map[string]string{"a.md": "A\n", "d/b.md": "b1\n"})
				e.looks(2)
				e.plane.publish(sc, map[string]string{"a.md": "A2\n", "d/b.md": "b2\n", "c.md": "new\n"})
				if stopped {
					if !e.crashAt("record", "") || !e.journalLeft(sc) {
						t.Fatal("the Worker did not stop with a journal: the test does not run what it names")
					}
				} else {
					e.write(kind+"/a.md", "mine\n")
					e.remove(kind + "/d/b.md")
				}
				e.plane.publish(other, map[string]string{"o.md": "o\n"})
				state := filepath.Join(e.stateDir, ledgerDir, sc.ID)
				was, record := everything(t, e.path(kind)), everything(t, state)
				e.without(kind)
				e.restart()
				sink := &logSink{}
				e.syncer.log = slog.New(sink)
				for i := range 4 {
					if err := e.once(); err != nil {
						t.Fatalf("look %d failed: %v (a refused scope is no failure of the look)", i, err)
					}
				}
				same := func(when string) {
					t.Helper()
					if d := sameEverything(was, everything(t, e.path(kind))); d != "" {
						t.Errorf("%s: the refused directory changed: %s", when, d)
					}
					if d := sameEverything(record, everything(t, state)); d != "" {
						t.Errorf("%s: what is stored of the refused scope changed: %s", when, d)
					}
				}
				same("after the looks")
				e.holds(kindDirs[other.Kind]+"/o.md", "o\n")
				for _, s := range e.plane.published {
					if s.scopeID == sc.ID {
						t.Error("the refused scope was published")
					}
				}
				want := fmt.Sprintf("WARN scope=%s dir=%s code=scope.no_birth_time journalLeft=%v stagingLeft=%v", sc.ID, kind, stopped, stopped)
				if got := sink.refusals(); len(got) != 1 || got[0] != want {
					t.Errorf("logged %q; want once %q", got, want)
				}
				// The status says which condition refused the scope, word
				// for word as RECOVERY.md quotes it.
				text := e.path(kind) + " is not synced (scope.no_birth_time): the file system there does not say when a file was made (its birth time). Without that the Worker cannot tell its own files from files somebody made again while it was stopped, so it does nothing in this directory: nothing is applied, published or removed, and everything in it is left as it is."
				if stopped {
					text += " What an earlier run left there (an application that did not end, files in .aeos-tmp) is left untouched as well."
				}
				text += " To sync it, put the Worker's sync directory (--sync-dir) on a local volume whose file system says it (for example APFS on macOS, ext4 with inodes of 256 bytes on Linux) and start the Worker again."
				if st := e.asked(sc); st.Unsupported == nil || st.Unsupported.Code != NoBirthTime || st.Unsupported.Error() != text {
					t.Errorf("the status says %v\nwant %s", st.Unsupported, text)
				}
				if st := e.asked(other); st.Unsupported != nil {
					t.Errorf("the other scope is said to be refused: %v", st.Unsupported)
				}
				// A command refuses with the same.
				if _, err := ResolveIn(context.Background(), e.stateDir, kindDirs[sc.Kind], "a.md", false); err == nil || err.Error() != text {
					t.Errorf("config resolve says %v", err)
				}
				same("after the status and the command")

				// On a volume that tells it, the scope is followed again.
				bornOther.Delete(e.path(kind))
				e.restart()
				e.someLooks(4)
				if st := e.asked(sc); st.Unsupported != nil || e.journalLeft(sc) {
					t.Errorf("after the refusal: refused %v, journal left %v", st.Unsupported, e.journalLeft(sc))
				}
				e.holds(kind+"/c.md", "new\n")
			})
		}
	}
}

// One object nothing says the time of, on a volume that tells it of
// others (a file made before the volume was converted to a file system
// that tells it). At a path the revision changes or removes, or above one:
// the revision is refused with a rule of its own, before anything of it is
// moved, and goes in when the object is made anew.
func TestR12ARevisionThatWouldMoveWhatNothingSaysTheTimeOfIsRefused(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		for _, c := range []struct{ name, at, after string }{
			{"a file replaced", "d/b.md", "b2\n"},
			{"a file removed", "d/b.md", ""},
			{"the directory above", "d", "b2\n"},
		} {
			t.Run(kind+", "+c.name, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				sc := e.shared
				if kind == "personal" {
					sc = e.personal
				}
				e.plane.scopes = []*Scope{sc}
				e.apart()
				e.plane.publish(sc, map[string]string{"a.md": "A\n", "d/b.md": "b1\n"})
				e.looks(2)
				e.untold(kind, e.path(kind+"/"+c.at))
				next := map[string]string{"a.md": "A2\n"}
				if c.after != "" {
					next["d/b.md"] = c.after
				}
				e.plane.publish(sc, next)
				e.someLooks(3)
				e.holds(kind+"/a.md", "A\n")
				e.holds(kind+"/d/b.md", "b1\n")
				if r := e.last(sc); !r.Failed || r.Reason != "apply.no_birth_time" {
					t.Errorf("the report: %+v; want failed, apply.no_birth_time", r)
				}
				if got := e.unsure(sc); len(got) != 0 || e.journalLeft(sc) || len(e.keptOf(kind)) != 0 {
					t.Errorf("marked %v, journal left %v, kept %v", got, e.journalLeft(sc), e.keptOf(kind))
				}
				// The way out: the file copied to a new one under its name;
				// for a directory, the same with all in it.
				anew := e.path(kind + "/" + c.at)
				if err := os.Rename(anew, filepath.Join(t.TempDir(), "old")); err != nil {
					t.Fatal(err)
				}
				e.write(kind+"/d/b.md", "b1\n")
				e.someLooks(4)
				e.holds(kind+"/a.md", "A2\n")
				if got := fileHoldsOrNone(e.path(kind), "d/b.md"); got != c.after {
					t.Errorf("d/b.md holds %q, want %q", got, c.after)
				}
				if r := e.last(sc); r.Failed {
					t.Errorf("the report: %+v", r)
				}
				if n := len(e.plane.published); n != 0 {
					t.Errorf("%d publications", n)
				}
			})
		}
	}
}

// The question asks it of the files it makes, of which zero is no time (a
// file system without the field can leave it so), and of the scope's
// directory itself, which every journal there names.
func TestR12TheQuestionAsksWhenThingsAreMade(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name          string
		itself, files func(string) string
		want          error
	}{
		{"both told", func(b string) string { return b }, func(b string) string { return b }, nil},
		{"not of a file made now", func(b string) string { return b }, func(string) string { return "" }, errNoBirth},
		{"a file made now has the time zero", func(b string) string { return b }, func(string) string { return bornText(0, 0) }, errNoBirth},
		{"not of the directory", func(string) string { return "" }, func(b string) string { return b }, errNoBirth},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			of, err := bornNamed(dir)
			if err != nil || of == "" {
				t.Fatalf("the birth time of the directory: %q, %v", of, err)
			}
			pastTime(t, of)
			bornOther.Store(dir, func(b string) string {
				if b == of {
					return c.itself(b)
				}
				return c.files(b)
			})
			t.Cleanup(func() { bornOther.Delete(dir) })
			root, err := os.OpenRoot(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			if err := (tree{root: root}).probe(""); !errors.Is(err, c.want) {
				t.Errorf("the question is answered %v, want %v", err, c.want)
			}
			if got := everything(t, dir); len(got) != 1 {
				t.Errorf("the question left %v", got)
			}
		})
	}
}

// A file whose time of making a program set to zero (an archive unpacked
// without times, on macOS) is a file as any other: its time is zero.
func TestR12AFileMadeAtTheTimeZeroIsAFileAsAnyOther(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
	e.looks(2)
	if err := os.Chtimes(e.path("personal/a.md"), time.Unix(0, 0), time.Unix(0, 0)); err != nil {
		t.Fatal(err)
	}
	if got, err := bornNamed(e.path("personal/a.md")); err != nil || got != bornText(0, 0) {
		t.Skipf("this file system does not set the birth time of a file (%q, %v)", got, err)
	}
	e.plane.publish(e.personal, map[string]string{"a.md": "A2\n"})
	e.someLooks(3)
	e.holds("personal/a.md", "A2\n")
	if r := e.last(e.personal); r.Failed || len(e.unsure(e.personal)) != 0 || len(e.keptOf("personal")) != 0 {
		t.Errorf("the report %+v, marked %v, kept %v", r, e.unsure(e.personal), e.keptOf("personal"))
	}
}

// A volume that has another device number, and a directory on it that was
// made at another time than the one the journal names: it waits, and what
// is said of it is that it looks like the same directory after a remount.
// That is where the operator begins (RECOVERY.md), and the time is not
// what tells it from the right one.
func TestR12ARemountedDirectoryMadeAtAnotherTimeWaitsAsRemounted(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n"}, map[string]string{"a.md": "B\n"})
	if !e.crashAt("record", "") || !e.journalLeft(e.personal) {
		t.Fatal("the Worker did not stop with a journal: the test does not run what it names")
	}
	e.remounted(e.personal)
	e.madeAt("personal", e.path("personal"), bornText(1, 1))
	e.restart()
	e.someLooks(3)
	if !e.journalLeft(e.personal) {
		t.Error("the journal was taken up in a directory made at another time")
	}
	root, err := os.OpenRoot(e.path("personal"))
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if _, err := (tree{root: root}).ownJournal(filepath.Join(e.stateDir, ledgerDir, e.personal.ID)); !errors.Is(err, errRemounted) || errors.Is(err, errRootReborn) {
		t.Errorf("the journal is refused with %v", err)
	}
}
