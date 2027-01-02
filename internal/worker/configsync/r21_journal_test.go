//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// The log of a journal is gone, and the head tells of an application that did
// not end. It was read as one of which nothing was done, and the journal went.
// It is damage like a wrong byte in the log: nothing is done in the scope.
func TestR21AJournalWhoseLogIsGoneIsDamaged(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b\n"}, map[string]string{"a.md": "B\n", "b.md": "b\n", "n.md": "n\n"})
	if !e.stopAt(func(step, _ string) error {
		if step == "record" {
			panic(crash{})
		}
		return nil
	}) {
		t.Fatal("the application did not stop where the test stops it")
	}
	dir := e.recordsOf(e.personal)
	if err := os.Remove(filepath.Join(dir, logFile)); err != nil {
		t.Fatal(err)
	}
	if _, err := loadJournal(dir); !errors.Is(err, errDamaged) {
		t.Errorf("the journal was read: %v; want %v", err, errDamaged)
	}
	e.restart()
	e.someLooks(4)
	e.nothingPublished()
	e.holds("personal/a.md", "B\n")
	if _, err := os.Lstat(filepath.Join(dir, journalFile)); err != nil {
		t.Errorf("the head of the journal: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(dir, logFile)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a log was made beside the head: %v", err)
	}
}

// No stop leaves a head without its log, so that the one above is damage and
// nothing else. The names of the directory of records are flushed after the
// log is made, after the head is written, and after each of them goes: at
// every one of these the flush fails, or the Worker stops, and the log is
// there wherever the head is. The Worker started after that ends with the
// revision, and with no journal.
func TestR21NoStopLeavesAHeadWithoutItsLog(t *testing.T) {
	t.Parallel()
	for _, stops := range []bool{true, false} {
		for at := 1; ; at++ {
			reached := false
			t.Run(fmt.Sprintf("flush %d, stops %v", at, stops), func(t *testing.T) {
				e, _, two := atFirstOwn(t, map[string]string{"a.md": "A\n"}, map[string]string{"a.md": "B\n", "n.md": "n\n"})
				dir, n := e.recordsOf(e.personal), 0
				unsyncedDirs.Delete(dir) // the flushes it counts are made
				whole := func(when string) {
					_, head := os.Lstat(filepath.Join(dir, journalFile))
					_, log := os.Lstat(filepath.Join(dir, logFile))
					if head == nil && log != nil {
						t.Errorf("%s the head is there and its log is not: %v", when, log)
					}
				}
				syncFaults.Store(dir, func() error {
					n++
					whole(fmt.Sprintf("at flush %d", n))
					if n != at {
						return nil
					}
					reached = true
					if stops {
						panic(crash{})
					}
					return errors.New("the names of the directory could not be flushed")
				})
				e.stopAt(nil)
				syncFaults.Delete(dir)
				whole("after it")
				e.restart()
				e.someLooks(4)
				e.holds("personal/a.md", "B\n")
				e.holds("personal/n.md", "n\n")
				e.nothingPublished()
				if l := e.onDisk(e.personal); l.GitCommit != two.GitCommit || e.journalOf(e.personal) != nil {
					t.Errorf("the record names %q, and the journal is %+v", l.GitCommit, e.journalOf(e.personal))
				}
			})
			if !reached {
				if at < 5 {
					t.Errorf("an application flushes the names of its records %d times: the test does not run what it names", at-1)
				}
				break
			}
		}
	}
}
