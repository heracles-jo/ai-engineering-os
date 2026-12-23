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

	"github.com/heracles-jo/ai-engineering-os/internal/configspec/spectest"
)

// N32: every failure of an application is held by exactly one of the two
// memories: a refusal of the revision by its verification by the ledger
// (l.Refused), anything else by the scope's memory of a failure to write
// (stalled). Either way a look before the time does not try again. With
// the product's retryAfter.
func TestEveryFailureOfAnApplicationIsHeldByOneMemory(t *testing.T) {
	t.Parallel()
	type kind struct {
		name string
		// refused: held by l.Refused; otherwise by stalled.
		refused bool
		// setup makes the head of the shared scope fail so; it returns
		// how many times the application was tried so far.
		setup func(t *testing.T, e *env) func() int
	}
	kinds := []kind{
		{name: "an error of the disk", setup: func(t *testing.T, e *env) func() int {
			n := 0
			e.syncer.fault = func(step, path string) error {
				if step == "readback" && path == "a.md" {
					n++
					return os.ErrPermission
				}
				return nil
			}
			return func() int { return n }
		}},
		{name: "an operation out of its own time", setup: func(t *testing.T, e *env) func() int {
			n := 0
			e.syncer.fault = func(step, path string) error {
				if step == "record" {
					n++
					return fmt.Errorf("git: %w", context.DeadlineExceeded)
				}
				return nil
			}
			return func() int { return n }
		}},
		{name: "apply.changed_meanwhile", setup: func(t *testing.T, e *env) func() int {
			n := 0
			e.syncer.fault = func(step, path string) error {
				if step == "commit" && path == "b.md" {
					// a.md is replaced by now; d/e.md comes after b.md.
					n++
					return os.WriteFile(e.path("shared/d/e.md"), []byte(fmt.Sprintf("changed just now %d\n", n)), 0o644)
				}
				return nil
			}
			return func() int { return n }
		}},
		{name: "apply.not_undone", setup: func(t *testing.T, e *env) func() int {
			// The record says a.md held something the first revision
			// does not have: undoing cannot put it back.
			dir := filepath.Join(e.stateDir, ledgerDir, e.shared.ID)
			l := e.ledger(e.shared)
			l.Files["a.md"] = sha256Hex([]byte("not of the first revision\n"))
			if err := l.save(dir); err != nil {
				t.Fatal(err)
			}
			e.write("shared/a.md", "not of the first revision\n")
			// The application, then the undoing of what it left (the
			// journal), each an attempt to write here.
			n := 0
			e.syncer.fault = func(step, path string) error {
				if step == "record" {
					n++
					return errors.New("the disk said no")
				}
				return nil
			}
			logs := &lockedBuffer{}
			e.syncer.log = slog.New(slog.NewJSONHandler(logs, nil))
			return func() int { return n + logs.count("an application did not end; undoing it") }
		}},
		{name: "a refusal by verification", refused: true, setup: func(t *testing.T, e *env) func() int {
			commit := e.plane.author.CommitEntries("", []spectest.Entry{{Path: "a.md", Content: "no manifest\n"}})
			e.plane.head(e.shared, commit, sha256Sum(""))
			fetched := len(e.plane.fetched)
			return func() int { return len(e.plane.fetched) - fetched }
		}},
	}
	for _, k := range kinds {
		t.Run(k.name, func(t *testing.T) {
			t.Parallel()
			e, _, _ := atFirst(t)
			c := e.clocked(2 * time.Second)
			e.syncer.retryAfter = DefaultInterval * 4 / 5
			tries := k.setup(t, e)
			began := c.at
			_ = e.once()
			if n := tries(); n != 1 {
				t.Fatalf("tried %d times", n)
			}
			l := e.ledger(e.shared)
			_, stalled := e.syncer.stalled[e.shared.ID]
			if refused := l.Refused != nil; refused != k.refused || stalled == k.refused {
				t.Fatalf("held by the ledger's refusal: %v, by the memory of a failure to write: %v", refused, stalled)
			}
			if got := e.last(e.shared); !got.Failed || got.FailedRevisionID != e.shared.Head.ID {
				t.Fatalf("the report: %+v", got)
			}
			// Looks for other reasons, a second apart, before the time.
			for range 6 {
				c.pass(time.Second)
				e.write("personal/elsewhere.md", "x\n")
				_ = e.once()
			}
			if n := tries(); n != 1 {
				t.Fatalf("tried %d times before the time", n)
			}
			if k.refused {
				return
			}
			c.at = began.Add(e.syncer.retryAfter)
			_ = e.once()
			if n := tries(); n != 2 {
				t.Fatalf("tried %d times at the time", n)
			}
			// Failing again is remembered again.
			c.pass(time.Second)
			_ = e.once()
			if n := tries(); n != 2 {
				t.Fatalf("tried %d times a second after the time", n)
			}
		})
	}
}

// N33: the first failure of a look is the report of its scope, for both
// kinds of scope: a newer head refused by its verification, beside files
// of the revision followed that cannot be written (placed in the owner's
// scope, written again in the shared one), stays the report in the look
// where both happen, in a look while the failure to write is remembered,
// and in the look after that memory ends.
func TestTheFirstFailureOfALookIsTheReport(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			sc := e.shared
			if kind == "personal" {
				sc = e.personal
			}
			e.plane.publish(sc, map[string]string{"x.md": "x0\n", "y.md": "y0\n"})
			e.looks(2)
			c := e.clocked(2 * time.Second)
			e.syncer.retryAfter = DefaultInterval * 4 / 5
			if kind == "personal" {
				// x.md was never put here (ledger.Unplaced).
				e.remove("personal/x.md")
				l := e.ledger(e.personal)
				l.Unplaced = map[string]bool{"x.md": true}
				if err := l.save(filepath.Join(e.stateDir, ledgerDir, e.personal.ID)); err != nil {
					t.Fatal(err)
				}
			} else {
				e.remove("shared/x.md")
			}
			commit := e.plane.author.CommitEntries("", []spectest.Entry{{Path: "x.md", Content: "no manifest\n"}})
			e.plane.head(sc, commit, sha256Sum(""))
			refused := sc.Head.ID
			writes := 0
			e.syncer.fault = func(step, path string) error {
				if path == "x.md" && (step == "stage" || step == "commit") {
					writes++
					return os.ErrPermission
				}
				return nil
			}
			want := func(when string) {
				t.Helper()
				if got := e.last(sc); !got.Failed || got.FailedRevisionID != refused || got.Reason != "manifest.missing" {
					t.Fatalf("%s: the report %+v", when, got)
				}
			}
			began := c.at
			e.mustOnce()
			if writes != 1 {
				t.Fatalf("%d writes in the look where both failed", writes)
			}
			want("the look where both failed")
			c.pass(time.Second)
			e.mustOnce()
			if writes != 1 {
				t.Fatalf("%d writes while the failure was remembered", writes)
			}
			want("a look while the failure to write is remembered")
			c.at = began.Add(e.syncer.retryAfter)
			e.mustOnce()
			if writes != 2 {
				t.Fatalf("%d writes once the memory ended", writes)
			}
			want("the look after the memory ended")
		})
	}
}

// Files of the revision followed that are written where none is (placed
// in the owner's scope, written again in the shared one): one that
// somebody puts there meanwhile is theirs, left as it is, and the others
// are written in the same look; that is no failure. Any other error,
// typed or not, is a failure to write: apply.failed, remembered.
func TestAFileWrittenMeanwhileWhereOneIsPutIsLeft(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		for _, how := range []string{"somebody put a file there", "another error with a rule"} {
			t.Run(kind+", "+how, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				sc := e.shared
				if kind == "personal" {
					sc = e.personal
				}
				e.plane.publish(sc, map[string]string{"a.md": "a0\n", "b.md": "b0\n", "x.md": "x0\n"})
				e.looks(2)
				e.syncer.retryAfter = DefaultInterval * 4 / 5
				e.remove(kind + "/a.md")
				e.remove(kind + "/b.md")
				if kind == "personal" {
					// Never put here (ledger.Unplaced): placed.
					l := e.ledger(e.personal)
					l.Unplaced = map[string]bool{"a.md": true, "b.md": true}
					if err := l.save(filepath.Join(e.stateDir, ledgerDir, e.personal.ID)); err != nil {
						t.Fatal(err)
					}
				}
				e.syncer.fault = func(step, path string) error {
					if step == "commit" && path == "a.md" {
						if how == "another error with a rule" {
							return refuse("path.reserved")
						}
						return os.WriteFile(e.path(kind+"/a.md"), []byte("theirs\n"), 0o644)
					}
					return nil
				}
				reports := len(e.plane.reports)
				_ = e.once()
				_, stalled := e.syncer.stalled[sc.ID]
				got := e.last(sc)
				if how == "another error with a rule" {
					if len(e.plane.reports) == reports || !got.Failed || got.Reason != "apply.failed" || !stalled {
						t.Fatalf("the report %+v, remembered %v", got, stalled)
					}
					return
				}
				if got.Failed || stalled {
					t.Fatalf("the report %+v, remembered %v", got, stalled)
				}
				for p, want := range map[string]string{"a.md": "theirs\n", "b.md": "b0\n"} {
					if raw, err := os.ReadFile(e.path(kind + "/" + p)); err != nil || string(raw) != want {
						t.Fatalf("%s: %q, %v", p, raw, err)
					}
				}
			})
		}
	}
}
