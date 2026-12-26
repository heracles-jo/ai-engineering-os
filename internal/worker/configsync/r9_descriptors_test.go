//go:build darwin || linux

package configsync

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"testing"
)

// fewDescriptors names, to the process the test starts, which ending it
// is to run with a low limit of open files.
const fewDescriptors = "AEOS_TEST_FEW_DESCRIPTORS"

// Codex R9-M2: the ending of an application made the names in every
// directory it had changed durable while holding all those directories
// open at once. A revision that puts files into more directories than
// the process may hold descriptors could not end: not its application,
// not its undoing, not the recovery after a stop, each failing at the
// same place and leaving the journal.
//
// Each of the three is run in a process of its own with a limit of 600
// open files, on a revision that replaces 800 files in 800 directories
// (an application holds up to 512 files open while it places a batch:
// ADR-037, limit 19; so the limit cannot be lower than that). The
// directories are there before and after, so the undoing and the
// recovery end over as many as the application.
func TestR9AnEndingHoldsFewDirectoriesOpen(t *testing.T) {
	const dirs, limit = 800, 600
	how := os.Getenv(fewDescriptors)
	if how == "" {
		t.Parallel()
		for _, how := range []string{"application", "undoing", "recovery"} {
			t.Run(how, func(t *testing.T) {
				t.Parallel()
				cmd := exec.Command(os.Args[0], "-test.run=^TestR9AnEndingHoldsFewDirectoriesOpen$", "-test.count=1")
				cmd.Env = append(os.Environ(), fewDescriptors+"="+how)
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%d directories, %d descriptors: %v\n%s", dirs, limit, err, out)
				}
			})
		}
		return
	}
	b := protoBatch{name: how, from: map[string]string{"top.md": "t\n"}}
	for i := range dirs {
		p := fmt.Sprintf("d%04d/f.md", i)
		b.from[p] = "A\n"
		b.changes = append(b.changes, [2]string{p, "B\n"})
	}
	// Where the recovery's run dies: at the record of the revision, with
	// every file placed. Found in a run that flushes nothing.
	die := -1
	if how == "recovery" {
		whole := newProtoCell(t, b, false, false)
		whole.run(protoFault{at: -1})
		for at, e := range whole.runs[0] {
			if e.step == "record" {
				die = at
			}
		}
		if die < 0 {
			t.Fatal("the run has no record of the revision: the test does not run what it names")
		}
	}
	var lim syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &lim); err != nil {
		t.Fatal(err)
	}
	lim.Cur = limit
	if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &lim); err != nil {
		t.Fatal(err)
	}
	c := newProtoCell(t, b, how == "undoing", false)
	c.synced = true
	want, commit := b.to(), "to"
	switch how {
	case "application":
		c.run(protoFault{at: -1})
	case "undoing":
		// The record of the revision cannot be written: the run undoes
		// what it did.
		c.run(protoFault{at: -1})
		want, commit = b.from, "from"
	case "recovery":
		if hit, _ := c.run(protoFault{die, protoDeath}); !hit {
			t.Fatal("the run did not die at the record of the revision")
		}
		if !c.journal() {
			t.Fatal("no journal is left to take up: the test does not run what it names")
		}
		c.run(protoFault{at: -1})
		if c.record().GitCommit != "to" {
			want, commit = b.from, "from"
		}
	}
	if c.journal() {
		t.Errorf("the journal is left: the %s did not end", how)
	}
	files, empty, hidden := c.tree()
	if got := c.record().GitCommit; got != commit || !protoSame(files, want) || len(empty) != 0 || len(hidden) != 0 {
		t.Errorf("the record names %q (want %q); %d files (want %d), %d empty directories, left of the Worker's: %v", got, commit, len(files), len(want), len(empty), hidden)
	}
}

// The ending makes the names durable in every directory the application
// changed, a group at a time (flushGroup): in those of the last group as
// in those of the first. A mutant that flushed the first group and left
// the rest passed every other test, since no test stops the machine; this
// one counts, at the seam of the flush, the directories that were opened
// for it.
func TestAnEndingFlushesEveryDirectoryItChanged(t *testing.T) {
	t.Parallel()
	const dirs = 2*flushGroup + 44
	b := protoBatch{name: "more directories than one group", from: map[string]string{"top.md": "t\n"}}
	for i := range dirs {
		p := fmt.Sprintf("d%04d/f.md", i)
		b.from[p] = "A\n"
		b.changes = append(b.changes, [2]string{p, "B\n"})
	}
	c := newProtoCell(t, b, false, false)
	c.synced = true
	c.run(protoFault{at: -1})
	if c.journal() || c.record().GitCommit != "to" {
		t.Fatalf("the journal is left (%v), the record names %q: the application did not end", c.journal(), c.record().GitCommit)
	}
	flushed := map[string]bool{}
	for _, e := range c.runs[0] {
		if e.step == "flushdir" {
			flushed[e.path] = true
		}
	}
	missing := 0
	for i := range dirs {
		if !flushed[fmt.Sprintf("d%04d", i)] {
			missing++
		}
	}
	if missing != 0 || !flushed["."] || !flushed[tmpDir] {
		t.Fatalf("of %d directories the application changed, %d were not flushed at its ending; the top %v, the staging directory %v", dirs, missing, flushed["."], flushed[tmpDir])
	}
}
