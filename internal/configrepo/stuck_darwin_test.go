package configrepo

import (
	"path/filepath"
	"syscall"
	"testing"
)

// What a sweep moved away and cannot remove is counted too, in each sweep until
// it can: here a file in it has the mark that keeps it as it is.
func TestASweepCountsWhatCannotBeRemoved(t *testing.T) {
	t.Parallel()
	const immutable = 2 // UF_IMMUTABLE
	w := aWaitingScope(t)
	s := w.copied(t, w.at)
	staging := s.stagingDir(testKey)
	mark := func(flags int) {
		t.Helper()
		files, _ := filepath.Glob(filepath.Join(staging, "*", "objects", "pack", "*.pack"))
		if len(files) != 1 || syscall.Chflags(files[0], flags) != nil {
			t.Errorf("not marked: %v", files)
		}
	}
	mark(immutable)
	s.now = fixedClock(w.at.Add(2 * StagingTTL))
	for n, want := range []int{1, 1, 0} {
		if n == 2 {
			mark(0)
		}
		s.sweepAll()
		if got := s.stuck[filepath.Base(staging)]; got != want {
			t.Errorf("sweep %d counts %d, there is %v", n+1, got, waiting(t, s))
		}
	}
	if names := waiting(t, s); len(names) > 0 {
		t.Errorf("there is %v", names)
	}
}
