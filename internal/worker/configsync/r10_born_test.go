//go:build darwin || linux

package configsync

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Codex R9-H3, both variants of the tenth review: a directory or a file
// made anew under the identity of the one the journal names, whatever its
// times say of before and after.

// Variant A (TestZZReuse with the birth time set back): the directory of
// the scope, or one above the path, is made anew under the identity it
// had, and made to say that it is older than the journal. Nothing in it
// is changed, the journal stays, and nothing of the scope is published.
func TestR10ADirectoryMadeAnewIsToldWhateverItsBirthTimeSays(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		for _, level := range []string{"", "d"} {
			for _, file := range []bool{false, true} {
				c := reuse{kind: kind, level: level, file: file, old: true, mark: kind == "personal" && level == ""}
				t.Run(c.name(), func(t *testing.T) {
					t.Parallel()
					e, sc, _, at := c.stoppedThenMadeAnew(t)
					e.syncer.fault = func(step, _ string) error {
						if step == "commit" {
							return errors.New("this revision is not applied in this test")
						}
						return nil
					}
					was := everything(t, e.path(c.kind))
					e.someLooks(3)
					if diff := sameEverything(was, everything(t, e.path(c.kind))); diff != "" {
						t.Errorf("the directory made anew was changed: %s", diff)
					}
					if !e.journalLeft(sc) || e.asked(sc).Waiting == "" {
						t.Errorf("journal left %v, waiting %q; want the recovery to wait at %s", e.journalLeft(sc), e.asked(sc).Waiting, at)
					}
					if n := len(e.plane.published); n != 0 {
						t.Errorf("%d publications of a scope whose recovery waits", n)
					}
					if u := e.unsure(sc); kind == "shared" && level == "" && len(u) != 0 {
						t.Errorf("marked %v: the directory is known to be another, and nothing in it is the application's", u)
					}
				})
			}
		}
	}
}

// Variant B (TestZZCreated): the revision creates a file, in a directory
// the Worker makes for it or at the top, or replaces one. The Worker stops
// before the record, or goes on and has to undo the application. The user
// removes what it put and makes it again with the same content, and the
// file system gives the identities again. The head goes back. What the
// user made is not taken out of its path by the undoing, and the path is
// marked: where the times of making tell the two apart, and as well where
// nothing says when files are made, from the start or since the stop
// (identity and content alone take nothing away). In the shared directory
// nothing says then, after a stop, that the directory is the journal's:
// the whole of the journal waits, and no path is marked.
func TestR10WhatIsMadeAnewWhereTheWorkerCreatedStays(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		for _, at := range []string{"d/a.md", "a.md"} {
			for _, times := range []string{"told", "never told", "not told since the stop"} {
				for _, replaces := range []bool{false, true} {
					for _, live := range []bool{false, true} {
						if live && times == "not told since the stop" || replaces != ((at == "a.md") == (kind == "personal")) {
							// A new file and a replaced one are each run at
							// the top and in a directory, in one scope or the
							// other.
							continue
						}
						t.Run(fmt.Sprintf("%s, %s, times %s, replaces %v, live %v", kind, at, times, replaces, live), func(t *testing.T) {
							t.Parallel()
							madeAgainWhereTheWorkerPutIt(t, kind, at, times, replaces, live)
						})
					}
				}
			}
		}
	}
}

func madeAgainWhereTheWorkerPutIt(t *testing.T, kind, at, times string, replaces, live bool) {
	e := newEnv(t)
	sc := e.shared
	if kind == "personal" {
		sc = e.personal
	}
	e.plane.scopes = []*Scope{sc}
	if times == "never told" {
		e.without(kind)
	}
	before := map[string]string{"keep.md": "k\n"}
	if replaces {
		before[at] = "old\n"
	}
	e.plane.publish(sc, before)
	e.looks(2)
	e.plane.publish(sc, map[string]string{"keep.md": "k\n", at: "new\n"})
	file := e.path(kind + "/" + at)
	again := func() {
		if fileHolds(t, file) != "new\n" {
			t.Fatal("the Worker has not put its file there: the test does not run what it names")
		}
		wasFile := trueID(t, file)
		if dir := filepath.Dir(file); at != "a.md" && !live {
			wasDir := trueID(t, dir)
			if err := errors.Join(os.RemoveAll(dir), os.Mkdir(dir, 0o755)); err != nil {
				t.Fatal(err)
			}
			readAs(t, dir, wasDir)
		} else if err := os.Remove(file); err != nil {
			t.Fatal(err)
		}
		// Not in the tick the first was made in.
		time.Sleep(20 * time.Millisecond)
		if err := os.WriteFile(file, []byte("new\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		readAs(t, file, wasFile)
	}
	if live {
		done := false
		e.syncer.fault = func(step, _ string) error {
			if step != "record" || done {
				return nil
			}
			done = true
			again()
			return errors.New("the disk said no")
		}
		_ = e.once()
		e.syncer.fault = nil
		if !done {
			t.Fatal("the application came to no record: the test does not run what it names")
		}
	} else {
		if !e.crashAt("record", "") || !e.journalLeft(sc) {
			t.Fatal("the Worker did not stop with a journal: the test does not run what it names")
		}
		again()
		if times == "not told since the stop" {
			e.without(kind)
		}
		e.restart()
	}
	e.plane.publish(sc, before)
	e.someLooks(4)
	e.holds(kind+"/"+at, "new\n")
	want := "[" + at + "]"
	if kind == "shared" && !live && times != "told" {
		// Nothing says that the directory is the journal's: the whole of
		// it waits, and the status says so.
		want = "[]"
		if st := e.asked(sc); !strings.Contains(st.Waiting, wayOut) {
			t.Errorf("the status says %q; want that the recovery waits, and where the way out is", st.Waiting)
		}
	}
	if got := fmt.Sprint(e.unsure(sc)); got != want {
		t.Errorf("marked %s, want %s", got, want)
	}
	if n := len(e.plane.published); n != 0 {
		t.Errorf("%d publications of a file nobody can tell the maker of", n)
	}
	if replaces {
		// What stood there before is in the kept directory, or in the
		// staging directory while the recovery waits, or was the
		// Worker's to delete.
		for p, c := range everything(t, e.path(kind)) {
			if c == "old\n" && !strings.HasPrefix(p, asideDir) && !strings.HasPrefix(p, tmpDir) {
				t.Errorf("what stood there before is at %s", p)
			}
		}
	}
}

// remounted has the directory of sc, and all in it, under another device
// number than the journal left of sc names: what a volume that is
// unmounted and mounted again after another one was mounted has (macOS;
// inode numbers and birth times stay). The journal is written over
// rather than the volume mounted: each identity in it is given another
// device number.
func (e *env) remounted(sc *Scope) {
	e.t.Helper()
	root, _ := e.journalHead(sc)["root"].(string)
	dev, _, ok := strings.Cut(root, ":")
	if !ok {
		e.t.Fatalf("the journal names the root %q: the test does not run what it names", root)
	}
	dir := filepath.Join(e.stateDir, ledgerDir, sc.ID)
	for _, name := range []string{journalFile, logFile} {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			e.t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(strings.ReplaceAll(string(raw), `"`+dev+":", `"`+dev+"1:")), 0o600); err != nil {
			e.t.Fatal(err)
		}
	}
}

// An ordinary stop in the middle of an application, and the volume comes
// back under another device number: the recovery goes on by itself, in
// both scopes, from every stop; nothing is marked, nothing is kept,
// nothing is published. Stopped again in the recovery, with the volume
// under a third number, it goes on as well.
func TestR10ARemountedDirectoryIsRecoveredByItself(t *testing.T) {
	t.Parallel()
	before := map[string]string{"a.md": "A\n", "d/b.md": "B\n", "d/keep.md": "k\n", "e/c.md": "C\n"}
	next := map[string]string{"a.md": "A2\n", "d/keep.md": "k\n", "e/c.md": "C2\n", "f/new.md": "n\n"}
	for _, kind := range []string{"personal", "shared"} {
		for _, stop := range []string{"after a.md", "after d/b.md", "after e/c.md", "after f/new.md", "record "} {
			for _, twice := range []bool{false, true} {
				if twice && stop != "after d/b.md" && stop != "record " {
					continue
				}
				t.Run(fmt.Sprintf("%s, %s, stopped again %v", kind, stop, twice), func(t *testing.T) {
					t.Parallel()
					e := newEnv(t)
					sc := e.shared
					if kind == "personal" {
						sc = e.personal
					}
					e.plane.scopes = []*Scope{sc}
					e.plane.publish(sc, before)
					e.looks(2)
					was := everything(t, e.path(kind))
					e.plane.publish(sc, next)
					step, at, _ := strings.Cut(stop, " ")
					if !e.crashAt(step, at) || !e.journalLeft(sc) {
						t.Fatal("the Worker did not stop with a journal: the test does not run what it names")
					}
					e.remounted(sc)
					e.plane.publish(sc, before)
					e.restart()
					if twice {
						if !e.crashAt("undo", "a.md") || !e.journalLeft(sc) {
							t.Fatal("the recovery did not stop: the test does not run what it names")
						}
						// (In the numbering of the journal's head, or the second
						// number would not be one for every identity.)
						now, _, _ := strings.Cut(trueID(t, e.path(kind)), ":")
						raw, err := os.ReadFile(filepath.Join(e.stateDir, ledgerDir, sc.ID, logFile))
						if err != nil || strings.Contains(string(raw), `"`+now+":") {
							t.Fatalf("the log names identities by the device number of now (%v)", err)
						}
						e.remounted(sc)
						e.restart()
					}
					e.someLooks(4)
					if e.journalLeft(sc) {
						t.Fatalf("the recovery waits: %q", e.asked(sc).Waiting)
					}
					if got := e.unsure(sc); len(got) != 0 {
						t.Errorf("marked: %v", got)
					}
					for p, c := range before {
						e.holds(kind+"/"+p, c)
					}
					if _, err := os.Lstat(e.path(kind + "/f")); err == nil {
						t.Error("the directory made for the new file is left")
					}
					if diff := sameEverything(was, everything(t, e.path(kind))); diff != "" {
						t.Errorf("the directory is not as it was before the application: %s", diff)
					}
					if n := len(e.plane.published); n != 0 {
						t.Errorf("%d publications", n)
					}
				})
			}
		}
	}
}

// Every identity a record can hold is renumbered, and the record given is
// not changed: a field left out would make a remounted directory's object
// another one.
func TestR10ARenumberedRecordNamesEveryIdentityAnew(t *testing.T) {
	t.Parallel()
	o := func(n string) *object { return &object{Name: n, ID: "7:" + n, Sum: n, Born: n} }
	st := &step{}
	objects := 0
	v := reflect.ValueOf(st).Elem()
	for k := range v.NumField() {
		switch f := v.Field(k); f.Type() {
		case reflect.TypeFor[*object]():
			f.Set(reflect.ValueOf(o(strconv.Itoa(k))))
			objects++
		case reflect.TypeFor[[]object]():
			f.Set(reflect.ValueOf([]object{*o("1" + strconv.Itoa(k)), *o("2" + strconv.Itoa(k))}))
			objects += 2
		}
	}
	st.Ways, st.WaysBorn = []string{"7:91", "8:92"}, []string{"1.5", ""}
	r := record{Stage: "7:90", Path: "p", Step: st, Way: &dirEvent{Path: "d", ID: "7:93", Born: "1.5", State: dirMade}}
	text := func(r record) string {
		raw, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	was := text(r)
	as := func(id string) string {
		if rest, ok := strings.CutPrefix(id, "7:"); ok {
			return "9:" + rest
		}
		return id
	}
	if got, want := text(r.renumbered(as)), strings.ReplaceAll(was, `"7:`, `"9:`); got != want || strings.Count(want, `"9:`) != objects+3 {
		t.Errorf("renumbered:\n%s\nwant (%d objects)\n%s", got, objects, want)
	}
	if text(r) != was {
		t.Error("the record given was changed")
	}
}

// A journal without the times of making (the file system told none when it
// was written), in a directory whose file system tells them now:
// what it lacks is not known, and the journal is not acted on where only
// the identity would say that an object is the one. The shared directory
// waits whole; in the owner's own one, which its mark tells, the path at
// the top is not taken from the user and the one under a directory waits,
// both marked. In either nothing is published.
func TestR10AJournalWithoutTheTimesOfMakingIsNotActedOnByIdentityAlone(t *testing.T) {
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
			before := map[string]string{"a.md": "A\n", "d/b.md": "B\n"}
			e.plane.publish(sc, before)
			e.looks(2)
			e.plane.publish(sc, map[string]string{"a.md": "A2\n", "d/b.md": "B2\n"})
			if !e.crashAt("record", "") || !e.journalLeft(sc) {
				t.Fatal("the Worker did not stop with a journal: the test does not run what it names")
			}
			stored := regexp.MustCompile(`,"(rootBorn|born)":"[^"]*"|,"waysBorn":\[[^\]]*\]`)
			for _, name := range []string{journalFile, logFile} {
				p := filepath.Join(e.stateDir, ledgerDir, sc.ID, name)
				raw, err := os.ReadFile(p)
				if err != nil {
					t.Fatal(err)
				}
				var plain bytes.Buffer
				for line := range strings.Lines(string(raw)) {
					if name == logFile {
						plain.WriteString(line)
					} else {
						plain.WriteString(strings.TrimSpace(line))
					}
				}
				less := stored.ReplaceAll(bytes.ReplaceAll(plain.Bytes(), []byte(`": "`), []byte(`":"`)), nil)
				if len(less) == plain.Len() || bytes.Contains(less, []byte("orn\"")) {
					t.Skipf("%s has no time of making to take out, or it was not taken out: %s", name, less)
				}
				if err := os.WriteFile(p, less, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			e.restart()
			e.plane.publish(sc, before)
			e.someLooks(3)
			if !e.journalLeft(sc) || !strings.Contains(e.asked(sc).Waiting, "RECOVERY.md") {
				t.Errorf("journal left %v, waiting %q; want that the recovery waits", e.journalLeft(sc), e.asked(sc).Waiting)
			}
			e.holds(kind+"/a.md", "A2\n")
			e.holds(kind+"/d/b.md", "B2\n")
			want := "[a.md d/b.md]"
			if kind == "shared" {
				want = "[]"
			}
			if got := fmt.Sprint(e.unsure(sc)); got != want {
				t.Errorf("marked %s, want %s", got, want)
			}
			if n := len(e.plane.published); n != 0 {
				t.Errorf("%d publications", n)
			}
		})
	}
}

// A stop, and nothing says when a file was made (never told). What the
// stopped run left in the staging directory is kept, not deleted: that a
// file there has the identity and the content of one the journal names
// does not say that it is that file. Where the times are told, it is known
// and the Worker deletes what is its to delete.
func TestR10WhatAStopLeavesInTheStagingDirectoryIsKeptWhereNoTimeIsTold(t *testing.T) {
	t.Parallel()
	for _, told := range []bool{true, false} {
		t.Run(fmt.Sprintf("told %v", told), func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			if !told {
				e.without("personal")
			}
			e.plane.publish(e.personal, map[string]string{"a.md": "old\n"})
			e.looks(2)
			e.plane.publish(e.personal, map[string]string{"a.md": "new\n"})
			if !e.crashAt("record", "") || !e.journalLeft(e.personal) || len(holdsUnder(t, e.path("personal/"+tmpDir), "old\n")) != 1 {
				t.Fatal("the Worker did not stop with the old file in its staging directory: the test does not run what it names")
			}
			e.restart()
			e.someLooks(3)
			if e.journalLeft(e.personal) {
				t.Fatal("the recovery did not end: the test does not run what it names")
			}
			want := 1
			if told {
				want = 0
			}
			if got := e.keptOf("personal"); len(got) != want {
				t.Errorf("kept %+v, want %d", got, want)
			}
		})
	}
}

// A save came out of the path in the instant of the Worker's move, and
// the Worker stopped before it gave it back; while it is down the user
// removes what the Worker had put there and makes the file again, with the
// same content, and it gets the same identity. The save is not put over
// that file: it is another by its time of making, or nobody can tell, and
// then the path waits. Both are there.
func TestR10ASaveIsNotGivenBackOverAFileMadeAgain(t *testing.T) {
	t.Parallel()
	for _, told := range []bool{true, false} {
		t.Run(fmt.Sprintf("told %v", told), func(t *testing.T) {
			t.Parallel()
			e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n"}, map[string]string{"a.md": "B\n"})
			if !told {
				e.without("personal")
			}
			file, saved := e.path("personal/a.md"), false
			if !e.stopAt(func(step, p string) error {
				if step == "rename" && p == "a.md" && !saved {
					saved = true
					saveByRename(t, file, "one\n")
				}
				if step == justMoved && p == "a.md" {
					panic(crash{})
				}
				return nil
			}) || fileHolds(t, file) != "B\n" {
				t.Fatal("the Worker did not stop with the save taken out: the test does not run what it names")
			}
			was := trueID(t, file)
			if err := os.Remove(file); err != nil {
				t.Fatal(err)
			}
			time.Sleep(20 * time.Millisecond)
			if err := os.WriteFile(file, []byte("B\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			readAs(t, file, was)
			e.restart()
			e.someLooks(3)
			e.holds("personal/a.md", "B\n")
			if got, want := e.keptOf("personal"), []kept{{"a.md", "one\n"}}; fmt.Sprint(got) != fmt.Sprint(want) {
				t.Errorf("kept %+v, want %+v", got, want)
			}
			if !told {
				e.waits(e.personal, "a.md")
			}
		})
	}
}

// A volume that has another device number now, and the owner's directory on
// it has no mark: the journal waits as it does without the other number
// (TestR9AMarkRemovedInPlaceLeavesTheJournalUntilItIsWrittenBack).
func TestR10ARemountedDirectoryWithoutItsMarkWaits(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n"}, map[string]string{"a.md": "B\n"})
	if !e.crashAt("record", "") || !e.journalLeft(e.personal) {
		t.Fatal("the Worker did not stop with a journal: the test does not run what it names")
	}
	e.remounted(e.personal)
	if err := os.Remove(e.path("personal/" + markFile)); err != nil {
		t.Fatal(err)
	}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
	e.restart()
	e.someLooks(3)
	e.holds("personal/a.md", "B\n")
	if !e.journalLeft(e.personal) {
		t.Error("the journal was taken up in a directory without the mark it names")
	}
	if n := len(e.plane.published); n != 0 {
		t.Errorf("%d publications", n)
	}
}
