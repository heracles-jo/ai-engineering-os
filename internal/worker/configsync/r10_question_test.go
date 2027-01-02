//go:build darwin || linux

package configsync

import (
	"errors"
	"log/slog"
	"os"
	"strings"
	"sync"
	"testing"
)

// The question of a look to the file system of the directory it holds
// (question, tree.probe), as it is since the tenth review (Codex R9-H4):
// no look acts on a yes an earlier look was given, and a look that does
// nothing asks nothing.

// countsQuestions counts the questions put to the file system of dir, and makes
// each answer what answer returns (nil: as the file system does), until
// the test ends.
func countsQuestions(t *testing.T, dir string, answer func() error) *int {
	t.Helper()
	var mu sync.Mutex
	n := 0
	probeFaults.Store(dir, func() error {
		mu.Lock()
		defer mu.Unlock()
		n++
		if answer != nil {
			return answer()
		}
		return nil
	})
	t.Cleanup(func() { probeFaults.Delete(dir) })
	return &n
}

// An idle Worker changes nothing in the user's directories. The question
// makes and removes a directory of its own at the top, which moves the
// top's modification time and wakes whatever watches it. It is put at the
// first look of a run, and then before a look acts: six looks that find
// nothing to do put none, and the two directories have the times they
// had. A revision that arrives is asked for once, in the look that
// applies it.
func TestR10AnIdleWorkerAsksNothingAndLeavesTheDirectoryAsItWas(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
	e.plane.publish(e.shared, map[string]string{"s.md": "S\n"})
	asked := map[string]*int{}
	for _, name := range []string{"personal", "shared"} {
		if err := os.MkdirAll(e.path(name), 0o755); err != nil {
			t.Fatal(err)
		}
		asked[name] = countsQuestions(t, e.path(name), nil)
	}
	e.looks(3)
	e.holds("personal/a.md", "A\n")
	e.holds("shared/s.md", "S\n")
	times := map[string]string{}
	for _, name := range []string{"personal", "shared"} {
		if *asked[name] == 0 {
			t.Fatalf("the file system of %s was not asked at the first look of the run", name)
		}
		*asked[name] = 0
		info, err := os.Lstat(e.path(name))
		if err != nil {
			t.Fatal(err)
		}
		times[name] = stampOf(info).all
	}
	was := everything(t, e.syncDir)
	for i := range 6 {
		if err := e.once(); err != nil {
			t.Fatalf("look %d: %v", i, err)
		}
	}
	for _, name := range []string{"personal", "shared"} {
		if *asked[name] != 0 {
			t.Errorf("the file system of %s was asked %d times by six looks that had nothing to do", name, *asked[name])
		}
		info, err := os.Lstat(e.path(name))
		if err != nil {
			t.Fatal(err)
		}
		if got := stampOf(info).all; got != times[name] {
			t.Errorf("six idle looks changed the directory %s itself: %s, was %s", name, got, times[name])
		}
	}
	if diff := sameEverything(was, everything(t, e.syncDir)); diff != "" {
		t.Errorf("six idle looks changed what is in the directories: %s", diff)
	}
	// The instrument tells: a look that acts asks, once.
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "B\n"})
	e.plane.publish(e.shared, map[string]string{"s.md": "S2\n"})
	if err := e.once(); err != nil {
		t.Fatal(err)
	}
	e.holds("personal/b.md", "B\n")
	e.holds("shared/s.md", "S2\n")
	for _, name := range []string{"personal", "shared"} {
		if *asked[name] != 1 {
			t.Errorf("the look that applied a revision in %s asked its file system %d times; want once", name, *asked[name])
		}
	}
	// And so does a look that publishes.
	*asked["personal"] = 0
	e.write("personal/mine.md", "mine\n")
	e.someLooks(3)
	if len(e.plane.published) != 1 || *asked["personal"] == 0 {
		t.Errorf("%d publications, and the file system was asked %d times before", len(e.plane.published), *asked["personal"])
	}
}

// Codex round 10, R9-H4 (TestZZCached): the directory of a scope is
// another between two looks, and the file system of the new one answers
// no. Nothing is applied there and nothing is published from it, the
// Worker says the refusal once, and the status, which asks for itself,
// says the same. Three ways the directory is another:
//
//   - made anew at the path (another identity: asked at the look that
//     first holds it);
//   - made anew and read under the identity of the one before, as a file
//     system gives the inode number of a directory removed to the next
//     one: the Worker cannot tell that it is another, and asks before it
//     does anything (here: before it marks the directory as a new one);
//   - the same, with all that was in the one before copied into it, the
//     mark included: nothing tells the Worker, and it asks before it
//     applies the revision that arrived. (Before, the yes of the first
//     directory was remembered by the identity, and b.md was applied.)
func TestR10ADirectoryThatIsAnotherAndAnswersNoIsLeftAlone(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"another identity", "the same identity", "the same identity and content"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
			e.looks(3)
			e.holds("personal/a.md", "A\n")
			dir := e.path("personal")
			before := trueID(t, dir)
			old := everything(t, dir)
			if err := os.Rename(dir, dir+"-away"); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if how == "the same identity and content" {
				for p, c := range old {
					switch {
					case p == ".":
					case c == "/":
						if err := os.MkdirAll(e.path("personal/"+p), 0o755); err != nil {
							t.Fatal(err)
						}
					default:
						e.write("personal/"+p, c)
					}
				}
			}
			e.write("personal/mine.md", "mine\n")
			if how != "another identity" {
				readAs(t, dir, before)
			}
			asked, _ := noExchange(t, dir)
			sink := &logSink{}
			e.syncer.log = slog.New(sink)
			e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "B\n"})
			was := everything(t, dir)
			for i := range 4 {
				if err := e.once(); err != nil {
					t.Fatalf("look %d failed: %v (a refused scope is no failure of the look)", i, err)
				}
			}
			if diff := sameEverything(was, everything(t, dir)); diff != "" {
				t.Errorf("the Worker changed a directory whose file system answers no: %s", diff)
			}
			if n := len(e.plane.published); n != 0 {
				t.Errorf("%d publications from a directory whose file system answers no", n)
			}
			if *asked != 1 {
				t.Errorf("the file system was asked %d times in four looks; want once, and the no kept", *asked)
			}
			if got := sink.refusals(); len(got) != 1 {
				t.Errorf("the refusal was said %d times: %q", len(got), got)
			}
			if st := e.asked(e.personal); st.Unsupported == nil {
				t.Errorf("the status does not say what the Worker does: %+v", st)
			}
		})
	}
}

// A question that gets no answer at a later look stops only what the
// look was about to do. Looks that have nothing to do do not ask, and do
// not fail. The look that has a revision to apply asks, gets no answer,
// applies nothing and says so; the scope is not refused, and nothing is
// remembered against it: the next look asks again, and applies.
func TestR10AQuestionWithoutAnAnswerAtALaterLookStopsOnlyTheActing(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
	e.looks(3)
	answers := false
	asked := countsQuestions(t, e.path("personal"), func() error {
		if answers {
			return nil
		}
		return errors.New("no answer")
	})
	sink := &logSink{}
	e.syncer.log = slog.New(sink)
	for i := range 3 {
		if err := e.once(); err != nil {
			t.Fatalf("idle look %d failed: %v", i, err)
		}
	}
	if *asked != 0 {
		t.Fatalf("idle looks asked %d times", *asked)
	}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "B\n"})
	was := everything(t, e.path("personal"))
	err := e.once()
	if err == nil || !strings.Contains(err.Error(), "could not be asked") {
		t.Fatalf("the look that had a revision to apply and no answer: %v", err)
	}
	if diff := sameEverything(was, everything(t, e.path("personal"))); diff != "" {
		t.Errorf("the look acted without an answer: %s", diff)
	}
	if got := sink.refusals(); len(got) != 0 {
		t.Errorf("no answer was said as a refusal: %q", got)
	}
	// What a person is told (Codex round 10, R10-M2, the second case): the
	// log names the cause by a fixed word, and the status, which asks for
	// itself and gets no answer either, says that it could not ask.
	if got := sink.said("a scope was not followed this time", "cause"); len(got) != 1 || got[0] != CauseUnasked {
		t.Errorf("the log names the cause %q; want %q once", got, CauseUnasked)
	}
	if st := e.asked(e.personal); !st.Unasked {
		t.Errorf("the status does not say that the file system could not be asked: %+v", st)
	}
	if _, stalled := e.syncer.stalled[e.personal.ID]; stalled {
		t.Errorf("no answer is remembered as a failure to write")
	}
	e.write("personal/mine.md", "mine\n")
	if err := e.once(); err == nil {
		t.Errorf("a second look without an answer did not fail")
	}
	if n := len(e.plane.published); n != 0 {
		t.Errorf("%d publications without an answer", n)
	}
	answers = true
	e.someLooks(3)
	e.holds("personal/b.md", "B\n")
	if n := len(e.plane.published); n != 1 {
		t.Errorf("%d publications once the file system answered; want the user's file", n)
	}
}

// The question's own directory is no change for a glance: a glance taken
// while it stands at the top of a scope's directory, with its two files,
// and one taken after it is gone, are the glance taken before. The top's
// own modification time, which the question moves, is no part of a
// glance either. So a look that asked is not followed by a look for the
// asking.
func TestR10TheQuestionsOwnDirectoryIsNoChangeForAGlance(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
	e.plane.publish(e.shared, map[string]string{"s.md": "S\n"})
	e.looks(3)
	before := e.syncer.glance()
	for _, name := range []string{"personal", "shared"} {
		own := name + "/" + probePrefix + "1-2"
		e.write(own+"/a", "")
		e.write(own+"/b", "")
	}
	if during := e.syncer.glance(); !during.same(before) || len(during.ownChanges(before)) != 0 {
		t.Errorf("a glance takes the question's own directory for a change: %v", during.ownChanges(before))
	}
	for _, name := range []string{"personal", "shared"} {
		own := e.path(name + "/" + probePrefix + "1-2")
		for _, f := range []string{"a", "b", ""} {
			if err := os.Remove(own + "/" + f); err != nil {
				t.Fatal(err)
			}
		}
	}
	if after := e.syncer.glance(); !after.same(before) || len(after.ownChanges(before)) != 0 {
		t.Errorf("a glance takes the question's own directory, made and removed, for a change: %v", after.ownChanges(before))
	}
	// And the question as the Worker puts it.
	for _, name := range []string{"personal", "shared"} {
		root, err := os.OpenRoot(e.path(name))
		if err != nil {
			t.Fatal(err)
		}
		err = tree{root: root}.probe()
		root.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
	if after := e.syncer.glance(); !after.same(before) {
		t.Errorf("a glance after the question is another than the one before it")
	}
}
