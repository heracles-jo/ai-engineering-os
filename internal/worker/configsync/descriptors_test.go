//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

// openDescriptors is how many descriptors this process holds open.
func openDescriptors(t *testing.T) int {
	t.Helper()
	d, err := os.Open("/dev/fd")
	if err != nil {
		t.Skipf("the descriptors of the process cannot be listed here: %v", err)
	}
	defer d.Close()
	names, err := d.Readdirnames(-1)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, name := range names {
		if fd, err := strconv.Atoi(name); err == nil && fd != int(d.Fd()) {
			n++
		}
	}
	return n
}

// A Worker runs for as long as the PC is on, and looks every few seconds:
// a descriptor a look leaves open is one more with every look, until the
// process can open no file. These two tests count the descriptors of the
// process around what a look does, and the count is the same after as
// before.
//
// Neither is parallel: what the other tests of the package hold open is
// not counted (the parallel ones run after every test that is not).

// The engine: an application that ends, one that meets an error at each
// of its boundaries, and each start after that takes the journal up.
func TestNoApplicationLeavesADescriptorOpen(t *testing.T) {
	cells := 0
	// What the tests before this one left to the run time is closed
	// before anything is counted.
	collected(t)
	for i, b := range protoBatches {
		for _, fails := range []bool{false, true} {
			if fails && i >= 3 {
				// The record that fails is one more way to the same
				// undoing: three batches of it.
				continue
			}
			whole := newProtoCell(t, b, fails, false)
			base := openDescriptors(t)
			whole.run(protoFault{at: -1})
			whole.quiet("not interrupted")
			if now := openDescriptors(t); now != base {
				t.Fatalf("%s (the record fails: %v), not interrupted: %d descriptors are open, %d were before", b.name, fails, now, base)
			}
			for at, e := range whole.runs[0] {
				c := newProtoCell(t, b, fails, false)
				where := fmt.Sprintf("%s (the record fails: %v), an error at boundary %d (%s)", b.name, fails, at, e)
				base := openDescriptors(t)
				if hit, _ := c.run(protoFault{at, protoError}); !hit {
					t.Fatalf("%s: the boundary was not reached", where)
				}
				if now := openDescriptors(t); now != base {
					t.Fatalf("%s: %d descriptors are open after the run, %d were before", where, now, base)
				}
				c.quiet(where)
				if now := openDescriptors(t); now != base {
					t.Fatalf("%s: %d descriptors are open after the starts that followed, %d were before", where, now, base)
				}
				cells++
			}
		}
	}
	if cells < 100 {
		t.Fatalf("%d cells: the test does not run what it names", cells)
	}
	t.Logf("%d applications met an error, at each boundary of %d batches: none left a descriptor open, nor did the starts after", cells, len(protoBatches))
}

// The Worker: a look that applies a revision, one that changes nothing,
// one in a scope that is refused, the first look of a Worker started
// anew, a look that fails at a step of the application (undone in that
// look, or not: the journal stays), and the look that takes the journal
// up.
func TestNoLookLeavesADescriptorOpen(t *testing.T) {
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	revisions := []map[string]string{
		{"a.md": "A1\n", "b.md": "b\n", "d/x.md": "x\n", "d/e/y.md": "y\n"},
		{"a.md": "A2\n", "c.md": "c\n", "f/g/z.md": "z\n"},
	}
	next := 0
	publish := func() *Revision {
		next++
		return e.plane.publish(e.personal, revisions[next%len(revisions)])
	}
	// What the process opens once and keeps (the run time's own) is open
	// before the count: two applications and looks that change nothing.
	publish()
	e.looks(2)
	head := publish()
	e.looks(2)
	base := collected(t)
	same := func(when string) {
		t.Helper()
		if now := openDescriptors(t); now != base {
			t.Fatalf("%s: %d descriptors are open, %d were before", when, now, base)
		}
	}

	head = publish()
	e.mustOnce()
	same("after a look that applied a revision")
	e.mustOnce()
	same("after a look that changed nothing")
	e.restart()
	e.mustOnce()
	same("after the first look of a Worker started anew")
	_, back := noExchange(t, e.path("personal"))
	e.restart()
	e.mustOnce()
	same("after a look at a scope that is refused")
	back()
	e.restart()
	e.mustOnce()
	same("after the first look at a scope that is refused no more")

	// A failure at the n-th step of a look that applies a revision: once
	// (what was done is undone in that look), and from that step on (the
	// undoing fails as well, and the journal stays for the next look).
	// Every eighth step of each, the two not at the same steps: the
	// engine's boundaries are each met above, and a look is slow.
	applied := func() bool { return e.onDisk(e.personal).RevisionID == head.ID }
	const stride = 8
	steps, undone, left := 0, 0, 0
	for _, lasting := range []bool{false, true} {
		first := 0
		if lasting {
			first = stride / 2
		}
		for n := first; ; n += stride {
			if applied() {
				head = publish()
			}
			seen, hit := 0, false
			e.syncer.fault = func(step, p string) error {
				seen++
				if seen-1 == n || (lasting && seen-1 > n) {
					hit = true
					return errors.New("a fault of the disk")
				}
				return nil
			}
			e.once()
			e.syncer.fault = nil
			where := fmt.Sprintf("step %d (from there on: %v)", n, lasting)
			if !hit {
				// The look has fewer steps than n: each was tried.
				same("after a look with no fault left to meet")
				steps = n
				break
			}
			same("after a look that failed at " + where)
			if !e.journalLeft(e.personal) {
				if !applied() {
					undone++
				}
				continue
			}
			left++
			e.mustOnce()
			same("after the look that took up the journal of " + where)
			if e.journalLeft(e.personal) {
				t.Fatalf("%s: the journal is left after a look with no fault", where)
			}
		}
	}
	if steps < 20 || undone == 0 || left == 0 {
		t.Fatalf("a look of %d steps at least, %d looks undone, %d left a journal: the test does not run what it names", steps, undone, left)
	}
	t.Logf("a look of %d steps at least; %d failures were undone in their look, %d left a journal that the next look took up; %d descriptors open throughout", steps, undone, left, base)
}

// collected is openDescriptors after the run time collected what nothing
// holds any more: a file nobody closed is closed then.
func collected(t *testing.T) int {
	t.Helper()
	runtime.GC()
	runtime.GC()
	time.Sleep(time.Millisecond)
	return openDescriptors(t)
}

// deaths counts the runs that tests of this package ended as the death of
// the process (a panic the test recovers).
var deaths atomic.Int64

// died is called where a test recovered such a death. The files the run
// held are closed by nothing but the run time, when it collects the run:
// every sixteenth death collects, so that the files of the dead runs of
// the tests that run side by side do not add up to the limit of the
// process before the run time comes to them by itself.
func died() {
	if deaths.Add(1)%16 == 0 {
		runtime.GC()
	}
}

// A death in the tests of this package is not the death of a process: the
// run is ended by a panic which the test recovers, and the test goes on
// in the same process. What the run held open stays open there, unless
// the run lets go of it as the panic passes (the handle of the staging
// directory and the journal's log: tree.apply, tree.begin) or the run
// time closes it when it collects the run (a file). The tests make
// thousands of such deaths in one process, and each one that kept a
// handle left one descriptor fewer to all that followed, until the
// process could open no file. After a death at any boundary, of an
// application, of a command's run, and of the start after a death, no
// descriptor is left.
//
// The runs of one batch are made side by side, and the descriptors are
// counted when they have all ended: the test is not parallel, so nothing
// else runs then.
func TestARunThatDiedHoldsNoDescriptor(t *testing.T) {
	var cells atomic.Int64
	for i, b := range protoBatches {
		for _, put := range []bool{false, true} {
			if put && i >= 3 {
				// A command's run begins and ends as an application: three
				// batches of it.
				continue
			}
			whole := newProtoCell(t, b, false, put)
			whole.run(protoFault{at: -1})
			base := collected(t)
			name := fmt.Sprintf("%s (a command's: %v)", b.name, put)
			t.Run(name, func(t *testing.T) {
				for at, e := range whole.runs[0] {
					for _, how := range []string{protoDeath, protoStop} {
						t.Run(fmt.Sprintf("%s at boundary %d (%s)", how, at, e), func(t *testing.T) {
							t.Parallel()
							c := newProtoCell(t, b, false, put)
							if hit, _ := c.run(protoFault{at, how}); !hit {
								t.Fatal("the boundary was not reached")
							}
							cells.Add(1)
							if i >= 2 || put || how != protoDeath {
								return
							}
							// The start after, ended the same way: at some of
							// its boundaries, others for each first death.
							if _, ran := c.run(protoFault{at: -1}); ran {
								for again := at % 5; again < len(c.runs[1]); again += 5 {
									d := newProtoCell(t, b, false, false)
									d.run(protoFault{at, how})
									d.run(protoFault{again, how})
									cells.Add(1)
								}
							}
						})
					}
				}
			})
			now := collected(t)
			for until := time.Now().Add(5 * time.Second); now > base && time.Now().Before(until); {
				time.Sleep(10 * time.Millisecond)
				now = collected(t)
			}
			if now > base {
				t.Fatalf("%s: %d descriptors are open after its runs, %d were before", name, now, base)
			}
		}
	}
	if cells.Load() < 500 {
		t.Fatalf("%d cells: the test does not run what it names", cells.Load())
	}
	t.Logf("%d runs died, at each boundary of %d batches: none left a descriptor open", cells.Load(), len(protoBatches))
}
