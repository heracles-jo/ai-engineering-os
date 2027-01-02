//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Owner decision 44, 2 and 3: where no look with a written record knows what became of a file, its removal does not
// go to the other PCs alone; it waits, the status says so, and there is a way out that works. That is a protection
// and no more: where the file went is not found out (BL-296).

// cannotWrite has n looks that cannot write the record.
func (r *row23) cannotWrite(n int) {
	r.t.Helper()
	dir := r.recordsOf(r.personal)
	must23(r.t, os.Chmod(dir, 0o500))
	for range n {
		_ = r.once()
	}
	must23(r.t, os.Chmod(dir, 0o700))
}

// dated sets the date of the record, which is when the last survey began that was written down, as if that were so.
func (e *env) dated(at time.Time) {
	e.t.Helper()
	path := filepath.Join(e.recordsOf(e.personal), ledgerFile)
	must23(e.t, os.Chtimes(path, at, at))
	info, err := os.Lstat(path) // (as the file system keeps it)
	must23(e.t, err)
	workers.Store(filepath.Dir(path), info.ModTime())
}

// The ways out of a question, each at the end of a third of the rows.
var ends44 = []string{"--mine", "--theirs", "moved back"}

// waits44 demands that the removal of p waits for its user, where its file is at at with text; then that the way out ends it.
func (r *row23) waits44(p, at, text, end string) {
	r.t.Helper()
	here := func(p string) string { return filesBelow(r.t, r.path("personal"))[p] }
	was := r.filesOf(r.personal)[p]
	if !r.asks(p) || r.removes(p) || was == "" || here(at) != text || MovedTo(r.statusOf(r.personal).Unsynced[p]) == "" {
		r.t.Fatalf("%s is asked about %v, removed %v, and %q at the others; %s holds %q; %s", p, r.asks(p), r.removes(p), was, at, here(at), r.statusLines())
	}
	if got := r.filesOf(r.personal)[at]; got != "" {
		r.t.Errorf("%s waits, and the others have %q", at, got)
	}
	want, is, after := was, was, text // what the others have at p then, what is here, and what is at at
	switch end {
	case "--mine":
		r.cmd("mine", p)
		want, is = "", ""
	case "--theirs":
		r.cmd("theirs", p)
	case "moved back":
		must23(r.t, os.MkdirAll(filepath.Dir(r.path("personal/"+p)), 0o755))
		r.mv(at, p)
		want, is, after = text, text, ""
	}
	if r.looks(4); text != was && end == "moved back" && r.asks(p) { // it holds something else, and was asked about
		r.cmd("mine", p)
		r.looks(3)
	}
	if got := r.filesOf(r.personal)[p]; got != want || here(p) != is || here(at) != after || r.asks(p) || len(r.errs) > 0 {
		r.t.Errorf("%s: the others have %q at %s, not %q; here is %q there, not %q, and %q at %s, not %q; %q; %s", end, got, p, want, here(p), is, here(at), at, after, r.errs, r.statusLines())
	}
}

func TestDecision44ARemovalThatNoRecordTellsOfWaits(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	n := 0
	run := func(name string, row func(r *row23) (p, at, text string)) {
		end := ends44[n%len(ends44)]
		n++
		t.Run(name+"; "+end, func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			p, at, text := row(r)
			r.syncer.observe = nil
			r.someLooks(6)
			r.waits44(p, at, text, end)
		})
	}

	// Limit 28 (geo): the look that saw the move could not write its record, or none came by, and another Worker looks first.
	for _, dir := range []bool{false, true} {
		for _, saved := range []string{"as it was", "saved in place", "saved by a rename", "a copy too", "edited before and never sent"} {
			for _, then := range []string{"a look that cannot write, a start", "five looks that cannot write, a start", "a start, no look", "a look that cannot write, no start", "cannot write from its start on, the move, a look, a start"} {
				run(map[bool]string{false: "a file moved over what waits", true: "a directory moved to the place of one with what waits"}[dir]+", "+saved+"; "+then, func(r *row23) (string, string, string) {
					r.wr("h.md", "WAITS\n")
					r.wr("d/h.md", "WAITS\n")
					r.peer("p.md", "P\n", "e/h.md", "P\n", "e/k.md", "K\n")
					r.looks(3)
					p, at, text := "p.md", "h.md", "P\n"
					if dir {
						p, at = "e/h.md", "d/h.md"
					}
					never := strings.HasPrefix(then, "cannot write")
					if never {
						r.wr("new.md", "NEW\n") // so that there is something to write
						r.restart()
						r.cannotWrite(1)
					}
					if saved == "edited before and never sent" {
						text = "P and what nobody else has\n"
						if r.wr(p, text); never {
							r.cannotWrite(1)
						}
					}
					if dir {
						r.rm("d/h.md")
						r.rm("d")
						r.mv("e", "d")
					} else {
						r.mv(p, at)
					}
					switch saved {
					case "saved in place":
						text = "P 2\n"
						writeInPlace(r.t, r.path("personal/"+at), text)
					case "saved by a rename":
						text = "P 2\n"
						saveByRename(r.t, r.path("personal/"+at), text)
					case "a copy too":
						r.wr("x.md", text)
					}
					switch then {
					case "a start, no look":
					case "five looks that cannot write, a start":
						r.cannotWrite(5)
					default:
						r.cannotWrite(1)
					}
					if then != "a look that cannot write, no start" {
						r.restart()
					}
					return p, at, text
				})
			}
		}
	}
	for _, copied := range []bool{false, true} {
		with := map[bool]string{true: ", a copy too"}[copied]
		moves := func(r *row23, from, to string) {
			r.mv(from, to)
			if copied {
				r.wr("x.md", "P\n")
			}
		}
		// Limit 28 (deo): the look saw the name, and the file was gone when its turn came.
		run("a directory moved after the look that put it there had listed it"+with, func(r *row23) (string, string, string) {
			r.wr("h/f.md", "WAITS\n")
			r.peer("k.md", "K\n")
			r.looks(3)
			r.peer("k.md", "K\n", "a/f.md", "P\n")
			done := false
			r.syncer.observe = func(string, string) error {
				if !done && r.ledger(r.personal).Files["a/f.md"] != "" && !r.journalLeft(r.personal) {
					done = true
					r.rm("h/f.md")
					r.rm("h")
					moves(r, "a", "h")
				}
				return nil
			}
			must23(r.t, r.once())
			if !done {
				r.t.Fatal("the moment was not met")
			}
			return "a/f.md", "h/f.md", "P\n"
		})
		// Limit 28 (neo): nobody could list its directory since the start. (Until owner decision 44 it went alone with no copy too.)
		for _, looks := range []int{0, 3} {
			for _, first := range []bool{false, true} {
				run(fmt.Sprintf("moved out of a directory that nobody could list since the start, %d looks saw that shut after it, before the first look %v%s", looks, first, with), func(r *row23) (string, string, string) {
					r.wr("h.md", "WAITS\n")
					r.peer("a/p.md", "P\n")
					r.looks(3)
					r.sh("a", 0o000)
					if r.restart(); !first {
						r.looks(3)
					}
					r.sh("a", 0o755)
					moves(r, "a/p.md", "h.md")
					r.sh("a", 0o000)
					r.looks(looks)
					r.sh("a", 0o755)
					return "a/p.md", "h.md", "P\n"
				})
			}
		}
		// The record of before the last start says that nobody could see it, and was written since it was moved.
		run("moved out of such a directory, the record written since, and another start"+with, func(r *row23) (string, string, string) {
			r.wr("h.md", "WAITS\n")
			r.peer("a/p.md", "P\n", "a/q.md", "Q\n")
			r.looks(3)
			r.sh("a", 0o000)
			r.looks(2)
			r.sh("a", 0o755)
			moves(r, "a/p.md", "h.md")
			r.sh("a", 0o000)
			r.restart()
			r.looks(1)
			r.wr("new.md", "NEW\n")
			r.looks(2)
			r.restart()
			r.sh("a", 0o755)
			return "a/p.md", "h.md", "P\n"
		})
	}
	// Another file is at the old name when another Worker looks first, and is taken away before it went out (review of round
	// 25). The record of before a start says nothing of which file is where, so that one cannot be told from a saved p.md.
	others := map[string]func(r *row23, p string){
		"text":     func(r *row23, p string) { r.wr(p, "other\n") },
		"not text": func(r *row23, p string) { r.wr(p, "\x00bin\n") },
		"an older file moved there": func(r *row23, p string) {
			r.wr("older", "other\n")
			r.mv("older", p)
		},
	}
	for _, other := range slices.Sorted(maps.Keys(others)) {
		for _, then := range []string{"the Worker off", "a look that cannot write, a start", "three looks that cannot write, a start"} {
			for _, saved := range []string{"as it was", "edited before and never sent", "saved by a rename before and never sent"} {
				for _, starts := range []int{1, 2} {
					run(fmt.Sprintf("moved over what waits, %s, %s, and another file put at its old name, %s, and taken away after %d starts", saved, then, other, starts), func(r *row23) (string, string, string) {
						r.wr("h.md", "WAITS\n")
						r.peer("p.md", "P\n")
						r.looks(3)
						text := "P\n"
						switch saved {
						case "edited before and never sent":
							text = "P and what nobody else has\n"
							writeInPlace(r.t, r.path("personal/p.md"), text)
						case "saved by a rename before and never sent":
							text = "P and what nobody else has\n"
							saveByRename(r.t, r.path("personal/p.md"), text)
						}
						r.mv("p.md", "h.md")
						switch then {
						case "a look that cannot write, a start":
							r.cannotWrite(1)
						case "three looks that cannot write, a start":
							r.cannotWrite(3)
						}
						others[other](r, "p.md")
						for range starts {
							r.restart()
							r.looks(1)
						}
						r.rm("p.md")
						return "p.md", "h.md", text
					})
				}
			}
		}
		run("moved out of a directory that nobody could list, the record written since, and another file put at its old name, "+other+", and taken away after the next start", func(r *row23) (string, string, string) {
			r.wr("h.md", "WAITS\n")
			r.peer("a/p.md", "P\n")
			r.looks(3)
			r.sh("a", 0o000)
			r.looks(2)
			r.sh("a", 0o755)
			r.mv("a/p.md", "h.md")
			r.sh("a", 0o000)
			r.restart()
			r.looks(1)
			r.wr("new.md", "NEW\n")
			r.looks(2)
			r.restart()
			r.sh("a", 0o755)
			others[other](r, "a/p.md")
			r.looks(1)
			r.rm("a/p.md")
			return "a/p.md", "h.md", "P\n"
		})
	}
	run("moved with the Worker off, a copy too, and nothing says when that was made", func(r *row23) (string, string, string) {
		r.wr("h.md", "WAITS\n")
		r.peer("p.md", "P\n")
		r.looks(3)
		r.mv("p.md", "h.md")
		r.wr("x.md", "P\n")
		r.restart()
		r.untold("personal", r.path("personal/x.md"))
		return "p.md", "h.md", "P\n"
	})
	for _, fails := range []bool{false, true} {
		run(fmt.Sprintf("the clock is set back past the last writing of the record, it is moved, and a look comes by before the clock has passed that; a look that cannot write before %v", fails), func(r *row23) (string, string, string) {
			r.wr("h.md", "WAITS\n")
			r.peer("p.md", "P\n")
			r.looks(3)
			r.dated(time.Now().Add(time.Hour))
			r.mv("p.md", "h.md")
			if fails {
				r.cannotWrite(1)
			}
			r.restart()
			return "p.md", "h.md", "P\n"
		})
	}
	run("moved, and the record is dated from before the clock of this PC was set", func(r *row23) (string, string, string) {
		r.wr("h.md", "WAITS\n")
		r.peer("p.md", "P\n")
		r.looks(3)
		r.dated(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)) // fewer digits, and an earlier time
		r.mv("p.md", "h.md")
		r.cannotWrite(1)
		r.restart()
		return "p.md", "h.md", "P\n"
	})
}

// What that protection does not reach (limit 28 (geo) of ADR-037): the removal goes out alone, though the look that saw
// the move could not write its record. Owner decision 46, 3 and 4, accepts these for a time, in the isolated environment
// alone and until P2, and none is right: they say what happens. Of each:
// what the user has is here, whole, and moved back it is what the others get. One of them it reaches since round 27: a look
// had seen the move before the start, and no copy takes its word back (TestReport27ACopyMadeBeforeTheMove). That one waits.
func TestDecision46WhatNoChangeTimeTellsOf(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, c := range []struct {
		name string
		do   func(r *row23)
		copy string // the others get it at this name
		asks bool   // and the removal waits
	}{
		{"the clock is set back past the last writing of the record, it is moved, and nothing looks until the clock has passed that", func(r *row23) {
			soon := time.Now().Add(300 * time.Millisecond)
			r.dated(soon)
			r.mv("p.md", "h.md")
			if time.Sleep(time.Until(soon) + 20*time.Millisecond); !time.Now().After(soon) {
				r.t.Fatal("it is not past")
			}
		}, "", false},
		{"a copy that keeps the time of making is made too", func(r *row23) {
			if runtime.GOOS != "darwin" {
				r.t.Skip("no program here keeps it")
			}
			must23(r.t, exec.Command("cp", "-p", r.path("personal/p.md"), r.path("personal/x.md")).Run())
			r.mv("p.md", "h.md")
		}, "x.md", false},
		{"a copy of it, made before the record was written last, has not gone out yet", func(r *row23) { // (ADR-037, (ma))
			r.wr("x.md", "P\n")
			aStep()
			r.looks(1)
			r.mv("p.md", "h.md")
		}, "x.md", false},
		{"the same, and a look has written down that it was moved", func(r *row23) {
			r.wr("x.md", "P\n")
			r.mv("p.md", "h.md")
			aStep()
			r.looks(1)
			if why := r.statusOf(r.personal).Unsynced["p.md"]; MovedTo(why) != "h.md" {
				r.t.Fatalf("the look says %q of p.md", why)
			}
		}, "x.md", true},
	} {
		for _, fails := range []bool{false, true} { // whether anything has to fail for it
			t.Run(fmt.Sprintf("%s; a look that cannot write its record: %v", c.name, fails), func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)} // (its margin is zero: a test does not last longer than the real one)
				r.plane.scopes = []*Scope{r.personal}
				r.wr("h.md", "WAITS\n")
				r.peer("p.md", "P\n")
				r.looks(3)
				c.do(r)
				if fails {
					r.cannotWrite(1)
				}
				r.restart()
				r.someLooks(6)
				has := r.filesOf(r.personal)
				if r.removes("p.md") == c.asks || r.asks("p.md") != c.asks || has["h.md"] != "" || c.copy != "" && has[c.copy] != "P\n" {
					t.Fatalf("it is not as ADR-037 says: the others have %v; %s", has, r.statusLines())
				}
				if here := filesBelow(t, r.path("personal"))["h.md"]; here != "P\n" || !r.ledger(r.personal).Held["h.md"] {
					t.Errorf("h.md holds %q; %s", here, r.statusLines())
				}
				r.mv("h.md", "p.md")
				if r.someLooks(5); r.filesOf(r.personal)["p.md"] != "P\n" || r.asks("p.md") {
					t.Errorf("p.md does not come back: %v; %s", r.filesOf(r.personal), r.statusLines())
				}
			})
		}
	}
}

// Of a name that waits and where nothing was when that was said, the record alone tells that something came. So it is
// asked about also where the change times tell nothing (the clock was set back, as in the test above).
func TestDecision44WhatCameToANameWhereNothingWas(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	r.wr("h.md", "WAITS\n")
	r.peer("p.md", "P\n", "q.md", "Q\n")
	r.looks(3)
	r.mv("p.md", "h.md")
	r.looks(2)
	if l := r.ledger(r.personal); !l.emptyWhenMarked("p.md") {
		t.Fatalf("p.md is not asked about with nothing there: %s", r.statusLines())
	}
	soon := time.Now().Add(300 * time.Millisecond)
	r.dated(soon)
	r.wr("q.md", "Q and what nobody else has\n") // (by its content it would be known)
	r.mv("q.md", "p.md")
	if time.Sleep(time.Until(soon) + 20*time.Millisecond); !time.Now().After(soon) {
		t.Fatal("it is not past")
	}
	r.restart()
	r.someLooks(6)
	if has := r.filesOf(r.personal); !r.asks("q.md") || r.removes("q.md") || has["p.md"] != "P\n" || has["q.md"] != "Q\n" {
		t.Fatalf("the others have %v; %s", has, r.statusLines())
	}
	r.cmd("mine", "q.md")
	r.looks(4)
	if has := r.filesOf(r.personal); has["p.md"] != "P\n" || has["q.md"] != "" || fileHolds(t, r.path("personal/p.md")) != "Q and what nobody else has\n" {
		t.Errorf("after --mine the others have %v; %s", has, r.statusLines())
	}
}

// What was touched in the margin before the date of the record counts as newer than it. And when a look comes by later
// than that the record is written again, once, so that a file that is saved and waits costs no question later. Where
// nothing is touched, nothing is written.
func TestDecision44TheMargin(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	const margin = 300 * time.Millisecond
	begin := func(t *testing.T) (r *row23, date func() time.Time) {
		r = &row23{env: newEnv(t)}
		r.plane.scopes = []*Scope{r.personal}
		r.wr("h.md", "WAITS\n")
		r.peer("p.md", "P\n")
		r.looks(3)
		return r, func() time.Time {
			at, _, err := writtenAt(r.recordsOf(r.personal))
			must23(t, err)
			return at
		}
	}
	anew := func(r *row23) { r.syncer = r.newSyncer(); r.syncer.margin = margin }
	t.Run("New has the real one, longer than a look takes", func(t *testing.T) {
		t.Parallel()
		r, _ := begin(t)
		s, err := New(Options{StateDir: r.stateDir, SyncDir: r.syncDir, TenantID: r.plane.tenant, Source: r.plane})
		if err != nil || s.margin != lookMargin || lookMargin < 5*DefaultInterval {
			t.Errorf("the margin is %v; %v", s.margin, err)
		}
	})
	t.Run("moved in the look that wrote the record", func(t *testing.T) {
		t.Parallel()
		r, date := begin(t)
		r.mv("p.md", "h.md")
		r.dated(time.Now()) // as that look would, a moment later
		r.cannotWrite(1)
		if anew(r); time.Since(date()) > 20*margin {
			t.Skip("this machine stood still")
		}
		r.someLooks(6)
		r.waits44("p.md", "h.md", "P\n", "--theirs")
	})
	t.Run("the record is written again once, and then not", func(t *testing.T) {
		t.Parallel()
		r, date := begin(t)
		anew(r)
		r.dated(date().Add(-48 * time.Hour)) // nothing has happened for two days
		time.Sleep(2 * margin)               // (the date is a moment before the look began, as long as it took to write the record)
		at, was := date(), r.ledger(r.personal)
		r.looks(1)
		if date().Equal(at) {
			t.Error("h.md is newer than the record, and that was not written again")
		}
		is := r.ledger(r.personal)
		if a, b := fmt.Sprintf("%+v", was), fmt.Sprintf("%+v", is); a != b {
			t.Errorf("the record says something else: %s, not %s", b, a)
		}
		at = date()
		if r.looks(5); !date().Equal(at) {
			t.Error("the record was written again, and nothing had happened")
		}
		for i := range 3 {
			at = date()
			writeInPlace(t, r.path("personal/h.md"), fmt.Sprintf("WAITS %d\n", i))
			time.Sleep(2 * margin)
			writes := 0
			for range 5 {
				if r.looks(1); !date().Equal(at) {
					writes, at = writes+1, date()
				}
			}
			if writes != 1 {
				t.Errorf("a save of what waits had the record written %d times", writes)
			}
		}
	})
	t.Run("it is not written again before what waits has been left alone for the margin", func(t *testing.T) {
		t.Parallel()
		r, date := begin(t)
		r.syncer.margin = time.Hour
		writeInPlace(t, r.path("personal/h.md"), "WAITS 2\n")
		at := date()
		if r.looks(5); !date().Equal(at) {
			t.Error("the record was written for its date alone, and h.md was saved a moment ago")
		}
	})
	t.Run("nor in a look that itself takes longer than the margin", func(t *testing.T) {
		t.Parallel()
		r, date := begin(t)
		anew(r)
		r.looks(1)
		writeInPlace(t, r.path("personal/h.md"), "WAITS 2\n")
		at, slow := date(), true
		r.syncer.observe = func(_, p string) error {
			if slow && p == "h.md" { // it surveys
				slow = false
				time.Sleep(2 * margin)
			}
			return nil
		}
		if r.looks(1); slow || !date().Equal(at) {
			t.Errorf("it was slow: %v; the record was written for its date, which is when the look began, and h.md was saved just before", !slow)
		}
		if r.looks(1); date().Equal(at) {
			t.Error("the look after it does not write it")
		}
	})
	t.Run("it is not written again where the file system refuses the scope", func(t *testing.T) {
		t.Parallel()
		r, date := begin(t)
		countsQuestions(t, r.path("personal"), func() error { return errNoSwap })
		writeInPlace(t, r.path("personal/h.md"), "WAITS 2\n")
		time.Sleep(20 * time.Millisecond) // the clock of the files goes by steps
		at := date()
		if r.someLooks(3); !date().Equal(at) {
			t.Error("the record of a scope that is refused was written")
		}
	})
	t.Run("it is not written again for a file that does not wait", func(t *testing.T) {
		t.Parallel()
		r, date := begin(t)
		time.Sleep(margin)
		r.looks(1) // what h.md needs is done
		anew(r)
		time.Sleep(margin)
		at := date()
		if r.looks(1); date().Equal(at) {
			t.Error("the first look since the start did not write the record")
		}
		at = date()
		now := time.Now()
		must23(t, os.Chtimes(r.path("personal/p.md"), now, now))
		time.Sleep(margin)
		if r.looks(5); !date().Equal(at) {
			t.Error("the record was written for its date alone, and only p.md was touched")
		}
	})
	t.Run("it cannot be written again: the old date stays, and it asks", func(t *testing.T) {
		t.Parallel()
		r, date := begin(t)
		at := date()
		writeInPlace(t, r.path("personal/h.md"), "WAITS 2\n")
		r.mv("p.md", "h.md")
		if r.cannotWrite(3); !date().Equal(at) {
			t.Fatal("the record was written")
		}
		r.restart()
		r.someLooks(6)
		r.waits44("p.md", "h.md", "P\n", "--mine")
	})
	t.Run("the same, where there is nothing else to write: the look ends as it did", func(t *testing.T) {
		t.Parallel()
		r, date := begin(t)
		at := date()
		time.Sleep(20 * time.Millisecond) // the clock of the files goes by steps
		writeInPlace(t, r.path("personal/h.md"), "WAITS 2\n")
		time.Sleep(20 * time.Millisecond)
		dir := r.recordsOf(r.personal)
		must23(t, os.Chmod(dir, 0o500))
		err := r.once()
		must23(t, os.Chmod(dir, 0o700))
		if err != nil || !date().Equal(at) {
			t.Errorf("the look says %v, and the record is of %v, not %v", err, date(), at)
		}
		if r.looks(1); date().Equal(at) {
			t.Error("the next look does not write it")
		}
	})
}

// A file that was made before the record, by a step of the clock of the files or by more, is not asked about when it is
// renamed while the Worker is off. One that was made since is a copy, and so may be one of the same step: no look gives its
// record such a date (TestReport26EveryFileThatIsPutHereIsOfBeforeTheDate).
//
// Until round 26 "in it" went unasked on Linux too, and "a while before" was told by a date of an hour from now, which is
// unknown since (R26-M1).
func TestDecision44WhatIsMadeInTheMomentOfTheRecord(t *testing.T) {
	t.Parallel()
	const while = 200 * time.Millisecond
	for name, by := range map[string]time.Duration{"in it": 0, "a step before": clockStep, "a while before": while, "since": -time.Millisecond} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			r.wr("h.md", "WAITS\n")
			r.peer("p.md", "P\n")
			r.looks(3)
			root, err := os.OpenRoot(r.path("personal"))
			must23(t, err)
			defer root.Close()
			o, err := r.syncer.tree(r.personal.ID, root).entry("p.md")
			must23(t, err)
			if o.Born == "" {
				t.Skip("this file system does not say when a file was made")
			}
			sec, nsec, _ := strings.Cut(o.Born, ".")
			s, err := strconv.ParseInt(sec, 10, 64)
			must23(t, err)
			ns, err := strconv.ParseInt(nsec, 10, 64)
			must23(t, err)
			time.Sleep(time.Until(time.Unix(s, ns).Add(while))) // (no date is of later than now)
			r.dated(time.Unix(s, ns).Add(by))
			r.mv("p.md", "n.md")
			writeInPlace(t, r.path("personal/h.md"), "WAITS 2\n")
			r.restart()
			r.looks(5)
			if asks := r.asks("p.md"); asks != (by < clockStep) || r.filesOf(r.personal)["n.md"] != "P\n" {
				t.Errorf("asked about %v; the others have %v; %s", asks, r.filesOf(r.personal), r.statusLines())
			}
		})
	}
}

// The directory of a file that waits is touched by everything that is made and removed beside it. It tells of a move of
// the directory itself, and so only of a file that would be where the waiting one is after such a move.
func TestDecision44ADirectoryIsTouchedByWhatIsBesideTheFile(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		do   func(r *row23)
		asks string
	}{
		"a file beside it is removed":                            {func(r *row23) { r.rm("d/n.md") }, ""},
		"a file is made beside it, and one elsewhere is removed": {func(r *row23) { r.wr("d/new.md", "NEW\n"); r.rm("p.md") }, ""},
		"the same, and what is gone has its name":                {func(r *row23) { r.wr("d/new.md", "NEW\n"); r.rm("x/h.md") }, "x/h.md"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			r.wr("d/h.md", "WAITS\n")
			r.peer("d/n.md", "N\n", "p.md", "P\n", "x/h.md", "X\n")
			r.looks(3)
			time.Sleep(20 * time.Millisecond) // the clock of the files goes by steps
			c.do(r)
			r.restart()
			r.looks(5)
			for _, p := range []string{"d/n.md", "p.md", "x/h.md"} {
				if r.asks(p) != (p == c.asks) {
					t.Errorf("%s is asked about: %v; %s", p, r.asks(p), r.statusLines())
				}
			}
			if c.asks != "" {
				r.cmd("mine", c.asks)
				if r.looks(3); r.filesOf(r.personal)[c.asks] != "" || r.asks(c.asks) {
					t.Errorf("one command does not end it: %s", r.statusLines())
				}
			}
		})
	}
}

// What the look saw to wait is gone when it asks when that was touched: it may be the file, as one that was touched since.
func TestDecision44WhatIsGoneWhenItIsAskedMayBeTheFile(t *testing.T) {
	t.Parallel()
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	r.wr("h.md", "WAITS\n")
	r.peer("p.md", "P\n", "z.md", "Z\n")
	r.looks(3)
	r.mv("p.md", "h.md")
	r.restart()
	gone := false
	r.syncer.observe = func(_, p string) error {
		if p == "z.md" && !gone { // the last that the look reads
			gone = true
			r.rm("h.md")
		}
		return nil
	}
	r.looks(1)
	if r.syncer.observe = nil; !gone {
		t.Fatal("the moment was not met")
	}
	if r.looks(4); !r.asks("p.md") || r.filesOf(r.personal)["p.md"] != "P\n" {
		t.Errorf("p.md is not asked about, or gone there; %s", r.statusLines())
	}
	r.cmd("theirs", "p.md")
	if r.looks(3); filesBelow(t, r.path("personal"))["p.md"] != "P\n" || r.asks("p.md") {
		t.Errorf("--theirs does not bring it back; %s", r.statusLines())
	}
}

// What it costs in ordinary work (limit 29 of ADR-037): beside a file that waits and was touched while the Worker was off,
// each file that is removed, moved over another, or renamed and saved is asked about when it starts. Not a file that is
// renamed, moved, saved, made or copied, and not a directory that is renamed. A touch that a look came by after costs
// nothing, unless the Worker stopped within the margin after it. A command is no look, however long after the touch it
// writes the record: with one more in between it asks as it does without. 'config resolve --mine' ends each, for good.
// (Beside what waits untouched: TestDecision42OrdinaryWorkAsksNothing.)
func TestDecision44TheQuestionsOfOrdinaryWork(t *testing.T) {
	t.Parallel()
	each := func(do func(p string)) {
		for i := range 6 {
			do(fmt.Sprintf("d/%d.md", i))
		}
	}
	anew := func(r *row23, p, text string) { saveByRename(r.t, r.path("personal/"+p), text) }
	works := []struct {
		name string
		asks int
		do   func(r *row23)
	}{
		{"saved in place", 0, func(r *row23) { r.wr("n.md", "N 2\n") }},
		{"saved by a rename", 0, func(r *row23) { anew(r, "n.md", "N 2\n") }},
		{"a new file", 0, func(r *row23) { r.wr("new.md", "NEW\n") }},
		{"copied", 0, func(r *row23) { r.wr("copy.md", "N\n") }},
		{"renamed", 0, func(r *row23) { r.mv("n.md", "o.md") }},
		{"moved into another directory", 0, func(r *row23) { r.mv("n.md", "d/n.md") }},
		{"a directory renamed", 0, func(r *row23) { r.mv("d", "e") }},
		{"all of a directory saved by a rename", 0, func(r *row23) { each(func(p string) { anew(r, p, "2\n") }) }},
		{"renamed and saved", 1, func(r *row23) { r.mv("n.md", "o.md"); anew(r, "o.md", "N 2\n") }},
		{"moved over another", 1, func(r *row23) { r.mv("n.md", "d/0.md") }},
		{"removed", 1, func(r *row23) { r.rm("n.md") }},
		{"rm -r of six", 6, func(r *row23) { each(r.rm) }},
	}
	touches := map[string]func(r *row23, p string){
		"its mode is set": func(r *row23, p string) { must23(r.t, os.Chmod(r.path("personal/"+p), 0o644)) },
		"a link to it is made": func(r *row23, p string) {
			must23(r.t, os.Link(r.path("personal/"+p), r.path("link of "+flat(p))))
		},
		"saved in place":    func(r *row23, p string) { writeInPlace(r.t, r.path("personal/"+p), "WAITS 2\n") },
		"saved by a rename": func(r *row23, p string) { anew(r, p, "WAITS 2\n") },
	}
	for touch, does := range touches {
		const look, late, command = ", and a look came by", ", and a look came by just before the stop", ", and long after it a command"
		for _, then := range []string{"", look, late, command, look + command, late + command} {
			if strings.HasSuffix(then, command) && !strings.HasPrefix(touch, "saved") {
				continue // the first three are enough of the other touches
			}
			for _, work := range works {
				t.Run("what waits: "+touch+then+"; "+work.name, func(t *testing.T) {
					t.Parallel()
					r := &row23{env: newEnv(t)}
					r.plane.scopes = []*Scope{r.personal}
					r.wr("h.md", "WAITS\n")
					r.wr("w/h.md", "WAITS\n")
					if strings.HasSuffix(then, command) {
						r.wr("let.md", "LET GO\n")
					}
					files := []string{"n.md", "N\n"}
					each(func(p string) { files = append(files, p, p+"\n") })
					r.peer(files...)
					r.looks(3)
					pause := func() { time.Sleep(20 * time.Millisecond) } // the clock of the files goes by steps
					pause()
					does(r, "h.md")
					does(r, "w/h.md")
					pause()
					want := work.asks
					if strings.Contains(then, look) {
						r.looks(1)
						pause()
						want = 0
					}
					if strings.HasSuffix(then, command) {
						r.cmd("add", "let.md")
						pause()
					}
					work.do(r)
					if r.restart(); strings.Contains(then, late) {
						r.syncer.margin = lookMargin
						want = work.asks
					}
					r.looks(5)
					l := r.ledger(r.personal)
					if len(l.Uncertain) != want {
						t.Errorf("%d are asked about, not %d; %s", len(l.Uncertain), want, r.statusLines())
					}
					var names []string
					for p := range l.Uncertain {
						names = append(names, p)
					}
					slices.Sort(names)
					for _, p := range names { // one command ends each
						if there := r.filesOf(r.personal); there[p] == "" {
							t.Errorf("%s is asked about, and it is gone there: %v", p, there)
						}
						r.cmd("mine", p)
					}
					r.looks(3)
					r.restart()
					r.looks(3)
					if l := r.ledger(r.personal); len(l.Uncertain) > 0 {
						t.Errorf("after the command it asks again: %v", l.Uncertain)
					}
					here := filesBelow(t, r.path("personal"))
					for p, text := range r.filesOf(r.personal) {
						if here[p] != text {
							t.Errorf("the others have %q at %s, and here is %q", text, p, here[p])
						}
					}
					for p, text := range here {
						if !own29(p) && !strings.HasPrefix(text, "WAITS") && r.filesOf(r.personal)[p] != text {
							t.Errorf("%s holds %q, and the others have %q", p, text, r.filesOf(r.personal)[p])
						}
					}
					if len(r.errs) > 0 || r.sentWith("WAITS") != nil {
						t.Errorf("%q; what waits is out: %v", r.errs, r.sentWith("WAITS"))
					}
				})
			}
		}
	}
}

// A file of the revision holds something else when another Worker looks first, beside a file that waits. It goes out as it
// would with nothing beside it, in the same look, and nothing is asked; until it is out the status says where the file of
// before may be (round 25). Removed after that it goes as any removal. Only what is taken away before it went out is asked
// about, each file once, where what waits was touched since the record, or where the record says of its name that nobody
// could see it: whether it is the save of its user or something else that was put there nobody can tell.
func TestDecision44WhatIsSavedWhileTheWorkerIsOffGoesOut(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	anew := func(r *row23, p, text string) { saveByRename(r.t, r.path("personal/"+p), text) }
	each := []string{"d/0.md", "d/1.md", "d/2.md"}
	const kept, out, soon, offline = "kept", "removed once it is out", "removed after one look", "removed after five looks that could not send it"
	for _, work := range []struct {
		name  string
		put   []string // what holds something else then
		gone  int      // what is gone from its name as well, by the same work
		never bool     // it cannot go out
		do    func(r *row23)
	}{
		{"saved in place", []string{"n.md"}, 0, false, func(r *row23) { r.wr("n.md", "N 2\n") }},
		{"saved by a rename", []string{"n.md"}, 0, false, func(r *row23) { anew(r, "n.md", "N 2\n") }},
		{"all of a directory saved by a rename", each, 0, false, func(r *row23) {
			for _, p := range each {
				anew(r, p, "2\n")
			}
		}},
		{"another file moved over it", []string{"d/0.md"}, 1, false, func(r *row23) { r.mv("n.md", "d/0.md") }},
		{"saved by a rename, and it is no text", []string{"n.md"}, 0, true, func(r *row23) { anew(r, "n.md", "\x00bin\n") }},
	} {
		for _, beside := range []string{"untouched", "saved since the record", "untouched, and nobody could read the file when the record was written"} {
			for _, then := range []string{kept, out, soon, offline} {
				t.Run(work.name+"; what waits: "+beside+"; "+then, func(t *testing.T) {
					t.Parallel()
					r := &row23{env: newEnv(t)}
					r.plane.scopes = []*Scope{r.personal}
					r.wr("h.md", "WAITS\n")
					files := []string{"n.md", "N\n"}
					for _, p := range each {
						files = append(files, p, p+"\n")
					}
					r.peer(files...)
					r.looks(3)
					aStep()
					unread, touched := strings.Contains(beside, "nobody"), beside == "saved since the record"
					if unread {
						for _, p := range work.put {
							r.sh(p, 0)
						}
						r.looks(2)
						for _, p := range work.put {
							r.sh(p, 0o644)
						}
					}
					if touched {
						anew(r, "h.md", "WAITS 2\n")
					}
					work.do(r)
					is := filesBelow(t, r.path("personal"))
					r.restart()
					if then == offline {
						r.plane.publishErr = errors.New("nobody is there")
					}
					for n := range map[string]int{kept: 6, out: 6, soon: 1, offline: 5}[then] {
						_ = r.once()
						has := r.filesOf(r.personal)
						for _, p := range work.put {
							if sent, says := has[p] == is[p], MovedTo(r.statusOf(r.personal).Unsynced[p]) != ""; sent != (n > 0 && !work.never && then != offline) || says != (!sent && (touched || unread)) {
								t.Errorf("after look %d %s is out: %v, and the status says that the file of before may be elsewhere: %v; %s", n+1, p, sent, says, r.statusLines())
							}
							// (Until round 26 this asked for the other word alone, and so for a status that does not name the rule: M26-1.)
							if rule := RuleOf(r.statusOf(r.personal).Unsynced[p]); (rule == "content.not_text") != work.never || rule != "" && !work.never {
								t.Errorf("after look %d the status names the rule %q of %s, which one keeps back: %v; %s", n+1, rule, p, work.never, r.statusLines())
							}
						}
					}
					asks := 0
					if touched {
						asks = work.gone
					}
					if then != kept {
						for _, p := range work.put {
							r.rm(p)
						}
						if (then != out || work.never) && (touched || unread) {
							asks += len(work.put)
						}
					}
					r.plane.publishErr = nil
					r.someLooks(6)
					l := r.ledger(r.personal)
					if len(l.Uncertain) != asks || len(l.Conflicts) > 0 || len(r.errs) > 0 || r.sentWith("WAITS") != nil {
						t.Errorf("%d are asked about, not %d; %q; what waits is out: %v; %s", len(l.Uncertain), asks, r.errs, r.sentWith("WAITS"), r.statusLines())
					}
				})
			}
		}
	}
}

// Six questions are ended by six commands, whether the Worker runs then or not. Where it does not, each is asked once more
// if what waits was touched within the margin before the look that asked, and not if that look came by later.
func TestDecision44AnsweredWhileTheWorkerIsOff(t *testing.T) {
	t.Parallel()
	six := []string{"n.md", "m.md", "d/n.md", "d/m.md", "e/h.md", "e/n.md"}
	for _, c := range []struct {
		name  string
		first time.Duration // the margin when it starts first, and is stopped again
		off   bool
		again int
	}{
		{"it runs", lookMargin, false, 0},
		{"it is off, and what waits was touched long before the look that asked", 0, true, 0},
		{"it is off, and what waits was touched just before the look that asked", lookMargin, true, 6},
	} {
		for _, end := range []string{"mine", "theirs"} {
			t.Run(c.name+"; --"+end, func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				r.wr("h.md", "WAITS\n")
				var files []string
				for _, p := range six {
					files = append(files, p, p+"\n")
				}
				r.peer(files...)
				r.looks(3)
				time.Sleep(20 * time.Millisecond) // the clock of the files goes by steps
				r.wr("h.md", "WAITS 2\n")
				for _, p := range six {
					r.rm(p)
				}
				answers := func(want int) {
					t.Helper()
					n := 0
					for _, p := range six {
						if r.asks(p) != (r.statusOf(r.personal).Unsynced[p] == whyMoved+"h.md") {
							t.Errorf("%s: %s", p, r.statusLines())
						}
						if r.asks(p) {
							n++
							r.cmd(end, p)
						}
					}
					if n != want {
						t.Errorf("%d are asked about, not %d; %s", n, want, r.statusLines())
					}
				}
				r.restart()
				r.syncer.margin = c.first
				r.looks(2)
				answers(6)
				if c.off {
					r.restart()
					r.syncer.margin = c.first
					r.looks(2)
					if end == "mine" { // --theirs brought them back
						answers(c.again)
					} else {
						answers(0)
					}
				}
				r.looks(3)
				r.restart()
				r.looks(3)
				answers(0)
				for _, p := range six {
					want := map[string]string{"theirs": p + "\n"}[end]
					if there, here := r.filesOf(r.personal)[p], filesBelow(t, r.path("personal"))[p]; there != want || here != want {
						t.Errorf("%s: the others have %q, and here is %q, not %q; %s", p, there, here, want, r.statusLines())
					}
				}
				if len(r.errs) > 0 || r.sentWith("WAITS") != nil {
					t.Errorf("%q; what waits is out: %v", r.errs, r.sentWith("WAITS"))
				}
			})
		}
	}
}
